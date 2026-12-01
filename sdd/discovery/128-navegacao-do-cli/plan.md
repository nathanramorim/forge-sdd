# Plano: 128 Navegação do CLI

Quebra de baixo para cima, strangler tela por tela atrás do `internal/survey`; no máximo 7 tasks por onda. Cada task deixa `go vet ./...` e `go test ./...` verdes e pode ser revertida sozinha.

## Pré-requisito (fora desta iniciativa)
- `feat-97-05` (prompt único e "Abrir com o salvo") e `feat-97-06` (tmux silencioso) na `main` antes da onda 2. A onda 1 não toca `startSessions` e pode correr em paralelo com a 97.

## Onda 1: contrato de teclas, modo e ajuda (huh v0.3, sem trocar versão)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 128-01 | construtor único de formulário; Esc volta, Ctrl+C sai (130); rodapé de teclas; os 5 formulários de `survey.go`, o drill-down e o detalhe passam por ele | `internal/survey/select.go`, `survey.go`, `queue_drilldown.go`, `task_detail.go`, `gesture.go` e testes | nenhuma | `DUP-01`, `DUP-04`, `TST-03`; `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes` |
| 128-02 | `survey.ModoInteracao` (TTY, `--non-interactive` persistente, `FORGE_NON_INTERACTIVE`, `CI`); erro "resposta necessária" com `ExitCode() == 3`; `isInteractive` passa a delegar | `internal/survey/`, `cmd/forge-sdd/main.go`, `menu.go` e testes | 128-01 | `ARQ-01`, `ARQ-06`, `COD-03`, `TST-04`; `sdd-arquitetura`, `sdd-codigo-e-testes` |
| 128-03 | grupos do cobra (Começar, Esteira, Acompanhar, Diagnóstico, Integrações e avançado), templates em pt-BR, `attach` oculto, códigos de saída na ajuda raiz, `shortHelp` gerado dos grupos | `cmd/forge-sdd/main.go`, `menu.go`, `deprecated.go` e testes | 128-02 (texto dos códigos) | `ARQ-06`, `COD-05`, `DUP-04`, `TST-02`; `sdd-arquitetura`, `sdd-codigo-e-testes` |
| 128-04 | `status --json` e `doctor --json` sem `--harness` | `cmd/forge-sdd/status.go`, `doctor.go` e testes | nenhuma (paralela) | `ARQ-06`, `SEG-08`, `TST-02`; skill `novo-subcomando-cli-sdd` |

Paralelismo: 128-04 corre junto com 128-01; 128-02 e 128-03 em sequência (mesmo `main.go`).

## Onda 2: menu navegável (huh v0.3; depois da 97-05 na `main`)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 128-05 | `survey.Navegador` (pilha, trilha, cursor por tela) e `menuTree` em dados; os 4 menus atuais migram para a árvore sem mudar ações | `internal/survey/navegador.go`, `cmd/forge-sdd/menu.go` e testes | 128-01, 97-05 | `ARQ-01`, `DUP-01`, `TST-03`; `sdd-arquitetura`, `sdd-reuso-e-duplicacao` |
| 128-06 | menu por intenção (Começar, Acompanhar, Diagnosticar, Configurar, Ajuda); próximo passo no topo pelo estado; "Configurações" e "Settings" viram "Configurar"; "Fila" abre o drill-down; pausa de uma tecla | `cmd/forge-sdd/menu.go`, `internal/survey/select.go` e testes | 128-05 | `COD-05`, `DUP-03`, `TST-03`; `sdd-codigo-e-testes` |
| 128-07 | modo avançado como item de Configurar (ADR-0013); gesto ← → sai do menu principal; aviso único para quem usava o gesto | `cmd/forge-sdd/menu.go`, `menu_autonomy_test.go` | 128-06, D2 | `COD-04`, `TST-03`; `sdd-codigo-e-testes` |
| 128-08 | "Ajuda" no menu: lista dos grupos da 128-03, Enter mostra o `--help` do comando, Esc volta | `cmd/forge-sdd/menu.go` e testes | 128-03, 128-05 | `DUP-04`, `ARQ-01`; `sdd-arquitetura` |

128-07 e 128-08 podem correr em paralelo depois da 128-06 (blocos diferentes do `menu.go`; quem entrar depois faz rebase).

## Onda 3: troca da ferramenta (huh v1.0.1)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 128-09 | context7 na versão exata; `go get github.com/charmbracelet/huh@v1.0.1`; `go` do módulo para 1.23; ajustes só em `internal/survey`; teste do formulário real com `WithInput`/`WithOutput`; 6 alvos compilam; teto de peso; ADR movida para `sdd/spec/adr/` e `D3` atualizada | `go.mod`, `go.sum`, `internal/survey/`, `sdd/spec/decisions.md`, `sdd/spec/stack.md`, `sdd/spec/adr/adr-0037-*.md` | onda 2, D1, D5 | `SEG-07`, `ARQ-04`, `FLX-05`, `TST-05`; `sdd-seguranca`, `sdd-fluxo-e-portao` |
| 128-10 | modo acessível (`FORGE_ACESSIVEL`, `--acessivel`) no construtor único; `NO_COLOR` respeitado | `internal/survey/`, `cmd/forge-sdd/main.go` e testes | 128-09 | `TST-03`, `TST-04`; `sdd-codigo-e-testes` |
| 128-11 | formulário do `init` em páginas (Shift+Tab volta) e resumo do plano com confirmação antes de gravar | `internal/survey/survey.go`, `cmd/forge-sdd/main.go` e testes | 128-09 | `ARQ-05`, `TST-03`, `TST-04`; `sdd-arquitetura` |

128-10 e 128-11 em paralelo.

## Onda 4: telas vivas em bubbletea v1 e limpeza
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 128-12 | fila como modelo bubbletea: abas por ← →, Esc no detalhe volta à mesma linha; laço sai de `cmd/forge-sdd/queue.go` para `survey`; `status -i`, `queue -i` e `queue panel -i` chamam o mesmo ponto | `internal/survey/queue_drilldown.go`, `task_detail.go`, `cmd/forge-sdd/queue.go`, `status.go` e testes | 128-09 | `ARQ-01`, `DUP-01`, `TST-03`; `sdd-arquitetura` |
| 128-13 | painel vivo como modelo bubbletea (tick de 2 s; `q`/Esc sai; `f` abre a fila); render por função vinda de `pipeline.FormatRichDashboard`; `--once` e sem TTY seguem iguais | `internal/survey/painel.go`, `internal/pipeline/status_live.go`, `cmd/forge-sdd/status.go` e testes | 128-12 | `ARQ-02`, `TST-03`; `sdd-arquitetura` |
| 128-14 | remoção do código substituído: ANSI manual de `status_live.go` e `queue.go`, `gestureModel`, itens "⇄ Trocar Aba"; `go mod tidy` | `internal/pipeline/status_live.go`, `internal/survey/gesture.go`, `cmd/forge-sdd/queue.go`, `go.mod` | 128-13 | `COD-04`, `TST-05`; `sdd-codigo-e-testes` |

## Fatias e validação
- Cada task roda o trecho dela no bloco de `criteria.md` e, no fim, `go vet ./... && go test ./... -count=1`.
- **Reversão:** `git revert` do PR da task. A 128-09 é a única que mexe em `go.mod`; revertê-la exige reverter antes as tasks das ondas 3 e 4 que já entraram.
- **Release:** ondas 1 e 2 cabem numa beta sem mudança de dependência; ondas 3 e 4 em outra.

## Fora do plano
- Fluxo "Iniciar esteira", worktrees, tmux e `gh` (fix-97-02).
- charm.land v2; trocar o cobra; subcomando de topo novo.
- Adotar os IDs `UXI` neste repositório.
