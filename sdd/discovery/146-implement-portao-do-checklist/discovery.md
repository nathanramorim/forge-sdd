# Discovery 146: a construção para se o checklist tiver item aberto

## Pedido do dono
"Eu acho que a gente pode fazer um discovery por comando das coisas que tem que ser feita e o que falta. E a gente fazer as entregas também por comando." (2026-12-12, depois da comparação do harness com o Spec Kit.)

Este é o discovery do comando **/implement**. Faz parte da série 140 a 148, um por comando do Spec Kit que o Forge ainda não cobre por inteiro.

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (cobrir o que falta em relação ao Spec Kit) e o limite (uma entrega por comando). As escolhas que mudam o resultado estão em `status.md`, seção "A confirmar (dono)".

## O que o Spec Kit faz
Antes de construir, o `/implement` lê todos os checklists: se algum tiver item aberto, mostra a tabela e **para e pergunta** se segue. Depois executa por fase, respeitando ordem e paralelas, marca cada tarefa feita e para no primeiro erro.

## O que o Forge já faz (conferido na `main`, `ccfc970`)
- O Builder lê o critério primeiro e encerra se já estiver atendido (`sdd-build/SKILL.md`, passo 3).
- `go vet`, testes do critério e `forge gate` com saída 0 antes do commit.
- `PodeComecar` (`internal/pipeline/onda.go:46`) só libera task com a predecessora pronta.
- Worktree e paralelo pela esteira; retrabalho com teto.

## O que falta
1. Nenhum portão olha checklist antes de começar (a 145 cria o checklist).

## Para quem
O dono do projeto e os agentes que escrevem e revisam a spec.

## Regras de negócio
- **RN-1** Com checklist da iniciativa com item aberto, a task não começa e o motivo aparece no status.
- **RN-2** O dono pode seguir mesmo assim, com uma linha no `status.md` da iniciativa. A linha só vale lida da `main`: escrita só na branch ou na árvore de trabalho não libera (decisão do dono, 2026-12-14).
- **RN-3** Sem pasta `checklists/`, nada muda.

## Escopo
**Dentro:** checagem em `PodeComecar` e no passo do Builder; registro da liberação do dono.

## Fora / depois
- Marcar item pelo Builder.

## Riscos
| Risco | Mitigação |
|---|---|
| Trava a esteira à toa | só vale para iniciativa com checklist; o dono libera em uma linha |
