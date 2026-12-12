# Critérios: 147 no fim da iniciativa, conferir se o código entrega tudo o que a spec pediu

Base: `discovery.md` (RN-1 a RN-4) e `plan.md`. Base de comparação: Spec Kit 1.5.0 (`templates/commands/*.md`) e a `main` do forge-sdd no commit `ccfc970`.

## Restrições (Constitution)
- `FLX-01`: nada é implementado sem a spec aprovada (merge do dono).
- `DUP-10`: o texto do comando mora em `.agents/skills/`; os arquivos de `.claude/commands/` e dos outros agentes só apontam para ele.
- `TST-02`: mudança em template do scaffold atualiza testes e goldens no mesmo PR.
- `TST-03`: cada feature tem teste conforme e negativo.
- `SEG-06`: Reviewer só lê código; ele só escreve no `plan.md`.
- `ARQ-06`: flag `--iniciativa` no `forge gate`, sem subcomando novo.
- `FLX-05`: a trava no `archive` pede ADR.

## Modelo do módulo
**Enxuto** (`ARQ-11`): flag no portão, prompt e uma condição no arquivamento.

| Peça | Feature | Onde |
|---|---|---|
| Critérios da iniciativa | 147-01 | `internal/gate/criteria.go`; `forge gate --executar-criterios --iniciativa <id>` |
| Comando `/convergir` | 147-02 | `sdd-governanca/references/convergir.md` |
| Trava no arquivamento | 147-03 | `internal/pipeline/archive.go`; ADR nova |

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| Contrato do parecer | `/convergir` registra pelo `forge queue review --fora-da-fila --ponto entrega` |
| ADR nova no PR da 147-03 | o arquivamento exige convergência |

## O que já existe
| Procurei | Onde achei | Decisão |
|---|---|---|
| execução de critérios | `forge gate --executar-criterios --spec` | estender para a iniciativa |
| revisão por task | `revisar.md` | reusar o formato |
| arquivamento | `archive.go` | estender |

## Dependências novas
Nenhuma biblioteca nova (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`SEG-06`, `ARQ-06`, `FLX-05`, `FLX-08`, `TST-03`.

## Critérios de Aceitação

### Comportamento
- Iniciativa com uma regra não atendida: `/convergir` acrescenta a onda `Convergência` com a task e não muda código.
- Tudo atendido: diz que convergiu e o `plan.md` fica igual byte a byte.
- `forge archive` sem convergência: recusa e diz o que falta.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` e `grep` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 147-01: critérios da iniciativa inteira no portão
go test ./internal/gate -list 'TestCriteriosDaIniciativaRodaCriteriaInteira' | grep -F 'TestCriteriosDaIniciativaRodaCriteriaInteira'
go test ./cmd/forge-sdd -list 'TestGateIniciativaInexistenteFalha' | grep -F 'TestGateIniciativaInexistenteFalha'
# negativo: iniciativa inexistente falha
go test ./cmd/forge-sdd -run 'TestGateIniciativaInexistenteFalha' -count=1
# 147-02: comando /convergir
go test ./internal/scaffold -list 'TestScaffoldGeraComandoConvergir' | grep -F 'TestScaffoldGeraComandoConvergir'
test -f .agents/skills/sdd-governanca/references/convergir.md
# negativo: não mexe no plano quando convergiu
grep -F 'byte a byte' .agents/skills/sdd-governanca/references/convergir.md
# 147-03: arquivar só com convergência
go test ./internal/pipeline -list 'TestArchiveSemConvergenciaRecusa' | grep -F 'TestArchiveSemConvergenciaRecusa'
go test ./internal/pipeline -list 'TestArchiveComConvergenciaArquiva' | grep -F 'TestArchiveComConvergenciaArquiva'
# negativo: sem convergência recusa
go test ./internal/pipeline -run 'TestArchiveSemConvergenciaRecusa' -count=1
```
