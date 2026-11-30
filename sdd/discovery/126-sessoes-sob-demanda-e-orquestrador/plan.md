# Plano: 126 sessões sob demanda e orquestrador

Ordem de baixo para cima (dado e contrato, comportamento, instrução e documentação). Até 7 tasks por onda. Os arquivos de feature nascem no split, depois da Aprovação da spec. Cada onda deixa a `main` utilizável.

## Onda 1: fundação
| Task | Entrega | Depende de | Rules e IDs |
|---|---|---|---|
| feat-126-01 | Identidade do projeto: slug, registro de nomes, colisão, nomes por papel; nomes antigos aceitos | — | SEG-01, SEG-02, ARQ-05, DUP-04, TST-03 |
| feat-126-02 | Tabela de roteamento e estado de delegações (assume 107-01 e 107-02) | — | ARQ-01, SEG-01, DUP-01, TST-03 |
| feat-126-03 | Presença por papel, lock e `GarantirSessao` idempotente com dry-run | 01 | SEG-02, SEG-03, ARQ-05, DUP-03 |
| feat-126-04 | Worker: saída por ociosidade e filtro de iniciativa ativa | 03 | COD-01, DUP-06, TST-04 |
| feat-126-05 | Fila `discovery`, job `concepcao`, contrato de resultado e pergunta/resposta | 01 | SEG-01, SEG-08, FLX-08 |
| feat-126-06 | Um escritor por worktree para Discovery e Builder; aviso para sessão manual | 03 | SEG-02, DUP-01, TST-03 |
| feat-126-07 | Verificação de branch principal e remoto; mensagem do `queue review`; base configurada nas skills de discovery e novo-fix | — | SEG-01, FLX-02, TST-02 |

Paralelo: 01, 02 e 07 juntas; depois 03 e 05; depois 04 e 06.

## Onda 2: orquestrador e sessões sob demanda
| Task | Entrega | Depende de | Rules e IDs |
|---|---|---|---|
| feat-126-08 | Agente e reference do orquestrador; `forge pipeline pedir`, `responder` e `sessoes`; inbox no orquestrador (lê o caminho antigo) | 02, 05 | ARQ-06, SEG-06, SEG-08, DUP-10 |
| feat-126-09 | `forge up` abre orquestrador e condutor; abertura sob demanda ao enfileirar; `--todas`; menu e mensagens com os nomes novos | 03, 04, 08 | ARQ-05, SEG-03, TST-02, COD-04 |
| feat-126-10 | tmux opcional com painéis sob demanda; `forge ps` reconhece os nomes e o papel `discovery` | 09 | SEG-03, TST-03 |
| feat-126-11 | MCP por papel (`claude` garantido; demais com aviso) | 09 | SEG-01, SEG-06, TST-04 |

Paralelo: 10 e 11. Ao fim da onda 2, os pedidos 1 a 4 do dono estão entregues, ainda com `[Continuar]` por onda.

## Onda 3: esteira fluida
| Task | Entrega | Depende de | Rules e IDs |
|---|---|---|---|
| feat-126-12 | ADR-0035 aceita, Constituição (Regra 15, `FLX-02`) e rule de modos no mesmo PR; valor `no-fim` | Aprovação da spec | GOV-01, FLX-01, FLX-05, SEG-01 |
| feat-126-13 | Branch de integração, base do PR de feature, regra do `pr_guard` e checagem de que todo commit aprovado está na integração | 12 | FLX-02, FLX-06, SEG-03, TST-03 |
| feat-126-14 | `forge pipeline observar` (assume 107-13): aprovação, split, despacho, revisão, junção e próxima onda; retomada | 09, 13 | FLX-01, ARQ-05, DUP-06, TST-04 |
| feat-126-15 | Paradas: teto (job falho e checagem vermelha), escopo por comparação com o commit da aprovação, `precisa_do_dono`, menu e notificação | 14 | FLX-08, SEG-08, DUP-06, TST-03 |
| feat-126-16 | WIP humano (assume 107-12), PR final com resumo por task, correção a partir de CI vermelho, aviso ao dono e reconciliação após o merge | 15 | FLX-03, FLX-06, SEG-05 |

Paralelo: nenhum entre 13 e 16; é uma cadeia.

## Onda 4: documentação e prova
| Task | Entrega | Depende de | Rules e IDs |
|---|---|---|---|
| feat-126-17 | `docs/pipeline.md` (corrige o padrão de janelas), `.forge/LEIA-ME.md`, templates, goldens, `flows.md`, `concepts.md`, `modules.md`, desenho em linguagem do dono, marcação na 107 do que passou para a 126 | 16 | TST-02, DUP-01, COD-04, COD-05 |
| feat-126-18 | Avaliação com executor falso (injeção em relatório, teto, outro projeto, queda e retomada) e roteiro manual em projeto real, com registro do resultado | 16 | TST-04, FLX-08 |

## Colisões a sequenciar
- 6.0 beta (`claude/project-thread-kv01c3`): `up.go`, `worker.go`, `review.go`, `dispatch.go`, `tmux.go`, `bus`, `config` (decisão D7, antes da onda 2).
- 107: só uma das duas constrói 01, 02, 12 e 13.
- 115: confirmar o destino do fix-115-01, fora da `main`, antes da 126-04.
- Número de ADR: 0034 e 0035 conferidos em todas as refs em 29/11/2026; reconferir no merge.
