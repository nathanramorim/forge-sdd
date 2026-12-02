# feat-126-10: o PR final chega revisado e pronto para o dono

**Iniciativa:** 126-sessoes-sob-demanda-e-orquestrador
**Origem:** 126 ADR-0035 D-4; antiga feat-126-16
**Status:** proposta (aguarda leitura do dono; não enfileirada)
**Tamanho:** M
**Depende de:** feat-126-09

## Objetivo

A feat-126-08 abre o PR final em draft. Falta o que dá confiança ao dono para mesclar de uma vez: a revisão do HEAD final, o resumo por task com parecer e commit, a regra de que commit novo invalida o parecer e o fecho depois do merge. Esta feature completa o fim da esteira.

## Modelo do módulo

**Enxuto** (`ARQ-11`): estende `integracao.go` e o condutor.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/pipeline/integracao.go` | corpo do PR final: lista por task (parecer, `head_sha`, PR da task); limite de 7 tasks por onda |
| `internal/pipeline/condutor.go` | revisão do HEAD final; sai do draft só com `conforme` desse HEAD e checagem local verde; CI verde avisa o dono; violação ou CI vermelho viram fix |
| `internal/pipeline` (reconciliação) | depois do merge do dono: `forge queue merged`, `archive --reconciliar` e encerramento |
| `sdd-governanca/references/pr-review.md` | revisão do HEAD final |

## Decisões do projeto aplicadas

- **ADR-0035 D-4:** nenhum agente nem comando mescla o PR final.
- **ADR-0023:** parecer preso ao `head_sha`; commit novo invalida.
- **119:** reconciliação e arquivamento depois do merge.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Barreira de pronto | feat-106-21 (`gh pr ready` só com parecer do HEAD) | pronto | **reusar** | `DUP-01` |
| Reconciliação | `status_reconcilia.go` (PR #378), `forge queue reconcile` | pronto | **reusar** | `DUP-01` |
| Corpo de PR | `pr.go` | corpo por feature | **estender** | `DUP-01` |

## Dependências novas

`Nenhuma` (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-03`, `FLX-06`, `SEG-05`, `SEG-08`, `DUP-01`, `TST-02`, `TST-03`.

Rules: `sdd-fluxo-e-portao`, `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/pipeline -list 'TestPRFinalExigeRevisaoDoHEAD' | grep -F 'TestPRFinalExigeRevisaoDoHEAD'
go test ./internal/pipeline -list 'TestEsteiraFluidaDuasOndasAtePRFinal' | grep -F 'TestEsteiraFluidaDuasOndasAtePRFinal'
go test ./internal/pipeline -run 'TestPRFinal|TestEsteiraFluida' -count=1
# negativo: PR final com parecer antigo ou violação não sai do draft
go test ./internal/pipeline -run 'TestPRFinalExigeRevisaoDoHEAD' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestPRFinalExigeRevisaoDoHEAD` falha se o PR final sair do draft com parecer antigo, com `violacao` ou sem parecer do HEAD final, ou se o condutor chamar mescla nele.
