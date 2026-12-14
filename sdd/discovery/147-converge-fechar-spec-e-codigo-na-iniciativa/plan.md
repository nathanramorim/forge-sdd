# Plano: 147 no fim da iniciativa, conferir se o código entrega tudo o que a spec pediu

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 147-01 critérios da iniciativa inteira no portão | prova de uma vez que a iniciativa toda passa | S | — | `ARQ-06`, `TST-03` | `TestCriteriosDaIniciativaRodaCriteriaInteira`, `TestGateIniciativaInexistenteFalha` |
| 1 | 147-02 comando /convergir | o que falta volta para o plano, não se perde | S | 147-01 | `SEG-06`, `FLX-08`, `DUP-10` | `TestScaffoldGeraComandoConvergir` |
| 2 | 147-03 arquivar só com convergência | iniciativa arquivada é iniciativa entregue | S | 147-02 | `FLX-05`, `TST-03` | `TestArchiveSemConvergenciaRecusa`, `TestArchiveComConvergenciaArquiva` |

Paralelo: 01, depois 02, depois 03.

Como reverter: cada fatia é um PR próprio; reverter o PR volta o comando ao comportamento de hoje.

## Notas por task
- **147-01:** reusa `ExtractCriteriaBlock` sobre a `criteria.md`.
- **147-02:** prompt fino; escreve só no `plan.md`.
- **147-03:** ADR nova no mesmo PR; iniciativas antigas ficam de fora.

## Ordem na série 140 a 148
Sugestão: 140, 141 e 143 primeiro (pequenas, quase só texto); depois 145 e 146 (a 146 depende da 145); depois 144 e 147; por último 142 e 148 (a 148 pede ADR).
