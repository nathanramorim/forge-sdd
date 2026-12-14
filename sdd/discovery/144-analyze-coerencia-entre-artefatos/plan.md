# Plano: 144 conferir se discovery, critérios e plano batem antes da aprovação

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 144-01 mapa de cobertura no portão | vê na hora regra sem teste e task sem motivo | M | — | `ARQ-06`, `TST-03` | `TestCoberturaRegraSemCriterio`, `TestCoberturaTaskSemRegra`, `TestCoberturaTudoCobertoSaiVazio` |
| 1 | 144-02 comando /analisar só leitura | um parecer de coerência antes de aprovar | S | 144-01 | `SEG-06`, `FLX-08`, `DUP-10` | `TestScaffoldGeraComandoAnalisar` |

Paralelo: 02 depois da 01.

Como reverter: cada fatia é um PR próprio; reverter o PR volta o comando ao comportamento de hoje.

## Notas por task
- **144-01:** lê `discovery.md`, `criteria.md` e `plan.md` da iniciativa; saída texto e `--json`.
- **144-02:** roda `forge gate --cobertura`, junta a leitura semântica e registra o parecer pelo `forge queue review --ponto spec`.

## Ordem na série 140 a 148
Sugestão: 140, 141 e 143 primeiro (pequenas, quase só texto); depois 145 e 146 (a 146 depende da 145); depois 144 e 147; por último 142 e 148 (a 148 pede ADR).
