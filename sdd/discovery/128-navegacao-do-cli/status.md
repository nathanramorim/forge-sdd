# Status: 128-navegacao-do-cli

**Status:** spec pronta (discovery, criteria, plan e rascunho da ADR-0037); nenhum código.
Sinal: spec-para-revisao 2026-12-01T00:03:01Z
**Próximo passo:** Conferência 1 e Aprovação da spec (D1 a D5 do `discovery.md`); depois `/split-features`.
**Pré-requisito:** feat-97-05 e 97-06 na `main` antes da onda 2.
**A confirmar:**
- context7 indisponível: versões vistas no proxy Go (huh v1.0.1, `go 1.23`); conferir antes do `go get` (128-09).
- `go` final do módulo após o `go get`.
- Peso do binário fora de darwin/arm64.
- `CI=true` como não interativo não quebra scripts do CI.
- Número da ADR (0036 reservada pelo fix-97-02).
