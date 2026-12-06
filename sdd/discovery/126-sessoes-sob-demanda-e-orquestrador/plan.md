# Plano: 126 sessões sob demanda e orquestrador

## Proposta de fatiamento vertical (aprovada em 02/12/2026; 01 a 10 entregues; 11 a 15 reavaliadas na spec 132)
Aprovada em 02/12/2026: esta seção substitui as tabelas de onda abaixo. Os arquivos estão em `features/`. Cada fatia entrega um comportamento que o dono vê, de ponta a ponta.

| Etapa | Feature | O que o dono ganha | Depende de | Antigas |
|---|---|---|---|---|
| A. Chat | feat-126-01 | o chat roteia pela tabela | — | 107-01, 107-04, 126-02 |
| A. Chat | feat-126-02 | delegações sobrevivem ao `/compact` | 01 | 107-02, 03, 07, 09 |
| A. Chat | feat-126-03 | entrega verificada antes do menu | — | 107-05, 06; parte da 126-07 |
| A. Chat | feat-126-04 | WIP humano segura trabalho novo | 02 | 107-12, 126-21 |
| B. Portão | feat-126-05 | spec só libera com o merge do dono | — | 126-19 (marcador), 126-20 |
| B. Portão | feat-126-06 | nenhum agente mescla na principal | 05 | 126-19 (`pr_guard`, `sem-humano`) |
| C. Esteira | feat-126-07 | condutor em segundo plano | 05 | 107-13 (parte), 126-07, 126-09 (parte) |
| C. Esteira | feat-126-08 | esteira fluida até o PR final em draft | 04, 06, 07 | 126-12, 13, 14 |
| C. Esteira | feat-126-09 | paradas só quando precisa | 08 | 126-15 |
| C. Esteira | feat-126-10 | PR final revisado | 09 | 126-16 |
| D. Janelas | ~~feat-126-11~~ | nomes por projeto: **backlog** (spec 132 D2) | — | 126-01 |
| D. Janelas | ~~feat-126-12~~ | **substituída pela 132-05** (sem ociosidade nem janelas sob demanda) | — | 126-03, 04, 09 |
| D. Janelas | ~~feat-126-13~~ | **substituída pela 132-03** (worktree do escritor, isolamento); fila `discovery` no backlog (D4) | — | 126-05, 06, 08 |
| D. Janelas | ~~feat-126-14~~ | tmux sob demanda: **backlog** (spec 132 D3) | — | 126-10 |
| Fecho | ~~feat-126-15~~ | **substituída pela 132-06** | — | 107-10, 107-11, 126-17, 18 |

Paralelo (histórico; 11 a 15 saíram para a spec 132): 01, 03, 05 e 11 juntas; depois 02, 06 e 07; depois 04 e 12; depois 08, 13 e 14; 09, 10 e 15 em cadeia. Backlog proposto: antiga 126-11 (MCP por papel). Os testes nomeados no `criteria.md` foram mantidos; `TestRelatorioDeSessaoEDadoSaneado` passa a ser coberto por `TestEntradaNaoConfiavelNaoViraAcao` (feat-126-02), e `TestMCPPorPapel` vai com o backlog.

As tabelas abaixo usam a numeração antiga.

Ordem de baixo para cima (dado e contrato, comportamento, instrução e documentação). Até 7 tasks por onda. A ordem das linhas é a ordem de fila. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

**Regra de templates (`TST-02`):** a task que muda um contrato leva, no mesmo PR, o template, o golden, a reference e os testes dele. Ver `## Folgas de orçamento`.

## Onda 1: fundação
| Task | Entrega | Templates, goldens e references | Depende de | Rules e IDs |
|---|---|---|---|---|
| feat-126-01 | Identidade do projeto: slug, registro de nomes (criação exclusiva, recusa de link simbólico, disputa de slug, órfão reservado e liberação sob trava), nomes por papel; nomes antigos aceitos; texto novo de `SEG-02` na Constituição, com a aplicação registrada na ADR-0034 no mesmo PR | Constituição do repositório (sem template) | — | SEG-01, SEG-02, ARQ-05, DUP-04, GOV-01, TST-03 |
| feat-126-02 | Tabela de roteamento e estado de delegações (assume 107-01 e 107-02) | nenhum | — | ARQ-01, SEG-01, DUP-01, TST-03 |
| feat-126-03 | Presença por papel, lock e `GarantirSessao` idempotente com dry-run | nenhum | 01 | SEG-02, SEG-03, ARQ-05, DUP-03 |
| feat-126-04 | Worker: saída por ociosidade e filtro de iniciativa ativa | `forge.json.example` | 03 | COD-01, DUP-06, TST-02, TST-04 |
| feat-126-05 | Fila `discovery`, job `concepcao`, contrato de resultado e pergunta/resposta | reference de job da `sdd-concepcao` | 01 | SEG-01, SEG-08, FLX-08, TST-02 |
| feat-126-06 | Um escritor por worktree para Discovery e Builder; aviso para sessão manual | `sdd-build/references/worker-job.md` | 03 | SEG-02, DUP-01, TST-02, TST-03 |
| feat-126-07 | Verificação de branch principal e remoto; mensagem do `queue review` | `sdd-concepcao/references/discovery.md` e `novo-fix.md` | — | SEG-01, FLX-02, TST-02 |

Paralelo: 01, 02 e 07 juntas; depois 03 e 05; depois 04 e 06.

## Onda 2: orquestrador e sessões sob demanda
| Task | Entrega | Templates, goldens e references | Depende de | Rules e IDs |
|---|---|---|---|---|
| feat-126-19 | Aprovação pelo merge do dono: marcador lido só da principal (spec e fix), lote, VCS `nenhum`; nenhum merge de agente na principal (`pr_guard` recusa merge e push); exceção `sem-humano` com a regra numa função em Go, consultada por `forge hook spec-merge`, presa ao `head_sha` e com método explícito; texto novo de `FLX-01`, com a aplicação registrada na ADR-0035 no mesmo PR | `sdd-concepcao/references/` (`discovery.md`, `novo-fix.md`, `nova-feature.md`), `sdd-operacao/references/inbox.md` (hoje oferece merge pelo agente), `upgrade-sdd.md`, `sdd/FLOW.md`, `pr_guard.py.tmpl`, rules `sdd-fluxo-e-portao` e de modos, template e golden da Constituição | 07 | FLX-01, FLX-06, FLX-07, ARQ-06, SEG-03, GOV-01, TST-02, TST-03 |
| feat-126-20 | Portões pela mesma leitura: `Dispatch`, `ApplySpecVerdict`, `EnqueueGoalSteps` e `forge queue enqueue` só liberam build com a aprovação lida da principal, em qualquer `autonomy`; sai o atalho da `queue.json`; parecer da spec vira a Conferência 1 em qualquer modo | reference de job de spec do Reviewer, `.forge/LEIA-ME.md` (modo avançado), nota de versão | 19, 05 | FLX-01, SEG-01, DUP-06, COD-04, TST-02, TST-03 |
| feat-126-08 | Orquestrador; `forge pipeline pedir`, `responder` e `sessoes` (com `--liberar-nome`); inbox no orquestrador (lê o caminho antigo); isolamento entre projetos; relatório tratado como dado | `lider.md.tmpl`, chatmodes `orquestrador`, `sdd-operacao/references/` | 02, 05, 06, 20 | ARQ-06, FLX-01, FLX-08, SEG-06, SEG-08, DUP-10, TST-02 |
| feat-126-09 | `forge up` abre orquestrador e condutor; `forge pipeline observar` na versão que só abre sessões (assume parte da 107-13); `--todas`; menu e mensagens | `forge-up.sh`, `forge-up.ps1`, `.forge/LEIA-ME.md`, `sdd-operacao/references/pipeline.md` | 03, 04, 08 | ARQ-05, SEG-03, TST-02, COD-04 |
| feat-126-10 | tmux opcional com painéis sob demanda; `forge ps` reconhece os nomes e o papel `discovery` | `.forge/LEIA-ME.md` (tmux) | 09 | SEG-03, TST-02, TST-03 |
| feat-126-11 | MCP por papel (`claude` garantido; demais com aviso) | `forge.json.example`, `.forge/LEIA-ME.md` (MCP) | 09 | SEG-01, SEG-06, TST-02, TST-04 |

Paralelo: 19, 20 e 08 em cadeia; 10 e 11 em paralelo (sequenciar o merge do `LEIA-ME.md`). Ao fim da onda 2, os pedidos 1 a 4 do dono estão entregues, ainda com `[Continuar]` por onda.

## Onda 3: esteira fluida
| Task | Entrega | Templates, goldens e references | Depende de | Rules e IDs |
|---|---|---|---|---|
| feat-126-12 | Constituição (Regra 15 e `FLX-02`, texto da ADR-0035), com a aplicação registrada na ADR-0035 no mesmo PR; valor `no-fim`; aviso de versão mínima | template e golden da Constituição, rule de modos, `upgrade-sdd.md`, nota de versão | 19 | GOV-01, FLX-01, FLX-05, SEG-01, TST-02 |
| feat-126-13 | Branch de integração, base do PR de feature, junção por commit de merge sem squash, regra do `pr_guard` para a integração e checagem de que o `head_sha` aprovado é ancestral dela | `pr_guard.py.tmpl`, rule `sdd-fluxo-e-portao` | 19, 12 | FLX-02, FLX-06, SEG-03, TST-02, TST-03 |
| feat-126-21 | WIP humano e fonte de pendências (assume 107-12), contando PR de spec ou fix aguardando merge, parada e PR final | reference do orquestrador, rule de modos | 02, 19 | FLX-01, SEG-01, DUP-06, TST-02, TST-03 |
| feat-126-14 | `forge pipeline observar` avança a esteira só com os dois valores (completa a parte da 107-13): lote de aprovações, split, despacho, revisão, junção e próxima onda; WIP; retomada pelo disco | `sdd-operacao/references/pipeline.md` e `status.md` | 09, 13, 21 | FLX-01, ARQ-05, DUP-06, TST-02, TST-04 |
| feat-126-15 | Paradas: teto (job falho e checagem local vermelha), retrabalho x fix (RN-19), ampliação de escopo (detecção pelo Go e `ampliacao` no resultado e no parecer), fix que espera o merge sem parar tasks independentes, `precisa_do_dono`, menu e notificação | reference do orquestrador, `worker-job.md` | 14 | FLX-01, FLX-08, SEG-08, DUP-06, TST-02, TST-03 |
| feat-126-16 | PR final com resumo por task, revisão do HEAD final antes de sair do draft, violação ou CI vermelho viram fix, aviso ao dono e reconciliação após o merge | reference do orquestrador e da `sdd-governanca` (revisão final) | 15 | FLX-03, FLX-06, SEG-05, TST-02, TST-03 |

Paralelo: 21 pode correr junto da 12 e da 13; 14, 15 e 16 são uma cadeia.

## Onda 4: documentação e prova
| Task | Entrega | Templates, goldens e references | Depende de | Rules e IDs |
|---|---|---|---|---|
| feat-126-17 | `docs/pipeline.md` (corrige o padrão de janelas), `flows.md`, `concepts.md`, `modules.md`, desenho em linguagem do dono, marcação na 107 do que passou para a 126 | nenhum (documentação do repositório) | 16 | DUP-01, COD-04, COD-05 |
| feat-126-18 | Avaliação com executor falso (injeção em relatório, teto, outro projeto, queda e retomada) e roteiro manual em projeto real, com registro do resultado | nenhum | 16 | TST-04, FLX-08 |

## Relação com a 107-13
A 107-13 recusava iniciar com `Início automático do Builder = desligado` e, com `local`, iniciava o Builder mesmo em `com-humano`. Aqui o condutor sempre abre sessões para job pedido e só avança sozinho com `local` e `no-fim` (confirmar no merge). O teste de recusa da 107-13 não é criado; no lugar vale `TestCondutorAbreSessoesSemAvancarEsteira`. A lista dos testes herdados e substitutos está no `criteria.md`. Ficam o intervalo mínimo de 30 s (padrão 60 s) e o encerramento limpo.

## Folgas de orçamento
Limites do `P-24` e dos testes de orçamento (ADR-0003 e 0032), em bytes, medidos em 29/11/2026 num projeto gerado.

| Arquivo gerado | Hoje / limite | Tasks |
|---|---|---|
| `sdd-concepcao/SKILL.md` | 2041 / 2048 (não crescer; usar reference) | 05, 07, 08, 19 |
| `sdd-operacao/SKILL.md` | 1426 / 2048 | 08, 09 |
| definição `lider` (Claude) | 337 / 420 | 08 |
| chatmode `orquestrador` (Copilot) | 324 / 420 | 08 |
| `CLAUDE.md` | 1428 / 1536 | nenhuma |
| Constituição gerada | 9885 / 10240 (`FLX-01` leva a 9970, a Regra 15 a 10078) | 19, 12 |
| conjunto de leitura de `/discovery` | 23483 / 24576 (folga 1093, dos quais 193 vêm da Constituição) | 07, 08, 19, 12 |

Constituição do repositório: 9206 hoje; 9371 após a 01, 9458 após a 19 e 9586 após a 12 (limite 10240).

## Exceção `sem-humano`
Decidida pelo dono (1A e F): exceção explícita só para a spec inicial e ADR nova. Condições e testes no `criteria.md`; entrega na task 19, sem pendência.

## Testes por task
Nomes do `criteria.md`; cada um nasce na task indicada.

| Task | Testes |
|---|---|
| 01 | `TestNomesPorProjetoRespeitamLimite`, `TestNomesColisaoSoComSufixoEFalhaSegura`, `TestRegistroDeNomesRecusaLinkEDisputa`, `TestRegistroOrfaoNaoPerdeNome`, `TestTransicaoDosNomesFixos` |
| 02 | `TestRoteamento*` (quatro), `TestEstadoDeDelegacoesRecusaEntradaInvalida` |
| 03 | `TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava` |
| 04 | `TestWorkerEncerraOciosoSemCortarJob`, `TestWorkerIgnoraIniciativaInativa` |
| 05 | `TestConcepcaoPerguntaVoltaAoDonoERecusaContratoInvalido` |
| 06 | `TestUmEscritorPorWorktree` |
| 07 | `TestPreflightSemPrincipalOuRemoto`, `TestReviewForaDaFilaOrienta` |
| 19 | `TestAprovacaoSoValeLidaDaPrincipal`, `TestEsteiraNuncaMesclaNaPrincipal`, `TestExcecaoSemHumano*` (cinco), `TestPRGuardSemHumanoSoSpec` |
| 20 | `TestFilaRecusaSpecOuFixSemMergeDoDono`, `TestAvancadoEnfileiraComSpecNaPrincipal`, `TestAvancadoNaoLiberaFilaSemSpecMesclada` |
| 08 | `TestOrquestradorNaoAlcancaOutroProjeto`, `TestOrquestradorEDiscoveryNaoAprovamNemEnfileiram`, `TestRelatorioDeSessaoEDadoSaneado` |
| 09 | `TestUpAbreSoOrquestrador`, `TestCondutorAbreSessoesSemAvancarEsteira`, `TestObservar*` (três: intervalo, encerramento e sem VCS) |
| 10 | `TestTmuxSobDemandaSemDuplicar`, `TestPsNaoAtribuiProcessoDeOutroProjeto` |
| 11 | `TestMCPPorPapel` |
| 12 | `TestModoNoFimNaoAprovaSpec` |
| 13 | `TestJuncaoNaIntegracaoSemSquash`, `TestPRGuardIntegracao` |
| 21 | seis `TestWIPHumano*` herdados, `TestWIPHumanoContaSoEsperaDoDono`, `TestFonteDePendenciasPadraoPorArquivo` |
| 14 | `TestCondutorExigeAprovacaoEModos`, `TestEsteiraFluidaDuasOndasAtePRFinal`, `TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido`, `TestInicioAutomatico*` (dois) |
| 15 | `TestEsteiraParaEmTetoEscopoEInformacao`, `TestAmpliacaoDeEscopoVoltaAAprovacao`, `TestFixEsperaMergeSemPararIndependentes` |
| 16 | `TestPRFinalExigeRevisaoDoHEAD` |

A 17 e a 18 não criam teste nomeado aqui. `TestEsteiraFluidaDuasOndasAtePRFinal` nasce na 14 com o PR final falso e é completado pela 16.

## Colisões a sequenciar
- 6.0 beta (`claude/project-thread-kv01c3`): `up.go`, `worker.go`, `review.go`, `dispatch.go`, `tmux.go`, `bus`, `config` (D7: a 126 vai primeiro).
- 107: só a 126 constrói 01, 02, 12 e 13.
- 115: o filtro de iniciativa do primeiro fix da 115 não chegou à `main`; a task 04 parte da `main` e não depende dele.
- Número de ADR: 0034 e 0035 conferidos em todas as refs em 29/11/2026; reconferir no merge.
