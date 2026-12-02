# feat-111-06: comandos antigos ainda em uso (aba Depreciados)

**Iniciativa:** 111-painel-de-metricas
**Origem:** `plan.md`, tasks 111-08 e 111-09
**Repositório:** `forge-sdd-metricas` (privado). Os critérios rodam na raiz desse repositório.
**Status:** Aprovação da spec pendente (aguarda o repositório do painel); proposta no PR #383
**Tamanho:** S
**Depende de:** feat-111-01

## Problema

O registro de comandos depreciados entrou na 5.1.0 (105-07), mas o `depreciados.csv` deste repositório não existe: ninguém usou comando antigo. A aba tem fonte, mas pouco dado; por isso vem por último. Ela mostra onde o fluxo ainda usa `queue stations`, `queue handoff` ou `attach`, o substituto e a economia **estimada**.

## Regras de negócio

- RN-7: economia é estimativa rotulada, com método (`usos x (tokens do antigo - tokens do substituto)`, bytes / 4), faixa e `n`. Sem uso: "sem dado".
- Atalhos de barra (`/implement`, `/proxima-feature`) não geram linha: limite declarado na tela.
- CSV com célula iniciada por `=`, `+`, `@` ou `-` é tratado como texto.

## Modelo do módulo

**Enxuto** (`ARQ-11`): leitor do CSV e do catálogo; agregação simples.

## Decisões do projeto aplicadas

- **ADR-0021:** catálogo de depreciados e substitutos.
- **106-33b:** CSV seguro para planilha.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Registro de uso | `internal/deprecation/deprecation.go:29,117` (`RelPath`, `Registrar`; 105-07, #129) | entregue | ler o CSV |
| Estimativa de tokens por bytes | `internal/monitor/tokens.go` (`EstimateTokensFromBytes`) | entregue | copiar a regra |

## Dependências novas

Nenhuma.

## Rules e IDs da Constituição Aplicáveis

`DUP-01`, `SEG-01`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# raiz do repositório forge-sdd-metricas
go build ./... && go vet ./...
go test ./... -list 'TestDepreciadosPorComandoEAgente' | grep -F 'TestDepreciadosPorComandoEAgente'
go test ./... -list 'TestEconomiaRotuladaEstimada' | grep -F 'TestEconomiaRotuladaEstimada'
go test ./... -count=1
# negativo: fórmula no CSV vira texto e CSV ausente vira "sem dado"
go test ./... -list 'TestCelulaComFormulaViraTexto' | grep -F 'TestCelulaComFormulaViraTexto'
go test ./... -list 'TestCSVAusenteSemDado' | grep -F 'TestCSVAusenteSemDado'
go test ./... -run 'TestCelulaComFormulaViraTexto|TestCSVAusenteSemDado' -count=1
```

**Teste negativo (`TST-03`):** `TestCelulaComFormulaViraTexto` falha se `=HYPERLINK(...)` chegar a `data/` sem neutralizar. `TestCSVAusenteSemDado` falha se a aba mostrar zero em vez de "sem dado".
