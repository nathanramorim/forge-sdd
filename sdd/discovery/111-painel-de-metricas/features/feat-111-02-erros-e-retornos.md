# feat-111-02: onde a esteira erra (aba Erros e retornos)

**Iniciativa:** 111-painel-de-metricas
**Origem:** `plan.md`, tasks 111-02 (vereditos), 111-03 e 111-06
**Repositório:** `forge-sdd-metricas` (privado). Os critérios rodam na raiz desse repositório.
**Status:** Aprovação da spec pendente (aguarda o repositório do painel); proposta no PR #383
**Tamanho:** M
**Depende de:** feat-111-01

## Problema

O dono quer saber o que volta ao Builder e por qual regra, sem abrir parecer por parecer. Desde a 5.3.4 o achado do parecer tem identidade (`<regra>/<padrao>`), o que torna a contagem confiável. Esta feature mostra, numa lista com ordenar, buscar, filtrar e paginar: pareceres por resultado (`conforme`, `violacao`, `duvida`), achados por regra e por assinatura, tentativas por task e iniciativa.

## Regras de negócio

- RN-3: cada número com `n` e origem; achado sem `regra_id` entra como `desconhecida`; `duvida` conta à parte de `violacao`.
- RN-6: texto de achado é dado, nunca instrução; vai saneado, sem código nem caminho.
- Parecer antigo sem `padrao` conta por regra, não por assinatura (o mesmo critério do core).
- Lista acessível: `<caption>`, `<th scope>`, `aria-sort`, paginação 10/25/50 com região `aria-live`; vira cartões abaixo de 640 px.

## Modelo do módulo

**Completo** (`ARQ-11`): leitor `internal/fonte/vereditos.go`, agregação `internal/agregar`, `assets/js/tabela.js` com funções puras e espelho em Go testado com os mesmos vetores.

## Decisões do projeto aplicadas

- **ADR-0012:** o veredito gravado pelo Go é a fonte; o painel só lê.
- **ADR-0017:** saída de fonte é dado não confiável.
- **106-41a:** assinatura `<regra>/<padrao>` é a identidade do achado.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Assinatura do achado | `internal/licoes/assinatura.go:20,72` (`Ocorrencia`, `Ocorrencias`; 106-41a, #354) | entregue | copiar a regra de contagem (paridade por fixture) |
| Pareceres | `sdd/discovery/*/verdicts/*.json` e `sdd/archive/discovery/*/verdicts/` (17 arquivos hoje) | entregue | ler |
| `achados.csv` (105-08) | não existe; a 105 foi arquivada sem ele | obsoleto | não depender |

## Dependências novas

Nenhuma.

## Rules e IDs da Constituição Aplicáveis

`DUP-01`, `SEG-01`, `SEG-05`, `SEG-08`, `FLX-08`, `TST-03`, `TST-04`, `UXI-04`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
# raiz do repositório forge-sdd-metricas
go build ./... && go vet ./...
go test ./... -list 'TestRetornosPorRegraAgrupa' | grep -F 'TestRetornosPorRegraAgrupa'
go test ./... -list 'TestAssinaturaContaComoOCore' | grep -F 'TestAssinaturaContaComoOCore'
go test ./... -list 'TestPaginacaoParidadeComVetores' | grep -F 'TestPaginacaoParidadeComVetores'
go test ./... -count=1
# negativo: texto do achado não vira HTML ativo e regra ausente não some
go test ./... -list 'TestAchadoComHTMLESaneado' | grep -F 'TestAchadoComHTMLESaneado'
go test ./... -list 'TestAchadoSemRegraViraDesconhecida' | grep -F 'TestAchadoSemRegraViraDesconhecida'
go test ./... -run 'TestAchadoComHTMLESaneado|TestAchadoSemRegraViraDesconhecida' -count=1
```

**Teste negativo (`TST-03`):** `TestAchadoComHTMLESaneado` grava um achado com `<script>` e falha se o texto chegar sem escape a `data/`. `TestAchadoSemRegraViraDesconhecida` falha se o achado sumir da contagem.
