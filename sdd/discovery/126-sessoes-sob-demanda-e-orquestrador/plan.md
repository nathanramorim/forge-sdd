# Plano: 126 sessões sob demanda e orquestrador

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
| feat-126-19 | Aprovação pelo merge do dono: marcador lido só da principal (spec e fix), lote, VCS `nenhum`; Forge e agente deixam de mesclar na principal em qualquer caso (`pr_guard` recusa merge e push); exceção `sem-humano` restrita à spec, desligada por padrão e com aviso aceito; texto novo de `FLX-01`, com a aplicação registrada na ADR-0035 no mesmo PR | `sdd-concepcao/references/` (`discovery.md`, `novo-fix.md`, `nova-feature.md`), `sdd-operacao/references/inbox.md` (hoje oferece merge pelo agente), `upgrade-sdd.md`, `sdd/FLOW.md`, `pr_guard.py.tmpl`, rules `sdd-fluxo-e-portao` e de modos, template e golden da Constituição | 07 | FLX-01, FLX-06, FLX-07, SEG-03, GOV-01, TST-02, TST-03 |
| feat-126-08 | Orquestrador; `forge pipeline pedir`, `responder` e `sessoes`; inbox no orquestrador (lê o caminho antigo); Conferência 1 como job; recusa de enfileirar o que não foi aprovado | `lider.md.tmpl`, chatmodes `orquestrador`, `sdd-operacao/references/` | 02, 05, 06, 19 | ARQ-06, FLX-01, SEG-06, SEG-08, DUP-10, TST-02 |
| feat-126-09 | `forge up` abre orquestrador e condutor; `forge pipeline observar` na versão que só abre sessões (assume parte da 107-13); `--todas`; menu e mensagens | `forge-up.sh`, `forge-up.ps1`, `.forge/LEIA-ME.md`, `sdd-operacao/references/pipeline.md` | 03, 04, 08 | ARQ-05, SEG-03, TST-02, COD-04 |
| feat-126-10 | tmux opcional com painéis sob demanda; `forge ps` reconhece os nomes e o papel `discovery` | `.forge/LEIA-ME.md` (tmux) | 09 | SEG-03, TST-02, TST-03 |
| feat-126-11 | MCP por papel (`claude` garantido; demais com aviso) | `forge.json.example`, `.forge/LEIA-ME.md` (MCP) | 09 | SEG-01, SEG-06, TST-02, TST-04 |

Paralelo: 19 antes de 08; 10 e 11 em paralelo (sequenciar o merge do `LEIA-ME.md`). Ao fim da onda 2, os pedidos 1 a 4 do dono estão entregues, ainda com `[Continuar]` por onda.

## Onda 3: esteira fluida
| Task | Entrega | Templates, goldens e references | Depende de | Rules e IDs |
|---|---|---|---|---|
| feat-126-12 | Constituição (Regra 15 e `FLX-02`, texto da ADR-0035), com a aplicação registrada na ADR-0035 no mesmo PR; valor `no-fim`; aviso de versão mínima | template e golden da Constituição, rule de modos, `upgrade-sdd.md`, nota de versão | 19 | GOV-01, FLX-01, FLX-05, SEG-01, TST-02 |
| feat-126-13 | Branch de integração, base do PR de feature, junção por commit de merge sem squash, regra do `pr_guard` para a integração e checagem de que o `head_sha` aprovado é ancestral dela | `pr_guard.py.tmpl`, rule `sdd-fluxo-e-portao` | 19, 12 | FLX-02, FLX-06, SEG-03, TST-02, TST-03 |
| feat-126-14 | `forge pipeline observar` avança a esteira só com os dois valores (completa a parte da 107-13): split, despacho, revisão, junção e próxima onda; retomada pelo disco | `sdd-operacao/references/pipeline.md` e `status.md` | 09, 13 | FLX-01, ARQ-05, DUP-06, TST-02, TST-04 |
| feat-126-15 | Paradas: teto (job falho e checagem vermelha), ampliação de escopo (detecção pelo Go e `ampliacao` no resultado e no parecer), fix que espera o merge sem parar tasks independentes, `precisa_do_dono`, menu e notificação | reference do orquestrador, `worker-job.md` | 14 | FLX-01, FLX-08, SEG-08, DUP-06, TST-02, TST-03 |
| feat-126-16 | WIP humano (assume 107-12), PR final com resumo por task, revisão do HEAD final antes de sair do draft, correção a partir de CI vermelho, aviso ao dono e reconciliação após o merge | reference do orquestrador e da `sdd-governanca` (revisão final) | 15 | FLX-03, FLX-06, SEG-05, TST-02, TST-03 |

Paralelo: nenhum entre 13 e 16; é uma cadeia.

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
| `sdd-concepcao/SKILL.md` | 2041 / 2048 (não crescer; usar reference) | 05, 07, 08 |
| `sdd-operacao/SKILL.md` | 1426 / 2048 | 08, 09 |
| definição `lider` (Claude) | 337 / 420 | 08 |
| chatmode `orquestrador` (Copilot) | 324 / 420 | 08 |
| `CLAUDE.md` | 1428 / 1536 | nenhuma |
| Constituição gerada | 9885 / 10240 (`FLX-01` leva a 9953, a Regra 15 a 10061) | 19, 12 |
| conjunto de leitura de `/discovery` | 23483 / 24576 (folga 1093, dos quais 176 vêm da Constituição) | 07, 08, 19, 12 |

Constituição do repositório: 9206 hoje; 9336 após a 01, 9411 após a 19 e 9539 após a 12 (limite 10240).

## Exceção `sem-humano`
Decidida pelo dono (1A): fica como exceção explícita só para mesclar a spec. Condições e testes no `criteria.md`; entrega na task 19, sem pendência.

## Colisões a sequenciar
- 6.0 beta (`claude/project-thread-kv01c3`): `up.go`, `worker.go`, `review.go`, `dispatch.go`, `tmux.go`, `bus`, `config` (D7: a 126 vai primeiro).
- 107: só a 126 constrói 01, 02, 12 e 13.
- 115: o filtro de iniciativa do primeiro fix da 115 não chegou à `main`; a task 04 parte da `main` e não depende dele.
- Número de ADR: 0034 e 0035 conferidos em todas as refs em 29/11/2026; reconferir no merge.
