# Copilot Instructions — demo
<!-- forge-sdd:generated -->

demo: stack go.

## Ciclo por comando
1. **READ-MIN:** Discovery começa por `forge brief`; `forge status`; Builder e Governança leem também `sdd/memory/lessons.md`.
2. **PLAN:** confirme intenção; priorize a esteira com handoff a Builder/Reviewer.
3. **ACT:** leia o arquivo da skill em `.agents/skills/sdd-*` (sem a ferramenta Skill), só o do comando.
4. **WRITE:** apenas arquivos do escopo.
5. **CLOSE:** atualize o `status.md` da iniciativa e grave telemetria (`forge session record`).

## Onde está cada coisa
- `sdd/memory/constitution.md`: regras por ID; leia só os IDs da tarefa (`forge context`).
- `sdd/discovery/<id>-<nome>/`: discovery, criteria, plan, status, queue, features e fixes.
- `.agents/rules/`: como cumprir a Constitution. `.agents/skills/sdd-*`: as 3 sessões.

## Comandos
`/discovery`, `/split-features`, `/implementar [feature]`, `/revisar`, `/status`, `/nova-feature`, `/novo-fix`, `/archive`, `/doctor`, `/limpar-worktrees`, `/upgrade-sdd`, `/constitution`, `/c4-architecture`, `/tutorial` (`.github/prompts/`, `.github/chatmodes/`).

## Regras
- Nunca commite em `main`; uma branch por iniciativa.
- Uma estação, uma responsabilidade; a Governança só lê.
- Respostas de planejamento até 500 tokens; o detalhe vai para as skills.
- MCP `context7` (`sdd/memory/mcps.md`); `gh` (PR e checks) e `git` pelo terminal.
