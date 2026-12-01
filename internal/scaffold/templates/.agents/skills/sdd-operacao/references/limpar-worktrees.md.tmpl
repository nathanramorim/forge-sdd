# Comando: limpar-worktrees

**Uso:** `/limpar-worktrees` lista os worktrees ociosos do pipeline e remove só os que você marcar.

1. Rode `forge pipeline worktree gc --dry-run`. Nada é removido nesta etapa.
2. Separe as linhas `[pode remover] <entrada>: <motivo>`. Linhas `[protegido]` nunca viram opção: a regra de segurança é do `gc`, não sua.
3. Nenhuma entrada `[pode remover]` (ou "nenhum worktree ocioso encontrado."): avise o dono, mostre as protegidas com o motivo e pare.
4. Use `AskUserQuestion` com `multiSelect` e título "Quais worktrees remover?"; uma opção por entrada segura (rótulo: a entrada; descrição: o motivo). Nenhuma marcada: pare sem remover.
5. Rode `forge pipeline worktree gc --remover <entrada>`, repetindo `--remover` para cada entrada marcada, sem `--dry-run`.
6. Reporte o resultado do `gc`: removidas, recusadas e erros. Saída diferente de 0 indica recusa ou falha; mostre as linhas `recusado:` e `erro:` e não tente de novo por outro caminho.

Nunca rode `forge pipeline worktree gc` sem `--dry-run` nem `--remover`: esse modo pergunta no terminal e remove todas as seguras.
