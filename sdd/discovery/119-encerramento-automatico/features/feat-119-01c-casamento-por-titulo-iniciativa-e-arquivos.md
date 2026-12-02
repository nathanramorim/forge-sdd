# feat-119-01c: reconciliação casa o PR também pelo título

**Iniciativa:** 119-encerramento-automatico
**Origem:** `fix-119-01` (`fixes/fix-119-01-encerramento-de-entrega-concluida.md`), itens 11, 14 e 15 do Comportamento esperado (seção C)
**Status:** spec aprovada (Aprovação da spec da fix em 01/12/2026); escopo reduzido pelo dono em 01/12/2026
**Tamanho:** S
**Depende de:** nenhuma

## Redução de escopo (dono, 01/12/2026, AskUserQuestion)

Depois da segunda conferência do PR #377, o dono tirou as duas evidências fracas: a **branch da iniciativa** e os **arquivos da spec** (`forge queue reconcile --profundo`). A feat-119-01b roda esta reconciliação em todo `forge status`, e um casamento falso grava `merged` sozinho e solta a task dependente antes da hora. Na dúvida, a regra é não promover.

- Ficam: a branch da task, que já existia, e o título.
- Os casos que motivaram as evidências retiradas já estão cobertos. O #77 (consolidação vinda da branch da iniciativa), o #78 (a 84 inteira) e o #307 (a 125 inteira) foram tratados na limpeza manual (#371), e o que sobrar se resolve com `forge queue merged --pr` (feat-119-01d).
- Saem com elas a flag `--profundo` e as listagens de arquivos do `vcs` (`ListarArquivosDosPRs`, `ArquivosDoPR`). A reconciliação volta a fazer só as consultas que já fazia.

## Objetivo

Na conferência de 01/12 (PR #371), parte das tasks entregues estava defasada porque `branchServe` só acha o PR quando a branch traz `<tipo>/<número da task>`. Os PRs com o ID no título (`feat(104-21b): …`) e branch de outro nome (`claude/…`, `worktree-agent-…`) ficavam de fora. Esta feature amplia o casamento de `queue.Reconciliar` pelo título, sem criar outro reconciliador e sem ambiguidade.

## Modelo do módulo

**Enxuto** (`ARQ-11`): tudo em `internal/queue/reconciliar.go`, como regra pura. O título já vem na listagem que existe (`vcs.PRMesclado.Titulo`), sem chamada nova ao `gh`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/queue/reconciliar.go` | `tituloServe`, `numeroDaIniciativa`; `candidatosLegados` junta as evidências (branch e título); ambiguidade por evidência |
| `cmd/forge-sdd/queue.go` | só o texto de ajuda do `queue reconcile` |

### Contrato

```go
// internal/queue
func tituloServe(titulo, tipo, num string) bool
```

- **Título:** o prefixo convencional (do início até o primeiro `:`) precisa começar por `feat` ou `fix` e trazer o número exato da task sob o tipo dela.
  - Casam: `feat(104-21b): …`, `fix-119-01: …`, `feat/84-03: …` e `feat(84-01, 84-02): …`, que serve às duas.
  - Cada palavra de tipo troca o tipo corrente, e só `feat` e `fix` servem: `feat(84-01) e docs(84-02): a` não casa `feat-84-02`.
  - A fronteira vale nos dois lados, sem `[0-9a-z-]` colado depois do número: `feat(169-01)` não casa `feat-69-01`; `feat(104-21)`, `feat(104-21b1)` e `feat(104-21b-2)` não casam `feat-104-21b`; `fix(69-01)` não casa `feat-69-01` (defeito da 20b).
  - Não contam: citação depois do `:` ("pré-requisito da feat-119-01c"), título sem `:` e prefixo que contenha `revert` ou `reverte`.
  - O número precisa ser da própria iniciativa: o 77-01 só casa numa iniciativa `77-…`.
  - Vale para qualquer status: uma `queued` casada pelo título exato vira `merged` com o aviso de estado defasado que já existe.
- **Ambiguidade:** task com mais de um PR candidato, pela branch ou pelo título, não é promovida. O aviso cita cada PR e a evidência (`#10 pelo título, #11 pela branch`) e termina com `rode forge queue merged --pr <n>`.
  - O título pode servir a várias tasks do mesmo PR, mas nunca a tasks de iniciativas diferentes.
  - A evidência por branch segue a regra atual de PR disputado.
- Branches de spec e PRs já registrados em qualquer task continuam excluídos.

## Decisões do projeto aplicadas

- **fix-104-20 / feat-104-20b:** mesmo reconciliador e mesmos limites (300 PRs, 20 consultas, 30 s); a regra do tipo (`fix/` só com `fix-`) é mantida.
- **Decisão 2 do gate de 23/11:** só PR mesclado prova entrega.
- **Redução de 01/12 (acima):** sem branch da iniciativa e sem arquivos da spec.
- `DUP-01`: nada de segundo reconciliador.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Casamento por branch | `branchServe`, `branchDaTask` | só branch | estender | o título entra ao lado |
| Título do PR | `vcs.PRMesclado.Titulo` | já vem na listagem | reusar | sem chamada nova |
| Ambiguidade | `candidatosLegados`, `casar` | por branch | estender | por evidência |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-11`, `COD-01`, `COD-03`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/queue -list 'TestCasamentoPorTitulo' | grep -F 'TestCasamentoPorTitulo'
# negativos: tipo e número vizinhos, outra iniciativa, ambiguidade
go test ./internal/queue -list 'TestCasamentoTituloNaoCasaTipoOuNumeroVizinho' | grep -F 'TestCasamentoTituloNaoCasaTipoOuNumeroVizinho'
go test ./internal/queue -list 'TestCasamentoOutraIniciativaNaoCasa' | grep -F 'TestCasamentoOutraIniciativaNaoCasa'
go test ./internal/queue -list 'TestCasamentoAmbiguoNaoPromove' | grep -F 'TestCasamentoAmbiguoNaoPromove'
go test ./internal/queue -run 'TestCasamento|TestReconcili' -count=1
go test ./cmd/forge-sdd -run 'QueueReconcile' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** com `vcs.Adaptador` falso (`TST-04`):

- `TestCasamentoTituloNaoCasaTipoOuNumeroVizinho` falha se promoverem `feat-69-01`, `feat-104-21b` ou `feat-84-02`:
  - `fix(69-01)` ou `feat(169-01)`;
  - `feat(104-21)`, `feat(104-21b1)` ou `feat(104-21b-2)`;
  - `feat(84-01) e docs(84-02): a`;
  - um prefixo com `revert` ou `reverte`.
- `TestCasamentoOutraIniciativaNaoCasa` falha se o PR que cita a task da iniciativa X promover a de mesmo sufixo na Y.
- `TestCasamentoAmbiguoNaoPromove` (o título aponta o #10 e a branch aponta o #11) falha se a fila mudar ou se o aviso não citar os dois.
