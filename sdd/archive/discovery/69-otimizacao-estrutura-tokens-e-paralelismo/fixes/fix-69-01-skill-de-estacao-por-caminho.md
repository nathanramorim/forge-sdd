# fix-69-01 — A skill de estação é chamada pela ferramenta Skill e não existe

**Branch da spec:** `fix/69-01-skill-de-estacao-por-caminho`; **da correção:** uma branch própria, a partir da principal
**Origem:** iniciativa 69, skills por estação (feat-69-06, ADR-0003)
**Tamanho:** `S`
**Status:** `spec` aprovada pelo dono em 29/11/2026, com a ampliação às citações por nome (itens 3 e 4)

## Sintoma

No Claude Code, `Skill(sdd-governanca)` responde `Unknown skill: sdd-governanca`. Relatado por um projeto com o forge 5.3.0-beta.

## Feature Correlacionada

- **Arquivo de origem:** `features/feat-69-06-skills-por-estacao.md`; hoje, os templates em `internal/scaffold/templates/` e o prompt em `internal/pipeline/prompt.go`.
- **Causa-raiz:** as skills `sdd-*` são de núcleo (`scope: core`) e, por decisão, não vão para `.claude/skills`. As instruções as chamam de "skill", mandam "seguir" ou as citam só pelo nome, sem dizer que são arquivos a ler por caminho. No Claude Code, "skill" pelo nome leva à ferramenta Skill, que não as conhece.
- **Trechos que induzem:**
  - `3. **ACT:** siga a skill da estação em .agents/skills/sdd-*` nos templates `CLAUDE.md`, `GEMINI.md`, `AGENTS.md` e `copilot-instructions.md`.
  - `sdd-build/references/implementar.md`: `(skill sdd-governanca)` e `SKILL.md do sdd-build`.
  - `sdd-concepcao/references/nova-feature.md` e `novo-fix.md`: `da skill sdd-concepcao`.
  - `internal/pipeline/prompt.go`: três prompts com `Siga a skill sdd-...`.

### Evidência (29/11/2026, forge 5.3.0-beta instalado, Claude Code 2.1.332)

| Passo | Resultado |
|---|---|
| `forge init` com os quatro agentes em pasta vazia | há `.agents/skills/sdd-*` (5); não há `.claude/skills/` |
| `claude -p` nesse projeto, mandando invocar `Skill` com `sdd-governanca` | `<tool_use_error>Unknown skill: sdd-governanca</tool_use_error>`; nenhuma skill `sdd-*` na lista da sessão |
| `claude -p` com o pedido aberto "siga a skill da estação de Governança" (uma execução) | o agente achou o arquivo com Glob e o leu; **não** invocou a ferramenta |

O erro é certo quando a ferramenta é invocada; a invocação depende do modelo e não ocorreu na única execução aberta.

## Comportamento esperado

1. Os quatro templates de instrução raiz trazem a mesma linha:

   ```text
   3. **ACT:** leia o arquivo da skill em `.agents/skills/sdd-*` (sem a ferramenta Skill), só o do comando.
   ```

2. Para caber no orçamento, a linha `PLAN` dos quatro troca o trecho ``priorize esteira (`forge status`) com`` por `priorize a esteira com`. O comando `forge status` continua no passo `READ-MIN`.
3. As citações por nome viram caminho, com a ordem de ler o arquivo:

   | Arquivo | Passa a dizer |
   |---|---|
   | `implementar.md`, passos 1 e 3 do laço | `.agents/skills/sdd-build/SKILL.md` e `.agents/skills/sdd-governanca/SKILL.md`, "leia o arquivo, sem a ferramenta Skill" |
   | `nova-feature.md` e `novo-fix.md`, item 6 | `.agents/skills/sdd-concepcao/SKILL.md` no lugar de "da skill `sdd-concepcao`" |
   | `worker-job.md`, item 3 | o caminho completo de `sdd-build/SKILL.md` |
   | `sdd-operacao/SKILL.md`, cadeia do fluxo | uma frase: cada `sdd-*` é lida em `.agents/skills/<nome>/SKILL.md`, sem a ferramenta Skill |
   | `internal/pipeline/prompt.go`, três prompts | `Leia e siga o arquivo <caminho> (sem a ferramenta Skill)` |

4. A cópia deste repositório recebe o mesmo texto: `CLAUDE.md`, `GEMINI.md`, `.github/copilot-instructions.md` (linha `ACT`) e as referências correspondentes em `.agents/skills/`. Não há `AGENTS.md` na raiz. Os três arquivos raiz não têm marcador, então a edição é manual.
5. As skills `sdd-*` continuam fora de `.claude/skills` (ADR-0003).

### Templates verificados sem mudança

- `OPENAI.md`: só aponta para `AGENTS.md`.
- `.gemini/system_instructions.md` e `.openai/system_instructions.md`: não citam `sdd-*`.
- Comandos, subagentes, chatmodes e prompts por ferramenta: já dizem ``Consulte `<caminho>` ``.
- `DiscoveryPrompt` (`internal/pipeline/launcher.go`): já cita o caminho.
- `sdd-concepcao/SKILL.md`: está com 2041 de 2048 bytes e não é tocado.
- `internal/scaffold/v50/` e `testdata/legado-50/`: retratam a 5.0 (conferida por sha256) e **não mudam**.

## Orçamento (P-24, 1536 bytes)

Bytes dos templates renderizados com nome de projeto de 50 caracteres e stack `typescript`, o caso do teste existente. Calculados pela substituição do texto nos templates atuais.

| Instrução | Hoje | Depois |
|---|---|---|
| `CLAUDE.md` | 1528 | 1536 |
| `GEMINI.md` | 1527 | 1535 |
| `AGENTS.md` | 1534 | 1530 |
| `copilot-instructions.md` | 1515 | 1511 |

O `CLAUDE.md` fica sem folga: o limite é inclusivo e o teste cobre o caso. Qualquer acréscimo futuro exige corte. O limite não muda (ADR-0032).

## Efeito no `forge update`

| Arquivo do projeto | Efeito |
|---|---|
| Instrução raiz com `<!-- forge-sdd:generated -->` | reescrita com a linha nova; edições do usuário nela se perdem, como já ocorre hoje (observado no `GEMINI.md`) |
| Instrução raiz sem marcador (do usuário) | mantida, com aviso e `<nome>.novo.md` ao lado (observado no `CLAUDE.md`) |
| Sem marcador, idêntica ao template da 5.0 | adotada e reescrita (lido em `instrucao.go`; não reproduzido) |
| `.agents/skills/sdd-*`, comandos e agentes | sempre reescritos |

Quem tem instrução própria recebe a correção nas referências, mas não na linha raiz: precisa copiá-la do `.novo.md`. A nota da versão que levar o fix diz isso e traz a linha. Nenhuma regra de preservação muda.

## Modelo do módulo

**Enxuto** (`ARQ-11`): texto de templates, três textos de prompt em Go, goldens e testes. Sem pacote, comando, flag ou estado novo.

## Decisões do projeto aplicadas

- ADR-0003: `sdd-*` são `scope: core`, não são copiadas para `.claude/skills` nem `.gemini/skills`, e os adaptadores apontam para o arquivo. Mantida (opção aprovada pelo dono).
- ADR-0021: as `sdd-*` seguem como apoio das 3 sessões.
- ADR-0004: os prompts de job do pipeline mudam só no modo de citar a skill.
- ADR-0032: orçamentos inalterados.
- `DUP-10`: fonte única em `.agents/skills/`, sem copiar o corpo.
- `TST-02`: templates e goldens no mesmo PR.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| linha que manda usar a skill | templates de instrução raiz | `siga a skill da estação` nos quatro | **estender** | muda a linha existente |
| cópia para `.claude/skills` | `internal/skills/skills.go` (`Sync`) | ignora `scope: core` | **reusar** sem mudança | ADR-0003 |
| orçamento das instruções | `gate.MaxInstructionBytes`, `budget_test.go` | limite e teste com nome longo | **reusar** | cobre o caso apertado |
| preservação no update | `instrucao.go`, `shouldPreserve` | marcador e `.novo.md` | **reusar** sem mudança | já protege o arquivo do usuário |
| golden do scaffold | `golden_test.go -update` | regenera `testdata/golden/` | **reusar** | `TST-02` |
| ponteiro por caminho | adaptadores de comando e agente | ``Consulte `<caminho>` `` | **reusar** como padrão | mesma forma nas referências |

## Arquivos que toca

- `internal/scaffold/templates/`: `agents/claude/CLAUDE.md.tmpl`, `agents/gemini/GEMINI.md.tmpl`, `agents/openai/AGENTS.md.tmpl`, `.github/copilot-instructions.md.tmpl`; em `.agents/skills/`, `sdd-build/references/{implementar,worker-job}.md.tmpl`, `sdd-concepcao/references/{nova-feature,novo-fix}.md.tmpl`, `sdd-operacao/SKILL.md.tmpl`.
- `internal/scaffold/testdata/golden/`: regenerado.
- `internal/pipeline/prompt.go` e os testes de `internal/scaffold` e `internal/pipeline`.
- Repositório: os arquivos do item 4 e `.agents/skills/sdd-operacao/SKILL.md`.

## Impacto e riscos

- É orientação em texto: reduz o erro, não o impede. Os testes conferem o texto, não o comportamento do modelo.
- "ferramenta Skill" é vocabulário do Claude Code; nas outras ferramentas a frase apenas manda ler o arquivo.
- A linha 6.0 e o PR da iniciativa 126 podem tocar os mesmos templates; quem mesclar depois remede o orçamento.

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`.
IDs: `ARQ-03`, `ARQ-11`, `COD-05`, `DUP-02`, `DUP-06`, `DUP-10`, `SEG-07`, `TST-01`, `TST-02`, `TST-03`, `TST-05`, `FLX-01`, `FLX-06`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
T='^(TestInstrucoesRaizMandamLerSkillPorCaminho|TestUpdateLevaLeituraPorCaminho|TestPromptDeJobMandaLerSkillPorCaminho)$'
[ "$(go test ./internal/scaffold ./internal/pipeline -list "$T" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/scaffold ./internal/pipeline -run "$T" -count=1
go test ./internal/scaffold -run '^(TestGoldenInit|TestInstrucoesRaizComNomeDeProjetoLongoRespeitamOrcamento|TestContextBudget_ConjuntoDeLeituraPorComando|TestScaffoldGeradoPassaNoOrcamentoDoPortao|TestAdaptadoresApontamParaArquivosQueExistem)$' -count=1
for f in CLAUDE.md GEMINI.md .github/copilot-instructions.md; do grep -q 'sem a ferramenta Skill' "$f" || exit 1; done
for d in internal/scaffold/templates/.agents/skills/sdd-build/references/worker-job.md.tmpl .agents/skills/sdd-build/references/worker-job.md; do grep -q '\.agents/skills/sdd-build/SKILL\.md' "$d" || exit 1; done
for d in internal/scaffold/templates/.agents/skills/sdd-operacao/SKILL.md.tmpl .agents/skills/sdd-operacao/SKILL.md; do grep -q 'sem a ferramenta Skill' "$d" || exit 1; done
# negativo: nenhuma instrução volta a citar a skill de estação só pelo nome, nem manda copiá-la para .claude/skills
N='TestSemSkillDeEstacaoCitadaPorNome'
[ "$(go test ./internal/scaffold -list "$N" | grep -o '^Test' | wc -l)" -eq 1 ]
go test ./internal/scaffold -run "$N" -count=1
! grep -rqE 'skill `sdd-[a-z]|[Ss]iga a skill' internal/scaffold/templates .agents/skills internal/pipeline/prompt.go CLAUDE.md GEMINI.md .github/copilot-instructions.md || exit 1
git diff --quiet origin/main -- internal/scaffold/v50 internal/scaffold/testdata/legado-50
go test ./internal/skills -count=1
go vet ./...
go test ./...
```

O que os testes novos conferem:

- `TestInstrucoesRaizMandamLerSkillPorCaminho`: com os quatro agentes e nome longo, cada instrução raiz tem a linha `ACT` exata e até 1536 bytes.
- `TestUpdateLevaLeituraPorCaminho`: o arquivo com marcador recebe a linha; o do usuário fica intacto e o `.novo.md` a traz.
- `TestPromptDeJobMandaLerSkillPorCaminho`: os prompts de build, revisão de spec e revisão de PR trazem o caminho e "sem a ferramenta Skill".
- `TestSemSkillDeEstacaoCitadaPorNome`: no projeto gerado, nenhum `.md` casa com o padrão do critério negativo e não existe `.claude/skills/sdd-*`.

## Fora do escopo

- Check no `forge doctor`.
- Copiar ou gerar `sdd-*` em `.claude/skills` ou rever a ADR-0003.
- Mudar a preservação de arquivos no `update`.
- O `sdd/FLOW.md` citado pelo scaffold e não gerado (apontado no discovery 126).
- Réplica na linha 6.0.
