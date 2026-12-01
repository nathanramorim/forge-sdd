# fix-106-41 — O ciclo de aprendizado não fecha

**Branch da spec:** `fix/106-41-ciclo-de-aprendizado` (só spec; o código vai numa branch por feature, pelo Builder)
**Origem:** PRs #333 a #347 (2026-11-30 e 2026-12-01); lições por regra entregues pela 106 (task 1.2, `sdd/memory/licoes/`)
**Alvo:** 5.3.4-beta
**Tamanho:** `L` (quatro features)
**Status:** `split-feito` (features `feat-106-41a` a `feat-106-41d`)
**Aprovação da spec:** aprovada ([Seguir] do dono em 2026-12-01, com as 4 recomendações; o P-27 só avisa no início)

## Problema

A 106 entregou as peças do ciclo de aprendizado: `forge lessons add` grava em `sdd/memory/lessons.md` e em `sdd/memory/licoes/<REGRA>.md`, o Builder e a Governança leem o `lessons.md`, e `forge skills propose`/`approve` existem para o fim de onda (`GOV-03`, `DUP-05`). Na prática o ciclo não fecha, porque **todo passo depende de um agente lembrar de fazer**:

1. O reviewer e a Governança acharam o mesmo tipo de problema várias vezes (descrição de PR fora do template em #333 e #334, ADR desatualizada no #333, orçamento de 1536 bytes estourado no #335). Nenhum chamou `forge lessons add`. As lições só entraram porque o Líder as escreveu à mão no release (#338). Na primeira tentativa, o texto passou do limite de 2 KB do `lessons.md`.
2. Todos os pareceres vieram com `candidate_skill: null` e o passo de fim de onda nunca rodou. Mesmo assim, "rebase de features paralelas com conflito no `history.md`" aconteceu quatro vezes.
3. As lições chegaram aos builders porque o Líder as repetiu nos prompts. O `lessons.md` é aparado por tamanho, e o `forge context <task>` não traz as lições das regras da task.

## Feature Correlacionada

- **Arquivos de origem:** `cmd/forge-sdd/lessons.go` (task 1.2 da 106), `cmd/forge-sdd/skills.go` e `internal/skills/skills.go` (Auto-Skills, `GOV-03`), `internal/harness/parecer.go` (contrato do parecer, task 1.1 da 106), `internal/queue/registro.go` (fix-106-40) e `internal/pipeline/review.go` (`persistVerdict`), `internal/gate/gate.go` (P-24).
- **Causa-raiz:** nenhum desses pontos é disparado pelo Go. (a) O achado não tem identidade estável: `Retorno` tem `regra` e texto livre, então "mesma classe de achado" depende de julgamento, e a skill manda o agente "registrar lições", sem dizer quando. (b) `candidate_skill` é preenchido pelo LLM, que não vê os pareceres anteriores, e `S-07` ("terceira repetição") exige memória que a sessão não tem. (c) Os achados mais repetidos (template do PR, `### Versão` no `history.md`, orçamento depois do rebase) são checáveis por máquina, mas viraram texto de lição. O P-24 trata `CLAUDE.md` e `AGENTS.md` do projeto como aviso (`managed=false`), e nada roda a medição depois de um rebase.
- **Evidência:** `git log -3 -- sdd/memory/lessons.md` mostra só commits de release e archive (`5572937`, `ad0e1da`, `35c3aad`). Nenhum dos 18 pareceres versionados em `sdd/discovery/*/verdicts/` tem `candidate_skill`. As 5 lições atuais têm a mesma referência (`fix-97-02`), escrita pelo Líder.

## Correção proposta

### A. Assinatura do achado e lição na repetição (melhoria 1)

1. **Campo novo no achado:** `padrao` (opcional, slug `^[a-z0-9]+(-[a-z0-9]+){0,5}$`, até 48 caracteres). A **assinatura** é `<regra>/<padrao>`, por exemplo `FLX-03/pr-fora-do-template`. Um achado sem `padrao` continua válido (compatível com os pareceres antigos), mas não conta para repetição.
2. **Vocabulário reaproveitado:** `forge lessons padroes [--rule <ID>] [--json]` lista as assinaturas já vistas, com contagem de features e se já há lição. O reviewer roda isso antes do parecer e **reusa** o slug quando a classe é a mesma. Só cria slug novo quando a classe é nova.
3. **Repetição determinística:** ao registrar um parecer, o Go confere cada achado com `padrao` e `classificacao` `violacao` ou `duvida`. O achado é **repetido** quando a mesma assinatura aparece (a) num parecer de **outra feature** em `sdd/discovery/*/verdicts/*.json` ou `verdicts/historico/*.json`, ou (b) numa entrada de `sdd/memory/licoes/<regra>.md` marcada com ela. Rodadas da mesma feature contam como uma só ocorrência.
4. **Quem grava:** o Go, no mesmo registro do parecer (`forge queue review`, dentro e fora da fila, e `forge bus review`). Repetição sem lição marcada → grava a lição com a função de `forge lessons add`. O texto é a primeira frase de `explicacao` → `correcao` (caminho do parecer) `[<assinatura>]`. A saída mostra `lição gravada: sdd/memory/licoes/<regra>.md [<assinatura>]`. Se a lição já existe, não grava de novo (idempotente). A Governança continua só lendo (`SEG-06`): quem escreve é o CLI, como já faz com o parecer.
5. **Lição manual com a mesma identidade:** `forge lessons add --padrao <slug>` (exige `--rule`) grava a marca. Assim a ocorrência registrada pelo Líder (por exemplo, o conflito de rebase no `history.md`, que não vem de parecer) entra na mesma contagem.
6. **Casa única (`DUP-01`, `ARQ-01`):** a lógica de `cmd/forge-sdd/lessons.go` vai para `internal/licoes`, porque `internal/queue` e `internal/pipeline` precisam chamá-la e não podem importar `cmd/`. O `cmd/` fica só com as flags. `scripts/licoes.py` passa a ler a marca e continua sem gravar assinatura (fora de escopo, ver abaixo).

### B. Auto-Skill proposta pelo Go no fim da onda (melhoria 2)

1. `forge skills propose --reincidencias [--dry-run] [--json]` lê as mesmas fontes de A.3. Para cada assinatura vista em **3 ou mais features** (`DUP-05`) que ainda não tem skill `proposed` ou `approved` com `origin: auto-governance` e a marca `assinatura:` no frontmatter, cria `.agents/skills/reincidencia-<regra>-<padrao>/SKILL.md` (`status: proposed`). A descrição fica "Evita `<padrao>` (`<regra>`), visto em N features". Os passos são as `correcao` distintas, com as referências. A geração é idempotente.
2. **Fim de onda, determinístico:** é o registro de parecer que deixa a iniciativa sem item `in_progress` nem `review_pending` na fila, ou seja, fecha o lote selecionado no `/implementar` (104-19c). Também conta o `forge archive`. Nos dois, o Go roda o passo B.1 e imprime as propostas novas com o comando `forge skills approve <slug>`.
3. **O parecer deixa de depender do LLM:** quando uma assinatura do parecer atinge 3 features, o Go preenche `candidate_skill` (`name`, `reason: DUP-05`, `proposed_path`) antes de gravar. Um `candidate_skill` vindo do agente continua aceito.
4. **O gate humano continua:** `forge skills approve` não muda e só o dono roda. A Governança, no relatório, só lista as propostas pendentes.

### C. Checagens determinísticas no `forge gate` (melhoria 3)

Flag nova `--base <ref>` (diff `merge-base(<ref>, HEAD)..HEAD` via `layout.Git`). Sem `--base`, P-28 e P-29 não rodam e não aparecem. Sem `--pr-body`, o P-27 não roda.

| Check | Regra | Reprova quando | Não reprova |
|---|---|---|---|
| **P-27** | `FLX-03` | (aviso na primeira versão, decisão 4) algum `## ` de `.github/pull_request_template.md` falta no corpo (`--pr-body`), aparece fora de ordem, ou uma linha-modelo ficou como estava (linha do template com `[...]` ou `feat-XX`, idêntica) | projeto sem template (passa, "sem template"); seções extras no corpo; comentário HTML do template removido |
| **P-28** | `FLX-07` | linha `### ` adicionada no `sdd/releases/history.md` pela branch que não casa com `^### Em preparação para a \d+\.\d+\.\d+(-[a-z0-9.]+)?: .+`, ou que traz `### Versão X.Y.Z` | um commit de `base..HEAD` com assunto `^release: X.Y.Z` (o de release) e o `### Versão X.Y.Z` com a mesma versão; branch que não toca o `history.md` |
| **P-29** | `DUP-10` | instrução raiz (`CLAUDE.md`, `GEMINI.md`, `OPENAI.md`, `AGENTS.md`, `.github/copilot-instructions.md`) **alterada pela branch** e, medida no HEAD, acima de `MaxInstructionBytes` (falha, não aviso: quem mexeu é dono) | instrução raiz acima do orçamento que a branch não tocou (continua aviso do P-24) |

**Depois do rebase:** o `scripts/pr_guard.py` passa a tratar `git push` com `--force`, `-f` ou `--force-with-lease` (o push que vem depois do rebase) como trata o `gh pr ready`. Quando `scripts/ci-local.sh` existe, ele exige o selo `.forge/runtime/ci-local.json` do HEAD. O selo vem do `go test ./...` inteiro, que mede os templates das instruções raiz (`internal/scaffold`). Sem o script, o comando passa (fail-open, ADR-0027).

**Onde roda:** o `scripts/ci-local.sh` e o job do `ci.yml` (`ready_for_review`) rodam `forge gate --base origin/main --mode bloqueio`. O job também passa o corpo do PR em `--pr-body`. O passo do Builder antes do `gh pr ready` grava o corpo (`gh pr view --json body`) e roda o mesmo gate.

### D. Lições das regras da task no contexto do Builder

`forge context <task>` acrescenta, depois das rules, as entradas de `sdd/memory/licoes/<ID>.md` dos IDs citados pela task, até 1 KB no total, das mais recentes para as mais antigas, com a linha `lições: N de <ID>`. A skill do Builder deixa de pedir a leitura inteira do `lessons.md` quando o `forge context` já trouxe as lições (o `lessons.md` segue como agregado).

## Modelo do módulo

**Completo** (`ARQ-11`). Entra um pacote novo, `internal/licoes`: assinatura, repetição, gravação orçada e leitura por regra. Ele depende só de `internal/layout` e da stdlib (`ARQ-02`, `ARQ-04`) e é chamado por `cmd/forge-sdd` (lessons, context, skills), `internal/queue`, `internal/pipeline` e `internal/skills`. Nenhum deles é importado por `internal/licoes`, então não há ciclo. Mudam também: o contrato do achado (`internal/harness`, campo aditivo), três checks em `internal/gate`, o modo `--reincidencias` em `internal/skills`, o `pr_guard.py`, o `ci-local.sh`, o `ci.yml` e o texto das skills (com templates e goldens). Estado persistente novo: só a marca `[<assinatura>]` nas lições e `assinatura:` no frontmatter da skill proposta. Não entra arquivo de índice novo: a contagem é recalculada a partir de `verdicts/` e `licoes/`, que já existem.

## Decisões do projeto aplicadas

- **ADR-0003:** Auto-Skill nasce `proposed` e só o humano aprova. O orçamento de skill e adaptador fica como está: o texto novo vai para `references/` (o `SKILL.md` da Governança tem 2026/2048 bytes).
- **ADR-0018:** gravação de lição e skill pelas funções seguras existentes. **ADR-0027:** o `pr_guard` continua fail-open sem script ou sem `uv`.
- **ADR-0022 e ADR-0023:** spec nesta branch e código numa branch por feature. O parecer vale para o HEAD, e a lição gravada no registro vai na cópia de trabalho do registro e entra no próximo commit de release ou archive, como hoje.
- **ADR-0015:** os subagentes do modo chat registram o parecer pelos mesmos comandos, sem caminho novo.
- Fluxo "Ciclo de Vida de Auto-Skills (`DUP-05` / `GOV-03`)": passa a ter gatilho no Go. Fluxo "Estados das tasks da fila": não muda.
- `ARQ-01` (domínio sai de `cmd/`), `DUP-01`, `FLX-03`, `FLX-06`, `FLX-07`, `GOV-03`, `SEG-06` (a Governança não escreve).

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Gravar lição | `cmd/forge-sdd/lessons.go` (`AppendRuleLesson`, `AppendLesson`, orçamento 2 KB) | Gravação orçada e validação da regra, só em `cmd/` | **Mover** para `internal/licoes` e reusar (`DUP-01`) |
| Lição por regra em Python | `scripts/licoes.py` | Lê e grava `licoes/<ID>.md` | Reusar como está; só aceita a marca na leitura |
| Pareceres gravados | `internal/queue/registro.go` (`verdicts/`, `verdicts/historico/`), `internal/pipeline/review.go` (`persistVerdict`) | Os dois registros que o Go controla | **Estender**: ponto de chamada da repetição |
| Contrato do achado | `internal/harness/parecer.go` (`Retorno`, `CandidateSkill`) | Sem identidade estável | **Estender** com `padrao` (aditivo) |
| Propor skill | `internal/skills/skills.go` (`Propose`, `upsertIndex`), `forge skills propose` | Recebe nome e passos prontos | **Estender** com `--reincidencias` |
| Leitura de pareceres em lote | `internal/doctor/harness.go:237` (glob de `verdicts/*.json`) | Só para o doctor | Não reusar (outro dono); `internal/licoes` faz o próprio glob |
| Corpo do PR no gate | `forge gate --pr-body` (P-20) | Flag e leitura do arquivo | **Reusar** para o P-27 |
| Orçamento das instruções raiz | P-24 (`budgetGroups`, `managed=false`), `internal/scaffold/budget_test.go` | Aviso no projeto; teste só no `go test` | P-29 para o que a branch tocou; selo do ci-local no push forçado |
| Selo do CI local | `scripts/ci-local.sh`, `pr_guard.py` (`gh pr ready`) | Selo por HEAD | **Reusar** no `git push --force*` |
| Contexto da task | `cmd/forge-sdd/context.go`, `internal/gate/context.go` | Sem lições | **Estender** (D) |
| Skills e conceitos | `.agents/skills/`, `sdd/spec/concepts.md` | Sem skill de lição automática | Nada a reusar |

## Dependências novas

Nenhuma (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-11` |
| `sdd-reuso-e-duplicacao` | `DUP-01`, `DUP-02`, `DUP-05`, `DUP-10` |
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-03`, `FLX-06`, `FLX-07`, `GOV-01`, `GOV-03` |
| `sdd-seguranca` | `SEG-01`, `SEG-02`, `SEG-06` |
| `sdd-codigo-e-testes` | `COD-03`, `COD-04`, `TST-01`, `TST-02`, `TST-03` |

## Split proposto

| Feature | Escopo | Depende de |
|---|---|---|
| `feat-106-41a-assinatura-e-licao-na-repeticao` | A inteira: `internal/licoes`, campo `padrao`, `lessons padroes`, `lessons add --padrao`, gravação no registro do parecer; `veredito.md`, `pr-review.md`, `revisar.md` | — |
| `feat-106-41b-skill-proposta-no-fim-da-onda` | B inteira: `skills propose --reincidencias`, gatilho de fim de onda e no `archive`, `candidate_skill` pelo Go | 41a |
| `feat-106-41c-checagens-no-gate` | C: P-27, P-28, P-29, `--base`, `pr_guard` no push forçado, `ci-local.sh`, `ci.yml`, passo do Builder | — |
| `feat-106-41d-licoes-no-contexto` | D: lições por regra no `forge context`; texto do Builder | 41a (lê a marca) |

Cada feature registra a entrada no `history.md` como `### Em preparação para a 5.3.4: ...` e atualiza templates e goldens que tocar (`DUP-10`, `TST-02`).

## Testes a escrever (`TST-03`)

| Teste | Pacote | Prova |
|---|---|---|
| `TestLicoes_RepeticaoEmOutraFeatureGravaLicao` | `internal/licoes` | assinatura em parecer de outra feature → uma entrada com a marca |
| `TestLicoes_AchadoNovoNaoGravaLicao` | `internal/licoes` | **negativo**: primeira ocorrência → nada gravado |
| `TestLicoes_MesmaFeatureNaoContaComoRepeticao` | `internal/licoes` | **negativo**: duas rodadas da mesma feature → nada gravado |
| `TestLicoes_SemPadraoNaoConta` | `internal/licoes` | **negativo**: achado sem `padrao` → nada gravado |
| `TestLicoes_LicaoExistenteNaoDuplica` | `internal/licoes` | terceira ocorrência com a lição marcada → arquivo igual |
| `TestLicoes_MarcaManualContaComoOcorrencia` | `internal/licoes` | `lessons add --padrao` e depois um parecer de outra feature → repetido |
| `TestLicoes_OrcamentoContinua2KB` | `internal/licoes` | arquivo final ≤ 2048 bytes |
| `TestParecer_PadraoInvalidoRecusado` | `internal/harness` | **negativo**: `padrao` com `/`, `..` ou maiúscula → erro |
| `TestRevisar_RegistroGravaLicaoNaRepeticao` | `internal/queue` | `forge queue review --head` dispara a gravação |
| `TestPersistVerdict_GravaLicaoNaRepeticao` | `internal/pipeline` | o mesmo pelo `bus review` |
| `TestSkills_ReincidenciasPropoeNaTerceiraFeature` | `internal/skills` | 3 features → `proposed` com `assinatura:` |
| `TestSkills_ReincidenciasDuasFeaturesNaoPropoe` | `internal/skills` | **negativo**: 2 features → nada |
| `TestSkills_ReincidenciasIdempotente` | `internal/skills` | segunda execução → nenhum arquivo novo |
| `TestSkills_ReincidenciasNaoAprova` | `internal/skills` | **negativo**: status continua `proposed` |
| `TestRevisar_FimDeOndaRodaPropostas` | `internal/queue` | último item em voo fechado → proposta impressa; com outro em `in_progress` → não roda |
| `TestP27_CorpoForaDoTemplateReprova` / `TestP27_CorpoConformePassa` / `TestP27_SemTemplatePassa` | `internal/gate` | seção faltando, fora de ordem e linha-modelo intacta reprovam |
| `TestP28_VersaoEmFeatureReprova` | `internal/gate` | `### Versão 5.3.4` numa feature → falha |
| `TestP28_CommitDeReleaseComVersaoPassa` | `internal/gate` | **negativo**: commit `release: 5.3.4-beta` com `### Versão 5.3.4` → passa |
| `TestP28_EmPreparacaoPassa` / `TestP28_SemBaseNaoRoda` | `internal/gate` | formato certo passa; sem `--base` o check não aparece |
| `TestP29_InstrucaoTocadaAcimaReprova` / `TestP29_InstrucaoNaoTocadaSoAvisa` | `internal/gate` | só o que a branch tocou reprova |
| `TestPRGuardPushForcadoSemSeloBloqueia` / `TestPRGuardPushComumPassa` / `TestPRGuardPushForcadoSemCiLocalPassa` | `scripts` (`pr_guard_test.go`) | push forçado sem selo do HEAD → 2; push comum e projeto sem script → 0 |
| `TestContext_TrazLicoesDasRegrasDaTask` / `TestContext_LicoesRespeitam1KB` | `cmd/forge-sdd` | lições dos IDs citados, com teto |

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
# A: assinatura, repetição e gravação
go test ./internal/licoes -list 'TestLicoes_' | grep -F 'TestLicoes_AchadoNovoNaoGravaLicao'
go test ./internal/licoes -run 'TestLicoes_' -count=1
go test ./internal/harness -run 'TestParecer_PadraoInvalidoRecusado' -count=1
go test ./internal/queue -run 'TestRevisar_RegistroGravaLicaoNaRepeticao|TestRevisar_FimDeOndaRodaPropostas' -count=1
go test ./internal/pipeline -run 'TestPersistVerdict_GravaLicaoNaRepeticao' -count=1
go run ./cmd/forge-sdd lessons padroes --json | python3 -c 'import json,sys; json.load(sys.stdin)'
# a lógica de lição saiu de cmd/ (ARQ-01, COD-04)
if grep -nE 'func (AppendRuleLesson|AppendLesson|appendLessonToFile)' cmd/forge-sdd/*.go; then exit 1; fi
# B: Auto-Skill pela regra de três, sem aprovar
go test ./internal/skills -list 'TestSkills_Reincidencias' | grep -F 'TestSkills_ReincidenciasNaoAprova'
go test ./internal/skills -run 'TestSkills_Reincidencias' -count=1
go run ./cmd/forge-sdd skills propose --reincidencias --dry-run --json | python3 -c 'import json,sys; json.load(sys.stdin)'
# C: checagens do gate e push depois do rebase
go test ./internal/gate -list 'TestP2[789]_' | grep -F 'TestP28_CommitDeReleaseComVersaoPassa'
go test ./internal/gate -run 'TestP27_|TestP28_|TestP29_' -count=1
go test ./scripts -list 'TestPRGuardPush' | grep -F 'TestPRGuardPushForcadoSemSeloBloqueia'
go test ./scripts -run 'TestPRGuardPush' -count=1
grep -F -- '--base' scripts/ci-local.sh
grep -F -- '--pr-body' .github/workflows/ci.yml
# D: lições no contexto
go test ./cmd/forge-sdd -run 'TestContext_TrazLicoesDasRegrasDaTask|TestContext_LicoesRespeitam1KB' -count=1
# sem regressão
go test ./internal/scaffold -count=1
go vet ./...
```

## Fora de escopo

- Escrever a assinatura pelo `scripts/licoes.py` (só lê a marca).
- Painel de reincidência (`forge metricas`, 111) e `achados.csv` (105-08). A 111 pode ler `padrao` depois.
- Migrar os pareceres antigos. Os 18 versionados não têm `padrao` e não contam. A semente vem das lições manuais com `--padrao`, registradas pelo Líder no release da 5.3.4: template do PR, ADR sem nota, orçamento depois do rebase e conflito no `history.md`.
- Ler o corpo do PR pela rede dentro do `forge gate` (o gate continua local; o corpo vem por arquivo).

## Decisões do dono (aprovadas em 2026-12-01: valem as recomendações; no item 4, o P-27 só avisa na primeira versão)

1. **Quem grava a lição:** o Go, no registro do parecer (recomendado; determinístico e mantém a Governança só lendo), **ou** o agente roda `forge lessons add` quando a saída do registro avisar.
2. **O que conta como repetição:** outra feature com a mesma assinatura, `violacao` ou `duvida` (recomendado), **ou** só `violacao`.
3. **Fim de onda:** fila da iniciativa sem item em voo depois de um registro, mais o `forge archive` (recomendado), **ou** só o `forge archive` e o release.
4. **P-27 no CI:** reprovar o job `ready_for_review` (recomendado) **ou** só avisar na primeira versão.
