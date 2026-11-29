# feat-125-04 — Guia do fluxo em `docs/guia-do-fluxo.html`

**Depende de:** feat-125-03. **Tamanho:** `M`. **Status:** `spec`

## Objetivo
Levar ao repositório o guia publicado nesta sessão, com o nome novo e a etapa do draft: quando o PR da spec e o PR da feature viram draft, que isso é automático, e como aprovar pelo chat ou pelo terminal.

## Modelo do módulo
**Enxuto** (`ARQ-11`): um HTML estático.

## Decisões do projeto aplicadas
- RN-4: identidade de `site/src/styles/global.css`, sem rolagem horizontal no celular.
- `SEG-07`: só Google Fonts, sem script externo.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| guia do pipeline | `site/public/guia-pipeline.html` | foco no modo de 3 sessões | **reusar** link | complementa |
| fonte do fluxo | `sdd/FLOW.md`, skills `sdd-*` | sequência oficial | **reusar** | `DUP-02` |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`sdd-reuso-e-duplicacao`: `DUP-02`. `sdd-seguranca`: `SEG-07`.

## Critérios de Aceitação Executáveis
- `grep -q "Aprovação da spec" docs/guia-do-fluxo.html`
- `grep -q "draft" docs/guia-do-fluxo.html`
- `! grep -q "Gate 1" docs/guia-do-fluxo.html`
