# Plano: 146 a construção para se o checklist tiver item aberto

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 146-01 portão do checklist antes de construir | nada é construído sobre requisito ainda em dúvida | S | 145-02 | `FLX-01`, `TST-03` | `TestPodeComecarBarraChecklistAberto`, `TestPodeComecarSemChecklistIgualHoje`, `TestLiberacaoDoDonoSegueComChecklistAberto`, `TestLiberacaoForaDaPrincipalNaoVale` |

Uma task só, depois da 145-02.

Como reverter: cada fatia é um PR próprio; reverter o PR volta o comando ao comportamento de hoje.

## Notas por task
- **146-01:** mensagem no `forge status`; registro da liberação no `status.md` da iniciativa, lido só da `main` (`gate.ArquivoDaPrincipal`).

## Ordem na série 140 a 148
Sugestão: 140, 141 e 143 primeiro (pequenas, quase só texto); depois 145 e 146 (a 146 depende da 145); depois 144 e 147; por último 142 e 148 (a 148 pede ADR).
