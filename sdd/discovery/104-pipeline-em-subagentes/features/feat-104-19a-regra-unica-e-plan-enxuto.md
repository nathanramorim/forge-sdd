# feat-104-19a: regra única "Quem executa" e PLAN enxuto

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-19` (`fixes/fix-104-19-agente-executa-sozinho.md`), seções "Regra única" e "Instruções raiz" do Desenho
**Versão alvo:** 5.3.3-beta
**Status:** review
**Tamanho:** P
**Depende de:** nenhuma

## Objetivo

O agente só devolve ao humano o que exige o humano. A regra "Quem executa" ganha uma casa só, `.agents/rules/sdd-fluxo-e-portao.md`, no lugar da linha "Modo de trabalho" (que mandava só oferecer workers se a pessoa pedisse). O passo 2 (PLAN) das instruções raiz deixa de gerar uma pergunta por comando, sem aumentar o tamanho dos arquivos (orçamento `MaxInstructionBytes` = 1536). Skills e agentes que repetiam a regra passam a apontar para ela.

## Modelo do módulo

**Enxuto** (`ARQ-11`): só instruções (rule, instruções raiz, agentes, `toca-ai`), os templates espelho, os goldens e testes em `internal/scaffold`. Nenhum código de produção muda; não há domínio nem `cmd/` novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `.agents/rules/sdd-fluxo-e-portao.md:11` e `internal/scaffold/templates/.agents/rules/sdd-fluxo-e-portao.md.tmpl` | "Modo de trabalho" vira **Quem executa:** (texto-alvo abaixo) |
| `internal/scaffold/templates/agents/claude/CLAUDE.md.tmpl`, `agents/gemini/GEMINI.md.tmpl`, `agents/openai/AGENTS.md.tmpl`, `.github/copilot-instructions.md.tmpl`, `agents/gemini/.gemini/system_instructions.md.tmpl`, `agents/openai/.openai/system_instructions.md.tmpl` | passo 2 novo; linha de planejamento encurtada |
| `CLAUDE.md`, `GEMINI.md`, `.github/copilot-instructions.md` (do repositório) | mesmas duas linhas |
| `.claude/agents/*.md` e `internal/scaffold/templates/agents/claude/.claude/agents/*.md.tmpl` | onde repetem "pergunte/aguarde" ou "outras sessões", apontam para a rule |
| `.agents/skills/sdd-operacao/references/toca-ai.md:10-13`, `.claude/commands/toca-ai.md` e templates | a regra "nunca mande a pessoa rodar algo" passa a citar a rule |
| `internal/scaffold/testdata/golden/**` | goldens dos templates tocados (`TST-02`) |
| `internal/scaffold/*_test.go` | os três testes novos dos critérios |

### Texto-alvo da rule (o Builder pode ajustar a redação, mantendo os itens)

> **Quem executa:** o agente só devolve ao humano o que exige o humano: login interativo (`gh auth login`, `gh auth refresh -s workflow`), decisão de produto, Aprovação da spec, [Seguir], [Continuar], merge ou `gh pr ready`, e ação bloqueada por permissão. O resto ele executa, verifica e relata, por exemplo: `gh auth setup-git`, subir o worker (`forge worker --role builder --once` em segundo plano, ou subagentes no modo chat), `forge gate`, `gh pr create --draft`. Nunca mande abrir outro terminal nem rodar `forge up`. Com worker ativo, só acompanhe o job.

### Instruções raiz

- Passo 2: `2. **PLAN:** só pergunte em produto, gate humano ou ação irreversível; execute o resto.`
- Compensação: `- Respostas de planejamento até 500 tokens; o detalhe vai para as skills.` vira `- Planejamento até 500 tokens.` (ou o equivalente de cada template). O tamanho líquido não cresce em nenhum template, inclusive com o nome de projeto longo do teste de orçamento.

## Decisões do projeto aplicadas

- `FLX-01`: Aprovação da spec, [Seguir], [Continuar], `gh pr ready` e merge continuam do humano; a regra só tira a pergunta desnecessária, e o teste `TestRegraQuemExecutaPreservaGatesHumanos` prova isso.
- `DUP-01`: a regra tem uma casa só (a rule); skills, agentes, `toca-ai` e instruções raiz apontam para ela (`TestRegraQuemExecutaTemCasaUnica`).
- `ADR-0004` e `ADR-0015`: o worker em Go é dono do laço; no chat o agente orquestra subagentes. A regra só diz quem dispara.
- `ADR-0026 D-4`: correção do sistema só com confirmação e terminal; a regra não autoriza `gh auth login` nem `refresh`.
- `P-24` / `MaxInstructionBytes` = 1536 (`internal/gate/gate.go:793`): as instruções raiz não crescem.
- `TST-02`: template alterado atualiza o golden no mesmo PR.
- `COD-05`: pt-BR, sem travessão longo.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Linha de modo de trabalho | `.agents/rules/sdd-fluxo-e-portao.md:11` e template | "Só ofereça workers se a pessoa pedir" | estender | A rule já é a casa do fluxo; a linha vira "Quem executa" |
| Regra "nunca mande a pessoa rodar algo" | `.agents/skills/sdd-operacao/references/toca-ai.md:10-13` | só vale no `/toca-ai` | reusar | O texto vira modelo da regra geral; o `toca-ai` passa a apontar para a rule |
| Passo PLAN das instruções raiz | `CLAUDE.md:7`, `GEMINI.md:7`, `.github/copilot-instructions.md:7` e 6 templates | "aguarde confirmação e pergunte se vai para um subagente" | estender | Mesma linha, texto novo de igual tamanho |
| Orçamento das instruções raiz | `internal/gate/gate.go:793`, `TestInstrucoesRaizComNomeDeProjetoLongoRespeitamOrcamento` | 1536 bytes; CLAUDE.md.tmpl com 1450, 1528 com nome longo | reusar | O teste existente prova que nada cresce |
| Agentes do Claude | `.claude/agents/*.md` e templates | repetem a orientação de parar | estender | Passam a citar a rule em vez de repetir (`DUP-01`) |
| Testes de golden | `internal/scaffold` `TestGoldenInit` | existe | reusar | Goldens atualizados no mesmo PR |
| Testes da regra | `internal/scaffold` | não há teste de casa única nem de gates preservados | criar | Os três testes novos dos critérios |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-01`, `DUP-01`, `DUP-02`, `ARQ-11`, `COD-05`, `TST-01`, `TST-02`, `TST-03`, `GOV-01`.

Rules: `sdd-fluxo-e-portao`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
grep -F '**Quem executa:**' .agents/rules/sdd-fluxo-e-portao.md
grep -F '**Quem executa:**' internal/scaffold/templates/.agents/rules/sdd-fluxo-e-portao.md.tmpl
grep -F 'gh auth setup-git' .agents/rules/sdd-fluxo-e-portao.md
# negativo: a frase antiga que proibia oferecer workers sai
! grep -F 'Só ofereça workers se a pessoa pedir' .agents/rules/sdd-fluxo-e-portao.md internal/scaffold/templates/.agents/rules/sdd-fluxo-e-portao.md.tmpl
grep -F 'só pergunte em produto, gate humano ou ação irreversível' CLAUDE.md internal/scaffold/templates/agents/claude/CLAUDE.md.tmpl
! grep -F 'aguarde confirmação e pergunte se vai para um subagente' CLAUDE.md GEMINI.md .github/copilot-instructions.md
go test ./internal/scaffold -list 'TestInstrucoesRaizPlanPerguntaSoNoNecessario' | grep -F 'TestInstrucoesRaizPlanPerguntaSoNoNecessario'
go test ./internal/scaffold -run 'TestInstrucoesRaizPlanPerguntaSoNoNecessario' -count=1
# negativo: a regra única tem uma casa só (DUP-01); skills e agentes não a duplicam
go test ./internal/scaffold -list 'TestRegraQuemExecutaTemCasaUnica' | grep -F 'TestRegraQuemExecutaTemCasaUnica'
go test ./internal/scaffold -run 'TestRegraQuemExecutaTemCasaUnica' -count=1
# negativo: o gate humano continua exigido (Aprovação da spec, [Continuar], merge do dono)
go test ./internal/scaffold -list 'TestRegraQuemExecutaPreservaGatesHumanos' | grep -F 'TestRegraQuemExecutaPreservaGatesHumanos'
go test ./internal/scaffold -run 'TestRegraQuemExecutaPreservaGatesHumanos' -count=1
# negativo: o orçamento de 1536 bytes continua valendo, inclusive com nome longo
go test ./internal/scaffold -run 'TestInstrucoesRaiz' -count=1
for f in CLAUDE.md GEMINI.md .github/copilot-instructions.md; do test "$(wc -c < "$f")" -le 1536; done
go test ./internal/scaffold -run 'TestGoldenInit' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestRegraQuemExecutaTemCasaUnica` falha se a frase "Nunca mande abrir outro terminal" aparecer em qualquer skill, agente ou instrução raiz fora da rule; `TestRegraQuemExecutaPreservaGatesHumanos` falha se a rule deixar de citar Aprovação da spec, [Continuar] e merge como do humano.
