# Fix 115-02 — Escolher o terminal pelo menu de Configurações

**Iniciativa:** 115-obsolescencia-do-tmux
**Versão alvo:** 5.3.3-beta
**Tamanho:** S
**Status:** aprovada (split em feat-115-05)

## Problema

Relato do dono: "não removeu usar o tmux não né? porque não abriu, eu acabei de instalar e quando dei forge up não rolou". O projeto tinha `"terminal": "auto"` em `.forge/config/forge.json` e o tmux instalado em `/opt/homebrew/bin/tmux`. O `forge up` abriu em janelas do sistema. Isso segue a ADR-0026: o tmux só entra quando a pessoa o pede. O defeito está no menu, que não oferece nenhum jeito de pedir.

- O item do menu principal promete "Configurações (agentes, terminal, modo ao vivo/headless)" (`cmd/forge-sdd/menu.go:181`), mas o `configMenu` (`menu.go:501-566`) só tem `init`, `agents`, `perms`, `mode` e `context`. Nenhuma tela do menu grava `terminal`.
- O modo ao vivo só é oferecido quando `cfg.Terminal == config.TerminalTmux` (`menu.go:535-537`). Como o menu não grava `tmux`, o modo ao vivo também fica fora de alcance pelo menu.

**Decisão do dono:** opção no menu. O `auto` continua abrindo janelas do sistema (ADR-0026 D-1 não muda).

## Feature Correlacionada

- **Origem:** `sdd/discovery/115-obsolescencia-do-tmux/features/feat-115-04-tmux-como-opcao.md`, que trouxe o tmux de volta como opção (`--terminal tmux` ou `terminal: tmux`). O caminho pelo menu ficou de fora. O menu de Configurações vem da iniciativa `71-menu-interativo-e-agente-por-sessao` (ADR-0005).
- **Causa-raiz:** `ResolveTerminal` (`internal/pipeline/tmux.go:33-48`) só devolve `tmux` com a flag ou com `cfg.Terminal == "tmux"`. Esse é o contrato da ADR-0026 D-1 e D-2, e não muda. A 115-04 religou a flag e a chave, mas não pôs a chave no `configMenu`. O rótulo do menu principal promete o que o submenu não oferece.
- **Evidência:** `forge.json` do dono com `terminal: auto` e tmux no PATH, `forge up` abrindo janelas do sistema. Hoje, `grep -n '"terminal"\|Terminal =' cmd/forge-sdd/menu.go` não encontra nenhuma atribuição a `cfg.Terminal`.

## Correção

1. **Nova opção em Configurações:** `{Label: "Onde abrir as sessões (janelas do sistema ou tmux)", Value: "terminal"}` no `configMenu`, entre `perms` e `mode`.
2. **Submenu `"Onde abrir as sessões"`** (`e.p.Select`):
   - `"Janelas do sistema"` grava `config.TerminalAuto`.
   - `"tmux (3 painéis)"` grava `config.TerminalTmux`. Com o tmux fora do PATH (`e.preflightEnv.LookPath("tmux")` com erro), o rótulo vira `"tmux (3 painéis) (tmux não encontrado no PATH)"`. Escolher essa opção mesmo assim grava `tmux`, sem pergunta e sem aviso extra. O `forge up` então abre em janelas sem avisar, como já faz desde a feat-97-06 e a ADR-0026 D-2.
   - No Windows nativo, a opção tmux não aparece e o submenu oferece só `"Janelas do sistema"`. O item continua lá para limpar um `terminal: tmux` vindo de um `forge.json` compartilhado entre sistemas.
   - Valor pré-selecionado: `tmux` se `cfg.Terminal == tmux`; nos demais casos (`auto`, `native` ou vazio), `"Janelas do sistema"`.
3. **Gravação:** usa o caminho comum do `configMenu`, com `config.SaveForgeConfig(e.dir, cfg)` e `"✓ Gravado em .forge/config/forge.json"`. Esc ou erro no submenu cai no `continue` que já existe, sem gravar nada.
4. **Troca para janelas com `session_mode: live` gravado (decisão desta spec):** ao gravar `auto` com `cfg.SessionMode == live`, o menu grava também `session_mode: headless` na mesma chamada e escreve `"Modo ao vivo exige tmux: o modo de sessão voltou para headless."`. Motivo: a ADR-0026 D-3 já faz o `forge up` rodar em headless nesse caso. Manter `live` no arquivo seria uma configuração que nunca vale e que avisaria a cada `up`. Gravar `tmux` não mexe no `session_mode`.
5. **SO testável:** `menuEnv` ganha o campo `goos string`, preenchido com `runtime.GOOS` na construção de `menu.go:115`. Vazio também vale `runtime.GOOS`, por um helper `e.os()`, para que os `menuEnv{}` existentes nos testes continuem válidos. O submenu e o `terminalLabel` (`menu.go:572-590`, hoje com `runtime.GOOS` fixo) passam a ler `e.goos`. É a única mudança no `terminalLabel`.
6. **Sem mudança** em `ResolveTerminal`, na flag `--terminal`, no `forge.json` padrão (`terminal: auto`, `internal/config/forge.go:187`) e no rótulo do menu principal. O rótulo do principal passa a corresponder ao submenu: o terminal tem item próprio, e o modo ao vivo fica alcançável depois de gravar `tmux`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): só `cmd/forge-sdd/menu.go` e o teste dele. O menu adapta a entrada e grava pela função dona da configuração (`config.SaveForgeConfig`). A decisão de terminal continua em `internal/pipeline` (`ResolveTerminal`). Sem pacote novo.

## Decisões do projeto aplicadas

- **ADR-0026 D-1 e D-2:** o padrão continua sendo as janelas do sistema. O tmux só entra por pedido explícito, e o menu passa a ser mais um jeito de pedir. Com o tmux ausente, abre em janelas sem aviso (texto da D-2 alterado pelo fix-97-02 D-c).
- **ADR-0026 D-3:** o modo ao vivo só vale com `terminal: tmux`. O item 4 grava `headless` junto e não muda a ADR, então não precisa de nota nela.
- **ADR-0005 (menu navegável):** o menu executa e grava pelos donos e não tem lógica própria (`concepts.md`, linha "Menu do `forge`").
- **ADR-0024 item 5:** o tmux é uma opção de interface.
- **Módulos:** `cmd/forge-sdd` (adaptação) e `internal/config` (dono do `forge.json`). **Fluxo:** Pipeline Multi-Sessão (ADR-0004), sem alteração.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Escolha do terminal | `internal/pipeline/tmux.go:33` `ResolveTerminal` | Precedência flag > `forge.json` > auto; tmux ausente cai para native | **reusar** sem mudança | Dono único da decisão (`DUP-01`) |
| Valores de terminal | `internal/config/forge_profiles.go:38-45` | `TerminalAuto`, `TerminalTmux`, `TerminalNative`, `ValidTerminal` | **reusar** | Evita literais no menu |
| Gravação de config | `internal/config/forge_profiles.go:239` `SaveForgeConfig`; `menu.go:555` | Gravação atômica já usada pelo `configMenu` | **reusar** o caminho comum | Mesma regra das outras configurações |
| Submenus de config | `menu.go:529-549` (`mode`, `context`) | Padrão `e.p.Select` + `continue` em erro | **reusar** o padrão | Esc não grava sem código novo |
| Rótulo de onde abre | `menu.go:572` `terminalLabel` | Usa `ResolveTerminal` e `runtime.GOOS` | **estender** só o SO (`e.goos`) | Testar o Windows sem build tag |
| Detecção do tmux | `menuEnv.preflightEnv.LookPath` | Já injetável nos testes (`allFound()`) | **reusar** | Sem dependência nova |
| Skill de menu | `.agents/skills/` | Nenhuma cobre o menu Go | **criar** a opção no menu (não é skill) | Mudança só no menu Go |

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-10`, `ARQ-11`, `COD-01`, `COD-03`, `COD-05`, `DUP-01`, `DUP-02`, `FLX-01`, `GOV-01`, `TST-01`, `TST-05`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

Testes em `cmd/forge-sdd/menu_test.go`, no padrão de `TestMenu_ConfigurarPermissoes` (`scripted` + `menuFor` + `config.LoadForgeConfig`):

1. `TestMenu_TerminalGravaTmux`: com tmux no PATH, `Configurações → terminal → tmux` grava `terminal: tmux` e mostra `"Gravado em .forge/config/forge.json"`.
2. `TestMenu_TerminalGravaJanelas`: partindo de `terminal: tmux`, escolher `"Janelas do sistema"` grava `terminal: auto`.
3. `TestMenu_TerminalEscNaoGrava` (negativo): Esc no submenu deixa o `forge.json` igual byte a byte e não mostra `"Gravado"`.
4. `TestMenu_TerminalSemTmuxMostraAviso` (negativo): com `LookPath("tmux")` falhando, o rótulo da opção tmux contém `"(tmux não encontrado no PATH)"`. Escolher a opção grava `tmux`, e a saída não tem aviso além de `"Gravado"`.
5. `TestMenu_TerminalWindowsNaoOfereceTmux` (negativo): com `goos: "windows"`, as opções do submenu não incluem o valor `tmux`.
6. `TestMenu_TerminalJanelasDesligaModoAoVivo`: partindo de `terminal: tmux` e `session_mode: live`, gravar `"Janelas do sistema"` grava `terminal: auto` e `session_mode: headless` e mostra `"Modo ao vivo exige tmux"`.
7. `TestMenu_RotuloConfiguracoesCorrespondeAoSubmenu`: o rótulo do item `valConfig` cita "terminal" e "ao vivo". O `configMenu` tem uma opção com valor `terminal`. Depois de gravar `tmux`, o submenu `mode` oferece `config.SessionModeLive`.
8. `TestMenu_TerminalLabelUsaGoos`: `terminalLabel` com `goos: "windows"` e `wt.exe` no `LookPath` devolve `"em painéis do Windows Terminal"`.
9. Regressão: `TestUp_Terminal` e os testes de `ResolveTerminal` seguem verdes sem edição.
10. `go vet ./...` e `go test ./...` terminam com código 0.
