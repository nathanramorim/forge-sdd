# feat-119-01d: `forge queue merged` aceita task com estado defasado, com aviso

**Iniciativa:** 119-encerramento-automatico
**Origem:** `fix-119-01` (`fixes/fix-119-01-encerramento-de-entrega-concluida.md`), item 16 do Comportamento esperado (seção D)
**Status:** spec aprovada (Aprovação da spec da fix em 01/12/2026)
**Tamanho:** S
**Depende de:** nenhuma

## Objetivo

O que a reconciliação não acha precisa de uma saída manual. Hoje `forge queue merged <task> --pr N` recusa o lote inteiro se alguma task não estiver `approved` (`MarcarMesclada`), e foi por isso que o dono teve de editar 103 tasks à mão no #371. Esta feature aceita também `queued`, `review_pending` e `completed`, com um aviso por task, e mantém a recusa para `running` e `blocked`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): regra em `internal/queue/mesclada.go`; o comando em `cmd/forge-sdd/queue.go` só imprime os avisos.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/queue/mesclada.go` | `MarcarMesclada` devolve também os avisos; aceita `queued`, `review_pending`, `completed` |
| `cmd/forge-sdd/queue.go` | `queueMergedCmd` imprime os avisos; texto do `Long` atualizado |

### Contrato

```go
func MarcarMesclada(dir, iniciativa string, taskIDs []string, pr int, mergedAt time.Time) (int, []string, error)
```

- Aceitos: `approved` (sem aviso), `queued`, `review_pending`, `completed` (aviso `<task>: estado local defasado (<status> → merged, PR #N informado à mão)`).
- Recusados: `running` e `blocked` recusam o lote inteiro sem gravar nada, com erro que cita task, iniciativa e status (`COD-03`). Task desconhecida continua erro.
- `merged` é terminal e idempotente. `--pr` segue obrigatório com VCS github e proibido com VCS nenhum.
- Não chama `gh`: confia no número (a reconciliação confirma depois).

## Decisões do projeto aplicadas

- **ADR-0012:** task concluída não regride; `merged` é terminal.
- **ADR-0015:** grava na raiz principal, sob `travarFila`.
- **fix-104-20:** `merged` com PR e `merged_at` como hoje.
- `COD-03` (erro que diz o que fazer), `SEG-01` (saída saneada com `saneado`).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Marcar mesclada | `queue.MarcarMesclada` | só `approved` | estender | saída manual |
| Gravação atômica | `gravarMesclada`, `aplicarEmTasks` | serve | reusar | sem nova escrita |
| Aviso de defasado | `Reconciliar` (mesmo texto) | serve | reusar o formato | uma linguagem só |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-11`, `COD-01`, `COD-03`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-07`, `TST-01`, `TST-03`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/queue -list 'TestQueueMergedAceitaDefasadaComAviso' | grep -F 'TestQueueMergedAceitaDefasadaComAviso'
# negativo: running e blocked recusam o lote sem gravar
go test ./internal/queue -list 'TestQueueMergedRecusaRunningEBlocked' | grep -F 'TestQueueMergedRecusaRunningEBlocked'
go test ./internal/queue -run 'Mesclada|QueueMerged' -count=1
go test ./cmd/forge-sdd -run 'QueueMerged' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestQueueMergedRecusaRunningEBlocked` monta um lote com uma task `queued` e outra `running` e falha se qualquer uma das duas mudar no `queue.json` (comparação byte a byte) ou se o erro não citar a task, a iniciativa e o status.
