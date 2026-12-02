# Pipeline multi-sessão

- **Ativar:** `forge pipeline init` cria `.forge/config/forge.json` e `notifications.json` (sem sobrescrever). Só o `forge.json` real liga o modo pipeline; os arquivos `.example` não ligam.
- **Abrir as sessões:** `.forge/forge-up.sh` (macOS, Linux, WSL, Git Bash) ou `.forge/forge-up.ps1` (Windows), com `--cli claude|agy` e `--dry-run`. São as sessões `forge-discovery` (você), `forge-builder` e `forge-reviewer` (workers).
- **Despachar:** na sessão Discovery, `/implementar <feature>`: consulte o card pelo MCP, grave `card-evidence.json` e rode `forge dispatch <feature>`.
- **Acompanhar:** `forge bus list --role builder|reviewer --state pending|processing|done|failed` e `forge inbox`.
- **Recuperar:** `forge bus recover --role <papel>` devolve à fila os jobs com lease vencido; os workers já fazem isso sozinhos.
- **Condutor:** `forge pipeline observar [--intervalo 60s] [--dry-run]` mantém a fila andando em segundo plano: sem worker vivo e com job elegível, sobe o worker do papel (`--once`). Só vê job de iniciativa aprovada na principal, com a única exceção de tipo do `spec_review` (Conferência 1: só confere a spec, só leitura); não avança estado.
