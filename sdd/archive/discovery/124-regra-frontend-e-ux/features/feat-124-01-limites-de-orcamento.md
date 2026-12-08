# feat-124-01 — Limites de orçamento da ADR-0032

**Depende de:** nenhuma (a ADR-0032 já está aceita; as demais tasks da onda dependem desta)
**Tamanho:** `P`. **Status:** `aprovada` (parecer `conforme` no HEAD `73dd2e0`, #311)

## Objetivo
Subir os dois limites que a seção de frontend e UX estouraria: Constituição de 9.216 para **10.240** bytes e conjunto de leitura de `/discovery` de 22 KB para **24 KB** (24.576 bytes). Só os limites mudam.

## Entradas e saídas
- `gate.MaxConstitutionSize` (`internal/gate/gate.go`) passa a `10240`; o `P-24` e o teste do scaffold seguem a constante.
- `maxDiscoveryReadSet` (`internal/scaffold/budget_test.go`) passa a `24 * 1024`.
- Cabeçalho da ADR-0003 ganha a nota de supersessão parcial pela ADR-0032 (só esses dois limites).

## Tasks
- [x] Teste da borda: Constituição com exatamente o limite passa sem aviso; um byte acima aparece como aviso no `P-24`, sem reprovar (arquivo do projeto).
- [x] Mudar as duas constantes.
- [x] Registrar a nota na ADR-0003.

## Modelo do módulo
**Enxuto** (`ARQ-11`): dois limites e uma nota em ADR, sem estado novo.

## Decisões do projeto aplicadas
- **ADR-0032 (aceita):** valores dos dois limites; instruções raiz, `SKILL.md`, adaptadores, subagentes e conjunto do Builder não mudam.
- **ADR-0003:** o orçamento segue verificado pelo `P-24` e pelos testes do scaffold; recebe só a nota.
- `DUP-04`: o limite da Constituição continua com definição única em `gate`.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| limite da Constituição | `internal/gate/gate.go` `MaxConstitutionSize` | 9.216 bytes | **estender** para 10.240 | ADR-0032 |
| limite de leitura de `/discovery` | `internal/scaffold/budget_test.go` `maxDiscoveryReadSet` | 22.528 bytes | **estender** para 24.576 | ADR-0032 |
| testes de orçamento | `internal/scaffold/budget_test.go` e `internal/gate/p24_budget_test.go` | medem pelo valor da constante | **reusar** | acompanham o limite novo |
| nota de supersessão | cabeçalho da ADR-0003 | já há a nota da ADR-0021 | **estender** | mesmo formato |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-fluxo-e-portao.md` | `FLX-05` |
| `sdd-codigo-e-testes.md` | `TST-01` |
| (Constituição) | `DUP-04` |

## Critérios de Aceitação Executáveis
```bash
set -o pipefail

grep -Eq 'MaxConstitutionSize += +10240' internal/gate/gate.go
grep -Eq 'maxDiscoveryReadSet += +24 \* 1024' internal/scaffold/budget_test.go
head -n 8 sdd/spec/adr/adr-0003-skills-por-estacao-e-orcamento.md | grep -F 'ADR-0032' >/dev/null

go test ./internal/scaffold -list '^TestContextBudget_ConjuntoDeLeituraPorComando$' | grep -x TestContextBudget_ConjuntoDeLeituraPorComando >/dev/null
go test ./internal/scaffold -list '^TestContextBudget_ConstitutionDoScaffoldDentroDoLimite$' | grep -x TestContextBudget_ConstitutionDoScaffoldDentroDoLimite >/dev/null
go test ./internal/scaffold -run '^TestContextBudget_' -count=1

# negativo: um byte acima do limite novo aparece como aviso no P-24
go test ./internal/scaffold -list '^TestContextBudget_ConstituicaoAcimaDoLimiteAvisa$' | grep -x TestContextBudget_ConstituicaoAcimaDoLimiteAvisa >/dev/null
go test ./internal/scaffold -run '^TestContextBudget_ConstituicaoAcimaDoLimiteAvisa$' -count=1

# esteira da task
go vet ./...
go test ./internal/gate ./internal/scaffold -count=1
```

## Fora do escopo
Prefixo `UXI` no código, template, rule, golden e `update` (feat-124-02 a feat-124-04).
