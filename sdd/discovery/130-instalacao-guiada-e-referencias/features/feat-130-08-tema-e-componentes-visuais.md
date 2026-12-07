# feat-130-08: tema e componentes visuais do protótipo, aplicados ao init

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** decisão do dono em 07/12/2026 ("está muito feio, nada a ver com o protótipo"): entregar toda a UX do CLI do protótipo antes de seguir; onda 4 do `plan.md`
**Status:** spec em revisão (PR draft)
**Tamanho:** M
**Depende de:** feat-130-02 (mesclada)
**Telas do protótipo:** boas-vindas, nome, linguagem, assistente de IA, organização, resumo e pronto (canvas https://claude.ai/artifact/9dEQh3SWiaV2F4fhmRj6ig)

## Objetivo

O assistente do `init` (130-02) já pergunta uma coisa por página, mas usa o tema padrão do huh: opções em linha simples, sem descrição, sem "recomendado", sem progresso e com a ajuda de teclas em inglês ("enter next", "↑ up", "/ filter", "←/→ toggle"). Esta feature cria **uma fonte única de aparência** em `internal/survey` e os componentes do protótipo, e aplica tudo ao assistente do `init`:

- Cores abaixo são as do protótipo; a recomendação é aplicar o mesmo layout com os tokens do design system do forge (D-12). **Tema** (`survey.Tema()`, um `*huh.Theme` montado com lipgloss): fundo escuro do terminal, título em branco e negrito, ajuda em cinza `#a8adb9` com largura limitada (72 colunas), acento roxo `#bd93f9`.
- **Escolha em cartões** (`survey.Escolha`): cada opção num cartão; a selecionada com borda no acento (`#bd93f9` no protótipo) e fundo `#221d33`, as outras com borda `#2c313d` e fundo `#161922`; marcador `●` (selecionada) ou `○`; rótulo; etiqueta amarela `recomendado` (`#f1fa8c`) ao lado da opção marcada como recomendada; descrição numa linha abaixo, em cinza e recuada.
- **Progresso** (`survey.Progresso(n, total)`): "Passo N de M" mais barrinhas, preenchida no acento e vazia `#2c313d`.
- **Caixa de resumo** (`survey.CaixaResumo(pares)`): caixa com borda, duas colunas, chave em cinza e valor em branco.
- **Checagem** (`survey.LinhaChecagem(nivel, frase)`): `✓` verde `#50fa7b` para o que está pronto, `!` amarelo `#f1fa8c` para aviso, `✗` para bloqueio.
- **Rodapé** (`survey.Rodape(...)`): botões "← Voltar", "Mudar algo" (quando houver) e o principal no acento, mais a linha de teclas "Enter continua · Esc volta".
- **Teclas em português** (`survey.Teclas()`, um `*huh.KeyMap` com `key.WithHelp` em pt-BR) em **todos** os formulários de `internal/survey`: "Enter continua", "↑/↓ escolhe", "/ procura", "Espaço marca", "←/→ troca", "Esc volta", "Shift+Tab volta".

Sem cor (`NO_COLOR`) ou sem TTY, os mesmos componentes saem em texto puro: marcadores `●`/`○`, `[recomendado]`, "Passo N de M" com `■`/`□`, caixa com `+-|` e `OK`/`!`/`X` na checagem. Nada de sequência ANSI.

## Modelo do módulo

**Enxuto** (`ARQ-11`): componentes em `internal/survey` (único pacote que importa `charmbracelet`, critério da 130); `cmd/forge-sdd` não muda nesta feature. A paleta (só constantes hex, sem import) é a única casa das cores (`DUP-01`): pacote folha `internal/paleta` (D-3), lido pelo tema e, na 130-10, pela barra do tmux; linha nova em `sdd/spec/concepts.md` e `modules.md`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/paleta/paleta.go` (novo, pacote folha) | tokens de cor com os nomes do DS do forge (`Bg`, `Bg2`, `Bg3`, `Fg`, `Muted`, `Faint`, `Accent`, `Ok`, `Warn`, `Bad`), valores conforme a D-12; nenhuma cor literal fora dele |
| `sdd/spec/concepts.md`, `sdd/spec/modules.md` | linha de "paleta do CLI" com dono `internal/paleta` |
| `internal/survey/tema.go` (novo) | `Tema()`, `Teclas()`, `semCor()` (lê `NO_COLOR` e TTY por `telaAtual`, já existente) |
| `internal/survey/escolha.go` (novo) | `Escolha`: campo que implementa `huh.Field` do huh v0.3 (D-1); `Option` ganha `Descricao` e `Recomendado` (zero value = comportamento de hoje) |
| `internal/survey/componentes.go` (novo) | `Progresso`, `CaixaResumo`, `LinhaChecagem`, `Rodape` |
| `internal/survey/survey.go`, `select.go`, `gesture.go`, `queue_drilldown.go`, `task_detail.go` | todos os `huh.NewForm` passam por `novoFormulario(...)`, que aplica `Tema()` e `Teclas()`; assistente do `init` usa `Escolha`, `Progresso` e `CaixaResumo` |
| `internal/survey/testdata/*.golden` (novo) | goldens das telas em 100 colunas, sem cor e com cor |
| testes de `internal/survey` | testes nomeados abaixo |

## Decisões do projeto aplicadas

- **130 critério "survey é o único que importa charmbracelet":** mantido; `bubbletea`, `bubbles` e `lipgloss` já estão no `go.sum` (indiretas do huh v0.3) e passam a diretas em `go.mod` sem versão nova.
- **ADR-0005 / ADR-0026:** nenhum nome interno muda; só a aparência.
- **130-02:** páginas, resumo antes de gravar e `--yes` sem perguntas seguem iguais; muda só o render.
- **128 em backlog:** esta feature assume das tarefas da 128 apenas a ajuda de teclas em pt-BR e o rodapé de teclas (parte da 128-01), como a 128-11 já veio para a 130 (D-2). Esc/Ctrl+C, modo não interativo e huh v1 seguem na 128.

### Decisões a confirmar pelo dono

- **D-1 (seletor em cartões no huh v0.3).** O `Select` do huh v0.3.0 desenha cada opção numa linha só (`choicesView`: seletor + `option.Key`), com dois estilos (`SelectedOption`/`Option`); não tem descrição por opção, etiqueta, nem marcador `○` para as não selecionadas. Alternativas: (a) subir o huh (128-09, v1.0.1): troca de versão e `go 1.23`, ainda em backlog, e o `Select` do v1 também desenha uma linha por opção (conferir no context7 antes); (b) um componente próprio só para o seletor, que implementa a interface pública `huh.Field` do v0.3 (Init/Update/View/Focus/Blur/KeyBinds/WithTheme/…), entra nas mesmas páginas (`huh.NewGroup`) e usa só lipgloss e bubbletea que já estão no `go.sum`. **Recomendação: (b)**, sem dependência nova e sem esperar a 128; quando a 128-09 vier, o `Escolha` segue como campo.
- **D-2 (fatia da 128 que vem para a 130).** Ajuda de teclas em pt-BR e rodapé (parte da 128-01) vêm para esta feature; o menu por intenção (128-06) vem para a 130-09. **Recomendação:** registrar no `status.md` da 128 como a D10 fez, sem mexer no resto da 128.
- **D-3 (casa da paleta).** Hoje nem `survey` importa `pipeline` nem o contrário (`go list -deps`); a barra do tmux (130-10) precisa das mesmas cores sem puxar o `charmbracelet` para o `pipeline`. **Recomendação:** pacote folha `internal/paleta`, só constantes `string` e sem import, usado por `survey` e `pipeline` (`ARQ-02`, sem ciclo). Alternativa: constantes em `internal/survey` e o `pipeline` importando `survey` (traz o huh para o grafo do `pipeline`).
- **D-12 (cores: protótipo ou design system do forge).** O protótipo usa cores no estilo Dracula (acento roxo `#bd93f9`), mas o design system oficial do forge (`site/src/styles/global.css`, `docs/img/banner.svg`) é outro: fundos `--bg #0d0f14`, `--bg2 #12151d`, `--bg3 #1a1e29`; texto `--fg #e9ecf4`, `--muted #99a2b8`, `--faint #667089`; acento `--accent #4f8ef7` (degradê do logo `#4f8ef7 → #8aa4ff → #3ecf8e`); estados `--ok #3ecf8e`, `--warn #f5b04a`, `--bad #f2677a`. **Recomendação:** manter o layout do protótipo (cartões, etiqueta "recomendado", progresso, resumo em caixa, rodapé) com as cores do DS do forge: acento, borda da opção selecionada, barra cheia do progresso e botão principal em `#4f8ef7`; fundo da selecionada `--bg3 #1a1e29`, das outras `--bg2 #12151d` com borda `--faint #667089`; título `--fg`, ajuda e descrição `--muted`; "recomendado" em `--warn #f5b04a`; ✓ em `--ok`, ! em `--warn`, ✗ em `--bad`; barra do tmux em `#4f8ef7` com texto `#0d0f14`. As cores ficam como tokens com os nomes do DS em `internal/paleta` (fonte única); trocar de paleta é mudar só esse arquivo e regenerar os goldens com cor; os goldens sem cor não dependem dessa escolha. As cores hex citadas no Objetivo são as do protótipo e valem só se o dono escolher o protótipo.
- **D-4 (cores em terminal sem truecolor).** **Recomendação:** cores hex do protótipo, que o lipgloss degrada para 256/16 cores; com `NO_COLOR` ou sem TTY, sem cor nenhuma.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Tema do huh | `rg 'WithTheme\|huh.Theme\|lipgloss' internal cmd` | nenhum uso; tema padrão do huh | **criar** | `Tema()` em `internal/survey/tema.go` |
| Keymap | `internal/survey/select.go:22` (`menuKeyMap`) | `NewDefaultKeyMap` com Esc; ajuda em inglês | **estender** | vira `Teclas()` com textos pt-BR, usado por todos os formulários |
| Seletor | `internal/survey/select.go:30` (`SelectOne`), `Option{Label,Value}` | `huh.NewSelect` de uma linha | **estender** | `Option` ganha `Descricao`/`Recomendado`; `SelectOne` desenha com `Escolha` |
| Cor e TTY | `internal/survey/survey.go:100-150` (`Tela`, `telaAtual`, `Logo`) | `NO_COLOR` e TTY já lidos para a logo | **reusar** | mesma `Tela` decide o fallback sem cor |
| Resumo antes de gravar | `internal/survey/survey.go:237` (`Resumo.Texto`) | texto corrido | **estender** | vira `CaixaResumo` |
| Componente bubbletea próprio | `internal/survey/queue_drilldown.go` | só formulários huh | **criar** | `Escolha` (D-1) |
| Golden de tela | `internal/scaffold/golden_test.go:14`, `cmd/forge-sdd/sem_modulo_test.go:26` | padrão `-update` | **reusar** | mesmo padrão em `internal/survey` |

## Dependências novas

`Nenhuma` (`SEG-07`): `lipgloss v0.9.1`, `bubbletea v0.25.0` e `bubbles` já estão no `go.sum`; passam de indiretas a diretas no `go.mod`, mesma versão.

## Rules e IDs da Constituição Aplicáveis

`ARQ-02`, `ARQ-11`, `DUP-01`, `COD-04`, `COD-05`, `TST-02`, `TST-03`, `TST-04`.

Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# tema numa fonte única; nenhuma cor literal fora da paleta
go test ./internal/survey -run '^(TestTemaUsaOsTokensDaPaleta|TestCorSoNaPaleta|TestTodoFormularioUsaTemaETeclas)$' -count=1
# seletor em cartões: marcador, etiqueta "recomendado", descrição recuada; progresso; caixa; checagem; rodapé
go test ./internal/survey -run '^(TestEscolhaDesenhaCartaoMarcadorEtiquetaDescricao|TestEscolhaRecomendadaJaMarcada|TestProgressoPassoNDeM|TestCaixaResumoDuasColunas|TestLinhaChecagemSimbolos|TestRodapeBotoesETeclas)$' -count=1
# teclas em pt-BR em todos os formulários
go test ./internal/survey -run '^(TestTeclasEmPortugues|TestAjudaSemIngles)$' -count=1
# goldens em 100 colunas, sem cor e com cor, de cada página do assistente do init
go test ./internal/survey -run '^TestGoldenAssistente(SemCor|ComCor)$' -count=1
# fallback: NO_COLOR e sem TTY não emitem ANSI
go test ./internal/survey -run '^(TestSemCorComNoColor|TestSemCorSemTTY)$' -count=1
# init não interativo intacto (130-02)
go test ./cmd/forge-sdd -run '^(TestInitYesSemPerguntas|TestInitResumoAntesDeGravar|TestInitCancelarNoResumoNaoGrava)$' -count=1
# negativo: com NO_COLOR nenhuma tela tem sequência de escape
go test ./internal/survey -list '^TestSemCorComNoColor$' | grep -x TestSemCorComNoColor >/dev/null
# negativo: ajuda de teclas não contém "next", "up", "down", "filter", "toggle", "submit", "back"
go test ./internal/survey -list '^TestAjudaSemIngles$' | grep -x TestAjudaSemIngles >/dev/null
go vet ./... && go test ./... -count=1
```

**Testes negativos obrigatórios (`TST-03`):** `TestSemCorComNoColor` falha se qualquer golden sem cor contiver `\x1b[`; `TestAjudaSemIngles` falha se a ajuda de qualquer formulário de `internal/survey` tiver texto em inglês; `TestCorSoNaPaleta` falha se aparecer cor literal (`#xxxxxx` ou `lipgloss.Color(`) em `internal/survey` ou `internal/pipeline` fora de `internal/paleta` (arquivos `_test.go` e `testdata/` à parte).

**Goldens:** `internal/survey/testdata/assistente-<pagina>-{sem-cor,com-cor}.golden`, largura fixa 100, perfil de cor forçado no teste (ASCII e TrueColor); `go test ./internal/survey -update` regenera. A revisão do PR compara os goldens com o protótipo.

**Prova no sandbox (RN-9):** `scripts/forge-dev.sh`; `scripts/sandbox-instalacao.sh um-projeto`; na pasta impressa, dentro do tmux, `forge-dev init .` e, em cada página, `tmux capture-pane -p` (sem cor) e `tmux capture-pane -p -e` (com cor) salvos em `$TMPDIR/forge-sandbox/capturas/130-08-<pagina>.txt`; repetir com `NO_COLOR=1`. As capturas vão no corpo do PR (em bloco de texto) para o dono comparar com o protótipo. `scripts/sandbox-instalacao.sh todos --sem-interacao` segue verde.

## Fica para depois

Menu principal (130-09); esteira e painéis (130-10); huh v1 e modo acessível (128-09, 128-10).
