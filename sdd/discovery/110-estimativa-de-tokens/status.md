# Status — 110-estimativa-de-tokens

Aprovação da spec: aprovada em 02/12/2026, pelo dono (mensagem no chat: "pode iniciar… conforme proposto")

**Status:** proposta aprovada em 02/12/2026 (PR #381); features 01 e 02 na fila; 03 e 04 aprovadas, ainda por enfileirar; nada implementado.
**Decisões (02/12):** 1 v0 no core, não módulo; 2 comando `forge estimar`; 3 ler os contadores reais da transcrição do Claude Code (`--transcricao`); 4 conferir a fonte do limite semanal antes da feat-110-05, que fica fora da fila; 5 meta de acerto em 15 features.
**Fila:** 01 e 02 livres. Ao enfileirar, 03 depende da 02 e 04 da 03 (vem do `Depende de`).
**Dado hoje:** 244 sessões, 0 com medição real.
**Próximo passo:** `/implementar` 01 e 02 (as duas mexem em `cmd/forge-sdd/session.go` e no golden do `--help`); conferir a fonte `rateLimits` para a 05.
**K-01/K-02:** seguem na onda 5 da 109.
