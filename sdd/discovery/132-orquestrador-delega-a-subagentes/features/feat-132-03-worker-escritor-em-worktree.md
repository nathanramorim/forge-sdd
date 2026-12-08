# feat-132-03: worker escritor roda em worktree próprio por branch

**Iniciativa:** 132-orquestrador-delega-a-subagentes
**Origem:** 132 RN-4, RN-5, RN-6, D4, D6 (`plan.md`, onda 1; absorve 126-13)
**Status:** aprovada em 06/12/2026 (spec mesclada em d3012b8)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

O worker headless (`forge worker`) roda hoje a CLI na raiz do projeto. Esta feature faz todo worker que escreve (Builder e Discovery) rodar dentro de um worktree exclusivo por branch em `.forge/runtime/worktrees/br-<branch saneada>-<8 hex>`, aberto direto em `job.PR.Branch` e reaproveitado no retrabalho e em tasks da mesma branch. Job cuja branch esteja ocupada (na raiz, em worktree alheio ou por outro worker) é barrado no filtro `aceita` do `bus.ClaimIf` (sem `Requeue` nem gasto de adiamento) e aparece no `forge status` como `aguardando branch livre`. Comandos `forge` executados de dentro do worktree (`bus`, `pipeline pr`, `pipeline pr-opened`, `queue complete`) gravam estado na raiz principal e leem git, gate e iniciativa do worktree; `pipeline worktree add` dentro dele é recusado e o paralelo interno do job isolado passa a 1. O worktree `br-*` só é removido pela limpeza existente quando a branch foi mesclada ou removida e sem trabalho pendente (`RemoveWorktreePath(..., false)`).

## Modelo do módulo

**Enxuto** (`ARQ-11`): `EhRaizPrincipal` vai para `internal/layout` (sem ciclo com `pipeline`); worktrees, lock e worker permanecem em `internal/pipeline` e `internal/harness`; adaptação de `--dir` em `cmd/forge-sdd`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/layout/` e `internal/pipeline/status_reconcilia.go` | move e estende `EhRaizPrincipal` para devolver a raiz candidata via `git rev-parse --git-common-dir` |
| `internal/pipeline/worktree.go`, `worktree_gc.go`, `leque.go` | `CreateWorktree` com parâmetro de branch (`br-<branch>-<8 hex>`); extrai critério `orfaoTemTrabalho`; `classificarWorktree` protege `br-*` até branch mesclada/removida e limpa; helper de resolução raiz vs worktree conferido com `confirmarDentroDeWorktrees`, `EvalSymlinks` e `ListarWorktreesGit` |
| `internal/pipeline/worker.go`, `prompt.go`, `status.go` | escritor roda no worktree da branch; `ClaimIf` barra branch ocupada (`aguardando branch livre`); lock de escritor único por worktree; paralelo interno 1; Reviewer não cria worktree |
| `cmd/forge-sdd/bus.go`, `pipeline.go`, `queue.go` | separam pasta de estado (raiz) e pasta git/iniciativa (worktree); recusam `pipeline worktree add` aninhado |
| `.agents/skills/sdd-build/references/worker-job.md` (+ template e golden) | informa que o job já roda isolado em worktree e grava estado na raiz |

## Decisões do projeto aplicadas

- **ADR-0034 D-6 e D-7:** estado, filas e presença ficam sempre na raiz principal; um único escritor por cópia de trabalho.
- **132 D4 e D6:** absorve o isolamento da 126-13 sem fila `discovery`; paralelo interno 1 em job isolado, sem worktree aninhado.
- **Colisão com a 131:** `worker-job.md` preserva a referência a `main`; quem mesclar depois rebaseia.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Criação e remoção de worktree | `internal/pipeline/worktree.go` (`CreateWorktree`, `RemoveWorktreePath`, `confirmarDentroDeWorktrees`) | cria sob `.forge/runtime/worktrees` | **estender** | parâmetro de branch para `br-*` e reúso de `RemoveWorktreePath(..., false)` (`DUP-01`) |
| Critério conservador de trabalho | `internal/pipeline/leque.go` (`orfaoTemTrabalho`) | dúvida conta como trabalho | **estender** | extrair função única para leque e GC de `br-*` (`DUP-01`) |
| Classificação e lista de worktrees | `internal/pipeline/worktree_gc.go` (`ListarWorktreesGit`, `classificarWorktree`) | lista do git e órfãos | **estender** | reconhecer `br-*` e exigir branch mesclada/removida + limpo |
| Reivindicação filtrada | `internal/bus/store.go` (`ClaimIf`) | predicado `aceita` atômico | **reusar** | barra branch ocupada sem `Requeue` (`DUP-01`) |
| Raiz principal | `internal/pipeline/status_reconcilia.go` (`EhRaizPrincipal`) | detecta `.git` pasta | **mover** | casa única em `internal/layout` (`DUP-01`) |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`SEG-01`, `SEG-02`, `DUP-01`, `DUP-02`, `ARQ-01`, `ARQ-02`, `ARQ-11`, `FLX-02`, `TST-02`, `TST-03`, `TST-04`.

Rules: `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-arquitetura`, `sdd-fluxo-e-portao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./internal/pipeline -run '^(TestWorkerEscritorRodaNoWorktree|TestGcWorktreeDeBranchSoSaiComBranchMesclada|TestWorkerRevisorNaoCriaWorktree|TestWorkerVariasTasksUmWorktreePorBranch|TestPromptParaleloInternoUmNoJobIsolado|TestUmEscritorPorWorktree|TestOrquestradorNaoAlcancaOutroProjeto|TestWorktreeDoJobNaBranchDaFeature)$' -count=1
go test ./cmd/forge-sdd -run '^TestComandosNoWorktreeGravamNaRaiz$' -count=1
# negativo: escritor nunca na raiz; branch ocupada não começa; worktree com trabalho não sai; aninhamento e outra raiz recusados
go test ./internal/pipeline -list '^TestUmEscritorPorWorktree$' | grep -x TestUmEscritorPorWorktree >/dev/null
go test ./cmd/forge-sdd -list '^TestComandosNoWorktreeGravamNaRaiz$' | grep -x TestComandosNoWorktreeGravamNaRaiz >/dev/null
```

**Testes negativos obrigatórios (`TST-03`):** `TestWorkerEscritorRodaNoWorktree` falha se `Dir` for a raiz; `TestGcWorktreeDeBranchSoSaiComBranchMesclada` falha se `br-*` com branch viva ou trabalho for removido ou apagar branch; `TestUmEscritorPorWorktree` falha se aceitar segundo escritor; `TestOrquestradorNaoAlcancaOutroProjeto` falha se alcançar outra raiz; `TestComandosNoWorktreeGravamNaRaiz` falha se criar `.forge/` no worktree ou aceitar `worktree add` aninhado; `TestWorktreeDoJobNaBranchDaFeature` falha se reivindicar branch ocupada ou colidir `fix/a--b` com `fix--a/b`.
