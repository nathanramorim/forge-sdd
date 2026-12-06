# Plano: 128 Navegação do CLI

Quebra de baixo para cima, strangler tela por tela atrás do `internal/survey`; no máximo 7 tasks por onda. Cada task deixa `go vet ./...` e `go test ./...` verdes e pode ser revertida sozinha.

## Pré-requisito (fora desta iniciativa)
- `feat-97-05` (prompt único e "Abrir com o salvo") e `feat-97-06` (tmux silencioso): **já na `main`** desde a 5.3.2-beta. Nada bloqueia a onda 2.
- Onda 5: decisão D6 (licença do arsenal) antes da 128-15.

## Onda 1: contrato de teclas, modo e ajuda (huh v0.3, sem trocar versão)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 128-01 | construtor único de formulário; Esc volta, Ctrl+C sai (130); rodapé de teclas; os 5 formulários de `survey.go`, o drill-down e o detalhe passam por ele | `internal/survey/select.go`, `survey.go`, `queue_drilldown.go`, `task_detail.go`, `gesture.go` e testes | nenhuma | `DUP-01`, `DUP-04`, `TST-03`; `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes` |
| 128-02 | `survey.ModoInteracao` (TTY, `--non-interactive` persistente, `FORGE_NON_INTERACTIVE`, `CI`); erro "resposta necessária" com `ExitCode() == 3`; `isInteractive` passa a delegar | `internal/survey/`, `cmd/forge-sdd/main.go`, `menu.go` e testes | 128-01 | `ARQ-01`, `ARQ-06`, `COD-03`, `TST-04`; `sdd-arquitetura`, `sdd-codigo-e-testes` |
| 128-03 | grupos do cobra (Começar, Esteira, Acompanhar, Diagnóstico, Integrações e avançado), templates em pt-BR, `attach` oculto, códigos de saída na ajuda raiz, `shortHelp` gerado dos grupos | `cmd/forge-sdd/main.go`, `menu.go`, `deprecated.go` e testes | 128-02 (texto dos códigos) | `ARQ-06`, `COD-05`, `DUP-04`, `TST-02`; `sdd-arquitetura`, `sdd-codigo-e-testes` |
| 128-04 | `status --json` e `doctor --json` sem `--harness` | `cmd/forge-sdd/status.go`, `doctor.go` e testes | nenhuma (paralela) | `ARQ-06`, `SEG-08`, `TST-02`; skill `novo-subcomando-cli-sdd` |

Paralelismo: 128-04 corre junto com 128-01; 128-02 e 128-03 em sequência (mesmo `main.go`).

## Onda 2: menu navegável (huh v0.3)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 128-05 | `survey.Navegador` (pilha, trilha, cursor por tela, atalhos declarados como dados com tecla, rótulo e ação) e `menuTree` em dados; os 4 menus atuais migram para a árvore sem mudar ações | `internal/survey/navegador.go`, `cmd/forge-sdd/menu.go` e testes | 128-01 (97-05 já na `main`) | `ARQ-01`, `DUP-01`, `TST-03`; `sdd-arquitetura`, `sdd-reuso-e-duplicacao` |
| 128-06 | menu por intenção (Começar, Acompanhar, Diagnosticar, Configurar, Ajuda); próximo passo no topo pelo estado; "Configurações" e "Settings" viram "Configurar"; "Fila" abre o drill-down; pausa de uma tecla | `cmd/forge-sdd/menu.go`, `internal/survey/select.go` e testes | 128-05 | `COD-05`, `DUP-03`, `TST-03`; `sdd-codigo-e-testes` |
| 128-07 | **o gesto fica e aparece:** ← → no menu principal continuam ligando e desligando o modo avançado (confirmação da ADR-0013 ao ligar), agora declarados como atalhos da tela raiz e escritos no rodapé ("→ modo avançado · ← modo normal", com o estado atual); item "Modo avançado" também em Configurar; os dois caminhos chamam o mesmo `applyAutonomyGesture` | `cmd/forge-sdd/menu.go`, `internal/survey/gesture.go`, `menu_autonomy_test.go` | 128-05, 128-06 (D2 decidida) | `COD-04`, `TST-03`; `sdd-codigo-e-testes` |
| 128-08 | "Ajuda" no menu: lista dos grupos da 128-03, Enter mostra o `--help` do comando, Esc volta | `cmd/forge-sdd/menu.go` e testes | 128-03, 128-05 | `DUP-04`, `ARQ-01`; `sdd-arquitetura` |

128-07 e 128-08 podem correr em paralelo depois da 128-06 (blocos diferentes do `menu.go`; quem entrar depois faz rebase).

## Onda 3: troca da ferramenta (huh v1.0.1)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 128-09 | context7 na versão exata; `go get github.com/charmbracelet/huh@v1.0.1`; `go` do módulo para 1.23; ajustes só em `internal/survey`; teste do formulário real com `WithInput`/`WithOutput`; 6 alvos compilam; teto de peso; ADR movida para `sdd/spec/adr/` e `D3` atualizada | `go.mod`, `go.sum`, `internal/survey/`, `sdd/spec/decisions.md`, `sdd/spec/stack.md`, `sdd/spec/adr/adr-0039-*.md` | onda 2, D1, D5 | `SEG-07`, `ARQ-04`, `FLX-05`, `TST-05`; `sdd-seguranca`, `sdd-fluxo-e-portao` |
| 128-10 | modo acessível (`FORGE_ACESSIVEL`, `--acessivel`) no construtor único; `NO_COLOR` respeitado | `internal/survey/`, `cmd/forge-sdd/main.go` e testes | 128-09 | `TST-03`, `TST-04`; `sdd-codigo-e-testes` |
| 128-11 | **movida para a 130** (`sdd/discovery/130-instalacao-guiada-e-referencias`, init em páginas e resumo); dono único lá (`DUP-01`) | — | — | — |

128-10 sozinha (a 128-11 foi para a 130).

## Onda 4: telas vivas em bubbletea v1 e limpeza
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 128-12 | fila como modelo bubbletea: abas por ← →, Esc no detalhe volta à mesma linha; laço sai de `cmd/forge-sdd/queue.go` para `survey`; `status -i`, `queue -i` e `queue panel -i` chamam o mesmo ponto | `internal/survey/queue_drilldown.go`, `task_detail.go`, `cmd/forge-sdd/queue.go`, `status.go` e testes | 128-09 | `ARQ-01`, `DUP-01`, `TST-03`; `sdd-arquitetura` |
| 128-13 | painel vivo como modelo bubbletea (tick de 2 s; `q`/Esc sai; `f` abre a fila); render por função vinda de `pipeline.FormatRichDashboard`; `--once` e sem TTY seguem iguais | `internal/survey/painel.go`, `internal/pipeline/status_live.go`, `cmd/forge-sdd/status.go` e testes | 128-12 | `ARQ-02`, `TST-03`; `sdd-arquitetura` |
| 128-14 | remoção do código substituído: ANSI manual de `status_live.go` e `queue.go`, itens "⇄ Trocar Aba"; `go mod tidy`. O gesto ← → do menu principal **fica** (D2) | `internal/pipeline/status_live.go`, `cmd/forge-sdd/queue.go`, `go.mod` | 128-13 | `COD-04`, `TST-05`; `sdd-codigo-e-testes` |

## Onda 5: catálogo de harness e escolha guiada pelas flags e `/constitution` (contexto delimitado `internal/catalogo`)
Sem dependência nova de módulo (`SEG-07`): `git` por subprocesso com argumentos explícitos (`SEG-03`) e `encoding/json`. Conteúdo do arsenal `ccdfc92` embutido via `embed.FS` (`ARQ-03`); referência externa opcional (fusão com a antiga 129, D8). Ordem: embutido primeiro (128-15, 128-16, 128-18 e 128-19); a origem externa e o assistente do `init` foram para a 130 (130-02, 130-06 e 130-07). Pode começar depois da onda 1.

| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 128-15 | sincronizador: copia a lista fechada de documentos do arsenal (seção "Catálogo de harness" do `discovery.md`) de um checkout e commit dados, sem editar; grava `ORIGEM.json` (repositório, commit, data, sha256 por arquivo, links para fora da lista); falha em arquivo sem frontmatter ou fora da lista | `scripts/sincronizar_arsenal.py`, `scripts/sincronizar_arsenal_test.go`, `internal/catalogo/arsenal/` (conteúdo sincronizado) | D6 | `DUP-01`, `SEG-05`, `TST-02`; `sdd-reuso-e-duplicacao`, `sdd-seguranca` |
| 128-16 | pacote `internal/catalogo`: `embed.FS` da pasta, `catalogo.json` (categorias, opções, documentos, fundamentos, conectores banco × stack), `Opcoes(categoria)`, `Documentos(escolha)`, `Conector(banco, stack)`, `Validar(valor)`; opção sem documento não é listada; lib sugerida precisa aparecer num documento embutido; linha nova em `sdd/spec/concepts.md` e `modules.md` | `internal/catalogo/`, `sdd/spec/concepts.md`, `sdd/spec/modules.md` e testes | 128-15 | `ARQ-02`, `ARQ-03`, `DUP-01`, `TST-03`; `sdd-arquitetura` |
| 128-17 | **movida para a 130** (`sdd/discovery/130-instalacao-guiada-e-referencias`, escolha guiada no init); dono único lá (`DUP-01`) | — | — | — |
| 128-18 | instalação: `scaffold` grava em `.agents/arsenal/<caminho no arsenal>` os fundamentos e os documentos das opções escolhidas (sem render); `sdd/spec/stack.md` do projeto ganha "Escolhas" e "Camada de dados" (RN-10), com "Outro" marcado "sem harness no forge"; `--dry-run` só lista; `forge update` reinstala com backup; `doctor` mostra o commit e a data do catálogo | `internal/scaffold/`, `internal/scaffold/templates/sdd/spec/stack.md.tmpl`, `internal/doctor/` e testes | 128-16 | `ARQ-03`, `ARQ-05`, `DUP-01`, `TST-04`; `sdd-arquitetura` |
| 128-19 | flags e `/constitution` (também dona, com a D1 da 130, aprovada em 06/12/2026, de banco, arquitetura, backend e frontend: campos opcionais `backend`, `frontend` e `arquitetura` no `.sddrc`, conector do banco no `--listar-opcoes --json` e "Outro" que pede o nome): `--stack` e `--db` validados pelo catálogo e novas `--arquitetura`, `--backend`, `--frontend`; valor fora do catálogo vira `outro:<nome>` com aviso (RN-9); `forge init --listar-opcoes [--json]` imprime o catálogo sem tocar o disco; a referência `/constitution` (template e cópia local) lista as opções por esse comando e oferece "Outro" | `cmd/forge-sdd/main.go`, `internal/config/config.go`, `internal/scaffold/templates/.agents/skills/sdd-concepcao/references/constitution.md.tmpl`, `.agents/skills/sdd-concepcao/references/constitution.md` e testes | 128-16, 128-02 | `ARQ-01`, `ARQ-05`, `ARQ-06`, `TST-02`; skill `novo-subcomando-cli-sdd` |
| 128-20 | **movida para a 130** (`sdd/discovery/130-instalacao-guiada-e-referencias`, origem externa); dono único lá (`DUP-01`) | — | — | — |
| 128-21 | **movida para a 130** (`sdd/discovery/130-instalacao-guiada-e-referencias`, ligação da origem); dono único lá (`DUP-01`) | — | — | — |

128-18 e 128-19 em paralelo depois da 128-16. `.agents/arsenal/` editado pela pessoa fica preservado e o novo vai como `<nome>.novo.md` (128-18). Release própria, independente das ondas 3 e 4. Onda 5 tem 4 tasks (128-15, 128-16, 128-18 e 128-19).

## Fatias e validação
- Cada task roda o trecho dela no bloco de `criteria.md` e, no fim, `go vet ./... && go test ./... -count=1`.
- **Reversão:** `git revert` do PR da task. A 128-09 é a única que mexe em `go.mod`; revertê-la exige reverter antes as tasks das ondas 3 e 4 que já entraram.
- **Release:** ondas 1 e 2 cabem numa beta sem mudança de dependência; ondas 3 e 4 em outra; onda 5 em outra (sem dependência nova).
- **Pré-requisito da 130-06 (ex-128-20):** `padroes-de-projeto/` do arsenal (PR #9) só entra se mesclado antes do commit fixado.
- **Atualizar o catálogo depois:** rodar `scripts/sincronizar_arsenal.py` com o commit novo do arsenal num PR próprio; o teste de hash e o de lib citada mostram o que mudou.

## Fora do plano
- Fluxo "Iniciar esteira", worktrees, tmux e `gh` (fix-97-02).
- charm.land v2; trocar o cobra; subcomando de topo novo.
- Adotar os IDs `UXI` ou `MOD` neste repositório.
- Editar o arsenal; embutir `governanca/`, `decisoes/`, `conteudo/` e `plataformas/claude-code/`; gerar código de adaptador de banco.
