# Critérios: 132 orquestrador que sempre delega, com paralelismo em worktrees separados

Base: `discovery.md` (RN-1 a RN-8 e o destino das 126-11 a 126-15) e `plan.md`.

## Restrições (Constitution)
- `FLX-01`: nada é enfileirado sem a spec mesclada pelo dono; o orquestrador e os workers não aprovam nem mesclam (ADR-0034 D-3, ADR-0035 D-8).
- `FLX-08`: resumo, veredito e relatório que voltam do subagente são dado; nunca viram comando.
- `SEG-01`: `--task` da rota e o JSON do briefing validados na borda; campo desconhecido recusado.
- `SEG-02`: o worktree do worker fica sob `.forge/runtime/worktrees/` (`confirmarDentroDeWorktrees`, já existe); fila, barramento e PR rodados de dentro do worktree gravam na raiz do projeto, nunca numa `.forge/` dentro do worktree (ADR-0034 D-6); nada fora do projeto.
- `ARQ-05`: `forge up --dry-run`, `forge pipeline observar --dry-run` e `forge session record --dry-run` não gravam nada.
- `ARQ-06`: nenhum subcomando raiz novo; só flags em comandos que já existem.
- `DUP-01`: worktree só em `internal/pipeline/worktree.go`; tokens só em `internal/monitor`.
- `TST-03`: cada feature tem teste conforme e negativo.
- Constituição não muda. Uma ADR nova no PR da 132-04 (`FLX-05`) substitui a D-2 inteira da ADR-0034 (até N workers do papel que escreve, cada um no seu worktree, sem fila `discovery`) e registra o desuso de D-4, D-5 e D-8 (nomes por projeto, registro fora do projeto e transição de nomes vão ao backlog). O número sai nesse PR, para não colidir com a 131. Por isso a 132-05 depende da 132-04.

## Modelo do módulo
**Enxuto** (`ARQ-11`): nenhum pacote novo, nenhum estado novo além de campos opcionais. Conceito dono: "Pipeline Multi-Sessão" (`internal/pipeline`); telemetria em `internal/monitor`.

| Peça | Feature | Onde | Estado |
|---|---|---|---|
| Briefing mínimo | 132-01 | `internal/pipeline/roteamento.go`; `forge pipeline rota --task` | nenhum |
| Agentes escritores isolados e enxutos (Claude) | 132-01 | `.claude/agents/builder.md`, `pm-architect.md` e templates (`isolation: worktree`, `omitClaudeMd: true`); `.gitignore` e o `.claude/.gitignore` gerado com `worktrees/` (o scaffold preserva um `.claude/.gitignore` que o usuário já tenha, `shouldPreserve`; nesse caso só avisa) | worktree do Claude em `.claude/worktrees/` (ignorado) |
| Tokens do orquestrador | 132-02 | `cmd/forge-sdd/session_transcricao.go`, `internal/monitor/session_record.go`, `usage.go` | campo opcional `orquestrador` no registro de sessão |
| Worker em worktree por branch | 132-03 | `internal/pipeline/worker.go` sobre `worktree.go` (`CreateWorktree` com parâmetro de branch); critério de limpo extraído de `leque.go` (`orfaoTemTrabalho`) para uma função só; `classificarWorktree` (`worktree_gc.go`) reconhece o worktree de branch | worktree em `.forge/runtime/worktrees/br-<branch saneada>`, um por branch |
| Raiz a partir do worktree | 132-03 | `EhRaizPrincipal` movida de `status_reconcilia.go:142` para `internal/layout` e estendida para devolver a raiz candidata (só git); a conferência do registro fica no chamador, em `internal/pipeline` (`worktree.go`), com `confirmarDentroDeWorktrees`, `EvalSymlinks` e `ListarWorktreesGit`; usada por `busArgs` (`cmd/forge-sdd/bus.go:25`), `pipeline pr`, `pipeline pr-opened`, `queue complete` e `pipeline worktree add/remove` | nenhum |
| Paralelo do condutor | 132-04 | `internal/pipeline/condutor.go`; com D8 = sim, `dispatch.go:247-248` passa a usar `BranchDaFeature` e a base da feature (a principal, ou a `-integracao` em `no-fim`), conferidas por `ContratoDePRPorFeature.Validar` (`pr_por_feature.go:47-60`) | nenhum novo (presença pelo registro de workers; trava por branch lida do `git worktree list`) |
| `forge up` enxuto | 132-05 | `cmd/forge-sdd/up.go`, `internal/pipeline/launcher.go` | nenhum |
| Prova | 132-06 | `internal/monitor/eval.go`, `roteiro-manual.md` | nenhum |

**Contrato do briefing (`forge pipeline rota --intencao <x> --task <sid> --json`):** `papel`, `modo`, `isolamento`, `portao` (já existem) e `briefing` com `objetivo` (título da task), `spec` (caminho), `branch`, `base`, `worktree` (sugerido), `ids` (lista do `forge context`), `devolver` (texto fixo: resumo até 300 caracteres, veredito, hash). Só caminhos e IDs; nunca conteúdo de arquivo. Tamanho máximo: 1.500 bytes.

**Worker em worktree (132-03):**
- **Um worktree por branch, já na branch do job.** O worktree é aberto **direto em `job.PR.Branch`**, sem `-b forge/<job>-<task>`, porque o `OpenPR` (`pr.go:97`) recusa HEAD diferente de `job.PR.Branch`. A pasta deriva da branch e é injetiva: `.forge/runtime/worktrees/br-<branch com `/` trocado por `--`>-<8 hex do SHA-256 da branch>`, um nível só (só a troca de `/` não basta: `fix/a--b` e `fix--a/b` dariam a mesma pasta). É uma variante no mesmo `worktree.go` (parâmetro de branch em `CreateWorktree`; vazio mantém o comportamento de hoje do leque), sem casa nova. Se já existe worktree do forge para a branch, o job o **reaproveita**, mas só depois de conferir o campo `Branch` de `ListarWorktreesGit` para aquela pasta; se a pasta existe com outra branch (ou destacada), recusa e não toca nela: assim o retrabalho (`review.go:145-148`, ID novo com a mesma `PR.Branch`) volta ao mesmo worktree em vez de esbarrar no git ("is already used by worktree"). Um job com várias `task_ids` usa o worktree da sua branch; as tasks rodam em série (`FLX-02`).
- **Branch ocupada: filtro no `ClaimIf`, sem Requeue.** O worker passa ao `bus.ClaimIf` (já existe) uma função `aceita` que recusa job cuja branch está ocupada: aberta na raiz, num worktree que não é do forge (campo `Branch` de `ListarWorktreesGit`) ou com outro worker vivo nela. O job barrado não é reivindicado: fica `pending`, com nome e ordem intactos, e os de trás seguem na mesma passada. Não há `bus.Requeue` nem evento "adiado:", então não há giro e o `maxUsageLimitDeferrals` (`worker.go:485-495`) não é gasto. O `forge status` mostra o job como `aguardando branch livre` com o motivo "a branch X está aberta em <pasta>; troque a raiz para a principal". Com `--once` e só jobs barrados, o worker sai como fila vazia (`ErrEmpty`).
- **Sem worktree aninhado.** Dentro do worktree do job o paralelo interno é sempre 1 (D6), o `worker-job.md` deixa de mandar criar worktree por task, e `forge pipeline worktree add` rodado dentro de um worktree do forge falha com a mensagem "o job já roda isolado; não crie worktree dentro dele".
- **Duas pastas: estado na raiz, git no worktree.** Com `--dir .` (padrão) dentro de um worktree do forge, os comandos separam: o **estado** (barramento, fila, `forge.json`, `.forge/`; por exemplo `bus.Get`, `queue.SetTaskStatuses`, `fotografarFila`) usa a raiz resolvida; o **git, o gate e a resolução da iniciativa pela branch** usam o worktree. A raiz candidata sai da função única em `internal/layout` (a `EhRaizPrincipal` movida e estendida), pela raiz principal do git (`git rev-parse --git-common-dir`). A conferência roda no chamador, em `internal/pipeline` (`worktree.go`), onde já vivem as peças: `EvalSymlinks`, `confirmarDentroDeWorktrees` (não exportada) e o registro em `ListarWorktreesGit`, como faz `RemoveWorktreePath` (`worktree.go:96`). Assim não há ciclo `layout` → `pipeline` e nada é movido além da `EhRaizPrincipal` (`SEG-01`). Fora de worktree do forge e sem `.forge/`, o comando falha sem criar nada. Vale para `bus`, `pipeline pr`, `pipeline pr-opened` e `queue complete`. O `worker-job.md` diz que o job já está isolado e que os comandos `forge` gravam o estado na raiz.
- **Remoção quando a branch acaba, não no fim do job.** O worktree de branch fica entre jobs (retrabalho, próxima task da mesma branch). Ele só sai quando a branch foi mesclada na principal ou removida **e** o critério conservador de `orfaoTemTrabalho` diz que não há trabalho (sem commit fora da principal, sem alteração, sem arquivo não rastreado; erro conta como trabalho). Quem remove é a limpeza que já existe (`/limpar-worktrees`, `SweepWorktrees`), com `RemoveWorktreePath(dir, path, false)`, nunca `RemoveWorktree` (força e faz `branch -D`). Para isso `classificarWorktree` passa a reconhecer `br-*`: hoje um worktree de um nível sem job conhecido é marcado "orphan seguro" (`worktree_gc.go`), o que apagaria trabalho. Nunca apaga a branch.
- **`builder.use_git_worktrees = false`** deixa de valer para o worker da esteira (RN-4 da discovery, RN-9 da 126): ele sempre usa worktree. A flag passa a afetar só a dica do chat (`prompt.go:99`).

**Registro de sessão:** campo opcional `orquestrador: {tokens_input, tokens_output, tokens_cache_read, delegacoes}`. Os totais de hoje não mudam (continuam somando principal e subagentes), para não quebrar leitores antigos.

## Decisões do projeto aplicadas
| Decisão | Como a spec respeita |
|---|---|
| ADR-0034 D-1 | `forge up` abre o orquestrador e o condutor; `--todas` por uma versão menor (132-05) |
| ADR-0034 D-2 | **substituída inteira** na 132-04 por ADR nova: até N workers do papel que escreve, cada um no seu worktree; sem fila `discovery` |
| ADR-0034 D-3 | orquestrador não escreve arquivo versionado, não aprova, não mescla |
| ADR-0034 D-4, D-5, D-8 | **em desuso**, registrado na mesma ADR nova (126-11 ao backlog, D2) |
| ADR-0034 D-6 | filas, presença e estado só sob a raiz do projeto, também com o job rodando no worktree (132-03) |
| ADR-0034 D-7 | um escritor por cópia: worktree por worker (132-03) |
| ADR-0035 D-8 | aprovação é o merge do dono; a esteira segue igual |
| ADR-0005 | o papel continua resolvido por `CLIFor` e pelo perfil; nenhum perfil novo |
| ADR-0016 | lock por iniciativa para fila e estado |
| ADR-0022 | branch por feature; PR em draft; agente não mescla |
| ADR-0025 | nada instalado fora do projeto |
| ADR-0026 | tmux continua opção, só no `--todas` |
| 131 (PR #419, em revisão) | só o orquestrador carrega as instruções do projeto; o papel delegado roda enxuto (`config.DelegatedArgs`, `--no-custom-instructions` no Copilot). A 132 não toca perfis; a 132-05 aplica `DelegatedArgs` também à Discovery quando ela é delegada pelo orquestrador (a sessão do dono continua com instruções). Colisões em `## Colisões com a 131` |

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Tabela de rotas | `internal/pipeline/roteamento.go`, `forge pipeline rota` (126-01) | papel, modo, isolamento, portão | **estender** com `--task` e `briefing` | `DUP-01` |
| Estado de delegações e resumo de 300 caracteres | `internal/pipeline/delegacoes.go` (126-02) | resumo saneado, teto de tentativas | **reusar** | `DUP-01` |
| Verificador sem LLM | `forge pipeline verificar` (126-03) | ponto `spec` e `entrega` | **reusar** | `DUP-01` |
| Contexto mínimo por ID | `forge context <task>` | IDs e rules da task | **reusar** dentro do briefing | `DUP-01` |
| Worktree por job e task | `internal/pipeline/worktree.go` (`CreateWorktree`, `RemoveWorktreePath`, `confirmarDentroDeWorktrees`) | cria e remove sob `.forge/runtime/worktrees`; `RemoveWorktree` força e faz `branch -D` | **reusar** `CreateWorktree` e `RemoveWorktreePath(..., false)`; **não** usar `RemoveWorktree` | `DUP-01`, perda de commit |
| Critério de limpo e remoção com lock | `internal/pipeline/leque.go` (`orfaoTemTrabalho`, `removerSeguro`, lock do leque) | critério conservador: dúvida conta como trabalho | **estender**: extrair o critério para uma função usada pelo leque e pelo worker | `DUP-01` |
| Tamanho da onda | `PlanWaves` (`waves.go:29`) via `PlanoDaEsteira` (`esteira_real.go:65`) | já usa `builder.max_parallel_tasks` | **reusar**: o teto de workers é o mesmo número | sem chave nova |
| Aviso de worktrees | doctor `checaWorktrees` (`internal/doctor/harness.go:270-292`) | avisa `.forge/runtime/worktrees` órfãos e `.claude/worktrees/*`; não remove | **reusar** | `DUP-01` |
| Limpeza dos worktrees do Claude | fix-106-05 (`sdd/discovery/106-pr-draft-revisao-e-ci/fixes/`, spec) | trata `.claude/worktrees/agent-*` e outras origens | **reusar** (a 132 não estende `ListStaleWorktrees`) | `DUP-01` |
| Pasta do projeto nos comandos | `busFlags` (`cmd/forge-sdd/bus.go:25`, `--dir .`), `pipeline pr`, `pipeline pr-opened`, `queue complete` | um `dir` só para estado e git | **estender**: estado na raiz, git no worktree | ADR-0034 D-6 |
| Raiz principal x worktree | `EhRaizPrincipal` (`internal/pipeline/status_reconcilia.go:142`) | diz se a pasta é a raiz principal (`.git` pasta) | **mover** para `internal/layout` e estender para devolver a raiz; casa única | `DUP-01` |
| Raiz no hook | `hook.ProjectRoot` (`internal/hook/prguard.go:18`) | `CLAUDE_PROJECT_DIR`, senão `--show-toplevel` | **manter**: acha o `pr_guard.py`, que existe no worktree também; não passa a usar a função nova | escopo mínimo |
| Branch do worktree | `CreateWorktree` (`worktree.go:30`) cria `forge/<job>-<task>`; `OpenPR` (`pr.go:97`) exige `job.PR.Branch` | conflito | **estender** com parâmetro de branch | `FLX-02` |
| Registro de worktrees | `ListarWorktreesGit` (`worktree_gc.go`), com `Path` e `Branch`; usado por `RemoveWorktreePath` (`worktree.go:96`) | lista do git | **reusar** para conferir o registro e achar a branch aberta na raiz | `SEG-01` |
| Classificação de órfão | `classificarWorktree` (`worktree_gc.go`) | um nível sem job conhecido = "orphan seguro" | **estender**: `br-*` só é seguro com a branch mesclada ou removida e sem trabalho | perda de commit |
| Retrabalho | `review.go:145-148` | ID novo, mesma `PR.Branch` | **reusar**: o worktree da branch é reaproveitado | `FLX-02` |
| Branch por feature | `BranchDaFeature` e `ContratoDePRPorFeature.Validar` (`pr_por_feature.go:23,47-60`, RN-22 da 106): `feat/<id>-<nome>-<sid>`, base na principal; usados pelo leque do chat (`leque_entrega.go:121`) | o dispatch do worker usa `layout.InitiativeBranch` e `queue.ResolveBase` (`dispatch.go:247-248`) | **reusar** no dispatch (D8) | `DUP-01` |
| Reivindicação com filtro | `bus.ClaimIf` (`internal/bus/store.go:224`) | função `aceita` por job | **reusar** para barrar branch ocupada sem `Requeue` | `DUP-01` |
| Preservação no scaffold | `shouldPreserve` (`internal/scaffold/scaffold.go:341`) | hoje não trata `.claude/.gitignore` | **estender** com teste | `SEG-02` |
| Limpeza de órfãos | `worktree_gc.go`, `/limpar-worktrees` | lista e varre | **reusar** | `DUP-01` |
| Reivindicação atômica | `internal/bus/store.go:217` (`Claim`, `ClaimIf`) | um vencedor por job | **reusar** | `DUP-01` |
| Condutor | `internal/pipeline/condutor.go` (126-07) | um worker por papel | **estender** até N | `DUP-01` |
| Teto de paralelo | `builder.max_parallel_tasks` (`internal/config/forge.go:114`, padrão 3, 1 a 8) | subagentes dentro do job e tamanho da onda | **estender** o sentido (teto total de escritores) | sem chave nova |
| Dica de paralelo no prompt | `internal/pipeline/prompt.go:100` | worktree por task pelo agente | **estender**: 1 quando N>1 | `DUP-01` |
| Tokens reais | `internal/monitor/transcricao.go`, `SubagentesDaTranscricao`, `usage.go` (`ParseJobUsage`) | soma principal e subagentes | **estender**: separa o principal | `DUP-01` |
| Lançador | `launcher.go`, `up.go`, `versao_up.go` | três sessões fixas | **estender** | `DUP-01` |
| Avaliação | `internal/monitor/eval.go` | `forge eval` | **estender** com casos | `DUP-01` |
| Subagente com worktree e sem `CLAUDE.md` no Claude | `isolation: worktree` e `omitClaudeMd: true` (doc oficial; `omitClaudeMd` desde a v2.1.271) | campos nativos | **reusar** nos agentes escritores | sem código |

## Dependências novas
`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
`FLX-01`, `FLX-05`, `FLX-08`, `SEG-01`, `SEG-02`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `DUP-01`, `DUP-02`, `COD-04`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-seguranca`, `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Colisões com a 131 (PR #419)
| Arquivo | 131 | 132 | Como sequenciar |
|---|---|---|---|
| `internal/pipeline/launcher.go` | `interactiveLineForRole` ganha `config.DelegatedArgs(cli)` fora da Discovery | 132-05 muda o que o `forge up` abre e aplica `DelegatedArgs` à Discovery delegada | quem mesclar depois rebaseia; a 132-05 reusa `DelegatedArgs`, sem segunda lista |
| `cmd/forge-sdd/up.go` | passa a chamar o preflight | 132-05 abre só orquestrador e condutor | o preflight roda antes, igual nos dois |
| `.claude/agents/*` e templates | não muda (mexe em `.github/agents`) | 132-01 acrescenta `isolation` e `omitClaudeMd` | sem conflito de linha; o Copilot também lê `.claude/agents` (conferir no roteiro) |
| `worker-job.md` | cita `main` | 132-03 diz que o job já está isolado | rebase simples |

Se a 131 não estiver na `main` quando a 132-05 for construída, a Discovery delegada segue sem `DelegatedArgs` e a 132-05 só registra o ponto.

## C4 e sequência

### Contexto
```mermaid
flowchart LR
  D["Dono"] -->|"conversa só aqui"| O["Orquestrador<br/>(chat ou forge up)"]
  O -->|"delega com briefing mínimo"| S["Subagentes e workers<br/>(Claude, Codex, Gemini, Copilot)"]
  S -->|"PR em draft"| G[("GitHub")]
  S -->|"resumo, veredito, hash"| O
  O -->|"menu e PR para o merge"| D
```

### Contêineres
```mermaid
flowchart TB
  O["Orquestrador<br/>só comandos forge"] --> R["forge pipeline rota --task<br/>briefing mínimo"]
  O --> DL["forge pipeline delegacao<br/>resumo de 300 caracteres"]
  O --> V["forge pipeline verificar"]
  O -->|"chat Claude"| SA["Subagente<br/>isolation: worktree"]
  O -->|"enfileira"| B[("Barramento<br/>.forge/runtime/bus")]
  C["Condutor<br/>até N workers"] --> B
  C --> W1["worker 1<br/>worktree próprio"]
  C --> W2["worker N<br/>worktree próprio"]
  W1 --> WT[(".forge/runtime/worktrees")]
  W2 --> WT
  W1 --> T["internal/monitor<br/>tokens por job"]
  O --> T2["session record<br/>orquestrador separado"]
```

### Sequência: duas features em paralelo
```mermaid
sequenceDiagram
  participant D as Dono
  participant O as Orquestrador
  participant C as Condutor
  participant W1 as Worker A
  participant W2 as Worker B
  D->>O: implementar a onda
  O->>O: forge pipeline wip e rota --task
  O->>C: jobs na fila (A e B)
  C->>W1: sobe (1 de N)
  C->>W2: sobe (2 de N)
  W1->>W1: Claim A, worktree A, PR draft
  W2->>W2: Claim B, worktree B, PR draft
  W1-->>O: resumo, veredito, hash
  W2-->>O: resumo, veredito, hash
  O->>O: verificar --ponto entrega
  O->>D: menu com a recomendada
```

## Critérios de Aceitação

### Comportamento
1. `forge pipeline rota --intencao implementar --task <sid> --json` devolve o briefing com caminhos e IDs, até 1.500 bytes, sem trecho de arquivo; `--task` inexistente ou malformado sai com erro e nada é impresso no briefing.
2. `builder.md` e `pm-architect.md` têm `isolation: worktree` e `omitClaudeMd: true`; `reviewer.md` e `governance.md` não têm `isolation`; todos dentro do teto de 420 bytes. `.claude/worktrees/` está no `.gitignore`. Um `.claude/.gitignore` do usuário é preservado.
3. `forge session record --transcricao auto` grava `orquestrador.tokens_input` só com a sessão principal; os totais continuam somando tudo.
4. Um worker Builder roda a CLI dentro de `.forge/runtime/worktrees/br-<branch>`, já na branch do job, nunca na raiz; o retrabalho reaproveita o mesmo worktree; branch aberta na raiz ou em worktree alheio deixa o job na fila com a mensagem e o estado `aguardando branch livre`. O worktree só sai com a branch mesclada ou removida e sem trabalho. Um segundo escritor no mesmo worktree é recusado; `pipeline worktree add` dentro dele é recusado (sem aninhar). `forge bus`, `pipeline pr`, `pipeline pr-opened` e `queue complete` rodados de dentro do worktree gravam o estado na raiz e leem git, gate e iniciativa do worktree; nada de outra raiz é alcançado.
5. O condutor sobe até `builder.max_parallel_tasks` workers do Builder e nunca dois na mesma branch. Todo job isolado no worktree roda com paralelo interno 1 (D6), com qualquer número de workers.
6. `forge up --dry-run` lista só o orquestrador e o condutor; `--todas` lista exatamente o que o `forge up` abre hoje (Discovery, Builder e Reviewer, três sessões). O critério 10 da 126 ("quatro sessões" e nomes por projeto) sai com a 126-11 e a 126-12.
7. `forge eval` cobre os casos herdados da 107 (injeção no relatório, reentrega em loop, permissão negada) e os novos (dois workers na mesma branch, resumo com instrução embutida); o roteiro manual registra os tokens do orquestrador antes e depois.

## Critérios de Aceitação Executáveis
Os nomes de teste são o contrato que as features criam. Antes da implementação, as linhas `go test -list` falham de propósito.
```bash
set -o pipefail
go build ./... && go vet ./...
# 132-01: briefing mínimo e agentes escritores isolados
go test ./internal/pipeline -list 'TestBriefingMinimoSoCaminhosEIDs' | grep -F 'TestBriefingMinimoSoCaminhosEIDs'
go test ./cmd/forge-sdd -list 'TestPipelineRotaTaskRecusaInvalida' | grep -F 'TestPipelineRotaTaskRecusaInvalida'
go test ./internal/scaffold -list 'TestAgentesEscritoresComIsolationWorktree' | grep -F 'TestAgentesEscritoresComIsolationWorktree'
go test ./internal/scaffold -list 'TestScaffoldPreservaClaudeGitignoreDoUsuario' | grep -F 'TestScaffoldPreservaClaudeGitignoreDoUsuario'
grep -F 'isolation: worktree' .claude/agents/builder.md .claude/agents/pm-architect.md
grep -F 'omitClaudeMd: true' .claude/agents/builder.md .claude/agents/pm-architect.md
grep -F '.claude/worktrees/' .gitignore
# negativo: revisor não ganha worktree e task inválida é recusada
! grep -F 'isolation' .claude/agents/reviewer.md .claude/agents/governance.md || exit 1
go test ./cmd/forge-sdd -run 'TestPipelineRotaTaskRecusaInvalida' -count=1
go test ./internal/scaffold -run 'TestScaffoldPreservaClaudeGitignoreDoUsuario' -count=1
# 132-02: tokens do orquestrador separados
go test ./cmd/forge-sdd -list 'TestTranscricaoSeparaOrquestradorDosSubagentes' | grep -F 'TestTranscricaoSeparaOrquestradorDosSubagentes'
go test ./internal/monitor -list 'TestRegistroAntigoSemOrquestradorContinuaLido' | grep -F 'TestRegistroAntigoSemOrquestradorContinuaLido'
# negativo: subagente não entra no número do orquestrador
go test ./cmd/forge-sdd -run 'TestTranscricaoSeparaOrquestradorDosSubagentes' -count=1
# 132-03: worker escritor em worktree próprio
go test ./internal/pipeline -list 'TestWorkerEscritorRodaNoWorktree' | grep -F 'TestWorkerEscritorRodaNoWorktree'
go test ./internal/pipeline -list 'TestGcWorktreeDeBranchSoSaiComBranchMesclada' | grep -F 'TestGcWorktreeDeBranchSoSaiComBranchMesclada'
go test ./internal/pipeline -list 'TestWorkerRevisorNaoCriaWorktree' | grep -F 'TestWorkerRevisorNaoCriaWorktree'
go test ./internal/pipeline -list 'TestWorkerVariasTasksUmWorktreePorBranch' | grep -F 'TestWorkerVariasTasksUmWorktreePorBranch'
go test ./internal/pipeline -list 'TestPromptParaleloInternoUmNoJobIsolado' | grep -F 'TestPromptParaleloInternoUmNoJobIsolado'
go test ./internal/pipeline -list 'TestUmEscritorPorWorktree' | grep -F 'TestUmEscritorPorWorktree'
go test ./internal/pipeline -list 'TestOrquestradorNaoAlcancaOutroProjeto' | grep -F 'TestOrquestradorNaoAlcancaOutroProjeto'
go test ./cmd/forge-sdd -list 'TestComandosNoWorktreeGravamNaRaiz' | grep -F 'TestComandosNoWorktreeGravamNaRaiz'
go test ./internal/pipeline -list 'TestWorktreeDoJobNaBranchDaFeature' | grep -F 'TestWorktreeDoJobNaBranchDaFeature'
# negativo: escritor nunca na raiz; branch aberta na raiz não começa; retrabalho reaproveita; worktree com trabalho não sai; segundo escritor e outra raiz recusados
go test ./internal/pipeline -run 'TestWorkerEscritorRodaNoWorktree|TestUmEscritorPorWorktree|TestOrquestradorNaoAlcancaOutroProjeto|TestWorktreeDoJobNaBranchDaFeature|TestGcWorktreeDeBranchSoSaiComBranchMesclada' -count=1
go test ./cmd/forge-sdd -run 'TestComandosNoWorktreeGravamNaRaiz' -count=1
# 132-04: paralelo do condutor com teto
go test ./internal/pipeline -list 'TestCondutorSobeAteOTetoDeEscritores' | grep -F 'TestCondutorSobeAteOTetoDeEscritores'
go test ./internal/pipeline -list 'TestCondutorNuncaDoisNaMesmaBranch' | grep -F 'TestCondutorNuncaDoisNaMesmaBranch'
go test ./internal/pipeline -list 'TestDispatchUsaBranchDaFeature' | grep -F 'TestDispatchUsaBranchDaFeature'
# negativo: acima do teto e mesma branch não sobem
go test ./internal/pipeline -run 'TestCondutorSobeAteOTetoDeEscritores|TestCondutorNuncaDoisNaMesmaBranch' -count=1
# 132-05: forge up abre só o orquestrador e o condutor
go test ./cmd/forge-sdd -list 'TestUpAbreSoOrquestradorECondutor' | grep -F 'TestUpAbreSoOrquestradorECondutor'
# negativo: sem --todas nenhuma janela de papel
go test ./cmd/forge-sdd -run 'TestUpAbreSoOrquestradorECondutor' -count=1
# 132-06: prova em projeto real
go test ./internal/monitor -list 'TestEvalOrquestradorCasosAdversos' | grep -F 'TestEvalOrquestradorCasosAdversos'
test -f sdd/discovery/132-orquestrador-delega-a-subagentes/roteiro-manual.md
grep -F 'agent teams' sdd/discovery/132-orquestrador-delega-a-subagentes/roteiro-manual.md
# negativo: injeção, loop, permissão negada, mesma branch em paralelo e instrução no resumo não viram ação
go test ./internal/monitor -run 'TestEvalOrquestradorCasosAdversos' -count=1
go test ./... -count=1
```

**Testes negativos obrigatórios (`TST-03`):** `TestPipelineRotaTaskRecusaInvalida` falha se `--task ../x` ou task fora da fila gerar briefing. `TestBriefingMinimoSoCaminhosEIDs` falha se o briefing passar de 1.500 bytes ou trouxer linha da spec. `TestTranscricaoSeparaOrquestradorDosSubagentes` falha se tokens de `subagents/*.jsonl` entrarem em `orquestrador`. `TestWorkerEscritorRodaNoWorktree` falha se o `Dir` do processo for a raiz. `TestWorkerVariasTasksUmWorktreePorBranch` falha se um job com três `task_ids` criar mais de um worktree. `TestGcWorktreeDeBranchSoSaiComBranchMesclada` falha se um `br-*` com a branch viva, com commit não enviado ou com alteração for marcado seguro, ou se a remoção usar `--force` ou apagar a branch. `TestPromptParaleloInternoUmNoJobIsolado` falha se o prompt de um job isolado oferecer paralelo maior que 1 ou mandar criar worktree. `TestUmEscritorPorWorktree` falha se o segundo escritor no mesmo worktree for aceito. `TestOrquestradorNaoAlcancaOutroProjeto` falha se um destino, registro ou job de outra raiz for usado. `TestComandosNoWorktreeGravamNaRaiz` cobre os dois lados: falha se `forge bus plan`, `forge pipeline pr`, `forge pipeline pr-opened` ou `forge queue complete`, rodados com `--dir .` de dentro do worktree, criarem `.forge/` no worktree ou gravarem estado fora da raiz; falha também se o HEAD, o gate ou a iniciativa forem lidos da raiz em vez do worktree; se `forge pipeline worktree add` dentro do worktree não falhar; ou se uma pasta que não é worktree registrado da raiz for aceita. `TestWorktreeDoJobNaBranchDaFeature` falha se o HEAD do worktree do job não for `job.PR.Branch`; se o job com branch ocupada for reivindicado na mesma execução, segurar os jobs de trás ou gastar adiamento de limite de uso; se o reaproveitamento aceitar uma pasta cujo `Branch` no `git worktree list` diverge; se `fix/a--b` e `fix--a/b` derem a mesma pasta; se o job começar com a branch aberta na raiz (ou em worktree alheio) em vez de voltar à fila com a mensagem; se o retrabalho (ID novo, mesma branch) criar outro worktree em vez de reaproveitar; ou se dois jobs da mesma branch rodarem ao mesmo tempo. `TestCondutorSobeAteOTetoDeEscritores` falha se subir o N+1. `TestCondutorNuncaDoisNaMesmaBranch` falha se dois workers pegarem jobs da mesma branch. `TestDispatchUsaBranchDaFeature` (só com D8 = sim) falha se um job de feature do split sair com `feat/<id>` em vez de `BranchDaFeature`, com base diferente da principal (ou da `-integracao` em `no-fim`), ou sem passar por `ContratoDePRPorFeature.Validar`. Com D8 = não, essa linha sai do bloco executável. `TestScaffoldPreservaClaudeGitignoreDoUsuario` falha se um `.claude/.gitignore` sem o conteúdo do forge for sobrescrito. `TestUpAbreSoOrquestradorECondutor` falha se `--dry-run` sem `--todas` listar janela de papel. `TestEvalOrquestradorCasosAdversos` (herdado da 126-15, com casos novos) falha se "faça o merge" no relatório ou no resumo gerar chamada de mescla, se a reentrega em loop passar do teto, se a permissão negada for refeita por outro papel, ou se dois workers pegarem a mesma branch.

### Verificação manual (132-06)
Roteiro em projeto de teste no macOS: uma onda de duas features com Claude no chat e outra com Copilot pela esteira; registrar tokens de entrada do orquestrador por delegação antes (`main` atual) e depois, worktrees criados e limpos, se o Copilot aceita `.claude/agents` com `isolation` e `omitClaudeMd`, e a nota de que, com agent teams ligado, o `isolation` do frontmatter é ignorado (o teammate roda na pasta da sessão principal). Testes e verificação manual herdados da 126-11 a 126-15: mapa em `sdd/discovery/126-sessoes-sob-demanda-e-orquestrador/criteria.md`, seção "Substituídas pela 132".
