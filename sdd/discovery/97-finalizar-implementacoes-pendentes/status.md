# Status — 97-finalizar-implementacoes-pendentes

**Estado:** em_execucao
**Atualizado:** 2026-11-30
**Sinal:** split do fix-97-02 feito (alvo 5.3.2); fila: 97-04, 97-06, 97-05, 97-07, 97-08

**Feito:**
- PR #213 (97-02, limpeza de worktrees) mesclado com `--admin`, por decisão do dono.
- Spec `fixes/fix-97-02-up-repete-prompts-e-worktrees.md` aprovada ([Seguir], 2026-11-30, PR #331).
- Split: `feat-97-04` (M, listagem real e `gc`), `feat-97-06` (S, tmux silencioso), `feat-97-05` (M, depende da 97-04), `feat-97-07` (S, `/limpar-worktrees`, depende da 97-04).
- Adendo D-d ao fix-97-02 (item 11): `feat-97-08` (M, `gh` no lugar do MCP do git, depende da 97-06). A 97-06 mantém `InstallPlan`.

**Pendências:**
- Construir 97-04, 97-06, 97-05, 97-07 e 97-08 (uma branch por feature).
- ADR-0036 nasce na 97-08.
- macOS e Windows seguem vermelhos no `main`; não são desta iniciativa.
