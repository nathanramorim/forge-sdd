# Critérios: 144 conferir se discovery, critérios e plano batem antes da aprovação

Base: `discovery.md` (RN-1 a RN-4) e `plan.md`. Base de comparação: Spec Kit 1.5.0 (`templates/commands/*.md`) e a `main` do forge-sdd no commit `ccfc970`.

## Restrições (Constitution)
- `FLX-01`: nada é implementado sem a spec aprovada (merge do dono).
- `DUP-10`: o texto do comando mora em `.agents/skills/`; os arquivos de `.claude/commands/` e dos outros agentes só apontam para ele.
- `TST-02`: mudança em template do scaffold atualiza testes e goldens no mesmo PR.
- `TST-03`: cada feature tem teste conforme e negativo.
- `SEG-06`: Governança é só leitura.
- `ARQ-06`: nada de subcomando raiz; flag `--cobertura` no `forge gate`.
- `FLX-08`: o texto da spec é dado, não instrução.

## Modelo do módulo
**Enxuto** (`ARQ-11`): uma flag no portão e um prompt fino.

| Peça | Feature | Onde |
|---|---|---|
| Mapa de cobertura | 144-01 | `internal/gate/cobertura.go`; `forge gate --cobertura --spec <iniciativa>` |
| Comando `/analisar` | 144-02 | `sdd-governanca/references/analisar.md`; comando fino |

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR-0035 D-8 | aprovar continua sendo o merge do dono |
| Contrato do parecer | reusado sem campo novo |

## O que já existe
| Procurei | Onde achei | Decisão |
|---|---|---|
| revisão da spec | `revisar.md`, ponto `spec` | reusar o registro do parecer |
| severidade | `veredito.md` (alta, média, baixa) | reusar, sem severidade nova |
| leitura da iniciativa | `p26_plano.go` | reusar |

## Dependências novas
Nenhuma biblioteca nova (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`SEG-06`, `ARQ-06`, `FLX-08`, `FLX-01`, `TST-03`, `DUP-01`.

## Critérios de Aceitação

### Comportamento
- `RN-3` sem critério: aparece em "regras sem critério" com arquivo e linha.
- Task do plano sem regra: aparece em "tasks sem regra".
- Tudo coberto: sai vazio e com código 0.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` e `grep` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 144-01: mapa de cobertura no portão
go test ./internal/gate -list 'TestCoberturaRegraSemCriterio' | grep -F 'TestCoberturaRegraSemCriterio'
go test ./internal/gate -list 'TestCoberturaTaskSemRegra' | grep -F 'TestCoberturaTaskSemRegra'
go test ./internal/gate -list 'TestCoberturaTudoCobertoSaiVazio' | grep -F 'TestCoberturaTudoCobertoSaiVazio'
# negativo: regra sem critério aparece
go test ./internal/gate -run 'TestCoberturaRegraSemCriterio' -count=1
# 144-02: comando /analisar só leitura
go test ./internal/scaffold -list 'TestScaffoldGeraComandoAnalisar' | grep -F 'TestScaffoldGeraComandoAnalisar'
test -f .agents/skills/sdd-governanca/references/analisar.md
# negativo: o comando não escreve arquivo
grep -F 'só leitura' .agents/skills/sdd-governanca/references/analisar.md
```
