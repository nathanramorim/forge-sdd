# feat-126-12: `forge up` abre só o orquestrador; as janelas dos papéis sobem com o trabalho

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 126 pedidos 1 e 3, RN-1, RN-2, RN-3, ADR-0034 D-1 e D-2; antigas feat-126-03, feat-126-04 e feat-126-09
**Status:** **substituída pela 132-05** (spec 132); testes mapeados em `criteria.md`, "Substituídas pela 132". Vale com o merge da spec 132; o conteúdo abaixo fica como histórico e não vai à fila.
**Tamanho:** M
**Depende de:** feat-126-07, feat-126-11

## Objetivo

O `forge up` abre três janelas de uma vez, haja ou não trabalho, e cada uma sobe seus servidores MCP. Esta feature faz o `forge up` abrir só o orquestrador e o condutor. O condutor (feat-126-07) passa a abrir a janela do papel quando há job, e a janela ociosa por 10 minutos fecha.

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende o launcher, o worker e o condutor.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `cmd/forge-sdd/up.go`, `internal/pipeline/launcher.go` | abre orquestrador e condutor; `--todas` mantém o comportamento antigo por uma versão menor; `--reiniciar` e a conferência de versão continuam |
| `internal/pipeline/condutor.go` | com `forge up`, abre janela do sistema em vez de worker invisível |
| `internal/pipeline/worker.go`, `internal/config` | `--ocioso <duração>`; `sessoes.ocioso_minutos` (padrão 10; `0` mantém aberta); nunca encerra com job em andamento |
| `.claude/agents/lider.md` e templates | o agente da entrada passa a ser o orquestrador (até 420 bytes; conteúdo na reference da feat-126-01) |
| `forge-up.sh`, `forge-up.ps1`, `.forge/LEIA-ME.md`, `forge.json.example`, `docs/pipeline.md` | texto novo; corrige o padrão de janelas em `docs/pipeline.md` |

## Decisões do projeto aplicadas

- **ADR-0034 D-1, D-2 e D-3.**
- **ADR-0026:** janelas do sistema por padrão.
- **ADR-0005:** o orquestrador é mais um papel resolvido por `CLIFor`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Abertura | `launcher.go:17-19,125`, `up.go` | três sessões fixas | **estender** | `DUP-01` |
| `--reiniciar` e versão | `up.go:75`, `versao_up.go:18` (PR #368) | pronto | **manter** | `DUP-01` |
| Escolha do terminal | menu de Configurações (PR #343) | grava `terminal` | **reusar** | `DUP-01` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-05`, `ARQ-06`, `SEG-03`, `SEG-06`, `COD-01`, `COD-04`, `DUP-01`, `DUP-06`, `TST-02`, `TST-04`.

Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./cmd/forge-sdd -list 'TestUpAbreSoOrquestrador' | grep -F 'TestUpAbreSoOrquestrador'
go test ./internal/pipeline -list 'TestWorkerEncerraOciosoSemCortarJob' | grep -F 'TestWorkerEncerraOciosoSemCortarJob'
go test ./cmd/forge-sdd -run 'TestUp' -count=1
go test ./internal/pipeline -run 'TestWorkerEncerraOcioso|TestLauncher' -count=1
go test ./internal/scaffold -count=1
# negativo: ocioso não encerra com job em andamento
go test ./internal/pipeline -run 'TestWorkerEncerraOciosoSemCortarJob' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestUpAbreSoOrquestrador` falha se `forge up --dry-run` listar uma janela de papel sem `--todas`, ou se `--reiniciar` deixar de fechar workers de outra versão. `TestWorkerEncerraOciosoSemCortarJob` falha se o worker encerrar com job em `processing`.
