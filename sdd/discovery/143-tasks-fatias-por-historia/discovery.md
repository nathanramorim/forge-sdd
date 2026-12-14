# Discovery 143: cada fatia do plano é uma história com teste independente

## Pedido do dono
"Eu acho que a gente pode fazer um discovery por comando das coisas que tem que ser feita e o que falta. E a gente fazer as entregas também por comando." (2026-12-12, depois da comparação do harness com o Spec Kit.)

Este é o discovery do comando **/tasks**. Faz parte da série 140 a 148, um por comando do Spec Kit que o Forge ainda não cobre por inteiro.

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (cobrir o que falta em relação ao Spec Kit) e o limite (uma entrega por comando). As escolhas que mudam o resultado estão em `status.md`, seção "A confirmar (dono)".

## O que o Spec Kit faz
O `/tasks` gera `tasks.md` com fase de preparo, fase de base e **uma fase por história do usuário**, em ordem de prioridade. Cada história tem objetivo e **teste independente**. Tarefas numeradas `T001` em diante, com `[P]` nas paralelas e `[US1]` na história.

## O que o Forge já faz (conferido na `main`, `ccfc970`)
- `plan.md` com fatias verticais e a coluna "O que o dono ganha" (`sdd-planejamento/SKILL.md`).
- Dependências, "Paralelo:" em texto e até 7 tasks por onda.
- Um arquivo de feature por task no `/split-features`, com critérios executáveis.
- A fila (`queue.json`) e `PodeComecar` (`internal/pipeline/onda.go:46`) já sabem o que pode rodar junto.

## O que falta
1. A fatia diz o ganho, mas não **para quem** nem o **teste independente** que prova a história sozinha.
2. O paralelo está em texto livre; nada confere se o texto bate com as dependências da tabela.

## Para quem
O dono do projeto e os agentes que escrevem e revisam a spec.

## Regras de negócio
- **RN-1** Cada fatia do `plan.md` diz a história (quem ganha o quê) e o teste independente.
- **RN-2** A tabela traz a coluna `Paralela` (sim ou não), conferida contra a coluna de dependência.
- **RN-3** A conferência começa só avisando: não reprova o portão (decisão do dono, 2026-12-14).

## Escopo
**Dentro:** colunas novas na tabela do plano e conferência no portão.

## Fora / depois
- Numeração `T001` e arquivo `tasks.md`: o Forge já tem ID por feature e a fila.

## Riscos
| Risco | Mitigação |
|---|---|
| Planos antigos sem as colunas | a conferência vale só para iniciativa em andamento |
