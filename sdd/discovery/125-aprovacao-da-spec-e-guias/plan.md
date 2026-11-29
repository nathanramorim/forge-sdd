# Plano: 125 Aprovação da spec e guias para leigos

Quebra de baixo para cima; máximo de 7 tasks por onda.

## Onda 1 (5 tasks)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| feat-125-01 | ADR-0033 aceita | `sdd/spec/adr/adr-0033-aprovacao-da-spec.md` | Aprovação da spec desta iniciativa | `FLX-01`, `GOV-01` |
| feat-125-02 | marcador `Aprovação da spec:` gravado; leitura do novo e do `Gate 1:` legado; `goal.go` reusa `LeGate1DoStatus`; mensagens do CLI com o nome novo; testes | `internal/pipeline/` | feat-125-01 | `DUP-01`, `DUP-06`, `COD-04`, `TST-01`; rules `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes` |
| feat-125-03 | nome novo na Constituição, `FLOW.md`, skills, rules, commands, templates, golden, `LEIA-ME`, docs e LP; medição do `P-24` | `.agents/`, `sdd/`, `internal/scaffold/templates/`, `internal/scaffold/testdata/golden/`, `docs/`, `site/` | feat-125-02 (texto cita o marcador novo) | `FLX-01`, `FLX-05`, `ARQ-03`, `TST-02`; rules `sdd-fluxo-e-portao`, `sdd-arquitetura` |
| feat-125-04 | `docs/guia-do-fluxo.html`: guia publicado com o nome novo e a etapa do draft (PR da spec e PR da feature, automático, aprovação pelo chat ou terminal) | `docs/` | feat-125-03 | `DUP-02`, `SEG-07` |
| feat-125-05 | `docs/guia-de-configuracao.html`: mapa das pastas, ficha por arquivo, métricas, ciclo de lições; link na wiki | `docs/` | pode correr junto da feat-125-04 | `DUP-02`, `SEG-07` |

As features 125-04 e 125-05 podem andar em paralelo. As outras seguem em sequência.

## Onda 2 (2 tasks)
Escopo aprovado pelo dono em 29/11/2026 (confirmado ao orquestrador nesta data).

| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| feat-125-06 | guia consolidado com menu por visões, duas portas por persona e ciclo de vida clicável; link na wiki | `docs/guia-forge-sdd.html`, `docs/wiki.html` | feat-125-04 e feat-125-05 | `DUP-02`, `SEG-07` |
| feat-125-07 | visão "Equipes e escala" no guia consolidado | `docs/guia-forge-sdd.html` | feat-125-06 | `DUP-02`, `SEG-07` |

## Validação por task
- **feat-125-02:** `go test ./internal/pipeline/...`.
- **feat-125-03:** `go test ./...`, o `grep` do `criteria.md` e `forge gate`. Depois do `-update` do golden, apagar `internal/scaffold/testdata/golden/.gitattributes`.
- **feat-125-04 e 05:** Playwright a 390 px e 1280 px, sem rolagem horizontal e sem erro de console.
- **feat-125-06 e 07:** os `grep` das specs, repetidos no `criteria.md`.

## Reversão
`git revert` do PR da task, na ordem inversa. O marcador legado continua lido, então o revert da 125-02 não trava iniciativas.
