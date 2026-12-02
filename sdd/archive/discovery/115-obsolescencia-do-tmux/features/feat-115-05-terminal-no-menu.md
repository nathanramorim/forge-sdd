# feat-115-05: escolher o terminal pelo menu de Configurações

**Iniciativa:** 115-obsolescencia-do-tmux
**Origem:** `fix-115-02` (`fixes/fix-115-02-terminal-no-menu.md`), escopo inteiro (itens 1 a 6 da Correção)
**Versão alvo:** 5.3.3-beta
**Status:** review_pending
**Tamanho:** S
**Depende de:** nenhuma (a `feat-115-04` já está mesclada)
**Bloqueia:** nenhuma

## Objetivo

O `configMenu` ganha a opção "Onde abrir as sessões (janelas do sistema ou tmux)", que grava `terminal` no `forge.json`. Assim, o rótulo do menu principal ("agentes, terminal, modo ao vivo/headless") corresponde ao submenu, e o modo ao vivo fica alcançável depois de gravar `tmux`. O `auto` continua abrindo janelas do sistema (ADR-0026 D-1).

## Modelo do módulo

**Enxuto** (`ARQ-11`): só `cmd/forge-sdd/menu.go` e o teste dele. O menu adapta a entrada e grava pela função dona da configuração (`config.SaveForgeConfig`). A decisão de terminal continua em `internal/pipeline` (`ResolveTerminal`). Sem pacote novo.

### Arquivos-alvo

| Arquivo | Linhas | Mudança |
|---|---|---|
| `cmd/forge-sdd/menu.go` | `:56` (`menuEnv`) e `:115` (construção) | novo campo `goos string`, preenchido com `runtime.GOOS`; helper `e.os()` devolve `runtime.GOOS` quando vazio |
| `cmd/forge-sdd/menu.go` | `:501-566` (`configMenu`) | opção `{Label: "Onde abrir as sessões (janelas do sistema ou tmux)", Value: "terminal"}` entre `perms` e `mode`; submenu `"Onde abrir as sessões"` com `e.p.Select` |
| `cmd/forge-sdd/menu.go` | `:572-590` (`terminalLabel`) | troca `runtime.GOOS` por `e.os()`; nada mais muda |
| `cmd/forge-sdd/menu_test.go` | novos testes | os 8 testes dos critérios, no padrão de `TestMenu_ConfigurarPermissoes` (`:260`) |

### Comportamento do submenu

1. `"Janelas do sistema"` grava `config.TerminalAuto`.
2. `"tmux (3 painéis)"` grava `config.TerminalTmux`. Com `e.preflightEnv.LookPath("tmux")` com erro, o rótulo vira `"tmux (3 painéis) (tmux não encontrado no PATH)"`; escolher grava `tmux` mesmo assim, sem pergunta nem aviso extra (ADR-0026 D-2).
3. Com `e.os() == "windows"`, a opção tmux não aparece; o item continua para limpar um `terminal: tmux` vindo de outro sistema.
4. Pré-seleção: `tmux` se `cfg.Terminal == tmux`; nos demais casos (`auto`, `native` ou vazio), `"Janelas do sistema"`.
5. Gravação pelo caminho comum do `configMenu` (`config.SaveForgeConfig(e.dir, cfg)` e `"✓ Gravado em .forge/config/forge.json"`). Esc ou erro cai no `continue` existente, sem gravar.
6. Gravar `auto` com `cfg.SessionMode == live` grava também `session_mode: headless` na mesma chamada e escreve `"Modo ao vivo exige tmux: o modo de sessão voltou para headless."`. Gravar `tmux` não mexe no `session_mode`.
7. Sem mudança em `ResolveTerminal`, na flag `--terminal`, no `forge.json` padrão (`internal/config/forge.go:187`) e no rótulo do menu principal (`menu.go:181`).

## Decisões do projeto aplicadas

- **ADR-0026 D-1 e D-2:** o padrão continua sendo as janelas do sistema; o tmux só entra por pedido explícito, e o menu passa a ser mais um jeito de pedir. Com o tmux ausente, abre em janelas sem aviso.
- **ADR-0026 D-3:** o modo ao vivo só vale com `terminal: tmux`; o item 6 grava `headless` junto e não muda a ADR.
- **ADR-0005 (menu navegável):** o menu executa e grava pelos donos, sem lógica própria (`concepts.md`, linha "Menu do `forge`").
- **ADR-0024 item 5:** o tmux é uma opção de interface.
- **Módulos:** `cmd/forge-sdd` (adaptação) e `internal/config` (dono do `forge.json`). **Fluxo:** Pipeline Multi-Sessão (ADR-0004), sem alteração.
- `DUP-01`: a decisão de terminal continua só em `ResolveTerminal`.
- `TST-03`: casos negativos explícitos (Esc não grava, tmux ausente sem aviso extra, Windows sem tmux).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Escolha do terminal | `internal/pipeline/tmux.go:33` (`ResolveTerminal`) | Precedência flag > `forge.json` > auto; tmux ausente cai para native | reusar | Dono único da decisão (`DUP-01`), sem mudança |
| Valores de terminal | `internal/config/forge_profiles.go:38-45` | `TerminalAuto`, `TerminalTmux`, `TerminalNative`, `ValidTerminal` | reusar | Evita literais no menu |
| Gravação de config | `internal/config/forge_profiles.go:239` (`SaveForgeConfig`); `menu.go:555` | Gravação atômica já usada pelo `configMenu` | reusar | Mesma regra das outras configurações |
| Submenus de config | `menu.go:529-549` (`mode`, `context`) | Padrão `e.p.Select` + `continue` em erro | reusar | Esc não grava sem código novo |
| Rótulo de onde abre | `menu.go:572` (`terminalLabel`) | Usa `ResolveTerminal` e `runtime.GOOS` fixo | estender | Só o SO passa a vir de `e.os()`, para testar o Windows sem build tag |
| Detecção do tmux | `menuEnv.preflightEnv.LookPath` | Já injetável nos testes (`allFound()`) | reusar | Sem dependência nova |
| Opção de terminal no menu | `menu.go:501-566` e `.agents/skills/` | Nenhuma opção grava `terminal`; nenhuma skill cobre o menu Go | criar | A opção nova no `configMenu` é o defeito da fix-115-02 |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-10`, `ARQ-11`, `COD-01`, `COD-03`, `COD-05`, `DUP-01`, `DUP-02`, `FLX-01`, `GOV-01`, `TST-01`, `TST-03`, `TST-05`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

Testes em `cmd/forge-sdd/menu_test.go`, no padrão de `TestMenu_ConfigurarPermissoes` (`scripted` + `menuFor` + `config.LoadForgeConfig`):

1. `TestMenu_TerminalGravaTmux`: com tmux no PATH, `Configurações → terminal → tmux` grava `terminal: tmux` e mostra `"Gravado em .forge/config/forge.json"`.
2. `TestMenu_TerminalGravaJanelas`: partindo de `terminal: tmux`, escolher `"Janelas do sistema"` grava `terminal: auto`.
3. `TestMenu_TerminalEscNaoGrava` (negativo): Esc no submenu deixa o `forge.json` igual byte a byte e não mostra `"Gravado"`.
4. `TestMenu_TerminalSemTmuxMostraAviso` (negativo): com `LookPath("tmux")` falhando, o rótulo da opção tmux contém `"(tmux não encontrado no PATH)"`; escolher a opção grava `tmux`, e a saída não tem aviso além de `"Gravado"`.
5. `TestMenu_TerminalWindowsNaoOfereceTmux` (negativo): com `goos: "windows"`, as opções do submenu não incluem o valor `tmux`.
6. `TestMenu_TerminalJanelasDesligaModoAoVivo`: partindo de `terminal: tmux` e `session_mode: live`, gravar `"Janelas do sistema"` grava `terminal: auto` e `session_mode: headless` e mostra `"Modo ao vivo exige tmux"`.
7. `TestMenu_RotuloConfiguracoesCorrespondeAoSubmenu`: o rótulo do item `valConfig` cita "terminal" e "ao vivo"; o `configMenu` tem uma opção com valor `terminal`; depois de gravar `tmux`, o submenu `mode` oferece `config.SessionModeLive`.
8. `TestMenu_TerminalLabelUsaGoos`: `terminalLabel` com `goos: "windows"` e `wt.exe` no `LookPath` devolve `"em painéis do Windows Terminal"`.
9. Regressão: `TestUp_Terminal` e os testes de `ResolveTerminal` (`TestTmux_ResolverTerminalPorPrecedencia`, `TestTmux_NaoExisteNoWindowsNativo`) seguem verdes sem edição.
10. `go vet ./...` e `go test ./...` terminam com código 0.

```bash
set -o pipefail
go build ./...
T='TestMenu_TerminalGravaTmux|TestMenu_TerminalGravaJanelas|TestMenu_TerminalEscNaoGrava|TestMenu_TerminalSemTmuxMostraAviso|TestMenu_TerminalWindowsNaoOfereceTmux|TestMenu_TerminalJanelasDesligaModoAoVivo|TestMenu_RotuloConfiguracoesCorrespondeAoSubmenu|TestMenu_TerminalLabelUsaGoos'
# os 8 testes existem (critérios 1 a 8)
test "$(go test -list "$T" ./cmd/forge-sdd | grep -c '^TestMenu_')" -eq 8
go test ./cmd/forge-sdd -count=1 -run "$T"
# a opção nova grava terminal e o rótulo do Windows sai de e.os()
grep -q 'Value: "terminal"' cmd/forge-sdd/menu.go
! grep -n 'runtime.GOOS ==' cmd/forge-sdd/menu.go || exit 1
# critério 9: regressão sem edição
git diff --quiet origin/main -- internal/pipeline/tmux.go internal/pipeline/tmux_test.go cmd/forge-sdd/up_sessions_test.go
go test ./cmd/forge-sdd ./internal/pipeline -count=1 -run 'TestUp_Terminal|TestTmux_ResolverTerminalPorPrecedencia|TestTmux_NaoExisteNoWindowsNativo'
# critério 10
go vet ./...
go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestMenu_TerminalEscNaoGrava`, `TestMenu_TerminalSemTmuxMostraAviso` e `TestMenu_TerminalWindowsNaoOfereceTmux`.
