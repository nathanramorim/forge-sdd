# Status: 128-navegacao-do-cli

**Status:** spec ajustada (discovery, criteria, plan e rascunho da ADR-0037); nenhum código.
Sinal: spec-para-revisao 2026-12-01T01:56:28Z
**[Ajustar] 2026-12-01 (dono):** gesto ← → fica e aparece no rodapé, mais item em Configurar (128-07); escolha guiada só com o que tem harness + "Outro"; arsenal pré-instalado na onda 5 (128-15 a 128-19); biblioteca B mantida; ADR 0037.
**Próximo passo:** Conferência 1 e Aprovação da spec (D3, D4, D6 e D7 do `discovery.md`); depois `/split-features`.
**Pré-requisito:** 97-05 e 97-06 já na `main` (5.3.2-beta); D6 (licença do arsenal) antes da onda 5.
**A confirmar:**
- context7: conferir huh v1.0.1 e `go 1.23` antes do `go get` (128-09).
- Peso do binário fora de darwin/arm64.
- `CI=true` como não interativo não quebra o CI.
