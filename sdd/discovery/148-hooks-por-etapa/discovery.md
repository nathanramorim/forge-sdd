# Discovery 148: ganchos antes e depois de cada etapa, em qualquer CLI

## Pedido do dono
"Eu acho que a gente pode fazer um discovery por comando das coisas que tem que ser feita e o que falta. E a gente fazer as entregas também por comando." (2026-12-12, depois da comparação do harness com o Spec Kit.)

Este é o discovery do comando **hooks antes e depois de cada comando**. Faz parte da série 140 a 148, um por comando do Spec Kit que o Forge ainda não cobre por inteiro.

## Clarify (`sdd/memory/clarify.md`)
O pedido traz o critério (cobrir o que falta em relação ao Spec Kit) e o limite (uma entrega por comando). As escolhas que mudam o resultado estão em `status.md`, seção "A confirmar (dono)".

## O que o Spec Kit faz
Cada comando roda ganchos **antes** e **depois**, declarados por extensões em `extension.yml`. A extensão `git` inicia o repo antes do `/constitution`, cria a branch antes do `/specify` e faz commit opcional antes e depois dos outros. A extensão `agent-context` atualiza o `CLAUDE.md` depois do `/specify` e do `/plan`.

## O que o Forge já faz (conferido na `main`, `ccfc970`)
- Três ganchos de **evento** do Claude Code: `SessionStart` (doctor), `PreToolUse` (`pr_guard`, ADR-0027) e `UserPromptSubmit` (inbox), em `internal/scaffold/hooks.go`.
- `forge hook pr-guard` e `forge hook spec-merge` já existem, escondidos (`cmd/forge-sdd/hook.go`).
- O doctor avisa que só o Claude Code roda ganchos; Gemini, Copilot e Codex não têm barreira local.

## O que falta
1. Não existe gancho **por etapa** (antes e depois de discovery, plano, build, revisão).
2. O que existe só vale no Claude Code.
3. Commit, branch e atualização de contexto ficam a cargo do agente lembrar.

## Para quem
O dono do projeto e os agentes que escrevem e revisam a spec.

## Regras de negócio
- **RN-1** Os ganchos de etapa são declarados no `forge.json`: `hooks.antes.<etapa>` e `hooks.depois.<etapa>`, cada um com comando e se é obrigatório.
- **RN-2** Quem roda é o próprio forge (`forge hook etapa --antes <etapa>`), chamado no início e no fim de cada comando; por isso vale em qualquer CLI.
- **RN-3** Comando só vem do `forge.json` do projeto e roda com argv explícito, sem shell.
- **RN-4** Gancho obrigatório que falha para a etapa; opcional só avisa.
- **RN-5** `--dry-run` mostra o que rodaria sem rodar.

## Escopo
**Dentro:** contrato no `forge.json`, execução pelo `forge hook etapa`, chamada nos comandos, ganchos padrão no scaffold e o doctor mostrando quais estão ativos.

## Fora / depois
- Extensões de terceiros instaladas por URL.
- Trocar os ganchos de evento do Claude que já existem.

## Riscos
| Risco | Mitigação |
|---|---|
| O agente esquece de chamar o gancho | nas CLIs com ganchos nativos, o Claude chama também pelo `UserPromptSubmit`; o doctor mede quantas etapas tiveram gancho |
| Comando malicioso no `forge.json` | só o dono edita; argv sem shell (`SEG-03`); o doctor lista os comandos |
