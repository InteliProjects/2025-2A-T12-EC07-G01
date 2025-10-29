# ITU – Curadoria, Treino e Inferência (ONNX)

Pipeline completo com três etapas:

1. **Curadoria** dos CSVs brutos em formato *long* ou *wide* → `curated` (formato *wide*) com a mesma pipeline do notebook.
2. **Treino** de um modelo **GRU** em PyTorch Lightning, exportando para **ONNX**.
3. **Inferência** via **ONNX Runtime**, reproduzindo a predição do notebook.

---

## Estrutura de pastas

```
notebooks/
├─ data/
│  ├─ output/
│  ├─ curated/
│  └─ input/
├─ models/
│  └─ Model_v3/
│     ├─ model/
│     ├─ scripts/
│     │  ├─ curate.py
│     │  ├─ onnx_predict.py
│     │  └─ train_onnx.py
│     ├─ readme.md
│     └─ requirements.txt
```

### Ambiente (Windows / PowerShell)

```powershell
python -m venv venv
venv\Scripts\Activate
pip install -r notebooks\models\Model_v3\requirements.txt
```

### 1) Curadoria

```powershell
python notebooks\models\Model_v3\scripts\curate.py `
  --input-dir notebooks\data\input `
  --out-dir notebooks\data\curated
```

Customizado (freq + suavização):

```powershell
python notebooks\models\Model_v3\scripts\curate.py `
  --input-dir notebooks\data\input `
  --out-dir notebooks\data\curated `
  --agg-freq 120S `
  --roll-median 3
```

### 2) Treino (Com Settings)

```powershell
python notebooks\models\Model_v3\scripts\train_onnx.py `
  --curated notebooks\data\curated\itu_curated.csv `
  --seq-len 288 `
  --horizon-steps 1440 `
  --abs-drop 150 `
  --rel-drop 0.10 `
  --epochs 15 `
  --batch-size 128 `
  --lr 1e-3 `
  --class-weight 1.0
```

### 3) Inferência (Com Settings)

```powershell
python notebooks\models\Model_v3\scripts\onnx_predict.py `
  --curated notebooks\data\curated\itu_curated.csv `
  --onnx notebooks\models\Model_v3\model\modelo.onnx `
  --threshold 0.80
```

---

## Estrutura de pastas (Pura/Original)

```
onnx/
├─ model/
│  └─ modelo.onnx          # modelo exportado pelo treino
├─ scripts/
│  ├─ curate.py      # curadoria
│  ├─ train_onnx.py        # treino + export ONNX
│  └─ onnx_predict.py      # inferência ONNX
├─ data/
│  ├─ input/                   # CSVs brutos (long ou wide)
│  └─ curated/                 # CSV(s) curados (saída da curadoria)
├─ artifacts/
│  └─ predictions/             # saídas de predição (CSV)
└─ requirements.txt
```

### Ambiente (Windows / PowerShell) – Default

```powershell
python -m venv .venv
.venv\Scripts\Activate
pip install -r requirements.txt
```

### 1) Curadoria

```powershell
python onnx\scripts\curate.py `
  --input-dir onnx\data\input `
  --out-dir onnx\data\curated
```

Customizado:

```powershell
python onnx\scripts\curate.py `
  --input-dir onnx\data\input `
  --out-dir onnx\data\curated `
  --agg-freq 120S `
  --roll-median 3
```

### 2) Treino

```powershell
python onnx\scripts\train_onnx.py `
  --curated onnx\data\curated\itu_curated.csv `
  --seq-len 120 `
  --horizon-steps 60 `
  --abs-drop 150 `
  --rel-drop 0.10 `
  --epochs 15 `
  --batch-size 128 `
  --lr 1e-3 `
  --class-weight 1.0
```

### 3) Inferência

```powershell
python onnx\scripts\onnx_predict.py `
  --curated onnx\data\curated\itu_curated.csv `
  --onnx onnx\model\modelo.onnx `
  --threshold 0.80
```

---

## Requirements

Conteúdo de `requirements.txt` unificado (treino + inferência):

```
# Núcleo numérico e dataframes
numpy>=1.26.0
pandas>=2.1.0
python-dateutil>=2.8.2

# Treinamento em PyTorch
torch
torchvision
torchaudio
lightning
torchmetrics

# Exportação e inferência ONNX
onnx
onnxruntime>=1.17.0
```

> Para **somente curadoria + inferência**, instale:
> `numpy`, `pandas`, `python-dateutil`, `onnx`, `onnxruntime`.
>
> Para **treinar**, é necessário também:
> `torch`, `lightning`, `torchmetrics`.

