# Status — 104-pipeline-em-subagentes

**Estado:** ondas 1 a 3 mescladas (20/11/2026). Onda 4 pausada a pedido do dono.
**Próximo passo:** 104-12, 08, 09, 10. Pendências: teste do aborto sem sdd/.sddrc; contador de recusas global; Codex/Agy por papel.
**Fora do escopo:** `TestStatusLiveFlag` instável (também no `main`); 5 pareceres da 97 com `task_id` não decodificam.
**Fix pendente:** fix-104-14 (README com a esteira duplicada), aguarda Gate 1.
**fix-104-19** (5.3.3-beta): aprovada; 19a, 19b e 19d mescladas (#344, #346, #345); 19c mesclada (#347).
**fix-104-18** (lock órfão com dois donos; a 126 reusa): Aprovação da spec: aprovada ([Seguir] do dono em 2026-12-01). Split feito: feat-104-18a implementada (PR em draft, aguarda Camada B e `go test ./internal/harness` em Windows).
Sinal: split-feito 2026-12-01
