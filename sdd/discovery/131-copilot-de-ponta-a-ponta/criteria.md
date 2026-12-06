# Critérios: 131 GitHub Copilot de ponta a ponta

## Modelo do módulo
**Enxuto** (`ARQ-11`): nenhum pacote novo. Templates do VS Code ficam em `internal/scaffold` (dono do scaffold); o perfil do CLI em `internal/config` (dono de `forge.json` e de `CLIProfile`, `sdd/spec/concepts.md`); o painel, a telemetria e as detecções em `internal/pipeline` e `internal/monitor`. `cmd/forge-sdd` só liga flags (`ARQ-01`). O roteiro real é um script em `scripts/`, fora do binário.

## Decisões do projeto aplicadas
- **ADR-0005:** perfis por sessão e tabela de flags por CLI. A linha do `copilot` muda (saída JSON, `--agent`, modelo e esforço); a mudança vai numa ADR curta que a substitui em parte (rascunho na 131-07, número na Aprovação).
- **ADR-0014 D-5:** sem escolha de modelo ou esforço, o argv fica idêntico; `{model}` e `{effort}` expandem em zero argumentos.
- **ADR-0008 D-5:** `reset_command` do Copilot segue `/clear`.
- **ADR-0026:** tmux é opção; o roteiro real roda com e sem tmux.
- **ADR-0018 e ADR-0025:** gravação segura e só dentro do projeto; arquivos editados pela pessoa são preservados (`shouldPreserve`).
- **130 (PR #418, não mesclada):** o roteiro real reusa `scripts/forge-dev.sh` e `scripts/sandbox-instalacao.sh um-projeto` quando a 130-01 estiver na principal; antes disso, usa o caminho alternativo abaixo.
- **IDs:** `ARQ-01`, `ARQ-05`, `ARQ-11`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-02`, `SEG-03`, `SEG-07`, `SEG-08`, `FLX-01`, `FLX-08`, `COD-05`, `TST-01` a `TST-05`.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Chatmodes do Copilot | `internal/scaffold/templates/.github/chatmodes/` | 10 `.chatmode.md` com `tools: [read_file, ...]` | **estender** | viram `.github/agents/*.agent.md` (D1, D2) |
| Prompts do Copilot | `internal/scaffold/templates/.github/prompts/` | 16 `.prompt.md` com `agent: agent` | **estender** | apontam o agente do papel (`agent: builder` etc.) |
| Remoção de artefato obsoleto | `internal/scaffold/migrate.go` (`PlanObsoleteAgentArtifacts`, feat 69-06) | remove só o idêntico ao template anterior | **reusar** | mesma regra para os chatmodes (RN-1) |
| Teto de tamanho dos adaptadores | `internal/gate/gate.go:842` (`.github/chatmodes/*.md`, 420 bytes) | orçamento por arquivo de papel | **estender** | o padrão passa a `.github/agents/*.md` |
| Instruções do Copilot | `templates/.github/copilot-instructions.md.tmpl` | cita `.github/chatmodes/` | **estender** | troca para `.github/agents/` |
| Perfil do CLI | `internal/config/forge_profiles.go` (`defaultProfiles`, `PermissionArgs`) | `copilot -p {prompt} -n {name} --no-ask-user {permissions}` | **estender** | D4, D5, D6; RN-2 |
| Modelo e esforço por CLI | `forge_profiles.go` (`modelEffortByCommand`) | só `claude`, `agy`, `gemini` | **estender** | entrada `copilot` com `--model` e `--effort` |
| Painel vivo | `internal/pipeline/liveview.go` (`summarizeEvent`) | lê claude, gemini e codex | **estender** | eventos do JSONL do Copilot (fixture do 131-05) |
| Login e limite | `internal/pipeline/agentstate.go` (`HintForCLI`), `usagelimit.go` | dica `gh auth login`; regex genérica | **estender** | D8; mensagens reais do 131-05 |
| Preflight | `internal/pipeline/preflight.go:160` (`agentFiles`) | instalação `npm install -g @github/copilot` | **estender** | cita Node 22+ e o login (D8) |
| Tokens reais | `internal/monitor/transcricao.go` | só transcrição do Claude | **estender** | leitor do JSONL do worker Copilot, se trouxer uso |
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

# 131-02 prompts apontam o agente do papel; instruções citam .github/agents
go test ./internal/scaffold -run '^(TestPromptsApontamAgenteDoPapel|TestCopilotInstructionsCitaAgents)$' -count=1
go test ./cmd/forge-sdd -run '^TestDoctorCopilotConfereAgents$' -count=1

# 131-03 perfil do CLI com flags confirmadas
go test ./internal/config -run '^(TestPerfilCopilotSaidaJSON|TestPerfilCopilotUsaAgente|TestCopilotModeloEEsforco|TestCopilotSemEscolhaArgvIgual)$' -count=1
go test ./internal/pipeline -run '^(TestHintCopilotLogin|TestPreflightCopilotNode22)$' -count=1

# 131-04 roteiro real (sem rede no go test; o script só valida a montagem)
bash -n scripts/copilot-e2e.sh
go test ./scripts -run '^TestCopilotE2EMontaProjetoNoTmp$' -count=1

# 131-06 painel, telemetria e detecções a partir das fixtures gravadas no 131-05
go test ./internal/pipeline -run '^(TestLiveViewCopilotJSONL|TestCopilotLoginAusente|TestCopilotLimiteDeUso)$' -count=1
go test ./internal/monitor -run '^TestUsoDoJSONLCopilot$' -count=1

# negativo: evento desconhecido do Copilot vira nada no painel e texto do modelo sai saneado
go test ./internal/pipeline -list '^TestLiveViewCopilotIgnoraDesconhecidoESaneia$' | grep -x TestLiveViewCopilotIgnoraDesconhecidoESaneia >/dev/null
go test ./internal/pipeline -run '^TestLiveViewCopilotIgnoraDesconhecidoESaneia$' -count=1

# 131-07 Copilot deixa de ser "A CONFIRMAR"
if grep -q 'A CONFIRMAR.*copilot' internal/config/forge_profiles.go; then exit 1; fi

# todos
go vet ./... && go test ./... -count=1
```

**Roteiro real no PC (RN-5), pelo dono:**
- **Com a 130-01 mesclada:** `scripts/forge-dev.sh`; `scripts/sandbox-instalacao.sh um-projeto`; na pasta criada, `scripts/copilot-e2e.sh --forge forge-dev`.
- **Sem a 130:** `go build -o "$TMPDIR/forge-copilot" ./cmd/forge-sdd`; `scripts/copilot-e2e.sh --forge "$TMPDIR/forge-copilot"` (o script cria o projeto em `mktemp -d`, roda `init --yes --agent copilot`, uma spec mínima e `up --builder copilot --reviewer copilot`).
- O script grava a versão do `copilot`, o JSONL bruto do worker e as linhas de login e limite em `$TMPDIR/forge-copilot-e2e/`; o dono revisa e copia as amostras saneadas para `internal/pipeline/testdata/copilot/` (131-05). No VS Code: abrir o projeto, conferir que o seletor lista os agentes e que `/implementar` abre no Builder.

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
Container(pl, "internal/pipeline", "Go", "worker, painel, preflight, detecções")
Container(mon, "internal/monitor", "Go", "uso real a partir do JSONL")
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
W->>C: copilot -p prompt --agent builder --output-format json --no-ask-user
C-->>W: JSONL (ferramentas, resposta, uso)
W->>V: eventos saneados
W->>T: tokens reais ou estimados
```
