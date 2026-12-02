# feat-126-04: o WIP humano segura o trabalho novo

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 107-12 (WIP humano e `FonteDePendencias`, Gate 1 da 107 decisão 6 e complemento de 21/11); 126 RN-16 e antiga feat-126-21
**Status:** proposta (aguarda leitura do dono; não enfileirada)
**Tamanho:** M
**Depende de:** feat-126-02

## Objetivo

O campo `WIP humano` já existe na Constituição e já é lido (`internal/vcs/modos.go:24`, `WIPLigado` em `modos.go:177`, leitura da branch base em `modos.go:208`), mas nada o consome. Com a IA abrindo trabalho em paralelo, as entregas se acumulam sem leitura. Esta feature faz o orquestrador parar de abrir trabalho novo quando há itens demais esperando o dono, e mostra o menu com a fila humana.

## Modelo do módulo

**Enxuto** (`ARQ-11`): um arquivo novo em `internal/pipeline`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/wip_humano.go` (novo) | `FonteDePendencias` (`Pendentes(ctx) (int, []Item, error)`), fonte padrão por arquivo, fonte de PR pelo adaptador, `ChecarWIP` |
| `cmd/forge-sdd/pipeline_wip.go` (novo) | `forge pipeline wip [--json]` (código 3 no limite); `--registrar --aceitar-riscos` grava o modo efetivo no `status.md` |
| `.agents/skills/sdd-operacao/references/orquestrador.md` | "antes de delegar, rode `wip`; no limite, menu com o item mais antigo como recomendado" |
| `.agents/rules/sdd-modos-de-projeto.md` e template | nota do aviso de riscos |

### Regras

- Conta o que espera o dono: task `review_pending` (fora de `no-fim`), PR de spec ou de fix aguardando merge, parada aberta (estado da feat-126-02) e, em `no-fim`, PR final sem merge. Em `no-fim`, PR de task na integração não conta (126 RN-16).
- Valor inteiro positivo ou `desligado`. Valor abaixo do padrão 3 ou `desligado` só vale depois do aviso de riscos aceito, e o modo efetivo vai ao `status.md` em uma linha.
- Lido da branch base; valor na branch da feature não sobrepõe.
- Distinto de `builder.max_parallel_tasks`: um não substitui o outro.
- Fonte com erro (sem `gh`, sem rede) recusa seguir com o motivo; não conta como zero.

## Decisões do projeto aplicadas

- **Gate 1 da 107, decisão 6:** ligado, limite 3, aviso de riscos, campo na Constituição.
- **ADR-0035 D-7:** o que conta no `no-fim`.
- **ADR-0022:** modo lido da branch base.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Campo e leitor | `internal/vcs/modos.go:24,177,208` | lido, sem consumidor | **reusar** | `DUP-06` |
| Aviso de riscos com menu | `modo_humano.go:64` (`ResolveModoDeRevisao`) | padrão do `sem-humano` | **reusar** o formato | `DUP-01` |
| PRs abertos | `internal/vcs`, cache da reconciliação (`status_reconcilia.go`, PR #378) | consulta com prazo e degradação | **reusar** | `DUP-01` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-11`, `SEG-01`, `SEG-02`, `SEG-03`, `FLX-01`, `FLX-05`, `DUP-06`, `TST-02`, `TST-03`.

Rules: `sdd-modos-de-projeto`, `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestWIPHumanoConfiguravelRecusaLimiteInvalido' | grep -F 'TestWIPHumanoConfiguravelRecusaLimiteInvalido'
go test ./internal/pipeline -list 'TestWIPHumanoNoLimiteParaEPergunta' | grep -F 'TestWIPHumanoNoLimiteParaEPergunta'
go test ./internal/pipeline -list 'TestWIPHumanoExigeAvisoDeRiscosAntesDeDesligar' | grep -F 'TestWIPHumanoExigeAvisoDeRiscosAntesDeDesligar'
go test ./internal/pipeline -list 'TestWIPHumanoDistintoDoTetoTecnico' | grep -F 'TestWIPHumanoDistintoDoTetoTecnico'
go test ./internal/pipeline -list 'TestWIPHumanoLidoDaBranchBase' | grep -F 'TestWIPHumanoLidoDaBranchBase'
go test ./internal/pipeline -list 'TestWIPHumanoContaPorFonteDePendencias' | grep -F 'TestWIPHumanoContaPorFonteDePendencias'
go test ./internal/pipeline -list 'TestFonteDePendenciasPadraoPorArquivo' | grep -F 'TestFonteDePendenciasPadraoPorArquivo'
go test ./internal/pipeline -list 'TestWIPHumanoContaSoEsperaDoDono' | grep -F 'TestWIPHumanoContaSoEsperaDoDono'
go test ./internal/pipeline -run 'TestWIPHumano|TestFonteDePendencias' -count=1
go test ./cmd/forge-sdd -run 'TestPipelineWip' -count=1
# negativo: limite inválido é recusado e no limite não abre delegação
go test ./internal/pipeline -run 'TestWIPHumanoConfiguravelRecusaLimiteInvalido|TestWIPHumanoNoLimiteParaEPergunta' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestWIPHumanoConfiguravelRecusaLimiteInvalido` falha se `0`, negativo ou texto livre forem aceitos. `TestWIPHumanoNoLimiteParaEPergunta` falha se, no limite, `ChecarWIP` liberar delegação nova. `TestWIPHumanoExigeAvisoDeRiscosAntesDeDesligar` falha se o `status.md` for gravado sem `--aceitar-riscos`. `TestWIPHumanoContaPorFonteDePendencias` falha se uma fonte com erro for somada como zero.
