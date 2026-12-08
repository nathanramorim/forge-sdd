# Status: 130-instalacao-guiada-e-referencias

**Status:** em construção; ondas 1 e 2 até a 130-04 mescladas; 130-05 em PR draft (fecha a onda 2).
**Aprovação da spec:** aprovada (spec em 390ce24; D1 a D6 aprovadas pelo dono em 06/12/2026).
**Origem:** protótipo https://claude.ai/artifact/9dEQh3SWiaV2F4fhmRj6ig.
**Features:** onda 1: 130-01, 130-02 e 130-03 (dependem da 01); onda 2: 130-04, 130-05 (depende da 02 e da 04); onda 3: 130-06, 130-07 (depende da 02 e da 06).
**Fila:** só ondas 1 e 2 (130-01 a 130-05), a pedido do dono. A onda 3 entra depois, quando a 128-16 (e a 128-18, para a 130-07) estiver na principal; a 128 está em backlog.
**Colisões com a 131:** 130-03 × 131-03 (`preflight.go`); 130-01 × 131-04 (`scripts/`, a 01 antes); 130-05 × 131-01/02 (`internal/scaffold`).
**Próximo passo:** Conferência e merge da 130-05; a onda 3 (130-06/07) espera a 128, e o ADR-rascunho vai para `sdd/spec/adr/` com ela.
