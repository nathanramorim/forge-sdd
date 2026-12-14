# Critérios: 143 cada fatia do plano é uma história com teste independente

Base: `discovery.md` (RN-1 a RN-3) e `plan.md`. Base de comparação: Spec Kit 1.5.0 (`templates/commands/*.md`) e a `main` do forge-sdd no commit `ccfc970`.

## Restrições (Constitution)
- `FLX-01`: nada é implementado sem a spec aprovada (merge do dono).
- `DUP-10`: o texto do comando mora em `.agents/skills/`; os arquivos de `.claude/commands/` e dos outros agentes só apontam para ele.
- `TST-02`: mudança em template do scaffold atualiza testes e goldens no mesmo PR.
- `TST-03`: cada feature tem teste conforme e negativo.

## Modelo do módulo
**Enxuto** (`ARQ-11`): duas colunas e uma conferência no check de plano que já existe.

| Peça | Feature | Onde |
|---|---|---|
| Colunas `História` e `Paralela` | 143-01 | `sdd-planejamento/SKILL.md`, template do plano; conferência em `internal/gate/p26_plano.go` |

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR-0022 | uma branch e um PR por feature continuam iguais |

## O que já existe
| Procurei | Onde achei | Decisão |
|---|---|---|
| ganho da fatia | coluna "O que o dono ganha" | estender com quem e teste |
| paralelo | texto "Paralelo:" no plano | virar coluna |
| conferência de plano | `P-26` | estender |

## Dependências novas
Nenhuma biblioteca nova (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`FLX-01`, `TST-03`, `DUP-10`.

## Critérios de Aceitação

### Comportamento
- Fatia marcada `Paralela: sim` que depende de outra da mesma onda: o portão avisa e passa.
- Fatia sem teste independente: avisa e passa.
- Plano aberto sem as colunas novas: avisa e passa.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` e `grep` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 143-01: história e paralelo conferidos no plano
go test ./internal/gate -list 'TestP26FatiaParalelaComDependenciaNaOndaAvisa' | grep -F 'TestP26FatiaParalelaComDependenciaNaOndaAvisa'
go test ./internal/gate -list 'TestP26FatiaSemTesteIndependenteAvisa' | grep -F 'TestP26FatiaSemTesteIndependenteAvisa'
# negativo: paralela com dependência gera aviso, sem reprovar
go test ./internal/gate -run 'TestP26FatiaParalelaComDependenciaNaOndaAvisa' -count=1
```
