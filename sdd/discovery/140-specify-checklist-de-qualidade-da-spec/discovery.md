# Discovery 140: spec só segue sem dúvida aberta e com qualidade conferida

## Pedido do dono
"Eu acho que a gente pode fazer um discovery por comando das coisas que tem que ser feita e o que falta. E a gente fazer as entregas também por comando." (2026-12-12, depois da comparação do harness com o Spec Kit.)

Este é o discovery do comando **/specify**. Faz parte da série 140 a 148, um por comando do Spec Kit que o Forge ainda não cobre por inteiro.

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (cobrir o que falta em relação ao Spec Kit) e o limite (uma entrega por comando). As escolhas que mudam o resultado estão em `status.md`, seção "A confirmar (dono)".

## O que o Spec Kit faz
O `/specify` cria a pasta da feature, escreve a spec pelo modelo com no máximo 3 marcas `[NEEDS CLARIFICATION]` e gera `checklists/requirements.md`, o checklist de qualidade da spec (sem detalhe de implementação, requisito testável, critério de sucesso mensurável). A spec é validada contra esse checklist e corrigida antes de seguir (até 3 voltas).

## O que o Forge já faz (conferido na `main`, `ccfc970`)
- Cria a pasta da iniciativa e a branch pela skill (`.agents/skills/sdd-concepcao/SKILL.md`, passo 3; `forge next-id`).
- Exige seções obrigatórias e diz "Não aprove Spec sem essas seções" (mesma skill, passos 4 e 5).
- Confere o bloco de critérios no portão: sintaxe, linha `# negativo:` e padrões ruins (`P-25`, `internal/gate/criteria.go`).
- O Reviewer revisa a spec no ponto `spec` (`sdd-governanca/references/revisar.md`).

## O que falta
1. Nenhuma checagem de código procura **dúvida deixada em aberto** na spec: o modelo não tem marca de dúvida nem teto.
2. Nenhuma checagem vê **seção obrigatória vazia** (o título está lá, o conteúdo não).
3. A qualidade da spec só é vista pelo Reviewer (IA, nível 2 da escala). O Spec Kit também usa IA aqui, mas grava o checklist, o que deixa rastro.

## Para quem
O dono do projeto e os agentes que escrevem e revisam a spec.

## Regras de negócio
- **RN-1** A spec marca cada dúvida com `[DÚVIDA: ...]`, no máximo 3 por spec.
- **RN-2** O portão reprova a spec com marca `[DÚVIDA` aberta ou com seção obrigatória vazia, no ponto da Aprovação da spec.
- **RN-3** A checagem é determinística (Go), sem IA, e diz arquivo e linha.

## Escopo
**Dentro:** marca de dúvida no modelo da spec com teto; checagem nova no `forge gate` para dúvida aberta e seção vazia.

## Fora / depois
- Gerar um arquivo `checklists/requirements.md` como o Spec Kit (decidido: a checagem fica no portão).
- Branch criada por gancho: fica na 148.

## Riscos
| Risco | Mitigação |
|---|---|
| Spec antiga reprova de repente | a checagem vale só para spec da iniciativa em andamento (mesmo critério da `P-26`); arquivadas ficam de fora |
| Texto de exemplo com `[DÚVIDA` reprova | ignora blocos de código, como a `P-25` já faz com seções |
