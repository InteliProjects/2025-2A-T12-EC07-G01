# Modelo 693 — Notebook Único (v2)

Este repositório contém um **notebook Jupyter (`modelo693_v2.ipynb`)** que executa todo o pipeline para prever **quedas bruscas de RPM** em bombas de água.
Não é necessário usar scripts externos: todo o fluxo está implementado dentro do notebook.

---

## Novidades da v2

- **Notebook renomeado:** `modelo693_v2.ipynb` (substitui o antigo `modelo693_1.ipynb`).
- **Feature `stop` incorporada** ao conjunto de entradas do modelo (quando disponível nos dados).
- **Gráfico _RPM × probabilidade_** atualizado (`rpm_vs_prob_overlay.png`) para facilitar inspeção visual.
- **Curadoria e carregamento robustos** de CSVs em `data/input/`, com detecção automática de esquema **longo** e conversão a partir de **wide**, quando necessário.
- **Parâmetros de threshold** consolidados para gerar `flag_drop` a partir de `prob_drop` (padrão: 0.95).

---

## Estrutura de pastas

```
notebook/
├─ modelo693_v2.ipynb          # Notebook principal (único)
├─ data/
│  ├─ input/                   # << Coloque aqui os CSVs brutos >>
│  └─ curated/                 # Série filtrada (gerada pelo notebook)
├─ artifacts/
│  ├─ figures/                 # Gráficos de treino, EDA, PR/ROC, overlay etc.
│  └─ predictions/             # Predições em CSV e relatórios auxiliares
├─ models/
│  ├─ modelo_693.onnx          # Modelo treinado em ONNX
│  └─ modelo_693.pt            # Pesos do modelo treinado
├─ requirements.txt
└─ README.md
```

> **Observação:** as pastas são criadas automaticamente quando o notebook roda com sucesso.

---

## Ambiente (venv) e dependências

### Windows (PowerShell)

```powershell
python -m venv venv
.venv\Scripts\Activate
python -m pip install --upgrade pip
pip install -r requirements.txt
```

### Linux / macOS (bash/zsh)

```bash
python3 -m venv venv
source venv/bin/activate
pip install -r requirements.txt
```

> **Compatibilidade:** Python 3.10 a 3.12. Para **GPU NVIDIA**, consulte a seção de CUDA abaixo.

---

## Selecionar o Kernel no VSCode

1. Abra `modelo693_v2.ipynb`.
2. No canto superior direito do VSCode, selecione o **Kernel** que aponta para o seu `venv`.
3. Se não aparecer, rode:

   ```powershell
   python -m ipykernel install --user --name=venv --display-name "Python (venv)"
   ```

---

## Como rodar o notebook

1. Coloque seus CSVs brutos em `data/input/`.
   **Formato esperado (longo):** colunas como `timestamp`, `resource` (ou `sensor`/`variavel`), `value` (ou `valor`/`reading`) e, quando houver, colunas como `motor_pump`/`asset`/`machine` e `stop`.

2. Abra `modelo693_v2.ipynb` e execute as células em ordem.

3. O notebook executa:
   - **Curadoria e padronização** dos dados (detecção de esquema + limpeza).
   - **EDA** e gráficos exploratórios.
   - **Treinamento** do modelo (RNN/GRU específica para a **Bomba 693**).
   - **Predição** com geração de `prob_drop` e `flag_drop` (por threshold).
   - **Exportação de artefatos**, incluindo curvas de treino/validação, PR/ROC, histogramas e overlay RPM × prob.

---

## Saídas principais

- **Modelo treinado:** `models/modelo_693.pt`
- **Predições (CSV):** `artifacts/predictions/predicoes_modelo_693.csv`
  Colunas:
  - `timestamp`: marca temporal da janela de previsão
  - `prob_drop`: probabilidade prevista de **queda brusca de RPM** nos próximos `LEAD_STEPS`
  - `flag_drop`: rótulo binário gerado via threshold (1 se `prob_drop ≥ PRED_THRESHOLD`, caso contrário 0)
- **Gráficos** em `artifacts/figures/`, incluindo (entre outros):
  - `training_curve.png` — perdas de treino e validação
  - `lr_curve.png` — evolução da learning rate (se aplicável)
  - `val_pr_curve.png`, `val_roc_curve.png`, `val_prob_hist.png`
  - `eda_rpm_temporal.png`, `eda_topvariance_temporal.png`, `eda_completude_por_sensor.png`, `eda_hist_topvars.png`
  - `rpm_vs_prob_overlay.png` — **RPM × probabilidade de queda**
  - `val_pr_curve_threshold_markers.png`, `val_threshold_bars.png`
  - `val_threshold_compare.csv` — métricas por threshold

---

## Parâmetros importantes (dentro do notebook)

> Os nomes podem variar levemente conforme a célula, mas os conceitos abaixo são mantidos.

- `TIMESTAMP_COL`, `RPM_COL`, `STOP_COL` (se existir): nomes das colunas base.
- `SEQ_LEN`: tamanho da janela temporal usada pelo modelo (em passos).
- `LEAD_STEPS`: horizonte de previsão (quantos passos à frente a queda é avaliada).
- `PRED_THRESHOLD`: threshold para converter `prob_drop` → `flag_drop` (padrão: **0.95**).
- **Feature `stop`:** quando presente nos brutos, é incorporada como **feature adicional** (0/1) nos tensores de entrada, para que o modelo **não confunda paradas por comando** com **quedas de RPM anômalas**.

---

## O que é `prob_drop`?

`prob_drop` é a **probabilidade prevista** de ocorrência de uma **queda brusca de RPM** no horizonte `LEAD_STEPS` após o `timestamp` avaliado.
O valor vai de 0 a 1. Para facilitar operação, o notebook também gera `flag_drop`, aplicando um threshold (`PRED_THRESHOLD`, padrão 0.95):

- Se `prob_drop ≥ 0.95` → `flag_drop = 1`
- Caso contrário → `flag_drop = 0`

O threshold pode ser ajustado conforme o **trade‑off** desejado entre **alertas perdidos (FN)** e **falsos positivos (FP)**. Relatórios em `artifacts/figures/` ajudam a calibrar esse valor.

---

## (Opcional) Usar GPU NVIDIA (CUDA)

Se quiser acelerar o treino em GPU (caso possua NVIDIA), instale o PyTorch com CUDA 12.1 **no mesmo venv**:

```bash
pip install torch torchvision torchaudio --index-url https://download.pytorch.org/whl/cu121
```

Depois, verifique no Python:

```python
import torch
print(torch.cuda.is_available())
print(torch.cuda.get_device_name(0))
```

Se aparecer `True` e o nome da sua GPU, o treino usará GPU automaticamente. Caso contrário, o notebook roda em **CPU**.
