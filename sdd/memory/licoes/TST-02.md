# Lições Aprendidas — TST-02

Lições associadas à rule `TST-02` da Constituição (mais recentes primeiro).

- a 97-07 (/limpar-worktrees) e a 97-08 (texto do gh) passavam sozinhas no orçamento de 1536 bytes das instruções raiz, mas juntas estouraram com nome de projeto longo, e isso só apareceu depois do rebase → depois de cada rebase de feature paralela que mexe em instrução raiz ou golden, rodar go test ./internal/scaffold inteiro antes do push (fix-97-02, PRs #332 a #337)
