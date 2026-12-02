# feat-97-07: comando de chat /limpar-worktrees

**Iniciativa:** 97-finalizar-implementacoes-pendentes
**Origem:** `fix-97-02` (`fixes/fix-97-02-up-repete-prompts-e-worktrees.md`), item 9 da Correção (separado da `feat-97-04`, como a seção Split da spec prevê)
**Versão alvo:** 5.3.2
**Status:** ready
**Tamanho:** S
**Depende de:** feat-97-04

## Objetivo

No chat, `/limpar-worktrees` roda `forge pipeline worktree gc --dry-run`, oferece as entradas seguras em AskUserQuestion (multiSelect) e roda `forge pipeline worktree gc --remover <entrada> ...` com as marcadas. Depende do `--remover` da `feat-97-04`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): só templates do scaffold, espelhos no próprio repositório e goldens. Nenhum código Go de domínio; nenhum pacote novo. Segue o padrão do `/doctor` (comando fino que aponta para a referência da `sdd-operacao`).

### Arquivos-alvo

| Arquivo | Linhas | Mudança |
|---|---|---|
| `internal/scaffold/templates/.agents/skills/sdd-operacao/references/limpar-worktrees.md.tmpl` | novo | fluxo: `gc --dry-run`, AskUserQuestion multiSelect só com `[pode remover]`, `gc --remover` com as marcadas; nenhuma entrada segura: avisa e para |
| `internal/scaffold/templates/agents/claude/.claude/commands/limpar-worktrees.md.tmpl` | novo | copia `doctor.md.tmpl:3`, apontando para `references/limpar-worktrees.md` |
| `internal/scaffold/templates/agents/gemini/.gemini/prompts/limpar-worktrees.prompt.md.tmpl` | novo | copia `doctor.prompt.md.tmpl:3` |
| `internal/scaffold/templates/.github/prompts/limpar-worktrees.prompt.md.tmpl` | novo | copia `doctor.prompt.md.tmpl` (frontmatter + `:6`) |
| `internal/scaffold/templates/.agents/skills/sdd-operacao/SKILL.md.tmpl` | `:18` (tabela) | linha `/limpar-worktrees` |
| `internal/scaffold/templates/agents/claude/CLAUDE.md.tmpl` | `:19` | comando na lista |
| `internal/scaffold/templates/agents/gemini/GEMINI.md.tmpl` | `:19` | idem |
| `internal/scaffold/templates/agents/openai/AGENTS.md.tmpl` | `:19` | idem |
| `internal/scaffold/templates/.github/copilot-instructions.md.tmpl` | `:19` | idem |
| `internal/scaffold/templates/sdd/README.md.tmpl` | `:34` | idem |
| `internal/scaffold/templates/sdd/HOWTO.md.tmpl` | `:51` (tabela) | linha do comando |
| Espelhos: `.claude/commands/limpar-worktrees.md`, `.gemini/prompts/limpar-worktrees.prompt.md`, `.github/prompts/limpar-worktrees.prompt.md`, `.agents/skills/sdd-operacao/references/limpar-worktrees.md`, `.agents/skills/sdd-operacao/SKILL.md`, `CLAUDE.md` (`:17`), `GEMINI.md` | novos/linha da lista | espelho do repositório |
| `internal/scaffold/testdata/golden/**` | gerados | goldens novos e atualizados (`TST-02`) |
| `internal/scaffold/*_test.go` | novo | `TestScaffoldGeraLimparWorktrees` |

## Decisões do projeto aplicadas

- Regra do dono (fix-106-07): toda decisão é componente de ask; a escolha dos worktrees no chat usa AskUserQuestion multiSelect.
- `ARQ-06`: o chat chama `forge pipeline worktree gc`; nenhum subcomando de topo.
- `DUP-01`: a referência não reimplementa a regra de segurança; só oferece o que o `gc --dry-run` marca como `[pode remover]`.
- `TST-02`: templates novos e alterados atualizam goldens no mesmo PR.
- `COD-05`: textos em pt-BR, sem travessão longo.
- Risco R3 da spec: se `TestAdaptadoresEInstrucoesRaizRespeitamOrcamento` (`internal/scaffold/budget_test.go:68`, `maxInstructionBytes` em `:101`) estourar, encurtar a linha de comandos, não subir o limite.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Padrão de comando de operação | `internal/scaffold/templates/agents/claude/.claude/commands/doctor.md.tmpl`, `.gemini/prompts/doctor.prompt.md.tmpl`, `.github/prompts/doctor.prompt.md.tmpl` | comando fino que aponta para a referência | reusar | Copiar o padrão para `/limpar-worktrees` |
| Referências da `sdd-operacao` | `internal/scaffold/templates/.agents/skills/sdd-operacao/references/` | nenhuma de limpeza de worktrees | criar | `limpar-worktrees.md.tmpl` |
| Listas de comandos | `CLAUDE.md.tmpl:19`, `GEMINI.md.tmpl:19`, `AGENTS.md.tmpl:19`, `copilot-instructions.md.tmpl:19`, `sdd/README.md.tmpl:34`, `sdd/HOWTO.md.tmpl:51` | lista fixa | estender | Acrescentar o comando dentro do orçamento |
| CLI de remoção sem TTY | `cmd/forge-sdd/worker.go` (`gc --remover`, `feat-97-04`) | entregue pela 97-04 | reusar | O chat só chama a CLI |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-06`, `ARQ-11`, `COD-04`, `COD-05`, `DUP-01`, `DUP-02`, `TST-01`, `TST-02`, `TST-05`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/scaffold/... -count=1 -run 'TestScaffoldGeraLimparWorktrees|TestGoldenInit|TestAdaptadoresEInstrucoesRaizRespeitamOrcamento|TestAdaptadoresApontamParaArquivosQueExistem'
test -f .claude/commands/limpar-worktrees.md && test -f .agents/skills/sdd-operacao/references/limpar-worktrees.md
grep -q '/limpar-worktrees' CLAUDE.md internal/scaffold/templates/agents/claude/CLAUDE.md.tmpl
grep -q 'gc --remover' internal/scaffold/templates/.agents/skills/sdd-operacao/references/limpar-worktrees.md.tmpl
go vet ./...
go test ./... -count=1
```

**Teste negativo (`TST-03`):** `TestScaffoldGeraLimparWorktrees` confere que o `init` gera o comando e a referência para cada agente ativo e que um agente desligado não recebe o arquivo dele.
