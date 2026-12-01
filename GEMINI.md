# GEMINI.md — forge-sdd

forge-sdd: stack . Fluxo por feature em `sdd/FLOW.md`.

## Ciclo por comando
1. **READ-MIN:** Discovery começa por `forge brief`; `forge status`; Builder e Governança leem também `sdd/memory/lessons.md`.
2. **PLAN:** reporte a intenção, aguarde confirmação e pergunte se vai para um subagente.
3. **ACT:** leia o arquivo da skill em `.agents/skills/sdd-*` (sem a ferramenta Skill), só o do comando.
4. **WRITE:** apenas arquivos do escopo.
5. **CLOSE:** atualize o `status.md` da iniciativa e grave telemetria (`forge session record`).

## Onde está cada coisa
- `sdd/memory/constitution.md`: regras por ID; leia só os IDs da tarefa (`forge context`).
- `sdd/discovery/<id>-<nome>/`: discovery, criteria, plan, status, queue, features e fixes.
- `.agents/rules/`: como cumprir a Constitution. `.agents/skills/sdd-*`: as 3 sessões.

## Comandos
`/discovery`, `/split-features`, `/implementar [feature]`, `/revisar`, `/status`, `/nova-feature`, `/novo-fix`, `/archive`, `/doctor`, `/limpar-worktrees`, `/upgrade-sdd`, `/constitution`, `/c4-architecture`, `/tutorial` (`.gemini/prompts/`, `.gemini/skills/`).

## Regras
- Nunca commite em `main`; uma branch por iniciativa.
- Uma estação, uma responsabilidade; a Governança só lê.
- Respostas de planejamento até 500 tokens; o detalhe vai para as skills.
- MCP `context7` em `.gemini/mcp.json` (`sdd/memory/mcps.md`); `gh` (PR e checks) e `git` pelo terminal.
