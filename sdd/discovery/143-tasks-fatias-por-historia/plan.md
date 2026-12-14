# Plano: 143 cada fatia do plano é uma história com teste independente

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 143-01 história e paralelo conferidos no plano | dá para ver e provar cada história sozinha | S | — | `FLX-01`, `TST-03` | `TestP26FatiaParalelaComDependenciaNaOndaAvisa`, `TestP26FatiaSemTesteIndependenteAvisa` |

Uma task só.

Como reverter: cada fatia é um PR próprio; reverter o PR volta o comando ao comportamento de hoje.

## Notas por task
- **143-01:** estende a `P-26` em vez de criar check novo (`DUP-01`); a conferência nova só avisa nesta versão.

## Ordem na série 140 a 148
Sugestão: 140, 141 e 143 primeiro (pequenas, quase só texto); depois 145 e 146 (a 146 depende da 145); depois 144 e 147; por último 142 e 148 (a 148 pede ADR).
