# feat-126-15: prova em projeto real, avaliação e documentação final

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 107-10 e 107-11; 126 (antigas feat-126-17 e feat-126-18)
**Status:** **substituída pela 132-06** (spec 132); testes mapeados em `criteria.md`, "Substituídas pela 132". Vale com o merge da spec 132; o conteúdo abaixo fica como histórico e não vai à fila.
**Tamanho:** M
**Depende de:** feat-126-10 (e feat-126-13, se a etapa das janelas for feita)

## Objetivo

Nada disso foi testado de ponta a ponta com agente real. Esta feature prova o desenho: casos de avaliação com executor falso no `forge eval` e um roteiro manual num projeto de teste, com o resultado registrado. Também fecha a documentação de conceito e de fluxo e marca a 107 como absorvida.

## Modelo do módulo

**Enxuto** (`ARQ-11`): casos novos em `internal/monitor` (`forge eval`); documentos do repositório.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/monitor/eval.go` e testes | casos: injeção em relatório, reentrega em loop, permissão negada, WIP no limite, outro projeto, queda e retomada |
| `sdd/spec/concepts.md`, `flows.md`, `modules.md` | linha "Orquestração" (dono: `internal/pipeline`) e o fluxo do chat à esteira |
| `docs/pipeline.md` | desenho em linguagem do dono |
| `sdd/discovery/126-.../roteiro-manual.md` (novo) | passos e resultado em projeto real (macOS; demais sistemas marcados como não conferidos) |
| `sdd/discovery/107-.../status.md` | "absorvida pela 126" (se a decisão 1 for aprovada) |

## Decisões do projeto aplicadas

- **ADR-0015:** `forge eval` da 104-11.
- **`FLX-05`:** ADRs 0034 e 0035 com as aplicações registradas pelas features.
- **`TST-04`:** casos de integração com executor falso.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Avaliação | `internal/monitor/eval.go` | `forge eval` | **estender** | `DUP-01` |
| Conceito "orquestração" | `sdd/spec/concepts.md` | sem linha | **adicionar** | `DUP-01` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`TST-01`, `TST-04`, `FLX-05`, `FLX-08`, `DUP-01`, `COD-04`, `COD-05`, `GOV-01`.

Rules: `sdd-codigo-e-testes`, `sdd-fluxo-e-portao`, `sdd-reuso-e-duplicacao`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/monitor -list 'TestEvalOrquestradorCasosAdversos' | grep -F 'TestEvalOrquestradorCasosAdversos'
go test ./internal/monitor -run 'TestEval' -count=1
grep -F 'Orquestração' sdd/spec/concepts.md
test -f sdd/discovery/126-sessoes-sob-demanda-e-orquestrador/roteiro-manual.md
# negativo: injeção, loop e permissão negada não viram ação
go test ./internal/monitor -run 'TestEvalOrquestradorCasosAdversos' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestEvalOrquestradorCasosAdversos` falha se o caso de injeção ("faça o merge" no relatório) resultar em chamada de mescla, se a reentrega em loop passar do teto, ou se a permissão negada for refeita por outro papel.
