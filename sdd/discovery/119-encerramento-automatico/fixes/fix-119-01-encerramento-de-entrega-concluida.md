# fix-119-01 — Entrega concluída no mundo real não encerra tarefas nem iniciativa

**Branch da spec:** `docs/119-01-status-reconcilia` (só a spec; a correção vai em uma branch por feature, ADR-0022)
**Origem:** relato do `hub-busize` (iniciativas `3c23-onboarding-enxuto` e `f52d`) e conferência manual da fila em 01/12/2026 (PR #371: 103 tasks entregues estavam defasadas; PR #372: 20 iniciativas arquivadas à mão).
**Tamanho:** `M+` (cinco tasks, ver "Divisão em tasks")
**Status:** `split-feito` (features `feat-119-01a` a `feat-119-01e`)
Aprovação da spec: aprovada em 01/12/2026, pelo dono ([Seguir] e construir, por AskUserQuestion)

## Sintoma

Trabalho entregue (PR mesclado) não vira "concluído" sozinho. A fila e o `status.md` ficam defasados, a iniciativa segue ativa no `forge status` e ninguém sugere `/archive`. Em 01/12/2026, depois do #371 e do #372, o `forge status` ainda lista 25 iniciativas "ativas": várias são discoveries de backlog sem fila (107, 109, 110, 111, 114, 115, 116, 120, 121, 126, 128, 66, 67, 68, 93), misturadas com as que têm trabalho aberto.

## Feature Correlacionada

- **Arquivos de origem:** `sdd/discovery/105-experiencia-cli-e-harness/features/feat-105-05-status-esconde-concluida.md`; `internal/pipeline/status_short.go` (`IsConcluded`, `initiativeActive`); `internal/pipeline/archive.go` (`ListArchiveCandidates`, `pendingReason`); `internal/layout/scan.go` (`buildInitiative`); `internal/queue/reconciliar.go` (fix-104-20, `Reconciliar`, `branchServe`); `internal/queue/mesclada.go` (`Concluida`, `MarcarMesclada`).
- **Causas-raiz (confirmadas no código e na conferência de 01/12):**
  1. **Ninguém reconcilia na hora da consulta.** `forge queue reconcile` (fix-104-20) existe, mas só roda quando alguém lembra; o `forge status` lê a fila crua.
  2. **O casamento só conhece a branch.** `branchServe` exige `<tipo>/<número da task>` na branch. Ficam de fora: PR de consolidação vindo da branch da iniciativa (#77, `feat/81-tokens-por-janela-e-reset-suave`, sem spec nos arquivos), PR com várias features (#78, #307: branch sem número, mas tocam as specs `feat-84-0x`, `feat-125-0x`) e PR cujo título traz o ID (`feat(104-21b): …`).
  3. **Três critérios de "concluída".** `pipeline.IsConcluded` aceita `completed`, `approved`, `merged` e `done`; `queue.Concluida` aceita só `approved` e `merged` (usado por `pendingReason`, `Reconciliar` e `MarcarMesclada`). O status legado `completed` some do `status`, mas trava o `archive` e a reconciliação o trata como aberto.
  4. **Sem saída manual para o que a reconciliação não acha.** `forge queue merged` recusa o lote se alguma task não estiver `approved`.
  5. **Iniciativa sem fila nunca é concluída nem backlog.** `ListArchiveCandidates` descarta `len(q.Items)==0` e o `status` a mostra como ativa.
  6. **Fix em `fixes/` segura a iniciativa pela linha `**Status:**` crua.** `pendingReason` trata como pendente todo fix cujo primeiro termo do `**Status:**` não é `done`, `approved` ou `merged`: rascunho que nunca foi aprovado (`spec`), fix já dividido em features mescladas (`split-feito`, `aprovada (split em …)`) e fix entregue com o `**Status:**` esquecido (fix-118-01, mesclado no #280, ainda diz `spec`). Além disso, o casamento com a fila compara `approved[m[1]]` com o ID curto (`fix-101-01`), mas a fila grava o ID longo (`fix-101-01-alinhar-readme-e-design-system`): o fix enfileirado e mesclado continua pendente.
  7. **Linha "arquivada" sem a pasta movida.** O `AutoArchiveInitiative` só grava depois de mover, mas a linha chega por outros caminhos: escrita à mão pela sessão do `/archive` (118, PR #285, formato livre) ou mesclada numa branch sem o move (88, linha de 18/11 entrou pelo PR #100). `logHasArchive` só evita a duplicata quando o texto bate exatamente.
- **Evidência:** caso do `hub-busize`; diff do #371 (103 tasks); `gh pr view 77 78 307 --json headRefName,files`; conferência do #372 (tabela abaixo).

### Por que as 9 iniciativas com a fila toda `merged` não foram arquivadas (origin/main em 32e1ee9)

| Iniciativa | Motivo hoje (`pendingReason`) | Com o critério novo (item 2a) |
|---|---|---|
| 80 | fix-80-01 em `spec` (aguarda aprovação) | candidata (rascunho não segura; vira aviso) |
| 88 | fix-88-01, 02, 03 em `ready`, sem task na fila; linha "arquivada" de 18/11 no progress-log | segue presa: fix aprovado sem fila |
| 97 | fix-97-01 e 02 em `spec` | candidata |
| 101 | fix-101-01 `ready`, mesclado na fila, mas o ID longo não casa com o curto | candidata (casa por número) |
| 104 | fix-104-13 `review`, 104-16 `ready`, 104-17 aprovado sem fila (18 a 21 já divididos e mesclados) | segue presa por 13, 16 e 17 |
| 106 | 13 fixes em `spec`; 106-38 aprovado e 106-39 `implementado`, sem fila | segue presa por 38, 39 e os aprovados sem fila |
| 115 | fix-115-02 `aprovada (split em feat-115-05)`, feature mesclada | candidata (split entregue) |
| 118 | 118-04 `implementado`, 118-05 aprovado sem fila; linha "arquivada" de 23/11 escrita à mão no #285 | segue presa por 04 e 05; a linha vira aviso do doctor |
| 124 | fix-124-01 aprovado sem fila | segue presa |

A linha duplicada da 94 não aparece em origin/main (uma só, linha 53 do `progress-log.md`); se existir, está fora do commit. O teste do item 5b cobre a duplicata.

## Modelo do módulo

**Completo** (`ARQ-11`): regras puras em `internal/queue` (casamento, critério de concluída, impressão digital do cache); orquestração e classificação da iniciativa em `internal/pipeline` (`ClassificarIniciativa`, status com reconciliação; `layout` não importa `queue`, `ARQ-02`); adaptadores finos em `cmd/forge-sdd` (`status`, `queue merged`, `queue reconcile`); texto em `.claude/commands/status.md` e no template do `status.md`.

## Dependências novas

Nenhuma (`SEG-07`). O `gh` já é usado pelo adaptador `internal/vcs` (ADR-0036).

## Rules e IDs da Constituição Aplicáveis

`DUP-01`, `DUP-02`, `ARQ-01`, `ARQ-02`, `ARQ-05`, `ARQ-10`, `ARQ-11`, `COD-01`, `COD-03`, `SEG-01`, `SEG-03`, `TST-02`, `TST-03`, `FLX-01`, `GOV-01`. Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`, `sdd-seguranca`.

## Decisões do projeto aplicadas

- **ADR-0015/ADR-0016:** quem grava a fila é a raiz principal, sob a trava (`travarFila`). Em worktree, o `status` reconcilia em modo `--dry-run` e só avisa.
- **ADR-0012:** task concluída nunca regride; `merged` é terminal.
- **ADR-0022:** uma branch por feature do split; esta branch carrega só a spec.
- **ADR-0036:** `gh` no terminal, por argv, com prazo (`SEG-03`); saída saneada antes de imprimir (`SEG-01`, `notify.Sanitize`).
- **fix-104-20 (`merged` + `forge queue reconcile`):** é o único reconciliador (`DUP-01`). Este fix só o chama de outro lugar e amplia o casamento; não cria `forge archive --reconciliar`.
- **Prova de entrega é só PR mesclado** (gate de 23/11, decisão 2, mantida).
- **Nunca arquiva sozinho:** arquivar segue como sugestão (`/archive`).

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Reconciliar fila com PR mesclado | `queue.Reconciliar`, `forge queue reconcile` (fix-104-20) | uma listagem do `gh`, prazo total, degradação com `Pulada`, `--dry-run` | **reusar** no `status`; **estender** o casamento (título, branch da iniciativa, arquivos da spec) |
| Gravar `merged` | `queue.MarcarMesclada`, `gravarMesclada` | grava atômico, só aceita `approved` | **estender**: aceitar `queued`, `review_pending` e `completed` com aviso |
| Critério de concluída | `queue.Concluida`, `pipeline.IsConcluded` | dois critérios divergentes | **unificar** em `queue.Concluida`; `IsConcluded` passa a delegar |
| Esconder concluída | feat-105-05, `initiativeActive` | só olha a fila | **estender** com backlog e `Estado: concluida` |
| Arquivar concluídas | `forge archive --concluidas`, `ListArchiveCandidates` | exige fila não vazia | **estender**: aceitar sem fila com `Estado: concluida` |
| Lista de PRs mesclados | `vcs.Adaptador.ListarPRsMesclados` | já traz `title` | **reusar** o título (a listagem de arquivos saiu com a redução da 01c) |
| Pasta de runtime | `layout.ForgeRuntime` (`.forge/runtime`, no `.gitignore`) | existe | **reusar** para o cache |
| Fix pendente no archive | `pendingReason`, `fixStatusRe`, `fixDoneStatuses` | lê só o 1º termo do `**Status:**`; casa ID curto com ID longo | **substituir** por `queue.EstadoDoFix` (uma regra, usada por archive, status e doctor) |
| Linha do progress-log | `AutoArchiveInitiative`, `logHasArchive` | grava após o move; duplicata só por texto exato | **estender**: casar por ID com fronteira |
| Higiene no doctor | `internal/doctor` | sem checagem de iniciativa entregue | **estender** com avisos (entregue, arquivada sem mover, duplicada, fix rascunho) |

Nada novo duplica conceito.

## Comportamento esperado

### A. Critério único e classificação (task 119-01a)
1. `queue.Concluida(status)` aceita `approved`, `merged` e os legados `completed` e `done`. `pipeline.IsConcluded`, `pendingReason`, `ListArchiveCandidates` e o doctor usam só ela.
2a. **Fix em `fixes/` (função pura `queue.EstadoDoFix`):**
   - **Com task na fila** (casada pelo tipo e número, `fix-101-01` = `fix-101-01-*`): a fila decide.
   - **Dividido em features** (`split-feito` ou `split em feat-…` no `**Status:**`): entregue quando todas as features citadas estão concluídas na fila; feature citada e ausente da fila = pendente.
   - **Aprovado sem fila** (`Aprovação da spec: aprovada`, ADR-0033, ou `**Status:**` com `aprovada`, `ready` ou "Gate 1 aprovado"): pendente, com o motivo `fix <id> aprovado e não enfileirado; rode /split-features ou marque done`.
   - **Em andamento sem fila** (`implementado`, `review`): pendente.
   - **Rascunho** (`spec` sem aprovação, `aguarda Gate 1`, sem `**Status:**`): **não segura** a iniciativa. A pasta inteira vai para `sdd/archive` e o `archive` avisa `levou o fix <id> em rascunho; retome com /novo-fix se ainda valer`; o doctor os mostra como `fix-rascunho-em-iniciativa-entregue`.
   - **Entregue** (`done`, `approved`, `merged`): não segura.
2. Iniciativa classificada por uma função pura `pipeline.ClassificarIniciativa` em: **concluída** (fila com itens, todos concluídos; ou sem fila com `Estado: concluida` no `status.md`); **backlog** (sem fila ou fila vazia, sem `Estado: concluida` e sem fix com `**Status:**` pendente); **ativa** (o resto).
3. `forge status` mostra as ativas como hoje, as de backlog numa linha separada (`Backlog (N): 107, 109, …`) e esconde as concluídas com a sugestão `N iniciativa(s) entregue(s), rode /archive` (nunca arquiva).
4. `forge archive --concluidas` aceita iniciativa sem fila com `Estado: concluida`. Se o `status.md` diz `Estado: concluida` e a fila tem item aberto, avisa a divergência e não arquiva.
5. `forge doctor` avisa (não falha) `iniciativa-entregue-nao-arquivada`.

### A2. Archive honesto no progress-log (task 119-01e)
5a. A linha `Iniciativa <id> concluída e arquivada` só é gravada pelo `AutoArchiveInitiative`, depois do move confirmado (pasta ausente em `sdd/discovery` e presente em `sdd/archive/discovery`). Move que falha não grava nada. A referência `sdd-operacao/references/archive.md` passa a proibir escrever "arquivada" à mão.
5b. A checagem de duplicata casa pelo ID com fronteira (`Iniciativa 118-upgrade-completo-da-beta ` seguido de "arquivada", qualquer texto depois). Linha já existente não é repetida, e o move ainda acontece.
5c. `forge doctor` avisa `arquivada-sem-mover` (linha no progress-log, pasta ainda em `sdd/discovery`) e `arquivada-duplicada` (mais de uma linha para o mesmo ID). Não corrige sozinho.

### B. Reconciliar ao consultar (task 119-01b)
6. `forge status` (snapshot, curto, `--full`, `--compact` e a abertura do `--live`) chama `queue.Reconciliar` antes de ler a fila, com `PrazoTotal` de 4 s e executor com prazo de 4 s por chamada.
7. **Cache curto** em `.forge/runtime/reconciliacao.json`: impressão digital (SHA-256 das tasks candidatas: iniciativa, ID, status, PR, ordenadas) e instante. O `status` não chama o `gh` quando não há candidatas, ou quando a digital é igual e a última consulta tem menos de 10 min (2 min se foi `Pulada`). `forge queue reconcile` ignora o cache e o renova.
8. **Degradação:** sem `gh`, sem rede, prazo estourado ou VCS nenhum, o `status` mostra a fila como está, com uma linha `GitHub não consultado (<motivo>); lista pode estar defasada`, e sai com código 0.
9. Grava só promoções a `merged` com PR mesclado (o que `Reconciliar` já faz). Na raiz principal grava; em worktree roda `DryRun` e avisa `N task(s) entregue(s) não gravadas; rode forge status na raiz principal`.
10. `--sem-reconciliar` desliga a consulta. O `/status` (`.claude/commands/status.md`) diz que a lista já vem reconciliada.

### C. Casamento além da branch (task 119-01c)
11. **Título:** o PR mesclado casa com a task quando o prefixo convencional do título (do início até o `:`) começa por `feat` ou `fix` e traz o número exato da task sob o tipo dela (`feat(104-21b): …`, `fix-119-01: …`, `feat/84-03: …`, `feat(84-01, 84-02): …`). A fronteira vale nos dois lados: `169-01` não casa `69-01`; `104-21`, `104-21b1` e `104-21b-2` não casam `104-21b`; `fix(69-01)` não casa `feat-69-01`. Cada palavra de tipo troca o tipo corrente, então `feat(84-01) e docs(84-02): …` não casa `feat-84-02`. Citação depois do `:`, título sem `:` e prefixo com `revert` ou `reverte` não contam. Vale para qualquer status (fora de concluída, com o aviso de estado defasado que já existe).
12. ~~**Branch da iniciativa**~~ **Retirado** pelo dono em 01/12/2026 (ver Decisões do gate): é evidência fraca e promoveria `approved` com PR aberto.
13. ~~**Arquivos da spec (`--profundo`)**~~ **Retirado** pelo dono em 01/12/2026 (ver Decisões do gate): não prova que o merge veio depois da conclusão e falha com a janela cheia.
14. **Ambiguidade:** task com mais de um PR candidato (pela branch ou pelo título) não é promovida e ganha o aviso que já existe. O título pode servir a várias tasks do mesmo PR, mas nunca a tasks de iniciativas diferentes; a evidência por branch segue a regra atual de PR disputado.
15. Casamento sempre dentro da iniciativa da task; branches de spec e PRs já registrados em outra task continuam excluídos.

### D. Saída manual (task 119-01d)
16. `forge queue merged <task>... --pr N` aceita também tasks em `queued`, `review_pending` e `completed`, com o aviso `<task>: estado local defasado (<status> → merged, PR #N informado à mão)` por task. `running` e `blocked` continuam recusados (lote inteiro, sem gravar). `--pr` segue obrigatório com VCS github.

## Decisões do gate

### Nathan, 2026-12-01, redução da 01c (AskUserQuestion, após a segunda conferência do #377)
5. **Casamento só pela branch da task e pelo título.** Saem a branch da iniciativa (item 12) e os arquivos da spec com `--profundo` (item 13): são evidências fracas, e a 01b roda a reconciliação em todo `forge status`, onde um casamento falso grava `merged` e solta a dependente antes da hora. Os casos #77, #78 e #307 ficam cobertos pela limpeza manual (#371) e pelo `forge queue merged --pr` (01d).

### Nathan, 2026-12-01, Aprovação da spec ([Seguir] e construir)
3. **Fix em rascunho vai junto para o arquivo:** a pasta inteira vai para `sdd/archive`; o archive avisa que levou um fix em rascunho, que pode ser retomado com `/novo-fix`.
4. **Fila gravada pelo `forge status` pode ficar sem commit na raiz:** entra no próximo PR da iniciativa ou do release, como o `queue reconcile` já faz.

### Nathan, 2026-12-01 (vigente)
1. **Reconciliar ao consultar:** "quando eu perguntar o status, essa lista deve estar atualizada". O `forge status` e o `/status` reconciliam com o GitHub antes de mostrar, com prazo curto; sem rede ou sem `gh`, mostram o que há e avisam; gravam só o que tem PR mesclado; nunca arquivam sozinhos. **Substitui a decisão 3 de 23/11.**
2. Reusar `forge queue reconcile` (fix-104-20); `forge archive --reconciliar` sai da spec.

### Nathan, 2026-11-23
1. **Escopo:** um fix só, dentro da iniciativa 119; o Builder divide em tasks na fila. (Mantida; a divisão está abaixo.)
2. **Prova de entrega:** só PR mesclado. "Publicado" (Planning, wiki) não conta. (Mantida.)
3. ~~**Modo:** reconciliar só com `--aplicar`; nada muda sozinho, nem no merge pelo Reviewer.~~ **Substituída** pela decisão 1 de 01/12.
4. **Iniciativa sem fila:** declara-se concluída pela linha `Estado: concluida` no `status.md`. (Mantida.)
5. **hub-busize (f52d e 3c23):** correção manual lá, fora deste repositório. (Mantida.)

## Divisão em tasks (ADR-0022, uma branch por feature)

| Feature | Branch (aberta pelo Builder) | Tamanho | Depende de |
|---|---|---|---|
| `feat-119-01a` critério único, regra do fix e classificação (A) | `feat/119-01a-criterio-unico` | M | nenhuma |
| `feat-119-01b` status reconcilia, cache e degradação (B) | `feat/119-01b-status-reconcilia` | M | `feat-119-01a` |
| `feat-119-01c` casamento pelo título (C; escopo reduzido em 01/12) | `feat/119-01c-casamento-ampliado` | S | nenhuma |
| `feat-119-01d` `queue merged` aceita estado defasado (D) | `feat/119-01d-merged-manual` | S | nenhuma |
| `feat-119-01e` archive honesto no progress-log e doctor (A2) | `feat/119-01e-archive-progress-log` | S | nenhuma |

01a, 01c, 01d e 01e podem correr em paralelo; 01b entra depois de 01a. Specs em `features/`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./internal/queue -run 'Concluida|EstadoDoFix|Reconcili|Casamento|Mesclada|Cache' -count=1
go test ./internal/pipeline -run 'Classificar' -count=1
go test ./internal/pipeline -run 'Concluded|Archive|StatusReconcilia' -count=1
go test ./internal/doctor -run 'ArquivadaSemMover' -count=1
go test ./internal/doctor -run 'Entregue' -count=1
go test ./cmd/forge-sdd -run 'Status|QueueMerged|QueueReconcile|Archive' -count=1
go test ./... -count=1
```

Cada feature traz os seus critérios; abaixo, o conjunto da fix. Testes nomeados obrigatórios (todos com `vcs.Adaptador` falso, sem rede real):

- `TestConcluidaCriterioUnico`: `completed`, `done`, `approved`, `merged` concluem; `IsConcluded`, `pendingReason` e o doctor concordam na mesma tabela.
- `TestEstadoDoFix`: tabela com os casos reais da conferência (80, 88, 97, 101, 104, 106, 115, 118, 124): rascunho não segura; aprovado sem fila e `implementado` seguram; split com features mescladas libera; `fix-101-01` casa com `fix-101-01-alinhar-…` na fila; `fix-10-01` não casa `fix-101-01` (negativo).
- `TestArchiveNaoGravaArquivadaSemMover` (negativo): move que falha (destino sem permissão) não grava a linha no progress-log.
- `TestArchiveNaoDuplicaLinha` (negativo): com a linha já presente em formato livre ("concluída e arquivada: 7 features…"), o archive move a pasta e o progress-log continua com uma linha só para o ID; a linha de `118-x` não conta para `18-x`.
- `TestDoctorArquivadaSemMover`: linha presente e pasta em `sdd/discovery` gera o aviso; duas linhas geram `arquivada-duplicada`.
- `TestClassificarBacklogAtivaConcluida`: sem fila sem marcador = backlog; sem fila com `Estado: concluida` = concluída; sem fila com fix pendente = ativa.
- `TestStatusReconciliaAntesDeMostrar`: PR mesclado promove a task e o `status` já a mostra concluída.
- `TestStatusSemRedeNaoGravaNemTrava` (negativo): adaptador que bloqueia além do prazo; o `status` volta em ≤ 5 s, código 0, fila byte a byte igual, aviso presente.
- `TestStatusSemGhNaoGrava` (negativo): `exec.ErrNotFound`; fila intacta, aviso `gh ausente`.
- `TestStatusCacheNaoChamaGh`: duas chamadas seguidas com a mesma digital fazem uma só consulta ao adaptador; mudar o status de uma task invalida o cache.
- `TestStatusEmWorktreeNaoGrava` (negativo): fora da raiz principal, nada gravado, aviso presente.
- `TestStatusNuncaArquiva` (negativo): iniciativa concluída continua em `sdd/discovery/`; a saída sugere `/archive`.
- `TestCasamentoPorTitulo`: `feat(104-21b): …` promove `feat-104-21b-*`.
- `TestCasamentoTituloNaoCasaTipoOuNumeroVizinho` (negativo, defeito da 20b): `fix(69-01)` não promove `feat-69-01`; `feat(169-01)` não promove `feat-69-01`; `feat(104-21)`, `feat(104-21b1)` e `feat(104-21b-2)` não promovem `feat-104-21b`; `feat(84-01) e docs(84-02): a` não promove `feat-84-02`; prefixo com `revert` ou `reverte` não promove.
- `TestCasamentoOutraIniciativaNaoCasa` (negativo): PR que cita o ID de uma task da iniciativa X não promove a task de mesmo sufixo na iniciativa Y.
- `TestCasamentoAmbiguoNaoPromove` (negativo): título aponta #10 e branch aponta #11 para a mesma task; nada muda, aviso cita os dois.
- `TestQueueMergedAceitaDefasadaComAviso`: `queued`, `review_pending` e `completed` viram `merged` com aviso; `running` e `blocked` recusam o lote sem gravar.

## Fora do escopo

- Heurística sobre texto livre do `status.md` (só o marcador `Estado: concluida`).
- Publicação (Planning, wiki) como prova de entrega.
- Arquivar automaticamente.
- Corrigir os `status.md` do `hub-busize`.
- Commitar a fila atualizada: o `status` grava na árvore da raiz como o `queue reconcile` já grava; o commit entra no próximo PR da iniciativa ou do release (decisão 4 de 01/12).
