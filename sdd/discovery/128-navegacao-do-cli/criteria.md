# Critérios: 128 Navegação do CLI

## Modelo do módulo
**Enxuto** (`ARQ-11`): estende dois donos que já existem (`concepts.md`, linhas "Menu do `forge`" e "Fila com Drill-Down"). `internal/survey` é o único pacote que importa `charmbracelet` e passa a ter o contrato de teclas, o detector de modo de interação, o motor de navegação (pilha com trilha e cursor) e os dois modelos bubbletea (fila e painel vivo). `cmd/forge-sdd` declara a árvore do menu como dados e só liga cada folha ao `RunE` do subcomando (`ARQ-01`, ADR-0005 D-7). O render do painel continua em `internal/pipeline` (`FormatRichDashboard`) e entra no `survey` como função, sem import novo (`ARQ-02`). Nenhum pacote novo, nenhum subcomando de topo novo (`ARQ-06`).

## Decisões do projeto aplicadas
- **ADR-0005 (aprovada):** o menu é a porta de entrada e executa o `RunE` (D-7); sem TTY imprime a ajuda curta e sai com 0. Esta iniciativa mantém as duas coisas.
- **ADR-0011 (aceita):** fila com duas abas e detalhe da task em `internal/survey`; "TUI completa própria" foi recusada. Aqui as duas telas viram modelos bubbletea, sem TUI própria para o resto.
- **ADR-0013 (aprovada):** ligar o modo avançado exige confirmar ambiente isolado. A confirmação continua; muda só o lugar (D2).
- **ADR-0026 (aprovada):** tmux é opção; nada desta iniciativa o exige.
- **ADR-0010:** o nome na ajuda é `forge`.
- **ADR-0034 (aceita com o merge da 126):** o `up` vai abrir orquestrador e condutor; a árvore trata "Iniciar esteira" como folha, sem depender de quantas janelas abrem.
- **fix-97-02 (`feat-97-04` a `feat-97-08`):** "Abrir com o salvo", worktrees uma vez, tmux silencioso e "Limpar worktrees ociosos". Pré-requisito; não é reimplementado.
- **D2 e D3 de `sdd/spec/decisions.md`:** cobra v1.9.1 mantido; huh sobe de v0.3 para v1.0.1 com a ADR proposta (`adr-rascunho-navegacao-do-cli.md`, `FLX-05`, `SEG-07`).
- **IDs:** `ARQ-01`, `ARQ-02`, `ARQ-04` (bibliotecas Go puras, sem CGO, sem programa externo em runtime), `ARQ-06` (contrato de códigos de saída e flags na ajuda), `DUP-01`, `DUP-03`, `DUP-04` (rótulos e grupos com definição única), `COD-04`, `COD-05`, `SEG-07`, `SEG-08`, `TST-01` a `TST-05`, `FLX-05`.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Seletor, confirmação e pausa | `internal/survey/select.go:30-72` | `SelectOne`, `ConfirmYesNo`, `Pause` com `menuKeyMap` | **estender** | recebem o construtor único de formulário e o detector de modo |
| Mapa de teclas | `internal/survey/select.go:22-26` | `menuKeyMap`: Esc e Ctrl+C = voltar | **estender** | Ctrl+C passa a sair (D3); rodapé com as teclas |
| Formulários do `init`, `update`, upgrade, multisseleção | `internal/survey/survey.go:12-253` | 5 `huh.NewForm` sem o mapa de teclas | **estender** | passam pelo construtor único; `init` vira páginas com plano |
| Gesto ← → | `internal/survey/gesture.go:17-78`, `cmd/forge-sdd/menu.go:381-409` | `SelectGesture` e `applyAutonomyGesture` (iniciativa 88) | **reusar** a regra, **remover** o gesto | `applyAutonomyGesture` vira ação do item visível (D2); `gestureModel` sai (`COD-04`) |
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
| Skills e conceitos | `sdd/spec/concepts.md:26,37`, `.agents/skills/novo-subcomando-cli-sdd` | donos do menu e da fila; skill de subcomando | **reusar** | nenhum dono novo; flags novas seguem a skill |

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

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-06`, `ARQ-11` |
| `sdd-reuso-e-duplicacao` | `DUP-01`, `DUP-02`, `DUP-03`, `DUP-04` |
| `sdd-seguranca` | `SEG-07`, `SEG-08` |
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
Container(config, "internal/config", "Go", "forge.json")
Rel(cmd, survey, "abre telas e prompts")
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

# 128-07 modo avançado visível em Configurar, com a confirmação da ADR-0013
go test ./cmd/forge-sdd -run '^TestModoAvancadoPelaConfiguracaoPedeConfirmacao$' -count=1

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

# 128-14 código substituído saiu
! grep -rq 'gestureModel' internal/survey || exit 1
! grep -q '1049h' internal/pipeline/status_live.go cmd/forge-sdd/queue.go || exit 1

# negativo: prompt com --non-interactive não abre; comando visível sem grupo reprova; gesto ← → no menu principal não liga nada; init sem confirmar não grava
go test ./internal/survey -list '^TestPromptNaoAbreComNonInteractive$' | grep -x TestPromptNaoAbreComNonInteractive >/dev/null
go test ./internal/survey -run '^TestPromptNaoAbreComNonInteractive$' -count=1
go test ./cmd/forge-sdd -list '^TestTodoComandoVisivelTemGrupo$' | grep -x TestTodoComandoVisivelTemGrupo >/dev/null
go test ./cmd/forge-sdd -run '^TestTodoComandoVisivelTemGrupo$' -count=1
go test ./cmd/forge-sdd -list '^TestMenuPrincipalIgnoraGesto$' | grep -x TestMenuPrincipalIgnoraGesto >/dev/null
go test ./cmd/forge-sdd -run '^TestMenuPrincipalIgnoraGesto$' -count=1
go test ./cmd/forge-sdd -list '^TestInitInterativoNaoGravaSemConfirmar$' | grep -x TestInitInterativoNaoGravaSemConfirmar >/dev/null
go test ./cmd/forge-sdd -run '^TestInitInterativoNaoGravaSemConfirmar$' -count=1

# todos
go vet ./... && go test ./... -count=1
```

- **O que cada teste negativo prova (`TST-03`):** `TestPromptNaoAbreComNonInteractive` usa um formulário falso que reprova se `Run` for chamado; `TestTodoComandoVisivelTemGrupo` percorre `rootCmd.Commands()` e falha em comando visível sem `GroupID`; `TestMenuPrincipalIgnoraGesto` envia → sobre "Iniciar esteira" e confere que `forge.json` não mudou; `TestInitInterativoNaoGravaSemConfirmar` responde "Não" ao plano e confere `t.TempDir()` vazio (`TST-04`).
- **Peso do binário:** 20.533.000 bytes = 17.855.202 (5.3.1-beta, darwin/arm64, medido em 30/11/2026) + 15%. Em outra plataforma, o Builder mede a base antes do `go get` e aplica os mesmos 15%.
- **Prova manual (dono):** `forge` num projeto instalado mostra o próximo passo no topo; Esc sobe um nível em qualquer tela e Ctrl+C sai; a fila troca de aba com ← → e volta à mesma linha; `FORGE_ACESSIVEL=1 forge` pergunta linha a linha; `CI=true forge init` falha com código 3 e cita `--yes`.
