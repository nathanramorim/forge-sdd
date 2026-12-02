# feat-126-09: a esteira para e chama o dono só quando precisa

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 126 RN-18, RN-19, ADR-0035 D-6 e D-9; antiga feat-126-15
**Status:** proposta (aguarda leitura do dono; não enfileirada)
**Tamanho:** M
**Depende de:** feat-126-08

## Objetivo

Uma esteira que não para entrega erro em cadeia. Esta feature define as três paradas (teto, escopo, informação), separa retrabalho de fix e faz o fix segurar só a task afetada e as dependentes. O dono recebe um menu com motivo e opções, pelo orquestrador e por notificação.

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende o condutor e os contratos do `harness`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/condutor.go` | `parada(motivo)` sobreposta: `tentativas`, `escopo`, `informacao` |
| `internal/pipeline/ampliacao.go` (novo) | detecção pelo Go: task fora do `plan.md`, manifesto de dependência alterado sem constar em `Dependências novas`, spec, Constituição ou ADR no diff sem previsão |
| `internal/harness` | resultado do build e parecer ganham `ampliacao` (tipo, evidência) e `precisa_do_dono`; campo desconhecido recusado |
| `internal/notify` | aviso ao dono com o motivo, saneado |
| `sdd-operacao/references/orquestrador.md`, `sdd-build/references/worker-job.md` | menu de parada; texto único de retrabalho e fix |

### Regras

- **Teto:** 3 passadas sem `conforme` (`max_rework_attempts`), contando job falho e checagem local vermelha.
- **Retrabalho:** correção no PR da task ainda não integrada, para cumprir o critério aprovado, dentro do teto; segue sem aprovação.
- **Fix:** qualquer correção de task integrada, ou que amplie o escopo; pede o merge do dono e segura só a task afetada e as dependentes.
- **Informação:** `precisa_do_dono`, Reviewer em `duvida`, conflito de merge, permissão negada (não contornada).
- Limite de uso do provedor não chama o dono: o job espera e volta.

## Decisões do projeto aplicadas

- **ADR-0035 D-6 e D-9.**
- **ADR-0004:** o Go para; o modelo só declara `ampliacao`.
- **`FLX-08`:** declaração do agente é dado; o Go confere.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Escalada no teto | `review.go:63`, `sinais.go` | escala por job | **reusar** | `DUP-06` |
| Split fora do plano | `split.go` (`ErrSplitForaDoPlano`) | erro pronto | **reusar** | `DUP-01` |
| Limite de uso | `usagelimit.go` | espera e volta | **reusar** | `DUP-01` |
| Notificação | `internal/notify` | toast, inbox, saneamento | **reusar** | `SEG-08` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-01`, `FLX-08`, `SEG-01`, `SEG-06`, `SEG-08`, `DUP-01`, `DUP-06`, `TST-02`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-seguranca`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestEsteiraParaEmTetoEscopoEInformacao' | grep -F 'TestEsteiraParaEmTetoEscopoEInformacao'
go test ./internal/pipeline -list 'TestAmpliacaoDeEscopoVoltaAAprovacao' | grep -F 'TestAmpliacaoDeEscopoVoltaAAprovacao'
go test ./internal/pipeline -list 'TestFixEsperaMergeSemPararIndependentes' | grep -F 'TestFixEsperaMergeSemPararIndependentes'
go test ./internal/pipeline -run 'TestEsteiraPara|TestAmpliacao|TestFixEspera' -count=1
go test ./internal/harness -count=1
# negativo: quarta passada não roda e ampliação para
go test ./internal/pipeline -run 'TestEsteiraParaEmTetoEscopoEInformacao|TestAmpliacaoDeEscopoVoltaAAprovacao' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestEsteiraParaEmTetoEscopoEInformacao` falha se a quarta passada rodar, ou se `precisa_do_dono` não virar parada. `TestAmpliacaoDeEscopoVoltaAAprovacao` falha se cada tipo de ampliação (task fora do plano, dependência nova, critério alterado, ADR não prevista) seguir sem parar. `TestFixEsperaMergeSemPararIndependentes` falha se uma task independente parar, ou se a dependente do fix seguir antes do merge.
