# feat-132-05: `forge up` abre só o orquestrador e o condutor

**Iniciativa:** 132-orquestrador-delega-a-subagentes
**Origem:** 132 Jornada alvo 1, Destino da 126-12 (`plan.md`, onda 2)
**Status:** aprovada em 06/12/2026 (spec mesclada em d3012b8)
**Tamanho:** P
**Depende de:** feat-132-04

## Objetivo

`forge up` ainda abre três janelas fixas (`Discovery`, `Builder` e `Reviewer`). Esta feature faz `forge up` abrir por padrão apenas a sessão do orquestrador (agente `lider` com a reference do orquestrador) e subir `forge pipeline observar` em segundo plano, mantendo `--todas` com as três sessões atuais por uma versão menor (ADR-0034 D-1). Com a 131-03 já na `main`, quando a Discovery é delegada ela recebe `config.DelegatedArgs(cli)` (a sessão interativa do dono segue com instruções completas). Atualiza `docs/pipeline.md` e `.forge/LEIA-ME.md` (+ template) no mesmo PR.

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende `cmd/forge-sdd/up.go`, `internal/pipeline/launcher.go` e documentação/templates, sem subcomando raiz novo (`ARQ-06`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `cmd/forge-sdd/up.go`, `internal/pipeline/launcher.go` | modo padrão abre só orquestrador + condutor (`forge pipeline observar`); flag `--todas` mantém as 3 sessões; `--dry-run` lista sem efeito colateral (`ARQ-05`); reusa `config.DelegatedArgs` na Discovery delegada |
| `docs/pipeline.md`, `.forge/LEIA-ME.md`, `internal/scaffold/templates/.forge/LEIA-ME.md.tmpl` (+ golden) | documenta entrada única pelo orquestrador e `--todas` |
| `cmd/forge-sdd/up_*_test.go` | `TestUpAbreSoOrquestradorECondutor` e cobertura de `--todas` e `--dry-run` |

## Decisões do projeto aplicadas

- **ADR-0034 D-1 e ADR da 132-04:** entrada única pelo orquestrador com condutor em segundo plano; `--todas` preservado na transição.
- **Colisão com a 131 (131-03 já na `main`):** reusa `config.DelegatedArgs` e mantém o preflight antes da abertura.
- **Nota de coordenação com a 130-10 (D-13 do PR #435):** se a 130-10 já estiver mesclada na `main` na hora da construção, preservar as mensagens dos 3 painéis no modo `--todas` e acrescentar a opção do orquestrador no passo 3 ("Onde abrir as sessões?") do menu.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Lançador de sessões | `internal/pipeline/launcher.go`, `cmd/forge-sdd/up.go` | abre 3 sessões fixas | **estender** | padrão abre só orquestrador + condutor; `--todas` abre as 3 (`DUP-01`) |
| Condutor em segundo plano | `forge pipeline observar` (`cmd/forge-sdd/pipeline_observar.go`, 126-07) | processo Go sem LLM | **reusar** | iniciado em segundo plano pelo `forge up` (`DUP-01`) |
| Flags delegadas por CLI | `config.DelegatedArgs` (`internal/config/forge_profiles.go`, 131-03) | `--no-custom-instructions` no Copilot | **reusar** | aplicar à Discovery quando delegada (`DUP-01`) |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `DUP-01`, `DUP-02`, `COD-04`, `COD-05`, `TST-02`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./cmd/forge-sdd -run '^TestUpAbreSoOrquestradorECondutor$' -count=1
# negativo: sem --todas nenhuma janela de papel é listada e --dry-run não sobe processo nem grava
go test ./cmd/forge-sdd -list '^TestUpAbreSoOrquestradorECondutor$' | grep -x TestUpAbreSoOrquestradorECondutor >/dev/null
go test ./cmd/forge-sdd -run '^TestUpAbreSoOrquestradorECondutor$' -count=1
go test ./internal/pipeline -count=1
```

**Testes negativos obrigatórios (`TST-03`):** `TestUpAbreSoOrquestradorECondutor` falha se `forge up --dry-run` sem `--todas` listar janela de Builder ou Reviewer, ou se criar arquivo/processo em `--dry-run`.
