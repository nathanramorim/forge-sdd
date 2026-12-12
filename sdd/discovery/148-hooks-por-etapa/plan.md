# Plano: 148 ganchos antes e depois de cada etapa, em qualquer CLI

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 148-01 contrato e execução dos ganchos de etapa | automação antes e depois de cada etapa, em qualquer CLI | M | — | `FLX-05`, `SEG-03`, `ARQ-05` | `TestEtapaObrigatorioFalhaPara`, `TestEtapaOpcionalFalhaAvisa`, `TestEtapaDryRunNaoExecuta`, `TestHookEtapaRecusaEtapaDesconhecida` |
| 2 | 148-02 ganchos chamados nos comandos e padrões | commit e contexto atualizados sem o agente lembrar | S | 148-01 | `DUP-10`, `TST-02` | `TestScaffoldGeraGanchosPadrao` |
| 2 | 148-03 doctor mostra os ganchos de etapa | sabe o que roda e em qual CLI | S | 148-01 | `TST-03` | `TestDoctorListaGanchosDeEtapa` |

Paralelo: 01; depois 02 e 03 juntas.

Como reverter: cada fatia é um PR próprio; reverter o PR volta o comando ao comportamento de hoje.

## Notas por task
- **148-01:** ADR nova no mesmo PR; argv sem shell.
- **148-02:** padrões: commit opcional depois da discovery e do plano; atualizar o brief depois do plano.
- **148-03:** lista etapa, comando e se é obrigatório.

## Ordem na série 140 a 148
Sugestão: 140, 141 e 143 primeiro (pequenas, quase só texto); depois 145 e 146 (a 146 depende da 145); depois 144 e 147; por último 142 e 148 (a 148 pede ADR).
