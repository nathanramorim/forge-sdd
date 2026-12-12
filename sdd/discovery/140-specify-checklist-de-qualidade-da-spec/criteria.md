# Critérios: 140 spec só segue sem dúvida aberta e com qualidade conferida

Base: `discovery.md` (RN-1 a RN-3) e `plan.md`. Base de comparação: Spec Kit 1.5.0 (`templates/commands/*.md`) e a `main` do forge-sdd no commit `ccfc970`.

## Restrições (Constitution)
- `FLX-01`: nada é implementado sem a spec aprovada (merge do dono).
- `DUP-10`: o texto do comando mora em `.agents/skills/`; os arquivos de `.claude/commands/` e dos outros agentes só apontam para ele.
- `TST-02`: mudança em template do scaffold atualiza testes e goldens no mesmo PR.
- `TST-03`: cada feature tem teste conforme e negativo.
- `ARQ-06`: nenhum subcomando novo; só um check novo dentro do `forge gate`.

## Modelo do módulo
**Enxuto** (`ARQ-11`): um check novo no pacote do portão, sem estado novo.

| Peça | Feature | Onde |
|---|---|---|
| Check de dúvida aberta e seção vazia (`P-31`) | 140-01 | `internal/gate/p31_spec_pronta.go` |
| Marca `[DÚVIDA: ...]` e teto de 3 | 140-02 | `.agents/skills/sdd-concepcao/SKILL.md` e o template da spec no scaffold |

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR-0033 (Aprovação da spec) | a `P-31` usa o mesmo leitor de `status.md` (`internal/gate/aprovacao.go`) |
| ADR-0031 | o modelo da spec continua no scaffold, com golden |

## O que já existe
| Procurei | Onde achei | Decisão |
|---|---|---|
| seções obrigatórias | `sdd-concepcao/SKILL.md` passo 4 | reusar a lista |
| checagem de critérios | `internal/gate/criteria.go` (`P-25`) | reusar o recorte por seção |
| iniciativa da spec | `internal/gate/p26_plano.go` (`iniciativaDaSpec`) | reusar |
| checklist de qualidade | nenhum lugar | criar só a parte determinística |

## Dependências novas
Nenhuma biblioteca nova (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`FLX-01`, `DUP-02`, `DUP-10`, `ARQ-06`, `TST-02`, `TST-03`.

## Critérios de Aceitação

### Comportamento
- Spec com `[DÚVIDA: ...]` fora de bloco de código: `forge gate --spec` reprova com arquivo e linha.
- Spec com seção obrigatória só com o título: reprova e nomeia a seção.
- Spec limpa: passa.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` e `grep` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 140-01: check de spec pronta no portão
go test ./internal/gate -list 'TestP31SpecComDuvidaAbertaReprova' | grep -F 'TestP31SpecComDuvidaAbertaReprova'
go test ./internal/gate -list 'TestP31SecaoObrigatoriaVaziaReprova' | grep -F 'TestP31SecaoObrigatoriaVaziaReprova'
go test ./internal/gate -list 'TestP31SpecLimpaPassa' | grep -F 'TestP31SpecLimpaPassa'
# negativo: dúvida aberta reprova
go test ./internal/gate -run 'TestP31SpecComDuvidaAbertaReprova' -count=1
# 140-02: marca de dúvida no modelo da spec
go test ./internal/scaffold -list 'TestTemplateSpecTemMarcaDeDuvida' | grep -F 'TestTemplateSpecTemMarcaDeDuvida'
grep -F '[DÚVIDA' .agents/skills/sdd-concepcao/SKILL.md
# negativo: teto de 3 escrito na skill
grep -F 'no máximo 3' .agents/skills/sdd-concepcao/SKILL.md
```
