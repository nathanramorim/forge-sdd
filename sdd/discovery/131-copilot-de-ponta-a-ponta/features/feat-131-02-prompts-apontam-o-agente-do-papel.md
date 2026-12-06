# feat-131-02: os prompts apontam o agente do papel e as instruções viram ponteiro

**Iniciativa:** 131-copilot-de-ponta-a-ponta
**Origem:** 131 D10, RN-7; Problema 1 (`plan.md`, onda 1)
**Status:** aprovada em 06/12/2026 (spec mesclada em 8838910)
**Tamanho:** M
**Depende de:** feat-131-01

## Objetivo

Dos 17 prompts do Copilot, 16 usam `agent: agent` e o `constitution.prompt.md` não tem frontmatter. Esta feature faz cada prompt abrir no agente do papel (`/implementar` no `builder`, `/revisar` no `reviewer`, `/discovery` e `/constitution` no `specifier` etc.; sem papel claro fica `agent`). O `copilot-instructions.md` gerado vira ponteiro de até 400 bytes para o `AGENTS.md`, que passa a ser gerado também para o Copilot com o ciclo de hoje (D10). Com `AGENTS.md` da pessoa (sem o marcador do forge), o `copilot-instructions.md` segue completo (RN-7). O `doctor` passa a conferir `.github/agents/`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): templates e regra de instrução em `internal/scaffold`; `cmd/forge-sdd/doctor.go` só exibe (`ARQ-01`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/scaffold/templates/.github/prompts/*.prompt.md.tmpl` (17) | `agent: <agente do papel>`; `constitution` ganha `description` e `agent` |
| `internal/scaffold/templates/.github/copilot-instructions.md.tmpl` | ponteiro de até 400 bytes para `AGENTS.md`, sem citar `.github/chatmodes/` |
| `internal/scaffold/instrucao.go` | `instrucaoAgentFiles[copilot]` inclui `AGENTS.md`; hash do template novo; sem marcador no `AGENTS.md`, gera o `copilot-instructions.md` completo |
| `cmd/forge-sdd/doctor.go` | linha do Copilot confere também `.github/agents/` |
| `internal/scaffold/testdata/golden/`, testes de `scaffold` e de `cmd/forge-sdd` | goldens e testes nomeados abaixo |

### Tabela de papéis (fonte única no teste `TestPromptsApontamAgenteDoPapel`)

`implementar`, `implement`, `proxima-feature`, `toca-ai` → `builder`; `revisar` → `reviewer`; `discovery`, `constitution` → `specifier`; `split-features`, `nova-feature`, `novo-fix` → `planner`; `archive` → `archivist`; `upgrade-sdd` → `migrator`; os demais (`status`, `doctor`, `inbox`, `limpar-worktrees`, `tutorial`) → `agent`. O Builder pode ajustar um nome se o agente não existir em `.github/agents/`, registrando no PR.

## Decisões do projeto aplicadas

- **131 D10 e RN-7:** ponteiro curto; arquivo da pessoa nunca é sobrescrito.
- **ADR-0018 e ADR-0025:** `IsGeneratedInstrucao` decide o que é do forge (`DUP-06`).
- **Lição (97):** instruções raiz têm orçamento; depois de rebase, rodar `go test ./internal/scaffold` inteiro antes do push.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Prompts do Copilot | `internal/scaffold/templates/.github/prompts/` | 17 `.prompt.md`: 16 com `agent: agent`, `constitution` sem frontmatter | **estender** | apontam o agente do papel |
| Instruções do Copilot | `templates/.github/copilot-instructions.md.tmpl` (1.379 bytes) | mesmo ciclo do `CLAUDE.md`, cita `.github/chatmodes/` | **estender** | vira ponteiro (D10) |
| `AGENTS.md` gerado | `internal/scaffold/instrucao.go:56` (`instrucaoAgentFiles`, `IsGeneratedInstrucao`) | gerado só para `openai` | **reusar** | entra na lista do `copilot` (`DUP-01`) |
| Checagem do Copilot no doctor | `cmd/forge-sdd/doctor.go:152` | confere só `copilot-instructions.md` | **estender** | acrescenta `.github/agents/` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-03`, `DUP-01`, `SEG-02`, `COD-05`, `TST-02`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/scaffold -run '^(TestPromptsApontamAgenteDoPapel|TestConstitutionPromptTemFrontmatter|TestCopilotInstructionsPonteiroCurto|TestCopilotGeraAgentsMd|TestCopilotInstructionsCompletoComAgentsMdDaPessoa)$' -count=1
test "$(ls internal/scaffold/templates/.github/prompts/*.prompt.md.tmpl | wc -l)" -eq 17
go test ./cmd/forge-sdd -run '^TestDoctorCopilotConfereAgents$' -count=1
# negativo: com AGENTS.md da pessoa, o copilot-instructions.md não vira ponteiro
go test ./internal/scaffold -list '^TestCopilotInstructionsCompletoComAgentsMdDaPessoa$' | grep -x TestCopilotInstructionsCompletoComAgentsMdDaPessoa >/dev/null
go test ./internal/scaffold -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestCopilotInstructionsCompletoComAgentsMdDaPessoa` falha se, com um `AGENTS.md` sem o marcador do forge, o scaffold sobrescrever esse arquivo ou gerar o ponteiro. `TestCopilotInstructionsPonteiroCurto` falha se o arquivo gerado passar de 400 bytes ou não citar `AGENTS.md`.
