# Status: 132-orquestrador-delega-a-subagentes

**Status:** spec-para-revisao; aprovada (vale com o merge do PR pelo dono).
**Próximo passo:** o dono mescla; depois `/split-features`.

## Decisões (dono, 06/12/2026: D1–D8 sim)
- **D1** Teto: `builder.max_parallel_tasks` vira teto total, padrão 2. Não: fica 3.
- **D2** 126-11 (nomes) ao backlog. Não: vira 132-07 após a 132-05.
- **D3** 126-14 (tmux sob demanda) ao backlog. Não: vira 132-07.
- **D4** Sem fila `discovery`; Discovery é subagente ou worker. Não: 126-13 volta após a 132-03.
- **D5** Codex, Gemini e Copilot só por worker. Não: feature gera os agentes nativos.
- **D6** Job isolado no worktree: paralelo interno 1, sem aninhar. Não: teto N vezes o interno.
- **D7** `isolation` e `omitClaudeMd` no builder e pm-architect. Não: dica, com CLAUDE.md.
- **D8** Dispatch usa `BranchDaFeature`: paralelo na iniciativa. Não: só entre iniciativas, sem esse teste.
