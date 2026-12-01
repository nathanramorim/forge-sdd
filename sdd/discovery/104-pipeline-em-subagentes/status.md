# Status — 104-pipeline-em-subagentes

**Estado:** ondas 1 a 3 em 20/11/2026 (04, 07 e fix-104-13 `init .` incluídos) conformes e mescladas; 13 specs passam no gate. Onda 4 pausada a pedido do dono.
**Próximo passo:** 104-12, 08, 09, 10. Aceites do dono no PR: `mcp serve`/ARQ-06, merge `--no-ff`, desvios da 104-03. Pendências: teste que prove o aborto sem sdd/.sddrc; contador de recusas global; Codex/Agy por papel.
**Pendências fora do escopo:** `TestStatusLiveFlag` instável por tempo (falha também no `main`); 5 pareceres da 97 com `task_id` não decodificam.
**Fix pendente:** fix-104-14 (README com a esteira duplicada), spec pronta, aguarda Gate 1.
**Fix fix-104-19** (alvo 5.3.3-beta): Aprovação da spec: aprovada ([Seguir] do dono em 2026-12-01). Split feito; 19a em PR draft (Camada B pendente); 19b em PR draft sobre a 19a (Camada B pendente); 19c, 19d na fila; 19c usa `queue opcoes` (nome `queue handoff` ocupado).
Sinal: split-feito 2026-12-01
