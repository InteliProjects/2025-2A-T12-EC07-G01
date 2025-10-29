#!/usr/bin/env python3
# -*- coding: utf-8 -*-

# Treinador PyTorch Lightning para gerar um novo modelo ONNX.
# Compatível com os scripts existentes de curadoria (curate.py) e inferência (onnx_predict.py).
# - Lê data/curated/itu_curated.csv (ou caminho passado via --curated)
# - Prepara features exatamente como a inferência (inclui 'drpm' + robust scaling)
# - Cria janelas de comprimento SEQ_LEN
# - Gera rótulos (y) a partir de uma heurística de queda de RPM nos próximos HORIZON_STEPS **ou** usa um CSV externo de rótulos
# - Treina um GRU binário (queda vs. não queda)
# - Exporta ONNX em models/modelo.onnx com input='input' e output='logits'
# - Salva o esquema de features em models/modelo.features.json

import argparse
import json
from pathlib import Path
from dataclasses import dataclass

import numpy as np
import pandas as pd
import torch
import torch.nn as nn
from torch.utils.data import Dataset, DataLoader, random_split

import lightning as L
from lightning.pytorch.callbacks import EarlyStopping, ModelCheckpoint
from torchmetrics.classification import (
    BinaryAUROC, BinaryAveragePrecision, BinaryF1Score,
    BinaryPrecision, BinaryRecall,
)

# --- Parâmetros padrão (consistentes com onnx_predict.py) -----------------
TIMESTAMP_COL = "timestamp"
RPM_COL       = "rpm"
SEQ_LEN       = 288
HORIZON_STEPS = 1440   # quantos passos à frente olhar para detectar "queda"
PRED_THRESHOLD= 0.80   # threshold usado em métricas internas (não afeta o ONNX)

ROOT     = Path.cwd()
DATA_OUT = ROOT / "notebooks" / "data" / "curated"
MODELS   = ROOT / "notebooks" / "models" / "Model_v3" / "model"
ARTIFACTS= ROOT / "notebooks" / "data" / "output"

# ------------------------- Preparação de features -----------------------------
def _impute_numeric_frame(df_num: pd.DataFrame) -> pd.DataFrame:
    out = df_num.copy()
    for c in out.columns:
        s = out[c].astype(float)
        s = s.interpolate(limit_direction="both")
        s = s.ffill().bfill()
        med = np.nanmedian(s.values.astype(float))
        if not np.isfinite(med):
            med = 0.0
        s = s.fillna(med)
        out[c] = s
    all_nan_cols = [c for c in out.columns if out[c].isna().all()]
    if all_nan_cols:
        out = out.drop(columns=all_nan_cols)
    out = out.replace([np.inf, -np.inf], 0.0).fillna(0.0)
    return out

def prep_features_like_inference(df: pd.DataFrame, rpm_col: str = RPM_COL):
    num_df = df.select_dtypes(include=[np.number]).copy()
    if rpm_col not in num_df.columns:
        raise KeyError(f"Coluna '{rpm_col}' não encontrada no DataFrame numérico.")
    # mesma engenharia usada na inferência: drpm = gradiente do rpm
    num_df["drpm"] = np.gradient(num_df[rpm_col].to_numpy(dtype=float))
    num_df = _impute_numeric_frame(num_df)

    X_all = num_df.to_numpy(dtype=np.float32)
    # robust scaling (mediana/MAD) — igual ao onnx_predict
    med = np.nanmedian(X_all, axis=0)
    mad = np.nanmedian(np.abs(X_all - med), axis=0)
    mad = np.where(mad < 1e-9, 1e-9, mad)
    X_all = (X_all - med) / (1.4826 * mad)
    X_all = np.nan_to_num(X_all, nan=0.0, posinf=0.0, neginf=0.0)
    return X_all, num_df.columns.tolist()

def windowize(X_all: np.ndarray, seq_len: int):
    if len(X_all) < seq_len:
        return np.zeros((0, seq_len, X_all.shape[1]), dtype=np.float32)
    X = [X_all[i:i+seq_len, :] for i in range(len(X_all) - seq_len + 1)]
    return np.stack(X).astype(np.float32)

# ---------------------------- Rótulos (y) ------------------------------------
@dataclass
class LabelHeuristicCfg:
    horizon_steps: int = HORIZON_STEPS
    abs_drop_min: float = 150.0  # queda absoluta mínima de RPM
    rel_drop_min: float = 0.10   # queda relativa mínima (10%)

def make_labels_from_rpm(df: pd.DataFrame, cfg: LabelHeuristicCfg) -> np.ndarray:
    """
    y_t = 1 se, em qualquer ponto dos próximos 'horizon_steps',
    rpm_future <= rpm_t - abs_drop_min  **ou**  rpm_future <= rpm_t * (1 - rel_drop_min).
    Caso contrário, 0.
    """
    rpm = df[RPM_COL].to_numpy(dtype=float)
    n = len(rpm)
    y = np.zeros(n, dtype=np.int64)
    for i in range(n):
        j_end = min(n, i + cfg.horizon_steps + 1)
        future = rpm[i+1:j_end]
        if future.size == 0:
            y[i] = 0
            continue
        cond_abs = future <= (rpm[i] - cfg.abs_drop_min)
        cond_rel = future <= (rpm[i] * (1.0 - cfg.rel_drop_min))
        y[i] = 1 if (cond_abs | cond_rel).any() else 0
    # alinhar com as janelas: a janela que termina em t recebe y_t
    return y

# ----------------------------- Dataset ---------------------------------------
class WindowDataset(Dataset):
    def __init__(self, X_all: np.ndarray, y_all: np.ndarray, seq_len: int):
        assert len(X_all) == len(y_all), "X e y desalinhados"
        self.seq_len = seq_len
        self.X_win = windowize(X_all, seq_len)
        # alinha rótulos às janelas (usa o y do último índice da janela)
        self.y = y_all[seq_len-1:]
        assert len(self.X_win) == len(self.y), "Tamanho de X_win e y não bate"

    def __len__(self):
        return len(self.y)

    def __getitem__(self, idx):
        return torch.from_numpy(self.X_win[idx]), torch.tensor(self.y[idx], dtype=torch.long)

# ------------------------------ Modelo ---------------------------------------
class GRUClassifier(nn.Module):
    def __init__(self, input_dim: int, hidden_dim: int = 64, num_layers: int = 1, dropout: float = 0.1):
        super().__init__()
        self.gru = nn.GRU(input_dim, hidden_dim, num_layers=num_layers, batch_first=True, dropout=dropout if num_layers>1 else 0.0)
        self.head = nn.Linear(hidden_dim, 1)  # 1 logit
    def forward(self, x):  # x: (B, T, F)
        out, _ = self.gru(x)
        h_last = out[:, -1, :]  # (B, H)
        logits = self.head(h_last)  # (B, 1)
        return logits.squeeze(-1)   # (B,)

class LitGRU(L.LightningModule):
    def __init__(self, input_dim: int, lr: float = 1e-3, class_weight: float = 1.0):
        super().__init__()
        self.save_hyperparameters()
        self.model = GRUClassifier(input_dim)
        self.lr = lr
        # perda com peso positivo para lidar com desbalanceamento (peso na classe 1)
        self.register_buffer("pos_weight", torch.tensor([class_weight], dtype=torch.float32))
        self.loss_fn = nn.BCEWithLogitsLoss(pos_weight=self.pos_weight)
        self.auroc = BinaryAUROC()
        self.ap    = BinaryAveragePrecision()
        # >>> métricas por-threshold usando PRED_THRESHOLD
        self.f1   = BinaryF1Score(threshold=PRED_THRESHOLD)
        self.prec = BinaryPrecision(threshold=PRED_THRESHOLD)
        self.rec  = BinaryRecall(threshold=PRED_THRESHOLD)

    def forward(self, x):
        return self.model(x)

    def _shared_step(self, batch, stage: str):
        x, y = batch
        logits = self(x)
        # y para métricas precisa ser inteiro (long); para a loss, float
        y_int = y.long()
        yf = y.float()
        loss = self.loss_fn(logits, yf)
        probs = torch.sigmoid(logits)
        self.log(f"{stage}_loss",  loss,                  prog_bar=True,  on_step=False, on_epoch=True)
        self.log(f"{stage}_auroc", self.auroc(probs, y_int), prog_bar=True,  on_step=False, on_epoch=True)
        self.log(f"{stage}_ap",    self.ap(probs, y_int),    prog_bar=False, on_step=False, on_epoch=True)
        self.log(f"{stage}_f1",    self.f1(probs, y_int),    prog_bar=False, on_step=False, on_epoch=True)
        self.log(f"{stage}_prec",  self.prec(probs, y_int),  prog_bar=False, on_step=False, on_epoch=True)
        self.log(f"{stage}_rec",   self.rec(probs, y_int),   prog_bar=False, on_step=False, on_epoch=True)
        return loss

    def training_step(self, batch, batch_idx):
        return self._shared_step(batch, "train")

    def validation_step(self, batch, batch_idx):
        self._shared_step(batch, "val")

    def configure_optimizers(self):
        return torch.optim.Adam(self.parameters(), lr=self.lr)

# ------------------------------- Util ----------------------------------------
def train_val_split(ds: Dataset, val_frac: float = 0.2, seed: int = 42):
    n_val = int(len(ds) * val_frac)
    n_train = len(ds) - n_val
    return random_split(ds, [n_train, n_val], generator=torch.Generator().manual_seed(seed))

def export_onnx(model: nn.Module, input_dim: int, seq_len: int, onnx_path: Path):
    model.eval()
    dummy = torch.randn(1, seq_len, input_dim, dtype=torch.float32)
    onnx_path.parent.mkdir(parents=True, exist_ok=True)
    torch.onnx.export(
        model, dummy, str(onnx_path),
        input_names=["input"],
        output_names=["logits"],
        dynamic_axes={"input": {0: "batch", 1: "time"}, "logits": {0: "batch"}},
        opset_version=17,
    )

# ------------------------------- Main ----------------------------------------
def main():
    ap = argparse.ArgumentParser(description="Treinar e exportar ONNX para o modelo (GRU binário).")
    ap.add_argument("--curated", default=str(DATA_OUT / "itu_curated.csv"), help="CSV curated (wide).")
    ap.add_argument("--seq-len", type=int, default=SEQ_LEN, help="Comprimento da janela (SEQ_LEN).")
    ap.add_argument("--horizon-steps", type=int, default=HORIZON_STEPS, help="Passos à frente para definir queda (labels).")
    ap.add_argument("--abs-drop", type=float, default=150.0, help="Queda absoluta mínima de RPM para rotular 1.")
    ap.add_argument("--rel-drop", type=float, default=0.10, help="Queda relativa mínima (proporção) para rotular 1.")
    ap.add_argument("--batch-size", type=int, default=128)
    ap.add_argument("--epochs", type=int, default=15)
    ap.add_argument("--lr", type=float, default=1e-3)
    ap.add_argument("--class-weight", type=float, default=1.0, help="Peso da classe positiva (para BCEWithLogitsLoss).")
    ap.add_argument("--val-frac", type=float, default=0.2)
    ap.add_argument("--num-workers", type=int, default=0)
    ap.add_argument("--labels-csv", type=str, default="", help="Opcional: CSV com timestamp,flag_drop para usar rótulos externos.")
    ap.add_argument("--out-name", type=str, default="modelo", help="Nome base para arquivos em models/.")
    args = ap.parse_args()

    curated_path = Path(args.curated)
    if not curated_path.exists():
        raise SystemExit(f"[ERRO] Curated não encontrado: {curated_path}")

    df = (pd.read_csv(curated_path, parse_dates=[TIMESTAMP_COL])
            .sort_values(TIMESTAMP_COL).reset_index(drop=True))

    # Filtra linhas com rpm finito
    mask_finite_rpm = np.isfinite(df[RPM_COL].to_numpy(dtype=float))
    df = df.loc[mask_finite_rpm].reset_index(drop=True)

    # Features (igual à inferência)
    X_all, feature_names = prep_features_like_inference(df, rpm_col=RPM_COL)

    # Rótulos (y)
    if args.labels_csv:
        lab_path = Path(args.labels_csv)
        if not lab_path.exists():
            raise SystemExit(f"[ERRO] labels-csv não encontrado: {lab_path}")
        lab_df = pd.read_csv(lab_path, parse_dates=[TIMESTAMP_COL]).sort_values(TIMESTAMP_COL).reset_index(drop=True)
        # alinha pelo timestamp do fim da janela
        y_all_full = lab_df["flag_drop"].to_numpy(dtype=np.int64)
        if len(y_all_full) != len(df):
            merged = pd.merge(df[[TIMESTAMP_COL]], lab_df[[TIMESTAMP_COL, "flag_drop"]], on=TIMESTAMP_COL, how="left")
            y_all_full = merged["flag_drop"].fillna(0).to_numpy(dtype=np.int64)
        y_all = y_all_full
    else:
        cfg = LabelHeuristicCfg(horizon_steps=args.horizon_steps, abs_drop_min=args.abs_drop, rel_drop_min=args.rel_drop)
        y_all = make_labels_from_rpm(df, cfg)

    # Dataset e splits
    ds_full = WindowDataset(X_all, y_all, seq_len=args.seq_len)
    if len(ds_full) < 100:
        raise SystemExit("Dataset de treino muito pequeno após janelamento; ajuste SEQ_LEN/HORIZON_STEPS.")
    ds_train, ds_val = train_val_split(ds_full, val_frac=args.val_frac)
    dl_train = DataLoader(ds_train, batch_size=args.batch_size, shuffle=True, num_workers=args.num_workers, pin_memory=True)
    dl_val   = DataLoader(ds_val,   batch_size=args.batch_size, shuffle=False, num_workers=args.num_workers, pin_memory=True)

    # Classe positiva pode ser rara -> calcula peso automático se class_weight <= 0
    if args.class_weight <= 0:
        y_rate = float(np.mean([y for _, y in ds_full]))
        pos_w = max(1.0, (1.0 - y_rate) / max(1e-3, y_rate))
        class_weight = float(pos_w)
    else:
        class_weight = args.class_weight

    lit = LitGRU(input_dim=ds_full.X_win.shape[-1], lr=args.lr, class_weight=class_weight)

    MODELS.mkdir(parents=True, exist_ok=True)
    ckpt_cb = ModelCheckpoint(
        monitor="val_auroc",
        mode="max",
        filename=f"{args.out_name}" + "-{epoch:02d}-{val_auroc:.3f}",
        dirpath=str(MODELS),
        save_top_k=1
    )
    early = EarlyStopping(monitor="val_auroc", mode="max", patience=5)

    trainer = L.Trainer(
        max_epochs=args.epochs,
        accelerator="auto",
        callbacks=[ckpt_cb, early],
        log_every_n_steps=10
    )
    trainer.fit(lit, dl_train, dl_val)

    # Carrega melhor checkpoint e exporta ONNX
    best_path = ckpt_cb.best_model_path or ""
    if best_path:
        lit = LitGRU.load_from_checkpoint(best_path, input_dim=ds_full.X_win.shape[-1], lr=args.lr, class_weight=class_weight)

    onnx_path = MODELS / f"{args.out_name}.onnx"
    export_onnx(lit.model, input_dim=ds_full.X_win.shape[-1], seq_len=args.seq_len, onnx_path=onnx_path)

    # Salva o esquema de features para alinhar na inferência
    schema_path = MODELS / f"{args.out_name}.features.json"
    with schema_path.open("w", encoding="utf-8") as f:
        json.dump(feature_names, f, ensure_ascii=False, indent=2)

    print(f"[OK] ONNX salvo em: {onnx_path}")
    print(f"[OK] Esquema de features salvo em: {schema_path}")
    if best_path:
        print(f"[OK] Melhor checkpoint: {best_path}")

    # --------------- Bloco de métricas seguro para o backend -------------------
    import sys, math

    def _to_float(x):
        try:
            return float(getattr(x, "item", lambda: x)())
        except Exception:
            try:
                return float(x)
            except Exception:
                return None

    # tenta pegar do callback_metrics (valor do último epoch logado)
    cm = getattr(trainer, "callback_metrics", {})
    metrics = {
        "val_auroc":     _to_float(cm.get("val_auroc", None)),
        "val_ap":        _to_float(cm.get("val_ap", None)),
        "val_f1":        _to_float(cm.get("val_f1", None)),
        "val_precision": _to_float(cm.get("val_prec", None)),
        "val_recall":    _to_float(cm.get("val_rec", None)),
        "epochs": int(args.epochs),
        "seq_len": int(args.seq_len),
        "horizon_steps": int(args.horizon_steps),
        "threshold": float(PRED_THRESHOLD),
    }

    # se alguma métrica veio None/NaN/Inf, revalida o melhor checkpoint rapidamente
    need_revalidate = any(
        (k.startswith("val_") and (v is None or (isinstance(v, float) and (math.isnan(v) or math.isinf(v)))))
        for k, v in metrics.items()
    )
    if need_revalidate:
        val_out = trainer.validate(lit, dataloaders=dl_val, verbose=False)
        if val_out and isinstance(val_out, list):
            best = val_out[0]
            metrics["val_auroc"]     = metrics["val_auroc"]     or _to_float(best.get("val_auroc", None))
            metrics["val_ap"]        = metrics["val_ap"]        or _to_float(best.get("val_ap", None))
            metrics["val_f1"]        = metrics["val_f1"]        or _to_float(best.get("val_f1", None))
            metrics["val_precision"] = metrics["val_precision"] or _to_float(best.get("val_prec", None))
            metrics["val_recall"]    = metrics["val_recall"]    or _to_float(best.get("val_rec", None))

    # imprime para o backend capturar
    print("METRICS_JSON:", json.dumps(metrics), file=sys.stdout)

    # também salva em arquivo para auditoria/consumo offline
    metrics_path = MODELS / f"{args.out_name}.metrics.json"
    with metrics_path.open("w", encoding="utf-8") as f:
        json.dump(metrics, f, ensure_ascii=False, indent=2)
    print(f"[OK] Métricas salvas em: {metrics_path}")

def train(curated_dir: str, out_name: str):
    import sys, json, shutil
    from pathlib import Path

    curated_path = Path(curated_dir)
    if curated_path.is_dir():
        curated_path = curated_path / "itu_curated.csv"
    if not curated_path.exists():
        raise FileNotFoundError(f"[train] Curated não encontrado: {curated_path}")

    # Nome (sem extensão) a partir do out_name
    base_name = Path(out_name).stem  # 'modelo.onnx' -> 'modelo'

    argv_bak = sys.argv[:]
    try:
        sys.argv = [
            argv_bak[0],
            "--curated", str(curated_path),
            "--out-name", str(base_name),
        ]
        try:
            main()
        except SystemExit:
            pass
    finally:
        sys.argv = argv_bak

    # onde o script salva por padrão
    onnx_src     = MODELS / f"{base_name}.onnx"
    features_src = MODELS / f"{base_name}.features.json"
    metrics_src  = MODELS / f"{base_name}.metrics.json"

    # Carrega metricas para retornar como JSON
    metrics = {}
    if metrics_src.exists():
        try:
            metrics = json.loads(metrics_src.read_text(encoding="utf-8"))
        except Exception:
            metrics = {}

    # Copia artefatos para ./model/ para o /predict funcionar com './model/modelo.onnx'
    model_dir = Path("./model")
    model_dir.mkdir(parents=True, exist_ok=True)
    onnx_dst     = model_dir / f"{base_name}.onnx"
    features_dst = model_dir / f"{base_name}.features.json"
    try:
        if onnx_src.exists():
            shutil.copy2(onnx_src, onnx_dst)
        if features_src.exists():
            shutil.copy2(features_src, features_dst)
    except Exception as e:
        print(f"[WARN] Falha ao copiar artefatos para ./model/: {e}")

    # Retorna somente o JSON de métricas
    return metrics

if __name__ == "__main__":
    main()
