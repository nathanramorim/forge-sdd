# feat-119-01a: critério único de concluída, regra do fix e classificação da iniciativa

**Iniciativa:** 119-encerramento-automatico
**Origem:** `fix-119-01` (`fixes/fix-119-01-encerramento-de-entrega-concluida.md`), itens 1 a 5 do Comportamento esperado (seção A)
**Status:** spec aprovada (Aprovação da spec da fix em 01/12/2026)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

Hoje há três critérios de "concluída": `pipeline.IsConcluded` aceita `completed`, `approved`, `merged` e `done`; `queue.Concluida` só `approved` e `merged`; e `pendingReason` lê o primeiro termo do `**Status:**` dos fixes em `fixes/`. Por isso nove iniciativas com a fila toda `merged` (80, 88, 97, 101, 104, 106, 115, 118, 124) não foram arquivadas, e as discoveries de backlog aparecem como ativas. Esta feature cria uma regra só para task, fix e iniciativa, usada por `status`, `archive` e `doctor`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): regras puras em `internal/queue` (task e fix) e em `internal/pipeline` (iniciativa). `internal/layout` não importa `queue` (`ARQ-02`), por isso a classificação mora no `pipeline`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/queue/mesclada.go` | `Concluida` aceita também os legados `completed` e `done` |
| `internal/queue/estado_do_fix.go` (novo) | `EstadoDoFix` e `EstadoFix` (função pura sobre o conteúdo da spec e os itens da fila) |
| `internal/pipeline/status_short.go` | `IsConcluded` delega a `queue.Concluida`; `initiativeActive` usa `ClassificarIniciativa` |
| `internal/pipeline/classificar.go` (novo) | `ClassificarIniciativa` → `concluida`, `backlog` ou `ativa` |
| `internal/pipeline/archive.go` | `pendingReason` usa `EstadoDoFix`; `ListArchiveCandidates` aceita sem fila com `Estado: concluida`; aviso do fix em rascunho levado junto |
| `cmd/forge-sdd/status.go` | linha `Backlog (N): …` e sugestão `N iniciativa(s) entregue(s), rode /archive` |
| `internal/doctor/fila.go` | avisos `iniciativa-entregue-nao-arquivada` e `fix-rascunho-em-iniciativa-entregue` |

### Contrato

```go
// internal/queue
type EstadoFix int // FixEntregue | FixRascunho | FixAprovadoSemFila | FixEmAndamento | FixPendenteNaFila
func EstadoDoFix(idCurto, conteudoSpec string, itens []QueueItem) (EstadoFix, string /* motivo */)

// internal/pipeline
func ClassificarIniciativa(dir, id string) (classe string /* concluida|backlog|ativa */, motivo string)
```

- **Fix com task na fila:** casa pelo tipo e pelo número com fronteira (`fix-101-01` casa `fix-101-01-alinhar-…`; `fix-10-01` não casa `fix-101-01`). A fila decide.
- **Dividido em features** (`split-feito` ou `split em feat-…` no `**Status:**`): entregue quando todas as features citadas estão concluídas na fila; feature citada e ausente = pendente.
- **Aprovado sem fila** (`Aprovação da spec: aprovada`, lida por `gate.EhLinhaDaAprovacao`, ou `**Status:**` com `aprovada`, `ready` ou "Gate 1 aprovado"): pendente, motivo `fix <id> aprovado e não enfileirado; rode /split-features ou marque done`.
- **Em andamento sem fila** (`implementado`, `review`): pendente.
- **Rascunho** (`spec` sem aprovação, "aguarda Gate 1", sem `**Status:**`): não segura. A pasta inteira vai para `sdd/archive` e o `archive` avisa `levou o fix <id> em rascunho; retome com /novo-fix se ainda valer` (decisão 3 do dono, 01/12).
- **Iniciativa:** `concluida` (fila com itens, todos concluídos, sem fix que segure; ou sem fila com `Estado: concluida` no `status.md`); `backlog` (sem fila ou fila vazia, sem `Estado: concluida`, sem fix que segure); `ativa` (o resto). `Estado: concluida` com item aberto na fila: `ativa`, com aviso de divergência, e não arquiva.
- Nunca arquiva sozinho: o `status` só sugere `/archive`.

## Decisões do projeto aplicadas

- **ADR-0012:** task concluída nunca regride (`SetTaskStatuses` continua usando `Concluida`).
- **ADR-0033:** o marcador da Aprovação da spec é lido pela casa única em `internal/gate`.
- **feat-105-05:** esconder concluída continua; muda o critério, não o comportamento.
- **Decisão 4 do gate de 23/11:** iniciativa sem fila conclui pela linha `Estado: concluida`.
- **Decisão 3 do dono (01/12):** fix em rascunho vai junto para o arquivo, com aviso.
- `ARQ-02` (sem ciclo `layout`↔`queue`), `DUP-01` (um critério), `COD-04` (sai a lista local de `IsConcluded` e `fixDoneStatuses`).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Critério de task concluída | `queue.Concluida`, `pipeline.IsConcluded` | divergentes | unificar | `DUP-01` |
| Fix pendente | `pendingReason`, `fixStatusRe`, `fixDoneStatuses`, `fixFileRe` | 1º termo do status; ID curto x longo | substituir | `queue.EstadoDoFix` |
| Leitura do marcador | `gate.EhLinhaDaAprovacao` | serve | reusar | ADR-0033 |
| Dependências da spec | `queue.ParseDependsOn` | serve para citar features | reusar | ler `feat-…` do split |
| Candidatas ao archive | `ListArchiveCandidates` | exige fila | estender | sem fila com `Estado: concluida` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-11`, `COD-01`, `COD-03`, `COD-04`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-07`, `TST-01`, `TST-03`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/queue -list 'TestConcluidaCriterioUnico' | grep -F 'TestConcluidaCriterioUnico'
go test ./internal/queue -list 'TestEstadoDoFix' | grep -F 'TestEstadoDoFix'
go test ./internal/pipeline -list 'TestClassificarBacklogAtivaConcluida' | grep -F 'TestClassificarBacklogAtivaConcluida'
go test ./internal/pipeline -list 'TestArchiveLevaFixRascunhoComAviso' | grep -F 'TestArchiveLevaFixRascunhoComAviso'
# negativo: ID vizinho não casa e divergência não arquiva
go test ./internal/queue -list 'TestEstadoDoFix_IDVizinhoNaoCasa' | grep -F 'TestEstadoDoFix_IDVizinhoNaoCasa'
go test ./internal/pipeline -list 'TestArchiveDivergenciaNaoArquiva' | grep -F 'TestArchiveDivergenciaNaoArquiva'
go test ./internal/queue -run 'TestConcluidaCriterioUnico|TestEstadoDoFix' -count=1
go test ./internal/pipeline -run 'TestClassificar|TestArchive|Concluded' -count=1
go test ./internal/doctor -run 'Entregue|Rascunho' -count=1
go test ./cmd/forge-sdd -run 'Status|Archive' -count=1
if grep -n 'fixDoneStatuses' internal/pipeline/archive.go; then exit 1; fi
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestEstadoDoFix` usa a tabela real das nove iniciativas (80, 97, 101 e 115 liberam; 88, 104, 106, 118 e 124 seguem presas, cada uma com o motivo esperado). `TestEstadoDoFix_IDVizinhoNaoCasa` falha se `fix-10-01` casar com `fix-101-01-*`. `TestArchiveDivergenciaNaoArquiva` falha se a pasta sair de `sdd/discovery` com `Estado: concluida` e item aberto na fila. `TestConcluidaCriterioUnico` falha se `IsConcluded`, `pendingReason` e o doctor discordarem em algum status da tabela.
