# feat-119-01c: reconciliação casa o PR também pelo título, pela branch da iniciativa e pelos arquivos da spec

**Iniciativa:** 119-encerramento-automatico
**Origem:** `fix-119-01` (`fixes/fix-119-01-encerramento-de-entrega-concluida.md`), itens 11 a 15 do Comportamento esperado (seção C)
**Status:** spec aprovada (Aprovação da spec da fix em 01/12/2026)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

Na conferência de 01/12 (PR #371), 103 tasks entregues estavam defasadas porque `branchServe` só acha o PR quando a branch traz `<tipo>/<número da task>`. Ficaram de fora o PR de consolidação vindo da branch da iniciativa (#77, `feat/81-tokens-por-janela-e-reset-suave`), os PRs com várias features (#78, #307: branch sem número, mas tocam as specs) e os PRs com o ID no título (`feat(104-21b): …`). Esta feature amplia o casamento de `queue.Reconciliar` sem criar outro reconciliador e sem ambiguidade.

## Modelo do módulo

**Enxuto** (`ARQ-11`): tudo em `internal/queue/reconciliar.go` (regras puras) e no adaptador `internal/vcs` (uma listagem nova); `cmd/forge-sdd/queue.go` ganha a flag `--profundo`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/queue/reconciliar.go` | `tituloServe`, `branchDaIniciativaServe`, `arquivosServem`; `candidatosLegados` junta as evidências; regra de ambiguidade por evidência |
| `internal/vcs/vcs.go`, `internal/vcs/github.go` | `ListarArquivosDosPRs(dir, limite)` (`gh pr list --state merged --limit 100 --json number,files`, por argv) |
| `cmd/forge-sdd/queue.go` | `queue reconcile --profundo` |

### Contrato

```go
// internal/queue
type OpcoesReconciliar struct { /* … */ Profundo bool }
func tituloServe(titulo, tipo, num string) bool
func branchDaIniciativaServe(branchPR, branchDaFila string) bool

// internal/vcs
type PRArquivos struct { Numero int; Arquivos []string }
ListarArquivosDosPRs(dir string, limite int) ([]PRArquivos, error)
```

- **Título:** casa quando o título traz o tipo e o número exatos (`feat(104-21b)`, `fix-119-01`, `feat/84-03`), com fronteira nos dois lados: `feat(169-01)` não casa `feat-69-01`; `feat(104-21)` não casa `feat-104-21b`; `fix(69-01)` não casa `feat-69-01` (defeito da 20b). Vale para qualquer status; fora de concluída gera o aviso de estado defasado que já existe.
- **Branch da iniciativa:** PR cuja branch é igual ao campo `branch` do `queue.json` promove só as tasks da própria iniciativa já concluídas localmente (`approved`, `completed`, `done`) e sem PR registrado, e só se houver exatamente um PR mesclado dessa branch.
- **Arquivos da spec (só com `--profundo`):** casa o PR que toca o arquivo da spec da task e ao menos um arquivo fora de `sdd/` (PR só de spec não conta), só para tasks já concluídas localmente. O `status` nunca usa o modo profundo.
- **Ambiguidade:** task com mais de um PR candidato, por qualquer evidência, não é promovida e ganha o aviso atual (`rode forge queue merged --pr <n>`). Evidência explícita (título ou arquivo da spec) pode servir a várias tasks do mesmo PR; evidência por branch segue a regra atual de PR disputado.
- Casamento sempre dentro da iniciativa da task; branches de spec e PRs já registrados em outra task continuam excluídos.

## Decisões do projeto aplicadas

- **fix-104-20 / feat-104-20b:** mesmo reconciliador e mesmos limites (300 PRs, 20 consultas, 30 s); a regra do tipo (`fix/` só com `fix-`) é mantida.
- **Decisão 2 do gate de 23/11:** só PR mesclado prova entrega.
- **ADR-0036:** `gh` por argv (`SEG-03`), saída saneada (`SEG-01`).
- `DUP-01`: nada de segundo reconciliador.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Casamento por branch | `branchServe`, `branchDaTask` | só branch | estender | novas evidências ao lado |
| Título do PR | `vcs.PRMesclado.Titulo` | já vem na listagem | reusar | sem chamada nova |
| Branch da iniciativa | `Queue.Branch` | existe | reusar | #77 |
| Lista de arquivos | — | não existe | criar | `ListarArquivosDosPRs`, só no modo profundo |
| Ambiguidade | `candidatosLegados`, `casar` | por branch | estender | por evidência |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-11`, `COD-01`, `COD-03`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-03`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/queue -list 'TestCasamentoPorTitulo' | grep -F 'TestCasamentoPorTitulo'
go test ./internal/queue -list 'TestCasamentoBranchDaIniciativa' | grep -F 'TestCasamentoBranchDaIniciativa'
go test ./internal/queue -list 'TestCasamentoArquivosProfundo' | grep -F 'TestCasamentoArquivosProfundo'
# negativos: vizinhos, outra iniciativa, ambiguidade, PR só de spec
go test ./internal/queue -list 'TestCasamentoTituloNaoCasaTipoOuNumeroVizinho' | grep -F 'TestCasamentoTituloNaoCasaTipoOuNumeroVizinho'
go test ./internal/queue -list 'TestCasamentoOutraIniciativaNaoCasa' | grep -F 'TestCasamentoOutraIniciativaNaoCasa'
go test ./internal/queue -list 'TestCasamentoAmbiguoNaoPromove' | grep -F 'TestCasamentoAmbiguoNaoPromove'
go test ./internal/queue -list 'TestCasamentoArquivosSoComCodigo' | grep -F 'TestCasamentoArquivosSoComCodigo'
go test ./internal/queue -run 'TestCasamento|TestReconcili' -count=1
go test ./internal/vcs -run 'Arquivos' -count=1
go test ./cmd/forge-sdd -run 'QueueReconcile' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** com `vcs.Adaptador` falso (`TST-04`): `TestCasamentoTituloNaoCasaTipoOuNumeroVizinho` falha se `fix(69-01)`, `feat(169-01)` ou `feat(104-21)` promoverem `feat-69-01` ou `feat-104-21b`. `TestCasamentoOutraIniciativaNaoCasa` falha se o PR que cita a task da iniciativa X promover a de mesmo sufixo na Y. `TestCasamentoAmbiguoNaoPromove` (título aponta #10, branch aponta #11) falha se a fila mudar ou o aviso não citar os dois. `TestCasamentoArquivosSoComCodigo` falha se um PR só com arquivos em `sdd/` promover a task. `TestCasamentoBranchDaIniciativa` falha se, com dois PRs da mesma branch, alguma task mudar.
