# Critérios: 145 checklist que testa a qualidade dos requisitos, por foco

Base: `discovery.md` (RN-1 a RN-4) e `plan.md`. Base de comparação: Spec Kit 1.5.0 (`templates/commands/*.md`) e a `main` do forge-sdd no commit `ccfc970`.

## Restrições (Constitution)
- `FLX-01`: nada é implementado sem a spec aprovada (merge do dono).
- `DUP-10`: o texto do comando mora em `.agents/skills/`; os arquivos de `.claude/commands/` e dos outros agentes só apontam para ele.
- `TST-02`: mudança em template do scaffold atualiza testes e goldens no mesmo PR.
- `TST-03`: cada feature tem teste conforme e negativo.
- `ARQ-06`: a contagem sai como flag de comando existente (`forge status --checklists`).

## Modelo do módulo
**Enxuto** (`ARQ-11`): um prompt e uma função de contagem.

| Peça | Feature | Onde |
|---|---|---|
| Comando `/checklist` | 145-01 | `sdd-concepcao/references/checklist.md`, comando fino |
| Contagem de itens | 145-02 | `internal/gate/checklists.go`; `forge status --checklists` |

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR-0033 | o checklist não substitui a Aprovação da spec |

## O que já existe
| Procurei | Onde achei | Decisão |
|---|---|---|
| pasta da iniciativa | `sdd/discovery/<id>-<nome>/` | reusar, com `checklists/` |
| status da iniciativa | `forge status` | estender com a contagem |

## Dependências novas
Nenhuma biblioteca nova (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`DUP-10`, `ARQ-06`, `TST-02`, `TST-03`.

## Critérios de Aceitação

### Comportamento
- `/checklist seguranca` cria `checklists/seguranca.md` com `CHK001`.
- Segunda vez: continua do último número.
- `forge status --checklists` mostra abertos e marcados por arquivo.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` e `grep` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 145-01: comando /checklist
go test ./internal/scaffold -list 'TestScaffoldGeraComandoChecklist' | grep -F 'TestScaffoldGeraComandoChecklist'
test -f .agents/skills/sdd-concepcao/references/checklist.md
# negativo: itens sobre requisito, não código
grep -F 'nunca sobre o código' .agents/skills/sdd-concepcao/references/checklist.md
# 145-02: contagem de itens abertos
go test ./internal/gate -list 'TestChecklistsContaAbertosEMarcados' | grep -F 'TestChecklistsContaAbertosEMarcados'
go test ./internal/gate -list 'TestChecklistsSemPastaSaiVazio' | grep -F 'TestChecklistsSemPastaSaiVazio'
# negativo: item aberto é contado
go test ./internal/gate -run 'TestChecklistsContaAbertosEMarcados' -count=1
```
