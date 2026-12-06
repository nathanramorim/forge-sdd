# Critérios: 131 GitHub Copilot de ponta a ponta

## Modelo do módulo
**Enxuto** (`ARQ-11`): nenhum pacote novo. Templates do VS Code ficam em `internal/scaffold` (dono do scaffold); o perfil do CLI em `internal/config` (dono de `forge.json` e de `CLIProfile`, `sdd/spec/concepts.md`); o painel, a telemetria e as detecções em `internal/pipeline` e `internal/monitor`. `cmd/forge-sdd` só liga flags (`ARQ-01`). O roteiro real é um script em `scripts/`, fora do binário.

## Decisões do projeto aplicadas
- **ADR-0005:** perfis por sessão e tabela de flags por CLI. A linha do `copilot` muda (papéis delegados sem instruções do projeto, saída JSON, modelo e esforço; `--agent` depois da 131-05); a mudança vai numa ADR curta que a substitui em parte (`FLX-05`; rascunho na 131-07, número na Aprovação).
- **ADR-0014 D-5:** sem escolha de modelo ou esforço, o argv fica idêntico; `{model}` e `{effort}` expandem em zero argumentos.
- **ADR-0008 D-5:** `reset_command` do Copilot segue `/clear`.
- **ADR-0026:** tmux é opção; o roteiro real roda com e sem tmux.
- **ADR-0018 e ADR-0025:** gravação segura e só dentro do projeto; arquivos editados pela pessoa são preservados (`shouldPreserve`).
- **130 (spec mesclada no PR #418; 130-01 não construída):** o roteiro real reusa `scripts/forge-dev.sh` e `scripts/sandbox-instalacao.sh um-projeto` quando a 130-01 estiver na principal; antes disso, usa o caminho alternativo abaixo.
- **Perfis gravados:** `forge.json` grava `cli_profiles` (`internal/config/forge.go:193`) e `Profile()` lê o gravado primeiro (`forge_profiles.go:173`). Migração: o perfil `copilot` gravado idêntico ao padrão antigo é trocado pelo novo no mesmo caminho de normalização do gemini (`LoadForgeConfig`, `forge.go:238-266`, que persiste; `forge update` passa por ele via `MigrateLegacyProfiles`, `scaffold.go:157`). O perfil editado nunca é sobrescrito; `Profile()` não tem por onde avisar, então o aviso sai de uma função só no preflight (`internal/pipeline/preflight.go`, junto do aviso de marcador de modelo): perfil `copilot` cujo `args` não contém `DelegatedArgs(cli)`. O menu já a mostra em "Checagem antes de abrir" (`cmd/forge-sdd/menu.go`, que chama `pipeline.Preflight`); o `forge up` (`cmd/forge-sdd/up.go`) hoje não chama o preflight, e a 131-03 passa a chamar essa mesma função nele (sem segunda lógica).
- **IDs:** `ARQ-01`, `ARQ-05`, `ARQ-11`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-02`, `SEG-03`, `SEG-07`, `SEG-08`, `FLX-01`, `FLX-05`, `COD-05`, `TST-01` a `TST-05`.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Chatmodes do Copilot | `internal/scaffold/templates/.github/chatmodes/` | 10 `.chatmode.md` com `tools: [read_file, ...]` | **estender** | viram `.github/agents/*.agent.md` (D1, D2) |
| Prompts do Copilot | `internal/scaffold/templates/.github/prompts/` | 17 `.prompt.md`: 16 com `agent: agent`, `constitution` sem frontmatter | **estender** | apontam o agente do papel (`agent: builder` etc.); `constitution` ganha frontmatter |
| Remoção de artefato obsoleto | `internal/scaffold/migrate.go` (`PlanObsoleteAgentArtifacts`, feat 69-06) | remove só o idêntico ao template anterior | **reusar** | mesma regra para os chatmodes (RN-1) |
| Teto de tamanho dos adaptadores | `internal/gate/gate.go:842` (`.github/chatmodes/*.md`, 420 bytes) | orçamento por arquivo de papel | **estender** | o padrão passa a `.github/agents/*.md` |
| Instruções do Copilot | `templates/.github/copilot-instructions.md.tmpl` (1.379 bytes, mesmo ciclo do `CLAUDE.md`) | cita `.github/chatmodes/` | **estender** | vira ponteiro de até 400 bytes para `AGENTS.md` (D10) |
| `AGENTS.md` gerado | `internal/scaffold/instrucao.go` (`instrucaoAgentFiles`, `IsGeneratedInstrucao`) | gerado só para `openai`; arquivo da pessoa nunca é sobrescrito | **reusar** | entra também na lista do `copilot`; sem marcador, o ponteiro não é usado (RN-7) |
| Perfil do CLI | `internal/config/forge_profiles.go` (`defaultProfiles`, `PermissionArgs`, `Profile`) | `copilot -p {prompt} -n {name} --no-ask-user {permissions}` | **estender** | D5, D6, D9 na 131-03; D4 na 131-07; RN-2 |
| Sessão do dono e sessões de papel | `internal/pipeline/launcher.go:93` (`interactiveLineForRole`) | já separa a Discovery (prompt) dos outros papéis (permissões) | **estender** | acrescenta `config.DelegatedArgs(cli)` fora da Discovery (D9) |
| Ciclo da Discovery | `templates/.agents/skills/sdd-concepcao/SKILL.md.tmpl` (2.041 de 2.048 bytes) | tem `forge brief`, status, lições, `forge session record`; falta branch/`main`, `status.md` e `context7` | **estender** | só o que falta, encurtando a regra 1 para caber, sem tirar o que `pipeline_scaffold_test.go:211` e `TestPapelDelegadoCobreOCiclo` exigem (D9) |
| Modelo e esforço por CLI | `forge_profiles.go` (`modelEffortByCommand`) | só `claude`, `agy`, `gemini` | **estender** | entrada `copilot` com `--model` e `--effort` |
| Painel vivo | `internal/pipeline/liveview.go` (`summarizeEvent`) | lê claude, gemini e codex; ignora tipo desconhecido | **estender (depois)** | antiga 131-06, adiada |
| Login e limite | `internal/pipeline/agentstate.go` (`HintForCLI`), `usagelimit.go` | dica `gh auth login`; regex genérica | **estender** | dica na 131-03 (D8); regex com mensagens reais fica para depois |
| Preflight | `internal/pipeline/preflight.go:160` (`agentFiles`) | instalação `npm install -g @github/copilot` | **estender** | cita Node 22+ e o login (D8) |
| Tokens reais | `internal/monitor/usage.go` (`ParseJobUsage`, `ReadJobUsage`, chamados em `cmd/forge-sdd/worker.go:100`) | soma eventos `result` do stream-json do Claude; sem eles, estima | **estender (depois)** | antiga 131-06, só se a 131-05 mostrar tokens no JSONL |
| Binário e sandbox de teste | 130-01 (`scripts/forge-dev.sh`, `scripts/sandbox-instalacao.sh`) | planejados, não mesclados | **reusar** | roteiro real; alternativa sem a 130 abaixo |
| Teste real do Copilot | busca por `copilot` em `scripts/` | não achei | **criar** | `scripts/copilot-e2e.sh` |

## Dependências novas
Nenhuma no binário (`SEG-07`). O roteiro real exige, na máquina do dono, o `@github/copilot` (Node.js 22+) e login do Copilot; o forge não instala nem guarda credencial.

## Critérios de Aceitação Executáveis
```bash
set -o pipefail
# 131-01 agentes do VS Code no formato atual; chatmodes antigos migram sem perder edição
go test ./internal/scaffold -run '^(TestCopilotGeraAgentMd|TestAgentMdTemNameEDescription|TestAgentMdSemHandoffs|TestUpdateRemoveChatmodeIgualAoTemplate|TestUpdatePreservaChatmodeEditado)$' -count=1
go test ./internal/gate -run '^TestOrcamentoAgentMd$' -count=1
test -z "$(ls internal/scaffold/templates/.github/chatmodes 2>/dev/null)"

# 131-02 os 17 prompts apontam o agente do papel; copilot-instructions vira ponteiro curto (até 400 bytes)
go test ./internal/scaffold -run '^(TestPromptsApontamAgenteDoPapel|TestConstitutionPromptTemFrontmatter|TestCopilotInstructionsPonteiroCurto|TestCopilotGeraAgentsMd|TestCopilotInstructionsCompletoComAgentsMdDaPessoa)$' -count=1
test "$(ls internal/scaffold/templates/.github/prompts/*.prompt.md.tmpl | wc -l)" -eq 17
go test ./cmd/forge-sdd -run '^TestDoctorCopilotConfereAgents$' -count=1

# 131-03 perfil do CLI com flags confirmadas (sem --agent); papéis delegados sem instruções do projeto; migração do forge.json
go test ./internal/config -run '^(TestPerfilCopilotDelegadoSemInstrucoes|TestPerfilCopilotSaidaJSON|TestPerfilCopilotSemAgenteAntesDoTeste|TestCopilotModeloEEsforco|TestCopilotSemEscolhaArgvIgual|TestMigraPerfilCopilotPadraoAntigo|TestPreservaPerfilCopilotEditado)$' -count=1
go test ./internal/pipeline -run '^(TestCopilotSessaoDoDonoComInstrucoes|TestPreflightAvisaPerfilCopilotEditado|TestHintCopilotLogin|TestPreflightCopilotNode22)$' -count=1
go test ./internal/scaffold -run '^TestPapelDelegadoCobreOCiclo$' -count=1
go test ./cmd/forge-sdd -run '^TestUpAvisaPerfilCopilotEditado$' -count=1

# negativo: perfil copilot editado pela pessoa não é sobrescrito pela migração
go test ./internal/config -list '^TestPreservaPerfilCopilotEditado$' | grep -x TestPreservaPerfilCopilotEditado >/dev/null

# 131-04 roteiro real (sem rede no go test; o script só valida a montagem)
bash -n scripts/copilot-e2e.sh
go test ./scripts -run '^TestCopilotE2EMontaProjetoNoTmp$' -count=1

# 131-07 --agent depois do teste real e Copilot fora do "A CONFIRMAR"
go test ./internal/config -run '^(TestPerfilCopilotUsaAgente|TestMigraPerfilCopilotComAgente|TestPerfilCopilotForaDoAConfirmar)$' -count=1

# todos
go vet ./... && go test ./... -count=1
```

**Roteiro real no PC (RN-5), pelo dono:**
- **Com a 130-01 mesclada:** `scripts/forge-dev.sh`; `scripts/sandbox-instalacao.sh um-projeto`; na pasta criada, `scripts/copilot-e2e.sh --forge forge-dev`.
- **Sem a 130:** `go build -o "$TMPDIR/forge-copilot" ./cmd/forge-sdd`; `scripts/copilot-e2e.sh --forge "$TMPDIR/forge-copilot"` (o script cria o projeto em `mktemp -d`, roda `init --yes --agent copilot`, uma spec mínima e `up --builder copilot --reviewer copilot`).
- O script grava a versão do `copilot`, o JSONL bruto do worker e as linhas de login e limite em `$TMPDIR/forge-copilot-e2e/`; o dono revisa e copia as amostras saneadas para `internal/pipeline/testdata/copilot/` (131-05) e anota se o JSONL traz tokens (decide a 131-06). Testa também `copilot -p ... --agent builder` à mão (decide o `--agent` da 131-07). No VS Code: abrir o projeto, conferir que o seletor lista os agentes e que `/implementar` abre no Builder.

**Testes nomeados das decisões:** D9 = `TestPerfilCopilotDelegadoSemInstrucoes` (`--no-custom-instructions` em `Args`, ausente de `InteractiveArgs`; `DelegatedArgs("copilot")` devolve a flag e as outras CLIs nada), `TestCopilotSessaoDoDonoComInstrucoes` (a linha da Discovery sai sem a flag; a do Builder e a do Reviewer no modo `live` saem com ela) e `TestPapelDelegadoCobreOCiclo` (a `sdd-concepcao` mantém da regra 1 "rode `forge brief` antes de tudo", `/constitution` para `rascunho`, `forge status`, `lessons.md`, `sdd/spec/adr/` e `.agents/rules/`, e cita `main`, `status.md`, `forge session record` e `context7`; `worker-job.md` cita `main`; a skill fica em até 2.048 bytes); migração = `TestPreservaPerfilCopilotEditado` (o editado não é trocado), `TestPreflightAvisaPerfilCopilotEditado` (o preflight avisa perfil `copilot` cujo `args` não contém `DelegatedArgs(cli)`) e `TestUpAvisaPerfilCopilotEditado` (o `forge up` mostra o mesmo aviso, pela mesma função); D10 = `TestCopilotInstructionsPonteiroCurto` (arquivo gerado com até 400 bytes e citando `AGENTS.md`); "A CONFIRMAR" = `TestPerfilCopilotForaDoAConfirmar` (lê o comentário de `defaultProfiles` com `go/parser` e falha se o parágrafo "A CONFIRMAR" citar `copilot`, em qualquer ordem ou quebra de linha).

## Diagramas
```mermaid
C4Context
Person(p, "Pessoa no VS Code ou na esteira")
System(f, "forge")
System_Ext(vs, "VS Code + Copilot Chat", "lê .github/agents, prompts e instruções")
System_Ext(cli, "Copilot CLI", "copilot -p, JSONL")
System_Ext(gh, "GitHub Copilot", "modelos, AI Credits")
Rel(p, f, "init, up, Configurar")
Rel(f, vs, "gera arquivos")
Rel(f, cli, "roda o worker")
Rel(cli, gh, "login da pessoa")
```

```mermaid
C4Container
Container(sc, "internal/scaffold", "Go", "templates .agent.md e prompts; migração")
Container(cfg, "internal/config", "Go", "perfil copilot, modelo e esforço")
Container(pl, "internal/pipeline", "Go", "worker, preflight, dica de login")
Container(mon, "internal/monitor", "Go", "uso do job (estimado; JSONL depois)")
Container(e2e, "scripts/copilot-e2e.sh", "bash", "roteiro real no PC")
Rel(pl, cfg, "lê o perfil")
Rel(pl, mon, "uso do job")
Rel(e2e, pl, "roda forge up")
```

```mermaid
sequenceDiagram
participant W as worker
participant C as copilot CLI
participant V as painel
participant T as telemetria
W->>C: copilot -p prompt --no-ask-user --no-custom-instructions --output-format json
C-->>W: JSONL (gravado no log do job)
W->>V: estado do job (eventos do JSONL depois)
W->>T: tokens estimados (reais depois, se o JSONL trouxer)
```
