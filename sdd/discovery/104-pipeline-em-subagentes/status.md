# Status — 104-pipeline-em-subagentes

**Estado:** ondas 1 a 3 mescladas (20/11/2026). Onda 4 pausada a pedido do dono.
**Próximo passo:** 104-12, 08, 09, 10. Pendências: teste do aborto sem sdd/.sddrc; contador de recusas global; Codex/Agy por papel.
**Fora do escopo:** `TestStatusLiveFlag` instável; 5 pareceres da 97 com `task_id` não decodificam.
**Fix pendente:** fix-104-14 (README com a esteira duplicada), aguarda Gate 1.
**fix-104-18/19/20:** mescladas e entregues na 5.3.3 e 5.3.4-beta.
**fix-104-21** (uma versão do forge em todas as janelas; alvo 5.3.5-beta): Aprovação da spec: aprovada ([Seguir] do dono com as 4 recomendações, 2026-12-01). Split enfileirado: 21a e 21d (sem dependência), 21b e 21c (dependem da 21a).
**feat-104-21d:** construída (aviso do cache no launcher npm e guia da 5.3.5-beta).
**feat-104-21a:** construída (registro do worker, `WorkersAtivos`, versão no `doctor`); PR em draft.
**feat-104-21c:** construída (`forge up` recusa outra versão; `--reiniciar`).
