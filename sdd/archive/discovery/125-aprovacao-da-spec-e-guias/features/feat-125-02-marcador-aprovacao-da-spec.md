# feat-125-02 — Marcador `Aprovação da spec:` com leitura do legado

**Depende de:** feat-125-01. **Tamanho:** `M`. **Status:** `spec`

## Objetivo
O `status.md` passa a receber `Aprovação da spec: aprovada|ajustar|pendente`. O código lê o novo e o antigo `Gate 1: aprovado|ajustar|pendente`. As mensagens do CLI usam o nome novo.

## Modelo do módulo
**Enxuto** (`ARQ-11`): só `internal/pipeline`.

## Escritas aceitas (decisão do dono, 29/11/2026)
Para os dois rótulos e para `aprovada`/`aprovado`/`ajustar`/`pendente` (ajuste ignorado não pode liberar a aprovação abaixo), além das que já valiam: `por <quem>`; data `DD/MM/AAAA` ou `AAAA-MM-DD` logo após o valor; a mesma data após hífen ou meia-risca entre espaços; negrito em volta da linha inteira, com ou sem texto depois. Lixo vizinho (`aprovada-sim`, `aprovadopelo`, `pelo-menos`) segue recusado.

## Decisões do projeto aplicadas
- `DUP-01` e `DUP-06`: `goal.go` deixa a regex própria (`gate1Re`) e usa `LeGate1DoStatus`.
- `TST-03`: casos novo, legado e lixo (`aprovada-sim` não aprova).
- `COD-04`: nada de código morto do marcador antigo; ele vira só leitura.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| marcador | `internal/pipeline/gate1_marcador.go` | constantes, `gate1LinhaRe`, `LinhaDoMarcador` | **estender** | casa única |
| regex duplicada | `internal/pipeline/goal.go` `gate1Re` | segunda leitura | **reusar** `LeGate1DoStatus` | `DUP-06` |
| mensagens | `split.go`, `volta_da_spec.go`, `goal.go`, `prompt.go` | "Gate 1" | **estender** | texto |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`sdd-reuso-e-duplicacao`: `DUP-01`, `DUP-06`. `sdd-codigo-e-testes`: `COD-02`, `COD-04`, `TST-01`, `TST-03`.

## Critérios de Aceitação Executáveis
- `go test ./internal/pipeline/...`
- `go vet ./...`
