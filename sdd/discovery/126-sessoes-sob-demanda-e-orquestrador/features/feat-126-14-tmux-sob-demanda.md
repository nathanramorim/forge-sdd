# feat-126-14: no tmux, os painéis também sobem com o trabalho

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 126 (antiga feat-126-10); ADR-0026
**Status:** **backlog** (spec 132, D3); testes mapeados em `criteria.md`, "Substituídas pela 132". Vale com o merge da spec 132; o conteúdo abaixo fica como histórico e não vai à fila.
**Tamanho:** S
**Depende de:** feat-126-12

## Objetivo

Quem escolhe tmux no menu (PR #343) recebe hoje três painéis fixos (`internal/pipeline/tmux.go:140-168`). Com a feat-126-12, o `forge up` abre só o orquestrador; sem esta feature o modo tmux ficaria com painéis mortos. Esta feature cria o painel do papel quando há job, sem duplicar, e faz o `forge ps` reconhecer os nomes novos e o papel `discovery`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende `tmux.go` e `internal/monitor/ps.go`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/tmux.go` | `GarantirPainel(papel)` idempotente; sem tmux cai para janelas, sem aviso (ADR-0026 D-2) |
| `internal/monitor/ps.go` | papel `discovery`, nomes `<slug>-<papel>`; processo de outra raiz não é atribuído |
| `.forge/LEIA-ME.md` | seção do tmux |

## Decisões do projeto aplicadas

- **ADR-0026 D-1 a D-3; ADR-0006 e ADR-0008** quando o tmux está ativo.
- **Detecção pelo caminho inteiro** (5.3.5): `/x/proj` não casa `/x/proj-2`.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Painéis | `tmux.go:140-168` | três fixos | **estender** | `DUP-01` |
| Detecção de processo | `monitor/ps.go`, `WorkersAtivos` (PR #367) | caminho inteiro | **reusar** | `DUP-01` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`SEG-03`, `DUP-01`, `TST-02`, `TST-03`.

Rules: `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestTmuxSobDemandaSemDuplicar' | grep -F 'TestTmuxSobDemandaSemDuplicar'
go test ./internal/monitor -list 'TestPsNaoAtribuiProcessoDeOutroProjeto' | grep -F 'TestPsNaoAtribuiProcessoDeOutroProjeto'
go test ./internal/pipeline -run 'TestTmux' -count=1
go test ./internal/monitor -run 'TestPs' -count=1
# negativo: processo de outra raiz não é atribuído
go test ./internal/monitor -run 'TestPsNaoAtribuiProcessoDeOutroProjeto' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestTmuxSobDemandaSemDuplicar` falha se um painel existente for criado de novo, ou se, sem tmux, algo além das janelas for tentado. `TestPsNaoAtribuiProcessoDeOutroProjeto` falha se um processo de `/x/proj-2` for contado em `/x/proj`.
