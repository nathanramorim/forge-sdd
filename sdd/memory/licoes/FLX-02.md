# Lições Aprendidas — FLX-02

Lições associadas à rule `FLX-02` da Constituição (mais recentes primeiro).

- features paralelas com entrada própria no history.md: cada merge gerou conflito, push forçado e nova rodada de CI nas irmãs → mesclar em ordem de dependência assim que o CI fica verde e rebasear as irmãs logo em seguida (sdd/discovery/97-finalizar-implementacoes-pendentes/fixes/fix-97-02-up-repete-prompts-e-worktrees.md)
- criar a branch a partir da main local sem 'git fetch' (57 commits atrás) obrigou rebase e push forçado, que o classificador nega → rodar git fetch e partir de origin/main; se o push forçado for negado, abrir PR novo e fechar o antigo, sem contornar (sdd/discovery/118-upgrade-completo-da-beta/status.md)
