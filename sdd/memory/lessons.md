# Lições Aprendidas — forge-sdd

Padrões de erro já corrigidos, consultados por Builder/Revisor antes de implementar (lido no READ-MIN, feat-01-04). Entradas mais recentes primeiro; o arquivo é aparado automaticamente para respeitar o orçamento.

- duas features paralelas que mexem em instrução raiz cabiam sozinhas no orçamento de 1536 bytes e estouraram juntas, visível só após o rebase → depois de cada rebase, rodar go test ./internal/scaffold inteiro antes do push (sdd/discovery/97-finalizar-implementacoes-pendentes/fixes/fix-97-02-up-repete-prompts-e-worktrees.md)
- features paralelas com entrada própria no history.md: cada merge gerou conflito, push forçado e nova rodada de CI nas irmãs → mesclar em ordem de dependência assim que o CI fica verde e rebasear as irmãs logo em seguida (sdd/discovery/97-finalizar-implementacoes-pendentes/fixes/fix-97-02-up-repete-prompts-e-worktrees.md)
- feature contrariou uma ADR aprovada (ADR-0026 D-2/D-3) sem nota na ADR; só a Conferência 2 pegou → a nota na ADR entra no mesmo PR da mudança (sdd/discovery/97-finalizar-implementacoes-pendentes/fixes/fix-97-02-up-repete-prompts-e-worktrees.md)
- history.md com '### Versão X.Y.Z' numa feature publica a versão na LP antes do release → usar '### Em preparação para a X.Y.Z: ...' e consolidar no commit de release (sdd/discovery/97-finalizar-implementacoes-pendentes/fixes/fix-97-02-up-repete-prompts-e-worktrees.md)
- PR criado já pronto nunca rodou o CI (só dispara em ready_for_review) e ficou bloqueado → criar todo PR em draft e marcar pronto; se nasceu pronto, voltar a draft e marcar de novo (sdd/discovery/97-finalizar-implementacoes-pendentes/fixes/fix-97-02-up-repete-prompts-e-worktrees.md)
