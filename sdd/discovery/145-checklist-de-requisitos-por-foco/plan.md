# Plano: 145 checklist que testa a qualidade dos requisitos, por foco

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 145-01 comando /checklist | pede um checklist de requisitos com um comando | S | — | `DUP-10`, `TST-02` | `TestScaffoldGeraComandoChecklist` |
| 1 | 145-02 contagem de itens abertos | sabe na hora quanto falta marcar | S | — | `ARQ-06`, `TST-03` | `TestChecklistsContaAbertosEMarcados`, `TestChecklistsSemPastaSaiVazio` |

Paralelo: 01 e 02 juntas.

Como reverter: cada fatia é um PR próprio; reverter o PR volta o comando ao comportamento de hoje.

## Notas por task
- **145-01:** prompt fino, template e golden no mesmo PR.
- **145-02:** lê `- [ ]` e `- [x]`; ignora blocos de código.

## Ordem na série 140 a 148
Sugestão: 140, 141 e 143 primeiro (pequenas, quase só texto); depois 145 e 146 (a 146 depende da 145); depois 144 e 147; por último 142 e 148 (a 148 pede ADR).
