# feat-111-03: quanto se gastou (aba Tokens)

**Iniciativa:** 111-painel-de-metricas
**Origem:** `plan.md`, task 111-10 (sem a parte "estimado x real", que espera a 110)
**Repositório:** `forge-sdd-metricas` (privado). Os critérios rodam na raiz desse repositório.
**Status:** Aprovação da spec pendente (aguarda o repositório do painel); proposta no PR #383
**Tamanho:** M
**Depende de:** feat-111-01

## Problema

Em 20/11 havia 97 sessões e só 9 com tokens: a aba não rendia. Hoje há 244 sessões, 131 com tokens e 90 com modelo. Já dá para mostrar o gasto por papel, modelo e iniciativa com faixa e `n` honestos. Esta feature lê `sdd/.metrics/session-*.json` e mostra mediana, faixa e `n`, nunca só a média.

## Regras de negócio

- RN-3: rótulo `real`, `estimado` ou `desconhecido` por número; com ou sem cache sempre explícito.
- Papel normalizado como no core (builder, reviewer, discovery).
- Faixas de amostra da 110: `n < 5` "sem estimativa", `n < 15` "amostra pequena" (reusa a regra, não recalcula previsão).
- Campo `tool` e evento `sessao.registrada` são da 110 (K-01, K-02); sem eles, a coluna "ferramenta" mostra "sem registro".

## Modelo do módulo

**Enxuto** (`ARQ-11`): um leitor (`internal/fonte/sessoes.go`) e uma agregação; reusa a tabela da feat-111-02.

## Decisões do projeto aplicadas

- **Fronteira com a 110:** a 111 mostra o que custou; a 110 estima o que vai custar.
- **ADR-0009:** semântica de tokens por janela.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Esquema da sessão | `internal/monitor/session_record.go` (`forge-sdd/metrics/1.0`) | entregue | ler com adaptador versionado |
| Bloco `spec` da Discovery | `internal/monitor/spec_metrics.go` (#131) | entregue (era "só especificado" em 20/11) | ler |
| Papel normalizado | `internal/monitor/tokens.go` (`NormalizeRole`) | entregue | copiar a regra e travar por paridade |

## Dependências novas

Nenhuma.

## Rules e IDs da Constituição Aplicáveis

`DUP-01`, `SEG-01`, `SEG-05`, `TST-03`, `TST-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# raiz do repositório forge-sdd-metricas
go build ./... && go vet ./...
go test ./... -list 'TestTokensMedianaFaixaEN' | grep -F 'TestTokensMedianaFaixaEN'
go test ./... -list 'TestPapelNormalizadoComoOCore' | grep -F 'TestPapelNormalizadoComoOCore'
go test ./... -count=1
# negativo: sessão sem token não vira zero e amostra pequena não mostra média solta
go test ./... -list 'TestSessaoSemTokenNaoContaComoZero' | grep -F 'TestSessaoSemTokenNaoContaComoZero'
go test ./... -list 'TestAmostraPequenaRotulada' | grep -F 'TestAmostraPequenaRotulada'
go test ./... -run 'TestSessaoSemTokenNaoContaComoZero|TestAmostraPequenaRotulada' -count=1
```

**Teste negativo (`TST-03`):** `TestSessaoSemTokenNaoContaComoZero` falha se uma sessão com `tokens_input` ausente baixar a mediana. `TestAmostraPequenaRotulada` falha se um grupo com `n = 3` sair sem o rótulo.
