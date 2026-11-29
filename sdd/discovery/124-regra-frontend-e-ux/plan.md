# Plano: 124 Regra de frontend e UX no template

Revisto depois do parecer do PR #304 e aprovado pelo dono no Gate 1 em 29/11/2026. Quebra de baixo para cima; máximo de 7 tasks por onda.

## Onda 1 (4 tasks, em sequência)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| feat-124-01 | limites da ADR-0032 (Constituição 10240, leitura de `/discovery` 24 KB) e nota de supersessão parcial no cabeçalho da ADR-0003 | `internal/gate/gate.go`, `internal/scaffold/budget_test.go`, `sdd/spec/adr/adr-0003-skills-por-estacao-e-orcamento.md` | ADR-0032 aceita | `DUP-04`, `FLX-05`, `TST-01`; rules `sdd-fluxo-e-portao`, `sdd-codigo-e-testes` |
| feat-124-02 | prefixo `UXI` reconhecido: lista única usada por `ruleIDRegex` e `constitutionIDLine`, com testes de `context`, `P-23`, `rules` e `lessons` | `internal/gate/gate.go`, `internal/gate/context.go`, testes em `internal/gate/` e `cmd/forge-sdd/` | feat-124-01 (mesmo arquivo) | `ARQ-01`, `DUP-04`, `DUP-06`, `TST-03`, `TST-04`; rules `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes` |
| feat-124-03 | seção `UXI` na Constituição do template, rule `sdd-frontend-e-ux.md`, linha no README das rules, golden | `internal/scaffold/templates/`, `internal/scaffold/testdata/golden/` | feat-124-01 e feat-124-02 | `ARQ-03`, `GOV-04`, `DUP-06`, `TST-02`; rules `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes` |
| feat-124-04 | `update` acrescenta a seção nos projetos existentes (mesmo ponto do passo da ADR-0028) e a mostra no `--dry-run`, com testes | `internal/scaffold/`, `cmd/forge-sdd/main.go`, `cmd/forge-sdd/update_plan.go` e testes em `cmd/forge-sdd/` | feat-124-03 | `ARQ-01`, `ARQ-05`, `SEG-02`, `DUP-06`, `TST-03`, `TST-04`; rules `sdd-arquitetura`, `sdd-seguranca`, `sdd-codigo-e-testes` |

Sem paralelismo: cada task depende da anterior ou toca o mesmo arquivo, e cada uma deixa a suíte verde.

## Atenção nas specs de feature
Enquanto a Constituição deste repositório não tiver os IDs novos, a spec de feature fala em "os quatro IDs `UXI`" e aponta para o `criteria.md`, sem escrever o ID numerado: depois da feat-124-02 o `forge context` e o gate pré-build do `dispatch` recusam ID sem definição, e o `scripts/validar_entrega.py` já os acusa na seção de Rules e IDs. Vale a decisão G6 do `discovery.md`.

## Fatias e validação
- **feat-124-01:** `go test ./internal/gate ./internal/scaffold`; só os limites mudam.
- **feat-124-02:** testes `TestPrefixoUXINoContexto`, `TestPrefixoUXIDesconhecidoRecusado`, `TestCheckP23CopiaLiteralUXI`, `TestRulesCmdListaUXI` e `TestAppendRuleLessonUXI`.
- **feat-124-03:** `go test ./internal/scaffold/...` e os `grep` do `criteria.md`; um `forge init` novo já sai completo. Depois de `go test ./internal/scaffold -run Golden -update`, apagar `internal/scaffold/testdata/golden/.gitattributes`: o `-update` o cria e o `TestGoldenInit` reprova na contagem.
- **feat-124-04:** testes de acréscimo, segunda execução sem gravar, arquivo com CRLF, ausência de `## IDs Canônicos` (com o aviso citando o `P-23`) e `--dry-run` sem escrita; no fim, o bloco inteiro do `criteria.md`.
- **Release:** só depois das quatro tasks. Sem a feat-124-04, um projeto existente receberia a rule citando IDs que não tem.
- **Reversão:** `git revert` do PR da task, na ordem inversa. Quem já recebeu a seção no `update` continua com ela.

## Fora do plano
- Réplica na linha 6.0, depois do merge na `main`.
- Adoção das regras `UXI` no próprio repositório do forge.
