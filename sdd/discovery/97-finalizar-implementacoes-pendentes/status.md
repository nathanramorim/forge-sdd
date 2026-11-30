# Status — 97-finalizar-implementacoes-pendentes

**Estado:** em_execucao
**Atualizado:** 2026-11-30
**Sinal:** split do fix-97-02 feito (alvo 5.3.2); fila: 97-04, 97-06, 97-05, 97-07

**Feito:**
- PR #213 (97-02, limpeza de worktrees) mesclado com `--admin`, por decisão do dono.
- Spec `fixes/fix-97-02-up-repete-prompts-e-worktrees.md` aprovada ([Seguir], 2026-11-30, PR #331).
- Split: `feat-97-04` (M, listagem real e `gc`), `feat-97-06` (S, tmux silencioso), `feat-97-05` (M, depende da 97-04), `feat-97-07` (S, `/limpar-worktrees`, depende da 97-04; item 9 separado conforme a spec).

**Pendências:**
- Construção das 97-04, 97-06, 97-05 e 97-07 (uma branch por feature).
- macOS e Windows seguem vermelhos no `main`; não são desta iniciativa.
