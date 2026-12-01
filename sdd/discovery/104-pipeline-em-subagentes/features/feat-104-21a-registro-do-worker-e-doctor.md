# feat-104-21a: versão do worker, registro e `doctor`

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-21` (`fixes/fix-104-21-versao-unica-nas-janelas.md`), itens 1, 2 e 6 do Desenho
**Versão alvo:** 5.3.5-beta
**Status:** implementada (PR em draft, aguarda Governança)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

Hoje ninguém sabe a versão das janelas do builder e do reviewer: o `doctor --harness` só a deduz pelo caminho do cache do npm, e o resto fica "desconhecida". Esta feature dá ao worker um registro com a versão exata, cria um critério único de "worker vivo com versão" (`monitor.WorkersAtivos`) e faz o `doctor --harness` listar a versão de cada worker do projeto. A comparação de versão passa a ter uma casa só (`config.VersaoMenor`). É a base da 21b (guarda da fila e recusa do worker) e da 21c (`forge up`).

## Modelo do módulo

**Enxuto** (`ARQ-11`): nenhum pacote novo. A comparação muda de `internal/doctor` para `internal/config`, onde já mora `CompareVersions`. O registro e a leitura dos workers ficam em `internal/monitor`, dono de `ActiveWorkers`. O `pipeline` só grava e apaga o registro.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/config/version.go` | `VersaoMenor(a, b string) bool` (regra movida de `doctor/versao.go:42`, pré-lançamento antes da final) e `VersaoComparavel(v string) bool` (falso para vazio e `dev`) |
| `internal/config/version_test.go` | `TestVersaoMenor_PreLancamentoAntesDaFinal` (tabela movida do `doctor`) |
| `internal/doctor/versao.go` | `versaoMenor` sai; `CompararVersao` chama `config.VersaoMenor` (`COD-04`) |
| `internal/monitor/workers.go` (novo) | `RegistroWorker`, `GravarRegistro`, `ApagarRegistro`, `WorkerAtivo`, `WorkersAtivos`, `WorkersDeOutraVersao`, `versaoDoCaminho` (movida de `doctor/harness.go:279-290`) |
| `internal/monitor/workers_test.go` (novo) | testes do registro e das três origens, com `CommandRunner` falso |
| `internal/monitor/ps.go` | `:370-391` `ActiveWorkers` e `ActiveWorkersPorPapel`: mesma assinatura, contam a partir de `WorkersAtivos` |
| `internal/doctor/harness.go` | `:300` `checaWorkers` usa `monitor.WorkersAtivos` (só o projeto) e lista a versão de cada um; `caminhoWorker`/`versaoDoCaminho` saem daqui |
| `internal/doctor/harness_test.go` | `TestChecaWorkers_ListaVersaoDeCada`, `TestChecaWorkers_AvisaVersaoDiferente` |
| `internal/pipeline/worker.go` e `internal/pipeline/deliver.go` | `RunWorker` (`:60`) e `RunDeliverWorker` (`:165`) gravam o registro ao iniciar e o apagam ao sair normalmente (`defer`) |

### Contrato

```go
// internal/config
func VersaoMenor(a, b string) bool     // a < b; pré-lançamento antes da versão final
func VersaoComparavel(v string) bool   // false para "" e "dev"

// internal/monitor
type RegistroWorker struct {
    Schema     int    `json:"schema"`      // 1
    Nome       string `json:"nome"`        // validado por bus.ValidWorker
    Papel      string `json:"papel"`       // builder | reviewer
    PID        int    `json:"pid"`
    Versao     string `json:"versao"`
    Bin        string `json:"bin"`         // caminho absoluto
    IniciadoEm string `json:"iniciado_em"` // RFC 3339
}
type WorkerAtivo struct {
    Nome, Papel, Versao, Bin string
    PID                      int
    Origem                   string // "registro" | "caminho" | "anterior"
}
func GravarRegistro(dir string, r RegistroWorker) error
func ApagarRegistro(dir, nome string) error
func WorkersAtivos(dir string, runner CommandRunner) ([]WorkerAtivo, error)
func WorkersDeOutraVersao(ativos []WorkerAtivo, versao string) []WorkerAtivo
```

- O registro fica em `.forge/runtime/workers/<nome>.json` (`layout.ForgeRuntime`), gravado com `atomico`, permissão `0o644`. Nome inválido (`bus.ValidWorker`) é recusado antes de montar o caminho (`SEG-01`).
- `WorkersAtivos` cruza os despachantes vivos de `InspectProjectProcesses` (o mesmo filtro de hoje em `ActiveWorkersPorPapel`) com os registros, pelo PID. Registro de PID que não está vivo é ignorado. Sem registro: `caminho` se `versaoDoCaminho` acha a versão; senão `anterior` (toda versão a partir da 5.3.5 grava registro).
- `WorkersDeOutraVersao` devolve os de versão diferente (`config.VersaoMenor` nos dois sentidos) e os `anterior`. Versão não comparável (`dev`) não entra como diferente.
- `checaWorkers`: todos na versão do binário dá `ok` com a lista (`forge-builder pid 123 5.3.5-beta (registro)`); algum diferente ou `anterior` dá `aviso` com a sugestão "rode forge up --reiniciar; o doctor não encerra processos nem executa binários"; nenhum dá `ok` "nenhum worker ativo". O id `workers` e o contrato de `ValidateRelatorio` não mudam; a lista passa por `limpa` e `listar`.
- A contagem de versões antigas no cache do npm no `ok` do `doctor` (item 7 do Desenho) fica nesta feature como informação, sem aviso: lê as pastas irmãs de `<cache>/forge-sdd/<versão>` sem executar nada; falha ao ler é silenciosa.

## Decisões do projeto aplicadas

- **ADR-0008** (despachante de fila no tmux): o worker segue despachante; só ganha o registro.
- **feat-105-04** (doctor compara versão): `versaoMenor` e `versaoDoCaminho` mudam de casa sem mudar a regra.
- **fix-104-18** (dono por PID): o registro usa o mesmo critério de vivo por PID e não cria lock.
- **Decisão do dono 3 (fix-104-21):** o cache não é apagado; o `doctor` só informa.
- `ARQ-01`: domínio em `internal/`. `ARQ-02`: `monitor` passa a importar `config` e `bus` (nenhum dos dois importa `monitor`; sem ciclo). `ARQ-04`: só a biblioteca padrão. `DUP-01`: uma regra de comparação e um critério de worker vivo. `COD-04`: as cópias do `doctor` saem. `SEG-01`: nome e versão saneados antes de gravar ou imprimir.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Comparação com pré-lançamento | `internal/doctor/versao.go:42` `versaoMenor`; `internal/config/config.go:120` `CompareVersions` | regra presa ao `doctor` | mover | `config.VersaoMenor`, usada por `doctor`, `monitor` e depois `queue` (`DUP-01`) |
| Versão do binário | `internal/config/version.go:14` `BinaryVersion` | serve | reusar | vai no registro |
| Versão pelo caminho | `internal/doctor/harness.go:279-290` | só cache do npm | mover | fallback `caminho` no `monitor` |
| Workers vivos | `internal/monitor/ps.go:59` `InspectProjectProcesses`, `:370-391` | contam, sem versão | estender | base de `WorkersAtivos` |
| Escrita atômica | `internal/atomico` | serve | reusar | registro |
| Nome de worker válido | `internal/bus/job.go:273` `ValidWorker` | serve | reusar | `SEG-01` |
| Pasta de runtime | `layout.ForgeRuntime` (`.forge/runtime/`) | fora do git | reusar | subpasta `workers/` |

## Dependências novas

`Nenhuma` (`ARQ-04`, `SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-11`, `COD-01`, `COD-03`, `COD-04`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/config -list 'TestVersaoMenor_PreLancamentoAntesDaFinal' | grep -F 'TestVersaoMenor_PreLancamentoAntesDaFinal'
go test ./internal/config -run 'TestVersaoMenor_PreLancamentoAntesDaFinal' -count=1
if grep -n 'func versaoMenor' internal/doctor/versao.go; then exit 1; fi
if grep -n 'func versaoDoCaminho' internal/doctor/harness.go; then exit 1; fi
go test ./internal/monitor -list 'TestRegistroWorker_GravaEApaga' | grep -F 'TestRegistroWorker_GravaEApaga'
go test ./internal/monitor -list 'TestWorkersAtivos_RegistroCaminhoEAnterior' | grep -F 'TestWorkersAtivos_RegistroCaminhoEAnterior'
go test ./internal/monitor -run 'TestRegistroWorker_GravaEApaga|TestWorkersAtivos_RegistroCaminhoEAnterior' -count=1
# negativo: registro de PID morto não conta, mesma versão não avisa e nome inválido não grava
go test ./internal/monitor -list 'TestWorkersAtivos_RegistroDePIDMortoIgnorado' | grep -F 'TestWorkersAtivos_RegistroDePIDMortoIgnorado'
go test ./internal/monitor -list 'TestWorkersDeOutraVersao_MesmaVersaoVazio' | grep -F 'TestWorkersDeOutraVersao_MesmaVersaoVazio'
go test ./internal/monitor -list 'TestGravarRegistro_NomeInvalidoRecusa' | grep -F 'TestGravarRegistro_NomeInvalidoRecusa'
go test ./internal/monitor -run 'TestWorkersAtivos_RegistroDePIDMortoIgnorado|TestWorkersDeOutraVersao_MesmaVersaoVazio|TestGravarRegistro_NomeInvalidoRecusa' -count=1
go test ./internal/doctor -list 'TestChecaWorkers_ListaVersaoDeCada' | grep -F 'TestChecaWorkers_ListaVersaoDeCada'
go test ./internal/doctor -list 'TestChecaWorkers_AvisaVersaoDiferente' | grep -F 'TestChecaWorkers_AvisaVersaoDiferente'
go test ./internal/doctor -run 'TestChecaWorkers_ListaVersaoDeCada|TestChecaWorkers_AvisaVersaoDiferente' -count=1
go test ./internal/config ./internal/monitor ./internal/doctor ./internal/pipeline -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestWorkersAtivos_RegistroDePIDMortoIgnorado` grava um registro com PID ausente do `ps` falso e falha se ele aparecer em `WorkersAtivos`; `TestGravarRegistro_NomeInvalidoRecusa` falha se um nome com `../` criar arquivo fora de `.forge/runtime/workers/`. O `ps` é sempre falso (`TST-04`); nenhum teste lista processos de verdade.
