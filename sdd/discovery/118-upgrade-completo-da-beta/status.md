# Status — 118 Upgrade completo da 5.0 para a 5.2.x-beta

**Gate 1:** aprovado (22/11/2026, `[Seguir]` do dono, também do split)
**Status:** concluída e arquivada em 23/11/2026 (118-01 a 118-07, fix-118-01 e 02; 5.2.2-beta).
**Fix:** fix-118-04 (CRLF no Windows) em PR; fix-118-05 na `main` (#327). **fix-118-06** (guia de atualização obrigatório, alvo 5.3.5-beta): Aprovação da spec: aprovada ([Seguir] do dono com as 6 recomendações, 01/12/2026); split em feat-118-06d (P-30), 06e (`forge update`, depende da 06d) e 06f (skill de release), enfileiradas; feat-118-06f implementada (passo 4 da skill de release, PR em draft).
**Próximo passo:** `/revisar` da feat-118-06f; `/implementar` da feat-118-06d; a 06e depois do merge da 06d.
**A confirmar:** mapa `entregues` do `.sddrc`; Constituição com CRLF; `forge destroy` e instrução editada; `--agent claude` com JSON inválido; furo 3 do fix-106-09; worker `lp-forgesdd` e `LP_CLOUDFLARE_ACCOUNT_ID`; "Error:" vazio no hub-busize.
