# Status: 132-orquestrador-delega-a-subagentes

**Status:** spec-para-revisao. PR em draft; nenhum código.
**Próximo passo:** Conferência 1; depois o dono mescla e roda `/split-features`.

## A confirmar (dono)
- **D1** Teto: `builder.max_parallel_tasks` vira teto total, padrão 2. Rec.: sim. Não: fica 3.
- **D2** 126-11 (nomes) ao backlog. Rec.: sim. Não: vira 132-07 após a 132-05.
- **D3** 126-14 (tmux sob demanda) ao backlog. Rec.: sim. Não: vira 132-07.
- **D4** Sem fila `discovery`; Discovery é subagente ou worker. Rec.: sim. Não: 126-13 volta após a 132-03.
- **D5** Codex, Gemini e Copilot só por worker. Rec.: sim. Não: feature gera os agentes nativos.
- **D6** Job isolado no worktree: paralelo interno 1, sem aninhar. Rec.: sim. Não: teto N vezes o interno.
- **D7** `isolation` e `omitClaudeMd` no builder e pm-architect. Rec.: sim. Não: dica, com CLAUDE.md.
- **D8** Dispatch usa `BranchDaFeature`: paralelo na iniciativa. Rec.: sim. Não: só entre iniciativas, sem esse teste.
