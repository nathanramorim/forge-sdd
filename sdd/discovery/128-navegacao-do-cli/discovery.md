# Discovery: 128 Navegação do CLI

## Pedido do dono (literal, 30/11/2026)
> "melhorar a navegação do CLI e, se for necessário, mudar a ferramenta do CLI. Quero uma navegação conforme especificamos em nosso arsenal de IA."

## Clarify (`sdd/memory/clarify.md`)
- **Critério implícito:** "conforme o arsenal" vira a tabela de aderência abaixo; cada lacuna tem critério executável no `criteria.md`.
- **Escopo com duas leituras** ("melhorar" ou "trocar a ferramenta"): resolvido com uma recomendação explícita (seção Ferramenta) que o dono confirma na Aprovação da spec (D1).
- **Dependência externa:** o fix-97-02 (features `feat-97-04` a `feat-97-08`) mexe no mesmo fluxo "Iniciar esteira"; tratado como pré-requisito, sem reimplementar.
- Nenhuma pergunta bloqueante: as escolhas que dependem de gosto do dono estão em "Decisões para a Aprovação da spec".

## Fonte da navegação desejada
O arsenal (`/Users/nathanamorim/git/arsenal-ia`, commit `ccdfc92`, só leitura) trata CLI em `principios/construcao-de-cli.md` (fluxo de 8 passos e regras `CLI-01` a `CLI-10`) e em `governanca/rules-de-projeto-forge-sdd.md` (a rule `cli.md` pronta). Não há documento de TUI. Duas fontes complementam por analogia, sem virar ID deste repositório:
- **Navegação montada por manifesto** (`FE-04`, `MOD-08` e `principios/clean-architecture.md`, "o shell monta o menu a partir dos manifestos"): no terminal, o menu sai de uma tabela única, não de `switch` espalhado.
- **Acessibilidade e "voltar devolve para onde você estava"** (`stacks/react/convencoes.md`, "navegação por teclado e foco visível", e os IDs `UXI-01` e `UXI-04` que a iniciativa 124 pôs no template, ainda não adotados aqui, decisão G6 da 124).

`decisoes/` do arsenal só tem o modelo (`0000-template-adr.md`); `governanca/criterios-avaliacao-lib.md` orienta a escolha de biblioteca (licença, manutenção, transitivas, alternativa nativa).

## Problema
O `forge` sem argumentos abre um menu (`ADR-0005`) que funciona, mas a navegação não é previsível:
- **Esc e Ctrl+C fazem a mesma coisa** (`internal/survey/select.go:24`): Ctrl+C num submenu só volta um nível, contra o costume do terminal; no formulário do `init` (`survey.go:93`) o Esc nem é tratado.
- **Gesto escondido:** ← e → sobre "Iniciar esteira" ligam e desligam o modo avançado (`menu.go:381-399`, `gesture.go:27-41`, iniciativa 88). Ninguém descobre sem ler o código.
- **Duas entradas de configuração** ("Configurações" e "Settings", `menu.go:177-178`), "Fila" emenda 4 saídas de comando seguidas (`menu.go:205-216`) e toda ação termina num seletor de uma opção só (`Pause`, `select.go:60-72`).
- **Ajuda crua:** "Ajuda" imprime a ajuda do cobra (`menu.go:229-231`): 32 comandos em ordem alfabética, cabeçalhos em inglês ("Usage", "Available Commands"), comando depreciado (`attach`) na lista e nenhum código de saída documentado.
- **Fila e painel vivo desconectados:** o painel (`internal/pipeline/status_live.go:411-422`) é um laço de ANSI que só aceita Ctrl+C; a fila (`queue_drilldown.go:240-266`) troca de aba por um item "⇄ Trocar Aba" e, ao voltar do detalhe, perde a seleção (`queue_drilldown.go:290-295`). O laço de telas mora em `cmd/forge-sdd/queue.go:310-350`, fora de `internal/`.
- **Automação sem contrato:** `--yes` só em `init`, `update` e `destroy`; não há `--non-interactive`; `status` não tem `--json` e o do `doctor` só vale com `--harness`; todo erro sai com código 1 (`main.go:536-547`).
- **"Iniciar esteira" longo e repetitivo:** coberto pelo fix-97-02 (`feat-97-05` e `feat-97-06`), que esta iniciativa consome.

## Para quem
- **Dono e quem adota o forge:** quer achar a próxima ação sem decorar comando e voltar sem se perder.
- **Agentes e scripts:** precisam de `--json`, de código de saída estável e de um modo que falhe em vez de perguntar.
- **Quem usa leitor de tela, Windows ou WSL:** precisa de modo acessível e de teclas que funcionem igual em qualquer terminal.

## Tabela de aderência ao arsenal
| Princípio (arsenal) | Como o forge faz hoje | Lacuna | Proposta (task) |
|---|---|---|---|
| Fluxo 1-2 ler e validar (`CLI-01`) | flags validadas na borda (`SEG-01`); formulário do `init` valida nome e agentes (`survey.go:24-66`) | sem lacuna de navegação | manter |
| Fluxo 3 detectar ambiente (`CLI-02`) | `isInteractive` (`menu.go:51-53`) só olha TTY; `terminalLabel` detecta Windows Terminal (`menu.go:527-546`) | não detecta `CI`, `TERM=dumb` nem pedido de modo acessível | detector único de modo de interação (128-02, 128-10) |
| Fluxo 4 doctor (`CLI-03`) | `forge doctor` e "Diagnóstico" no menu (`menu.go:256-290`) | ok | manter; ajuda o lista no grupo Diagnóstico (128-03) |
| Fluxo 5 plano / `--dry-run` (`CLI-04`) | `--dry-run` em `init`, `update` e `up`; o `init` interativo grava sem mostrar o plano (`main.go:160-191`) | a pessoa não vê o que será criado antes de confirmar | resumo do plano e confirmação no fim do formulário (128-11) |
| Fluxo 6 confirmar; `--yes` e `--non-interactive` (`CLI-06`) | `--yes` em 3 comandos (`main.go:494`, `:509`, `destroy.go:102`); sem `--non-interactive`; sem TTY o menu imprime a ajuda curta (`menu.go:103-106`) | prompts fora do menu travam ou falham com erro do huh | flag global `--non-interactive` e erro "resposta necessária" com código próprio (128-02) |
| Fluxo 7 idempotente (`CLI-05`) | escrita atômica (`SaveForgeConfig`, ADR-0018) | ok | manter |
| Fluxo 8 relatar e próximo passo; saída para gente e máquina (`CLI-07`) | `--json` em `gate`, `ps`, `archive`, `bus list`, `queue next/list`; `doctor --json` só com `--harness` (`doctor.go:457`); `status` sem `--json`; saída sempre 1 em erro (`main.go:546`) | falta `--json` onde agentes leem; códigos de saída não documentados; menu não sugere o próximo passo | `status --json`, `doctor --json` (128-04); códigos na ajuda (128-03); próximo passo no topo do menu (128-06) |
| Não vaza segredo (`CLI-08`) | `SEG-05`, `SEG-08` | ok | manter |
| CLI é casca (`CLI-10`, `ARQ-01`) | menu executa o `RunE` (`menu.go:68-88`, ADR-0005 D-7); laço da fila em `cmd/forge-sdd/queue.go:310-350` | tela com laço próprio no `cmd` | laço de telas vai para `internal/survey` (128-12) |
| Menu montado por manifesto (`FE-04`, `MOD-08`, por analogia) | opções em literais e `switch` (`menu.go:161-232`, `258-288`, `458-506`) | adicionar item exige mexer em 2 lugares; sem trilha de navegação | árvore do menu como dados, motor de pilha com trilha (128-05) |
| Voltar devolve ao estado de origem (`UXI-01`, por analogia) | Esc volta, mas a fila reabre no primeiro item (`queue_drilldown.go:290-295`); submenus reabrem no padrão fixo | contexto perdido | pilha guarda o cursor de cada tela (128-05, 128-12) |
| Teclado e foco visível; acessibilidade (`UXI-04` e React, por analogia) | huh v0.3 tem `WithAccessible` (`huh@v0.3.0/form.go:189`), nunca ligado; gesto ← → invisível | sem modo acessível; atalho sem rótulo | `FORGE_ACESSIVEL` / `--acessivel`; rodapé de teclas; modo avançado como item visível (128-01, 128-07, 128-10) |
| Texto no nível do público (`UXI-02`, `COD-05`) | menu em pt-BR; ajuda do cobra em inglês; "Settings" em inglês | mistura de idiomas | ajuda e rótulos em pt-BR (128-03, 128-06) |
| Escolha de biblioteca (`criterios-avaliacao-lib`) | huh v0.3.0 (jan/2024), bubbletea v0.25 indireta, mas importada direto em `gesture.go:6` | versão parada há quase 3 anos; sem `WithInput`/`WithOutput` para testar o formulário real | huh v1.0.1 atrás do `internal/survey` (128-09) |

## Ferramenta: comparação e recomendação
Versões conferidas no proxy oficial de módulos Go em 30/11/2026 (`go list -m -versions`; o context7 não estava disponível nesta sessão, ver `A confirmar`).

| Opção | O que muda | Prós | Contras |
|---|---|---|---|
| A. Manter huh v0.3.0 + cobra v1.9.1 | nada | zero risco de dependência | bubbletea v0.25 (correções de Windows e redimensionamento ficaram nas v1); sem `WithInput`/`WithOutput`/`RunWithContext`; o gesto já usa bubbletea direto, marcado como indireto |
| **B. huh v1.0.1 + bubbletea v1.3.x + cobra v1.9.1 (recomendada)** | sobe a mesma família; `go` do módulo de 1.22 para 1.23 (o `go.mod` da huh v1.0.1 pede `go 1.23.0`) | API estável v1; testes do formulário real sem TTY; modo acessível; bubbletea v1 para as 2 telas vivas; nenhuma família nova no binário | sobe o mínimo de Go; transitivas novas da mesma família (`charmbracelet/x/ansi`, `x/term`, `colorprofile`, `cellbuf`) |
| C. charm.land v2 (huh v2.0.3, bubbletea v2.2.0) | caminho de módulo novo e API quebrada (`View` devolve `tea.View`, teclas novas) | linha mais nova | exige `go 1.25.8` (huh) e `go 1.26.0` (bubbletea); migração maior; v2 ainda jovem |
| D. TUI própria só com bubbletea | reescreve menu e prompts | controle total | ADR-0011 já recusou "TUI completa própria" pelo peso; duplica o que a huh dá (`DUP-03`) |
| E. Outra (tview, promptui) | troca de família | — | tview é outro paradigma e mais pesado; promptui parado; nenhuma resolve algo que B não resolva |

**Recomendação: B, com cobra mantido.** A maior parte das lacunas é de desenho (teclas, árvore, ajuda, `--json`), não de ferramenta; por isso as ondas 1 e 2 entregam valor com a huh atual. A troca de versão entra na onda 3, atrás do `internal/survey` (único pacote que importa `charmbracelet`), porque destrava o teste do formulário real (`TST-04`), o modo acessível e as telas vivas em bubbletea v1. `ARQ-04` continua cumprido: são bibliotecas Go puras, sem CGO e sem programa externo em runtime. A v2 fica registrada como horizonte, quando o mínimo de Go do projeto chegar a 1.26. Rascunho da ADR: `adr-rascunho-navegacao-do-cli.md`.

## Jornada proposta (mapa de telas)
```text
forge  (sem TTY ou --non-interactive: ajuda curta, código 0)
└─ Menu principal  [Forge > ]  topo = próximo passo pelo estado
   ├─ Começar
   │  ├─ Instalar / Atualizar o Forge ......... init | update (formulário em páginas + plano + confirmar)
   │  ├─ Alinhar o projeto (/constitution) .... só no estado rascunho
   │  └─ Iniciar esteira ...................... "Abrir com o salvo?" [Abrir | Reconfigurar]  (feat-97-05)
   ├─ Acompanhar
   │  ├─ Painel vivo .......................... status --live  (f abre a fila, q/Esc sai)
   │  ├─ Status das iniciativas ............... status
   │  └─ Fila de tasks ........................ fila com abas ← →, Enter detalhe, Esc volta à mesma linha
   ├─ Diagnosticar ............................ Doctor | Gate | Processos | Pipeline | Recuperar jobs | Limpar worktrees (97-05)
   ├─ Configurar .............................. Agentes | Permissões | Modo de sessão | Contexto | Modo avançado | Chaves | Modelo e esforço
   └─ Ajuda ................................... comandos por grupo; Enter mostra o --help; códigos de saída
Teclas em toda tela: ↑↓ mover · Enter escolher · Esc voltar · Ctrl+C sair · ? ajuda das teclas
```

## Regras de negócio
- **RN-1** Esc sempre volta um nível; no menu principal, sai. Ctrl+C sai do `forge` de qualquer tela, com código 130.
- **RN-2** Toda tela mostra a trilha (`Forge > Configurar > Permissões`) e o rodapé de teclas.
- **RN-3** Voltar devolve o cursor à linha de onde a pessoa saiu (menu, aba e linha da fila).
- **RN-4** Sem TTY, com `--non-interactive`, `FORGE_NON_INTERACTIVE=1` ou `CI=true`, nenhum prompt abre: o comando usa a flag dada ou falha com "resposta necessária: use --<flag>" e código 3.
- **RN-5** Nenhum atalho fica escondido: toda ação tem uma linha visível no menu.
- **RN-6** Códigos de saída estáveis e na ajuda: 0 sucesso, 1 erro, 2 requisito faltando, 3 resposta necessária, 130 cancelado.
- **RN-7** O menu continua chamando o `RunE` do subcomando (ADR-0005 D-7); nenhuma regra nova mora na tela.
- **RN-8** Modo acessível (`FORGE_ACESSIVEL=1` ou `--acessivel`) troca as telas por perguntas linha a linha; `NO_COLOR` tira a cor.

## Escopo
**Dentro:** contrato de teclas; modo não interativo; ajuda agrupada em pt-BR com códigos de saída; `--json` em `status` e `doctor`; árvore do menu como dados com trilha e cursor preservado; menu por intenção com próximo passo; modo avançado visível; huh v1.0.1; modo acessível; formulário do `init` em páginas com plano; fila e painel vivo em bubbletea v1; remoção do código substituído.
**Fora:** o fluxo "Iniciar esteira", os worktrees e o tmux silencioso (fix-97-02, `feat-97-04` a `feat-97-08`); charm.land v2; trocar o cobra; subcomando de topo novo (`ARQ-06`); o orquestrador de sessões (ADR-0034, iniciativa 126); adotar os IDs `UXI` neste repositório.

## Riscos
- **R1 Conflito com a 97-05** em `menu.go` (`startSessions`). Mitigação: a onda 2 só começa com a 97-05 na `main`; a 128-05 trata `startSessions` como folha da árvore, sem mudar o miolo.
- **R2 Mínimo de Go sobe para 1.23.** Mitigação: o CI lê `go-version-file: go.mod`; goreleaser compila os 6 alvos no critério; a Constituição já diz "Go 1.22+".
- **R3 Peso do binário** (hoje 17,8 MB em darwin/arm64). Mitigação: critério de no máximo 15% a mais na 128-09; acima disso, a task para e volta ao dono.
- **R4 Quem usa o gesto ← →** perde o atalho. Mitigação: mensagem uma vez ("o modo avançado agora fica em Configurar") e decisão D2.
- **R5 Código 3 e 130 novos** podem surpreender scripts que esperam 1. Mitigação: só caminhos novos usam os códigos; `ARQ-06` registra o contrato na ajuda.
- **R6 Testes de tela sensíveis a largura e cor** (ADR-0011). Mitigação: modelos bubbletea testados por mensagens (`Update`) e `NO_COLOR`, sem depender de largura real.

## Decisões para a Aprovação da spec
- **D1** Ferramenta: B (huh v1.0.1 + bubbletea v1, cobra mantido)? Alternativas: A ou C.
- **D2** Tirar o gesto ← → do menu principal e pôr "Modo avançado (experimental)" em Configurar, com a mesma confirmação da ADR-0013?
- **D3** Ctrl+C sai do `forge` de qualquer tela (hoje volta um nível)?
- **D4** Códigos de saída 3 (resposta necessária) e 130 (cancelado)?
- **D5** Número da ADR: 0037 (a 0036 está reservada pelo fix-97-02)?
