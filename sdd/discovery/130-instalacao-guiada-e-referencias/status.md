# Status: 130-instalacao-guiada-e-referencias

**Status:** em construção; 130-01 mesclada; 130-02 (assistente do init) em PR draft, aguardando a Conferência 2.
**Aprovação da spec:** aprovada (spec em 390ce24; D1 a D6 aprovadas pelo dono em 06/12/2026).
**Origem:** protótipo https://claude.ai/artifact/9dEQh3SWiaV2F4fhmRj6ig.
**Features:** onda 1: 130-01, 130-02 e 130-03 (dependem da 01); onda 2: 130-04, 130-05 (depende da 02 e da 04); onda 3: 130-06, 130-07 (depende da 02 e da 06).
**Fila:** só ondas 1 e 2 (130-01 a 130-05), a pedido do dono. A onda 3 entra depois, quando a 128-16 (e a 128-18, para a 130-07) estiver na principal; a 128 está em backlog.
**Colisões com a 131:** 130-03 × 131-03 (`preflight.go`); 130-01 × 131-04 (`scripts/`, a 01 antes); 130-05 × 131-01/02 (`internal/scaffold`).
**130-03:** em PR draft (textos simples no Iniciar esteira), aguardando a Conferência 2.
**Próximo passo:** Conferência 2 e merge da 130-01; depois, 130-02 e 130-03 (e a 131-04 reusa o sandbox).
