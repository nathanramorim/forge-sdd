# Critérios: 127 futuro do forge-sdd no ciclo de vida AI-native

## Restrições (Constitution)
Discovery estratégica, só documentação. Nenhum código, template ou fila muda nesta branch (`FLX-01`, `FLX-02`). Toda proposta que mexa em contrato vira ADR candidata antes de qualquer código (`GOV-01`, `FLX-05`). O núcleo continua sem dependência de runtime além da stdlib e sem amarra a um agente (`ARQ-04`). Idioma pt-BR (`COD-05`).

## Modelo do módulo
**Enxuto** (`ARQ-11`): não há módulo novo nem código. A entrega são artefatos de decisão em `sdd/discovery/127-futuro-do-forge-no-sdlc-ai-native/`. Cada iniciativa candidata do `plan.md` declara o próprio modelo quando virar spec.

## Decisões do projeto aplicadas
- **ADR-0004 (pipeline Discovery, Builder e Reviewer):** mantida como núcleo; a tese só muda quem pode executar (runtimes nativos), não a separação entre quem constrói e quem confere.
- **ADR-0002 (estado por iniciativa):** os artefatos por estágio já são o que o modelo AI-native pede; nada muda.
- **ADR-0021 (obsolescência das 5 estações) e ADR-0026 (tmux como opção):** precedentes de poda; a tese propõe o mesmo caminho para sessões físicas.
- **ADR-0033 e ADR-0035 (aprovação pelo merge do dono):** inegociáveis (RN-1 da discovery).
- **ADR-0015 (modo chat, proposto) e ADR-0024 (tier de modelo, proposta):** entram na reavaliação da iniciativa candidata de execução delegável.
- **ADR-0022 e fix-106-10 (CI local primeiro):** o `ci.yml` roda uma vez por PR (`ready_for_review`) ou à mão; `scripts/ci-local.sh` roda antes e grava o selo. C4 e C5 seguem essa política (RN-6): evals locais primeiro, nunca disparo por `push` ou `synchronize`.
- **ADR-0025 (nada instalado fora do projeto):** vale para qualquer integração com runtime nativo.
- **Discovery 109 (módulos externos):** o núcleo não depende de módulo; a integração com plataformas segue esse contrato.
- **Discovery 121 (claude-ship, estacionada):** evidência de que recurso de plataforma substitui reimplementação.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| visão de futuro ou posicionamento | `sdd/discovery/`, `sdd/spec/adr/`, `README.md`, `docs/metodologia-sdd.md` | nenhuma discovery de posicionamento; README fala em "time de IA com método" | **criar** esta discovery | não há casa anterior para a tese |
| termo "SDCL" | busca no repositório (`grep -ri sdcl`) | nada | registrar em `A confirmar` | termo do dono |
| gate determinístico | `internal/gate`, `forge gate` (P-01 a P-26) | existe | **reusar** como núcleo da tese | é o diferencial frente a [1] e [6] |
| evals | `sdd/eval/` | README, exemplo e refs; sem execução no CI | **estender** (iniciativa candidata C4) | o playbook pede eval da configuração do agente no CI |
| política de CI | `.github/workflows/ci.yml`, `scripts/ci-local.sh`, ADR-0022, fix-106-10 | CI só no `ready_for_review` ou `workflow_dispatch`, `concurrency` com cancelamento, selo local | **reusar** em C4 e C5 | evita estourar a quota de Actions |
| poda de fluxo antigo | ADR-0021, ADR-0026 | precedentes | **reusar** o padrão | mesma forma de decisão |
| integração com plataforma | discovery 109 e 121 | contrato de módulo externo; 121 estacionada | **reusar** | RN-2 e RN-4 |
| fluxos por tamanho | `/novo-fix`, `/nova-feature`, `/discovery` | três comandos, sem orçamento medido | **estender** (C2) | resposta à crítica de fluxo único |

## Dependências novas
Nenhuma (`SEG-07`): só documentação.

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-02`, `FLX-05`, `GOV-01` |
| `sdd-arquitetura` | `ARQ-04`, `ARQ-11` |
| `sdd-codigo-e-testes` | `COD-05` |

## C4 e sequência

### Contexto (posicionamento proposto)
```mermaid
flowchart LR
  dono([Dono / dev]) -->|aprova intent, spec e merge| forge
  subgraph forge[forge-sdd: camada de governança]
    const[Constitution por ID e rules]
    gate[forge gate determinístico]
    fila[fila, estado e trilha por iniciativa]
  end
  forge -->|tasks e contrato| exec[Executores: Claude Code, Codex, Gemini, Copilot, agentes em segundo plano]
  exec -->|diff, PR, resultado| forge
  forge -->|PR em draft, parecer| vcs[(GitHub / VCS)]
  prod[(CI, produção, varreduras)] -.->|sinal vira intent| forge
  plat[Recursos da plataforma: revisão de PR, hooks gerenciados] -.->|consumidos, não reimplementados| forge
```

### Contêineres (o que é núcleo e o que se delega)
```mermaid
flowchart TB
  subgraph nucleo[Núcleo: manter]
    C[Constitution e rules]
    G[gate P-xx e critérios executáveis]
    A[artefatos por estágio e aprovação pelo merge]
    R[revisor independente]
  end
  subgraph mudar[Mudar]
    P[fluxo proporcional e orçamento de spec]
    H[regras 'sempre' como hooks]
    E[evals locais primeiro, 1x por PR no CI]
    M[Maintain: sinal vira fix]
  end
  subgraph delegar[Delegar ou rebaixar]
    S[sessões físicas e tmux]
    O[orquestração própria de workers]
    X[revisão de PR e ship da plataforma]
  end
  nucleo --> mudar
  mudar --> delegar
```

### Sequência do ciclo fechado proposto
```mermaid
sequenceDiagram
  actor Dono
  participant F as forge
  participant X as Executor (qualquer agente)
  participant V as VCS e CI
  Dono->>F: intent (/discovery ou /novo-fix)
  F->>Dono: spec e plano, gate verde
  Dono->>V: merge da spec (aprovação)
  F->>X: task com IDs da Constitution
  X->>V: PR em draft
  F->>V: gate e parecer independente
  Dono->>V: merge do PR
  V-->>F: alerta ou falha em produção
  F->>Dono: rascunho de fix na fila (aguarda aprovação)
```

## Critérios de Aceitação

### Comportamento
1. A `discovery.md` apresenta ao menos duas leituras de "SDCL", cada uma com fonte datada, e não afirma uma como certa.
2. A `discovery.md` traz os cenários Manter, Mudar e Abandonar e a seção de fontes com links.
3. O `plan.md` lista ADRs e iniciativas candidatas, cada uma com o estágio do ciclo AI-native que cobre e como medir.
4. O `status.md` tem até 1 KB, o sinal `spec-para-revisao` e a seção `A confirmar`.
5. Nenhum arquivo fora da pasta da iniciativa muda nesta branch, salvo o registro de telemetria em `sdd/.metrics/`.
6. C4 e C5 seguem a política de CI local primeiro: o `plan.md` cita `ci-local.sh` e `ready_for_review` na C4, a `discovery.md` tem a RN-6 e um risco de quota do GitHub Actions com mitigação, e nenhum workflow é criado ou alterado nesta branch.

## Critérios de Aceitação Executáveis
```bash
set -o pipefail
D=sdd/discovery/127-futuro-do-forge-no-sdlc-ai-native
test -f "$D/discovery.md" && test -f "$D/criteria.md" && test -f "$D/plan.md" && test -f "$D/status.md"
grep -q '^## O que é o "modelo SDCL"' "$D/discovery.md"
grep -qE '^\| L2 ' "$D/discovery.md"
grep -q '^### Manter' "$D/discovery.md" && grep -q '^### Mudar' "$D/discovery.md" && grep -q '^### Abandonar' "$D/discovery.md"
test "$(grep -oE 'https://[^ )]+' "$D/discovery.md" | wc -l)" -ge 8
grep -q 'Estágio' "$D/plan.md"
# negativo: status.md acima de 1 KB reprova
test "$(wc -c < "$D/status.md")" -le 1024
grep -q 'spec-para-revisao' "$D/status.md" && grep -q 'A confirmar' "$D/status.md"
# C4 local primeiro e no máximo uma vez por PR; risco de quota registrado
grep -E '^\| C4 ' "$D/plan.md" | grep -q 'ci-local.sh' && grep -E '^\| C4 ' "$D/plan.md" | grep -q 'ready_for_review'
grep -q '^- \*\*RN-6:\*\*' "$D/discovery.md"
grep -E '^\| Quota de minutos e requests do GitHub Actions' "$D/discovery.md" | grep -q 'concurrency'
# negativo: workflow criado ou alterado nesta branch reprova; o ci.yml continua só em ready_for_review
test -z "$(git diff --name-only origin/main...HEAD -- .github/workflows)"
grep -q 'types: \[ready_for_review\]' .github/workflows/ci.yml && ! grep -q 'synchronize' .github/workflows/ci.yml
# negativo: qualquer arquivo alterado fora da pasta da iniciativa (e da telemetria) reprova
FORA="$(git diff --name-only origin/main...HEAD | awk -v d="$D/" 'index($0, d) != 1 && index($0, "sdd/.metrics/") != 1')"
test -z "$FORA"
```
