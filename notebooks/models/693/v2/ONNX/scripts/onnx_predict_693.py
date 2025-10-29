#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Inferência ONNX para o modelo 693 com paridade de preparação de dados do notebook.
Lê data/curated/itu_693_curated.csv e escreve artifacts/predictions/predicoes_modelo_693.csv
"""

import argparse
import json
from pathlib import Path

import numpy as np
import onnxruntime as ort
import pandas as pd

# Parâmetros (compatíveis com o notebook)
TIMESTAMP_COL = "timestamp"
RPM_COL = "rpm"
SEQ_LEN = 60
PRED_THRESHOLD = 0.95

ROOT = Path.cwd()
DATA_OUT = ROOT / "data" / "curated"
PRED_OUT = ROOT / "artifacts" / "predictions"
MODELS = ROOT / "models"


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
        raise KeyError(
            f"Coluna '{rpm_col}' não encontrada no DataFrame numérico. Disponíveis: {num_df.columns.tolist()}"
        )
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
    X = [X_all[i : i + seq_len, :] for i in range(len(X_all) - seq_len + 1)]
    return np.stack(X).astype(np.float32)


def main():
    ap = argparse.ArgumentParser(
        description="Inferência ONNX para modelo 693 (usa curated do notebook)."
    )
    ap.add_argument(
        "--curated",
        default=str(DATA_OUT / "itu_693_curated.csv"),
        help="CSV curated (wide) de entrada.",
    )
    ap.add_argument(
        "--onnx",
        default=str(MODELS / "modelo_693.onnx"),
        help="Modelo ONNX exportado pelo notebook.",
    )
    ap.add_argument(
        "--threshold", type=float, default=PRED_THRESHOLD, help="Limiar para flag_drop."
    )
    args = ap.parse_args()

    curated_path = Path(args.curated)
    onnx_path = Path(args.onnx)
    if not curated_path.exists():
        raise SystemExit(f"[ERRO] Curated não encontrado: {curated_path}")
    if not onnx_path.exists():
        raise SystemExit(f"[ERRO] Modelo ONNX não encontrado: {onnx_path}")

    df = (
        pd.read_csv(curated_path, parse_dates=[TIMESTAMP_COL])
        .sort_values(TIMESTAMP_COL)
        .reset_index(drop=True)
    )
    mask_finite_rpm = np.isfinite(df[RPM_COL].to_numpy(dtype=float))
    df = df.loc[mask_finite_rpm].reset_index(drop=True)

    X_all, feature_names = _prep_features_like_dataset(df, rpm_col=RPM_COL)

    # Alinhar ao esquema de treino, se existir
    schema_path = MODELS / "modelo_693.features.json"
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
            print(
                f"[INFO] Features alinhadas ao esquema de treino: {len(feature_names)} colunas"
            )
        except Exception as e:
            print("[WARN] Não foi possível alinhar ao esquema de treino:", e)
    else:
        print("[WARN] Esquema de treino não encontrado; seguindo com features atuais")

    X = _windowize(X_all, SEQ_LEN)
    if X.shape[0] == 0:
        raise SystemExit(
            "Sem janelas para inferência ONNX. Verifique SEQ_LEN e o volume do curated."
        )

    sess = ort.InferenceSession(str(onnx_path), providers=["CPUExecutionProvider"])
    logits = sess.run(["logits"], {"input": X})[0].reshape(-1)
    probs = 1.0 / (1.0 + np.exp(-logits))
    flags = (probs >= float(args.threshold)).astype(np.int32)

    ts_series = df[TIMESTAMP_COL].iloc[SEQ_LEN - 1 :].to_numpy()

    PRED_OUT.mkdir(parents=True, exist_ok=True)
    out_path = PRED_OUT / "predicoes_modelo_693.csv"
    pd.DataFrame(
        {TIMESTAMP_COL: ts_series, "prob_drop": probs, "flag_drop": flags}
    ).to_csv(out_path, index=False)
    print(f"[OK] Predições ONNX salvas em {out_path}  (N={len(probs)})")


if __name__ == "__main__":
    main()
