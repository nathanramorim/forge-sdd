# feat-104-19d: checagem de gh e SSH no preflight e no doctor

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-19` (`fixes/fix-104-19-agente-executa-sozinho.md`), seção "Preflight de `gh` e SSH" do Desenho
**Versão alvo:** 5.3.3-beta
**Status:** implementada (aguarda revisão)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

As janelas do `forge up` travavam na autenticação do `gh` e do `git`, que o preflight não testava. Uma checagem única, `ferramentas.ChecarGitHub`, roda do jeito que as janelas vão rodar (sem TTY, sem prompt do git, SSH em `BatchMode`) e confere login, escopo `workflow`, helper de credencial e acesso de push. `Preflight` (do `forge up`) e `reportFerramentas` (do `forge doctor`) mostram os mesmos achados. O forge nunca roda `gh auth login` nem `gh auth refresh`; só oferece `gh auth setup-git`, com confirmação e terminal.

## Modelo do módulo

**Completo** (`ARQ-11`): domínio novo em `internal/ferramentas/github.go`, extensão de `internal/pipeline/preflight.go` com itens injetáveis e adaptação de `cmd/forge-sdd/ferramentas.go`. A execução de comandos externos fica atrás de um executor injetável para os testes.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/ferramentas/github.go` (novo) | `ChecarGitHub` e `AchadoGitHub` |
| `internal/ferramentas/github_test.go` (novo) | testes dos critérios, com executor falso |
| `internal/pipeline/preflight.go` | `:62` (`Preflight`): inclui os achados quando o VCS é `github`, por função injetável (sem `pipeline` importar detalhes de `gh`) |
| `internal/pipeline/preflight_test.go` | `TestPreflightIncluiGitHubComVCSGithub` |
| `cmd/forge-sdd/ferramentas.go` | `:41-70` (`conferirGh`, `reportFerramentas`): troca o "autenticado ou não" pelos achados de `ChecarGitHub` |
| `cmd/forge-sdd/ferramentas_test.go` | `TestDoctorEPreflightMostramMesmoGitHub` |

### Contrato

```go
type AchadoGitHub struct {
    Nome        string // "gh-login", "gh-workflow", "git-credencial", "git-push"
    Nivel       string // "ok", "aviso", "bloqueio"
    Mensagem    string // pt-BR, sem conta nem escopos (SEG-05)
    Correcao    string // comando sugerido
    ExigeHumano bool   // true para gh auth login e gh auth refresh -s workflow
}

// ChecarGitHub roda com GIT_TERMINAL_PROMPT=0, GIT_SSH_COMMAND="ssh -o BatchMode=yes" e sem TTY.
func ChecarGitHub(env AmbienteGitHub) []AchadoGitHub
```

O Builder define `AmbienteGitHub` (diretório, executor, interativo, dry-run, `--yes`, specs dos jobs pendentes do builder).

### Checagens, em ordem

1. `gh auth status` (via `Autenticado`). Sem login: `bloqueio`, `ExigeHumano`, correção `gh auth login`, que o forge nunca roda.
2. Escopo `workflow`, lido da saída descartada e nunca impressa. Faltando: `aviso` se o projeto tem `.github/workflows/`; `bloqueio` se um job pendente do builder tem spec que cita `.github/workflows/`. Correção `gh auth refresh -s workflow`, `ExigeHumano`.
3. Helper de credencial, só com remoto HTTPS: `git config --get-all credential.https://github.com.helper` contém `gh auth git-credential`. Faltando: correção `gh auth setup-git`, oferecida por `Oferecer` só com terminal interativo; sem TTY, com `--yes` ou `--dry-run`, só avisa (`ADR-0026 D-4`).
4. Acesso de push: `git ls-remote origin HEAD` não interativo (SSH ou HTTPS) e `gh repo view --json viewerPermission` em `WRITE`, `MAINTAIN` ou `ADMIN`. Falha: `bloqueio` com o motivo (chave SSH sem agente, `SSH_AUTH_SOCK` ausente no ambiente do tmux, sem permissão).

## Decisões do projeto aplicadas

- `SEG-05`: a saída de `gh auth status` (conta e escopos) nunca é impressa; só "tem ou não tem".
- `ADR-0026 D-4`: correção do sistema só com confirmação e terminal; sem TTY, `--yes` ou `--dry-run`, só aviso.
- `ARQ-05`: `--dry-run` não roda `gh auth setup-git`.
- `DUP-01`: a checagem do GitHub fica em `internal/ferramentas` (mesma casa de `Autenticado` e `Oferecer`); preflight e doctor consomem o mesmo resultado.
- `ARQ-01`, `ARQ-02`: `cmd` só imprime; `pipeline` recebe os achados por função injetada, sem ciclo.
- `COD-03`: erros de `git` e `gh` enriquecidos com o nome da checagem.
- Fora de escopo, da spec: rodar `gh auth login` ou `refresh` pelo agente ou pelo forge.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| `gh` presente e logado | `internal/ferramentas/oferecer.go:93` `Autenticado`, `Oferecer`, `RodarCalado` | só sim ou não | estender | `ChecarGitHub` nasce na mesma casa e reusa as três funções |
| Preflight do `forge up` | `internal/pipeline/preflight.go:62` `Preflight`, `Item`, `PreflightBlocked` | confere CLI, instruções e agentes; sem `gh` nem git | estender | Itens de GitHub injetáveis com VCS `github` |
| Seção de ferramentas do doctor | `cmd/forge-sdd/ferramentas.go:57` `reportFerramentas`, `:41` `conferirGh` | `gh` e `tmux`, só "autenticado ou não" | estender | Passa a mostrar os achados de `ChecarGitHub` |
| Detecção do VCS GitHub | `cmd/forge-sdd/ferramentas.go:34` `usaGitHub` | existe | reusar | Decide quando rodar a checagem |
| Checagem de escopo, helper e push | `internal/ferramentas` | não há | criar | `internal/ferramentas/github.go` |

## Dependências novas

`Nenhuma` (`SEG-07`). O `gh` e o `git` já são exigidos pela feat-97-08.

## Rules e IDs da Constituição Aplicáveis

`SEG-05`, `DUP-01`, `DUP-02`, `ARQ-01`, `ARQ-02`, `ARQ-05`, `ARQ-11`, `COD-03`, `COD-05`, `TST-01`, `TST-03`.

Rules: `sdd-seguranca`, `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/ferramentas -list 'TestChecarGitHubSemHelperOfereceSetupGit' | grep -F 'TestChecarGitHubSemHelperOfereceSetupGit'
go test ./internal/ferramentas -run 'TestChecarGitHubSemHelperOfereceSetupGit' -count=1
go test ./internal/ferramentas -list 'TestChecarGitHubSemWorkflowComJobQueCitaWorkflowsBloqueia' | grep -F 'TestChecarGitHubSemWorkflowComJobQueCitaWorkflowsBloqueia'
go test ./internal/ferramentas -run 'TestChecarGitHubSemWorkflowComJobQueCitaWorkflowsBloqueia' -count=1
go test ./internal/ferramentas -list 'TestChecarGitHubPushNegadoBloqueia' | grep -F 'TestChecarGitHubPushNegadoBloqueia'
go test ./internal/ferramentas -run 'TestChecarGitHubPushNegadoBloqueia' -count=1
# negativo: o agente/forge não roda gh auth login nem gh auth refresh sozinho; só mostra a ação
go test ./internal/ferramentas -list 'TestChecarGitHubNuncaRodaLoginNemRefresh' | grep -F 'TestChecarGitHubNuncaRodaLoginNemRefresh'
go test ./internal/ferramentas -run 'TestChecarGitHubNuncaRodaLoginNemRefresh' -count=1
# negativo: sem TTY, com --yes ou --dry-run, o setup-git não roda (só avisa)
go test ./internal/ferramentas -list 'TestChecarGitHubSemTTYNaoCorrige' | grep -F 'TestChecarGitHubSemTTYNaoCorrige'
go test ./internal/ferramentas -run 'TestChecarGitHubSemTTYNaoCorrige' -count=1
# negativo: a saída do gh auth status (conta e escopos) nunca é impressa (SEG-05)
go test ./internal/ferramentas -list 'TestChecarGitHubNaoEcoaEscopos' | grep -F 'TestChecarGitHubNaoEcoaEscopos'
go test ./internal/ferramentas -run 'TestChecarGitHubNaoEcoaEscopos' -count=1
go test ./internal/pipeline -list 'TestPreflightIncluiGitHubComVCSGithub' | grep -F 'TestPreflightIncluiGitHubComVCSGithub'
go test ./internal/pipeline -run 'TestPreflightIncluiGitHubComVCSGithub' -count=1
go test ./cmd/forge-sdd -list 'TestDoctorEPreflightMostramMesmoGitHub' | grep -F 'TestDoctorEPreflightMostramMesmoGitHub'
go test ./cmd/forge-sdd -run 'TestDoctorEPreflightMostramMesmoGitHub' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** com executor falso que registra cada chamada, `TestChecarGitHubNuncaRodaLoginNemRefresh` falha se aparecer `gh auth login` ou `gh auth refresh`; `TestChecarGitHubNaoEcoaEscopos` falha se a conta ou um escopo da saída falsa do `gh auth status` aparecer em qualquer `Mensagem` ou `Correcao`.
