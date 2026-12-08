# feat-126-07: o condutor em segundo plano faz a fila andar

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 107-13 (parte do observador); 126 RN-2, RN-12, RN-15, ADR-0034 D-1 e D-2; antigas feat-126-07 (verificação de branch e remoto) e feat-126-09 (observador que só abre sessões)
**Status:** aprovada em 02/12/2026
**Tamanho:** M
**Depende de:** feat-126-05

## Objetivo

Desde a 5.3.3 o agente sobe `forge worker --role builder --once` em segundo plano depois do despacho (PR #346). Mas só enquanto o chat acompanha: se o chat para, a fila para. Esta feature cria o condutor, `forge pipeline observar`, um processo em Go sem modelo que, enquanto a sessão estiver aberta, sobe um worker do papel quando há job elegível e nenhum worker vivo. Ele **não avança estados** sozinho: isso é da feat-126-08 e exige `no-fim` e `local`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): um arquivo novo em `internal/pipeline`; presença pelo registro de workers que já existe.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/condutor.go` (novo) | `Passada(ctx, dir, deps)`: lê filas, confere presença, sobe worker `--once` do papel |
| `cmd/forge-sdd/pipeline_observar.go` (novo) | `forge pipeline observar [--intervalo 60s] [--dry-run]`; mínimo 30 s; encerra limpo em Ctrl-C ou SIGHUP |
| `internal/pipeline/worker.go` | só reivindica job de iniciativa ativa (aprovada na principal ou despachada pelo dono) (RN-15) |
| `internal/pipeline/preflight.go` | sem branch principal: para e pergunta; sem remoto com VCS `github`: para; com VCS `nenhum`: segue local (RN-12) |
| `sdd-operacao/references/orquestrador.md` e `pipeline.md` | "sem worker vivo, suba o condutor em segundo plano" |

### Regras

- No máximo um worker por papel por projeto; job em `processing` com lease vivo conta como presença.
- Iniciativa antiga com job parado não é executada sozinha.
- O condutor nunca grava aprovação, nunca mescla e nunca marca PR pronto.
- Com VCS `nenhum` ou `Módulos permitidos = nenhum`, nunca chama `gh` nem `az`.

## Decisões do projeto aplicadas

- **ADR-0034 D-1 e D-2:** o condutor abre sessões sempre que há job; avançar é da ADR-0035.
- **ADR-0034, relação com a 107-13:** não recusa iniciar com `Início automático = desligado`; só não avança.
- **ADR-0024:** item 1 substituído (um worker por papel por projeto).
- **Regra "Quem executa":** o condutor é uma das coisas que o agente sobe sozinho.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Worker em segundo plano | `forge worker --once` (PR #346) | o chat sobe e acompanha | **reusar** como executor | `DUP-01` |
| Presença | `.forge/runtime/workers` e `monitor.WorkersAtivos` (`internal/monitor/workers.go:60,234`, PR #367) | registro com PID e versão | **reusar**; não criar `.forge/runtime/sessoes/` | `DUP-01` |
| Versão das janelas | `versao_up.go:18` (PR #368) | worker mais antigo sai | **reusar** | `DUP-01` |
| Checagem do `gh` e do push | preflight (PR #345) | só com VCS `github` | **estender** para branch principal ausente | `DUP-01` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `SEG-01`, `SEG-02`, `SEG-03`, `FLX-01`, `FLX-02`, `DUP-01`, `DUP-06`, `COD-04`, `TST-03`, `TST-04`.

Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-fluxo-e-portao`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestCondutorAbreSessoesSemAvancarEsteira' | grep -F 'TestCondutorAbreSessoesSemAvancarEsteira'
go test ./internal/pipeline -list 'TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava' | grep -F 'TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava'
go test ./internal/pipeline -list 'TestWorkerIgnoraIniciativaInativa' | grep -F 'TestWorkerIgnoraIniciativaInativa'
go test ./internal/pipeline -list 'TestPreflightSemPrincipalOuRemoto' | grep -F 'TestPreflightSemPrincipalOuRemoto'
go test ./internal/pipeline -list 'TestObservarSemVCSNemModuloNaoChamaCLI' | grep -F 'TestObservarSemVCSNemModuloNaoChamaCLI'
go test ./cmd/forge-sdd -list 'TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova' | grep -F 'TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova'
go test ./cmd/forge-sdd -list 'TestObservarEncerraLimpoEDryRunNaoEscreve' | grep -F 'TestObservarEncerraLimpoEDryRunNaoEscreve'
go test ./internal/pipeline -run 'TestCondutor|TestSessaoSobDemanda|TestWorkerIgnora|TestPreflightSem|TestObservar' -count=1
go test ./cmd/forge-sdd -run 'TestObservar' -count=1
# negativo: segundo worker do papel não sobe; sem os dois valores não avança
go test ./internal/pipeline -run 'TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava|TestCondutorAbreSessoesSemAvancarEsteira' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava` falha se dois jobs seguidos subirem dois workers do mesmo papel, ou se `--dry-run` gravar ou subir algo. `TestCondutorAbreSessoesSemAvancarEsteira` falha se, sem `no-fim` e `local`, o condutor enfileirar, mesclar ou mudar estado de task. `TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova` falha se 29 s for aceito. `TestWorkerIgnoraIniciativaInativa` falha se o worker reivindicar job de iniciativa inativa.

## Fica para depois

`forge bus claim` e `forge worker --deliver` (`RunDeliverWorker`) chamam `bus.Claim` sem o filtro de iniciativa aprovada (preexistente). O condutor nunca passa `--deliver` e só sobe `worker --once` filtrado; fechar essas duas vias é trabalho à parte.
