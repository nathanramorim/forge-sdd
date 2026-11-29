# feat-125-03 — Nome novo na Constituição, fluxo, skills, templates e docs

**Depende de:** feat-125-02. **Tamanho:** `M`. **Status:** `spec`

## Objetivo
Trocar "Gate 1" por "Aprovação da spec" em todo texto de produto, mantendo uma linha de nome anterior no `FLOW.md`.

## Modelo do módulo
**Enxuto** (`ARQ-11`): texto em `.agents/`, `sdd/`, templates, golden, `docs/` e `site/`.

## Decisões do projeto aplicadas
- `ARQ-03`: templates via `embed.FS`; golden regenerado.
- `FLX-05`: texto de `FLX-01` muda com a ADR-0033.
- ADR-0032: `P-24` medido depois da troca.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| textos com o nome | `.agents/`, `internal/scaffold/templates/`, golden, `sdd/FLOW.md`, `sdd/memory/`, `docs/`, `site/public/`, ADRs vigentes | cerca de 57 arquivos | **estender** | RN-1 |
| iniciativas antigas | `sdd/discovery/`, `sdd/archive/`, `sdd/releases/` | histórico | **manter** | fora do escopo |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`sdd-fluxo-e-portao`: `FLX-01`, `FLX-05`. `sdd-arquitetura`: `ARQ-03`. `sdd-codigo-e-testes`: `TST-02`.

## Critérios de Aceitação Executáveis
- `go test ./...`
- `! grep -rIl "Gate 1" .agents internal/scaffold/templates internal/scaffold/testdata/golden sdd/memory/constitution.md docs/pipeline.md README.md`
