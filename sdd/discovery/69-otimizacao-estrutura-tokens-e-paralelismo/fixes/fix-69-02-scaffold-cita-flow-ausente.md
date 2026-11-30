# fix-69-02 — O scaffold cita `sdd/FLOW.md` e o `forge init` não o cria

**Branch da spec:** `fix/69-02-scaffold-cita-flow-ausente`; **da correção:** uma branch própria, a partir da principal
**Origem:** iniciativa 69, instruções e skills por estação (feat-69-06, ADR-0003)
**Tamanho:** `S`
**Status:** `spec` aprovada pelo dono em 30/11/2026, com a opção A; entra na 5.3.1-beta

## Sintoma

Em um projeto novo, as instruções raiz e a skill de Operação mandam ao `sdd/FLOW.md`. O arquivo não existe.

## Feature Correlacionada

- **Arquivo de origem:** `features/feat-69-06-skills-por-estacao.md`; a frase das instruções raiz é anterior (feat-01-06, arquivada, commit `5879955`).
- **Causa-raiz:** a feat-01-06 criou `sdd/FLOW.md` só neste repositório e pôs a citação nos templates. Nunca houve template do arquivo. A feat-69-06 manteve a citação ao consolidar instruções e skills.
- **Hoje:** em `internal/scaffold/templates/`, `agents/claude/CLAUDE.md.tmpl`, `agents/gemini/GEMINI.md.tmpl`, `agents/openai/AGENTS.md.tmpl`, `agents/openai/OPENAI.md.tmpl`, `.github/copilot-instructions.md.tmpl` e `.agents/skills/sdd-operacao/SKILL.md.tmpl`.

### Evidência (29/11/2026, binário compilado de `a6df0d8`)

| Passo | Resultado |
|---|---|
| `forge init` com `--agent claude,gemini,openai,copilot` em pasta vazia | `sdd/` sem `FLOW.md` |
| `grep -rn 'FLOW\.md'` no projeto gerado | 6 arquivos: os cinco de instrução e `sdd-operacao/SKILL.md` |
| `forge update` na mesma versão | "Nenhuma atualização necessária"; o arquivo segue ausente |

## Opções comparadas

| Opção | A favor | Contra |
|---|---|---|
| **A. Tirar a citação** (recomendada) | só texto; libera 36 bytes por instrução raiz; não cria arquivo que envelhece; não toca o `sdd/FLOW.md` que a feat-126-19 edita | quem escreveu o próprio `sdd/FLOW.md` perde o ponteiro nas instruções geradas |
| B. Gerar `sdd/FLOW.md` no `init` e no `update` | a citação passa a valer; o do usuário é preservado | sob `sdd/`, `shouldPreserve` cria e nunca atualiza: o texto envelhece (a 126 muda o fluxo) e atualizar pede marcador e código novos; o arquivo daqui é específico deste repositório (3775 bytes) e viraria segunda cópia (`DUP-10`); lido junto no `/discovery`, o conjunto passaria de 23491 para cerca de 27 mil bytes (limite 24576) |
| C. Apontar para `.agents/skills/sdd-operacao/SKILL.md` | mantém um ponteiro | 25 bytes a mais: `CLAUDE.md` com nome longo iria a 1561 (limite 1536) |
| D. Citar só se o arquivo existir | preserva o ponteiro de quem o tem | o render passa a depender do disco; condição e testes novos para um arquivo que o forge não entrega |

**Recomendação: A.** A ordem do fluxo já está na seção `## Pipeline` da skill de Operação e os comandos, nas instruções raiz.

## Comportamento esperado

1. Nos quatro templates com a linha de stack, ela fica só `{{.Project}}: stack {{.Stack}}.` (o formato que `RecoverStack` lê).
2. Em `OPENAI.md.tmpl` sai a frase "Fluxo por feature em `sdd/FLOW.md`."; o ponteiro para `AGENTS.md` fica.
3. Em `sdd-operacao/SKILL.md.tmpl` sai a frase "Fonte do fluxo: `sdd/FLOW.md`.".
4. O forge continua sem criar, alterar ou apagar `sdd/FLOW.md`.
5. A cópia deste repositório (`CLAUDE.md`, `GEMINI.md`, `.github/copilot-instructions.md`, `.agents/skills/sdd-operacao/`) **não muda**: aqui o arquivo existe e a citação é válida.
6. `internal/scaffold/v50/` e `testdata/legado-50/` retratam a 5.0 e não mudam.

## Orçamento (P-24, 1536 bytes por instrução)

Nome de projeto de 50 caracteres e stack `typescript`; "hoje" vem da fix-69-01, "depois" é a subtração.

| Arquivo | Hoje | Depois |
|---|---|---|
| `CLAUDE.md` | 1536 | 1500 |
| `GEMINI.md` | 1535 | 1499 |
| `AGENTS.md` | 1530 | 1494 |
| `copilot-instructions.md` | 1511 | 1475 |
| `sdd-operacao/SKILL.md` (limite 2048) | 1508 | 1477 |

Leitura (projeto `demo`): `/discovery` de 23491 para 23455; Builder de 7466 para 7430.

Simulação de 29/11/2026: com os seis templates alterados e o golden regenerado (depois revertidos), `go test ./...`, `go vet ./...` e a leitura acima passaram. O `-update` cria um `testdata/golden/.gitattributes` que não se versiona e, se ficar, reprova a contagem do golden.

## Efeito no `forge update`

O `update` reescreve os arquivos existentes quando tem versão alvo, e só ela vem de `--upgrade`, `--version` ou da versão escolhida no modo interativo, onde `--upgrade` só pré-seleciona (`runUpdateFlow`, `cmd/forge-sdd/main.go`). Decisão do dono em 30/11/2026: a spec descreve o gatilho real.

Acrescentar agente sozinho não reescreve os arquivos existentes: grava os do agente acrescentado e não toca a skill de Operação. Ressalva do modo interativo sem versão alvo: marcar um agente **já instalado** reinstala os arquivos dele (`scaffold.RunAgents`), então a instrução com marcador sai sem a citação.

Com versão alvo:

| Arquivo do projeto | Efeito |
|---|---|
| Instrução raiz com `<!-- forge-sdd:generated -->` | reescrita sem a citação |
| Instrução raiz do usuário (sem marcador) | intacta, com `<nome>.novo.md` ao lado |
| Sem marcador, idêntica à 5.0 | adotada e reescrita (`instrucao.go`; não reproduzido) |
| `.agents/skills/sdd-operacao/SKILL.md` | reescrita |
| `sdd/FLOW.md` criado pelo usuário | intacto, byte a byte |

A nota da release que levar o fix diz que o forge não cria o arquivo, que instrução própria mantém a citação e que os arquivos existentes só são reescritos com `--upgrade`, `--version` ou a versão escolhida no modo interativo: acrescentar agente sozinho não os reescreve (remarcar no modo interativo um agente já instalado reinstala os arquivos dele).

## Relação com a iniciativa 126

A feat-126-19 edita o `sdd/FLOW.md` deste repositório, que este fix não toca. As feat-126-08 e 09 editam `sdd-operacao`: quem mesclar depois resolve o texto e remede o orçamento. A 126 não deve reintroduzir a citação em template; o teste novo reprova.

## Modelo do módulo

**Enxuto** (`ARQ-11`): seis templates, goldens e testes. Sem código de produção, comando, flag ou estado novo.

## Decisões do projeto aplicadas

- ADR-0003: fonte única nas skills e orçamento das instruções.
- ADR-0021: as `sdd-*` seguem como apoio das 3 sessões.
- ADR-0032: limites inalterados.
- `DUP-10`, `TST-02`: sem segunda cópia do fluxo; templates e goldens no mesmo PR.
- `SEG-02`: preservação do `update` inalterada.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| template do fluxo | `internal/scaffold/templates/sdd/` | nenhum | **não criar** | opção A |
| resumo do fluxo no projeto | `sdd-operacao/SKILL.md.tmpl`, `## Pipeline` | ordem das estações | **reusar** | já gerado e atualizado |
| preservação no update | `instrucao.go`, `shouldPreserve` | marcador e `.novo.md` | **reusar** sem mudança | protege o arquivo do usuário |
| leitura da stack | `recover_stack.go`, `stackProseRe` | casa `stack X.` | **reusar** sem mudança | a frase mantida basta |
| orçamento | `gate.MaxInstructionBytes`, `budget_test.go` | limite e nome longo | **reusar** | cobre o caso apertado |
| golden | `golden_test.go -update` | `testdata/golden/` | **reusar** | `TST-02` |

## Arquivos que toca

- Os seis templates de `## Feature Correlacionada`.
- `internal/scaffold/testdata/golden/`: regenerado.
- `internal/scaffold/`: teste novo. `recover_stack_test.go` mantém o texto antigo (projeto legado).

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`.
IDs: `ARQ-03`, `ARQ-11`, `COD-04`, `COD-05`, `DUP-02`, `DUP-10`, `SEG-02`, `SEG-07`, `TST-01`, `TST-02`, `TST-03`, `TST-05`, `FLX-01`, `FLX-03`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
T='^(TestScaffoldNaoCitaFlowAusente|TestUpdateRemoveCitacaoDoFlow)$'
[ "$(go test ./internal/scaffold -list "$T" | grep -o '^Test' | wc -l)" -eq 2 ]
go test ./internal/scaffold -run "$T" -count=1
go test ./internal/scaffold -run '^(TestGoldenInit|TestInstrucoesRaizComNomeDeProjetoLongoRespeitamOrcamento|TestContextBudget_ConjuntoDeLeituraPorComando|TestScaffoldGeradoPassaNoOrcamentoDoPortao|TestUpdateNaoPerdeDadoDoUsuario|TestRecuperaStackProjetoSoClaude|TestUpgradeDe50)$' -count=1
# negativo: nenhum template ou golden cita o arquivo que o init não cria, e não nasce template dele
! grep -rq 'FLOW\.md' internal/scaffold/templates internal/scaffold/testdata/golden || exit 1
test ! -e internal/scaffold/templates/sdd/FLOW.md.tmpl
test -f sdd/FLOW.md
git diff --quiet origin/main...HEAD -- sdd/FLOW.md CLAUDE.md GEMINI.md .github/copilot-instructions.md .agents/skills/sdd-operacao internal/scaffold/v50 internal/scaffold/testdata/legado-50
go vet ./...
go test ./...
```

O que os testes novos conferem:

- `TestScaffoldNaoCitaFlowAusente`: com os quatro agentes, não há `sdd/FLOW.md`, nenhum `.md` gerado o cita, as instruções mantêm `demo: stack go.` e o `OPENAI.md` ainda aponta para `AGENTS.md`.
- `TestUpdateRemoveCitacaoDoFlow`: instrução com marcador perde a citação; instrução do usuário e `sdd/FLOW.md` próprio ficam byte a byte; o `.novo.md` não cita o arquivo.

## Fora do escopo

- Gerar `sdd/FLOW.md`, ou mudar o deste repositório.
- Os guias `docs/guia-de-configuracao.html` e `docs/guia-forge-sdd.html`, que listam `sdd/FLOW.md` na árvore de arquivos.
- Outras citações a arquivos ausentes vistas no projeto gerado: `sdd/spec/adr/adr-0004-pipeline-multi-sessao.md` (`.forge/LEIA-ME.md`) e `scripts/ci-local.sh` (rule `sdd-fluxo-e-portao.md`).
- Check de links no `forge doctor` e réplica na linha 6.0.
