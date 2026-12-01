# feat-104-20a: status `merged` e `forge queue merged`

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-20` (`fixes/fix-104-20-status-merged-na-fila.md`), itens 1, 2 e 4 (compatibilidade de exibição) do Desenho
**Versão alvo:** 5.3.4-beta
**Status:** implementada (aguarda revisão)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

A fila passa a saber que o PR de uma task foi mesclado. Nasce o status `merged` (terminal, depois de `approved`), com os campos `PR` e `MergedAt` no item, e o comando `forge queue merged`, que o agente roda na raiz principal logo depois do merge. Os leitores que tratam `approved` como concluída passam a usar um predicado único, `queue.Concluida`, e `merged` aparece como concluída em todo lugar.

**Transição em duas etapas (decisão 3 do dono):** nesta feature a regra de dependência de `EligibleTasks` e de `EstadosDaFila` aceita `approved` **ou** `merged`, para não travar as filas antigas antes da reconciliação. A troca para só `merged` é da feat-104-20b.

## Modelo do módulo

**Enxuto** (`ARQ-11`): o conceito "estado da task na fila" já mora em `internal/queue`. A feature acrescenta um status, dois campos, dois predicados e uma função de escrita; `cmd/` só adapta um subcomando e duas flags. Sem pacote novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/queue/queue.go` | `:20`: nova constante `StatusMerged = "merged"`; `QueueItem` ganha `PR int` (`json:"pr,omitempty"`) e `MergedAt string` (`json:"merged_at,omitempty"`, RFC 3339); `:437` (`EligibleTasks`): a dependência libera com `queue.Concluida` (etapa transitória); `:553` (resumo): conta `merged` como concluída |
| `internal/queue/state.go` | `:33` (`allStatus`): aceita `merged`; `FeatureState` ganha `PR` e `MergedAt` e `saveItem` (`:252`) os preserva |
| `internal/queue/taskstatus.go` | `:43` (`SetTaskStatuses`) e `:56` (`BlockTasks`): não regridem `merged`, como já não regridem `approved` |
| `internal/queue/mesclada.go` (novo) | `Mesclada(status)`, `Concluida(status)` e `MarcarMesclada(dir, iniciativa, taskIDs, pr, mergedAt)` |
| `internal/queue/mesclada_test.go` (novo) | testes dos critérios |
| `internal/pipeline/handoff.go` | `:151-170` (`EstadosDaFila`): `merged` → `TaskMesclada`; `approved` segue como mesclada só nesta etapa, com comentário que aponta a 20b; `:223`: pula `queue.Concluida` |
| `internal/pipeline/status_live.go`, `status_short.go`, `archive.go` (`pendingReason`), `worktree_gc.go` | troca a comparação com `StatusApproved` por `queue.Concluida` |
| `internal/survey/queue_drilldown.go`, `internal/survey/task_detail.go`, `internal/monitor/tokens.go` | `merged` entra no mesmo caso de `approved` (via `queue.Concluida` onde o tipo permitir) |
| `cmd/forge-sdd/queue.go` | subcomando `merged <task-id>... [--pr <n>] [--iniciativa <id>] [--dir]`; `review --pr <n>` opcional grava `PR`; `:450` usa `queue.Concluida` |
| `cmd/forge-sdd/worker.go` | `:103` (`pr-opened`): grava `PR` nas tasks de `job.TaskIDs` |
| `cmd/forge-sdd/queue_merged_test.go` (novo) | `TestQueueMergedCmd_ExigePRNoGithub` |
| `internal/pipeline/status_live_test.go` | `TestStatusLive_MergedContaComoConcluida` |

### Contrato

```go
const StatusMerged = "merged"

// Mesclada é a única regra de "dependência mesclada" (DUP-01): só merged.
func Mesclada(status string) bool
// Concluida é a única regra de "concluída" para exibir, arquivar e liberar worktree: approved ou merged.
func Concluida(status string) bool

// MarcarMesclada grava merged, PR e MergedAt sob travarFila; idempotente.
// Aceita approved (e merged, sem mudança). Outro status: erro que cita o status atual.
func MarcarMesclada(dir, iniciativa string, taskIDs []string, pr int, mergedAt time.Time) (int, error)
```

### `forge queue merged`

- Roda na raiz principal do repositório, onde o Líder lê a fila. Várias tasks de um PR no mesmo comando.
- Iniciativa: `--iniciativa`; sem a flag, o prefixo numérico do task ID resolvido por `layout.ListInitiatives`. Não depende da branch atual.
- `--pr` obrigatório com VCS `github`; proibido com `nenhum` (merge local, `RN-25`).
- Não chama `gh` nem a rede: confia no número; a reconciliação (20b) confirma depois.
- **Ordem de transição:** `approved → merged`; `merged` é terminal.

## Decisões do projeto aplicadas

- **ADR-0012:** `SetTaskStatuses` sem regressão, estendida a `merged`.
- **ADR-0015:** o Líder, na raiz, grava `merged`; os worktrees não escrevem na fila da raiz.
- **ADR-0022:** esta feature tem a sua branch e o seu PR, a partir da principal.
- **Decisão 3 do dono (2026-12-01):** transição em duas etapas; aqui a dependência aceita `approved` ou `merged`.
- `ARQ-01`: domínio em `internal/queue`; `cmd/` só adapta. `ARQ-04`: só biblioteca padrão. `ARQ-06`: subcomando novo na CLI.
- `DUP-01`: `Mesclada` e `Concluida` são os únicos donos das regras; nenhum leitor compara com `StatusApproved` para "concluída".
- `COD-03`: erros de `MarcarMesclada` citam task, iniciativa e status atual.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Status de merge | `internal/queue/queue.go:20` | seis status, nenhum de merge | criar | `StatusMerged` |
| PR na task | `QueueItem`, `FeatureState` | não existe; só `bus.Job.PR` | criar | `PR`/`MergedAt` opcionais; filas antigas seguem válidas |
| Mudança em lote com trava | `internal/queue/taskstatus.go:66` `mutateTasks`, `trava.go:52` `travarFila` | serve | reusar | `MarcarMesclada` usa `mutateTasks` |
| Gravar respeitando `state/<sid>.json` | `internal/queue/state.go:252` `saveItem` | serve | reusar | preserva os campos novos |
| Iniciativa sem a branch | `layout.ListInitiatives` | serve | reusar | resolve pelo prefixo do task ID |
| PR do job | `cmd/forge-sdd/worker.go:103` `pr-opened`, `bus.UpdatePR` | grava só no job | estender | também grava `PR` nas tasks |
| Fix entregue no arquivamento | `internal/pipeline/archive.go:70` `fixDoneStatuses` | já aceita `merged` | manter | só `pendingReason` passa a usar `Concluida` |

## Dependências novas

`Nenhuma` (`ARQ-04`, `SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-06`, `ARQ-11`, `COD-01`, `COD-02`, `COD-03`, `COD-04`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `DUP-01`, `DUP-02`, `SEG-07`, `FLX-01`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/queue -list 'TestMarcarMesclada_ApprovedViraMerged' | grep -F 'TestMarcarMesclada_ApprovedViraMerged'
go test ./internal/queue -list 'TestConcluida_ApprovedEMerged' | grep -F 'TestConcluida_ApprovedEMerged'
go test ./internal/queue -run 'TestMarcarMesclada_ApprovedViraMerged|TestConcluida_ApprovedEMerged' -count=1
# negativo: só approved vira merged pela gravação imediata
go test ./internal/queue -list 'TestMarcarMesclada_RecusaForaDeApproved' | grep -F 'TestMarcarMesclada_RecusaForaDeApproved'
go test ./internal/queue -run 'TestMarcarMesclada_RecusaForaDeApproved' -count=1
# negativo: merged não regride
go test ./internal/queue -list 'TestSetTaskStatuses_NaoRegrideMerged' | grep -F 'TestSetTaskStatuses_NaoRegrideMerged'
go test ./internal/queue -run 'TestSetTaskStatuses_NaoRegrideMerged' -count=1
# negativo: sem --pr no github o comando recusa
go test ./cmd/forge-sdd -list 'TestQueueMergedCmd_ExigePRNoGithub' | grep -F 'TestQueueMergedCmd_ExigePRNoGithub'
go test ./cmd/forge-sdd -run 'TestQueueMergedCmd_ExigePRNoGithub' -count=1
# compatibilidade de exibição
go test ./internal/pipeline -list 'TestStatusLive_MergedContaComoConcluida' | grep -F 'TestStatusLive_MergedContaComoConcluida'
go test ./internal/pipeline -run 'TestStatusLive_MergedContaComoConcluida' -count=1
go run ./cmd/forge-sdd queue merged --help | grep -F -- '--pr'
go vet ./... && go test ./internal/queue ./internal/pipeline ./internal/survey ./internal/monitor ./cmd/forge-sdd -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestMarcarMesclada_RecusaForaDeApproved` monta a fila com `queued` e `review_pending`, chama `MarcarMesclada` e falha se o erro não citar o status atual ou se os bytes do `queue.json` mudarem. `TestSetTaskStatuses_NaoRegrideMerged` falha se `merged` virar `review_pending` ou `blocked`.
