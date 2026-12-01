# feat-104-19b: worker em segundo plano depois do despacho

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-19` (`fixes/fix-104-19-agente-executa-sozinho.md`), seção "Worker em segundo plano (modo pipeline)" do Desenho
**Versão alvo:** 5.3.3-beta
**Status:** review
**Tamanho:** M
**Depende de:** feat-104-19a

## Objetivo

Depois de `forge dispatch`, o agente não manda mais a pessoa abrir outro terminal nem rodar `forge up`. Sem worker ativo, o `dispatch` orienta o próprio agente a rodar o worker em segundo plano; com worker ativo, só manda acompanhar o job. As skills `implementar.md` (modo pipeline) e `split-features.md` (passo 9) trocam o "pare" por rodar o worker (ou subagentes no chat), acompanhar o job até o parecer e relatar o PR em draft. `doctor` e `pipeline goal` deixam de sugerir "inicie os workers".

## Modelo do módulo

**Enxuto** (`ARQ-11`): ajusta mensagens em `cmd/forge-sdd/dispatch.go`, `cmd/forge-sdd/pipeline_goal.go` e `internal/doctor/fila.go`, mais duas skills e seus espelhos. A detecção de worker já existe em `internal/monitor`; nenhum pacote novo. A decisão "tem worker ativo" vem de `monitor.ActiveWorkers`; o `cmd` só escolhe a frase (`ARQ-01`, `ARQ-02`).

### Arquivos-alvo

| Arquivo | Linhas | Mudança |
|---|---|---|
| `cmd/forge-sdd/dispatch.go` | `:63` | mensagem por estado do worker (abaixo), via `monitor.ActiveWorkers` com o runner injetável já usado em `pipeline_goal.go` |
| `cmd/forge-sdd/pipeline_goal.go` | `:23` (`semWorkerAviso`) | "o agente roda `forge worker --role <papel> --once` em segundo plano ou orquestra subagentes" |
| `internal/doctor/fila.go` | `:33` | mesma orientação na correção do aviso |
| `.agents/skills/sdd-build/references/implementar.md` | `:6` (modo pipeline) | sem "rodam nas outras sessões"; roda o worker em segundo plano e acompanha |
| `.agents/skills/sdd-planejamento/references/split-features.md` | passo 9 | sem "informe 'entregue ao Builder' e **pare**"; mesma orientação |
| `internal/scaffold/templates/.agents/skills/sdd-build/references/implementar.md.tmpl`, `.../sdd-planejamento/references/split-features.md.tmpl` | espelhos | mesmo texto |
| `internal/scaffold/testdata/golden/**` | | goldens (`TST-02`) |
| `cmd/forge-sdd/dispatch_test.go`, `internal/doctor/fila_test.go` | | testes dos critérios |

### Mensagens do `dispatch`

- Sem worker ativo: `Próximo passo do agente: rode em segundo plano "forge worker --role builder --once"; ao chegar em review_pending, "forge worker --role reviewer --once".`
- Com worker ativo: `Worker ativo: acompanhe o job <id>.`
- Nenhuma das duas fala em "outro terminal" ou `forge up`. Quando há `CardInstruction`, ela continua saindo antes da linha do worker.

### Texto das skills

Rodar o worker em segundo plano nesta sessão (`forge worker --role builder --once`), ou subagentes no modo chat, acompanhar o job até `review_pending` e depois até o parecer (`forge worker --role reviewer --once`), e relatar o PR em draft com Camada A e Camada B. Pendência do gate continua indo para a pessoa. As skills citam a linha **Quem executa** da rule (feat-104-19a) em vez de repetir a regra (`DUP-01`).

## Decisões do projeto aplicadas

- `ADR-0004`: o worker em Go é dono do laço e do lease; o agente só o inicia com `--once` e acompanha.
- `ADR-0015`: no chat, o agente orquestra subagentes; o modo sessions sem `forge up` ativo segue o mesmo princípio.
- `ADR-0006`: a entrega ao Builder continua pelo `dispatch`; só muda quem dispara o worker.
- `FLX-01`: pendência do gate e as conferências continuam humanas.
- `FLX-06` e `FLX-08`: Camada A e Camada B rodam em cada PR; o retorno do worker é dado.
- `DUP-01`: a detecção de worker continua em `monitor.ActiveWorkers`; a regra continua na rule da 19a.
- `ARQ-01` e `ARQ-02`: `cmd/` só escolhe a mensagem.
- `TST-02`: templates de skill alterados atualizam o golden no mesmo PR.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Worker que sai com a fila vazia | `cmd/forge-sdd/worker.go:168` | `forge worker --once` | reusar | É o comando que o agente roda em segundo plano |
| Detector de worker ativo | `internal/monitor` `ActiveWorkers` (usado em `doctor/fila.go:29` e `pipeline_goal.go:76`) | existe, com runner injetável | reusar | O `dispatch` passa a consultar o mesmo detector |
| Mensagem final do despacho | `cmd/forge-sdd/dispatch.go:63` | "O Builder já pode pegar o job" mesmo sem worker | estender | Mensagem depende do estado do worker |
| Aviso sem worker | `cmd/forge-sdd/pipeline_goal.go:23`, `internal/doctor/fila.go:33` | "inicie os workers" | estender | Orientação passa a ser do agente |
| Modo pipeline das skills | `implementar.md:6`, `split-features.md` passo 9 | mandam parar e devolver | estender | Troca o "pare" por executar e acompanhar |
| Testes do dispatch | `cmd/forge-sdd` | sem teste da mensagem por estado do worker | criar | Os dois testes dos critérios |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-01`, `FLX-06`, `FLX-08`, `DUP-01`, `DUP-02`, `ARQ-01`, `ARQ-02`, `ARQ-11`, `COD-03`, `COD-05`, `TST-01`, `TST-02`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
! grep -F 'rodam nas outras sessões' .agents/skills/sdd-build/references/implementar.md .agents/skills/sdd-planejamento/references/split-features.md
! grep -F 'informe "entregue ao Builder" e **pare**' .agents/skills/sdd-planejamento/references/split-features.md internal/scaffold/templates/.agents/skills/sdd-planejamento/references/split-features.md.tmpl
grep -F 'forge worker --role builder --once' .agents/skills/sdd-build/references/implementar.md
go test ./cmd/forge-sdd -list 'TestDispatchSemWorkerOrientaAgenteARodarWorker' | grep -F 'TestDispatchSemWorkerOrientaAgenteARodarWorker'
go test ./cmd/forge-sdd -run 'TestDispatchSemWorkerOrientaAgenteARodarWorker' -count=1
# negativo: com worker ativo não sugere um segundo worker; nunca fala em outro terminal ou forge up
go test ./cmd/forge-sdd -list 'TestDispatchComWorkerAtivoNaoSugereSegundoWorker' | grep -F 'TestDispatchComWorkerAtivoNaoSugereSegundoWorker'
go test ./cmd/forge-sdd -run 'TestDispatchComWorkerAtivoNaoSugereSegundoWorker' -count=1
go test ./internal/doctor -list 'TestFilaSemWorkerOrientaWorkerEmSegundoPlano' | grep -F 'TestFilaSemWorkerOrientaWorkerEmSegundoPlano'
go test ./internal/doctor -run 'TestFilaSemWorkerOrientaWorkerEmSegundoPlano' -count=1
go test ./internal/scaffold -run 'TestGoldenInit' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestDispatchComWorkerAtivoNaoSugereSegundoWorker` injeta um worker ativo e falha se a saída contiver `forge worker`, `outro terminal` ou `forge up`; `TestDispatchSemWorkerOrientaAgenteARodarWorker` também falha se a saída contiver `outro terminal` ou `forge up`.
