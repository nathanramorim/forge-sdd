# Discovery 145: checklist que testa a qualidade dos requisitos, por foco

## Pedido do dono
"Eu acho que a gente pode fazer um discovery por comando das coisas que tem que ser feita e o que falta. E a gente fazer as entregas também por comando." (2026-12-12, depois da comparação do harness com o Spec Kit.)

Este é o discovery do comando **/checklist**. Faz parte da série 140 a 148, um por comando do Spec Kit que o Forge ainda não cobre por inteiro.

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (cobrir o que falta em relação ao Spec Kit) e o limite (uma entrega por comando). As escolhas que mudam o resultado estão em `status.md`, seção "A confirmar (dono)".

## O que o Spec Kit faz
O `/checklist` gera um checklist que testa **os requisitos, não o código** ("testes unitários para a escrita"). Faz até 3 perguntas sobre o foco (segurança, UX, API...), gera `checklists/<foco>.md` com itens `CHK001` em diante, agrupados por completude, clareza, consistência, cobertura e mensurabilidade, e diz o caminho e quantos itens criou. Quem marca os itens é o revisor.

## O que o Forge já faz (conferido na `main`, `ccfc970`)
- Seções obrigatórias da spec (`sdd-concepcao/SKILL.md`).
- `forge gate` com os checks `P-xx` e a `P-25` nos critérios.
- Nada gera checklist de requisitos por foco.

## O que falta
1. Não há comando para gerar checklist de requisitos.
2. Não há arquivo de checklist na pasta da iniciativa nem leitura de quantos itens estão abertos (o que a 146 precisa).

## Para quem
O dono do projeto e os agentes que escrevem e revisam a spec.

## Regras de negócio
- **RN-1** `/checklist <foco>` gera `checklists/<foco>.md` na pasta da iniciativa, com `CHK001` em diante.
- **RN-2** Cada item pergunta sobre o requisito escrito, nunca sobre o código.
- **RN-3** Rodar de novo no mesmo foco acrescenta itens a partir do último número.
- **RN-4** O Go conta itens marcados e abertos por arquivo, sem IA.

## Escopo
**Dentro:** comando `/checklist`, reference na skill de concepção, contagem em Go.

## Fora / depois
- Marcar itens automaticamente.
- Checklists globais do projeto: só por iniciativa.

## Riscos
| Risco | Mitigação |
|---|---|
| Checklist vira papel | só gera quando o dono pede e só trava a construção pela 146 se ele quiser (D1 da 146) |
