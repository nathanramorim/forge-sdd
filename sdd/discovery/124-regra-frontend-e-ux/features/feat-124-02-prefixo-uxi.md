# feat-124-02 — Prefixo `UXI` reconhecido pelo forge

**Depende de:** feat-124-01 (mesmo arquivo, `internal/gate/gate.go`)
**Tamanho:** `P`. **Status:** `aprovada` (parecer `conforme` no HEAD `3061ddb`, #312)

## Objetivo
`forge context`, `forge rules`, `forge brief`, `forge lessons add` e o `P-23` tratam os quatro IDs `UXI` (texto em `../criteria.md`) como os demais. A lista de prefixos passa a ter definição única no pacote `gate`.

## Entradas e saídas
- Uma única lista de prefixos em `internal/gate`, usada por `ruleIDRegex` (`gate.go`) e `constitutionIDLine` (`context.go`).
- ID `UXI` sem definição na Constituição é recusado pelo `forge context`, como qualquer outro.

## Tasks
- [x] Testes `TestPrefixoUXINoContexto`, `TestPrefixoUXIDesconhecidoRecusado` e `TestCheckP23CopiaLiteralUXI` em `internal/gate/`.
- [x] Testes `TestRulesCmdListaUXI` e `TestAppendRuleLessonUXI` em `cmd/forge-sdd/`.
- [x] Definir a lista de prefixos uma vez e montar as duas expressões a partir dela.

## Atenção
A Constituição deste repositório não adota os IDs novos (decisão G6): os testes usam Constituição de fixture em `t.TempDir()`, e nenhuma spec daqui escreve ID `UXI` numerado.

## Modelo do módulo
**Enxuto** (`ARQ-11`): uma lista de prefixos no `internal/gate`, sem estado novo.

## Decisões do projeto aplicadas
- **ADR-0031 (aceita):** prefixo `UXI` com definição única no pacote `gate`.
- `DUP-06` e `DUP-04`: um só ponto declara os prefixos.
- `ARQ-01`: a regra fica em `internal/`; `cmd/` só é testado.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| listas fixas de prefixos | `internal/gate/gate.go` (`ruleIDRegex`) e `internal/gate/context.go` (`constitutionIDLine`) | as duas únicas no código Go de produção, sem `UXI` | **estender** com definição única | `context`, `rules`, `brief`, `P-23` e `dispatch` dependem delas |
| leitura genérica de IDs | `internal/gate/brief.go`, `cmd/forge-sdd/lessons.go`, `scripts/licoes.py`, `scripts/validar_entrega.py` | casam qualquer prefixo de três letras | **reusar** | `UXI` entra sem mudar esses pontos |
| IDs do repositório | `internal/gate/p24_budget_test.go` | 46 IDs, sem `UXI` | **reusar** | adoção aqui fora do escopo |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-arquitetura.md` | `ARQ-01` |
| `sdd-reuso-e-duplicacao.md` | `DUP-04`, `DUP-06` |
| `sdd-codigo-e-testes.md` | `TST-03`, `TST-04` |

## Critérios de Aceitação Executáveis
```bash
set -o pipefail

# a lista de prefixos aparece uma única vez no código de produção
test "$(grep -rhoE 'ARQ\|SEG\|DUP\|COD\|TST\|FLX\|GOV\|UXI' --include='*.go' --exclude='*_test.go' internal cmd | wc -l)" -eq 1

go test ./internal/gate -list '^TestPrefixoUXINoContexto$' | grep -x TestPrefixoUXINoContexto >/dev/null
go test ./internal/gate -run '^TestPrefixoUXINoContexto$' -count=1
go test ./internal/gate -list '^TestCheckP23CopiaLiteralUXI$' | grep -x TestCheckP23CopiaLiteralUXI >/dev/null
go test ./internal/gate -run '^TestCheckP23CopiaLiteralUXI$' -count=1
go test ./cmd/forge-sdd -list '^TestRulesCmdListaUXI$' | grep -x TestRulesCmdListaUXI >/dev/null
go test ./cmd/forge-sdd -run '^TestRulesCmdListaUXI$' -count=1
go test ./cmd/forge-sdd -list '^TestAppendRuleLessonUXI$' | grep -x TestAppendRuleLessonUXI >/dev/null
go test ./cmd/forge-sdd -run '^TestAppendRuleLessonUXI$' -count=1

# negativo: ID UXI inexistente é recusado
go test ./internal/gate -list '^TestPrefixoUXIDesconhecidoRecusado$' | grep -x TestPrefixoUXIDesconhecidoRecusado >/dev/null
go test ./internal/gate -run '^TestPrefixoUXIDesconhecidoRecusado$' -count=1

# esteira da task
go vet ./...
go test ./internal/gate ./cmd/forge-sdd -count=1
```

## Fora do escopo
Template, rule e golden (feat-124-03); acréscimo no `update` (feat-124-04); Constituição deste repositório.
