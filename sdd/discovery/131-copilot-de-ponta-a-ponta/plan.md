# Plano: 131 GitHub Copilot de ponta a ponta

Menor impacto primeiro: a onda 1 só troca templates do VS Code e encurta instruções; a onda 2 muda o perfil do CLI só com flags confirmadas na documentação; a onda 3 prova tudo num teste real e só então liga o `--agent` e tira o "A CONFIRMAR". São 6 tasks (131-06 adiada, ver "Fora / depois"); cada task deixa `go vet ./...` e `go test ./...` verdes e pode ser revertida sozinha.

## Onda 1: VS Code no formato atual
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 131-01 | os 10 chatmodes viram `.github/agents/<nome>.agent.md` com `name` e `description`, sem `tools` (D2) e sem `handoffs` (D3); `update` remove os `.chatmode.md` idênticos ao template anterior e avisa dos editados (estende `PlanObsoleteAgentArtifacts`); orçamento do gate passa a `.github/agents/*.md`; goldens | `internal/scaffold/templates/.github/agents/`, `internal/scaffold/migrate.go`, `internal/scaffold/scaffold.go`, `internal/gate/gate.go`, `internal/scaffold/testdata/golden/` e testes | nenhuma | `SEG-02`, `TST-02`, `TST-03`; `sdd-codigo-e-testes` |
| 131-02 | os 17 prompts com `agent: <agente do papel>` (`/implementar` → `builder`, `/revisar` → `reviewer`, `/discovery` e `/constitution` → `specifier` etc.; sem papel claro fica `agent`); `constitution.prompt.md` ganha o frontmatter que falta (`description` e `agent`); `copilot-instructions.md` vira ponteiro de até 400 bytes para `AGENTS.md`, gerado também para o Copilot com o ciclo de hoje; com `AGENTS.md` da pessoa, o `copilot-instructions.md` segue completo (D10, RN-7); `doctor` confere `.github/agents/` | `internal/scaffold/templates/.github/prompts/`, `templates/.github/copilot-instructions.md.tmpl`, `internal/scaffold/instrucao.go` (`instrucaoAgentFiles`, hash), `cmd/forge-sdd/doctor.go`, goldens e testes | 131-01 | `ARQ-01`, `DUP-01`, `SEG-02`, `TST-02`, `COD-05` |

## Onda 2: perfil do CLI com flags confirmadas
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 131-03 | perfil `copilot`: `Args` = `-p {prompt} -n {name} --no-ask-user --no-custom-instructions --output-format json {permissions} {model} {effort}`; `InteractiveArgs` com `--no-custom-instructions` (D5, D9; sem `--agent`, D4); `modelEffortByCommand["copilot"]` com `--model` e `--effort` (`low` a `max`) (D6); **migração do `forge.json`:** `Profile()` troca o perfil `copilot` gravado idêntico ao padrão antigo pelo novo e só avisa quando foi editado (mesmo caminho do gemini em `forge_profiles.go:184-193`); dica de login e de instalação com Node 22+ (D8) | `internal/config/forge_profiles.go`, `internal/pipeline/agentstate.go`, `internal/pipeline/preflight.go` e testes | nenhuma | `SEG-01`, `SEG-03`, `TST-03`, `TST-04` |

## Onda 3: prova real, `--agent` e "A CONFIRMAR"
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| 131-04 | `scripts/copilot-e2e.sh --forge <binário>`: cria projeto em `mktemp -d` (ou usa a pasta do sandbox da 130-01), `init --yes --agent copilot`, spec mínima, `up --builder copilot --reviewer copilot` com e sem tmux; grava versão do CLI, JSONL bruto e saída de erro em `$TMPDIR/forge-copilot-e2e/`; nunca grava token | `scripts/copilot-e2e.sh`, `scripts/*_test.go` | 131-03; usa a 130-01 se mesclada | `SEG-02`, `SEG-03`, `TST-04` |
| 131-05 | **execução pelo dono** do roteiro no PC e no VS Code; confere no JSONL se há tokens e se algum evento `result` confundiria `ParseJobUsage`; testa `--agent builder` à mão; amostras saneadas (sem e-mail, token ou caminho pessoal) em `internal/pipeline/testdata/copilot/`; versão do CLI e resultado no `status.md` | `internal/pipeline/testdata/copilot/`, `sdd/discovery/131-*/status.md` | 131-04 | `SEG-08`, `FLX-01` |
| 131-07 | perfil ganha `--agent {agent}` em `Args` (D4, confirmado na 131-05), com a mesma migração da 131-03; tira o "A CONFIRMAR" do Copilot em `forge_profiles.go`; ADR curta que substitui a linha do Copilot da ADR-0005; `docs/pipeline.md` e `.forge/LEIA-ME.md` com o Copilot | `internal/config/forge_profiles.go`, `sdd/spec/adr/`, `docs/pipeline.md`, templates do `.forge` e testes | 131-05 | `FLX-05`, `COD-05`, `TST-03` |

## Fatias e validação
- Cada task roda o trecho dela no bloco de `criteria.md`.
- **131-05 é humana** (login e conta do dono); a esteira não a reivindica. Se o `--agent` falhar no teste, a 131-07 sai sem ele (D4 "se não").
- **Antes de qualquer beta:** roteiro real verde (RN-5). Publicar é do dono.
- **Release:** onda 1 cabe numa beta sozinha; onda 2 em outra; onda 3 fecha com a 131-07.
- **Reversão:** `git revert` do PR da task; o perfil `copilot` gravado idêntico ao novo padrão volta ao antigo pelo mesmo caminho de migração.

## Fora / depois
- **131-06 (adiada):** painel lendo o JSONL do Copilot, tokens reais na telemetria e regex de login ausente e limite de uso com as mensagens reais. Só entra se a 131-05 confirmar que o JSONL traz tokens. Ponto de extensão: `internal/monitor/usage.go` (`ParseJobUsage`, `ReadJobUsage`, chamados em `cmd/forge-sdd/worker.go:100`), decisão **estender**; o painel em `internal/pipeline/liveview.go` (`summarizeEvent`).
- Copilot cloud agent (D7); `.instructions.md` com `applyTo`; Agent Skills do VS Code; chatmodes em `.gemini/skills/`.
