# Comando: status

**Uso:** `/status` mostra o status executivo da esteira em formato tríplice e de baixo consumo de tokens (< 200 tokens).

Você pode rodar `forge status --live` diretamente para obter a consolidação instantânea, ou executar os 3 passos de inspeção:

1. **Ao vivo no painel:** capture o painel do worker ativo (`tmux capture-pane -p -t <painel>`) ou leia as últimas linhas do arquivo mais recente em `.forge/runtime/logs/` caso tmux não esteja em execução.
2. **Fila de tarefas:** execute `forge queue panel` (ou inspecione a fila ativa da iniciativa em `queue.json`).
3. **Commits recentes:** execute `git log --oneline -n 5`.

A fila já vem reconciliada: o `forge status` consulta os PRs mesclados no GitHub antes de mostrar (prazo de 4 s, cache de 10 min em `.forge/runtime/reconciliacao.json`). Na raiz principal grava só as tasks com PR mesclado (a fila pode ficar sem commit até o próximo PR); num worktree só simula e avisa. Sem `gh`, sem rede ou com o prazo estourado, mostra a fila como está e avisa numa linha. Nunca arquiva: sugere `/archive`. `--sem-reconciliar` desliga a consulta.

## Template Canônico Padronizado (< 200 Tokens)

Responda obrigatoriamente no seguinte formato rígido:

```text
### Status da Esteira — <projeto> (<branch-atual>)

1. Ao Vivo no Painel (<papel-ativo>):
   • <linha 1 do que o agente está fazendo>
   • <linha 2: tempo ativo e arquivos alterados>

2. Commits Recentes no Git:
   • <hash1> <mensagem do commit recente>
   • <hash2> <mensagem do commit anterior>

3. Fila de Tarefas:
   • [x] <task-id>: <titulo da task pronta>
   • [ ] <task-id>: <titulo da task pendente>

Próximo passo: <Acompanhar o Builder / Revisão do Reviewer / /discovery>
```
