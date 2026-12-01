# fix-104-21 — Uma versão do forge em todas as janelas

**Iniciativa:** 104-pipeline-em-subagentes
**Branch da spec:** `fix/104-21-versao-unica-nas-janelas` (só spec; o código vai em uma branch por feature do split, pelo Builder)
**Origem:** relato do dono em 2026-11-30 (`forge up` com workers da 5.3.1) e conferência do PR #352 (feat-104-20a)
**Status:** `aprovada` (split feito: feat-104-21a, 21b, 21c, 21d enfileiradas)
**Tamanho:** M, fatiado em 4 features (21a a 21d)
**Alvo:** 5.3.5-beta
**Aprovação da spec:** aprovada ([Seguir] do dono com as 4 recomendações em 2026-12-01)

## Descrição de negócio (release notes)

O forge passa a garantir que a sessão e as janelas do builder e do reviewer rodem a mesma versão. O `forge up` não reaproveita janelas abertas por uma versão anterior sem avisar. O worker de uma versão mais antiga não grava a fila, para não apagar os campos que a versão nova acrescentou. O `forge doctor --harness` mostra a versão de cada worker ativo.

## Problema

A sessão e os workers podem rodar binários de versões diferentes. Em 2026-11-30 o dono abriu o `forge up` com a sessão nova, mas as janelas do builder e do reviewer rodavam `~/.cache/forge-sdd/5.3.1-beta/forge-sdd`. É o binário em cache do launcher do npm (`npm/bin/run.js`, `cacheDir()`). Os erros já corrigidos na versão nova continuaram aparecendo.

Desde a 5.3.4 a diferença também corrompe dados. Um binário anterior não conhece `pr` e `merged_at` e os apaga ao regravar o `queue.json`. Ele também pode fazer `merged` regredir (o `SetTaskStatuses` antigo só protege `approved`). No modo `state/` ele deixa de ler a fila (conferência do PR #352).

**Decisão do dono:** fix próprio na 5.3.5, com aviso no `forge up`, no worker e no `forge doctor --harness`.

## Feature Correlacionada

- **Origem:** `forge up` e worker da 104 (`cmd/forge-sdd/up.go`, `internal/pipeline/tmux.go` `LaunchTmux`, `internal/pipeline/worker.go` `RunWorker`) e o registro de workers de `internal/monitor/ps.go` (`ActiveWorkers`, `ActiveWorkersPorPapel`). O risco de dado nasceu com a feat-104-20a (`pr`, `merged_at`, `merged`).
- **Por que na 104:** a 104 é dona do worker, do `forge up` e do `monitor.ActiveWorkers`, e da fix-104-20, que criou os campos que o binário antigo apaga. A 105 (dona do `doctor` com versão, feat-105-04) está com a onda 3 aberta, sem fila, e a mudança no `doctor` aqui é pequena e reusa o código dela. A 118 (upgrade) está arquivada, e o problema não é do `forge update`: o projeto pode estar atualizado e o processo continuar velho.

### Causa-raiz

1. **O `forge up` reaproveita a sessão tmux antiga.** `LaunchTmux` (`tmux.go:219-240`) só cria a sessão se `tmux has-session` falhar. Se ela já existe, faz `attach` e devolve "A sessão ... já existia: reconectado" (`up.go`). As janelas do builder e do reviewer continuam com o binário que as abriu. O `ResolveBin()` passado ao `newLaunchEnv` só vale para janelas novas.
2. **Ninguém sabe a versão das outras janelas.** O worker não grava a própria versão em lugar nenhum. O `doctor --harness` (`checaWorkers`, `harness.go`) deduz a versão pelo caminho do executável no `ps` (regex `caminhoWorker`, só para `<cache>/forge-sdd/<versão>/forge-sdd`). Fora do cache do npm (Homebrew, `go install`, release baixada) a versão fica "desconhecida". O `forge up` e o worker não fazem checagem nenhuma.
3. **A fila não diz quem a gravou.** `Queue` (`queue.go:32`) e `FeatureState` (`state.go:42`) não têm campo de versão. Um binário não tem como saber que a fila foi gravada por uma versão mais nova, que tem campos que ele desconhece. `Save` e `WriteFeatureState` regravam o arquivo inteiro com os campos que o binário conhece.
4. **No modo live, o agente chama o `forge` do `PATH`.** O painel do agente roda `forge queue ...` pelo `PATH` herdado do servidor tmux. Com o nvm, esse `PATH` pode apontar para outra instalação global do pacote npm, de outra versão.

### Evidência

| Fato | Onde |
|---|---|
| Builder e reviewer rodando `~/.cache/forge-sdd/5.3.1-beta/forge-sdd` com a sessão nova | relato do dono, 2026-11-30 |
| `~/.cache/forge-sdd/` com `5.0.0`, `5.3.0-beta`, `5.3.1-beta`, `5.3.2-beta` e `5.3.4-beta` lado a lado | máquina do dono, 2026-12-01 |
| Sessão tmux existente vira `attach`, sem conferir as janelas | `internal/pipeline/tmux.go:219-240` |
| O binário anterior apaga `pr`/`merged_at`, pode regredir `merged` e não lê a fila no modo `state/` | conferência do PR #352 |
| A versão do worker só é deduzida pelo caminho do cache do npm | `internal/doctor/harness.go` (`caminhoWorker`, `versaoDoCaminho`) |

## Desenho

### 1. Comparação de versão com uma casa só (`internal/config`)

- `versaoMenor` sai de `internal/doctor/versao.go` e vira `config.VersaoMenor(a, b string) bool`, ao lado de `config.CompareVersions` (pré-lançamento antes da versão final). O `doctor` passa a chamar a de `config` (`DUP-01`, `COD-04`: a cópia local sai).
- `config.VersaoComparavel(v string) bool`: falso para vazio e `dev`. Binário `dev` nunca bloqueia nem é bloqueado; só aparece como "não comparável".

### 2. Registro do worker (`internal/monitor`)

- Ao iniciar, o worker (`RunWorker` e `RunDeliverWorker`) grava `.forge/runtime/workers/<nome>.json`:
  `{"schema":1,"nome":"forge-builder","papel":"builder","pid":123,"versao":"5.3.5-beta","bin":"/abs/forge-sdd","iniciado_em":"<RFC 3339>"}`.
  A escrita é atômica (`atomico`), com permissão `0o644` e nome validado por `bus.ValidWorker` (`SEG-01`). Ao sair normalmente, o worker apaga o arquivo. Um arquivo cujo `pid` não está vivo é ignorado na leitura e sobrescrito no próximo início.
- `monitor.WorkersAtivos(dir, runner) ([]WorkerAtivo, error)`: cruza os despachantes vivos do `InspectProjectProcesses` (o mesmo critério de `ActiveWorkersPorPapel`) com os registros, pelo PID. Cada `WorkerAtivo` traz `Nome`, `Papel`, `PID`, `Versao`, `Bin` e `Origem`:
  - `registro`: versão exata, lida do arquivo.
  - `caminho`: processo vivo sem registro, com a versão deduzida do caminho do cache do npm. A função `versaoDoCaminho` sai do `doctor` e vem para o `monitor`.
  - `anterior`: processo vivo sem registro e sem versão no caminho. Toda versão a partir da 5.3.5 grava o registro, então a falta dele prova versão anterior à 5.3.5.
- `ActiveWorkers` e `ActiveWorkersPorPapel` continuam com a mesma assinatura e passam a contar a partir de `WorkersAtivos`. Fica um só critério de "worker vivo".
- `monitor.WorkersDeOutraVersao(ativos, versao) []WorkerAtivo`: devolve quem difere (`config.VersaoMenor` nos dois sentidos) e quem tem origem `anterior`. É a regra que o `forge up`, o worker e o `doctor` usam.

### 3. Guarda da fila (`internal/queue`)

- `Queue` e `FeatureState` ganham `EscritoPor string` (`json:"escrito_por,omitempty"`): a versão do binário que gravou por último. O campo é opcional, e as filas antigas continuam válidas.
- A versão do binário chega ao pacote por `queue.DefinirVersao(v)`, chamada uma vez no `main` com `config.BinaryVersion()`. O pacote não lê variável global de outro pacote, e os testes injetam a versão.
- `Save` e `WriteFeatureState`, sob a trava da fila que já existe (`travarFila`), leem o `escrito_por` do arquivo em disco antes de gravar. Se ele for mais novo que a versão do binário (`config.VersaoMenor(propria, gravada)`), recusam com `queue.ErrFilaDeVersaoMaisNova`. O erro diz as duas versões e o que fazer: "a fila foi gravada pela 5.3.6-beta e este binário é a 5.3.5-beta; atualize o forge e reabra as janelas com forge up --reiniciar". O arquivo fica intacto. Com versão igual ou mais antiga em disco, gravam e carimbam a própria.
- Com binário `dev` ou `escrito_por` vazio, a escrita segue como hoje.
- **Limite honesto:** a guarda protege da 5.3.5 em diante. Um binário 5.3.1 a 5.3.4 não conhece o campo e continua podendo apagar `pr`/`merged_at`. Para eles a defesa é do lado novo: o `forge up` não reaproveita essas janelas (item 4), e o worker novo e o `doctor` avisam (itens 5 e 6). A release note registra o limite.

### 4. `forge up`

- **Mesmo binário nas janelas novas:** continua passando o `ResolveBin()` (caminho absoluto) ao `worker`. No tmux, a sessão nova ganha `set-environment FORGE_SDD_BIN <bin>` e `PATH=<dir do bin>:<PATH>`, para que o agente do modo live, ao chamar `forge-sdd` ou `forge`, use o mesmo binário. O passo entra em `BuildTmuxPlan.Create`.
- **Sessão tmux existente:** antes do `attach`, o `up` chama `monitor.WorkersAtivos` e `WorkersDeOutraVersao` com a própria versão. Se houver worker de outra versão, ou de origem `anterior`, o `up` não reconecta. Ele imprime a lista (nome, PID, versão) e sai com erro: "a sessão forge já tem workers da 5.3.1-beta; rode forge up --reiniciar para fechá-la e abrir com a 5.3.5-beta". Com todos na mesma versão, reconecta como hoje, sem aviso.
- **`--reiniciar`** (flag nova): fecha a sessão tmux do projeto (`tmux kill-session -t =<sessão>`) e recria. No modo de janelas do sistema, encerra com `SIGTERM` só os PIDs listados por `WorkersAtivos` do projeto, e depois abre as janelas. Jobs com lease em andamento voltam à fila pelo vencimento do lease, que já existe no barramento. Com `--dry-run`, só imprime o que fecharia (`ARQ-05`).
- **Janelas do sistema (sem tmux):** se já houver worker ativo de outra versão, aplica a mesma recusa e a mesma saída por `--reiniciar`.

### 5. Worker

- Ao iniciar, antes de consumir a fila, o worker grava o próprio registro. Depois lê `WorkersAtivos` e o `escrito_por` das filas das iniciativas ativas. Se algum worker vivo ou alguma fila indicar versão **mais nova** que a dele, o worker imprime "worker 5.3.5-beta mais antigo que <origem> 5.3.6-beta: não vou gravar a fila; atualize o forge e rode forge up --reiniciar", apaga o próprio registro e sai com erro, sem tocar a fila nem o barramento.
- Worker mais novo que os outros: só avisa ("há worker da 5.3.4-beta ativo; ele pode apagar campos da fila; rode forge up --reiniciar") e segue.
- A guarda do item 3 cobre o que sobra: qualquer comando 5.3.5+ (inclusive o agente chamando `forge queue complete` de um `PATH` antigo) recusa gravar sobre uma fila mais nova.

### 6. `forge doctor --harness`

- A checagem `workers` passa a usar `monitor.WorkersAtivos` (só os workers do projeto, não mais todos os processos `worker` do usuário). O detalhe lista cada um: `forge-builder pid 123 5.3.5-beta (registro)`.
- Todos na versão do binário: `ok`, com a lista. Algum diferente ou `anterior`: `aviso`, com a lista dos diferentes e a sugestão "rode forge up --reiniciar; o doctor não encerra processos nem executa binários". Nenhum worker: `ok` "nenhum worker ativo".
- O contrato do relatório (`ValidateRelatorio`, id `workers`) não muda. A lista é saneada e limitada como hoje (`limpa`, `listar`).

### 7. Cache do launcher npm

- **Decidido (dono, 2026-12-01): só avisar, não apagar.** O cache antigo não é a causa. A causa é um processo (ou um launcher de outra instalação global) que ainda roda a versão antiga. Apagar `~/.cache/forge-sdd/5.3.1-beta` não fecha esse processo, e um launcher 5.3.1 ainda instalado (outra versão do Node no nvm) baixaria o binário de novo. Apagar o executável de um worker vivo também esconderia a versão dele do `doctor`.
- O `run.js`, depois de garantir o binário, lista as outras pastas de versão em `cacheDir()/..`. Se houver, imprime **uma vez por versão nova** (marcador `.avisado-<versão>` na pasta da versão atual) uma linha no stderr: "forge-sdd: há binários de outras versões em <pasta> (5.3.1-beta, ...); se uma janela ainda usa um deles, rode forge up --reiniciar". Falha ao listar é silenciosa e nunca bloqueia o comando.
- O `doctor --harness` ganha na checagem `workers` a contagem de versões antigas no cache, só como informação no `ok`, sem virar aviso.

## Modelo do módulo

**Enxuto** (`ARQ-11`). Não há pacote novo. A comparação de versão já existe e muda de casa para `internal/config`, onde mora `CompareVersions`. O registro de worker vai para `internal/monitor`, dono de `ActiveWorkers`. A guarda fica no caminho de escrita de `internal/queue`. O `cmd/` só ganha a flag `--reiniciar` no `up` e a chamada de `queue.DefinirVersao` no `main`.

## Decisões do projeto aplicadas

- **ADR-0008** (sessões com CLI aberta no tmux, despachante de fila): o worker segue como despachante. Só ganha o registro e a checagem de início.
- **ADR-0012** (status por iniciativa, sem regressão de status): a guarda impede que um binário que não conhece `merged` regrave a fila (a partir da 5.3.5).
- **ADR-0015** (modo chat em subagentes): não muda. O modo chat não tem worker, e a guarda da fila vale para qualquer comando.
- **ADR-0022** (spec numa branch, código em uma branch por feature): seguida.
- **ADR-0026** (tmux como opção): o `--reiniciar` vale para o tmux e para as janelas do sistema.
- **feat-105-04** (doctor compara versão): reusa `CompararVersao`/`versaoMenor` e `versaoDoCaminho`, que mudam de casa sem mudar a regra.
- **fix-104-18** (lock órfão, dono por PID): o registro do worker usa o mesmo critério de vivo por PID e não cria outro lock.
- **fix-104-20** (status `merged`, `pr`, `merged_at`): são os campos que a guarda protege.
- `ARQ-01`: domínio em `internal/`, `cmd/` só adapta. `ARQ-02`: `queue` e `monitor` dependem de `config`, sem ciclo (`config` só importa `atomico` e `layout`). `ARQ-04`: só a biblioteca padrão. `ARQ-05`: `--dry-run` do `up --reiniciar` não fecha nada. `DUP-01`: uma regra de comparação (`config.VersaoMenor`) e um critério de worker vivo (`monitor.WorkersAtivos`). `SEG-01`: nome do worker e versão validados e saneados. `SEG-03`: `tmux` e `kill` por argv, sem shell.
- **Fluxos:** "Pipeline Multi-Sessão" ganha a checagem de versão no `up`. "Estados das tasks da fila" não muda.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Comparação de versão com pré-lançamento | `internal/doctor/versao.go` (`versaoMenor`), `config.CompareVersions` | Serve, mas presa ao `doctor` | Mover para `config.VersaoMenor`; o `doctor` chama a nova |
| Versão do binário em execução | `config.BinaryVersion()` | Serve | Reusar |
| Versão de um worker vivo | `doctor.checaWorkers`, `versaoDoCaminho` | Só pelo caminho do cache do npm; o resto é "desconhecida" | Mover `versaoDoCaminho` para o `monitor` como fallback; a fonte principal é o registro novo |
| Workers vivos do projeto | `monitor.ActiveWorkers`, `ActiveWorkersPorPapel`, `InspectProjectProcesses` | Contam processos, sem versão | Base de `WorkersAtivos`; as duas viram atalhos dela |
| Caminho absoluto do binário | `pipeline.ResolveBin()` | Já vai para as janelas novas | Reusar; também no `PATH` da sessão tmux |
| Sessão tmux existente | `pipeline.LaunchTmux` | Faz `attach` sem conferir | Checar versão antes do `attach`; `--reiniciar` recria |
| Escrita atômica | `atomico`, `queue.WriteJSONAtomic` | Serve | Reusar no registro e na fila |
| Trava da fila | `queue.travarFila` | Serve | A guarda roda dentro dela |
| Retorno do job com lease vencido | `internal/bus` (lease) | Serve | O `--reiniciar` confia nele; nada novo |
| Pasta de runtime | `layout.Runtime`, `.forge/runtime/` | Serve, fora do git | Nova subpasta `workers/` |
| Skills e auto-skills | `.agents/skills/` | Nada sobre versão de worker | Nenhuma skill muda; o guia de atualização ganha a nota |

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
| `feat-104-21a` versão do worker: registro e `doctor` | M | nenhuma | `internal/config/version.go` (`VersaoMenor`, `VersaoComparavel`), `internal/doctor/{versao,harness}.go`, `internal/monitor/workers.go` (novo: registro, `WorkersAtivos`, `WorkersDeOutraVersao`, `versaoDoCaminho`), `internal/monitor/ps.go`, `internal/pipeline/worker.go` (grava e apaga o registro) |
| `feat-104-21b` guarda da fila e recusa do worker | M | 21a mesclada | `internal/queue/{queue,state}.go` (`EscritoPor`, guarda, `DefinirVersao`, `ErrFilaDeVersaoMaisNova`), `cmd/forge-sdd/main.go`, `internal/pipeline/worker.go` (checagem de início) |
| `feat-104-21c` `forge up` com a mesma versão e `--reiniciar` | M | 21a mesclada (paralela à 21b) | `cmd/forge-sdd/up.go`, `internal/pipeline/{tmux,launcher}.go` (checagem antes do `attach`, `PATH` e `FORGE_SDD_BIN` na sessão, fechamento) |
| `feat-104-21d` aviso do cache no launcher e nota de atualização | P | nenhuma | `npm/bin/run.js`, `npm/test/run.test.js` (novo, `node --test`), `docs/atualizar.md` (seção da 5.3.5) |

A 21b e a 21c tocam arquivos diferentes, com uma exceção: só a 21b muda `internal/pipeline/worker.go` depois da 21a. A 21d é independente e pode ir em paralelo desde o início.

## Testes a escrever (`TST-03`)

| Teste | Pacote | Prova |
|---|---|---|
| `TestVersaoMenor_PreLancamentoAntesDaFinal` | `config` | Tabela movida do `doctor`, mesma regra |
| `TestRegistroWorker_GravaEApaga` | `monitor` | O arquivo tem versão, PID e binário; some ao sair |
| `TestWorkersAtivos_RegistroCaminhoEAnterior` | `monitor` | As três origens com um `CommandRunner` falso |
| `TestWorkersAtivos_RegistroDePIDMortoIgnorado` | `monitor` | Negativo: registro de PID que não está no `ps` não conta |
| `TestWorkersDeOutraVersao_MesmaVersaoVazio` | `monitor` | Negativo: todos na mesma versão não geram aviso |
| `TestChecaWorkers_ListaVersaoDeCada` | `doctor` | `ok` com a lista quando todos batem |
| `TestChecaWorkers_AvisaVersaoDiferente` | `doctor` | `aviso` com o worker 5.3.1 e o `anterior` |
| `TestSave_RecusaFilaDeVersaoMaisNova` | `queue` | Negativo: `escrito_por` 5.3.6, binário 5.3.5: erro `ErrFilaDeVersaoMaisNova`, bytes idênticos |
| `TestWriteFeatureState_RecusaEstadoDeVersaoMaisNova` | `queue` | Negativo: o mesmo no modo `state/` |
| `TestSave_MesmaVersaoOuAntigaGravaECarimba` | `queue` | Grava e carimba `escrito_por` |
| `TestSave_BinarioDevNaoBloqueia` | `queue` | Binário `dev` grava como hoje |
| `TestRunWorker_MaisAntigoNaoGravaFila` | `pipeline` | Negativo: fila com `escrito_por` mais novo: o worker sai com erro, sem tocar a fila nem o barramento, e apaga o registro |
| `TestRunWorker_MaisNovoSoAvisa` | `pipeline` | Worker vivo mais antigo: aviso, e o worker segue |
| `TestUp_SessaoExistenteMesmaVersaoReconecta` | `cmd/forge-sdd` | Negativo: mesma versão reconecta sem aviso |
| `TestUp_SessaoExistenteOutraVersaoRecusa` | `cmd/forge-sdd` | Sem `attach`, com erro e a lista |
| `TestUp_ReiniciarDryRunNaoFecha` | `cmd/forge-sdd` | `--dry-run` imprime o `kill-session` e não o executa |
| `TestBuildTmuxPlan_PathComOBinario` | `pipeline` | O plano tem o `set-environment` de `PATH` e `FORGE_SDD_BIN` |
| `run.test.js` (avisa uma vez, silencioso sem outras versões) | `npm/test` | Aviso com outra versão, nada com só a atual, nada na segunda vez |

O `ps`, o `tmux` e o `kill` são falsos nos testes (`TST-04`). Nenhum teste encerra processo de verdade.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
# comparação com uma casa só (21a)
go test ./internal/config -list 'TestVersaoMenor_PreLancamentoAntesDaFinal' | grep -F 'TestVersaoMenor_PreLancamentoAntesDaFinal'
go test ./internal/config -run 'TestVersaoMenor_PreLancamentoAntesDaFinal' -count=1
if grep -n 'func versaoMenor' internal/doctor/versao.go; then exit 1; fi
# registro do worker e doctor (21a)
go test ./internal/monitor -list 'TestRegistroWorker_GravaEApaga' | grep -F 'TestRegistroWorker_GravaEApaga'
go test ./internal/monitor -list 'TestWorkersAtivos_RegistroCaminhoEAnterior' | grep -F 'TestWorkersAtivos_RegistroCaminhoEAnterior'
go test ./internal/monitor -run 'TestRegistroWorker_GravaEApaga|TestWorkersAtivos_RegistroCaminhoEAnterior' -count=1
# negativo: PID morto não conta e mesma versão não avisa
go test ./internal/monitor -list 'TestWorkersAtivos_RegistroDePIDMortoIgnorado' | grep -F 'TestWorkersAtivos_RegistroDePIDMortoIgnorado'
go test ./internal/monitor -list 'TestWorkersDeOutraVersao_MesmaVersaoVazio' | grep -F 'TestWorkersDeOutraVersao_MesmaVersaoVazio'
go test ./internal/monitor -run 'TestWorkersAtivos_RegistroDePIDMortoIgnorado|TestWorkersDeOutraVersao_MesmaVersaoVazio' -count=1
go test ./internal/doctor -list 'TestChecaWorkers_ListaVersaoDeCada' | grep -F 'TestChecaWorkers_ListaVersaoDeCada'
go test ./internal/doctor -list 'TestChecaWorkers_AvisaVersaoDiferente' | grep -F 'TestChecaWorkers_AvisaVersaoDiferente'
go test ./internal/doctor -run 'TestChecaWorkers_ListaVersaoDeCada|TestChecaWorkers_AvisaVersaoDiferente' -count=1
# guarda da fila (21b)
go test ./internal/queue -list 'TestSave_MesmaVersaoOuAntigaGravaECarimba' | grep -F 'TestSave_MesmaVersaoOuAntigaGravaECarimba'
go test ./internal/queue -list 'TestSave_BinarioDevNaoBloqueia' | grep -F 'TestSave_BinarioDevNaoBloqueia'
go test ./internal/queue -run 'TestSave_MesmaVersaoOuAntigaGravaECarimba|TestSave_BinarioDevNaoBloqueia' -count=1
# negativo: binário mais antigo não grava a fila nem o estado
go test ./internal/queue -list 'TestSave_RecusaFilaDeVersaoMaisNova' | grep -F 'TestSave_RecusaFilaDeVersaoMaisNova'
go test ./internal/queue -list 'TestWriteFeatureState_RecusaEstadoDeVersaoMaisNova' | grep -F 'TestWriteFeatureState_RecusaEstadoDeVersaoMaisNova'
go test ./internal/queue -run 'TestSave_RecusaFilaDeVersaoMaisNova|TestWriteFeatureState_RecusaEstadoDeVersaoMaisNova' -count=1
# negativo: worker mais antigo não grava a fila (21b)
go test ./internal/pipeline -list 'TestRunWorker_MaisAntigoNaoGravaFila' | grep -F 'TestRunWorker_MaisAntigoNaoGravaFila'
go test ./internal/pipeline -list 'TestRunWorker_MaisNovoSoAvisa' | grep -F 'TestRunWorker_MaisNovoSoAvisa'
go test ./internal/pipeline -run 'TestRunWorker_MaisAntigoNaoGravaFila|TestRunWorker_MaisNovoSoAvisa' -count=1
# forge up (21c)
go test ./cmd/forge-sdd -list 'TestUp_SessaoExistenteOutraVersaoRecusa' | grep -F 'TestUp_SessaoExistenteOutraVersaoRecusa'
go test ./cmd/forge-sdd -list 'TestUp_ReiniciarDryRunNaoFecha' | grep -F 'TestUp_ReiniciarDryRunNaoFecha'
go test ./cmd/forge-sdd -run 'TestUp_SessaoExistenteOutraVersaoRecusa|TestUp_ReiniciarDryRunNaoFecha' -count=1
# negativo: mesma versão reconecta sem aviso
go test ./cmd/forge-sdd -list 'TestUp_SessaoExistenteMesmaVersaoReconecta' | grep -F 'TestUp_SessaoExistenteMesmaVersaoReconecta'
go test ./cmd/forge-sdd -run 'TestUp_SessaoExistenteMesmaVersaoReconecta' -count=1
go test ./internal/pipeline -list 'TestBuildTmuxPlan_PathComOBinario' | grep -F 'TestBuildTmuxPlan_PathComOBinario'
go test ./internal/pipeline -run 'TestBuildTmuxPlan_PathComOBinario' -count=1
go run ./cmd/forge-sdd up --help | grep -F -- '--reiniciar'
# launcher npm (21d)
node --test npm/test/
grep -F "5.3.5" docs/atualizar.md
grep -F 'forge up --reiniciar' npm/bin/run.js
# sem regressão
go test ./internal/config ./internal/monitor ./internal/doctor ./internal/queue ./internal/pipeline ./cmd/forge-sdd -count=1
go vet ./...
```

## Fora de escopo

- Corrigir os binários 5.3.1 a 5.3.4: eles não conhecem a guarda. A defesa contra eles é o `up`, o worker novo e o `doctor`.
- Atualizar o forge sozinho ou baixar a versão nova a partir do worker.
- Guarda de versão nos arquivos do barramento (`.forge/runtime/queues/`) e nas filas de estação (`builder.json`, `governance.json`): são derivados e não carregam `pr`/`merged_at`.
- Apagar o cache antigo do npm (Decisão do dono 3).
- Windows: o `--reiniciar` nas janelas do sistema encerra por PID; a checagem segue compilada, como na fix-104-18.

## Decisões do dono (aprovadas em 2026-12-01: valem as 4 recomendações)

1. **`forge up` com sessão de outra versão:** recusa e exige `--reiniciar`. Fechar sozinho derrubaria um agente no meio de uma task sem o dono ver; reconectar com aviso deixaria o worker velho gravando a fila. (feat-104-21c)
2. **Worker mais antigo:** sai com erro, sem gravar a fila nem o barramento. Só avisar não impede a perda de campos. (feat-104-21b)
3. **Cache do npm:** só avisa, não apaga (motivo no item 7 do Desenho). (feat-104-21d)
4. **`PATH` da sessão tmux com o diretório do binário:** sim, com `FORGE_SDD_BIN`, para o agente do modo live usar a mesma versão. (feat-104-21c)
