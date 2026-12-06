# Critérios: 128 Navegação do CLI

## Modelo do módulo
**Enxuto** (`ARQ-11`): estende dois donos que já existem (`concepts.md`, linhas "Menu do `forge`" e "Fila com Drill-Down"). `internal/survey` é o único pacote que importa `charmbracelet` e passa a ter o contrato de teclas, o detector de modo de interação, o motor de navegação (pilha com trilha e cursor) e os dois modelos bubbletea (fila e painel vivo). `cmd/forge-sdd` declara a árvore do menu como dados e só liga cada folha ao `RunE` do subcomando (`ARQ-01`, ADR-0005 D-7). O render do painel continua em `internal/pipeline` (`FormatRichDashboard`) e entra no `survey` como função, sem import novo (`ARQ-02`). Ondas 1 a 4: nenhum pacote novo. Onda 5: **um pacote novo, `internal/catalogo`**, porque "catálogo de harness" é conceito novo e precisa de casa única (`DUP-01`): guarda o `embed.FS` do arsenal e o `catalogo.json`, e responde opções, documentos e conectores; `internal/survey` (lista) e `internal/scaffold` (instalação) só o consultam, e ele não importa ninguém (`ARQ-02`). Nenhum subcomando de topo novo (`ARQ-06`): a listagem é a flag `forge init --listar-opcoes`.

## Decisões do projeto aplicadas
- **ADR-0005 (aprovada):** o menu é a porta de entrada e executa o `RunE` (D-7); sem TTY imprime a ajuda curta e sai com 0. Esta iniciativa mantém as duas coisas.
- **ADR-0011 (aceita):** fila com duas abas e detalhe da task em `internal/survey`; "TUI completa própria" foi recusada. Aqui as duas telas viram modelos bubbletea, sem TUI própria para o resto.
- **ADR-0013 (aprovada):** ligar o modo avançado exige confirmar ambiente isolado. A confirmação continua nos dois caminhos: o gesto → do menu principal (mantido e agora escrito no rodapé) e o item de Configurar (D2, decidida pelo dono em 01/12/2026).
- **ADR-0026 (aprovada):** tmux é opção; nada desta iniciativa o exige.
- **ADR-0010:** o nome na ajuda é `forge`.
- **ADR-0034 (aceita com o merge da 126):** o `up` vai abrir orquestrador e condutor; a árvore trata "Iniciar esteira" como folha, sem depender de quantas janelas abrem.
- **fix-97-02 (`feat-97-04` a `feat-97-08`):** "Abrir com o salvo", worktrees uma vez, tmux silencioso e "Limpar worktrees ociosos". Já na `main` (5.3.2-beta); não é reimplementado.
- **ADR-0036 (gh no lugar do MCP do git):** ocupa o número 0036; a ADR desta iniciativa é a 0039 (a 0037 e a 0038 também já foram usadas).
- **ADR-0018 e `ARQ-03`/`ARQ-05`:** o catálogo entra por `embed.FS`; `--dry-run` e `--listar-opcoes` não gravam nada.
- **D2 e D3 de `sdd/spec/decisions.md`:** cobra v1.9.1 mantido; huh sobe de v0.3 para v1.0.1 com a ADR proposta (`adr-rascunho-navegacao-do-cli.md`, `FLX-05`, `SEG-07`).
- **IDs:** `ARQ-01`, `ARQ-02`, `ARQ-03` (catálogo em `embed.FS`), `ARQ-04` (bibliotecas Go puras, sem CGO, sem programa externo em runtime), `ARQ-06` (contrato de códigos de saída e flags na ajuda), `DUP-01`, `DUP-03`, `DUP-04` (rótulos e grupos com definição única), `ARQ-05`, `ARQ-10`, `COD-04`, `COD-05`, `SEG-05`, `SEG-07`, `SEG-08`, `TST-01` a `TST-05`, `FLX-05`.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Seletor, confirmação e pausa | `internal/survey/select.go:30-72` | `SelectOne`, `ConfirmYesNo`, `Pause` com `menuKeyMap` | **estender** | recebem o construtor único de formulário e o detector de modo |
| Mapa de teclas | `internal/survey/select.go:22-26` | `menuKeyMap`: Esc e Ctrl+C = voltar | **estender** | Ctrl+C passa a sair (D3); rodapé com as teclas |
| Formulários do `init`, `update`, upgrade, multisseleção | `internal/survey/survey.go:12-253` | 5 `huh.NewForm` sem o mapa de teclas | **estender** | passam pelo construtor único; `init` vira páginas com plano |
| Gesto ← → | `internal/survey/gesture.go:17-78`, `cmd/forge-sdd/menu.go:381-409` | `SelectGesture` e `applyAutonomyGesture` (iniciativa 88) | **reusar** | o gesto fica (D2); vira atalho declarado da tela raiz com rótulo no rodapé; o item de Configurar chama o mesmo `applyAutonomyGesture` (`DUP-01`) |
| Interface de prompt dos testes | `cmd/forge-sdd/menu.go:29-35` | `prompter` com fake nos testes | **estender** | ganha a pilha de navegação; fakes continuam valendo |
| Detecção de TTY | `cmd/forge-sdd/menu.go:51-53` | `isInteractive` (variável injetável) | **estender** | vira `survey.ModoInteracao` (TTY, `--non-interactive`, `CI`, acessível) |
| Opções e ações do menu | `cmd/forge-sdd/menu.go:161-232`, `258-288`, `458-506`, `609-650` | literais e `switch` em 4 menus | **estender** | viram uma árvore de dados (`menuTree`) com folhas que chamam `runSubcommand` |
| Execução das ações | `cmd/forge-sdd/menu.go:68-88` | `runSubcommand` (mesmo `RunE`, sem subprocesso) | **reusar** | RN-7 |
| Chaves liga e desliga | `cmd/forge-sdd/menu.go:557-592` | `settingKeys`, casa única (`DUP-01`) | **reusar** | entram como seção de "Configurar" |
| Ajuda curta sem TTY | `cmd/forge-sdd/menu.go:117-125` | `shortHelp` com texto fixo | **estender** | gerada dos grupos (`DUP-04`) |
| Grupos na ajuda do cobra | `spf13/cobra` v1.9.1 (`Command.AddGroup`, `GroupID`, `SetHelpTemplate`) | disponível, não usado | **reusar** | sem dependência nova |
| `--json` | `gate.go:101`, `ps.go:55`, `archive.go:105`, `bus.go:248`, `queue.go:501/517`, `doctor.go:457` (só `--harness`) | padrão `Bool("json")` | **estender** a `status` e ao `doctor` sem `--harness` | `CLI-07` |
| Código de saída | `cmd/forge-sdd/main.go:532-547` (`exitCoder`) | 1 por padrão; `exitCoder` já existe | **reusar** | erros novos implementam `ExitCode()` |
| Fila com drill-down | `internal/survey/queue_drilldown.go:240-322`, `task_detail.go:214-228`, laço em `cmd/forge-sdd/queue.go:310-350` | abas por item "⇄ Trocar Aba"; seleção perdida | **estender** | modelo bubbletea em `survey`; laço sai do `cmd` (`ARQ-01`) |
| Painel vivo | `internal/pipeline/status_live.go:388-440` | laço ANSI, só Ctrl+C | **estender** | render fica; o laço vira modelo bubbletea em `survey` |
| Fluxo "Iniciar esteira" | `sdd/discovery/97-finalizar-implementacoes-pendentes/features/feat-97-05-prompt-unico-e-atalho-do-menu.md` | "Abrir com o salvo", worktrees uma vez | **reusar** | pré-requisito, fora do escopo |
| Skills e conceitos | `sdd/spec/concepts.md:26,37`, `.agents/skills/novo-subcomando-cli-sdd` | donos do menu e da fila; skill de subcomando | **reusar** | ondas 1 a 4 sem dono novo; flags novas seguem a skill |
| Escolha de stack e banco | `internal/survey/survey.go:31-50`, `internal/config/config.go:44,164-165,196-200`, `cmd/forge-sdd/main.go:510-511` | listas fixas (Go, Node.js, Python, Rust, Outro; PostgreSQL, SQLite, MongoDB, Nenhum) e flags `--stack`/`--db` sem validação | **estender** | listas passam a vir do catálogo, com "Outro"; valores antigos fora do catálogo viram `outro:<nome>` (RN-9) |
| Templates embutidos | `internal/scaffold/scaffold.go:21-22` (`templatesFS`), `internal/scaffold/templates/` | harness SDD do forge renderizado com `text/template` | **reusar** a instalação, **não misturar** o conteúdo | o arsenal vai num `embed.FS` próprio, copiado sem render; `templates/` continua só com o harness do forge |
| Rules de stack no arsenal | `/Users/nathanamorim/git/arsenal-ia` (`ccdfc92`): `stacks/`, `padroes-arquiteturais/`, `plataformas/`, `principios/` | 7 stacks, 4 padrões, 6 princípios, 4 plataformas com frontmatter e `index.json` | **reusar** (cópia sincronizada, sem edição) | fonte única fora do forge; o sincronizador e o teste de hash impedem divergência (`DUP-01`) |
| `stack.md` do projeto | `internal/scaffold/templates/sdd/spec/stack.md.tmpl` | stack, versões e ferramentas | **estender** | ganha "Escolhas" e "Camada de dados" (RN-10) |
| Referência `/constitution` | `internal/scaffold/templates/.agents/skills/sdd-concepcao/references/constitution.md.tmpl` e a cópia local | scan da stack, sem lista de opções | **estender** | lista as opções por `forge init --listar-opcoes --json` e oferece "Outro" |

## Dependências novas
Nenhuma família nova. Muda a versão de uma dependência direta e promove uma indireta (`SEG-07`, Regra 5):

| Módulo | Hoje | Proposta | Motivo | Conferência |
|---|---|---|---|---|
| `github.com/charmbracelet/huh` | v0.3.0 | v1.0.1 | API v1; `WithInput`/`WithOutput`/`RunWithContext` para teste sem TTY; `WithAccessible` | proxy Go, `go.mod` da v1.0.1 pede `go 1.23.0`; context7 **a confirmar** antes do `go get` |
| `github.com/charmbracelet/bubbletea` | v0.25.0 (indireta, mas importada em `gesture.go:6`) | v1.3.x direta (a que a huh v1.0.1 resolver; mínimo v1.3.6) | modelos da fila e do painel | idem |
| `github.com/charmbracelet/bubbles`, `lipgloss` | v0.17.2-pré, v0.9.1 | as resolvidas pela huh v1.0.1 (bubbles v0.21.1-pré, lipgloss v1.1.0) | arrastadas | idem |
| `go` do `go.mod` | 1.22 | 1.23 (ou o que o `go get` exigir) | requisito da huh v1.0.1 | CI usa `go-version-file: go.mod` |
| `github.com/spf13/cobra` | v1.9.1 | v1.9.1 | grupos e templates já existem | sem mudança |

Licença MIT em toda a família; sem script de instalação; sem telemetria (`governanca/criterios-avaliacao-lib` do arsenal).

**Onda 5:** nenhum módulo Go novo; `internal/catalogo` também é o dono da origem do catálogo (embutido, referência externa, acesso e leitura do `index.json`), sem pacote paralelo (`DUP-01`). Entra conteúdo de terceiro no binário: cerca de 137 KB de markdown do arsenal (commit `ccdfc92`, teto de 256 KB). O arsenal não tem arquivo de licença; embutir num binário MIT exige a decisão D6 antes da 128-15. Sem segredo: o arsenal já reprova segredo aparente no próprio lint (`DOC09`), e o sincronizador recusa arquivo fora da lista fechada (`SEG-05`).

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-02`, `ARQ-03`, `ARQ-04`, `ARQ-05`, `ARQ-06`, `ARQ-10`, `ARQ-11` |
| `sdd-reuso-e-duplicacao` | `DUP-01`, `DUP-02`, `DUP-03`, `DUP-04` |
| `sdd-seguranca` | `SEG-05`, `SEG-07`, `SEG-08` |
| `sdd-codigo-e-testes` | `COD-02`, `COD-04`, `COD-05`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `TST-05` |
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-05`, `GOV-01` |

## Diagramas
### Contexto
```mermaid
C4Context
Person(dono, "Pessoa do projeto", "navega pelo menu ou digita comandos")
System_Ext(agente, "Agente ou script", "chama forge com --json e --non-interactive")
System(forge, "forge", "CLI Go: menu, ajuda, fila, painel vivo")
System_Ext(term, "Terminal", "TTY, Windows Terminal, WSL, leitor de tela")
Rel(dono, term, "teclas")
Rel(term, forge, "entrada e saída")
Rel(agente, forge, "flags, JSON, códigos de saída")
```

### Contêineres
```mermaid
C4Container
Container(cmd, "cmd/forge-sdd", "Go + cobra", "árvore do menu (dados), grupos da ajuda, flags --json e --non-interactive")
Container(survey, "internal/survey", "Go + huh v1 + bubbletea v1", "teclas, modo de interação, navegador com pilha, fila e painel vivo")
Container(pipeline, "internal/pipeline", "Go", "FormatRichDashboard, Preflight")
Container(queue, "internal/queue", "Go", "queue.json")
Container(config, "internal/config", "Go", "forge.json e .sddrc (stack, banco, backend, frontend, arquitetura)")
Container(catalogo, "internal/catalogo", "Go + embed.FS + git (subprocesso)", "origem (embutido ou referência), index.json, catalogo.json, opções, documentos e conectores")
Container(scaffold, "internal/scaffold", "Go + embed.FS", "templates do harness e instalação em .agents/arsenal/")
Rel(cmd, survey, "abre telas e prompts")
Rel(survey, catalogo, "lista opções e conector")
Rel(scaffold, catalogo, "pede os documentos da escolha")
Rel(cmd, pipeline, "passa o render do painel como função")
Rel(survey, queue, "lê a fila")
Rel(cmd, config, "lê e grava escolhas")
```

### Sequência da navegação proposta
```mermaid
sequenceDiagram
    actor P as Pessoa
    participant M as Menu (cmd, menuTree)
    participant N as survey.Navegador
    participant S as runSubcommand (RunE)
    participant F as survey.Fila (bubbletea)
    P->>M: forge
    M->>N: ModoInteracao()
    alt sem TTY, --non-interactive ou CI
        N-->>M: não interativo
        M-->>P: ajuda curta, código 0
    else interativo
        M->>N: Abrir(raiz, próximo passo no topo)
        P->>N: ↓ Acompanhar, Enter
        N->>N: empilha tela e cursor (trilha "Forge > Acompanhar")
        P->>N: Enter em "Fila de tasks"
        N->>F: abre a fila
        P->>F: → troca de aba, Enter numa task
        F-->>P: detalhe da task
        P->>F: Esc
        F-->>P: lista na mesma aba e linha
        P->>F: Esc
        F->>N: desempilha
        N-->>P: "Acompanhar" com o cursor em "Fila de tasks"
        P->>N: Enter em "Painel vivo"
        N->>S: status --live (mesmo RunE)
        S-->>P: painel; q volta
        P->>N: Ctrl+C
        N-->>P: sai, código 130
    end
```

### Estados de uma tela
```mermaid
stateDiagram-v2
    [*] --> Aberta
    Aberta --> Aberta: ↑ ↓ (cursor)
    Aberta --> Filha: Enter em submenu (empilha cursor)
    Filha --> Aberta: Esc (restaura cursor)
    Aberta --> Acao: Enter em folha
    Acao --> Aberta: fim da ação + Enter
    Aberta --> [*]: Esc na raiz (código 0)
    Aberta --> [*]: Ctrl+C em qualquer nível (código 130)
```

## Critérios de Aceitação Executáveis
```bash
set -euo pipefail

# 128-01 teclas: Esc volta, Ctrl+C sai; todo formulário nasce no construtor único; rodapé de teclas
go test ./internal/survey -run '^(TestTeclasEscVoltaCtrlCSai|TestRodapeDeTeclasEmTodaTela)$' -count=1
go test ./internal/survey -run '^TestHuhNewFormSoNoConstrutor$' -count=1

# 128-02 modo não interativo: flag global, FORGE_NON_INTERACTIVE e CI; resposta necessária sai com código 3
go test ./internal/survey -run '^(TestModoNaoInterativoPorFlagEnvECI|TestPromptSemTTYDevolveRespostaNecessaria)$' -count=1
go test ./cmd/forge-sdd -run '^TestCodigoDeSaidaRespostaNecessaria$' -count=1

# 128-03 ajuda agrupada, em pt-BR, com códigos de saída e sem comando depreciado
go test ./cmd/forge-sdd -run '^(TestAjudaRaizAgrupada|TestAjudaRaizEmPortugues|TestAjudaListaCodigosDeSaida|TestComandoDepreciadoForaDaAjuda)$' -count=1

# 128-04 saída para máquina
go test ./cmd/forge-sdd -run '^(TestStatusJSONValido|TestDoctorJSONSemHarness)$' -count=1

# 128-05 árvore do menu como dados; voltar restaura o cursor; trilha no título
go test ./cmd/forge-sdd -run '^TestMenuArvoreSemItemOrfao$' -count=1
go test ./internal/survey -run '^(TestNavegadorVoltarRestauraCursor|TestNavegadorTrilhaNoTitulo)$' -count=1

# 128-06 menu por intenção: uma entrada de configuração, próximo passo no topo, fila abre o drill-down, pausa de uma tecla
go test ./cmd/forge-sdd -run '^(TestMenuPrincipalUmaEntradaDeConfiguracao|TestMenuProximoPassoPorEstado|TestMenuFilaAbreDrilldown|TestPauseUmaTecla)$' -count=1

# 128-07 o gesto fica e aparece: ← → no menu principal ligam e desligam o modo avançado, o rodapé mostra o atalho e o estado; item também em Configurar; ADR-0013 nos dois caminhos
go test ./cmd/forge-sdd -run '^(TestGestoNoMenuPrincipalLigaEDesliga|TestRodapeDoMenuMostraAtalhoDoModoAvancado|TestModoAvancadoPelaConfiguracaoPedeConfirmacao)$' -count=1

# 128-08 ajuda navegável no menu
go test ./cmd/forge-sdd -run '^TestMenuAjudaMostraHelpDoComando$' -count=1

# 128-09 huh v1.0.1 e bubbletea v1 direta; compila nos 6 alvos; formulário real testado sem TTY; peso do binário
grep -Eq '^[[:space:]]+github.com/charmbracelet/huh v1\.0\.1$' go.mod
grep -Eq '^[[:space:]]+github.com/charmbracelet/bubbletea v1\.[0-9]+\.[0-9]+$' go.mod
for alvo in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do GOOS="${alvo%/*}" GOARCH="${alvo#*/}" CGO_ENABLED=0 go build -o /dev/null ./cmd/forge-sdd; done
go test ./internal/survey -run '^TestFormularioComEntradaSimulada$' -count=1
go build -o "${TMPDIR:-/tmp}/forge-128" ./cmd/forge-sdd && test "$(wc -c < "${TMPDIR:-/tmp}/forge-128")" -le 20533000

# 128-10 modo acessível e NO_COLOR
go test ./internal/survey -run '^(TestModoAcessivelPorEnvEFlag|TestNoColorSemSequenciaDeCor)$' -count=1

# 128-11 init interativo em páginas mostra o plano antes de gravar
go test ./cmd/forge-sdd -run '^TestInitInterativoMostraPlanoAntesDeGravar$' -count=1

# 128-12 fila em bubbletea: ← → trocam de aba; Esc no detalhe volta à mesma linha; laço fora do cmd
go test ./internal/survey -run '^(TestFilaSetasTrocamAba|TestFilaVoltarDoDetalheMantemLinha)$' -count=1
! grep -q '__tab_completed__' internal/survey/queue_drilldown.go || exit 1

# 128-13 painel vivo com teclas
go test ./internal/survey -run '^(TestPainelVivoTeclaQSai|TestPainelVivoTeclaFAbreFila)$' -count=1
go test ./internal/pipeline -run '^TestRunLiveDashboard_Once$' -count=1

# 128-14 código substituído saiu (o gesto do menu principal fica, D2)
! grep -q '1049h' internal/pipeline/status_live.go cmd/forge-sdd/queue.go || exit 1
grep -q 'GestureRight' cmd/forge-sdd/menu.go

# 128-15 sincronizador do arsenal: lista fechada, origem com commit e sha256
go test ./scripts -run '^(TestSincronizarArsenalCopiaListaEGravaOrigem|TestSincronizarArsenalRecusaArquivoForaDaLista)$' -count=1
grep -q '"commit"' internal/catalogo/arsenal/ORIGEM.json
test "$(du -sk internal/catalogo/arsenal | cut -f1)" -le 256

# 128-16 catálogo: documentos existem no embed, hash confere com a origem, lib sugerida citada no arsenal, camada de dados sempre fundamento
go test ./internal/catalogo -run '^(TestCatalogoDocsExistemNoEmbed|TestCatalogoConfereHashDaOrigem|TestCatalogoLibSugeridaCitadaNoArsenal|TestCatalogoBancoInstalaCamadaDeDados)$' -count=1
grep -q 'internal/catalogo' sdd/spec/concepts.md

# 128-20 origem externa: contrato do index.json, acesso, clone raso só quando a pessoa informa a origem, sem credencial
go test ./internal/catalogo -run '^(TestOrigemLeIndexJSON|TestOrigemSemIndiceVaiParaEmbutido|TestOrigemSemAcessoNaoFalha|TestOrigemRecusaCaminhoPerigoso|TestOrigemNaoVazaCredencial)$' -count=1

# 128-21 pergunta da origem no init e no update, flags, endereço privado fora do git, doctor com origem e commit
go test ./cmd/forge-sdd ./internal/survey ./internal/doctor -run '^(TestInitPerguntaOrigemAntesDaStack|TestInitSemReferenciaNaoUsaRede|TestEnderecoPrivadoFicaForaDoGit|TestUpdateTrocaCommitSoComConfirmacao|TestDoctorMostraOrigemDoCatalogo)$' -count=1

# 128-17 escolha guiada no init interativo: só o catálogo, "Outro" pede nome, banco mostra conector da stack
go test ./internal/survey -run '^(TestEscolhaGuiadaListaSoOCatalogo|TestEscolhaOutroPedeNome|TestBancoMostraConectorDaStack)$' -count=1

# 128-18 instalação dos documentos escolhidos; dry-run só lista; update reinstala com backup; stack.md com a camada de dados
go test ./internal/scaffold -run '^(TestInitInstalaArsenalDaEscolha|TestDryRunListaArsenalSemGravar|TestUpdateReinstalaArsenalComBackup|TestArquivoEditadoDoArsenalFicaEGeraNovoMd|TestStackMdRegistraCamadaDeDados)$' -count=1

# 128-19 flags pelo catálogo, --listar-opcoes e /constitution
go test ./cmd/forge-sdd -run '^(TestInitListarOpcoesJSON|TestInitListarOpcoesNaoGrava|TestFlagForaDoCatalogoViraOutroComAviso)$' -count=1
grep -q -- '--listar-opcoes' internal/scaffold/templates/.agents/skills/sdd-concepcao/references/constitution.md.tmpl
grep -q -- '--listar-opcoes' .agents/skills/sdd-concepcao/references/constitution.md

# negativo: prompt com --non-interactive não abre; comando visível sem grupo reprova; atalho sem rótulo reprova; gesto → sem confirmação não grava; init sem confirmar não grava; opção sem harness não aparece (só via "Outro"); "Outro" sem nome reprova
go test ./internal/survey -list '^TestPromptNaoAbreComNonInteractive$' | grep -x TestPromptNaoAbreComNonInteractive >/dev/null
go test ./internal/survey -run '^TestPromptNaoAbreComNonInteractive$' -count=1
go test ./cmd/forge-sdd -list '^TestTodoComandoVisivelTemGrupo$' | grep -x TestTodoComandoVisivelTemGrupo >/dev/null
go test ./cmd/forge-sdd -run '^TestTodoComandoVisivelTemGrupo$' -count=1
go test ./internal/survey -list '^TestAtalhoSemRotuloReprova$' | grep -x TestAtalhoSemRotuloReprova >/dev/null
go test ./internal/survey -run '^TestAtalhoSemRotuloReprova$' -count=1
go test ./cmd/forge-sdd -list '^TestGestoSemConfirmacaoNaoGrava$' | grep -x TestGestoSemConfirmacaoNaoGrava >/dev/null
go test ./cmd/forge-sdd -run '^TestGestoSemConfirmacaoNaoGrava$' -count=1
go test ./cmd/forge-sdd -list '^TestInitInterativoNaoGravaSemConfirmar$' | grep -x TestInitInterativoNaoGravaSemConfirmar >/dev/null
go test ./cmd/forge-sdd -run '^TestInitInterativoNaoGravaSemConfirmar$' -count=1
go test ./internal/catalogo -list '^TestOpcaoSemHarnessNaoAparece$' | grep -x TestOpcaoSemHarnessNaoAparece >/dev/null
go test ./internal/catalogo -run '^TestOpcaoSemHarnessNaoAparece$' -count=1
go test ./internal/survey -list '^TestEscolhaOutroSemNomeReprova$' | grep -x TestEscolhaOutroSemNomeReprova >/dev/null
go test ./internal/survey -run '^TestEscolhaOutroSemNomeReprova$' -count=1

# todos
go vet ./... && go test ./... -count=1
```

- **O que cada teste negativo prova (`TST-03`):** `TestPromptNaoAbreComNonInteractive` usa um formulário falso que reprova se `Run` for chamado; `TestTodoComandoVisivelTemGrupo` percorre `rootCmd.Commands()` e falha em comando visível sem `GroupID`; `TestAtalhoSemRotuloReprova` declara na árvore um atalho sem rótulo e confere que o navegador recusa a tela; `TestGestoSemConfirmacaoNaoGrava` envia → no menu principal, responde "Não" à confirmação da ADR-0013 e confere que `forge.json` não mudou; `TestOpcaoSemHarnessNaoAparece` monta um catálogo de teste com uma opção cujo documento não está no `embed.FS` (e confere `rust` e `mongo` no catálogo real) e verifica que nenhuma aparece em `Opcoes`, mas `Validar("rust")` devolve `outro:rust`; `TestEscolhaOutroSemNomeReprova` escolhe "Outro" com nome vazio e espera o erro de validação; `TestInitInterativoNaoGravaSemConfirmar` responde "Não" ao plano e confere `t.TempDir()` vazio (`TST-04`).
- **Peso do binário:** 20.533.000 bytes = 17.855.202 (5.3.1-beta, darwin/arm64, medido em 30/11/2026) + 15%. Em outra plataforma, o Builder mede a base antes do `go get` e aplica os mesmos 15%.
- **Prova manual (dono):** `forge` num projeto instalado mostra o próximo passo no topo e o rodapé "→ modo avançado · ← modo normal"; → pede a confirmação e liga; `forge init` num diretório vazio lista só stacks do catálogo mais "Outro", e ao escolher Node.js + PostgreSQL mostra Prisma, Drizzle ou Kysely atrás de repositório; Esc sobe um nível em qualquer tela e Ctrl+C sai; a fila troca de aba com ← → e volta à mesma linha; `FORGE_ACESSIVEL=1 forge` pergunta linha a linha; `CI=true forge init` falha com código 3 e cita `--yes`.
