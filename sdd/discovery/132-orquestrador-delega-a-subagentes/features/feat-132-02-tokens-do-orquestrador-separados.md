# feat-132-02: tokens do orquestrador separados na telemetria

**Iniciativa:** 132-orquestrador-delega-a-subagentes
**Origem:** 132 RN-8 (`plan.md`, onda 1)
**Status:** aprovada em 06/12/2026 (spec mesclada em d3012b8)
**Tamanho:** P
**Depende de:** nenhuma

## Objetivo

`forge session record --transcricao auto` soma hoje a sessão principal e os subagentes num único total. Para medir quanto o orquestrador gasta por delegação sem quebrar leitores antigos, esta feature separa o uso da sessão principal dos subagentes em `usoDaTranscricao` e grava o campo opcional `orquestrador: {tokens_input, tokens_output, tokens_cache_read, delegacoes}` em `SessionMetrics` (com `delegacoes` lido do estado de `forge pipeline delegacao listar`), mantendo os totais gerais inalterados.

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende `internal/monitor` e `cmd/forge-sdd/session_transcricao.go`, sem pacote novo e com retrocompatibilidade total para registros existentes.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/monitor/session_record.go`, `internal/monitor/transcricao.go` | campo opcional `Orquestrador` em `SessionMetrics`; leitura separada da sessão principal vs `subagents/*.jsonl` |
| `cmd/forge-sdd/session_transcricao.go` | preenche `orquestrador` com tokens apenas da sessão principal e contagem de delegações; `--dry-run` segue sem gravar (`ARQ-05`) |
| `sdd/.metrics/schema.json` (+ template se aplicável) e testes | valida o objeto opcional `orquestrador` e testa registros antigos |

## Decisões do projeto aplicadas

- **132 RN-8:** medir antes de afirmar, preservando totais somados para retrocompatibilidade.
- **DUP-01:** telemetria e leitura de transcrição permanecem exclusivamente em `internal/monitor`.
- **ARQ-05:** `forge session record --dry-run` não grava nada no disco.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Leitura de transcrição e subagentes | `internal/monitor/transcricao.go`, `cmd/forge-sdd/session_transcricao.go` | soma principal e `subagents/*.jsonl` | **estender** | devolver principal separado dos subagentes (`DUP-01`) |
| Contrato de telemetria | `internal/monitor/session_record.go` (`SessionMetrics`) | campos totais da sessão | **estender** | adicionar campo opcional `orquestrador` |
| Estado de delegações | `internal/pipeline/delegacoes.go` (126-02) | lista delegações da iniciativa | **reusar** | preenche `orquestrador.delegacoes` (`DUP-01`) |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`DUP-01`, `DUP-02`, `ARQ-01`, `ARQ-05`, `ARQ-11`, `TST-03`, `TST-04`.

Rules: `sdd-reuso-e-duplicacao`, `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./cmd/forge-sdd -run '^TestTranscricaoSeparaOrquestradorDosSubagentes$' -count=1
go test ./internal/monitor -run '^TestRegistroAntigoSemOrquestradorContinuaLido$' -count=1
# negativo: subagente não entra no número do orquestrador
go test ./cmd/forge-sdd -list '^TestTranscricaoSeparaOrquestradorDosSubagentes$' | grep -x TestTranscricaoSeparaOrquestradorDosSubagentes >/dev/null
go test ./cmd/forge-sdd -run '^TestTranscricaoSeparaOrquestradorDosSubagentes$' -count=1
go test ./internal/monitor -count=1
```

**Testes negativos obrigatórios (`TST-03`):** `TestTranscricaoSeparaOrquestradorDosSubagentes` falha se tokens de `subagents/*.jsonl` entrarem em `orquestrador.tokens_input` ou `orquestrador.tokens_output`, ou se `--dry-run` gravar arquivo; `TestRegistroAntigoSemOrquestradorContinuaLido` falha se sessão antiga sem o campo `orquestrador` deixar de decodificar.
