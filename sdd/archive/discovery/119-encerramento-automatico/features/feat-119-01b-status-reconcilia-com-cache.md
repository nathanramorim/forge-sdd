# feat-119-01b: `forge status` reconcilia com o GitHub, com cache curto e degradação

**Iniciativa:** 119-encerramento-automatico
**Origem:** `fix-119-01` (`fixes/fix-119-01-encerramento-de-entrega-concluida.md`), itens 6 a 10 do Comportamento esperado (seção B)
**Status:** spec aprovada (Aprovação da spec da fix em 01/12/2026)
**Tamanho:** M
**Depende de:** feat-119-01a

## Objetivo

Decisão do dono (01/12/2026): "quando eu perguntar o status, essa lista deve estar atualizada". Hoje o `forge status` lê a fila crua e o `forge queue reconcile` (fix-104-20) só roda quando alguém lembra. Esta feature faz o `status` chamar o mesmo reconciliador antes de mostrar, com prazo curto, cache para não consultar o `gh` a cada chamada e degradação sem gravar nem travar. Depende da 01a porque a sugestão de `/archive` e a linha de backlog usam a classificação única.

## Modelo do módulo

**Enxuto** (`ARQ-11`): a impressão digital e o cache são regras puras em `internal/queue`; a orquestração fica em `internal/pipeline`; `cmd/forge-sdd/status.go` só liga a flag e imprime.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/queue/cache_reconciliacao.go` (novo) | `DigitalDasCandidatas`, `LerCache`, `GravarCache`, `CacheValido` |
| `internal/queue/reconciliar.go` | expõe as candidatas para a digital (sem mudar o casamento) |
| `internal/pipeline/status_reconcilia.go` (novo) | `ReconciliarParaStatus(dir, opts)`: cache, prazo, raiz principal x worktree, linha de aviso |
| `cmd/forge-sdd/status.go` | chama `ReconciliarParaStatus` no snapshot, curto, `--full`, `--compact` e na abertura do `--live`; flag `--sem-reconciliar` |
| `cmd/forge-sdd/queue.go` | `queue reconcile` ignora o cache e o renova |
| `.claude/commands/status.md` | diz que a lista já vem reconciliada e como desligar |

### Contrato

```go
// internal/queue
func DigitalDasCandidatas(dir, iniciativa string) (string, int, error) // SHA-256 de (iniciativa, task, status, pr) ordenados; nº de candidatas
type CacheReconciliacao struct {
    Digital string `json:"digital"`
    Quando  string `json:"quando"` // RFC 3339
    Pulada  bool   `json:"pulada"`
}
func CacheValido(c CacheReconciliacao, digital string, agora time.Time) bool // 10 min; 2 min se Pulada

// internal/pipeline
type OpcoesStatusReconcilia struct {
    Adaptador vcs.Adaptador
    Prazo     time.Duration // padrão 4 s
    Agora     func() time.Time
    NaRaiz    bool          // false em worktree: DryRun
}
func ReconciliarParaStatus(dir string, o OpcoesStatusReconcilia) (avisos []string, err error)
```

- Cache em `.forge/runtime/reconciliacao.json` (`layout.ForgeRuntime`, fora do git), gravado de forma atômica.
- Sem candidatas: nenhuma chamada ao `gh`. Digital igual e cache válido: nenhuma chamada.
- `Reconciliar` com `PrazoTotal` de 4 s e executor com prazo de 4 s por chamada (o mesmo `ferramentas.RodarSemTerminal`, com o prazo parametrizado se preciso).
- `Pulada` (sem `gh`, sem rede, prazo, VCS nenhum): linha `GitHub não consultado (<motivo>); lista pode estar defasada`, código 0, fila intacta.
- Em worktree: `DryRun`, linha `N task(s) entregue(s) não gravadas; rode forge status na raiz principal`.
- Na raiz principal: grava só as promoções a `merged` (o que `Reconciliar` já faz). A fila alterada pode ficar sem commit e entra no próximo PR da iniciativa ou do release (decisão 4 do dono, 01/12).
- Nunca arquiva: mostra `N iniciativa(s) entregue(s), rode /archive` (classificação da 01a).
- Saída do `gh` e motivos passam por `notify.Sanitize` antes de imprimir.

## Decisões do projeto aplicadas

- **Decisão 1 do dono (01/12):** reconciliar ao consultar, com prazo curto, degradação e sem arquivar.
- **Decisão 4 do dono (01/12):** fila gravada pelo `status` pode ficar sem commit na raiz.
- **fix-104-20:** `queue.Reconciliar` é o único reconciliador (`DUP-01`).
- **ADR-0015/ADR-0016:** só a raiz principal grava a fila, sob a trava.
- **ADR-0036:** `gh` por argv, com prazo (`SEG-03`).
- `ARQ-02`: o VCS entra por injeção; `SEG-01`: saída saneada.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Reconciliador | `queue.Reconciliar` | prazo, `Pulada`, `DryRun` | reusar | `DUP-01` |
| Executor do `gh` | `queueReconcileRunner`, `ferramentas.RodarSemTerminal` | prazo de 10 s fixo | estender | prazo de 4 s no `status` |
| Pasta de runtime | `layout.ForgeRuntime` | fora do git | reusar | cache |
| Escrita atômica | `internal/atomico` | serve | reusar | cache |
| Classificação | `pipeline.ClassificarIniciativa` (01a) | — | reusar | backlog e sugestão |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-05`, `ARQ-11`, `COD-01`, `COD-03`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-03`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestStatusReconciliaAntesDeMostrar' | grep -F 'TestStatusReconciliaAntesDeMostrar'
go test ./internal/queue -list 'TestStatusCacheNaoChamaGh' | grep -F 'TestStatusCacheNaoChamaGh'
# negativos: sem rede, sem gh, worktree e arquivamento
go test ./internal/pipeline -list 'TestStatusSemRedeNaoGravaNemTrava' | grep -F 'TestStatusSemRedeNaoGravaNemTrava'
go test ./internal/pipeline -list 'TestStatusSemGhNaoGrava' | grep -F 'TestStatusSemGhNaoGrava'
go test ./internal/pipeline -list 'TestStatusEmWorktreeNaoGrava' | grep -F 'TestStatusEmWorktreeNaoGrava'
go test ./internal/pipeline -list 'TestStatusNuncaArquiva' | grep -F 'TestStatusNuncaArquiva'
go test ./internal/queue -run 'Cache|Digital' -count=1
go test ./internal/pipeline -run 'TestStatus' -count=1
go test ./cmd/forge-sdd -run 'Status|QueueReconcile' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** com `vcs.Adaptador` falso (`TST-04`, nada de rede real): `TestStatusSemRedeNaoGravaNemTrava` usa um adaptador que bloqueia além do prazo e falha se o `status` passar de 5 s, sair com código diferente de 0, mudar um byte da fila ou omitir o aviso. `TestStatusSemGhNaoGrava` devolve `exec.ErrNotFound` e falha se a fila mudar. `TestStatusEmWorktreeNaoGrava` falha se gravar fora da raiz principal. `TestStatusNuncaArquiva` falha se a pasta sair de `sdd/discovery`. `TestStatusCacheNaoChamaGh` falha se duas chamadas com a mesma digital consultarem o adaptador duas vezes, ou se mudar o status de uma task não invalidar o cache.
