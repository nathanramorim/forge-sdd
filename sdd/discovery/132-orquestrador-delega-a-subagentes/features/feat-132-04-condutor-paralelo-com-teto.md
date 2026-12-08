# feat-132-04: condutor sobe workers em paralelo até o teto e branch por feature no dispatch

**Iniciativa:** 132-orquestrador-delega-a-subagentes
**Origem:** 132 RN-5, RN-6, D1, D2, D3, D8 (`plan.md`, onda 2)
**Status:** aprovada em 06/12/2026 (spec mesclada em d3012b8)
**Tamanho:** M
**Depende de:** feat-132-03

## Objetivo

O condutor (`internal/pipeline/condutor.go`) sobe hoje no máximo um worker por papel, e o `dispatch` usa a branch única da iniciativa. Com D1=sim e D8=sim aprovadas pelo dono, esta feature muda o padrão de `builder.max_parallel_tasks` para `2` (teto total de escritores simultâneos), faz o `dispatch` usar `BranchDaFeature` e a base da feature (principal, ou `-integracao` em `no-fim`) validadas por `ContratoDePRPorFeature.Validar` para jobs de feature do split, e permite ao condutor subir até `builder.max_parallel_tasks` workers `<papel>-<n>` enquanto houver jobs elegíveis de branches distintas — nunca dois na mesma branch. Inclui a ADR nova em `sdd/spec/adr/` que substitui a D-2 inteira da ADR-0034 e registra o desuso de D-4, D-5 e D-8 (`FLX-05`).

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende `internal/config/forge.go`, `internal/pipeline/condutor.go` e `internal/pipeline/dispatch.go`, mais a ADR arquitetural em `sdd/spec/adr/`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/config/forge.go` | padrão de `builder.max_parallel_tasks` passa a `2` (D1), mantendo faixa `1..8` |
| `internal/pipeline/dispatch.go` | job de feature do split usa `BranchDaFeature` e base da feature (`ContratoDePRPorFeature.Validar`, D8) |
| `internal/pipeline/condutor.go` | conta workers vivos do papel escritor contra `builder.max_parallel_tasks`, filtra branches já em execução/ocupadas e nomeia `<papel>-<n>` |
| `sdd/spec/adr/adr-0041-*.md` (próximo número livre no PR) e nota em `adr-0034-sessoes-sob-demanda-e-orquestrador.md` | substitui D-2 da ADR-0034 e marca D-4, D-5 e D-8 em desuso |

## Decisões do projeto aplicadas

- **132 D1, D2, D3 e D8:** teto padrão 2; 126-11 e 126-14 no backlog; `BranchDaFeature` no dispatch habilitando paralelismo dentro da mesma iniciativa.
- **ADR-0022 e ADR-0035:** uma branch por feature do split; base na principal ou na `-integracao` em `no-fim`.
- **Lição (97):** mudança que contraria decisão de ADR aprovada traz a nova ADR e a nota na ADR-0034 no mesmo PR (`FLX-05`).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Condutor em segundo plano | `internal/pipeline/condutor.go` (126-07) | sobe 1 worker por papel | **estender** | subir até `builder.max_parallel_tasks` em branches distintas (`DUP-01`) |
| Branch e contrato por feature | `internal/pipeline/pr_por_feature.go` (`BranchDaFeature`, `ContratoDePRPorFeature.Validar`) | usado no leque do chat | **reusar** | aplicar no `dispatch.go` (`DUP-01`) |
| Teto de paralelo | `builder.max_parallel_tasks` (`internal/config/forge.go`) | padrão 3 (1..8) | **estender** | padrão 2 como teto total de escritores, sem chave nova |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-01`, `FLX-02`, `FLX-05`, `DUP-01`, `DUP-02`, `ARQ-05`, `ARQ-11`, `TST-03`, `TST-04`.

Rules: `sdd-fluxo-e-portao`, `sdd-reuso-e-duplicacao`, `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./internal/pipeline -run '^(TestCondutorSobeAteOTetoDeEscritores|TestCondutorNuncaDoisNaMesmaBranch|TestDispatchUsaBranchDaFeature)$' -count=1
# negativo: acima do teto e mesma branch não sobem
go test ./internal/pipeline -list '^TestCondutorNuncaDoisNaMesmaBranch$' | grep -x TestCondutorNuncaDoisNaMesmaBranch >/dev/null
go test ./internal/pipeline -list '^TestCondutorSobeAteOTetoDeEscritores$' | grep -x TestCondutorSobeAteOTetoDeEscritores >/dev/null
```

**Testes negativos obrigatórios (`TST-03`):** `TestCondutorSobeAteOTetoDeEscritores` falha se o condutor subir o worker `N+1` ou gravar em `--dry-run`; `TestCondutorNuncaDoisNaMesmaBranch` falha se dois workers forem abertos para jobs da mesma branch; `TestDispatchUsaBranchDaFeature` falha se feature do split sair com `feat/<id>` em vez de `BranchDaFeature` ou violar `ContratoDePRPorFeature.Validar`.
