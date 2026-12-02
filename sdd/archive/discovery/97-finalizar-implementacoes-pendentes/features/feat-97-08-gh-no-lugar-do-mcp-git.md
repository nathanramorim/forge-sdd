# feat-97-08: `gh` no lugar do MCP do git

**Iniciativa:** 97-finalizar-implementacoes-pendentes
**Origem:** `fix-97-02` (`fixes/fix-97-02-up-repete-prompts-e-worktrees.md`), item 11 da Correção (causa-raiz 6, decisão D-d, adendo do dono de 2026-11-30)
**Versão alvo:** 5.3.2
**Status:** ready
**Tamanho:** M (no limite; ver "Se passar de M")
**Depende de:** feat-97-06

## Objetivo

1. O projeto gerado não traz mais o servidor MCP `git` (`uvx mcp-server-git`). As instruções orientam o `gh` para PR, issue e checks e o `git` pelo terminal. O `context7` continua.
2. O `forge init`, o `forge update` e o `forge doctor` conferem o `gh` e o `gh auth status`. Faltando o `gh`, oferecem instalar com o gerenciador do sistema, sempre com confirmação. Sem terminal interativo, com `--yes` ou com `--dry-run`, só avisam.
3. O `forge update` tira a entrada `git` do `mcp.json` dos projetos existentes só quando o arquivo é o que o forge publicou e não foi alterado. O arquivo alterado fica como está, com aviso e a versão nova ao lado.

## Modelo do módulo

**Enxuto** (`ARQ-11`), com um pacote novo de responsabilidade única: `internal/ferramentas` (binários do sistema: conferir, planejar a instalação e oferecer com confirmação).

**Por que mover o instalador para um pacote neutro:** depois da `feat-97-06`, `InstallPlan` não tem mais consumidor em `internal/pipeline`. Os consumidores novos são o `init`, o `update` e o `doctor` (`cmd/forge-sdd`), que não são pipeline. Deixar o instalador em `pipeline` obrigaria o `doctor` e o `init` a importar o pacote do pipeline para um conceito que não é dele (`COD-01`). `DUP-01` pede um dono só, e ele passa a ser `internal/ferramentas`. A dependência aponta para dentro (`ARQ-02`): `cmd` importa `ferramentas`; `ferramentas` importa só a stdlib (`ARQ-04`). O `cmd` só pergunta e chama (`ARQ-01`).

**Por que depois da 97-06:** as duas mexem em `internal/pipeline/tmuxinstall.go`. A 97-06 tira os dois usos (`DecideTerminal` e `Preflight`) e mantém as funções; esta feature as move sem precisar reescrever chamadas no pipeline e sem conflito de merge.

### Arquivos-alvo

| Arquivo | Linhas | Mudança |
|---|---|---|
| `internal/ferramentas/instalar.go` | novo | `InstallEnv`, `DefaultInstallEnv`, `InstallPlan(env, f Ferramenta)`, `InstallCommandLine`, movidos de `tmuxinstall.go:15-97`; tabela por ferramenta (`Ferramenta{Nome, Pacotes por gerenciador, MotivoSemPlano}`) com `GH` e `Tmux`; `winget install --id GitHub.cli -e` no Windows para o `gh`; o `Tmux` mantém "não existe no Windows nativo" |
| `internal/ferramentas/oferecer.go` | novo | `Oferecer(f, OfertaEnv)`: confere o binário (`LookPath`); faltando, mostra o comando; só pergunta se `Interativo` e não `DryRun`; só chama `Rodar(argv)` com `Confirmar` = sim; depois confere de novo e devolve o resultado. `Autenticado(run)`: roda `gh auth status` e devolve só sim ou não, sem ecoar a saída (`SEG-05`) |
| `internal/ferramentas/*_test.go` | novo | testes movidos de `internal/pipeline/tmuxinstall_test.go` (os de `InstallPlan`) e os novos abaixo |
| `internal/pipeline/tmuxinstall.go` | `:15-97` | sai o instalador (vai para `ferramentas`); fica `TerminalPrompt`, `DecideTerminal`, `LaunchTerminalTmux` |
| `internal/pipeline/tmuxinstall_test.go` | testes de `InstallPlan` | movidos para `internal/ferramentas` |
| `cmd/forge-sdd/main.go` | `runInitFlow` (`:111`), `runUpdateFlow` (`:216`) | no fim, com VCS `github`, chama `Oferecer(ferramentas.GH, ...)` e `Autenticado`; `Interativo` = `isInteractive()` (`menu.go:51`) e não `--yes`; `DryRun` = `--dry-run` |
| `cmd/forge-sdd/doctor.go` | junto de `uv` (`:425`) | linha do `gh` (presente, autenticado ou não) e oferta interativa; fora de `--harness` e `--json`; com `terminal: tmux` no `forge.json` e sem tmux, mostra `InstallCommandLine` do `Tmux` (só texto, ADR-0026 D-4) |
| `internal/scaffold/templates/.vscode/mcp.json.tmpl` | `:6-10` | sai a entrada `git` (fica só `context7`) |
| `internal/scaffold/templates/agents/gemini/.gemini/mcp.json.tmpl` | `:6-10` | idem |
| `internal/scaffold/regras.go` | `:20-25` (`regraGerenciada`) | inclui `.vscode/mcp.json` e `.gemini/mcp.json` (pode renomear para `arquivoGerenciado`; um nome, `DUP-04`) |
| `internal/scaffold/regras_publicadas.go` | `regrasPublicadas` | `.vscode/mcp.json` e `.gemini/mcp.json`: sha `24e84f0a...d00c` (texto com `git`, publicado até 5.3.1-beta) e o sha do template novo (`próxima`) |
| `internal/scaffold/testdata/regras-publicadas/` | novo | fixture `24e84f0a-mcp.json` (cobrada por `TestTextosPublicadosSeguemReconhecidos`) |
| `internal/scaffold/templates/sdd/memory/mcps.md.tmpl` | `:6` | sai a linha `git`; nota: "`gh` e `git` rodam pelo terminal" |
| `internal/scaffold/templates/.github/chatmodes/migrator.chatmode.md.tmpl` | `:4` | sai `mcps: [git]` |
| `internal/scaffold/templates/agents/claude/CLAUDE.md.tmpl`, `agents/gemini/GEMINI.md.tmpl`, `agents/openai/AGENTS.md.tmpl`, `.github/copilot-instructions.md.tmpl` | `:25` | "MCP `context7` (`sdd/memory/mcps.md`); `gh` para PR, issue e checks e `git` pelo terminal", dentro de `maxInstructionBytes` |
| `internal/scaffold/templates/.agents/skills/sdd-operacao/references/doctor.md.tmpl` | `:8` | "`context7` configurado; `gh` instalado e autenticado (`gh auth status`)" |
| `internal/scaffold/templates/.agents/skills/sdd-concepcao/references/constitution.md.tmpl` | `:8` | pergunta se o `context7` responde e se o `gh` está autenticado (VCS `github`) |
| `internal/scaffold/templates/sdd/memory/constitution.md.tmpl` | `:28` | "VCS `github`: PR, issue e checks pelo `gh`" antes da frase do `azure-devops` |
| `cmd/forge-sdd/session.go` | `:292` | `--git-calls` fica (compatibilidade com skills antigas e com `git_calls` do `schema.json`); texto da flag: "Número de chamadas ao git ou ao gh" |
| `internal/scaffold/scaffold_integration_test.go` | `:60` | troca `Contains "git"` por `NotContains "mcp-server-git"` |
| `internal/scaffold/testdata/golden/**` | gerados | `.vscode/mcp.json`, `.github/copilot-instructions.md`, `sdd/memory/mcps.md`, `sdd/memory/constitution.md`, referências `doctor.md` e `constitution.md`, chatmode (`TST-02`) |
| Espelhos do repositório | `CLAUDE.md:24`, `GEMINI.md:24`, `.github/copilot-instructions.md:24`, `.gemini/mcp.json`, `.vscode/mcp.json`, `.github/chatmodes/migrator.chatmode.md:4`, `.agents/skills/sdd-operacao/references/doctor.md:8`, `.agents/skills/sdd-concepcao/references/constitution.md:8`, `sdd/memory/mcps.md:6` | mesmo texto dos templates |
| `sdd/spec/concepts.md` | `:29` | conceito "Instalador de binários do sistema" passa para `internal/ferramentas` (`InstallPlan`, `Oferecer`, `Autenticado`); a linha do terminal fica com `DecideTerminal`, `LaunchTerminalTmux`, `RememberNative` (some o `Install`, que não existe) |
| `sdd/spec/adr/adr-0036-gh-no-lugar-do-mcp-git.md` | novo | decisão D-d do fix: o forge confere o `gh` e oferece instalar com confirmação; sem MCP do git; a ADR-0026 D-4 continua para o tmux |

**Conferido e sem mudança:** `internal/config/gestor_concepcao.go` (lê `mcps.md` de forma genérica, não cita `git`); `sdd-build/SKILL.md.tmpl:19`, `.agents/rules/sdd-seguranca.md.tmpl:30` e `sdd-concepcao/references/{discovery,novo-fix,nova-feature}.md.tmpl` (citam só o `context7` ou o MCP do gerenciador de projeto e já usam `gh pr create --draft`); `internal/scaffold/v50/` (retrato da 5.0 usado para adotar instrução intocada; mudar quebraria o sha); `internal/scaffold/legacy/` (migração de versões antigas); o `sdd/memory/mcps.md` dos projetos existentes (domínio do usuário, preservado por `shouldPreserve`; a linha `git` que sobrar é inofensiva, nada a lê).

**Fora do escopo:** `docs/metodologia-sdd.md` e os guias HTML de `docs/` (atualizados no fluxo de release); instalar o tmux (ADR-0026 D-4); rodar `gh auth login` pelo forge (só orienta).

### Se passar de M

Se a estimativa do Builder passar de `M`, a parte "Templates, update e espelhos" (objetivos 1 e 3) vira `feat-97-09` sem dependência, e esta fica com o pacote, a oferta e o `doctor` (objetivo 2).

## Decisões do projeto aplicadas

- Decisão do dono D-d (fix-97-02): checar e oferecer, nunca instalar sozinho; sem terminal interativo, só avisar; remover a entrada `git` só do `mcp.json` intocado.
- ADR-0036 (nova, nesta entrega): o forge pode **rodar** o gerenciador de pacotes para o `gh`, só depois de confirmação explícita. A ADR-0026 D-4 continua: o tmux nunca é instalado pelo forge, só o comando é mostrado.
- fix-118-05: "intocado" é igualdade por sha256 (em LF) com um texto que o forge publicou (`textoPublicado`, `arquivoDoForge`), com link simbólico recusado; alterado é preservado com aviso e `.novo` ao lado (`avisaRegraPreservada`). Nenhuma lógica nova de comparação (`DUP-06`).
- `DUP-01`: um dono para "binário do sistema" (`internal/ferramentas`), um para "arquivo do forge intocado" (`internal/scaffold/regras.go`), um para VCS (`internal/vcs`, `DaConstituicao` decide se o VCS é `github`).
- `COD-04`: a entrada `git`, o `mcps: [git]` e os testes que afirmam o `git` no `mcp.json` saem na mesma entrega; os testes de `InstallPlan` mudam de pacote com a função.
- `SEG-03`: o comando de instalação é argv explícito (`exec.Command`), sem shell; o `sudo` aparece no comando mostrado antes da pergunta.
- `SEG-05`: a saída de `gh auth status` (conta, escopos do token) nunca vai para a saída padrão.
- `SEG-02`: o `mcp.json` alterado nunca é sobrescrito; a gravação usa `writeFileSafeMode`.
- `ARQ-05`: `--dry-run` não pergunta nem instala; o `update --dry-run` mostra a decisão do `mcp.json` pelo mesmo `decideDestino`.
- `ARQ-04`: nenhum módulo Go novo; o `gh` é ferramenta externa já usada (`internal/queue/pr.go:37`).
- `TST-02`: templates e goldens no mesmo PR. `TST-04`: `LookPath`, `Confirmar`, `Rodar` e o runner do `gh` injetados; nenhum teste instala nada nem usa rede.
- `COD-05`: textos em pt-BR, sem travessão longo.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Plano de instalação de binário | `internal/pipeline/tmuxinstall.go:15-97` (`InstallEnv`, `DefaultInstallEnv`, `InstallPlan`, `InstallCommandLine`, `installTable`) | só tmux, sem winget, sem consumidor depois da `feat-97-06` | estender | Mover para `internal/ferramentas` e tornar a tabela por ferramenta (`DUP-01`, decisão do dono) |
| Detecção de terminal interativo | `cmd/forge-sdd/menu.go:51` (`isInteractive`), `main.go:435` (`stdinIsTerminal`) | injetáveis | reusar | `isInteractive` (stdin e stdout) decide se pode perguntar |
| Confirmação sim ou não | `internal/survey` (`ConfirmYesNo`), `huhPrompter.Confirm` (`menu.go:45`) | existe | reusar | A pergunta "Instalar o gh agora com `<comando>`?" |
| Uso do `gh` | `internal/queue/pr.go:37` (`prLookPath("gh")`), `internal/vcs/github.go` | confere em silêncio na hora do PR | reusar | Mesmo binário; a checagem nova só antecipa o aviso |
| VCS do projeto | `internal/vcs/vcs.go:88` (`DaConstituicao`) | `github`, `azure-devops`, `nenhum` | reusar | Só confere o `gh` com VCS `github` |
| Arquivo do forge intocado | `internal/scaffold/regras.go:20-43` (`regraGerenciada`, `arquivoDoForge`), `regras_publicadas.go` (`textoPublicado`, `sha256LF`), fix-118-05 | só rules `sdd-*` e `schema.json` | estender | Incluir os dois `mcp.json` e registrar o sha do texto antigo |
| Aviso de arquivo preservado | `internal/scaffold/regras.go:46` (`avisaRegraPreservada`, `NovoPath`) | aviso e `.novo` ao lado | reusar | O `mcp.json` alterado segue o mesmo caminho |
| Decisão escrever ou preservar | `internal/scaffold/scaffold.go:239` (`decideDestino`), `:341` (`shouldPreserve`) | `mcp.json` sempre sobrescrito | estender | Via `regraGerenciada`; o `update --dry-run` herda a decisão |
| Checagem de binário no doctor | `cmd/forge-sdd/doctor.go:425` (`uv`) | padrão de linha ✓/⚠️ | reusar | Mesmo formato para o `gh` e o tmux |
| Conceitos e skills | `sdd/spec/concepts.md:29`, `.agents/skills/` | "Instalador e Contingência do Terminal" em `pipeline`; nenhuma skill de instalação | estender | Atualizar o dono do conceito |

## Dependências novas

`Nenhuma` (`SEG-07`). O `gh` já é dependência de ambiente das skills (`gh pr create --draft`). Os nomes de pacote por gerenciador (`brew install gh`, `apt-get install -y gh`, `dnf install -y gh`, `pacman -S --noconfirm github-cli`, `apk add github-cli`, `zypper --non-interactive install gh`, `winget install --id GitHub.cli -e`) são conferidos pelo Builder na documentação oficial de instalação do GitHub CLI antes de fixar a tabela, com o link no PR.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-05`, `ARQ-11`, `COD-01`, `COD-03`, `COD-04`, `COD-05`, `DUP-01`, `DUP-02`, `DUP-06`, `SEG-02`, `SEG-03`, `SEG-05`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `TST-05`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-seguranca`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
# sem MCP do git em templates, goldens e espelhos; context7 continua
! grep -rn 'mcp-server-git' internal/scaffold/templates internal/scaffold/testdata/golden .vscode .gemini || exit 1
grep -q 'context7' internal/scaffold/templates/.vscode/mcp.json.tmpl internal/scaffold/templates/agents/gemini/.gemini/mcp.json.tmpl
! grep -rn 'mcps: \[git\]' internal/scaffold/templates .github/chatmodes || exit 1
grep -q '`gh`' internal/scaffold/templates/agents/claude/CLAUDE.md.tmpl CLAUDE.md
# instalador neutro e oferta com confirmação
test -z "$(grep -rln 'func InstallPlan' internal/pipeline)"
go test ./internal/ferramentas/... -count=1 -run 'TestInstallPlanGhPorSistema|TestInstallPlanTmuxSemWindows|TestOferecerSemTTYSoAvisa|TestOferecerSemConfirmacaoNaoRoda|TestOferecerDryRunNaoPergunta|TestOferecerConfirmadoRodaArgvSemShell|TestAutenticadoNaoEcoaSaida'
# negativo: sem confirmação ou sem terminal a instalação nunca roda; o mcp.json alterado não é tocado
go test -list 'TestOferecerSemConfirmacaoNaoRoda|TestOferecerSemTTYSoAvisa' ./internal/ferramentas | grep -F 'TestOferecerSemConfirmacaoNaoRoda' >/dev/null
go test -list 'TestOferecerSemConfirmacaoNaoRoda|TestOferecerSemTTYSoAvisa' ./internal/ferramentas | grep -F 'TestOferecerSemTTYSoAvisa' >/dev/null
go test -list 'TestUpdatePreservaMcpAlterado' ./internal/scaffold | grep -F 'TestUpdatePreservaMcpAlterado' >/dev/null
go test ./internal/ferramentas/... ./internal/scaffold/... -count=1 -run 'TestOferecerSemConfirmacaoNaoRoda|TestOferecerSemTTYSoAvisa|TestUpdatePreservaMcpAlterado'
# update: remove do mcp.json intocado, preserva o alterado, mesma decisão no dry-run
go test ./internal/scaffold/... -count=1 -run 'TestUpdateRemoveGitDoMcpIntocado|TestUpdatePreservaMcpAlterado|TestUpdateMcpMesmaDecisaoNoDryRun|TestTemplatesGerenciadosEstaoRegistrados|TestTextosPublicadosSeguemReconhecidos|TestGoldenInit|TestAdaptadoresEInstrucoesRaizRespeitamOrcamento'
# init, update e doctor
go test ./cmd/forge-sdd/... -count=1 -run 'TestDoctorAvisaSemGh|TestDoctorAvisaGhSemLogin|TestDoctorMostraComandoDoTmux|TestDoctorHarnessNaoOfereceInstalar|TestInitYesNaoOfereceGh|TestUpdateSemVCSGithubNaoConfereGh'
go vet ./...
go test ./... -count=1
```

**Testes negativos obrigatórios (`TST-03`):**
- `TestOferecerSemConfirmacaoNaoRoda`: `Interativo=true`, `LookPath` sem `gh`, `Confirmar` devolve `false`; o `Rodar` falso falha o teste se for chamado; a saída traz o comando sugerido.
- `TestOferecerSemTTYSoAvisa` e `TestInitYesNaoOfereceGh`: sem terminal (ou com `--yes`), o `Confirmar` falso falha o teste se for chamado; sai uma linha de aviso com o comando.
- `TestUpdatePreservaMcpAlterado`: `.vscode/mcp.json` com uma entrada `meu-servidor` a mais (em `t.TempDir()`) continua byte a byte igual depois do `update`; `.vscode/mcp.novo.json` aparece; o aviso cita o arquivo. Com link simbólico para o texto publicado, não é adotado (mesmo caso do fix-118-05).
- `TestUpdateRemoveGitDoMcpIntocado`: `.vscode/mcp.json` e `.gemini/mcp.json` iguais ao texto antigo (também em CRLF) ficam sem `mcp-server-git` e com `context7`.
- `TestAutenticadoNaoEcoaSaida`: runner falso devolve "Token: gho_xxx" e erro; nada disso aparece na saída; o resultado é "não autenticado".

**Prova manual (dono, 5.3.2):** num projeto 5.3.1-beta sem alteração no `mcp.json`, `forge update` tira o `git` e, sem `gh` no PATH, pergunta "Instalar o gh agora com `brew install gh`?"; responder não deixa a máquina como estava.
