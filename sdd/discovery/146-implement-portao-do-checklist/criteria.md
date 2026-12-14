# Critérios: 146 a construção para se o checklist tiver item aberto

Base: `discovery.md` (RN-1 a RN-3) e `plan.md`. Base de comparação: Spec Kit 1.5.0 (`templates/commands/*.md`) e a `main` do forge-sdd no commit `ccfc970`.

## Restrições (Constitution)
- `FLX-01`: nada é implementado sem a spec aprovada (merge do dono).
- `DUP-10`: o texto do comando mora em `.agents/skills/`; os arquivos de `.claude/commands/` e dos outros agentes só apontam para ele.
- `TST-02`: mudança em template do scaffold atualiza testes e goldens no mesmo PR.
- `TST-03`: cada feature tem teste conforme e negativo.
- `FLX-01`: liberar a construção é do dono.

## Modelo do módulo
**Enxuto** (`ARQ-11`): uma condição a mais em função que já existe.

| Peça | Feature | Onde |
|---|---|---|
| Portão do checklist | 146-01 | `internal/pipeline/onda.go` (`PodeComecar`), usando a contagem da 145-02 |
| Leitura da liberação | 146-01 | `gate.ArquivoDaPrincipal` (`internal/gate/aprovacao_principal.go`) |
| Passo no Builder | 146-01 | `sdd-build/SKILL.md` |

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR-0016 | a leitura roda sob o lock da iniciativa |

## O que já existe
| Procurei | Onde achei | Decisão |
|---|---|---|
| liberação de task | `PodeComecar` | estender |
| contagem | 145-02 | reusar |
| leitura da principal | `internal/gate/aprovacao_principal.go` | reusar |

## Dependências novas
Nenhuma biblioteca nova (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`FLX-01`, `TST-03`, `DUP-01`.

## Critérios de Aceitação

### Comportamento
- Checklist com `- [ ]`: a task fica `aguardando checklist` no status.
- Dono libera: a linha chega à `main`, a task segue e o registro mostra quem e quando.
- Linha de liberação fora da `main`: a task continua barrada.
- Sem checklist: igual a hoje.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` e `grep` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 146-01: portão do checklist antes de construir
go test ./internal/pipeline -list 'TestPodeComecarBarraChecklistAberto' | grep -F 'TestPodeComecarBarraChecklistAberto'
go test ./internal/pipeline -list 'TestPodeComecarSemChecklistIgualHoje' | grep -F 'TestPodeComecarSemChecklistIgualHoje'
go test ./internal/pipeline -list 'TestLiberacaoDoDonoSegueComChecklistAberto' | grep -F 'TestLiberacaoDoDonoSegueComChecklistAberto'
go test ./internal/pipeline -list 'TestLiberacaoForaDaPrincipalNaoVale' | grep -F 'TestLiberacaoForaDaPrincipalNaoVale'
# negativo: linha de liberação fora da main não libera
go test ./internal/pipeline -run 'TestLiberacaoForaDaPrincipalNaoVale' -count=1
# negativo: checklist aberto barra
go test ./internal/pipeline -run 'TestPodeComecarBarraChecklistAberto' -count=1
```
