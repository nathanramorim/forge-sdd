# Status: 128-navegacao-do-cli

**Status:** backlog. Spec registrada na main pelo dono em 2026-12-01; construção não autorizada.
**[Ajustar] 2026-12-01 (dono):** gesto ← → fica e aparece no rodapé, mais item em Configurar (128-07); escolha guiada só com o que tem harness + "Outro"; arsenal pré-instalado na onda 5 (128-15 a 128-19); biblioteca B mantida; ADR 0039.
**Fusão 2026-12-06 (dono):** a antiga 129 virou origem do catálogo na onda 5 (128-20 e 128-21; D8 e D9); o PR da fusão precisa de Conferência 1 e do merge do dono.
**06/12/2026:** 128-11, 128-17, 128-20 e 128-21 foram para a 130.
**Próximo passo:** quando sair do backlog, Aprovação da spec (D3, D4, D6 e D7 do `discovery.md`) e `/split-features`.
**Pré-requisito:** 97-05 e 97-06 já na `main` (5.3.2-beta); D6 (licença do arsenal) antes da onda 5.
**A confirmar:**
- context7: conferir huh v1.0.1 e `go 1.23` antes do `go get` (128-09).
- Peso do binário fora de darwin/arm64.
- `CI=true` como não interativo não quebra o CI.
