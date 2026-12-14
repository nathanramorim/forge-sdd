# Discovery 142: o plano registra a pesquisa e os contratos

## Pedido do dono
"Eu acho que a gente pode fazer um discovery por comando das coisas que tem que ser feita e o que falta. E a gente fazer as entregas também por comando." (2026-12-12, depois da comparação do harness com o Spec Kit.)

Este é o discovery do comando **/plan**. Faz parte da série 140 a 148, um por comando do Spec Kit que o Forge ainda não cobre por inteiro.

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (cobrir o que falta em relação ao Spec Kit) e o limite (uma entrega por comando). As escolhas que mudam o resultado estão em `status.md`, seção "A confirmar (dono)".

## O que o Spec Kit faz
O `/plan` lê a spec e a constituição, para se ferir a constituição sem justificativa e faz duas fases: **fase 0** gera `research.md`, que resolve cada dúvida técnica com decisão, motivo e alternativas; **fase 1** gera `data-model.md`, `contracts/` e `quickstart.md` (roteiro de teste).

## O que o Forge já faz (conferido na `main`, `ccfc970`)
- O planner lê a spec e mapeia os IDs da constituição (`sdd-planejamento/SKILL.md`).
- `plan.md` com fatias, até 7 tasks por onda, dependências, paralelo e `## Fatias e validação` (como validar e reverter).
- `criteria.md` com `## Modelo do módulo`, decisões aplicadas, C4 e sequência.
- A `P-26` exige `plan.md` na iniciativa.

## O que falta
1. Não há lugar fixo para a **pesquisa**: decisão, motivo e alternativas ficam soltos no texto quando aparecem.
2. Não há seção de **contratos** (forma de flag, JSON ou arquivo que a feature muda), mesmo com `TST-02` pedindo golden quando o contrato muda.
3. O roteiro de teste existe só quando a feature tem verificação manual.

## Para quem
O dono do projeto e os agentes que escrevem e revisam a spec.

## Regras de negócio
- **RN-1** Toda incógnita técnica da spec vira uma linha em `## Pesquisa`: pergunta, decisão, motivo, alternativas e fonte.
- **RN-2** Spec que muda contrato de CLI, JSON ou arquivo traz `## Contratos` com a forma antes e depois.
- **RN-3** As duas seções moram no `criteria.md` (sem arquivo novo), para não estourar o orçamento de contexto (`P-24`).

## Escopo
**Dentro:** duas seções novas no modelo da spec e na skill do planner; checagem no portão de que `## Contratos` existe quando a spec cita golden ou flag nova.

## Fora / depois
- Arquivos separados `research.md`, `data-model.md` e `quickstart.md` (decidido: as seções moram no `criteria.md`).
- Subagentes de pesquisa em paralelo, como o Spec Kit sugere.

## Riscos
| Risco | Mitigação |
|---|---|
| Seção vazia vira burocracia | a seção só é exigida quando há incógnita ou contrato; a 140 já reprova seção obrigatória vazia |
| Detecção de contrato erra | a checagem só avisa (modo observação) na primeira versão |
