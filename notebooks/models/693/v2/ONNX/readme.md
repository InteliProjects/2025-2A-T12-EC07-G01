# ITU-693 - Inferência ONNX (curadoria + predição)

Pacote mínimo para usar **somente** o modelo ONNX gerado no notebook e dois scripts de linha de comando:

1. **Curadoria** dos CSVs brutos em formato *long* ou *wide* → `curated` (formato *wide*) com **a mesma pipeline do notebook**.
2. **Predição** via **ONNX Runtime** reproduzindo a etapa de predição do notebook (sem análises extras).

> **Pré-requisito exportado do treino (disponível hoje):**
>
> * `modelo_693.onnx` - modelo exportado pelo notebook.
>
> **Opcional (não gerado hoje):**
>
> * `features.json` - ordem exata das features usadas no treino.
>   Os scripts **não exigem** esse arquivo; se ele existir (ex.: `models\modelo_693.features.json`), as colunas do `curated` serão alinhadas com as do treino.

---

## Estrutura de pastas (recomendada)

```
onnx/
├─ model/
│  └─ modelo_693.onnx          # modelo exportado do notebook
├─ scripts/
│  ├─ curate_693_exact.py      # curadoria
│  └─ onnx_predict_693.py      # inferência ONNX
├─ data/
│  ├─ input/                   # CSVs brutos (long ou wide)
│  └─ curated/                 # CSV(s) curados (saída da curadoria)
├─ artifacts/
│  └─ predictions/             # saídas de predição (CSV)
└─ requirements.txt
```

---

## Ambiente (Windows / PowerShell)

```powershell
python -m venv .venv
.venv\Scripts\Activate.ps1
pip install -r requirements.txt
```

---

## 1) Curadoria

Script: `scripts\curate_693_exact.py`

**O que faz (idêntico ao notebook)**

* Lê **todos** os CSVs em `data\input` (ou diretório informado) - aceita *long* ou *wide*.
* Converte wide→long quando necessário; normaliza nomes de recursos (`clean_name`).
* Remove sentinelas/impossíveis (`2147483647`, `-2147483648`, `4294967295`, `65535`, e `|x| ≥ 2e9`).
* Agrega por **segundo** (mediana por recurso).
* **Reamostra em 120s** com regras por coluna:

  * Flags/estados (`stop`, `man`, `auto`, `status`, `alarm`…): **max**
  * Contínuos: **median**
* Detecta a coluna de RPM (prioridade: `eng_rpm`, `engine_rpm`, `rpm`, `rotacao`…), cria a coluna **`rpm`**:

  * Suaviza com **mediana rolante 3** (centralizada).
  * **Interpolação** de `rpm` nos dois sentidos.
* Mantém as demais colunas conforme reamostragem (não descarta colunas totalmente NaN).
* Salva em `data\curated\itu_693_curated.csv`.

**Comando - PowerShell (multilinha com acento grave \`):**

```powershell
python scripts\curate_693_exact.py `
  --input-dir data\input `
  --out-dir data\curated
```

---

## 2) Inferência (ONNX Runtime)

Script: `scripts\onnx_predict_693.py`

**O que faz (paridade com o notebook)**

* Lê `data\curated\itu_693_curated.csv` e filtra `rpm` finito.
* Seleciona **apenas colunas numéricas** e adiciona **`drpm = np.gradient(rpm)`**.
* Imputação numérica por coluna: `interpolate` → `ffill/bfill` → `fillna(median)`; se a coluna for 100% NaN, vira `0.0`.
* **Robust scale** por coluna: `(x - mediana) / (1.4826 * MAD)` calculado **no próprio curated**; `MAD` com piso `1e-9`.
* **Alinhamento opcional de esquema**: se houver `model\features.json`:

  * Reordena as colunas, adiciona faltantes com `0.0` e descarta extras.
* **Sem schema**: o script garante compatibilidade com o ONNX descobrindo a dimensão esperada e **complementando** colunas faltantes com `0.0` (ou truncando, se houver colunas a mais), preservando o formato necessário para inferência.
* **Janelamento deslizante** com `SEQ_LEN = 60` (timestamp no **fim** da janela).
* Executa o ONNX, aplica sigmóide → `prob_drop`, e `flag_drop` pelo `threshold`.
* Salva `artifacts\predictions\predicoes_modelo_693.csv` com colunas: `timestamp`, `prob_drop`, `flag_drop`.

**Comando - PowerShell (multilinha com acento grave \`):**

```powershell
python scripts\onnx_predict_693.py `
  --curated data\curated\itu_693_curated.csv `
  --onnx model\modelo_693.onnx `
  --threshold 0.95
```

---

## Requirements

Conteúdo de `requirements.txt`:

```
onnxruntime>=1.17.0
pandas>=2.1.0
numpy>=1.26.0
python-dateutil>=2.8.2
```

> Esses pacotes cobrem curadoria e inferência.
> Não é necessário instalar `torch` para rodar o ONNX.

---

## Fluxo fim-a-fim (PowerShell)

**Curadoria**

```powershell
python scripts\curate_693_exact.py `
  --input-dir data\input `
  --out-dir data\curated
```

**Inferência**

```powershell
python scripts\onnx_predict_693.py `
  --curated data\curated\itu_693_curated.csv `
  --onnx model\modelo_693.onnx `
  --threshold 0.95
```
