# Status — 118 Upgrade completo da 5.0 para a 5.2.x-beta

**Gate 1:** aprovado (22/11/2026, `[Seguir]` do dono, também do split)
**Status:** concluída e arquivada em 23/11/2026. 118-01 a 118-07, fix-118-01 (#280) e fix-118-02 (#279) na `main`; publicada na 5.2.2-beta; wiki com "Atualizar", "Recuperação" e "Como funciona" (#276, #281, #283); `lp-deploy.sh` com conta explícita (#284).
**Próximo passo:** revisar e mesclar o #327.
**Fix:** fix-118-04 (CRLF no Windows: contrato do doctor, aviso falso das rules e `.gitattributes`) em PR, 27/11/2026. fix-118-05 (rule publicada vira "você editou"): spec aprovada em 30/11/2026 (#324); fix-124-01 na `main`; código no #327.
**A confirmar:** mapa `entregues` do `.sddrc`; leitura da Constituição com CRLF; `forge destroy` apagando instrução editada; `--agent claude` sem checar JSON inválido; furo 3 do fix-106-09; worker `lp-forgesdd` na conta errada do Cloudflare; variável `LP_CLOUDFLARE_ACCOUNT_ID` no GitHub; causa do "Error:" vazio no hub-busize.
