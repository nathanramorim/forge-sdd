# Critérios: 130 Instalação guiada, organização do projeto e repositórios de referência

## Modelo do módulo
**Enxuto** (`ARQ-11`): um pacote novo, `internal/workspace`, dono de "organização do projeto" (um projeto, monorepo, vários repositórios), porque é conceito novo sem casa (`DUP-01`); linha nova em `sdd/spec/concepts.md` e `modules.md`. O assistente fica em `internal/survey` (único que importa `charmbracelet`); `cmd/forge-sdd` só liga flags (`ARQ-01`). Referências tipadas estendem `internal/catalogo` (dono definido na 128), sem pacote paralelo. Sandbox e `forge-dev` são scripts em `scripts/`, fora do binário.

## Decisões do projeto aplicadas
- **ADR-0025:** escrita só dentro do projeto aberto; `WriteFileSafe`, recusa de link simbólico; o "hub" dela (ancestral com `sdd/.sddrc`) é reaproveitado como a pasta de cima em vários repositórios.
- **ADR-0018:** gravação segura (`checkSafeTarget`, `WriteFileSafe`) nos destinos novos. O resumo antes de gravar vem do `--dry-run` (`ARQ-05`) e da RN-2.
- **ADR-0026:** tmux é opção; só os títulos exibidos mudam, não os nomes de sessão (`forge-discovery` etc. seguem identificadores).
- **ADR-0039 (rascunho da 128), D-8 e D-11:** escolha só com harness e origem do catálogo; esta iniciativa **substitui em parte** as duas (ver ADR-0040 rascunho): a origem vira lista tipada e, com a D1, banco, arquitetura, backend e frontend saem do `init` interativo.
- **128 (mesclada em 06/12/2026):** tasks 128-11, 128-17, 128-20 e 128-21 passam a esta iniciativa (ver `discovery.md`).
- **ADR nova (rascunho nesta pasta, número na Aprovação):** organização do projeto e referências tipadas.
- **IDs:** `ARQ-01`, `ARQ-02`, `ARQ-05`, `ARQ-06`, `ARQ-10`, `ARQ-11`, `DUP-01`, `DUP-02`, `SEG-01` a `SEG-05`, `SEG-08`, `FLX-05`, `FLX-08`, `COD-03`, `COD-05`, `TST-01` a `TST-05`.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Formulário do `init` | `internal/survey/survey.go` | `Run`: um `huh.NewGroup` com 7 campos | **estender** | vira grupos (páginas); mesmos campos de `config.Config` |
| Flags do `init` | `cmd/forge-sdd/main.go:517-528` | `--yes`, `--dry-run`, `--name`, `--stack`, `--db`, `--lang`, `--no-telemetry`, `--agent`, `--naming-convention` | **reusar** | RN-3: o que sai do assistente fica nas flags; sandbox usa `--yes` |
| Plano do `--dry-run` | `cmd/forge-sdd/main.go` (`init --dry-run`) | lista de arquivos sem gravar | **reusar** | o resumo mostra o mesmo plano (RN-2) |
| Hub com `sdd/.sddrc` | `internal/scaffold/instalar_skill.go:72` | `DisponivelViaHub` | **reusar** | pasta de cima em vários repositórios |
| Títulos do tmux | `internal/pipeline/tmux.go` (`titles`, `statusRightHints`) | títulos com nome da sessão e dicas em mistura de idiomas | **estender** | só texto exibido (ADR-0026) |
| Pergunta do "Iniciar esteira" | `cmd/forge-sdd/menu.go` (`startSessions`, `reconfigure`) | "Abrir com o salvo (…)?" e checagem | **estender** | textos simples; mesma lógica |
| Catálogo e origem | `sdd/discovery/128-navegacao-do-cli` (128-16; a ex-128-20 virou a 130-06) | `internal/catalogo` planejado | **reusar** | referências tipadas entram nele |
| Destinos de subprojeto | `internal/scaffold/instalar_skill.go:43-45` | `ListarDestinosInstalacao` (filhos diretos com `sdd/.sddrc`) | **estender** | passa a usar `workspace.Subprojetos` (dependência `scaffold → workspace`); `workspace` não importa `scaffold` |
| Manifestos de dependência | `internal/pipeline/ampliacao.go:35-37` | `manifestosDeDependencia` (não exportada) | **estender** | a lista muda para `workspace.Manifestos()` (pacote folha, sem import interno) e o `pipeline` passa a importá-la: dependência `pipeline → workspace`, sem ciclo (`ARQ-02`) |
| Detectar organização | busca por `monorepo`/`multirepo` em `internal/` e `cmd/` | não achei | **criar** | `internal/workspace` |
| Binário de teste local | `scripts/` | só `ci-local.sh` | **criar** | `forge-dev.sh` e `sandbox-instalacao.sh` |

## Dependências novas
Nenhuma (`SEG-07`): stdlib e o huh v0.3 já presente.

## Critérios de Aceitação Executáveis
```bash
set -o pipefail
# 130-01 forge-dev e sandbox: binário separado, cenários prontos, nada fora do TMPDIR
scripts/forge-dev.sh && test -x .forge-dev/bin/forge-dev && git check-ignore -q .forge-dev
go test ./scripts -run '^(TestSandboxCriaCenarios|TestSandboxNaoEscreveForaDoTmp|TestForgeDevNaoSubstituiForge)$' -count=1

# 130-02 assistente em páginas: logo, resumo antes de gravar, perguntas técnicas fora, stack só com guia
go test ./internal/survey -run '^(TestAssistenteUmaPerguntaPorPagina|TestLogoSomeSemTTYENoColor|TestStackSoComGuiaMaisOutra|TestTelemetriaNomenclaturaIdiomaForaDoAssistente)$' -count=1
go test ./cmd/forge-sdd -run '^(TestInitResumoAntesDeGravar|TestInitCancelarNoResumoNaoGrava|TestInitYesSemPerguntas)$' -count=1

# 130-03 esteira com textos simples; nomes de sessão intactos
go test ./internal/pipeline -run '^(TestTitulosDosPaineisSimples|TestNomesDeSessaoNaoMudam|TestBarraDoTmuxEmPortugues)$' -count=1

# 130-04 detecção da organização
go test ./internal/workspace -run '^(TestDetectaUmProjeto|TestDetectaMonorepo|TestDetectaVariosRepositorios|TestDetectaDotnetPorCsproj|TestIgnoraNodeModulesEOcultas|TestNaoSaiDaPasta|TestLimiteDeDoisNiveis)$' -count=1
go test ./internal/pipeline -run '^TestAmpliacaoReconheceManifestoPorExtensao$' -count=1
grep -q 'internal/workspace' sdd/spec/concepts.md

# 130-05 pergunta da organização e harness por projeto
go test ./cmd/forge-sdd ./internal/scaffold -run '^(TestInitPerguntaOrganizacaoComDetectado|TestMonorepoListaProjetosNoStackMd|TestVariosRepositoriosInstalaNaPastaDeCima|TestNaoGravaDentroDosRepositoriosFilhos|TestPastaDeCimaSemGitOfereceGitInit)$' -count=1

# 130-06 referências tipadas no catálogo
go test ./internal/catalogo -run '^(TestReferenciasTipadasDestinoPorTipo|TestReferenciaSemAcessoSegueComAsOutras|TestReferenciaSemIndiceCopiaMdAteOTeto|TestReferenciaNaoVazaCredencial|TestReferenciaRecusaCaminhoPerigoso|TestOrigemLeIndexJSON|TestOrigemJSONPorReferenciaSemCredencial|TestCodigoSemIndiceVaiParaEmbutido)$' -count=1

# 130-07 init/update com referências; cada sessão lê só o seu tipo; doctor
go test ./cmd/forge-sdd ./internal/doctor ./internal/scaffold -run '^(TestInitAdicionaVariasReferencias|TestUpdateTrocaCommitSoComConfirmacao|TestSkillsApontamOTipoCerto|TestDoctorListaReferencias|TestEnderecoPrivadoFicaForaDoGit|TestInitSemReferenciaNaoUsaRede|TestDoctorMostraOrigemDoCatalogo|TestListaDoAssistenteVemDoCatalogo|TestOutroPedeNome|TestDestinoDeOrigemPrivadaNoGitignore|TestDestinosNovosPreservamEdicao|TestInitPerguntaReferenciasAntesDaLinguagem|TestFlagSemDocumentosNaoInstalaCatalogo)$' -count=1

# 130-08 tema e componentes visuais (onda 4)
# tema numa fonte única; nenhuma cor literal fora da paleta
go test ./internal/survey -run '^(TestTemaUsaOsTokensDaPaleta|TestCorSoNaPaleta|TestTodoFormularioUsaTemaETeclas)$' -count=1
# seletor em cartões: marcador, etiqueta "recomendado", descrição recuada; progresso; caixa; checagem; rodapé
go test ./internal/survey -run '^(TestEscolhaDesenhaCartaoMarcadorEtiquetaDescricao|TestEscolhaRecomendadaJaMarcada|TestEscolhaEnterConcluiFormulario|TestProgressoPassoNDeM|TestCaixaResumoDuasColunas|TestLinhaChecagemSimbolos|TestRodapeBotoesETeclas)$' -count=1
# teclas em pt-BR em todos os formulários
go test ./internal/survey -run '^(TestTeclasEmPortugues|TestAjudaSemIngles)$' -count=1
# goldens em 100 colunas, sem cor e com cor, de cada página do assistente do init
go test ./internal/survey -run '^(TestGoldenAssistenteSemCor|TestGoldenAssistenteComCor)$' -count=1
# fallback: NO_COLOR e sem TTY não emitem ANSI
go test ./internal/survey -run '^(TestSemCorComNoColor|TestSemCorSemTTY)$' -count=1
# init não interativo intacto (130-02)
go test ./cmd/forge-sdd -run '^(TestInitYesSemPerguntas|TestInitResumoAntesDeGravar|TestInitCancelarNoResumoNaoGrava)$' -count=1
# negativo: com NO_COLOR nenhuma tela tem sequência de escape
go test ./internal/survey -list '^TestSemCorComNoColor$' | grep -x TestSemCorComNoColor >/dev/null
# negativo: ajuda de teclas não contém "next", "up", "down", "filter", "toggle", "submit", "back"
go test ./internal/survey -list '^TestAjudaSemIngles$' | grep -x TestAjudaSemIngles >/dev/null

# 130-09 menu principal simples (onda 4)
# menu simples: poucos itens, descrição em cada um, sem "Settings" nem inglês nem termo técnico
go test ./cmd/forge-sdd -run '^(TestMenuPrincipalItensSimples|TestMenuPrincipalCadaItemTemDescricao|TestMenuSemSettingsNemIngles|TestMenuRecomendadoPeloEstado|TestMaisOpcoesTemPainelDiagnosticoAjuda|TestConfigurarJuntaAsChaves)$' -count=1
# preservado: ações chamam os mesmos subcomandos, gesto ← → e sem TTY
go test ./cmd/forge-sdd -run '^(TestMenu_AcoesChamamOsMesmosSubcomandos|TestMenu_AcaoEMesmoResultadoDoSubcomando|TestRoot_SemTerminalImprimeAjudaSemPerguntar)$' -count=1
go test ./cmd/forge-sdd -run '^(TestMenu_UpGesto_DireitaLiga|TestMenu_UpGesto_EsquerdaDesliga|TestMenu_Autonomy_SemConfirmacaoNaoGrava)$' -count=1
# goldens do menu em 100 colunas
go test ./cmd/forge-sdd -run '^(TestGoldenMenuPrincipalSemCor|TestGoldenMenuPrincipalComCor)$' -count=1
# negativo: nenhum rótulo do menu e dos submenus contém Settings, pipeline, headless, worktree, live, up, Doctor, Gate (palavra inteira, sem diferenciar maiúsculas)
go test ./cmd/forge-sdd -list '^TestMenuSemSettingsNemIngles$' | grep -x TestMenuSemSettingsNemIngles >/dev/null
# negativo: comandos e flags do cobra iguais aos da principal
go test ./cmd/forge-sdd -list '^TestComandosEFlagsNaoMudam$' | grep -x TestComandosEFlagsNaoMudam >/dev/null
go test ./cmd/forge-sdd -run '^TestComandosEFlagsNaoMudam$' -count=1

# 130-10 primeira vez da esteira e painéis (onda 4)
# primeira vez: sem a pergunta de ativação nem a do gerenciador; forge.json igual ao padrão de hoje
go test ./cmd/forge-sdd -run '^(TestPrimeiraVezSemPerguntaDeAtivacao|TestPrimeiraVezSemPerguntaDoGerenciador|TestPrimeiraVezForgeJSONIgualAoPadrao|TestPrimeiraVezSemProximosPassosTecnicos)$' -count=1
# 3 passos com progresso, recomendado marcado e descrição; escolha por parte; tmux ausente e Windows
go test ./cmd/forge-sdd -run '^(TestEsteiraTresPassosComProgresso|TestEsteiraRecomendadoJaMarcado|TestEsteiraEscolherUmPorParte|TestEsteiraPermissoesMapeiamProjectEFull|TestEsteiraSemTmuxRecomendaJanelas|TestEsteiraWindowsSoJanelas|TestMudarAlgoAbreComOSalvo)$' -count=1
# checagem e "Abrir agora"; bloqueio continua sem gravar
go test ./cmd/forge-sdd -run '^(TestChecagemComSimbolosEFrases|TestAbrirAgoraGravaEAbre|TestMenu_BloqueioImpedeAbrirENaoGrava)$' -count=1
# painéis e barra
go test ./internal/pipeline -run '^(TestMensagemDoPainelPorPapel|TestMensagemAntesDaCLIEDoWorker|TestBarraDoTmuxNoAcentoComCtrlBEmPortugues|TestNomesDeSessaoNaoMudam)$' -count=1
# goldens dos 3 passos e da checagem em 100 colunas
go test ./cmd/forge-sdd -run '^(TestGoldenEsteiraSemCor|TestGoldenEsteiraComCor)$' -count=1
# forge pipeline init no terminal sem mudança (scripts e CI)
go test ./cmd/forge-sdd -run '^(TestPipelineInitSaidaIgual|TestPipelineInitInterativoAindaPerguntaCard)$' -count=1
# negativo: forge up com flags e sem TTY não pergunta nem muda o forge.json
go test ./cmd/forge-sdd -list '^TestUpNaoInterativoSemMudanca$' | grep -x TestUpNaoInterativoSemMudanca >/dev/null
go test ./cmd/forge-sdd -run '^TestUpNaoInterativoSemMudanca$' -count=1

# negativo: a detecção nunca impõe a organização
go test ./internal/workspace -list '^TestDeteccaoNuncaImpoe$' | grep -x TestDeteccaoNuncaImpoe >/dev/null
go test ./internal/workspace -run '^TestDeteccaoNuncaImpoe$' -count=1

# roteiro do sandbox (RN-9), antes de qualquer beta
scripts/sandbox-instalacao.sh todos --sem-interacao

# todos
go vet ./... && go test ./... -count=1
```

**Roteiro manual no PC (RN-9):** `scripts/forge-dev.sh`; `scripts/sandbox-instalacao.sh monorepo` (imprime a pasta criada e o comando); entrar na pasta e rodar `forge-dev init .`; repetir com `um-projeto`, `varios-repositorios` e `referencias` (2 repositórios locais de tipos diferentes e 1 sem acesso). `scripts/sandbox-instalacao.sh --limpar` apaga tudo. O `forge` do npm não é tocado.

## Diagramas
```mermaid
C4Context
Person(p, "Pessoa (leigo, júnior ou dono testando)")
System(f, "forge / forge-dev")
System_Ext(r, "Repositórios de referência", "governança, código, negócio, projeto")
System_Ext(w, "Pasta do projeto", "um projeto, monorepo ou vários repositórios")
Rel(p, f, "init guiado")
Rel(f, w, "detecta e grava só dentro")
Rel(f, r, "clone raso só leitura, credencial da pessoa")
```

```mermaid
C4Container
Container(cmd, "cmd/forge-sdd", "Go + cobra", "flags e ligação")
Container(survey, "internal/survey", "Go + huh v0.3", "assistente em páginas, logo, resumo")
Container(ws, "internal/workspace", "Go", "detecta organização e projetos")
Container(cat, "internal/catalogo", "Go", "catálogo e referências tipadas (128)")
Container(sc, "internal/scaffold", "Go", "grava harness e referências por destino")
Container(sb, "scripts/sandbox-instalacao.sh", "bash", "cenários de teste no PC")
Rel(cmd, survey, "abre o assistente")
Rel(survey, ws, "pede a detecção")
Rel(survey, cat, "opções e referências")
Rel(cmd, sc, "grava após o resumo")
Rel(sb, cmd, "roda o forge-dev")
```

```mermaid
sequenceDiagram
participant P as Pessoa
participant S as survey
participant W as workspace
participant C as catalogo
participant G as scaffold
P->>S: forge init
S->>W: Detectar(pasta)
W-->>S: monorepo, 3 projetos
S->>P: confirma organização, referências, linguagem, assistente
S->>C: referências tipadas
C-->>S: acesso ok ou aviso
S->>P: resumo (plano do dry-run)
P->>G: Instalar
G-->>P: pronto + próximo passo
```
