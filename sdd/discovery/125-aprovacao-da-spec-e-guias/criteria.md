# Critérios: 125 Aprovação da spec e guias para leigos

## Modelo do módulo
**Enxuto** (`ARQ-11`): troca de texto em templates e docs, um marcador a mais no `internal/pipeline` com leitura do legado, e dois HTML estáticos em `docs/`. Sem estado novo nem pacote novo.

## Decisões do projeto aplicadas
- **ADR-0033 (proposta nesta iniciativa):** "Gate 1" passa a se chamar Aprovação da spec; marcador novo com leitura do antigo.
- **ADR-0022:** PR da spec em draft e volta à principal; o fluxo não muda, só o nome.
- **ADR-0028:** a Constituição do usuário nunca é reescrita.
- **ADR-0032 e ADR-0003:** limites de orçamento conferidos pelo `P-24` e pelo `budget_test.go`.
- **ADR-0027:** o `pr_guard.py` segue barrando `gh pr ready` e `gh pr merge` sem parecer `conforme`.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| marcador do portão | `internal/pipeline/gate1_marcador.go` | constantes `MarcadorGate1*`, `gate1LinhaRe`, `LinhaDoMarcador` | **estender** | uma casa só para o marcador (`DUP-01`) |
| leitura do marcador no goal | `internal/pipeline/goal.go` `gate1Re` | regex duplicada | **reusar** `LeGate1DoStatus` | remove a segunda regex (`DUP-06`) |
| mensagens ao usuário | `internal/pipeline/split.go`, `volta_da_spec.go`, `goal.go`, `prompt.go` | textos com "Gate 1" | **estender** | só texto |
| regra do portão | `sdd/memory/constitution.md` (`FLX-01`); o `constitution.md.tmpl` não cita o nome antigo | "Gate 1 ([Seguir]/[Ajustar])" só no repositório | **estender** o texto do repositório | ID igual; template sem mudança |
| fluxo e skills | `sdd/FLOW.md`, `.agents/skills/sdd-*`, templates e golden | "Gate 1" | **estender** | nome novo |
| guia do pipeline | `internal/scaffold/templates/.forge/LEIA-ME.md.tmpl`, `docs/pipeline.md` | "Gate 1" | **estender** | nome novo |
| design system | `site/src/styles/global.css` | tokens oficiais | **reusar** | RN-4 |
| guia em HTML | `site/public/guia-pipeline.html`, `docs/wiki.html` | guia do pipeline e wiki | **reusar** o padrão e linkar | descoberta |
| telemetria | `docs/telemetria.md`, `sdd/.metrics/session-*.json`, `forge report` | campos e privacidade | **reusar** como fonte | guia de configuração |
| lições | `sdd/memory/lessons.md`, `sdd/memory/licoes/<ID>.md`, `forge skills propose` | ciclo fix → lição → skill | **reusar** como fonte | guia de configuração |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-05`, `GOV-01` |
| `sdd-reuso-e-duplicacao` | `DUP-01`, `DUP-02`, `DUP-06` |
| `sdd-arquitetura` | `ARQ-03`, `ARQ-11` |
| `sdd-codigo-e-testes` | `COD-02`, `COD-04`, `TST-01`, `TST-02` |
| `sdd-seguranca` | `SEG-07` |

## Critérios de aceitação executáveis
- `go build ./...`, `go vet ./...` e `go test ./...` limpos.
- `go test ./internal/pipeline -run 'Marcador|Gate1|Split|Goal'`: lê `Aprovação da spec: aprovada`, lê `Gate 1: aprovado` (legado) e recusa `Aprovação da spec: aprovada-sim`.
- `grep -rIl "Gate 1" .agents internal/scaffold/templates internal/scaffold/testdata/golden sdd/FLOW.md sdd/memory/constitution.md docs/pipeline.md README.md` não acha nada, salvo a linha de nome anterior no `FLOW.md`.
- `forge gate` sem falhas, inclusive `P-24`.
- `docs/guia-do-fluxo.html` e `docs/guia-de-configuracao.html` sem rolagem horizontal a 390 px e sem erro de console (Playwright).
- feat-125-06 (escopo aprovado pelo dono em 29/11/2026, confirmado ao orquestrador nesta data): `grep -q 'id="v-esteira"' docs/guia-forge-sdd.html`, `grep -q 'id="v-configuracao"' docs/guia-forge-sdd.html`, `grep -q "PLANEJAR" docs/guia-forge-sdd.html` e `grep -q "guia-forge-sdd.html" docs/wiki.html`.
- feat-125-07 (mesma aprovação): `grep -q 'id="v-escala"' docs/guia-forge-sdd.html`, `grep -q 'href="#escala"' docs/guia-forge-sdd.html` e `grep -q "max_rework_attempts" docs/guia-forge-sdd.html`.

## Diagramas
### Contexto
```mermaid
C4Context
Person(dono, "Pessoa do projeto", "lê os guias e aprova a spec")
System(forge, "forge-sdd", "CLI e instruções dos agentes")
System_Ext(proj, "Projeto do usuário", "status.md e Constituição")
Rel(dono, forge, "responde Seguir ou Ajustar")
Rel(forge, proj, "grava Aprovação da spec no status.md")
```
### Leitura do marcador
```mermaid
flowchart LR
  S["status.md"] --> R{"linha do marcador"}
  R -->|"Aprovação da spec: aprovada"| OK["Builder liberado"]
  R -->|"Gate 1: aprovado (legado)"| OK
  R -->|"pendente, ajustar ou lixo"| NO["Builder não fatia"]
```
