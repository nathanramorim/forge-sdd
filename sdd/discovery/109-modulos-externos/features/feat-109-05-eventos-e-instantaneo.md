# feat-109-05: o módulo acompanha a esteira (eventos e instantâneo)

**Iniciativa:** 109-modulos-externos
**Origem:** `plan.md`, tasks 109-06 (eventos) e 109-07 (instantâneo)
**Status:** proposta (PR draft de 02/12/2026), aguarda leitura do dono; não enfileirada
**Tamanho:** L
**Depende de:** feat-109-03

## Problema

Com as feats 01 a 04, o módulo só age quando alguém o chama. Para o quadro andar sozinho ou o painel se atualizar, o módulo precisa saber o que a esteira fez. Desde 20/11 o core ganhou os pontos que faltavam: a fila registra o merge (`merged`, `pr`, `merged_at`) e a reconciliação acha os PRs mesclados. Esta feature avisa o módulo nesses pontos, sem nunca atrasar a fila, e oferece uma foto de leitura do estado.

## Regras de negócio

- RN-3 e RN-8: evento aditivo, semântico (sem caminho de arquivo), no máximo uma vez, melhor esforço, prazo de 10 s (até 30 s se o manifesto pedir). Erro ou lentidão do módulo nunca muda a saída nem o código do comando do core; o último erro fica para o `doctor`.
- Sem módulo ativo: nenhum evento montado, nenhum processo.
- Eventos v1 entregues aqui: `feature.estado_mudou` (`de`, `para`, incluindo `merged`), `veredito.gravado` (`ponto`, `conforme`, `head_sha`), `pr.aberto`, `pr.mesclado`, `spec.aprovada`, `iniciativa.arquivada`. `pr.pronto` fica de fora: o `gh pr ready` é do dono e não passa por um comando Go.
- `forge modulo contexto --json` é só leitura: iniciativas com a classificação única (ativa, backlog, entregue), estado por feature, PRs, `wip_humano`, `modo`, `max_parallel_tasks`.
- RN-7: o módulo não escreve estado do core; não há canal de volta (decisão 7, ainda aberta, recomendação mantida).

## Modelo do módulo

**Completo** (`ARQ-11`): envelope e emissão em `internal/modulo`; os pontos de emissão só chamam uma função injetada (`ARQ-02`: `queue` e `pipeline` não importam detalhes do módulo).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/modulo/evento.go` (novo) | `Envelope` v1, lista fechada, `Emitir` com prazo |
| `internal/modulo/contexto.go` (novo) | instantâneo de leitura |
| `cmd/forge-sdd/queue.go` | emite em `next`, `complete`, `review`, `merged` (`:381`) e `reconcile` (`:202`) |
| `cmd/forge-sdd/worker.go` | emite `pr.aberto` em `pipeline pr-opened` (`:117`) |
| ponto de aprovação e `forge archive` | `spec.aprovada` onde o Go reconhece a aprovação (`internal/pipeline/gate1_marcador.go`); `iniciativa.arquivada` depois do move |
| `cmd/forge-sdd/modulo.go` | subcomando `contexto --json` |

## Decisões do projeto aplicadas

- **ADR-0004:** o Go decide o fluxo; o módulo só reage. **ADR-0012:** o veredito é gravado pelo Go; o evento só informa.
- **ADR-0015/0016:** só a raiz principal grava a fila; o evento sai depois da gravação.
- **fix-104-20 e fix-119-01:** `queue.Concluida` e `ClassificarIniciativa` são a regra única de concluída.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Merge na fila | `forge queue merged` (`cmd/forge-sdd/queue.go:381`, 104-20a, #352) | ponto novo | emitir `pr.mesclado` |
| Reconciliação | `internal/queue/reconciliar.go:79` (104-20b, #356; 119-01b, #378) | promove a `merged` | emitir na promoção, nunca em simulação |
| Regra de concluída | `internal/queue/mesclada.go:16,22` | entregue | reusar no instantâneo |
| Estado por feature | `state/<sid>.json` (106-07a, #169) com `escrito_por` (104-21b) | esquema definido | o evento não expõe o arquivo |
| Barramento e inbox | `internal/bus`, `internal/notify` | outro conceito | não reusar (`DUP-01`) |

## Dependências novas

Nenhuma.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `DUP-01`, `FLX-06`, `SEG-01`, `SEG-05`, `TST-03`, `TST-04`. Rules: `sdd-arquitetura`, `sdd-seguranca`, `sdd-fluxo-e-portao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
go test ./internal/modulo -list 'TestEnvelopeDoEventoV1' | grep -F 'TestEnvelopeDoEventoV1'
go test ./internal/modulo -list 'TestEventosSaemDoFeatureEstadoMudou' | grep -F 'TestEventosSaemDoFeatureEstadoMudou'
go test ./internal/modulo -list 'TestEventoPRMescladoNaReconciliacao' | grep -F 'TestEventoPRMescladoNaReconciliacao'
go test ./internal/modulo -list 'TestInstantaneoSomenteLeitura' | grep -F 'TestInstantaneoSomenteLeitura'
go test ./internal/pipeline -list 'TestEsteiraCompletaIdenticaSemModulo' | grep -F 'TestEsteiraCompletaIdenticaSemModulo'
go test ./internal/modulo ./internal/queue ./internal/pipeline -count=1
go test ./cmd/forge-sdd -run 'TestSemModulo|TestQueue' -count=1
# negativo: sem caminho no payload, módulo lento ou com erro não muda a fila, módulo não escreve estado
go test ./internal/modulo -list 'TestPayloadNaoTemCaminhoDeArquivo' | grep -F 'TestPayloadNaoTemCaminhoDeArquivo'
go test ./internal/modulo -list 'TestModuloLentoNaoBloqueiaAFila' | grep -F 'TestModuloLentoNaoBloqueiaAFila'
go test ./internal/modulo -list 'TestModuloComErroNaoMudaCodigoDeSaida' | grep -F 'TestModuloComErroNaoMudaCodigoDeSaida'
go test ./internal/modulo -list 'TestModuloNaoPodeEscreverEstadoDoCore' | grep -F 'TestModuloNaoPodeEscreverEstadoDoCore'
go test ./internal/modulo -run 'TestPayloadNaoTemCaminhoDeArquivo|TestModuloLentoNaoBloqueiaAFila|TestModuloComErroNaoMudaCodigoDeSaida|TestModuloNaoPodeEscreverEstadoDoCore' -count=1
```

**Teste negativo (`TST-03`):** `TestModuloLentoNaoBloqueiaAFila` usa módulo falso que dorme 60 s e falha se `queue complete` passar de 12 s ou se a fila gravada diferir da gravada sem módulo. `TestPayloadNaoTemCaminhoDeArquivo` falha se algum valor do envelope contiver `/` de caminho do projeto ou `queue.json`.
