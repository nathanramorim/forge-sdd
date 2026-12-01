# Status — 104-pipeline-em-subagentes

**Estado:** ondas 1 a 3 em 20/11/2026 (04, 07 e fix-104-13 `init .` incluídos) conformes e mescladas; 13 specs passam no gate. Onda 4 pausada a pedido do dono.
**Próximo passo:** 104-12, 08, 09, 10. Aceites do dono no PR: `mcp serve`/ARQ-06, merge `--no-ff`, desvios da 104-03. Pendências: teste que prove o aborto sem sdd/.sddrc; contador de recusas global; Codex/Agy por papel.
**Pendências fora do escopo:** `TestStatusLiveFlag` instável por tempo (falha também no `main`); 5 pareceres da 97 com `task_id` não decodificam.
**Fix pendente:** fix-104-14 (README com a esteira duplicada), spec pronta, aguarda Gate 1.
**Fix fix-104-19** (agente executa sozinho; split 19a a 19d; alvo 5.3.3-beta): spec pronta.
Sinal: spec-para-revisao 2026-11-30
