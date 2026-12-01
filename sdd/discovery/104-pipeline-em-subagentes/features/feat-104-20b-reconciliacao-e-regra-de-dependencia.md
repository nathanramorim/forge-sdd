# feat-104-20b: reconciliação da fila e regra de dependência só `merged`

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-20` (`fixes/fix-104-20-status-merged-na-fila.md`), itens 3 e 4 (leitores) do Desenho
**Versão alvo:** 5.3.4-beta
**Status:** implementada (aguarda revisão)
**Tamanho:** M
**Depende de:** feat-104-20a

## Objetivo

A fila é cache; o estado do PR é a verdade. `forge queue reconcile` consulta o GitHub uma vez, com prazo, e promove a `merged` as tasks cujo PR foi mesclado, corrigindo as filas da `main` de hoje e o que a gravação imediata perdeu. Com a reconciliação no lugar, a regra de dependência troca para **só `merged`** (`queue.Mesclada`) em `EligibleTasks` e no `OpcoesDeHandoff`, encerrando a etapa transitória da feat-104-20a. `forge queue opcoes` segue só leitura e sem rede, e avisa das tasks aprovadas que aguardam merge.

## Modelo do módulo

**Enxuto** (`ARQ-11`): a consulta ao `gh` entra no adaptador que já existe (`internal/vcs`) com dois métodos de leitura; a regra de casamento e promoção nasce em `internal/queue`; `cmd/` só adapta um subcomando e um aviso. Sem pacote novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/vcs/vcs.go` | `:58` (`Adaptador`): `ListarPRsMesclados(dir string, limite int) ([]PRMesclado, error)` e `EstadoDoPR(dir string, numero int) (EstadoPR, error)` |
| `internal/vcs/github.go` | `gh pr list --state merged --limit 300 --json number,headRefName,mergedAt,title` e `gh pr view <n> --json state,mergedAt`, por argv |
| `internal/vcs/nenhum.go` | os dois métodos devolvem `ErrSemPR`, sem chamada externa |
| `internal/queue/reconciliar.go` (novo) | `Reconciliar(dir string, opts OpcoesReconciliar) (Relatorio, error)` |
| `internal/queue/reconciliar_test.go` (novo) | testes dos critérios, com `vcs.Runner` falso |
| `internal/queue/queue.go` | `:437` (`EligibleTasks`): a dependência só libera com `queue.Mesclada`; docstring de `:364` atualizada |
| `internal/pipeline/handoff.go` | `:151-170` (`EstadosDaFila`): `merged` → `TaskMesclada`, `approved` → `OndaEmAndamento`; sai o comentário "ele vale como mesclada"; dependente de `approved` cai em `bloqueadas` com "espera X mesclada" |
| `internal/pipeline/handoff_test.go` | `TestOpcoesDeHandoff_ApprovedBloqueiaComEsperaMesclada`, `TestOpcoesDeHandoff_MergedOferece` |
| `internal/queue/queue_test.go` | `TestEligibleTasks_DependenciaApprovedNaoLibera`, `TestEligibleTasks_DependenciaMergedLibera` |
| `cmd/forge-sdd/queue.go` | subcomando `reconcile [--iniciativa <id>] [--dry-run] [--dir]`; `opcoes` imprime o aviso e o campo JSON `aguardam_merge` |

### Reconciliação

1. Candidatas: tasks fora de `merged` nas iniciativas ativas, ou só na de `--iniciativa`.
2. **Uma** chamada `ListarPRsMesclados` (limite 300) e no máximo 20 `EstadoDoPR` para PRs registrados que não vieram na lista. Executor `ferramentas.RodarSemTerminal` (10 s por chamada, sem TTY); total limitado a 30 s.
3. **Casamento:** task com `PR` registrado: o PR decide (`MERGED` promove; aberto ou fechado sem merge não muda). Task sem `PR` (legado, decisão 2 do dono): só PR mesclado cuja `headRefName` contém `/<sufixo>-` ou termina em `/<sufixo>` (`<sufixo>` = task ID sem `feat-`/`fix-`); a branch da spec do fix (cabeçalho `**Branch da spec:**`) fica fora; zero ou mais de um candidato: não muda e avisa.
4. **Promoção:** `approved` → `merged`. Outro status com PR mesclado casado → `merged` com o aviso `estado local defasado (<status> → merged, PR #n)` (decisão 1 do dono; a barreira da feat-106-21 garante que o merge prova o parecer).
5. `--dry-run` lista e não escreve (`ARQ-05`).
6. Sem `gh`, sem autenticação, sem rede ou prazo estourado: a fila não é tocada; código 0 e `aviso: reconciliação pulada: <motivo>`. VCS `nenhum`: avisa que não há PR para consultar.
7. Saída: tasks promovidas, por qual PR, e os avisos. A gravação usa `MarcarMesclada` (feat-104-20a), com a promoção de estado defasado como única exceção à recusa fora de `approved`.

## Decisões do projeto aplicadas

- **ADR-0012:** sem regressão de `merged`; a reconciliação só promove.
- **ADR-0021:** `forge queue opcoes` segue a porta do `/implementar`, só leitura e sem rede.
- **feat-106-21:** a barreira do `gh pr ready`/merge pelo parecer do HEAD justifica promover status defasado.
- **feat-106-24c:** "dependência mesclada, não aberta"; esta feature passa a cumprir.
- **Decisões 1, 2 e 3 do dono (2026-12-01):** promove estado defasado com aviso; legado casa pela branch com as exclusões; aqui termina a etapa transitória.
- `ARQ-01`: `gh` só em `internal/vcs`; regra em `internal/queue`; `cmd/` adapta. `ARQ-02`: `queue` recebe o adaptador por injeção, sem ciclo. `ARQ-05`: `--dry-run` sem escrita. `DUP-01`: dependência só por `queue.Mesclada`. `SEG-03`: `gh` por argv, sem shell. `COD-03`: avisos com o motivo.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Consultar PR no GitHub | `internal/vcs/vcs.go:58` `Adaptador` (`ProcurarPRAberto`) | só PR aberto | estender | dois métodos de leitura no mesmo adaptador |
| Executor com prazo e sem TTY | `internal/ferramentas/github.go:62` `RodarSemTerminal`, `ErrPrazo` | serve como `vcs.Runner` | reusar | não criar outro executor |
| Gravar `merged` com trava | `queue.MarcarMesclada` (feat-104-20a) | serve | reusar | uma só escrita |
| "Mesclada" na onda | `pipeline.PodeComecar`, `TaskMesclada` | serve | manter | só muda a tradução em `EstadosDaFila` |
| Regra de dependência | `internal/queue/queue.go:437` | aceita `approved`/`merged` (20a) | alterar | só `queue.Mesclada` |
| Branch da spec do fix | cabeçalho `**Branch da spec:**` | existe nas specs | reusar | exclusão no casamento legado |

## Dependências novas

`Nenhuma` (`ARQ-04`, `SEG-07`). O `gh` já é exigido pela feat-97-08.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `COD-01`, `COD-02`, `COD-03`, `COD-04`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-03`, `SEG-07`, `FLX-01`, `FLX-02`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
# regra de dependência
# negativo: approved com PR aberto não é dependência pronta
go test ./internal/queue -list 'TestEligibleTasks_DependenciaApprovedNaoLibera' | grep -F 'TestEligibleTasks_DependenciaApprovedNaoLibera'
go test ./internal/queue -list 'TestEligibleTasks_DependenciaMergedLibera' | grep -F 'TestEligibleTasks_DependenciaMergedLibera'
go test ./internal/queue -run 'TestEligibleTasks_DependenciaApprovedNaoLibera|TestEligibleTasks_DependenciaMergedLibera' -count=1
go test ./internal/pipeline -list 'TestOpcoesDeHandoff_ApprovedBloqueiaComEsperaMesclada' | grep -F 'TestOpcoesDeHandoff_ApprovedBloqueiaComEsperaMesclada'
go test ./internal/pipeline -list 'TestOpcoesDeHandoff_MergedOferece' | grep -F 'TestOpcoesDeHandoff_MergedOferece'
go test ./internal/pipeline -run 'TestOpcoesDeHandoff_ApprovedBloqueiaComEsperaMesclada|TestOpcoesDeHandoff_MergedOferece' -count=1
# reconciliação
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
go run ./cmd/forge-sdd queue reconcile --help | grep -F -- '--dry-run'
# negativo: nenhum leitor de dependência compara com StatusApproved
if grep -nE 'parent\.Status != StatusApproved' internal/queue/queue.go; then exit 1; fi
if grep -nF 'ele vale como mesclada' internal/pipeline/handoff.go; then exit 1; fi
go vet ./... && go test ./internal/queue ./internal/pipeline ./internal/vcs ./cmd/forge-sdd -count=1
```

**Teste negativo obrigatório (`TST-03`, `TST-04`):** os testes de reconciliação usam um `vcs.Runner` falso; nenhum chama `gh` de verdade. `TestReconciliar_SemGhNaoAlteraFila` e `TestReconciliar_PrazoEstouradoNaoAlteraFila` comparam os bytes do `queue.json` antes e depois e falham se mudarem ou se a função devolver erro em vez de aviso.
