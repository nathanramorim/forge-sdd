# Plano — 111 (painel de métricas e aprendizado; módulo da 109)

Ordem de baixo para cima. Até 7 tasks por onda. As tasks 111-xx rodam no repositório do módulo (`forge-sdd-metricas`); só a onda 4 toca o core. Cada task traz teste negativo (`TST-03`), sem rede (`TST-04`).

## Onda 0 — Bootstrap
| # | Task | Depende de | Rules |
|---|---|---|---|
| P-00 | Repositório privado, diagram-studio, readme-studio (plano ao dono antes de gravar), forge-sdd estável mais recente, `forge-sdd init`, `modulo.json` | decisão 5 | `FLX-01`, `RN-8 da 110` |

## Onda 1 — Primeira entrega: Visão geral e Erros e retornos (dados que já existem)
| # | Task | Depende de | Paralelo | Rules |
|---|---|---|---|---|
| 111-01 | Esquema `forge-metricas/1` (JSON Schema) e tipos; teste de paridade com a 110 | P-00 | 111-02 | `DUP-01`, `DUP-04` |
| 111-02 | Leitores: sessões (`sdd/.metrics`), vereditos (`verdicts/*.json`), fila (`queue.json`), com contagem de linha ruim | 111-01 | com 111-01 | `SEG-01`, `COD-03` |
| 111-03 | Agregação: retornos por regra, papel e desfecho; medianas com `n` e rótulo | 111-02 | — | `TST-03` |
| 111-04 | `forge metricas gerar`: grava `data/*.js` e `data/*.json`, idempotente, gravação segura | 111-03 | com 111-05 | `SEG-02`, `ARQ-05` |
| 111-05 | `index.html` e `assets/` (landmarks, tokens da LP, tabela com ordenar, buscar, filtrar, paginar) | P-00 | com 111-04 | acessibilidade, `TST-03` |
| 111-06 | Abas Visão geral e Erros e retornos ligadas aos dados; abas restantes com "sem registro" | 111-04, 111-05 | — | `TST-03` |
| 111-07 | Testes estáticos de HTML, CSS, JS (sem rede, sem http externo, contraste, paridade da lista); `forge metricas abrir` | 111-06 | — | `TST-04` |

## Onda 2 — Depreciados e Tokens
| # | Task | Depende de | Rules |
|---|---|---|---|
| 111-08 | Leitor do `depreciados.csv` (105-07) e do catálogo; aba Depreciados | **105-07 mesclada**, 111-02 | `SEG-01` |
| 111-09 | Economia estimada com método e faixa, rótulo `estimado` | 111-08 | `DUP-01` |
| 111-10 | Aba Tokens: por papel, agente, modelo, ferramenta, iniciativa; mediana, faixa, `n`; estimado x real da 110 | 111-02, **110** | `TST-03` |
| 111-11 | Adaptador de `state/<sid>.json` com versão de layout | **106/0.7** | `SEG-01` |
| 111-12 | Capacidade `doctor` e `forge metricas resumo` | **109** | `ARQ-01` |

## Onda 3 — Lições (aprender com os erros)
| # | Task | Depende de | Rules |
|---|---|---|---|
| 111-13 | Leitor de `achados.csv` (105-08) e dos 19 achados históricos | **105-08**, 111-03 | `SEG-01` |
| 111-14 | Reincidência (N = 3; 2 iniciativas; tentativa ≥ 2) | 111-13 | `TST-03` |
| 111-15 | Gerador determinístico de proposta de lição com filtro de afrouxamento | 111-14 | `FLX-08` |
| 111-16 | Aba Lições e menu de aprovação (aprovar, ajustar, recusar, adiar); gravação pelo core | 111-15, **106/RN-8** | `GOV-01`, `RN-8` |
| 111-17 | Medição de efeito antes e depois, reversão | 111-16 | `TST-03` |

## Onda 4 — Core (mínimo, aditivo, só com módulo ativo)
| # | Task | Depende de | Rules |
|---|---|---|---|
| 111-C1 | Consumir `sessao.registrada` e `tool` (donas: K-01/K-02 da 110; sem código novo no core; decisão do dono em 2026-11-21: K-01/K-02 na onda 5 da 109) | **109**, **110 K-01/K-02 (onda 5 da 109)** | `ARQ-02`, `TST-02` |
| 111-C2 | Evento `volta.registrada` (Discovery, nova-feature, novo-fix) | 109 | `FLX-06`, `TST-02` |
| 111-C3 | Suíte de byte-identidade estendida: sem módulo, saída igual | 109-01 | `TST-02` |

## Paralelismo e riscos de ordem
Ondas 1 e 0 não dependem de 109, 110, 105-07/08 nem 106 (comando solto lendo arquivos). Onda 2 espera 105-07; Onda 3, 105-08. Onda 4 só depois da 109 e das tasks K-01/K-02 da 110 (donas de `sessao.registrada` e `tool`).

## Revisão de 02/12/2026: Reuse Check (DUP-02) contra a main `ea564ce` (5.3.6-beta) e divisão proposta
Proposta em PR draft; aguarda leitura do dono. Nada enfileirado. As seções acima ficam como histórico.

**Já entregue por outra iniciativa**
- Registro de depreciados (`internal/deprecation/deprecation.go:29,117`): 105-07 (#129). O CSV ainda não existe no repositório: ninguém usou comando antigo.
- Bloco `spec` da sessão (`internal/monitor/spec_metrics.go`): #131.
- Lições por regra e reincidência no Go: assinatura `<regra>/<padrao>` e lição na 2ª feature (`internal/licoes/assinatura.go:72`, `licoes.go:68`; 106-41a, #354), skill proposta na 3ª (`internal/skills/reincidencias.go:64`; 106-41b, #358), `forge lessons padroes --json` (`cmd/forge-sdd/lessons.go:116`), lições no `forge context` (106-41d, #357).
- Regra única de concluída e classificação da iniciativa (`internal/queue/mesclada.go:22`, `internal/pipeline/classificar.go`; 119-01a, #376), status `merged` (#352).
- Estado por feature definido (106-07a, #169): a antiga 111-11 entra na feat-111-01.
- Dados: 244 sessões (131 com tokens, 90 com modelo) contra 97 (9) em 20/11; 17 pareceres; 30 filas.

**Obsoleto**
- 111-13 (depende de `achados.csv`, que a 105 não construiu), 111-14 (reincidência N = 3) e 111-15 (gerador de proposta de lição): o core já faz.
- Menu de aprovação de lição da 111-16: o core grava a lição sozinho e a skill se aprova com `forge skills approve`.
- Decisão 3 do Gate ("o módulo propõe, o core grava"): superada; pede confirmação do dono.
- 111-C2 (`volta.registrada` no core): nenhum comando Go vê a "volta"; a proposta é inferir no módulo, com rótulo "inferido".
- 111-C3: coberta pelos testes de byte a byte de cada feature da 109.
- Critério de 9.216 bytes: teto agora 10.240 (ADR-0032).

**Continua valendo**
Esquema `forge-metricas/1`, leitores versionados, `gerar`/`abrir`, painel HTML acessível com tokens da LP, abas, efeito das lições, economia estimada, repositório privado, RN-1 a RN-10.

**Divisão proposta (fatias verticais; repositório `forge-sdd-metricas`)**
| Feature | Entrega | Depende de |
|---|---|---|
| feat-111-01 | bootstrap e Visão geral no navegador | repositório criado pelo dono |
| feat-111-02 | Erros e retornos por regra e assinatura | 111-01 |
| feat-111-03 | Tokens por papel, modelo e iniciativa | 111-01 |
| feat-111-04 | Lições e efeito antes/depois | 111-02 |
| feat-111-05 | `forge metricas` pelo forge (manifesto, `doctor`, `resumo`) | 111-01, 109-03, 109-04 |
| feat-111-06 | Depreciados e economia estimada | 111-01 |
As feats 111-01 a 111-04 não esperam a 109: rodam pelo binário `forge-metricas`.
