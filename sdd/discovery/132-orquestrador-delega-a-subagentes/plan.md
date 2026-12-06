# Plano: 132 orquestrador que sempre delega, com paralelismo em worktrees separados

Fatias verticais, menor impacto primeiro. Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Fatias e validação
| Onda | Task | O que o dono ganha | Tamanho | Depende de | Rules e IDs | Validação |
|---|---|---|---|---|---|---|
| 1 | 132-01 briefing mínimo e agentes escritores isolados | o orquestrador delega sem ler spec nem código; no chat Claude cada escritor tem worktree próprio | S | — | `DUP-01`, `SEG-01`, `FLX-08`, `TST-03` | `TestBriefingMinimoSoCaminhosEIDs`, `TestPipelineRotaTaskRecusaInvalida`, `TestAgentesEscritoresComIsolationWorktree` |
| 1 | 132-02 tokens do orquestrador separados | dá para ver quanto o orquestrador gasta por delegação | S | — | `DUP-01`, `ARQ-05`, `TST-03` | `TestTranscricaoSeparaOrquestradorDosSubagentes`, `TestRegistroAntigoSemOrquestradorContinuaLido` |
| 1 | 132-03 worker escritor em worktree próprio | o worker da esteira nunca escreve na cópia principal | M | — | `SEG-02`, `DUP-01`, `TST-03` | `TestWorkerEscritorRodaNoWorktree`, `TestWorkerWorktreeSujoFicaComAviso`, `TestWorkerRevisorNaoCriaWorktree` |
| 2 | 132-04 condutor em paralelo com teto | várias features andam juntas, sem passar do teto | M | 132-03 | `FLX-01`, `FLX-05`, `DUP-01`, `TST-03` | `TestCondutorSobeAteOTetoDeEscritores`, `TestCondutorNuncaDuasDaMesmaFeature`, `TestPromptParaleloInternoUmComVariosWorkers`; ADR nova muda a ADR-0034 D-2 |
| 2 | 132-05 `forge up` abre só o orquestrador | uma janela só; o condutor em segundo plano | S | 132-03 | `ARQ-05`, `ARQ-06`, `COD-04` | `TestUpAbreSoOrquestradorECondutor` |
| 3 | 132-06 prova em projeto real | evidência de que economiza e não conflita | M | 132-01 a 132-05 | `TST-03`, `FLX-08`, `DUP-01` | `TestEvalParaleloEResumoNaoViramAcao`, `roteiro-manual.md` |

Paralelo: na onda 1, 01, 02 e 03 juntas (arquivos disjuntos). Na onda 2, 04 e 05 juntas. A 06 fecha.

## Notas por task
- **132-01:** `roteamento.go` ganha `Briefing(dir, intencao, sid)`; `--task` valida o sid contra a fila (`SEG-01`). Reference `orquestrador.md`: troca a seção "Briefing" (montada à mão) pela saída da rota e acrescenta a RN-1 (só `status` sem delegar). Templates dos agentes e golden no mesmo PR (`TST-02`).
- **132-02:** `usoDaTranscricao` devolve principal e subagentes separados; `SessionMetrics` ganha `orquestrador` opcional, com `delegacoes` lido de `forge pipeline delegacao listar`. Sem mudar os totais.
- **132-03:** `processJob` cria o worktree com `CreateWorktree(dir, job, task, base)` para Builder e Discovery e passa o caminho como `Dir`; `defer` remove se limpo. A dica de worktree no prompt (`prompt.go:100`) passa a dizer que o job já está isolado.
- **132-04:** `Passada` conta workers vivos do Builder contra `builder.max_parallel_tasks` e sobe mais um enquanto houver job elegível de outra feature. Nome do worker `<papel>-<n>` no registro de workers. Padrão do teto conforme D1.
- **132-05:** `up.go` abre o orquestrador (agente `lider` com a reference do orquestrador) e sobe `forge pipeline observar` em segundo plano; `--todas` mantém as três por uma versão menor (ADR-0034 D-1). `docs/pipeline.md` e `.forge/LEIA-ME.md` no mesmo PR.
- **132-06:** casos no `forge eval`; `roteiro-manual.md`; `concepts.md` com a linha "Orquestração"; 107 marcada como absorvida pela 126; 126-11 e 126-14 no backlog.

## Colisões a sequenciar
- **131 (PR #419):** mexe em `forge_profiles.go` e nos agentes do Copilot. A 132 não toca perfis; o `isolation` vai só em `.claude/agents`. Se a 131 mesclar antes, a 132-01 rebaseia os templates.
- **Fila da 126:** 126-11 e 126-14 saem para o backlog; 126-12, 13 e 15 são substituídas por 132-05, 132-03 e 132-06 (vale com o merge desta spec).
