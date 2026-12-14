# Discovery 144: conferir se discovery, critérios e plano batem antes da aprovação

## Pedido do dono
"Eu acho que a gente pode fazer um discovery por comando das coisas que tem que ser feita e o que falta. E a gente fazer as entregas também por comando." (2026-12-12, depois da comparação do harness com o Spec Kit.)

Este é o discovery do comando **/analyze**. Faz parte da série 140 a 148, um por comando do Spec Kit que o Forge ainda não cobre por inteiro.

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (cobrir o que falta em relação ao Spec Kit) e o limite (uma entrega por comando). As escolhas que mudam o resultado estão em `status.md`, seção "A confirmar (dono)".

## O que o Spec Kit faz
O `/analyze` é **só leitura**. Lê spec, plano e tarefas e procura duplicação, ambiguidade, requisito sem tarefa, tarefa sem requisito, termos diferentes para a mesma coisa e conflito com a constituição. Classifica em crítico, alto, médio e baixo (conflito com a constituição é sempre crítico), até 50 achados, e só sugere correção: o dono aprova.

## O que o Forge já faz (conferido na `main`, `ccfc970`)
- O Reviewer revisa a spec no ponto `spec`, com parecer `conforme`, `violacao` ou `duvida` e severidade alta, média ou baixa (`sdd-governanca/references/veredito.md`).
- `S-02` confere a honestidade do `O que já existe`.
- A `P-26` confere que o plano existe; a `P-25` confere o bloco de critérios.

## O que falta
1. Ninguém confere a **cobertura**: cada `RN-x` da discovery aparece num critério e numa task do plano? Cada task aponta para uma regra?
2. Ninguém procura **termo trocado** entre os arquivos.
3. O Reviewer olha a spec, mas o roteiro dele é para diff; não há passo de coerência entre os três arquivos.

## Para quem
O dono do projeto e os agentes que escrevem e revisam a spec.

## Regras de negócio
- **RN-1** A cobertura é calculada em Go, sem IA: tabela `RN-x` → critério → task, com o que sobra de cada lado.
- **RN-2** O comando `/analisar` é só leitura (`SEG-06`): não muda arquivo, só sugere.
- **RN-3** Conflito com a constituição é sempre a maior severidade.
- **RN-4** O resultado usa o contrato de parecer que já existe (`veredito.md`).

## Escopo
**Dentro:** mapa de cobertura no portão; comando `/analisar` na skill de governança; passo no roteiro antes da Aprovação da spec.

## Fora / depois
- Análise de termos por IA além do que o Reviewer já faz.
- Editar a spec automaticamente.

## Riscos
| Risco | Mitigação |
|---|---|
| RN sem ID não é achada | nem a 140 nem a skill de concepção pedem `RN-x` hoje; o mapa de cobertura trata regra sem ID como achado |
| Mais um passo antes da aprovação | roda dentro da revisão da spec que já existe, sem sessão nova |
