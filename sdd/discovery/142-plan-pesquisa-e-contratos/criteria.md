# Critérios: 142 o plano registra a pesquisa e os contratos

Base: `discovery.md` (RN-1 a RN-3) e `plan.md`. Base de comparação: Spec Kit 1.5.0 (`templates/commands/*.md`) e a `main` do forge-sdd no commit `ccfc970`.

## Restrições (Constitution)
- `FLX-01`: nada é implementado sem a spec aprovada (merge do dono).
- `DUP-10`: o texto do comando mora em `.agents/skills/`; os arquivos de `.claude/commands/` e dos outros agentes só apontam para ele.
- `TST-02`: mudança em template do scaffold atualiza testes e goldens no mesmo PR.
- `TST-03`: cada feature tem teste conforme e negativo.
- `DUP-10`: orçamento de contexto (`P-24`) não pode estourar com as seções novas.

## Modelo do módulo
**Enxuto** (`ARQ-11`): duas seções de texto e um aviso no portão.

| Peça | Feature | Onde |
|---|---|---|
| `## Pesquisa` e `## Contratos` no modelo | 142-01 | `sdd-planejamento/SKILL.md`, `sdd-concepcao/SKILL.md`, template da spec |
| Aviso de contrato sem seção | 142-02 | `internal/gate/p32_contratos.go` |

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR-0022 (PR por feature) | a seção de contratos sai na spec da feature que muda o contrato |

## O que já existe
| Procurei | Onde achei | Decisão |
|---|---|---|
| pesquisa | texto livre nas discoveries (ex.: tabela de CLIs na 132) | padronizar |
| contratos | `criteria.md` da 132, bloco "Contrato do briefing" | padronizar como seção |
| checagem de plano | `internal/gate/p26_plano.go` | reusar o recorte da iniciativa |

## Dependências novas
Nenhuma biblioteca nova (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`DUP-10`, `TST-02`, `TST-03`, `FLX-05`.

## Critérios de Aceitação

### Comportamento
- Spec que cita flag nova ou golden sem `## Contratos`: `forge gate` avisa e nomeia a flag.
- Spec com incógnita marcada e sem `## Pesquisa`: o Reviewer acha `duvida`.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` e `grep` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 142-01: seções de pesquisa e contratos no modelo
go test ./internal/scaffold -list 'TestTemplateSpecTemPesquisaEContratos' | grep -F 'TestTemplateSpecTemPesquisaEContratos'
grep -F '## Pesquisa' .agents/skills/sdd-planejamento/SKILL.md
grep -F '## Contratos' .agents/skills/sdd-planejamento/SKILL.md
# negativo: sem arquivo research.md no modelo
! grep -rF 'research.md' .agents/skills/sdd-planejamento || exit 1
# 142-02: aviso de contrato sem seção
go test ./internal/gate -list 'TestP32FlagNovaSemContratosAvisa' | grep -F 'TestP32FlagNovaSemContratosAvisa'
go test ./internal/gate -list 'TestP32SemMudancaDeContratoPassa' | grep -F 'TestP32SemMudancaDeContratoPassa'
# negativo: flag nova sem seção avisa
go test ./internal/gate -run 'TestP32FlagNovaSemContratosAvisa' -count=1
```
