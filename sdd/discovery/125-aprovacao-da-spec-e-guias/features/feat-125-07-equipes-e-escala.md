# feat-125-07 — Visão "Equipes e escala" no guia consolidado

**Depende de:** feat-125-06. **Tamanho:** `M`. **Status:** `spec`

## Objetivo
Explicar para leigo o pipeline de três sessões (`forge-sdd up`): os papéis, a viagem de um job com retrabalho, como ligar, `/toca-ai`, as chaves do `forge.json` e o `autonomy: advanced` como seção experimental. O card "Para equipes e volume" da Esteira leva para essa visão.

## Modelo do módulo
**Enxuto** (`ARQ-11`): uma visão a mais no HTML estático de `docs/guia-forge-sdd.html`.

## Decisões do projeto aplicadas
- ADR-0004, ADR-0006, ADR-0013 e ADR-0014: fonte do comportamento descrito.
- O nome "modo avançado" fica reservado ao `autonomy: advanced`; a visão se chama "Equipes e escala".
- `SEG-07`: só Google Fonts, sem script externo.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| guia do pipeline | `docs/pipeline.md`, `site/public/guia-pipeline.html` | texto técnico | **reusar** como fonte | `DUP-02` |
| comandos | `cmd/forge-sdd/up.go`, `worker.go` | flags de `up` e `worker` | **reusar** como fonte | fidelidade |
| chaves | `internal/config/forge.go`, `forge.json.example.tmpl` | chaves e padrões | **reusar** como fonte | fidelidade |
| estados do job | `internal/layout/layout.go`, `sdd/spec/flows.md` | pending, processing, done, failed | **reusar** | fidelidade |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`sdd-reuso-e-duplicacao`: `DUP-02`. `sdd-seguranca`: `SEG-07`.

## Critérios de Aceitação Executáveis
- `grep -q 'id="v-escala"' docs/guia-forge-sdd.html`
- `grep -q 'href="#escala"' docs/guia-forge-sdd.html`
- `grep -q "max_rework_attempts" docs/guia-forge-sdd.html`
