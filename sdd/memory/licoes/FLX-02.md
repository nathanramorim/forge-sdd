# Lições Aprendidas — FLX-02

Lições associadas à rule `FLX-02` da Constituição (mais recentes primeiro).

- cinco features paralelas com entrada própria no history.md: cada merge gerou conflito nas outras e obrigou rebase, push forçado e nova rodada de CI (4 vezes nesta entrega) → mesclar em ordem de dependência logo que o CI fica verde e rebasear as irmãs em seguida; resolver o history mantendo as duas entradas (fix-97-02, PRs #332 a #337)
- criar a branch a partir da main local sem 'git fetch' (57 commits atrás) obrigou rebase e push forçado, que o classificador nega → rodar git fetch e partir de origin/main; se o push forçado for negado, abrir PR novo e fechar o antigo, sem contornar (sdd/discovery/118-upgrade-completo-da-beta/status.md)
