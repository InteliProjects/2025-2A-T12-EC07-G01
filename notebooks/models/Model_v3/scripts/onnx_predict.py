#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Inferência ONNX para o modelo com paridade de preparação de dados do notebook.
Lê data/curated/itu_curated.csv e escreve artifacts/predictions/predicoes_modelo.csv
"""

import argparse
import json
import numpy as np
import pandas as pd
from pathlib import Path
import onnxruntime as ort

# Parâmetros (compatíveis com o notebook)
TIMESTAMP_COL = "timestamp"
RPM_COL = "rpm"
SEQ_LEN = 288
PRED_THRESHOLD = 0.80

ROOT = Path.cwd()
DATA_OUT = ROOT / "notebooks" / "data" / "curated"
PRED_OUT = ROOT / "notebooks" / "data" / "output"
MODELS = ROOT / "notebooks" / "models" / "Model_v3" / "model"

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

def _prep_features_like_dataset(df: pd.DataFrame, rpm_col: str = RPM_COL):
    num_df = df.select_dtypes(include=[np.number]).copy()
    if rpm_col not in num_df.columns:
        raise KeyError(f"Coluna '{rpm_col}' não encontrada no DataFrame numérico. Disponíveis: {num_df.columns.tolist()}")
    # drpm conforme notebook
    num_df["drpm"] = np.gradient(num_df[rpm_col].to_numpy(dtype=float))
    num_df = _impute_numeric_frame(num_df)
    X_all = num_df.to_numpy(dtype=np.float32)
    # robust scale
    med = np.nanmedian(X_all, axis=0)
    mad = np.nanmedian(np.abs(X_all - med), axis=0)
    mad = np.where(mad < 1e-9, 1e-9, mad)
    X_all = (X_all - med) / (1.4826 * mad)
    X_all = np.nan_to_num(X_all, nan=0.0, posinf=0.0, neginf=0.0)
    return X_all, num_df.columns.tolist()

def _windowize(X_all: np.ndarray, seq_len: int):
    if len(X_all) < seq_len:
        return np.zeros((0, seq_len, X_all.shape[1]), dtype=np.float32)
    X = [X_all[i:i+seq_len, :] for i in range(len(X_all)-seq_len+1)]
    return np.stack(X).astype(np.float32)

def _new_ort_session(onnx_path: Path) -> ort.InferenceSession:
    """
    Cria uma sessão ORT configurada para baixo uso de memória/threads.
    """
    so = ort.SessionOptions()
    # menos paralelismo => menor pico de RAM
    so.execution_mode = ort.ExecutionMode.ORT_SEQUENTIAL
    so.enable_mem_pattern = False
    # limitar threads
    so.intra_op_num_threads = 1
    so.inter_op_num_threads = 1

    cpu_opts = {
        "arena_extend_strategy": "kSameAsRequested",
        "intra_op_num_threads": 1,
    }

    return ort.InferenceSession(
        str(onnx_path),
        sess_options=so,
        providers=[('CPUExecutionProvider', cpu_opts)]
    )

def main():
    ap = argparse.ArgumentParser(description="Inferência ONNX para modelo (usa curated do notebook).")
    ap.add_argument("--curated", default=str(DATA_OUT / "itu_curated.csv"), help="CSV curated (wide) de entrada.")
    ap.add_argument("--onnx", default=str(MODELS / "modelo.onnx"), help="Modelo ONNX exportado pelo notebook.")
    ap.add_argument("--threshold", type=float, default=PRED_THRESHOLD, help="Limiar para flag_drop.")
    args = ap.parse_args()

    curated_path = Path(args.curated)
    onnx_path = Path(args.onnx)
    if not curated_path.exists():
        raise SystemExit(f"[ERRO] Curated não encontrado: {curated_path}")
    if not onnx_path.exists():
        raise SystemExit(f"[ERRO] Modelo ONNX não encontrado: {onnx_path}")

    df = pd.read_csv(curated_path, parse_dates=[TIMESTAMP_COL]).sort_values(TIMESTAMP_COL).reset_index(drop=True)
    mask_finite_rpm = np.isfinite(df[RPM_COL].to_numpy(dtype=float))
    df = df.loc[mask_finite_rpm].reset_index(drop=True)

    X_all, feature_names = _prep_features_like_dataset(df, rpm_col=RPM_COL)

    # Alinhar ao esquema de treino, se existir
    schema_path = MODELS / "modelo.features.json"
    if schema_path.exists():
        try:
            trained_feats = json.loads(schema_path.read_text(encoding="utf-8"))
            num_df_aligned = pd.DataFrame(X_all, columns=feature_names)
            for ccol in trained_feats:
                if ccol not in num_df_aligned.columns:
                    num_df_aligned[ccol] = 0.0
            num_df_aligned = num_df_aligned[trained_feats]
            X_all = num_df_aligned.to_numpy(dtype=np.float32)
            feature_names = trained_feats
            print(f"[INFO] Features alinhadas ao esquema de treino: {len(feature_names)} colunas")
        except Exception as e:
            print("[WARN] Não foi possível alinhar ao esquema de treino:", e)
    else:
        print("[WARN] Esquema de treino não encontrado; seguindo com features atuais")

    X = _windowize(X_all, SEQ_LEN)
    if X.shape[0] == 0:
        raise SystemExit("Sem janelas para inferência ONNX. Verifique SEQ_LEN e o volume do curated.")

    # sessão ORT com baixo uso de memória
    sess = _new_ort_session(onnx_path)
    logits = sess.run(["logits"], {"input": X})[0].reshape(-1)
    probs = 1.0 / (1.0 + np.exp(-logits))
    flags = (probs >= float(args.threshold)).astype(np.int32)

    ts_series = df[TIMESTAMP_COL].iloc[SEQ_LEN-1:].to_numpy()

    PRED_OUT.mkdir(parents=True, exist_ok=True)
    out_path = PRED_OUT / "predicoes_modelo.csv"
    pd.DataFrame({TIMESTAMP_COL: ts_series, "prob_drop": probs, "flag_drop": flags}).to_csv(out_path, index=False)
    print(f"[OK] Predições ONNX salvas em {out_path}  (N={len(probs)})")

def predict(curated_dir: str, model: str, *, threshold: float = PRED_THRESHOLD):
    from pathlib import Path

    curated_path = Path(curated_dir)
    if curated_path.is_dir():
        curated_path = curated_path / "itu_curated.csv"
    onnx_path = Path(model)

    if not curated_path.exists():
        raise FileNotFoundError(f"[predict] Curated não encontrado: {curated_path}")
    if not onnx_path.exists():
        raise FileNotFoundError(f"[predict] Modelo ONNX não encontrado: {onnx_path}")

    # pipeline
    df = pd.read_csv(curated_path, parse_dates=[TIMESTAMP_COL]).sort_values(TIMESTAMP_COL).reset_index(drop=True)
    mask_finite_rpm = np.isfinite(df[RPM_COL].to_numpy(dtype=float))
    df = df.loc[mask_finite_rpm].reset_index(drop=True)

    X_all, feature_names = _prep_features_like_dataset(df, rpm_col=RPM_COL)

    # Alinhar ao esquema de treino - procurar o .features.json ao lado do modelo
    schema_path = onnx_path.with_suffix(".features.json")
    if schema_path.exists():
        try:
            trained_feats = json.loads(schema_path.read_text(encoding="utf-8"))
            num_df_aligned = pd.DataFrame(X_all, columns=feature_names)
            for ccol in trained_feats:
                if ccol not in num_df_aligned.columns:
                    num_df_aligned[ccol] = 0.0
            num_df_aligned = num_df_aligned[trained_feats]
            X_all = num_df_aligned.to_numpy(dtype=np.float32)
            feature_names = trained_feats
            print(f"[INFO] Features alinhadas ao schema: {len(feature_names)} colunas")
        except Exception as e:
            print("[WARN] Não foi possível alinhar ao esquema do modelo:", e)
    else:
        print("[WARN] Schema (.features.json) não encontrado ao lado do modelo; seguindo com features atuais")

    X = _windowize(X_all, SEQ_LEN)
    if X.shape[0] == 0:
        raise RuntimeError("[predict] Sem janelas para inferência ONNX. Verifique SEQ_LEN e o volume do curated.")

    # sessão ORT com baixo uso de memória
    sess = _new_ort_session(onnx_path)
    logits = sess.run(["logits"], {"input": X})[0].reshape(-1)
    probs = 1.0 / (1.0 + np.exp(-logits))
    flags = (probs >= float(threshold)).astype(np.int32)

    ts_series = df[TIMESTAMP_COL].iloc[SEQ_LEN-1:].to_numpy()

    PRED_OUT.mkdir(parents=True, exist_ok=True)
    out_path = PRED_OUT / "predicoes_modelo.csv"
    pd.DataFrame({TIMESTAMP_COL: ts_series, "prob_drop": probs, "flag_drop": flags}).to_csv(out_path, index=False)
    print(f"[OK] Predições ONNX salvas em {out_path}  (N={len(probs)})")
    return str(out_path)

if __name__ == "__main__":
    main()
