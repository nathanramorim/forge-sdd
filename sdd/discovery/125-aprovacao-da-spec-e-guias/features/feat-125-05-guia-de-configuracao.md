# feat-125-05 — Guia de configuração em `docs/guia-de-configuracao.html`

**Depende de:** nenhuma (pode correr junto da feat-125-04). **Tamanho:** `M`. **Status:** `spec`

## Objetivo
Explicar para leigo, com desenhos, onde fica e o que tem cada arquivo de configuração: mapa das pastas, ficha por arquivo, métricas (`sdd/.metrics/`) e o ciclo de lições que alimenta os fixes.

## Modelo do módulo
**Enxuto** (`ARQ-11`): um HTML estático com link na wiki.

## Decisões do projeto aplicadas
- RN-4: mesma identidade e responsividade do guia do fluxo.
- `SEG-07`: só Google Fonts, sem script externo.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| telemetria | `docs/telemetria.md`, `sdd/.metrics/` | campos e privacidade | **reusar** como fonte | `DUP-02` |
| lições | `sdd/memory/lessons.md`, `sdd/memory/licoes/` | ciclo fix, lição, skill | **reusar** como fonte | `DUP-02` |
| configs | `sdd/.sddrc`, `.forge/config/forge.json.example`, `.claude/settings.json` | arquivos reais | **reusar** como fonte | `DUP-02` |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`sdd-reuso-e-duplicacao`: `DUP-02`. `sdd-seguranca`: `SEG-07`.

## Critérios de Aceitação Executáveis
- `grep -q "sdd/.metrics" docs/guia-de-configuracao.html`
- `grep -q "lessons.md" docs/guia-de-configuracao.html`
- `grep -q "guia-de-configuracao.html" docs/wiki.html`
