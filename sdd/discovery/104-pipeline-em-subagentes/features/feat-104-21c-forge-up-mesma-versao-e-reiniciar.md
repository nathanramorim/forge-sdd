# feat-104-21c: `forge up` com a mesma versão e `--reiniciar`

**Iniciativa:** 104-pipeline-em-subagentes
**Origem:** `fix-104-21` (`fixes/fix-104-21-versao-unica-nas-janelas.md`), item 4 do Desenho
**Versão alvo:** 5.3.5-beta
**Status:** implementada (PR em draft, aguarda Governança)
**Tamanho:** M
**Depende de:** feat-104-21a

## Objetivo

Em 2026-11-30 o `forge up` da versão nova reconectou a uma sessão tmux cujas janelas do builder e do reviewer rodavam a 5.3.1-beta. Esta feature faz o `up` conferir a versão dos workers do projeto antes de reconectar: com todos na mesma versão, reconecta como hoje; com algum de outra versão (ou de origem `anterior`), recusa, lista os workers e pede `forge up --reiniciar` (Decisão do dono 1). A flag nova `--reiniciar` fecha a sessão (ou os workers, nas janelas do sistema) e abre de novo com o binário atual. A sessão tmux nova põe o diretório do binário no `PATH` e define `FORGE_SDD_BIN`, para o agente do modo live chamar o mesmo `forge` (Decisão do dono 4).

## Modelo do módulo

**Enxuto** (`ARQ-11`): a regra de "outra versão" já existe em `monitor` (21a). O `pipeline` ganha a checagem antes do `attach`, o fechamento e o ambiente da sessão; o `cmd/forge-sdd/up.go` só lê a flag e imprime.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/versao_up.go` (novo) | `ConferirVersaoDasJanelas(dir, versao string, runner monitor.CommandRunner) ([]monitor.WorkerAtivo, error)` (devolve os de outra versão) e `PlanoDeReinicio(...)` (argv de `tmux kill-session -t =<sessão>` ou lista de PIDs para `SIGTERM`) |
| `internal/pipeline/tmux.go` | `BuildTmuxPlan` (`:60`): `Create` ganha `set-environment -t <sessão> FORGE_SDD_BIN <bin>` e `set-environment -t <sessão> PATH <dir do bin>:<PATH>`; o comando de cada painel criado antes do `set-environment` (o do `new-session`) exporta as duas variáveis, com `shQuote` |
| `internal/pipeline/launcher.go` | janelas do sistema: a mesma conferência antes de abrir e o encerramento por PID do `--reiniciar`, com `Signaler` injetável |
| `internal/pipeline/versao_up_test.go` e `tmux_test.go` | `TestBuildTmuxPlan_PathComOBinario` e testes da conferência com `ps` e `tmux` falsos |
| `cmd/forge-sdd/up.go` | flag `--reiniciar`; antes de `LaunchTerminalTmux` (`:88`), se a sessão existe (`tmux has-session -t =<sessão>`), chama a conferência; recusa com a lista ou reconecta; com `--reiniciar`, fecha e recria |
| `cmd/forge-sdd/up_test.go` | `TestUp_SessaoExistenteMesmaVersaoReconecta`, `TestUp_SessaoExistenteOutraVersaoRecusa`, `TestUp_ReiniciarDryRunNaoFecha` |

### Regras

- **Sessão existente, mesma versão:** reconecta sem aviso (mensagem de hoje, `up.go:90`).
- **Sessão existente, outra versão ou `anterior`:** não chama `attach`. Imprime cada worker (nome, PID, versão, origem) e sai com erro: "a sessão forge já tem workers da 5.3.1-beta; rode forge up --reiniciar para fechá-la e abrir com a 5.3.5-beta".
- **Binário `dev`:** não comparável; não bloqueia (`config.VersaoComparavel`). Worker `anterior` continua bloqueando, porque prova uma versão anterior à 5.3.5.
- **`--reiniciar` no tmux:** `tmux kill-session -t =<sessão>` por argv (`SEG-03`), depois o plano de criação normal. Nome da sessão validado por `IsValidTmuxSessionName` antes do `kill` (`SEG-01`).
- **Quem recebe `SIGTERM` (decisão do Líder, reconferência do PR #368):** só os PIDs do registro deste projeto (`.forge/runtime/workers/*.json`, da 21a, dentro do próprio diretório), reconferidos na hora do sinal: PID vivo no `ps` e comando ainda de worker forge. Nada vindo do casamento por texto recebe sinal. A sessão tmux do projeto continua saindo pelo `kill-session -t =<sessão>` validado.
- **Identidade do processo do registro (terceira conferência do PR #368):** o registro só vale se o processo vivo for o mesmo que o gravou. O início (agora menos o `etime` do `ps`) precisa bater com `iniciado_em`, com tolerância de 10 s. Quando os dois são absolutos, o binário do comando precisa ser o `bin` do registro (comparado também sem symlinks). Um registro que não passa é velho (PID reaproveitado, por exemplo por um worker de outro projeto): não conta como worker do projeto, nem no `dispatch` nem no `doctor`, e nunca recebe sinal. A leitura não apaga o arquivo, porque o `doctor` só lê; o próximo worker com o mesmo nome o sobrescreve.
- **Worker encerra com `SIGHUP`:** além de `Interrupt` e `SIGTERM`, o `forge worker` trata `SIGHUP` (a janela fecha, ou o `kill-session` derruba a sessão), para o `defer` apagar o registro.
- **Workers sem registro** (anteriores à 5.3.5 ou só detectados pelo texto): o `--reiniciar` não os encerra. Lista cada um (PID e comando curto), diz para fechá-los à mão e sai com erro se algum continuar aberto depois do `kill-session`. O menu mostra a mesma lista antes de perguntar.
- **Casamento por texto (`comandoCitaDiretorio`):** só para detectar e avisar (recusa do `up`, `doctor`). Ocorrência aberta por aspa fecha com a mesma aspa ou com `/`; sem aspa, só o fim do comando, `/` ou `;` vêm depois (espaço, `(` e `&` não). Um falso positivo aqui vira aviso, nunca sinal.
- **Worker reconhecido pelo comando** (`<bin> worker ... --role builder|reviewer`, com o executável sendo o do forge: `forge`, `forge-sdd` ou o nome do binário atual; `claude "rode forge worker ..."` não conta), não pelo papel que o `ps` inferiu: no tmux, o PID do painel recebe o título do painel como papel, e o shell faz `exec` no worker. Shell e launcher (`bash -c`, `node`) não contam: o worker é o filho.
- **`--reiniciar` nas janelas do sistema:** a mesma regra; depois abre as janelas.
- **Jobs em andamento:** voltam à fila pelo vencimento do lease do barramento, que já existe; nada novo.
- **`--dry-run` (`ARQ-05`):** a conferência roda (só leitura) e o `up` imprime o que faria, inclusive o `kill-session` ou os PIDs do `--reiniciar`, sem executar.
- **Janelas do sistema sem `--reiniciar`:** com worker ativo de outra versão, a mesma recusa.

## Decisões do projeto aplicadas

- **ADR-0008** (sessões com CLI aberta no tmux): o `up` segue abrindo as três sessões; só confere a versão antes de reconectar.
- **ADR-0026** (tmux como opção): o `--reiniciar` vale para o tmux e para as janelas do sistema.
- **Decisões do dono 1 e 4 (fix-104-21):** recusa com `--reiniciar`; `PATH` e `FORGE_SDD_BIN` na sessão tmux.
- **fix-104-18** (dono por PID): o encerramento usa os PIDs vivos do mesmo critério; não cria lock.
- `ARQ-01`: `cmd/` só lê a flag e imprime. `ARQ-02`: `pipeline` já importa `monitor`. `ARQ-05`: `--dry-run` não fecha nada. `ARQ-06`: flag nova documentada no `--help`. `SEG-03`: `tmux` e sinal por argv/syscall, sem shell. `DUP-01`: a regra de outra versão é a `monitor.WorkersDeOutraVersao`, sem cópia.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Workers vivos com versão | `monitor.WorkersAtivos`, `WorkersDeOutraVersao` (21a) | serve | reusar | conferência do `up` |
| Sessão tmux existente | `internal/pipeline/tmux.go:219` `LaunchTmux` | faz `attach` sem conferir | estender | conferência antes, no `up` |
| Plano tmux | `internal/pipeline/tmux.go:60` `BuildTmuxPlan`, `Create` | sem ambiente do binário | estender | `set-environment` e `export` |
| Caminho absoluto do binário | `internal/pipeline/launcher.go:302` `ResolveBin` | já vai para as janelas novas | reusar | base do `PATH` e do `FORGE_SDD_BIN` |
| Encerrar processo | `internal/monitor/ps.go:334` `DefaultSignaler`, `Signaler` | serve | reusar | `--reiniciar` nas janelas do sistema |
| Nome de sessão válido | `internal/pipeline/tmux.go:26` `IsValidTmuxSessionName` | serve | reusar | antes do `kill-session` |
| Retorno de job com lease vencido | `internal/bus` | serve | reusar | nada novo |

## Dependências novas

`Nenhuma` (`ARQ-04`, `SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-05`, `ARQ-06`, `ARQ-11`, `COD-01`, `COD-03`, `DUP-01`, `DUP-02`, `SEG-01`, `SEG-03`, `SEG-07`, `TST-01`, `TST-02`, `TST-03`, `TST-04`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./cmd/forge-sdd -list 'TestUp_SessaoExistenteOutraVersaoRecusa' | grep -F 'TestUp_SessaoExistenteOutraVersaoRecusa'
go test ./cmd/forge-sdd -run 'TestUp_SessaoExistenteOutraVersaoRecusa' -count=1
# negativo: mesma versão reconecta sem aviso; --dry-run do --reiniciar não fecha nada
go test ./cmd/forge-sdd -list 'TestUp_SessaoExistenteMesmaVersaoReconecta' | grep -F 'TestUp_SessaoExistenteMesmaVersaoReconecta'
go test ./cmd/forge-sdd -list 'TestUp_ReiniciarDryRunNaoFecha' | grep -F 'TestUp_ReiniciarDryRunNaoFecha'
go test ./cmd/forge-sdd -run 'TestUp_SessaoExistenteMesmaVersaoReconecta|TestUp_ReiniciarDryRunNaoFecha' -count=1
# negativo: nas janelas do sistema, o --reiniciar só sinaliza os PIDs dos workers do projeto
go test ./internal/pipeline -list 'TestReiniciar_SoSinalizaWorkersDoProjeto' | grep -F 'TestReiniciar_SoSinalizaWorkersDoProjeto'
go test ./internal/pipeline -run 'TestReiniciar_SoSinalizaWorkersDoProjeto' -count=1
go test ./internal/pipeline -list 'TestBuildTmuxPlan_PathComOBinario' | grep -F 'TestBuildTmuxPlan_PathComOBinario'
go test ./internal/pipeline -run 'TestBuildTmuxPlan_PathComOBinario' -count=1
go run ./cmd/forge-sdd up --help | grep -F -- '--reiniciar'
go test ./internal/pipeline ./cmd/forge-sdd -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestUp_ReiniciarDryRunNaoFecha` usa um `TmuxRunner` falso que registra cada argv e falha se `kill-session` ou `attach` forem executados (só impressos). `TestReiniciar_SoSinalizaWorkersDoProjeto` usa um `Signaler` falso e falha se um PID fora de `WorkersAtivos` receber sinal. Nenhum teste chama `tmux` ou `kill` de verdade (`TST-04`).
