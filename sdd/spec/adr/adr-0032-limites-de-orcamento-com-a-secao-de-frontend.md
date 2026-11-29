# ADR-0032: Limites de orçamento com a seção de frontend e UX

- **Data:** 2026-11-29
- **Status:** `aceito` (Gate 1 revalidado pelo dono em 29/11/2026)
- **Regras afetadas (IDs da constitution):** `DUP-04` (limite com definição única), `FLX-05`; nenhum texto da Constituição deste repositório muda
- **Autor / Responsável:** Discovery (iniciativa 124), dono do projeto

> Numeração: em 29/11/2026, nenhuma branch local ou remota usava a 0032; a 0029 e a 0030 são da 6.0 beta e a 0031 é da mesma iniciativa.

## Contexto

A ADR-0003 fixou a Constituição gerada em até 9.216 bytes (`P-24` e teste do scaffold) e o conjunto de leitura de `/discovery` em até 22 KB (teste do scaffold). A seção `UXI` da ADR-0031 ocupa 890 bytes e estoura os dois. O dono decidiu (29/11/2026) subir os limites.

## Medição (bytes)

Feita em 29/11/2026 numa cópia temporária do commit `54411c2`, com a seção, a rule, a linha no README e o prefixo aplicados, sem o passo de acréscimo do `update`. "Padrão" é a configuração do teste (`demo`, `go`, sem banco, quatro agentes); "longo" usa nome de 50 caracteres, `typescript` e `postgres`.

| Medida | Antes | Depois | Limite atual | Limite proposto | Folga |
|---|---|---|---|---|---|
| Constituição gerada, padrão | 8.995 | 9.885 | 9.216 | 10.240 | 355 |
| Constituição gerada, longo | 9.053 | 9.943 | 9.216 | 10.240 | 297 |
| Constituição do golden | 8.999 | 9.889 | 9.216 | 10.240 | 351 |
| `/discovery`, padrão | 22.425 | 23.315 | 22.528 | 24.576 | 1.261 |
| `/discovery`, longo | 22.767 | 23.657 | 22.528 | 24.576 | 919 |
| `/implementar`, padrão | 7.349 | 7.349 | 15.360 | sem mudança | 8.011 |

- Com os dois limites atuais, falham só `TestContextBudget_ConstitutionDoScaffoldDentroDoLimite` e `TestContextBudget_ConjuntoDeLeituraPorComando`; o `TestGoldenInit` falha até o golden ser regenerado e o `.gitattributes` que o `-update` deixa ser apagado. Com os limites propostos e o golden certo, `internal/gate` e `internal/scaffold` passam, e os demais pacotes já passavam.
- A configuração "longo" **já passa hoje** de 22.528 em `/discovery` (22.767); o teste só mede a padrão.
- O parecer da revisão mediu 23.268 e 9.842 com o texto anterior (prefixo `UX`, sem a frase do servidor). A diferença de 47 bytes é exatamente essa mudança: os números conferem.
- Outros comandos da concepção, sem limite em teste: `nova-feature` 21.685, `novo-fix` 21.346, `constitution` 20.171 e `c4-architecture` 19.100 (configuração longa).
- Projeto 5.0 que recebe a seção: 9.028 + 890 = 9.918, dentro do proposto. Constituição de usuário acima do limite gera só aviso no `P-24`.
- Este repositório: Constituição em 9.209 bytes (7 de folga hoje; 1.031 com o proposto). O conjunto de `/discovery` daqui soma 36.229 bytes e nenhum teste o mede; esta ADR não o altera.
- Linha 6.0 (`claude/project-thread-kv01c3`, commit `af1309d`, só leitura): com a mesma seção, 9.885 e 23.336, também dentro do proposto.

## Opções Consideradas

1. **Enxugar o template para caber:** exigiria cortar pelo menos 669 bytes da Constituição e 787 do conjunto de leitura, reescrevendo regras que não são desta iniciativa.
2. **Deixar os IDs só na rule:** contraria `GOV-04`, que manda a rule citar IDs da Constituição.
3. **Subir para 10.240 e 23,5 KB (24.064):** cobre a medição, com 407 bytes de folga no `/discovery` longo.
4. **Subir para 10.240 e 24 KB (24.576):** valores redondos, com folga entre 3% e 5%.

## Decisão

Opção 4, como proposta ao dono:

- `gate.MaxConstitutionSize`: de 9.216 para **10.240** bytes.
- `maxDiscoveryReadSet` (`internal/scaffold/budget_test.go`): de 22 KB para **24 KB** (24.576 bytes).
- Sem mudança: instruções raiz 1.536, `SKILL.md` 2.048, adaptador de comando 300, subagente e chatmode 420, conjunto do Builder 15 KB.

Supersede em parte a ADR-0003 (só esses dois limites). A nota no cabeçalho da ADR-0003 entra junto com a mudança dos limites.

## Consequências

- **Positivas:** a seção cabe sem reescrever outras regras; os dois limites voltam a ter folga.
- **Negativas / Trade-offs:** o `/discovery` de um projeto novo fica cerca de 4% maior; a folga da Constituição segue pequena, e a próxima seção volta a exigir decisão. O limite vale também para a Constituição deste repositório.
- **Ações de acompanhamento:** mudar as duas constantes antes do template; replicar na 6.0 junto com a seção.
