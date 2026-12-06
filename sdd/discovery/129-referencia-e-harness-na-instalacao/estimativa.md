# Estimativa de tokens: 129-referencia-e-harness-na-instalacao

**Data:** 2026-12-06
**Carimbo:** rascunho (pode ser regravada)
**Definição de token:** token = entrada+saída (o cache aparece em coluna própria, quando houver).
**Método:** percentis por interpolação linear, arredondados para inteiro.

| Spec | Tipo | Tamanho | Bytes | Critérios | Medição | n | Rótulo | Mediana | Faixa | Origem e nota |
|---|---|---|---|---|---|---|---|---|---|---|

**Total:** nenhuma feature com estimativa.
**Amostra:** 107 sessões usadas; descartadas 139 (resumo do archive 25, tokens zerados 83, valores inválidos 0, sem papel 25, ilegíveis 6); 22 feature(s) com sessões fora da célula por tamanho.

```json
{
  "versao": 1,
  "iniciativa": "129-referencia-e-harness-na-instalacao",
  "data": "2026-12-06",
  "congelada": false,
  "definicao_token": "token = entrada+saída (o cache aparece em coluna própria, quando houver)",
  "metodo_percentil": "percentis por interpolação linear, arredondados para inteiro",
  "frase_soma": "soma simples das faixas, não é intervalo de confiança",
  "amostra": {
    "usadas": 107,
    "descartadas": {
      "resumo": 25,
      "zeradas": 83,
      "sem_papel": 25,
      "invalidas": 0,
      "ilegiveis": 6
    },
    "features_fora_da_celula": 22,
    "inicio": "2026-07-13",
    "fim": "2026-12-02"
  },
  "features": [],
  "totais": [],
  "sem_estimativa": 0,
  "specs_ilegiveis": 0
}
```
