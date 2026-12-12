# Discovery 147: no fim da iniciativa, conferir se o código entrega tudo o que a spec pediu

## Pedido do dono
"Eu acho que a gente pode fazer um discovery por comando das coisas que tem que ser feita e o que falta. E a gente fazer as entregas também por comando." (2026-12-12, depois da comparação do harness com o Spec Kit.)

Este é o discovery do comando **/converge**. Faz parte da série 140 a 148, um por comando do Spec Kit que o Forge ainda não cobre por inteiro.

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (cobrir o que falta em relação ao Spec Kit) e o limite (uma entrega por comando). As escolhas que mudam o resultado estão em `status.md`, seção "A confirmar (dono)".

## O que o Spec Kit faz
O `/converge` lê spec, plano e tarefas como a intenção, avalia o código de hoje (não as marcas de feito) e classifica o que falta: não atendido, incompleto, só em parte. Se falta algo, acrescenta uma `Phase N: Convergence` ao `tasks.md` com as tarefas que faltam. Se nada falta, diz que convergiu e não mexe em nada.

## O que o Forge já faz (conferido na `main`, `ccfc970`)
- `/revisar` roda, **por task**, os critérios da spec da feature e o `forge gate` (Camada A), e audita o diff (Camada B).
- `forge gate --executar-criterios --spec` executa o bloco de uma spec.
- `forge archive` arquiva a iniciativa (`internal/pipeline/archive.go`).

## O que falta
1. Ninguém roda **todos** os critérios da `criteria.md` da iniciativa no fim, sobre a `main` já com todas as features.
2. Ninguém confere cada `RN-x` contra o código final.
3. O que falta não volta para o plano: o arquivamento acontece sem essa prova.

## Para quem
O dono do projeto e os agentes que escrevem e revisam a spec.

## Regras de negócio
- **RN-1** No fim da iniciativa, o portão roda o bloco de critérios da `criteria.md` inteira.
- **RN-2** O Reviewer confere cada `RN-x` contra o código, só leitura, e classifica o que falta.
- **RN-3** O que falta vira a onda `Convergência` no `plan.md`, com tasks novas; nada de código direto.
- **RN-4** O `forge archive` só arquiva com convergência registrada.

## Escopo
**Dentro:** flag no portão para a iniciativa; comando `/convergir`; onda de convergência no plano; trava no arquivamento.

## Fora / depois
- Corrigir o código no próprio comando.

## Riscos
| Risco | Mitigação |
|---|---|
| Critério antigo quebra depois de outra iniciativa | a falha vira task na convergência, que é o objetivo |
| Arquivar fica mais lento | a convergência roda uma vez por iniciativa |
