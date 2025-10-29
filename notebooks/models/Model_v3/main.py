import os
import pandas as pd
from fastapi.exceptions import HTTPException
from uvicorn import run
from fastapi import FastAPI, File, UploadFile
import shutil
import hashlib
from typing import Annotated
from uuid import uuid4
from pathlib import Path
from scripts.curate import curate
from scripts.onnx_predict import predict
from scripts.train_onnx import train

# upload em streaming para não estourar memória
CHUNK_SIZE = 4 * 1024 * 1024  # 4MB

app = FastAPI()


def _ensure_dirs() -> None:
    Path("./uploads").mkdir(parents=True, exist_ok=True)
    Path("./curated").mkdir(parents=True, exist_ok=True)
    Path("./model").mkdir(parents=True, exist_ok=True)


async def _save_upload_stream(file: UploadFile, dst_dir: Path) -> Path:
    """
    Salva UploadFile em streaming (chunks) para disco, evitando ler tudo em memória.
    Preserva extensão conhecida (.csv, .txt); se não houver, usa .csv.
    """
    ext = Path(file.filename or "").suffix.lower() or ".csv"
    if ext not in [".csv", ".txt"]:
        ext = ".csv"
    dst = dst_dir / f"{uuid4()}{ext}"

    # tenta usar o buffer subjacente (mais rápido p/ arquivos grandes)
    try:
        file.file.seek(0)
        with open(dst, "wb") as out:
            shutil.copyfileobj(file.file, out, length=CHUNK_SIZE)
    except Exception:
        # fallback assíncrono em chunks
        with open(dst, "wb") as out:
            while True:
                chunk = await file.read(CHUNK_SIZE)
                if not chunk:
                    break
                out.write(chunk)
    finally:
        try:
            await file.close()
        except Exception:
            pass

    return dst


@app.post("/predict")
async def predict_api(
    files: Annotated[list[UploadFile], File(description="Multiple files")],
    model: str,
):
    if not Path(f"./model/{model}.onnx").exists():
        return HTTPException(status_code=404, detail="File not found")

    _ensure_dirs()

    # salva uploads em streaming com extensão
    for file in files:
        await _save_upload_stream(file, Path("./uploads"))

    # curadoria em ./uploads -> ./curated
    curate(input_dir="./uploads/", output_dir="./curated/")

    # limpa uploads
    shutil.rmtree("./uploads/", ignore_errors=True)

    # inferência ONNX
    prediction_file = predict(
        curated_dir="./curated/itu_curated.csv", model="./model/modelo.onnx"
    )
    model_hash = hashlib.md5(open(f"./model/{model}.onnx", "rb").read()).hexdigest()

    # lê CSV de predições como string
    prediction = open(prediction_file, "r").read()

    # limpa curated e arquivo de saída
    shutil.rmtree("./curated/", ignore_errors=True)
    try:
        os.remove(prediction_file)
    except FileNotFoundError:
        pass

    return {"prediction": prediction, "model": {"hash": model_hash, "name": model}}


@app.post("/predict-friendly")
async def predict_friendly_api(
    files: Annotated[list[UploadFile], File(description="Multiple files")],
    model: str,
):
    if not Path(f"./model/{model}.onnx").exists():
        return HTTPException(status_code=404, detail="File not found")

    _ensure_dirs()

    # salva uploads em streaming com extensão
    for file in files:
        await _save_upload_stream(file, Path("./uploads"))

    # curadoria em ./uploads -> ./curated
    curate(input_dir="./uploads/", output_dir="./curated/")

    # limpa uploads
    shutil.rmtree("./uploads/", ignore_errors=True)

    # inferência ONNX
    prediction_file = predict(
        curated_dir="./curated/itu_curated.csv", model="./model/modelo.onnx"
    )
    # limpa curated e arquivo de saída
    shutil.rmtree("./curated/", ignore_errors=True)

    model_hash = hashlib.md5(open(f"./model/{model}.onnx", "rb").read()).hexdigest()

    # lê CSV de predições como string
    prediction = pd.read_csv(prediction_file).to_dict(orient="records")

    # pega a fileira com maior "timestamp" do csv
    prediction = sorted(prediction, key=lambda x: x.get("timestamp", ""), reverse=True)[
        0
    ]

    try:
        os.remove(prediction_file)
    except FileNotFoundError:
        pass

    return {"prediction": prediction, "model": {"hash": model_hash, "name": model}}


@app.post("/train")
async def train_api(
    files: Annotated[list[UploadFile], File(description="Multiple files")],
    model: str,
) -> dict:
    _ensure_dirs()

    # salva uploads em streaming com extensão
    for file in files:
        await _save_upload_stream(file, Path("./uploads"))

    # curadoria em ./uploads -> ./curated
    curate(input_dir="./uploads/", output_dir="./curated/")

    # remove uploads
    shutil.rmtree("./uploads/", ignore_errors=True)

    # treino retorna métricas (JSON)
    metrics = train(curated_dir="./curated/itu_curated.csv", out_name=f"{model}.onnx")

    # copia artefatos para ./model (usado pela rota /predict e hash)
    src_dir = Path("./notebooks/models/Model_v3/model")
    dst_dir = Path("./model")
    try:
        for name in [
            f"{model}.onnx",
            f"{model}.features.json",
            f"{model}.metrics.json",
        ]:
            src = src_dir / name
            if src.exists():
                shutil.copy2(src, dst_dir / name)
    except Exception:
        # não falhe o endpoint só por falha de cópia; as métricas já foram geradas
        pass

    # limpa curated
    shutil.rmtree("./curated/", ignore_errors=True)

    model_hash = hashlib.md5(open(f"./model/{model}.onnx", "rb").read()).hexdigest()

    return {"metrics": metrics, "model": {"hash": model_hash, "name": model}}


if __name__ == "__main__":
    run(
        app="main:app",
        host="0.0.0.0",
        port=8005,
        log_level="info",
        reload=True,
    )
