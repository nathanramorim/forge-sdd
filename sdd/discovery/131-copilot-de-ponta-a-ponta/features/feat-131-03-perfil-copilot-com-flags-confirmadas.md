# feat-131-03: o perfil do Copilot CLI com flags confirmadas

**Iniciativa:** 131-copilot-de-ponta-a-ponta
**Origem:** 131 D5, D6, D8, D9, RN-2, RN-3, RN-7 (`plan.md`, onda 2)
**Status:** aprovada em 06/12/2026 (spec mesclada em 8838910)
**Tamanho:** G
**Depende de:** nenhuma

## Objetivo

O perfil `copilot` hoje é `copilot -p {prompt} -n {name} --no-ask-user {permissions}`: sem saída estruturada, sem modelo nem esforço, e cada papel delegado soma todas as instruções do projeto. Esta feature troca `Args` por `-p {prompt} -n {name} --no-ask-user --no-custom-instructions --output-format json {permissions} {model} {effort}` (D5, D9; sem `--agent`, D4), mantém a sessão do dono com instruções, migra o perfil gravado no `forge.json` e corrige as dicas de login e instalação (D8).

## Modelo do módulo

**Enxuto** (`ARQ-11`): perfil e migração em `internal/config` (dono de `CLIProfile`); launcher, preflight e dicas em `internal/pipeline`; `cmd/forge-sdd/up.go` só chama a função do preflight (`ARQ-01`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/config/forge_profiles.go` | `Args` novo; `InteractiveArgs` sem `--no-custom-instructions`; `DelegatedArgs(cli)` (tabela única: `copilot` → `--no-custom-instructions`, demais CLIs nada); `modelEffortByCommand["copilot"]` com `--model` e `--effort` (`low`, `medium`, `high`, `xhigh`, `max`) (D6) |
| `internal/config/forge.go` | no caminho de normalização de `LoadForgeConfig` (`forge.go:238-266`), perfil `copilot` idêntico ao padrão antigo vira o novo e persiste; o editado fica |
| `internal/pipeline/launcher.go` | `interactiveLineForRole` acrescenta `config.DelegatedArgs(cli)` quando o papel não é a Discovery (sessões de papel do modo `live`) |
| `internal/pipeline/preflight.go` | uma função avisa perfil `copilot` cujo `args` não contém `DelegatedArgs(cli)`; dica de instalação cita Node.js 22+ (D8) |
| `internal/pipeline/agentstate.go` | `HintForCLI("copilot")`: `copilot login` ou `COPILOT_GITHUB_TOKEN` (PAT fine-grained "Copilot Requests") |
| `cmd/forge-sdd/up.go` | chama a mesma função do preflight e mostra o aviso (sem segunda lógica) |
| `internal/scaffold/templates/.agents/skills/sdd-concepcao/SKILL.md.tmpl` e a cópia do repositório `.agents/skills/sdd-concepcao/SKILL.md` | só o que falta do ciclo: uma branch por iniciativa e nunca em `main`, atualizar o `status.md`, `context7`; até 2.048 bytes |
| goldens e testes de `config`, `pipeline`, `scaffold` e `cmd/forge-sdd` | testes nomeados abaixo |

### Avisos das conferências (para o Builder)

- **Regra 1 da `sdd-concepcao`:** encolhe só no texto e mantém "rode `forge brief` antes de tudo", `/constitution` para `rascunho`, `forge status`, `lessons.md`, `sdd/spec/adr/` e `.agents/rules/` (exigidos por `pipeline_scaffold_test.go:211` e `TestPapelDelegadoCobreOCiclo`).
- **Cópia do repositório:** `.agents/skills/sdd-concepcao/SKILL.md` tem a frase "Priorize esteira (`queued`/`review_pending`) antes de nova concepção", que o template não tem. Ela **fica**; a cópia recebe o mesmo acréscimo do template e também cabe em 2.048 bytes.
- **Colisão com a 132** (spec mesclada em d3012b8): a 132 cita `launcher.go`, `up.go` e `worker-job.md`. A 131 vai antes; a 132 rebaseia sobre ela.
- **Golden com a 131-01 e a 131-02:** se as três estiverem abertas ao mesmo tempo, mescle na ordem e rode `go test ./internal/scaffold` inteiro depois de cada rebase (lição da 97).

## Decisões do projeto aplicadas

- **ADR-0005:** tabela de flags por CLI; a linha do Copilot muda aqui só com flags confirmadas (RN-2); a ADR curta que a substitui em parte sai na 131-07 (`FLX-05`).
- **ADR-0014 D-5:** sem modelo nem esforço escolhidos, o argv fica idêntico; `{model}` e `{effort}` expandem em zero argumentos.
- **ADR-0008 D-5:** `reset_command` do Copilot segue `/clear`.
- **131 D9 e RN-7:** só a sessão do dono (hoje a Discovery do `forge up`) carrega as instruções do projeto.
- **Reversão:** o binário antigo não migra de volta; o perfil novo gravado segue funcionando nele (`plan.md`, "Fatias e validação").

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Perfil do CLI | `internal/config/forge_profiles.go` (`defaultProfiles`, `PermissionArgs`, `Profile`) | `copilot -p {prompt} -n {name} --no-ask-user {permissions}` | **estender** | D5, D6, D9 |
| Perfis gravados e migração | `internal/config/forge.go:193` e `:238-266` (normalização do gemini, persiste; `forge update` passa por `MigrateLegacyProfiles`, `scaffold.go:157`) | troca o padrão antigo pelo novo | **reusar** | mesmo caminho (`DUP-01`) |
| Sessão do dono e de papel | `internal/pipeline/launcher.go:93` (`interactiveLineForRole`) | já separa Discovery dos outros papéis | **estender** | acrescenta `DelegatedArgs` (D9) |
| Aviso de perfil no preflight | `internal/pipeline/preflight.go:168` (aviso de marcador de modelo) | avisos de perfil já saem no menu | **estender** | mesma lista; o `up` passa a chamar |
| Modelo e esforço por CLI | `forge_profiles.go` (`modelEffortByCommand`) | só `claude`, `agy`, `gemini` | **estender** | entrada `copilot` |
| Dica de login e instalação | `internal/pipeline/agentstate.go:47` (`HintForCLI`), `preflight.go:160` | `gh auth login`; `npm install -g @github/copilot` | **estender** | D8 |
| Ciclo da Discovery | `templates/.agents/skills/sdd-concepcao/SKILL.md.tmpl` (2.041 de 2.048 bytes) | falta branch/`main`, `status.md`, `context7` | **estender** | só o que falta (D9) |

## Dependências novas

`Nenhuma` no binário (`SEG-07`). Flags do `@github/copilot` 1.0.121 confirmadas na referência oficial (discovery, "Copilot CLI").

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-05`, `DUP-01`, `SEG-01`, `SEG-03`, `SEG-04`, `COD-04`, `TST-02`, `TST-03`, `TST-04`.

Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/config -run '^(TestPerfilCopilotDelegadoSemInstrucoes|TestPerfilCopilotSaidaJSON|TestPerfilCopilotSemAgenteAntesDoTeste|TestCopilotModeloEEsforco|TestCopilotSemEscolhaArgvIgual|TestMigraPerfilCopilotPadraoAntigo|TestPreservaPerfilCopilotEditado)$' -count=1
go test ./internal/pipeline -run '^(TestCopilotSessaoDoDonoComInstrucoes|TestPreflightAvisaPerfilCopilotEditado|TestHintCopilotLogin|TestPreflightCopilotNode22)$' -count=1
go test ./internal/scaffold -run '^TestPapelDelegadoCobreOCiclo$' -count=1
go test ./cmd/forge-sdd -run '^TestUpAvisaPerfilCopilotEditado$' -count=1
test "$(wc -c < .agents/skills/sdd-concepcao/SKILL.md)" -le 2048
grep -qF 'Priorize esteira' .agents/skills/sdd-concepcao/SKILL.md
# negativo: perfil copilot editado pela pessoa não é sobrescrito pela migração
go test ./internal/config -list '^TestPreservaPerfilCopilotEditado$' | grep -x TestPreservaPerfilCopilotEditado >/dev/null
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestPreservaPerfilCopilotEditado` falha se a migração trocar um perfil `copilot` diferente do padrão antigo. `TestPerfilCopilotDelegadoSemInstrucoes` falha se `InteractiveArgs` levar `--no-custom-instructions` ou se `DelegatedArgs` devolver algo para outra CLI. `TestCopilotSemEscolhaArgvIgual` falha se, sem modelo nem esforço, o argv ganhar argumento.

## Fica para depois

`--agent {agent}` (D4) e a saída do "A CONFIRMAR" ficam para a 131-07; leitura do JSONL e tokens reais, para a 131-06 (adiada).
