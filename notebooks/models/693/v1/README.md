# Modelo ID693

Fluxo simples de **limpeza -> outliers -> rótulos por limites -> modelagem**.

## Estrutura

```
693/v1/
├─ data/
├─ config/
│  ├─ settings.json
│  └─ thresholds.json
├─ outputs/
└─ notebooks/
   └─ modelo_bombas_crispdm_automl.ipynb
```

## Como rodar

0. Mova-se para o root do modelo.

   ```
   cd src\notebooks\models\693\v1
   ```

1. Crie venv:

   * **Windows (PowerShell):**

     ```
     python -m venv venv
     venv\Scripts\Activate
     ```

   * **macOS/Linux:**

     ```
     python3 -m venv venv
     source venv/bin/activate
     ```

3. Instale dependencias:

   ```
   pip install -r requirements.txt
   python -m ipykernel install --user --name modelo1itu-venv
   ```

4. Ajuste `config/settings.json` (caminhos e empresa).
5. Abra o notebook e **Run All**.
