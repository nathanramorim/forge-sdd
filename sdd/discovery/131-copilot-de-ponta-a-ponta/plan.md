# Plano: 131 GitHub Copilot de ponta a ponta

Menor impacto primeiro: a onda 1 só troca templates do VS Code (o formato mudou); a onda 2 muda o perfil do CLI só com flags confirmadas na documentação; a onda 3 prova tudo num teste real e só então lê o JSONL e tira o "A CONFIRMAR". No máximo 7 tasks por onda; cada task deixa `go vet ./...` e `go test ./...` verdes e pode ser revertida sozinha.

## Onda 1: VS Code no formato atual
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 131-01 | os 10 chatmodes viram `.github/agents/<nome>.agent.md` com `name` e `description`, sem `tools` (D2) e sem `handoffs` (D3); `update` remove os `.chatmode.md` idênticos ao template anterior e avisa dos editados (estende `PlanObsoleteAgentArtifacts`); orçamento do gate passa a `.github/agents/*.md`; goldens | `internal/scaffold/templates/.github/agents/`, `internal/scaffold/migrate.go`, `internal/scaffold/scaffold.go`, `internal/gate/gate.go`, `internal/scaffold/testdata/golden/` e testes | nenhuma | `SEG-02`, `TST-02`, `TST-03`; `sdd-codigo-e-testes` |
| 131-02 | prompts com `agent: <agente do papel>` (`/implementar` → `builder`, `/revisar` → `reviewer`, `/discovery` → `specifier` etc.; sem papel claro fica `agent`); `copilot-instructions.md` cita `.github/agents/`; `doctor` confere `.github/agents/` e avisa instruções duplicadas (D9) | `internal/scaffold/templates/.github/prompts/`, `templates/.github/copilot-instructions.md.tmpl`, `internal/scaffold/instrucao.go` (hash), `cmd/forge-sdd/doctor.go`, goldens e testes | 131-01 | `ARQ-01`, `TST-02`, `COD-05` |

## Onda 2: perfil do CLI com flags confirmadas
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 131-03 | perfil `copilot`: `-p {prompt} -n {name} --agent {agent} --no-ask-user --output-format json {permissions} {model} {effort}` (D4, D5); `modelEffortByCommand["copilot"]` com `--model` e `--effort` (`low` a `max`) (D6); `forge.json` antigo recebe os marcadores pelo aviso já existente de `MissingModelMarkers`; dica de login e de instalação com Node 22+ (D8) | `internal/config/forge_profiles.go`, `internal/pipeline/agentstate.go`, `internal/pipeline/preflight.go` e testes | 131-01 (o `--agent` precisa dos `.agent.md`) | `SEG-01`, `SEG-03`, `TST-03`, `TST-04` |

## Onda 3: prova real e leitura do JSONL
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 131-04 | `scripts/copilot-e2e.sh --forge <binário>`: cria projeto em `mktemp -d` (ou usa a pasta do sandbox da 130), `init --yes --agent copilot`, spec mínima, `up --builder copilot --reviewer copilot` com e sem tmux; grava versão do CLI, JSONL bruto e saída de erro em `$TMPDIR/forge-copilot-e2e/`; nunca grava token | `scripts/copilot-e2e.sh`, `scripts/*_test.go` | 131-03; usa a 130-01 se mesclada | `SEG-02`, `SEG-03`, `TST-04` |
| 131-05 | **execução pelo dono** do roteiro no PC e no VS Code; amostras saneadas (sem e-mail, token ou caminho pessoal) em `internal/pipeline/testdata/copilot/`; versão do CLI e resultado no `status.md` | `internal/pipeline/testdata/copilot/`, `sdd/discovery/131-*/status.md` | 131-04 | `SEG-08`, `FLX-01` |
| 131-06 | `summarizeEvent` lê os eventos do JSONL do Copilot (ignora o desconhecido, saneia o texto); uso real do job a partir do JSONL quando houver (senão estima, com aviso); regex de login ausente e limite de uso com as mensagens reais | `internal/pipeline/liveview.go`, `internal/pipeline/agentstate.go`, `internal/pipeline/usagelimit.go`, `internal/monitor/` e testes | 131-05 | `SEG-08`, `FLX-08`, `TST-03` |
| 131-07 | tira o "A CONFIRMAR" do Copilot em `forge_profiles.go`; ADR curta que substitui a linha do Copilot da ADR-0005; `docs/pipeline.md` e `.forge/LEIA-ME.md` com o Copilot | `internal/config/forge_profiles.go`, `sdd/spec/adr/`, `docs/pipeline.md`, templates do `.forge` | 131-05, 131-06 | `GOV-01`, `COD-05` |

## Fatias e validação
- Cada task roda o trecho dela no bloco de `criteria.md`.
- **131-05 é humana** (login e conta do dono); a esteira não a reivindica. Se o JSONL não trouxer tokens, a 131-06 entrega só o painel e as detecções, e a telemetria segue estimada.
- **Antes de qualquer beta:** roteiro real verde (RN-5). Publicar é do dono.
- **Release:** onda 1 cabe numa beta sozinha; onda 2 em outra; onda 3 fecha com a 131-07.
- **Reversão:** `git revert` do PR da task; a 131-03 volta ao perfil antigo sem migrar `forge.json`.

## Fora do plano
Copilot cloud agent (D7); `.instructions.md` com `applyTo`; Agent Skills do VS Code; chatmodes em `.gemini/skills/`.
