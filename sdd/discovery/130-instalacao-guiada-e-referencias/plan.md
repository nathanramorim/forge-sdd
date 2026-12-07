# Plano: 130 Instalação guiada, organização do projeto e repositórios de referência

Menor impacto primeiro (pedido do dono): a onda 1 só muda textos, ordem e páginas com o huh v0.3 e cria o jeito de testar no PC. No máximo 7 tasks por onda; cada task deixa `go vet ./...` e `go test ./...` verdes e pode ser revertida sozinha.

## Onda 1: testar no PC e menor impacto (huh v0.3, sem catálogo)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 130-01 | `scripts/forge-dev.sh` (compila em `.forge-dev/bin/forge-dev`, pasta no `.gitignore`, aviso "binário de teste" na saída) e `scripts/sandbox-instalacao.sh <um-projeto\|monorepo\|varios-repositorios\|referencias\|todos> [--sem-interacao] [--limpar]` (cenários em `$TMPDIR/forge-sandbox/`, repositórios de referência locais e um sem acesso) | `scripts/`, `.gitignore` e testes | nenhuma | `TST-02`, `SEG-02`, `SEG-03`; `sdd-codigo-e-testes` |
| 130-02 | assistente do `init` em páginas: boas-vindas com logo (RN-8), nome, linguagem só com guia mais "Outra", assistente, resumo do plano do `--dry-run` e confirmação; telemetria, nomenclatura, idioma e banco (D1) fora do assistente; `--yes` segue sem perguntas (assume 128-11 e a parte de lista da 128-17). | `internal/survey/survey.go`, `cmd/forge-sdd/main.go` e testes | 130-01 | `ARQ-01`, `ARQ-05`, `COD-05`, `TST-03`, `TST-04` |
| 130-03 | "Iniciar esteira" com textos simples: resumo do salvo com "Abrir"/"Mudar algo", checagem em frases, títulos exibidos Conversa/Construção/Revisão (inclusive `forge-builder-ctl` e `forge-reviewer-ctl` da janela de controle) e barra do tmux em pt-BR; nomes de sessão intactos | `cmd/forge-sdd/menu.go`, `internal/pipeline/tmux.go`, `internal/pipeline/preflight*.go` e testes | 130-01 | `COD-05`, `TST-03`; `sdd-codigo-e-testes` |

## Onda 2: organização do projeto
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 130-04 | `internal/workspace`: `Detectar(pasta)` devolve um projeto, monorepo (subpastas com manifesto e sem `.git` próprio) ou vários repositórios (subpastas com `.git` próprio), lista projetos e linguagem detectada; RN-5; `workspace` é pacote folha: recebe a lista de manifestos (ganha correspondência por extensão, como `*.csproj` e `*.sln`, para detectar .NET) (`workspace.Manifestos()`, movida de `internal/pipeline/ampliacao.go`, que passa a importá-la) e expõe `Subprojetos`, usado por `scaffold.ListarDestinosInstalacao` (`DUP-01`, `ARQ-02`); linha em `concepts.md` e `modules.md`; ADR rascunho | `internal/workspace/`, `internal/pipeline/ampliacao.go`, `internal/scaffold/instalar_skill.go`, `sdd/spec/concepts.md`, `sdd/spec/modules.md`, `sdd/discovery/130-*/adr-rascunho-*.md` e testes | nenhuma | `ARQ-02`, `DUP-01`, `SEG-01`, `FLX-05`, `TST-03` |
| 130-05 | pergunta da organização com "detectado"; grava `organizacao` e `projetos` no `.sddrc`; monorepo: `stack.md` lista projetos e linguagens (D4); vários repositórios: grava só na pasta de cima (nunca dentro dos repositórios filhos, ADR-0040 D-2, que restringe a decisão 3 da ADR-0025), `stack.md` lista cada repositório e a linguagem dele; se a pasta de cima não for repositório git, oferece `git init` com cada filho no `.gitignore` | `internal/survey/`, `internal/config/`, `internal/scaffold/`, `cmd/forge-sdd/` e testes | 130-02, 130-04 | `ARQ-01`, `ARQ-10`, `SEG-02`, `TST-04` |

## Onda 3: repositórios de referência tipados (depende da 128-16)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 130-06 | referências tipadas em `internal/catalogo` (assume a 128-20): lista de `{tipo, origem}`; destinos por tipo (D2); clone raso com `git` (argumentos explícitos, teto), sem credencial guardada; tipo `codigo` sem `index.json` segue com o embutido (D-11 da 128); demais tipos sem índice copiam `.md` até o teto; `ORIGEM.json` por referência (origem sem credencial, commit, data, sha256); lê o contrato do `index.json` (RN-13 da 128); sem acesso segue com as outras; linha de "referências" em `concepts.md` | `internal/catalogo/referencias*.go`, `sdd/spec/concepts.md` e testes | 128-16, 130-01 | `SEG-01`, `SEG-03`, `SEG-04`, `SEG-05`, `FLX-08`, `TST-03` |
| 130-07 | ligação (assume a 128-21 e o resto da 128-17): troca a lista de linguagens do assistente por `catalogo.Opcoes("stack")` ("Outro" pede o nome); `internal/scaffold` grava cada destino com `WriteFileSafe` e `shouldPreserve` estendido aos destinos novos; origem privada põe o destino no `.gitignore` (D6); página de referências (antes da linguagem) com "+ Adicionar outro" e tipo por item; "nenhum documento" (nem catálogo) só pela flag `--sem-documentos`, fora do assistente; flags `--referencia tipo=url` (repetível) e `--sem-referencia`; endereço privado em `.forge/config/`; `update` troca commit só com confirmação; skills de cada sessão apontam o seu tipo (RN-7); `doctor` lista referências | `internal/survey/`, `cmd/forge-sdd/`, `internal/config/`, `internal/scaffold/`, `internal/scaffold/templates/.agents/skills/`, `.agents/skills/`, `internal/doctor/` e testes | 130-02, 130-06 | `ARQ-06`, `SEG-04`, `DUP-01`, `TST-04` |

## Onda 4: toda a UX do CLI do protótipo (decisão do dono, 07/12/2026; huh v0.3)
| Task | Entrega | Arquivos | Depende | IDs e rules |
|---|---|---|---|---|
| 130-08 | tema e componentes visuais numa fonte única (`internal/paleta`, `survey.Tema`, `survey.Teclas` em pt-BR, `Escolha` em cartões como `huh.Field`, `Progresso`, `CaixaResumo`, `LinhaChecagem`, `Rodape`), fallback sem cor com `NO_COLOR` e sem TTY, goldens em 100 colunas; aplicado ao assistente do `init` | `internal/paleta/`, `internal/survey/`, `sdd/spec/concepts.md`, `sdd/spec/modules.md` e testes | 130-02 | `ARQ-02`, `DUP-01`, `TST-03`, `TST-04` |
| 130-09 | menu principal simples (poucos itens com descrição, "Mais opções", "Configurar" une Configurações e Settings), mesmos valores e subcomandos (assume a parte de rótulos da 128-06) | `cmd/forge-sdd/menu.go` e testes | 130-08 | `ARQ-01`, `DUP-01`, `COD-05`, `TST-03` |
| 130-10 | primeira vez e "Mudar algo" do "Iniciar esteira" em 3 passos, ativação silenciosa, checagem com símbolos e "Abrir agora"; texto de cada painel e barra no acento com Ctrl+B em pt-BR | `cmd/forge-sdd/menu.go`, `cmd/forge-sdd/pipeline.go`, `internal/pipeline/tmux.go`, `internal/pipeline/preflight.go` e testes | 130-08 | `ARQ-01`, `DUP-01`, `TST-03`, `TST-04` |

130-09 e 130-10 depois da 130-08; entre si mexem em blocos diferentes do `menu.go` (quem entrar depois rebaseia). Decisões D-1 a D-12 nas specs, aprovadas pelo dono em 07/12/2026 (D-12: roxo do protótipo, não o DS do site).

## Fatias e validação
- Cada task roda o trecho dela no bloco de `criteria.md` e o roteiro do sandbox que a afeta.
- **Antes de qualquer beta:** `scripts/sandbox-instalacao.sh todos --sem-interacao` verde e o roteiro manual no PC feito pelo dono (RN-9). Publicar é do dono.
- **Release:** onda 1 cabe numa beta sozinha (sem dependência); onda 2 em outra; onda 3 depois da onda 5 da 128.
- **Reversão:** `git revert` do PR da task.
- **Fatias (split, 06/12/2026):** uma feature por task (`features/feat-130-NN-*.md`). Exceções à fatia vertical: 130-01 é só infraestrutura de teste (scripts) e 130-04 é domínio sem tela, cuja pergunta entra na 130-05.

## Fora do plano
Esteira em vários repositórios (D3); huh v1 e modo acessível (128-09, 128-10); navegador em dados e próximo passo completo (128-05, 128-06); editar referências.
