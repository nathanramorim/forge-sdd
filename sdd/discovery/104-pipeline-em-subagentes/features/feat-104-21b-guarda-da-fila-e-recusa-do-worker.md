# feat-104-21b: guarda da fila e recusa do worker mais antigo

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-21` (`fixes/fix-104-21-versao-unica-nas-janelas.md`), itens 3 e 5 do Desenho
**Versão alvo:** 5.3.5-beta
**Status:** implementada (PR em draft, aguarda Governança)
**Tamanho:** M
**Depende de:** feat-104-21a

## Objetivo

Um binário mais antigo regrava o `queue.json` só com os campos que conhece e apaga o que a versão nova acrescentou (`pr`, `merged_at`). Esta feature carimba na fila a versão que a gravou (`escrito_por`) e faz todo binário 5.3.5+ recusar gravar sobre uma fila ou um estado gravados por versão mais nova, com o arquivo intacto. O worker, ao iniciar, confere os workers vivos (`monitor.WorkersAtivos`, da 21a) e o `escrito_por` das filas: se alguém for mais novo, sai com erro sem tocar fila nem barramento (Decisão do dono 2). Se ele for o mais novo, só avisa e segue.

## Modelo do módulo

**Enxuto** (`ARQ-11`): a guarda fica no caminho de escrita que já existe em `internal/queue`; a checagem de início fica em `internal/pipeline`, que já é dono do worker. O `cmd/` só chama `queue.DefinirVersao` no `main`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/queue/queue.go` | `Queue` (`:32`) ganha `EscritoPor string \`json:"escrito_por,omitempty"\``; `Save` (`:108`) passa pela guarda |
| `internal/queue/state.go` | `FeatureState` (`:42`) ganha `EscritoPor`; `WriteFeatureState` (`:190`) passa pela guarda |
| `internal/queue/versao.go` (novo) | `DefinirVersao(v string)`, `ErrFilaDeVersaoMaisNova`, `guardaDeVersao(path string) error` (lê o `escrito_por` em disco e compara), `VersoesGravadas(dir string) (map[string]string, error)` (iniciativa ativa para `escrito_por`) |
| `internal/queue/taskstatus.go` e `internal/queue/base.go` | `aplicarEmTasks` (`:134`), `SetOrigem` (`:84`) e `AddItem` (`:179`) também gravam o `queue.json` direto: passam pela mesma guarda e carimbam (`DUP-01`: uma regra de escrita da fila) |
| `internal/queue/versao_test.go` (novo) | testes da guarda |
| `cmd/forge-sdd/main.go` | ao lado de `config.SetBinaryVersion` (`:20`), `queue.DefinirVersao(version)` |
| `internal/pipeline/worker.go` e `internal/pipeline/deliver.go` | depois de gravar o registro (21a) e antes de consumir a fila: `checarVersaoNoInicio` |
| `internal/pipeline/worker_test.go` | `TestRunWorker_MaisAntigoNaoGravaFila`, `TestRunWorker_MaisNovoSoAvisa` |

### Regras

- **Guarda:** antes de gravar, lê o `escrito_por` do arquivo em disco. Se `config.VersaoMenor(propria, gravada)`, devolve `ErrFilaDeVersaoMaisNova` (com `errors.Is`) e não grava. Mensagem: "a fila foi gravada pela 5.3.6-beta e este binário é a 5.3.5-beta; atualize o forge e reabra as janelas com forge up --reiniciar". Com versão igual ou mais antiga em disco, grava e carimba a própria. Quem já roda sob `travarFila` continua sob ela; a guarda não cria trava nova.
- **Sem bloqueio:** binário não comparável (`config.VersaoComparavel` falso: `dev` ou vazio) ou `escrito_por` vazio no disco gravam como hoje. Arquivo inexistente grava normalmente.
- **Versão injetada:** o pacote guarda a versão recebida por `DefinirVersao`; não lê variável de outro pacote. Os testes chamam `DefinirVersao` e restauram com `t.Cleanup`.
- **Fora da guarda:** filas de estação (`builder.json`, `governance.json`), `activity` e vereditos (fora de escopo do fix: não carregam `pr`/`merged_at`).
- **Worker no início:** `WorkersAtivos` mais `VersoesGravadas`. Se algum worker vivo ou alguma fila tiver versão mais nova que a do worker: imprime "worker 5.3.5-beta mais antigo que <origem> 5.3.6-beta: não vou gravar a fila; atualize o forge e rode forge up --reiniciar", apaga o próprio registro e devolve erro, sem reivindicar job, sem gravar a fila e sem tocar o barramento. Se só houver mais antigos ou `anterior`: aviso "há worker da 5.3.4-beta ativo; ele pode apagar campos da fila; rode forge up --reiniciar" e segue. O próprio PID é excluído da comparação.
- **Limite honesto:** binários 5.3.1 a 5.3.4 não conhecem o campo. A defesa contra eles é o aviso do worker novo, o `doctor` (21a) e o `forge up` (21c).

## Decisões do projeto aplicadas

- **ADR-0012** (sem regressão de status): a guarda impede que um binário que não conhece `merged` regrave a fila (da 5.3.5 em diante).
- **ADR-0015** (modo chat): sem worker, mas a guarda vale para qualquer comando que grave a fila.
- **fix-104-20** (`merged`, `pr`, `merged_at`): são os campos protegidos.
- **Decisão do dono 2 (fix-104-21):** worker mais antigo sai com erro, sem gravar.
- `ARQ-01`: regra em `internal/`; `cmd/` só injeta a versão. `ARQ-02`: `queue` passa a importar `config` (que só importa `atomico` e `layout`; sem ciclo). `ARQ-04`: só a biblioteca padrão. `COD-03`: erro com as duas versões e o caminho. `DUP-01`: uma guarda para todos os caminhos de escrita do `queue.json` e do `state/`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Comparação de versão | `config.VersaoMenor` (21a) | serve | reusar | `DUP-01` |
| Workers vivos com versão | `monitor.WorkersAtivos`, `WorkersDeOutraVersao` (21a) | serve | reusar | checagem de início |
| Registro do worker | `monitor.GravarRegistro`/`ApagarRegistro` (21a) | serve | reusar | apagado na recusa |
| Escrita do `queue.json` | `queue.go:125` `Save`, `taskstatus.go:134`, `base.go:84` e `:179` | quatro pontos gravam direto | estender | todos passam pela guarda |
| Escrita do estado | `state.go:190` `WriteFeatureState` | serve | estender | guarda no modo `state/` |
| Trava da fila | `trava.go:53` `travarFila` | serve | reusar | a guarda roda dentro dela quando o chamador trava |
| Versão do binário no `main` | `cmd/forge-sdd/main.go:20` `config.SetBinaryVersion` | serve | estender | `queue.DefinirVersao` ao lado |

## Dependências novas

`Nenhuma` (`ARQ-04`, `SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-11`, `COD-01`, `COD-03`, `DUP-01`, `DUP-02`, `SEG-07`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/queue -list 'TestSave_MesmaVersaoOuAntigaGravaECarimba' | grep -F 'TestSave_MesmaVersaoOuAntigaGravaECarimba'
go test ./internal/queue -list 'TestSave_BinarioDevNaoBloqueia' | grep -F 'TestSave_BinarioDevNaoBloqueia'
go test ./internal/queue -run 'TestSave_MesmaVersaoOuAntigaGravaECarimba|TestSave_BinarioDevNaoBloqueia' -count=1
# negativo: binário mais antigo não grava a fila, o estado nem o status da task; bytes idênticos
go test ./internal/queue -list 'TestSave_RecusaFilaDeVersaoMaisNova' | grep -F 'TestSave_RecusaFilaDeVersaoMaisNova'
go test ./internal/queue -list 'TestWriteFeatureState_RecusaEstadoDeVersaoMaisNova' | grep -F 'TestWriteFeatureState_RecusaEstadoDeVersaoMaisNova'
go test ./internal/queue -list 'TestSetTaskStatuses_RecusaFilaDeVersaoMaisNova' | grep -F 'TestSetTaskStatuses_RecusaFilaDeVersaoMaisNova'
go test ./internal/queue -run 'TestSave_RecusaFilaDeVersaoMaisNova|TestWriteFeatureState_RecusaEstadoDeVersaoMaisNova|TestSetTaskStatuses_RecusaFilaDeVersaoMaisNova' -count=1
# negativo: worker mais antigo sai com erro sem tocar a fila nem o barramento
go test ./internal/pipeline -list 'TestRunWorker_MaisAntigoNaoGravaFila' | grep -F 'TestRunWorker_MaisAntigoNaoGravaFila'
go test ./internal/pipeline -list 'TestRunWorker_MaisNovoSoAvisa' | grep -F 'TestRunWorker_MaisNovoSoAvisa'
go test ./internal/pipeline -run 'TestRunWorker_MaisAntigoNaoGravaFila|TestRunWorker_MaisNovoSoAvisa' -count=1
grep -F 'queue.DefinirVersao' cmd/forge-sdd/main.go
go test ./internal/queue ./internal/pipeline ./cmd/forge-sdd -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestSave_RecusaFilaDeVersaoMaisNova` grava um `queue.json` com `escrito_por` `5.3.6-beta` e `pr`/`merged_at`, chama `Save` com a versão `5.3.5-beta` e falha se o erro não for `ErrFilaDeVersaoMaisNova` ou se os bytes do arquivo mudarem. `TestRunWorker_MaisAntigoNaoGravaFila` falha se a fila ou o barramento (`.forge/runtime/<papel>/`) mudarem depois da recusa, ou se o registro do worker continuar existindo. Tudo em `t.TempDir()`, com `ps` falso (`TST-04`).
