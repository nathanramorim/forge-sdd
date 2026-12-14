# Plano: 141 esclarecer a spec por categoria, uma pergunta por vez

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 141-01 varredura por categoria e uma pergunta por vez | menos lacuna chega ao Builder | S | — | `DUP-10` | `grep` em `sdd/memory/clarify.md`: `clara, parcial ou faltando`, `## Esclarecimentos` e `no máximo 5` |
| 1 | 141-02 comando /esclarecer | dá para esclarecer uma spec já escrita | S | 141-01 | `DUP-10`, `TST-02` | `TestScaffoldGeraComandoEsclarecer` |

Paralelo: 02 depois da 01.

Como reverter: cada fatia é um PR próprio; reverter o PR volta o comando ao comportamento de hoje.

## Notas por task
- **141-01:** reescrever as seções "Quando perguntar" e "Como agir" do `clarify.md`, mantendo os três sinais como gatilho.
- **141-02:** prompt de uma linha que aponta para o `clarify.md`; template e golden no mesmo PR.

## Ordem na série 140 a 148
Sugestão: 140, 141 e 143 primeiro (pequenas, quase só texto); depois 145 e 146 (a 146 depende da 145); depois 144 e 147; por último 142 e 148 (a 148 pede ADR).
