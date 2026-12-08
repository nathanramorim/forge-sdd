# Status: 132-orquestrador-delega-a-subagentes

**Status:** fatiada (`split-features`, 08/12/2026); construção não iniciada.
**Aprovação da spec:** aprovada (spec mesclada em `d3012b8`; D1 a D8 aprovadas pelo dono em 06/12/2026).
**Features:** onda 1: `132-01`, `132-02`, `132-03` (independentes); onda 2: `132-04` (depende da 03), `132-05` (depende da 04); onda 3: `132-06` (depende de 01 a 05).
**Fila:** `feat-132-01` a `feat-132-06` (enfileiradas na aprovação deste split).
**Próximo passo:** o dono mescla este PR do split; depois, despachar a onda 1 (`132-01`, `132-02`, `132-03`).
**Colisões:** rebasear `132-03`/`132-05` sobre a `131` e coordenar `132-05` com a `130-10` (D-13).
