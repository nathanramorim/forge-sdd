# fix-104-20 — A fila registra o merge (status `merged`)

**Iniciativa:** 104-pipeline-em-subagentes
**Branch da spec:** `fix/104-20-status-merged-na-fila` (só spec; o código vai em uma branch por feature do split, pelo Builder)
**Origem:** Conferência 2 do PR #347 (feat-104-19c), 2026-12-01
**Status:** `aprovada` (split feito: feat-104-20a, 20b, 20c enfileiradas)
**Tamanho:** M, fatiado em 3 features (20a a 20c)
**Alvo:** 5.3.4-beta
**Aprovação da spec:** aprovada ([Seguir] do dono com as 3 recomendações em 2026-12-01)

## Problema

A fila não sabe quando o PR de uma task foi mesclado. `approved` é gravado quando a Camada B dá `conforme`, antes da Conferência 2, do `gh pr ready` e do merge. Mesmo assim `EligibleTasks` e `OpcoesDeHandoff` tratam `approved` como "dependência mesclada". Com o `/implementar` em paralelo (feat-104-19c), uma feature dependente pode ser oferecida e começar a partir da main sem o código da dependência. Isso contraria `implementar.md`: "dependências mescladas, não apenas abertas".

**Decisão do dono (2026-12-01):** a fila ganha o status `merged`, gravado quando o PR da task é mesclado. Só `merged` conta como dependência mesclada no `EligibleTasks` e no `OpcoesDeHandoff`.

## Feature Correlacionada

- **Origem:** `fix-104-19c` (`internal/pipeline/handoff.go`, PR #347), sobre a regra de dependência de `EligibleTasks` (`internal/queue/queue.go`), que é da feat-106-24c.
- **Por que na 104:** a 104 é dona do `OpcoesDeHandoff` e da regra "Quem executa" (fix-104-19), que são as duas pontas que mudam. O pacote `internal/queue` é um conceito já com casa (`modules.md`); o fix não muda o dono. A iniciativa da fila por estação (106) está concluída e não tem fila aberta para isso.

### Causa-raiz

1. **Marco errado:** `approved` vem do parecer, não do merge. Ele é gravado em `internal/pipeline/review.go:124` (modo pipeline, `SetTaskStatuses`) e em `internal/queue/registro.go:219` (`forge queue review`, modo chat). Nada grava o merge: `QueueItem` não tem campo de PR nem de merge. O PR fica só no job do barramento (`bus.Job.PR`, gravado por `forge pipeline pr-opened`), e o modo chat não tem job.
2. **Leitura errada:** `queue.go:427-437` exige `parent.Status == StatusApproved` para liberar a dependente; `handoff.go:151-170` (`EstadosDaFila`) traduz `approved` para `TaskMesclada`, com o comentário "ele vale como mesclada".
3. **Escrita no lugar errado:** no modo chat, `forge queue complete` e `forge queue review` rodam no worktree da unidade. O status vai para o `queue.json` do worktree e nunca chega à fila que o Líder lê na raiz.

### Evidência

| Fato | Onde |
|---|---|
| `feat-104-19a` a `19d` mescladas (#344 a #347), mas `queued` na fila da `main` (f6273af) | `sdd/discovery/104-pipeline-em-subagentes/queue.json` |
| `fix-115-01` mesclada e ainda `queued` | `sdd/discovery/115-obsolescencia-do-tmux/queue.json` |
| O Líder marcou à mão as tasks como `approved` no fechamento da 5.3.2 | sessão de 2026-12-01 |
| `approved` é gravado no `conforme`, antes do merge | `review.go:124`, `registro.go:219` |

## Desenho

### 1. Modelo (`internal/queue`)

- Nova constante `StatusMerged = "merged"`, aceita em `allStatus` (`state.go`).
- `QueueItem` e `FeatureState` ganham `PR int` (`json:"pr,omitempty"`) e `MergedAt string` (`json:"merged_at,omitempty"`, RFC 3339). Os dois são opcionais e as filas antigas continuam válidas.
- Dois predicados, os únicos donos da regra (`DUP-01`):
  - `queue.Mesclada(status)`: verdadeiro só para `merged`. Vale para dependência.
  - `queue.Concluida(status)`: verdadeiro para `approved` ou `merged`. Vale para exibir como concluída, arquivar e liberar worktree.
- `SetTaskStatuses` e `BlockTasks` não regridem `merged`, como já não regridem `approved`.
- `MarcarMesclada(dir, iniciativa, taskIDs, pr, mergedAt)`: grava `merged`, `PR` e `MergedAt` sob a trava da fila (`travarFila`), e é idempotente. Aceita a task em `approved`. Em outro status, recusa com erro que diz o status atual. A exceção é a reconciliação, que pode promover com aviso (item 3).
- **Ordem de transição:** `approved → merged`; `merged` é terminal. O diagrama de `sdd/spec/flows.md` §3 ganha a aresta `approved --> merged: PR mesclado (forge queue merged ou reconcile)`.

### 2. Gravação imediata: `forge queue merged <task-id> [--pr <n>] [--iniciativa <id>] [--dir]`

- O agente roda o comando logo depois do `gh pr merge` (ou do merge feito pelo humano, quando ele avisa), **na raiz principal do repositório**, onde o Líder lê a fila. Uma feature inteira marca todas as tasks do PR: `forge queue merged feat-104-20a feat-104-20b --pr 351`.
- Iniciativa: vem de `--iniciativa`. Sem a flag, vem do prefixo numérico do task ID, resolvido por `layout.ListInitiatives`. Não depende da branch atual (a raiz costuma estar na `main`).
- `--pr` é obrigatório com VCS `github`. Com `nenhum`, é proibido: o merge é local (`RN-25`).
- **Sem rede:** o comando não chama `gh`. Confia no número informado; a reconciliação confirma depois.
- `forge pipeline pr-opened` também grava `PR` nas tasks do job (`job.TaskIDs`). `forge queue review` aceita `--pr <n>` opcional e grava o número. Assim a reconciliação acha o PR sem adivinhar.

### 3. Reconciliação: `forge queue reconcile [--iniciativa <id>] [--dry-run] [--dir]`

Corrige as filas existentes e o que a gravação imediata perdeu. **A fila é cache; o estado do PR é a verdade.**

1. Candidatas: tasks fora de `merged` nas iniciativas ativas, ou só na de `--iniciativa`.
2. **Uma** chamada `gh pr list --state merged --limit 300 --json number,headRefName,mergedAt,title`, e no máximo 20 `gh pr view <n> --json state,mergedAt` para PRs registrados que não vieram na lista. Toda chamada passa por um executor com prazo de 10 s, sem TTY (reúso de `ferramentas.RodarSemTerminal`), e o total fica limitado a 30 s.
3. **Casamento:**
   - Task com `PR` registrado: o PR registrado decide. `MERGED` promove; aberto ou fechado sem merge não muda nada.
   - Task sem `PR` (fila legada): só PRs mesclados cuja `headRefName` contém `/<sufixo>-` ou termina em `/<sufixo>`, em que `<sufixo>` é o task ID sem `feat-`/`fix-` (por exemplo `104-19c`). A branch da spec de um fix (lida do cabeçalho `**Branch da spec:**` do arquivo da spec) fica fora. Com mais de um candidato, ou nenhum, não muda nada e avisa.
4. **Promoção:** `approved` vira `merged`. Outro status com PR mesclado casado vira `merged` com o aviso `estado local defasado (<status> → merged, PR #n)`. É o caso das filas da `main`: um PR só é mesclado depois do `conforme` do HEAD (barreira da feat-106-21), então o merge prova o parecer.
5. `--dry-run` lista o que mudaria e não escreve (`ARQ-05`).
6. **Sem `gh`, sem autenticação, sem rede ou com o prazo estourado:** a fila não é tocada. Sai com código 0 e imprime um aviso com o motivo (`aviso: reconciliação pulada: gh ausente`). Com VCS `nenhum`, avisa que não há PR para consultar.
7. A saída diz quantas tasks foram promovidas, por qual PR, e os avisos.

### 4. Leitores

- `EligibleTasks`: a dependência só libera com `queue.Mesclada`. Comentário e docstring são atualizados.
- `EstadosDaFila`: `merged` → `TaskMesclada`; `approved` → `OndaEmAndamento`. `opcaoDaFeature` e o laço de tasks soltas pulam `queue.Concluida`. Uma dependente de `approved` aparece em `bloqueadas` com "espera X mesclada".
- `forge queue opcoes` **continua só leitura e sem rede**. Quando há tasks `approved` sem `merged`, imprime no fim (no JSON, no campo `aguardam_merge`): `N task(s) aprovadas aguardam merge; depois do merge rode forge queue merged ou forge queue reconcile`.
- **Compatibilidade de exibição:** quem hoje trata `approved` como concluída passa a usar `queue.Concluida`, e `merged` aparece como concluída. São eles: `status_live.go`, `status_short.go`, `survey/queue_drilldown.go`, `survey/task_detail.go`, `monitor/tokens.go`, `archive.go` (`pendingReason`), `worktree_gc.go`, o resumo de `queue.go:553` e `cmd/forge-sdd/queue.go:450`. O `forge status` e o painel não fazem chamada de rede.
- Binário antigo lendo `merged`: a dependente fica bloqueada, o que é seguro; a task não conta como concluída no painel antigo. Isso vai registrado na release note.

### 5. Skills e regra

- `implementar.md` (e template): na seção 3, passo 1, rode `forge queue reconcile` antes de `forge queue opcoes`. Novo passo depois do merge: `forge queue merged <tasks> --pr <n>` na raiz principal. "Bloqueada" quer dizer dependência não `merged`.
- Rule `sdd-fluxo-e-portao.md` (e template), linha **Quem executa**: depois do merge, o agente marca `merged` (`forge queue merged`) e reconcilia. O agente executa esses dois sem devolver ao humano.
- `sdd/spec/flows.md` §3 e `sdd/spec/concepts.md` (linhas "Status de Task por Iniciativa" e "Filas por Estação") citam `merged` e `queue.Mesclada`/`queue.Concluida`.

## Modelo do módulo

**Enxuto** (`ARQ-11`). O conceito "estado da task na fila" já tem casa em `internal/queue`, e o fix acrescenta um status e dois campos. A consulta ao `gh` entra no adaptador que já existe (`internal/vcs`), com dois métodos de leitura. `cmd/` só adapta dois subcomandos e duas flags. Não há pacote novo.

## Decisões do projeto aplicadas

- **ADR-0012** (status por iniciativa, `SetTaskStatuses` sem regressão): mantida e estendida a `merged`.
- **ADR-0015** (modo chat em subagentes): o Líder, na raiz, é quem grava `merged`. Os worktrees não precisam escrever na fila da raiz.
- **ADR-0021** (`queue handoff` depreciado): `forge queue opcoes` segue a porta do `/implementar`, só leitura.
- **ADR-0022** (spec numa branch, código em uma branch por feature): seguida neste fix.
- **feat-106-21** (barreira do `gh pr ready`/`merge` pelo parecer do HEAD): é o que permite promover para `merged` um status defasado.
- **feat-106-24c** (dependência mesclada, não aberta): é a regra que o fix passa a cumprir.
- `ARQ-01`: domínio em `internal/queue` e `internal/pipeline`, `cmd/` só adapta. `ARQ-04`: só a biblioteca padrão. `ARQ-05`: `--dry-run` sem escrita. `DUP-01`: uma regra de "mesclada" (`queue.Mesclada`) e uma de "concluída" (`queue.Concluida`). `COD-03`: erros com contexto. `SEG-03`: `gh` por argv, sem shell.
- **Fluxos:** "Estados das tasks da fila" (`flows.md` §3) ganha `merged`. "Modo chat: pipeline em subagentes" ganha o passo pós-merge.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Status de merge na fila | `internal/queue/queue.go` | Seis status, nenhum de merge | Criar `StatusMerged` |
| Campo de PR na task | `QueueItem`, `FeatureState` | Não existe; o PR fica em `bus.Job.PR` | Criar `PR`/`MergedAt` no item; ler `bus.Job.PR` no `pr-opened` |
| Atualizar status em lote, com trava | `queue/taskstatus.go` (`mutateTasks`, `SetTaskStatuses`) | Serve | Reusar em `MarcarMesclada` |
| Gravar respeitando `state/<sid>.json` | `queue/state.go` (`saveItem`) | Serve | Reusar |
| Consultar PR no GitHub | `vcs.Adaptador` (`ProcurarPRAberto`, `gh pr list --head`) | Só PR aberto | Acrescentar `ListarPRsMesclados` e `EstadoDoPR` ao adaptador; `nenhum` devolve `ErrSemPR` |
| Executor com prazo e sem TTY | `ferramentas.RodarSemTerminal` (10 s, feat-104-19d) | Serve como `vcs.Runner` | Reusar; não criar outro executor |
| "Mesclada" na onda | `pipeline.PodeComecar`, `TaskMesclada` | Serve | Manter; só muda a tradução em `EstadosDaFila` |
| Status de fix entregue | `archive.go` `fixDoneStatuses` | Já aceita `merged` no cabeçalho do fix | Manter |
| Descobrir a iniciativa sem a branch | `layout.ListInitiatives`, `LoadForInitiative` | Serve | Reusar |
| Skills e auto-skills | `.agents/skills/` | Nada sobre reconciliar a fila | Atualizar `implementar.md` e a rule |

## Dependências novas

Nenhuma (`ARQ-04`, `SEG-07`).

## Rules e IDs da Constituição Aplicáveis

| Rule | IDs |
|---|---|
| `sdd-arquitetura` | `ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-05`, `ARQ-06`, `ARQ-11` |
| `sdd-codigo-e-testes` | `COD-01`, `COD-02`, `COD-03`, `COD-04`, `TST-01`, `TST-02`, `TST-03`, `TST-04` |
| `sdd-reuso-e-duplicacao` | `DUP-01`, `DUP-02` |
| `sdd-seguranca` | `SEG-01`, `SEG-03`, `SEG-07` |
| `sdd-fluxo-e-portao` | `FLX-01`, `FLX-02`, `GOV-01` |

## Split proposto

| Feature | Tamanho | Depende de | Arquivos principais |
|---|---|---|---|
| `feat-104-20a` status `merged` e `forge queue merged` | M | nenhuma | `internal/queue/{queue,state,taskstatus}.go`, `internal/queue/mesclada.go` (novo), leitores do item 4 (só `queue.Concluida`), `cmd/forge-sdd/queue.go` (`merged`, `review --pr`), `cmd/forge-sdd/worker.go` (`pr-opened` grava `PR`) |
| `feat-104-20b` reconciliação e regra de dependência | M | 20a mesclada | `internal/vcs/{vcs,github,nenhum}.go`, `internal/queue/reconciliar.go` (novo), `internal/queue/queue.go` (`EligibleTasks`), `internal/pipeline/handoff.go`, `cmd/forge-sdd/queue.go` (`reconcile`, aviso do `opcoes`) |
| `feat-104-20c` skill, regra e documentação | P | 20a mesclada (paralela à 20b) | `implementar.md` e template, `sdd-fluxo-e-portao.md` e template, golden, `sdd/spec/flows.md`, `sdd/spec/concepts.md` |

Na 20a, `merged` já conta como concluída e a dependência aceita `approved` ou `merged`, para não travar filas antigas antes da reconciliação. A 20b troca a regra para só `merged`, junto da reconciliação que converte as filas antigas. A 20b e a 20c tocam arquivos diferentes. A 20a e a 20b tocam `cmd/forge-sdd/queue.go` em sequência.

## Testes a escrever (`TST-03`)

| Teste | Pacote | Prova |
|---|---|---|
| `TestMarcarMesclada_ApprovedViraMerged` | `queue` | Grava `merged`, `PR` e `MergedAt`; reaplicar não muda nada |
| `TestMarcarMesclada_RecusaForaDeApproved` | `queue` | Negativo: `queued` e `review_pending` recusados, fila intacta |
| `TestSetTaskStatuses_NaoRegrideMerged` | `queue` | Negativo: `merged` não volta para `review_pending` nem `blocked` |
| `TestConcluida_ApprovedEMerged` | `queue` | Tabela dos dois predicados |
| `TestEligibleTasks_DependenciaApprovedNaoLibera` | `queue` | Negativo: dependência `approved` com PR aberto mantém a dependente fora |
| `TestEligibleTasks_DependenciaMergedLibera` | `queue` | Dependência `merged` libera |
| `TestOpcoesDeHandoff_ApprovedBloqueiaComEsperaMesclada` | `pipeline` | Negativo: feature dependente de `approved` cai em `bloqueadas` com "espera X mesclada" |
| `TestOpcoesDeHandoff_MergedOferece` | `pipeline` | Dependente de `merged` aparece em `features` |
| `TestReconciliar_PRRegistradoMesclado` | `queue` | `approved` com PR `MERGED` vira `merged` |
| `TestReconciliar_PRAbertoNaoMuda` | `queue` | Negativo: PR `OPEN` deixa `approved` |
| `TestReconciliar_SemGhNaoAlteraFila` | `queue` | Negativo: executor devolve "gh não encontrado"; bytes do `queue.json` idênticos; aviso emitido; sem erro |
| `TestReconciliar_PrazoEstouradoNaoAlteraFila` | `queue` | Negativo: executor devolve `ferramentas.ErrPrazo`; fila idêntica |
| `TestReconciliar_LegadoPorBranch` | `queue` | Fila sem `PR`, `queued`, um PR mesclado `fix/104-19c-...`: vira `merged` com aviso de estado defasado |
| `TestReconciliar_LegadoAmbiguoOuBranchDaSpecNaoMuda` | `queue` | Negativo: dois candidatos, ou só a branch da spec do fix: não muda |
| `TestReconciliar_DryRunNaoEscreve` | `queue` | `--dry-run` lista e não grava |
| `TestQueueMergedCmd_ExigePRNoGithub` | `cmd/forge-sdd` | Negativo: sem `--pr` com VCS `github` sai com erro |
| `TestStatusLive_MergedContaComoConcluida` | `pipeline` | `merged` entra nas concluídas do `forge status --live` |

Os testes de reconciliação usam um `vcs.Runner` falso (`TST-04`). Nenhum teste chama `gh` de verdade.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
# modelo e gravação imediata (20a)
go test ./internal/queue -list 'TestMarcarMesclada_ApprovedViraMerged' | grep -F 'TestMarcarMesclada_ApprovedViraMerged'
go test ./internal/queue -list 'TestConcluida_ApprovedEMerged' | grep -F 'TestConcluida_ApprovedEMerged'
go test ./internal/queue -run 'TestMarcarMesclada_ApprovedViraMerged|TestConcluida_ApprovedEMerged' -count=1
# negativo: só approved vira merged pela gravação imediata
go test ./internal/queue -list 'TestMarcarMesclada_RecusaForaDeApproved' | grep -F 'TestMarcarMesclada_RecusaForaDeApproved'
go test ./internal/queue -run 'TestMarcarMesclada_RecusaForaDeApproved' -count=1
# negativo: merged não regride
go test ./internal/queue -list 'TestSetTaskStatuses_NaoRegrideMerged' | grep -F 'TestSetTaskStatuses_NaoRegrideMerged'
go test ./internal/queue -run 'TestSetTaskStatuses_NaoRegrideMerged' -count=1
# negativo: sem --pr no github o comando recusa
go test ./cmd/forge-sdd -list 'TestQueueMergedCmd_ExigePRNoGithub' | grep -F 'TestQueueMergedCmd_ExigePRNoGithub'
go test ./cmd/forge-sdd -run 'TestQueueMergedCmd_ExigePRNoGithub' -count=1
# regra de dependência (20b)
# negativo: approved com PR aberto não é dependência pronta
go test ./internal/queue -list 'TestEligibleTasks_DependenciaApprovedNaoLibera' | grep -F 'TestEligibleTasks_DependenciaApprovedNaoLibera'
go test ./internal/queue -list 'TestEligibleTasks_DependenciaMergedLibera' | grep -F 'TestEligibleTasks_DependenciaMergedLibera'
go test ./internal/queue -run 'TestEligibleTasks_DependenciaApprovedNaoLibera|TestEligibleTasks_DependenciaMergedLibera' -count=1
go test ./internal/pipeline -list 'TestOpcoesDeHandoff_ApprovedBloqueiaComEsperaMesclada' | grep -F 'TestOpcoesDeHandoff_ApprovedBloqueiaComEsperaMesclada'
go test ./internal/pipeline -list 'TestOpcoesDeHandoff_MergedOferece' | grep -F 'TestOpcoesDeHandoff_MergedOferece'
go test ./internal/pipeline -run 'TestOpcoesDeHandoff_ApprovedBloqueiaComEsperaMesclada|TestOpcoesDeHandoff_MergedOferece' -count=1
# reconciliação (20b)
go test ./internal/queue -list 'TestReconciliar_PRRegistradoMesclado' | grep -F 'TestReconciliar_PRRegistradoMesclado'
go test ./internal/queue -list 'TestReconciliar_LegadoPorBranch' | grep -F 'TestReconciliar_LegadoPorBranch'
go test ./internal/queue -list 'TestReconciliar_DryRunNaoEscreve' | grep -F 'TestReconciliar_DryRunNaoEscreve'
go test ./internal/queue -run 'TestReconciliar_PRRegistradoMesclado|TestReconciliar_LegadoPorBranch|TestReconciliar_DryRunNaoEscreve' -count=1
# negativo: PR aberto não promove
go test ./internal/queue -list 'TestReconciliar_PRAbertoNaoMuda' | grep -F 'TestReconciliar_PRAbertoNaoMuda'
go test ./internal/queue -run 'TestReconciliar_PRAbertoNaoMuda' -count=1
# negativo: sem gh ou com prazo estourado a fila fica intacta
go test ./internal/queue -list 'TestReconciliar_SemGhNaoAlteraFila' | grep -F 'TestReconciliar_SemGhNaoAlteraFila'
go test ./internal/queue -list 'TestReconciliar_PrazoEstouradoNaoAlteraFila' | grep -F 'TestReconciliar_PrazoEstouradoNaoAlteraFila'
go test ./internal/queue -run 'TestReconciliar_SemGhNaoAlteraFila|TestReconciliar_PrazoEstouradoNaoAlteraFila' -count=1
# negativo: legado ambíguo ou só a branch da spec não promove
go test ./internal/queue -list 'TestReconciliar_LegadoAmbiguoOuBranchDaSpecNaoMuda' | grep -F 'TestReconciliar_LegadoAmbiguoOuBranchDaSpecNaoMuda'
go test ./internal/queue -run 'TestReconciliar_LegadoAmbiguoOuBranchDaSpecNaoMuda' -count=1
# compatibilidade de exibição
go test ./internal/pipeline -list 'TestStatusLive_MergedContaComoConcluida' | grep -F 'TestStatusLive_MergedContaComoConcluida'
go test ./internal/pipeline -run 'TestStatusLive_MergedContaComoConcluida' -count=1
# os comandos existem
go run ./cmd/forge-sdd queue merged --help | grep -F -- '--pr'
go run ./cmd/forge-sdd queue reconcile --help | grep -F -- '--dry-run'
# skill e regra registram o passo pós-merge (20c)
grep -F 'forge queue merged' .agents/skills/sdd-build/references/implementar.md
grep -F 'forge queue reconcile' .agents/skills/sdd-build/references/implementar.md
grep -F 'forge queue merged' internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl
grep -F 'forge queue merged' .agents/rules/sdd-fluxo-e-portao.md
grep -F 'forge queue merged' internal/scaffold/templates/.agents/rules/sdd-fluxo-e-portao.md.tmpl
grep -F 'merged' sdd/spec/flows.md
# negativo: nenhum leitor de dependência compara com StatusApproved
if grep -nE 'parent\.Status != StatusApproved' internal/queue/queue.go; then exit 1; fi
if grep -nF 'ele vale como mesclada' internal/pipeline/handoff.go; then exit 1; fi
# sem regressão
go test ./internal/queue ./internal/pipeline ./internal/survey ./internal/monitor ./internal/scaffold ./cmd/forge-sdd -count=1
go vet ./...
```

## Fora de escopo

- Disparar o `gh pr merge` pelo forge: o merge segue com o humano (rule "Quem executa").
- Webhook ou consulta periódica ao GitHub: a reconciliação roda por comando e no início do handoff.
- Levar ao `queue.json` da `main` o que os worktrees gravam (`complete`/`review`): a reconciliação torna isso desnecessário para dependência. O resto fica para outro fix, se for preciso.
- Azure DevOps (adaptador adiado).
- Mudar o arquivamento automático: ele continua aceitando `approved` ou `merged` (`queue.Concluida`).

## Decisões do dono (aprovadas em 2026-12-01: valem as 3 recomendações)

1. **Estado defasado:** a reconciliação promove a `merged` também `queued`/`review_pending` com PR mesclado casado, com aviso. É recomendado: corrige as filas da `main` de hoje. A alternativa é promover só `approved`, mas aí as filas da 104 e da 115 ficam travadas até marcação manual.
2. **Legado sem PR registrado:** casar pela branch, com as exclusões do item 3.3 (recomendado). A alternativa é exigir `forge queue merged --pr` à mão para cada task antiga.
3. **Transição em duas etapas** (20a aceita os dois status, 20b exige `merged`), para não travar filas no meio do caminho (recomendado).
