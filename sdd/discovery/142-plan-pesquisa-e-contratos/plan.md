# Plano: 142 o plano registra a pesquisa e os contratos

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 142-01 seções de pesquisa e contratos no modelo | decisões técnicas com motivo e alternativas num lugar só | S | 140-01 | `DUP-10`, `TST-02` | `TestTemplateSpecTemPesquisaEContratos` |
| 2 | 142-02 aviso de contrato sem seção | mudança de contrato não passa sem forma escrita | S | 142-01 | `TST-02`, `TST-03` | `TestP32FlagNovaSemContratosAvisa`, `TestP32SemMudancaDeContratoPassa` |

Paralelo: 02 depois da 01.

Depende da 140: a 142-01 espera a 140-01, que reprova seção obrigatória vazia.

Como reverter: cada fatia é um PR próprio; reverter o PR volta o comando ao comportamento de hoje.

## Notas por task
- **142-01:** texto nas skills e no template; golden no mesmo PR.
- **142-02:** só aviso (Passed verdadeiro), como a `P-27` na primeira versão.

## Ordem na série 140 a 148
Sugestão: 140, 141 e 143 primeiro (pequenas, quase só texto); depois 145 e 146 (a 146 depende da 145); depois 144 e 147; por último 142 e 148 (a 148 pede ADR).
