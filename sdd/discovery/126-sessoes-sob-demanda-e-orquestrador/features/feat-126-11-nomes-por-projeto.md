# feat-126-11: janelas e processos com o nome do projeto

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 126 RN-4, RN-5, ADR-0034 D-4, D-5 e D-8; antiga feat-126-01
**Status:** **backlog** (spec 132, D2); testes mapeados em `criteria.md`, "Substituídas pela 132". Vale com o merge da spec 132; o conteúdo abaixo fica como histórico e não vai à fila.
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

As janelas e os workers usam nomes fixos (`forge-discovery`, `forge-builder`, `forge-reviewer`, `internal/pipeline/launcher.go:17-19`). Com dois projetos abertos, não se sabe qual é qual. Só a sessão tmux já é por projeto (`TmuxSessionName`, `tmux.go:21`). Esta feature dá a cada projeto o nome `<slug>-<papel>`, com sufixo só em colisão.

## Modelo do módulo

**Completo** (`ARQ-11`): guarda um registro de nomes fora do projeto (ADR-0034 D-5).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/identidade.go` (novo) | slug (de `project` em `sdd/.sddrc` ou da pasta; sem acento por tabela própria; até 40 caracteres; `projeto` se vazio), nome por papel, colisão com `<6 hex>` |
| registro `<os.UserConfigDir>/forge-sdd/sessoes/<slug>.json` | criação exclusiva, recusa link simbólico, permissão só do usuário, disputa com um vencedor; órfão continua reservado |
| `cmd/forge-sdd/pipeline_sessoes.go` (novo) | `forge pipeline sessoes [--liberar-nome]` (liberação sob trava) |
| `launcher.go`, `tmux.go`, `internal/monitor/ps.go` | nomes calculados; `forge-*` continua aceito em `--name` (transição) |
| `sdd/memory/constitution.md` | texto novo de `SEG-02` (ADR-0034), registrado na ADR no mesmo PR (`GOV-01`) |

## Decisões do projeto aplicadas

- **ADR-0034 D-4, D-5 e D-8.**
- **ADR-0025:** a única escrita fora do projeto é o registro, sem executável nem configuração de agente.
- **`DUP-04`:** o saneamento do nome fica na mesma casa do nome tmux.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Nome por projeto | `tmux.go:16,21` (`TmuxProjectName`, `TmuxSessionName`) | slug e hash para tmux | **estender** | `DUP-04` |
| Limite do nome | `runner.go:19` (`sessionNameRe`, 61) | regra pronta | **reusar** | `DUP-01` |
| Registro de workers | `.forge/runtime/workers` (PR #367) | nome do worker | **reusar** com o nome novo | `DUP-01` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`SEG-01`, `SEG-02`, `ARQ-05`, `ARQ-11`, `DUP-04`, `GOV-01`, `TST-03`.

Rules: `sdd-seguranca`, `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestNomesPorProjetoRespeitamLimite' | grep -F 'TestNomesPorProjetoRespeitamLimite'
go test ./internal/pipeline -list 'TestNomesColisaoSoComSufixoEFalhaSegura' | grep -F 'TestNomesColisaoSoComSufixoEFalhaSegura'
go test ./internal/pipeline -list 'TestRegistroDeNomesRecusaLinkEDisputa' | grep -F 'TestRegistroDeNomesRecusaLinkEDisputa'
go test ./internal/pipeline -list 'TestRegistroOrfaoNaoPerdeNome' | grep -F 'TestRegistroOrfaoNaoPerdeNome'
go test ./internal/pipeline -list 'TestTransicaoDosNomesFixos' | grep -F 'TestTransicaoDosNomesFixos'
go test ./internal/pipeline -run 'TestNomes|TestRegistro|TestTransicaoDosNomes' -count=1
# negativo: colisão só na segunda pasta; link simbólico é recusado
go test ./internal/pipeline -run 'TestNomesColisaoSoComSufixoEFalhaSegura|TestRegistroDeNomesRecusaLinkEDisputa' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestNomesColisaoSoComSufixoEFalhaSegura` falha se a primeira pasta ganhar sufixo, ou se registro ilegível repetir um nome em vez de usar sufixo. `TestRegistroDeNomesRecusaLinkEDisputa` falha se um link simbólico for seguido, ou se um registro alheio for sobrescrito. `TestRegistroOrfaoNaoPerdeNome` falha se um registro órfão for tomado sem `--liberar-nome`. Com `--dry-run`, nada é gravado.
