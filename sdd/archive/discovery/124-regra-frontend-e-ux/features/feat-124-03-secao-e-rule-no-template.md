# feat-124-03 — Seção `UXI` e rule de frontend e UX no template

**Depende de:** feat-124-01 e feat-124-02
**Tamanho:** `M`. **Status:** `aprovada` (parecer `conforme` no HEAD `da76a3c`, #313)

## Objetivo
Um `forge init` novo sai com a seção ``### Frontend e UX (`UXI`)`` na Constituição, a rule `sdd-frontend-e-ux.md` e a linha dela no README das rules.

## Entradas e saídas
- `internal/scaffold/templates/sdd/memory/constitution.md.tmpl`: seção com os quatro IDs, no texto exato de `../criteria.md`, logo depois de `### Código e Testes`.
- `internal/scaffold/templates/.agents/rules/sdd-frontend-e-ux.md.tmpl`: frontmatter com os quatro IDs em `regras` e o "como cumprir" de `../criteria.md`, sem copiar linha da Constituição.
- `internal/scaffold/templates/.agents/rules/README.md.tmpl`: uma linha para a rule.
- Golden atualizado.

## Tasks
- [x] Seção no template da Constituição.
- [x] Rule nova e linha no README.
- [x] `go test ./internal/scaffold -run Golden -update`, apagar `internal/scaffold/testdata/golden/.gitattributes` (o `-update` o cria e o `TestGoldenInit` reprova na contagem) e conferir o diff do golden.

## Modelo do módulo
**Enxuto** (`ARQ-11`): só templates Markdown e golden.

## Decisões do projeto aplicadas
- **ADR-0031 (aceita):** texto, posição da seção e rule gerenciada pelo prefixo `sdd-`.
- **ADR-0032 (aceita):** o projeto gerado fica dentro dos limites da feat-124-01.
- `ARQ-03` (template via `embed.FS`), `GOV-04` (rule cita IDs), `DUP-06` (texto dos IDs só no template), `TST-02` (golden no mesmo PR).

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| rule de frontend ou UX | `internal/scaffold/templates/.agents/rules/` | só as 5 `sdd-*` de governança | **criar** `sdd-frontend-e-ux.md.tmpl` | nada cobre telas |
| IDs de frontend | `constitution.md.tmpl`, `## IDs Canônicos da Constituição` | nenhum cobre navegação, linguagem ou acessibilidade | **criar** a seção | ADR-0031 |
| entrega da rule no `update` | `internal/scaffold/regras.go` `regraGerenciada` | prefixo `sdd-` já é gerenciado | **reusar** | sem código novo |
| README das rules | `README.md.tmpl` | lista das rules nativas | **estender** com uma linha | descoberta pela pessoa |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-arquitetura.md` | `ARQ-03` |
| `sdd-reuso-e-duplicacao.md` | `GOV-04`, `DUP-06` |
| `sdd-codigo-e-testes.md` | `TST-02` |

## Critérios de Aceitação Executáveis
```bash
set -o pipefail
t=internal/scaffold/templates
p=UXI

grep -qF '### Frontend e UX (`UXI`)' "$t/sdd/memory/constitution.md.tmpl"
for n in 01 02 03 04; do grep -qF "**$p-$n:**" "$t/sdd/memory/constitution.md.tmpl"; done
grep -qF 'a leitura no lado servidor é permitida' "$t/sdd/memory/constitution.md.tmpl"

test -f "$t/.agents/rules/sdd-frontend-e-ux.md.tmpl"
grep -qF "regras: [$p-01, $p-02, $p-03, $p-04]" "$t/.agents/rules/sdd-frontend-e-ux.md.tmpl"
grep -qF 'sdd-frontend-e-ux.md' "$t/.agents/rules/README.md.tmpl"

test -f internal/scaffold/testdata/golden/.agents/rules/sdd-frontend-e-ux.md
test ! -e internal/scaffold/testdata/golden/.gitattributes

# negativo: não sobra ID com o prefixo antigo de duas letras
! grep -rqE 'UX-0[1-4]' internal cmd || exit 1

go vet ./...
go test ./internal/scaffold/... -count=1
```

## Fora do escopo
Acréscimo nos projetos existentes (feat-124-04); Constituição deste repositório; linha 6.0.
