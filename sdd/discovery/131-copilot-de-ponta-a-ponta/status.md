# Status: 131-copilot-de-ponta-a-ponta

**Status:** em construção (onda 2: 131-03 em PR draft, aguardando a Conferência 2).
**Aprovação da spec:** aprovada (spec mesclada em 8838910; D1 a D10 aprovadas pelo dono em 06/12/2026).
**Features:** onda 1: 131-01, 131-02 (depende da 01); onda 2: 131-03; onda 3: 131-04 (depende da 03), 131-05 humana (depende da 04), 131-07 (depende da 05). 131-06 adiada até a 131-05 mostrar tokens no JSONL.
**Fila:** 131-03 em `review_pending`; 131-01, 131-02 e 131-04 na fila. A 131-05 é do dono, fora da fila; a 131-07 entra depois dela.
**Próximo passo:** Conferência 2 da 131-03 e merge pelo dono; depois, a 131-04.
**Depende de:** 130-01 só para o roteiro real; sem ela, binário em `$TMPDIR`. A 132 rebaseia sobre a 131 (`launcher.go`, `up.go`, `worker-job.md`).
