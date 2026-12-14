# Status: 148-hooks-por-etapa

Aprovação da spec: aprovada (vale com o merge deste PR pelo dono)

**Status:** spec-para-revisao (2026-12-14).
**Próximo passo:** o dono mescla o PR #439; depois `/split-features`.

## Decisões do dono (2026-12-14)

- D1: o forge roda os ganchos; cada comando do `forge.json` só roda depois que o dono o autoriza na máquina.
- D2: sem ganchos padrão na primeira versão.
- D3: discovery, plano, build, revisão e arquivamento.
- Risco conhecido: em etapa conduzida por skill, o gancho depende do agente.
