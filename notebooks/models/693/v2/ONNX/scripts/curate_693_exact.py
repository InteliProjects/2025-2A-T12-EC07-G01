#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
Curadoria EXATA do notebook (run_filter) para ITU-693.
- Lê todos os CSVs em data/input (ou diretório passado via --input-dir)
- Converte para formato "long" se necessário
- Normaliza nomes de recursos
- Remove sentinelas/valores impossíveis
- Agrega por segundo (mediana por recurso)
- Reamostra por AGG_FREQ=120S (max para flags, mediana para contínuos)
- Escolhe coluna de RPM e cria coluna "rpm" suavizada (mediana rolante) e interpolada
- Salva em data/curated/itu_693_curated.csv
"""

import argparse
import re
import unicodedata
from pathlib import Path

import numpy as np
import pandas as pd

ROOT = Path.cwd()
DATA_IN = ROOT / "data" / "input"
DATA_OUT = ROOT / "data" / "curated"

TIMESTAMP_COL = "timestamp"
RPM_COL = "rpm"

AGG_FREQ = "120S"  # passo de agregação
ROLL_MEDIAN = 3  # janela de suavização (mediana) do RPM

SENTINELS = {2147483647, -2147483648, 4294967295, 65535}
SENTINEL_ABS_MIN = 2_000_000_000  # qualquer |x| >= isso vira NaN

_TS_CANDIDATES = ["timestamp", "time", "ts", "date", "datetime"]


def _strip_accents(s: str) -> str:
    return "".join(
        ch for ch in unicodedata.normalize("NFD", s) if unicodedata.category(ch) != "Mn"
    )


def clean_name(name: str) -> str:
    if not isinstance(name, str):
        name = str(name)
    s = _strip_accents(name).strip()
    s = s.replace("%", "pct")
    s = re.sub(r"[^A-Za-z0-9]+", "_", s)
    s = re.sub(r"_+", "_", s).strip("_").lower()
    return s


def to_datetime(series: pd.Series) -> pd.Series:
    dt = pd.to_datetime(series, errors="coerce", utc=True)
    return dt.dt.tz_convert(None)


def robust_read_csv(path: Path) -> pd.DataFrame:
    try:
        df = pd.read_csv(path)
    except Exception:
        df = pd.read_csv(path, sep=";")
    df = df.replace({"null": np.nan, "NULL": np.nan, "None": np.nan, "": np.nan})
    return df


def find_timestamp_col(df: pd.DataFrame):
    for c in df.columns:
        if str(c).strip().lower() in _TS_CANDIDATES:
            return c
    return None


def melt_wide_to_long(df: pd.DataFrame) -> pd.DataFrame:
    tcol = find_timestamp_col(df)
    if tcol is None:
        raise ValueError("Formato largo sem coluna de tempo identificável.")
    id_vars = [tcol]
    for cand in [
        "motor_pump",
        "pump",
        "asset",
        "equip",
        "machine",
        "motor",
        "bomba",
        "id",
    ]:
        if cand in (c.lower() for c in df.columns.astype(str)):
            for cc in df.columns:
                if str(cc).lower() == cand:
                    id_vars.append(cc)
                    break
            break
    value_vars = [c for c in df.columns if c not in id_vars]
    long = df.melt(
        id_vars=id_vars, value_vars=value_vars, var_name="resource", value_name="value"
    )
    return long


def looks_like_long(df: pd.DataFrame) -> bool:
    low = set(c.lower() for c in df.columns.astype(str))
    return ("resource" in low or "variavel" in low or "sensor" in low) and (
        "value" in low or "valor" in low or "reading" in low or "medida" in low
    )


def load_all_raw_long(data_dir: Path = DATA_IN) -> pd.DataFrame:
    data_dir = Path(data_dir)
    csvs = sorted(list(data_dir.glob("*.csv")))
    if not csvs:
        raise RuntimeError("Nenhum CSV encontrado em data/input/")
    frames = []
    for f in csvs:
        df = robust_read_csv(f)
        if not looks_like_long(df):
            df = melt_wide_to_long(df)

        cols = {c.lower(): c for c in df.columns}
        tcol = (
            cols.get("timestamp")
            or cols.get("time")
            or cols.get("ts")
            or cols.get("date")
            or cols.get("datetime")
        )
        rcol = (
            cols.get("resource")
            or cols.get("sensor")
            or cols.get("variavel")
            or cols.get("variable")
        )
        vcol = (
            cols.get("value")
            or cols.get("valor")
            or cols.get("reading")
            or cols.get("medida")
        )
        mpcol = (
            cols.get("motor_pump")
            or cols.get("pump")
            or cols.get("asset")
            or cols.get("equip")
            or cols.get("machine")
            or cols.get("motor")
            or cols.get("bomba")
            or cols.get("id")
        )

        out = pd.DataFrame(
            {
                TIMESTAMP_COL: df[tcol] if tcol else pd.Series([np.nan] * len(df)),
                "resource": df[rcol] if rcol else pd.Series([np.nan] * len(df)),
                "value": df[vcol] if vcol else pd.Series([np.nan] * len(df)),
            }
        )
        if mpcol:
            out["motor_pump"] = df[mpcol]
        else:
            out["motor_pump"] = np.nan

        out[TIMESTAMP_COL] = to_datetime(out[TIMESTAMP_COL])
        out["resource"] = out["resource"].astype(str).map(clean_name)
        out["value"] = pd.to_numeric(out["value"], errors="coerce")
        out["source_file"] = f.name
        frames.append(out)

    all_long = (
        pd.concat(frames, ignore_index=True)
        .dropna(subset=[TIMESTAMP_COL])
        .sort_values(TIMESTAMP_COL)
    )
    return all_long


def clean_impossibles(series: pd.Series) -> pd.Series:
    s = pd.to_numeric(series, errors="coerce")
    mask_sentinel = s.isin(SENTINELS) | (s.abs() >= SENTINEL_ABS_MIN)
    s[mask_sentinel] = np.nan
    return s


def _agg_map_for_columns(cols: list[str]) -> dict:
    agg = {}
    for c in cols:
        if any(
            k in c
            for k in [
                "stop",
                "man",
                "auto",
                "onoff",
                "enable",
                "alarm",
                "flag",
                "status",
            ]
        ):
            agg[c] = "max"
        else:
            agg[c] = "median"
    return agg


def pick_rpm_column(cols) -> str | None:
    names = [str(c).lower() for c in cols]
    for pref in ["eng_rpm", "engine_rpm", "rpm", "rotacao", "rotac", "rev"]:
        for i, n in enumerate(names):
            if pref in n:
                return list(cols)[i]
    for i, n in enumerate(names):
        if "rpm" in n:
            return list(cols)[i]
    return None


def run_filter(curated_dir: Path = DATA_OUT, input_dir: Path = DATA_IN) -> Path:
    curated_dir = Path(curated_dir)
    curated_dir.mkdir(parents=True, exist_ok=True)
    long = load_all_raw_long(input_dir)

    # Remoção de sentinelas/impossíveis
    long["value"] = clean_impossibles(long["value"])

    # Limpeza de linhas inválidas
    long = long.dropna(subset=[TIMESTAMP_COL, "resource"])
    long = long[~long["resource"].eq("")]

    # Agregação por segundo (mediana)
    long["_sec"] = long[TIMESTAMP_COL].dt.floor("1S")
    per_sec = long.groupby(["_sec", "resource"])["value"].median().unstack("resource")
    per_sec.index.name = TIMESTAMP_COL
    per_sec = per_sec.sort_index()

    # Reamostra por AGG_FREQ com regras por coluna
    agg = _agg_map_for_columns(list(per_sec.columns.astype(str)))
    per_step = per_sec.resample(AGG_FREQ).agg(agg)

    # Escolhe a coluna de RPM e cria coluna 'rpm'
    rpm_col_guess = pick_rpm_column(per_step.columns)
    if rpm_col_guess is None:
        raise RuntimeError(
            "Não foi possível identificar uma coluna de RPM (ex.: Eng_RPM)."
        )
    per_step[rpm_col_guess] = per_step[rpm_col_guess]  # garante existência
    per_step[RPM_COL] = per_step[rpm_col_guess]

    # Suavização leve + interpolação do RPM
    if ROLL_MEDIAN and ROLL_MEDIAN > 1:
        per_step[RPM_COL] = (
            per_step[RPM_COL].rolling(ROLL_MEDIAN, min_periods=1, center=True).median()
        )
    per_step[RPM_COL] = per_step[RPM_COL].interpolate(limit_direction="both")

    curated = per_step.reset_index()
    out_path = curated_dir / "itu_693_curated.csv"
    curated.to_csv(out_path, index=False)
    print(f"[OK] Série filtrada salva em: {out_path}")
    return out_path


def main():
    ap = argparse.ArgumentParser(
        description="Curadoria EXATA (run_filter) para ITU-693."
    )
    ap.add_argument(
        "--input-dir",
        default=str(DATA_IN),
        help="Diretório com CSVs brutos (formato long ou wide).",
    )
    ap.add_argument(
        "--out-dir", default=str(DATA_OUT), help="Diretório de saída para o curated."
    )
    args = ap.parse_args()
    run_filter(curated_dir=Path(args.out_dir), input_dir=Path(args.input_dir))


if __name__ == "__main__":
    main()
