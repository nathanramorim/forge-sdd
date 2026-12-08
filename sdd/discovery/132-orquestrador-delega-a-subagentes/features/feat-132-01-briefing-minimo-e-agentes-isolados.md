# feat-132-01: briefing mínimo na rota e agentes escritores isolados

**Iniciativa:** 132-orquestrador-delega-a-subagentes
**Origem:** 132 RN-1, RN-2, RN-4, RN-7, D7 (`plan.md`, onda 1)
**Status:** aprovada em 06/12/2026 (spec mesclada em d3012b8)
**Tamanho:** P
**Depende de:** nenhuma

## Objetivo

O orquestrador não deve ler spec nem código para montar briefing. Esta feature estende `forge pipeline rota` com `--task <sid>` (validado na borda contra a fila, `SEG-01`) para devolver `briefing` com `objetivo` (título da task), `spec` (caminho), `branch`, `base`, `worktree` (sugerido), `ids` (lista do `forge context`) e `devolver` (resumo até 300 caracteres, veredito e hash), limitado a 1.500 bytes e sem conteúdo de arquivo. Atualiza `sdd-operacao/references/orquestrador.md` para usar a saída da rota e reforçar a RN-1 (só `status` e conversa sem delegar). Nos agentes escritores do Claude (`.claude/agents/builder.md` e `pm-architect.md` + templates), acrescenta `isolation: worktree` e `omitClaudeMd: true` (dentro do teto de 420 bytes); `.claude/worktrees/` entra no `.gitignore` do repositório e num `.claude/.gitignore` gerado pelo scaffold, preservando eventual `.claude/.gitignore` do usuário (`shouldPreserve`).

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende `internal/pipeline/roteamento.go`, `cmd/forge-sdd`, templates de `internal/scaffold` e `shouldPreserve`, sem pacote novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/roteamento.go` e `cmd/forge-sdd/` | `Briefing(dir, intencao, sid)` e flag `--task` em `forge pipeline rota` |
| `.agents/skills/sdd-operacao/references/orquestrador.md` (+ template e golden) | troca seção "Briefing" manual pela saída da rota e documenta RN-1 |
| `.claude/agents/builder.md`, `.claude/agents/pm-architect.md` (+ templates e goldens) | `isolation: worktree` e `omitClaudeMd: true` |
| `.gitignore`, `internal/scaffold/templates/agents/claude/.claude/.gitignore.tmpl`, `internal/scaffold/scaffold.go` | `.claude/worktrees/` ignorado; `.claude/.gitignore` do usuário preservado |

## Decisões do projeto aplicadas

- **ADR-0034 D-3:** orquestrador não escreve arquivo versionado, não aprova e não mescla.
- **132 D7 e RN-7:** `isolation: worktree` e `omitClaudeMd: true` apenas em `builder` e `pm-architect`; `reviewer` e `governance` seguem sem `isolation`.
- **ADR-0018 / SEG-02:** `.claude/.gitignore` existente do usuário é preservado por `shouldPreserve`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Tabela de rotas | `internal/pipeline/roteamento.go`, `forge pipeline rota` | papel, modo, isolamento, portão | **estender** | acrescenta `--task` e `briefing` (`DUP-01`) |
| Contexto mínimo por ID | `forge context <task>` (`internal/gate/context.go`) | IDs e rules da task | **reusar** | alimenta `briefing.ids` (`DUP-01`) |
| Preservação no scaffold | `shouldPreserve` (`internal/scaffold/scaffold.go`) | preserva domínio do usuário | **estender** | preserva `.claude/.gitignore` do usuário (`SEG-02`) |
| Agentes do Claude | `.claude/agents/*.md` e templates em `internal/scaffold/templates/agents/claude/` | frontmatter de 420 bytes | **estender** | adiciona `isolation` e `omitClaudeMd` nos escritores |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`DUP-01`, `DUP-02`, `SEG-01`, `SEG-02`, `FLX-08`, `ARQ-11`, `TST-02`, `TST-03`.

Rules: `sdd-reuso-e-duplicacao`, `sdd-seguranca`, `sdd-fluxo-e-portao`, `sdd-arquitetura`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./internal/pipeline -run '^TestBriefingMinimoSoCaminhosEIDs$' -count=1
go test ./cmd/forge-sdd -run '^TestPipelineRotaTaskRecusaInvalida$' -count=1
go test ./internal/scaffold -run '^(TestAgentesEscritoresComIsolationWorktree|TestScaffoldPreservaClaudeGitignoreDoUsuario)$' -count=1
grep -F 'isolation: worktree' .claude/agents/builder.md .claude/agents/pm-architect.md
grep -F 'omitClaudeMd: true' .claude/agents/builder.md .claude/agents/pm-architect.md
grep -F '.claude/worktrees/' .gitignore
# negativo: revisor não ganha worktree e task inválida é recusada
! grep -F 'isolation' .claude/agents/reviewer.md .claude/agents/governance.md || exit 1
go test ./cmd/forge-sdd -list '^TestPipelineRotaTaskRecusaInvalida$' | grep -x TestPipelineRotaTaskRecusaInvalida >/dev/null
go test ./internal/scaffold -count=1
```

**Testes negativos obrigatórios (`TST-03`):** `TestPipelineRotaTaskRecusaInvalida` falha se `--task ../x` ou task fora da fila gerar briefing; `TestBriefingMinimoSoCaminhosEIDs` falha se o briefing passar de 1.500 bytes ou trouxer conteúdo da spec; `TestScaffoldPreservaClaudeGitignoreDoUsuario` falha se `.claude/.gitignore` customizado for sobrescrito.
