# feat-125-06 — Guia consolidado em `docs/guia-forge-sdd.html`

**Depende de:** feat-125-04 e feat-125-05. **Tamanho:** `M`. **Status:** `spec`

## Objetivo
Um documento só, com três visões separadas por menu (Início, Esteira, Configuração), as duas portas por persona e o ciclo de vida em laço infinito, clicável. O conteúdo dos dois guias não muda; eles continuam existindo separados.

## Modelo do módulo
**Enxuto** (`ARQ-11`): um HTML estático gerado a partir dos dois guias.

## Decisões do projeto aplicadas
- RN-4: mesma identidade e responsividade; navegação por `#inicio`, `#esteira`, `#configuracao`.
- `SEG-07`: só Google Fonts, sem script externo.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| guias | `docs/guia-do-fluxo.html`, `docs/guia-de-configuracao.html` | conteúdo aprovado | **reusar** sem mudar | pedido do dono |
| ciclo de vida | `sdd/FLOW.md` | sequência oficial | **reusar** | `DUP-02` |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`sdd-reuso-e-duplicacao`: `DUP-02`. `sdd-seguranca`: `SEG-07`.

## Critérios de Aceitação Executáveis
- `grep -q 'id="v-esteira"' docs/guia-forge-sdd.html`
- `grep -q 'id="v-configuracao"' docs/guia-forge-sdd.html`
- `grep -q "PLANEJAR" docs/guia-forge-sdd.html`
- `grep -q "guia-forge-sdd.html" docs/wiki.html`
