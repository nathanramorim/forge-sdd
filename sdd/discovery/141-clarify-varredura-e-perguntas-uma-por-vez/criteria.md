# Critérios: 141 esclarecer a spec por categoria, uma pergunta por vez

Base: `discovery.md` (RN-1 a RN-4) e `plan.md`. Base de comparação: Spec Kit 1.5.0 (`templates/commands/*.md`) e a `main` do forge-sdd no commit `ccfc970`.

## Restrições (Constitution)
- `FLX-01`: nada é implementado sem a spec aprovada (merge do dono).
- `DUP-10`: o texto do comando mora em `.agents/skills/`; os arquivos de `.claude/commands/` e dos outros agentes só apontam para ele.
- `TST-02`: mudança em template do scaffold atualiza testes e goldens no mesmo PR.
- `TST-03`: cada feature tem teste conforme e negativo.

## Modelo do módulo
**Enxuto** (`ARQ-11`): só texto de skill e um comando fino; nenhum pacote.

| Peça | Feature | Onde |
|---|---|---|
| Varredura e regras de pergunta | 141-01 | `sdd/memory/clarify.md` |
| Comando `/esclarecer` | 141-02 | `.claude/commands/esclarecer.md` e templates do scaffold |

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR que criou o `clarify.md` como casa única | continua a única casa; só cresce |

## O que já existe
| Procurei | Onde achei | Decisão |
|---|---|---|
| lógica de esclarecer | `sdd/memory/clarify.md` | estender |
| comando de esclarecer | nenhum | criar, fino |
| seção de respostas na spec | nenhuma | criar |

## Dependências novas
Nenhuma biblioteca nova (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`DUP-10`, `TST-02`, `TST-03`, `FLX-01`.

## Critérios de Aceitação

### Comportamento
- `/esclarecer` numa spec com lacuna faz uma pergunta, espera, grava e só então faz a próxima.
- Spec sem lacuna: diz que não há o que esclarecer e não pergunta.
- Nunca passa de 5 perguntas.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` e `grep` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 141-01: varredura por categoria e uma pergunta por vez
grep -F 'clara, parcial ou faltando' sdd/memory/clarify.md
grep -F '## Esclarecimentos' sdd/memory/clarify.md
# negativo: teto de 5 escrito
grep -F 'no máximo 5' sdd/memory/clarify.md
# 141-02: comando /esclarecer
go test ./internal/scaffold -list 'TestScaffoldGeraComandoEsclarecer' | grep -F 'TestScaffoldGeraComandoEsclarecer'
test -f .claude/commands/esclarecer.md
# negativo: o comando não copia o corpo do clarify
! grep -F 'Quando perguntar' .claude/commands/esclarecer.md || exit 1
```
