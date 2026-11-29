# Plano: 124 Regra de frontend e UX no template

Aprovado pelo dono em 2026-11-29. Quebra de baixo para cima; máximo de 7 tasks por onda.

## Onda 1 (2 tasks, em sequência)
| Task | O que entrega | Arquivos | Depende de | Rules e IDs |
|---|---|---|---|---|
| feat-124-01 | seção `UX` na Constituição do template, rule `sdd-frontend-e-ux.md`, linha no README das rules, golden | `internal/scaffold/templates/`, `internal/scaffold/testdata/golden/` | nenhuma | `ARQ-03`, `GOV-04`, `DUP-06`, `TST-02`; rules `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-codigo-e-testes` |
| feat-124-02 | `update` acrescenta a seção nos projetos existentes (mesmo ponto do passo da ADR-0028) e a mostra no `--dry-run`, com testes | `internal/scaffold/`, `cmd/forge-sdd/main.go`, `cmd/forge-sdd/update_plan.go` | feat-124-01 | `ARQ-01`, `ARQ-05`, `SEG-02`, `DUP-06`, `TST-03`, `TST-04`; rules `sdd-arquitetura`, `sdd-seguranca`, `sdd-codigo-e-testes` |

Sem paralelismo: a segunda task lê o texto da seção criado pela primeira (`DUP-06`).

## Fatias e validação
- **feat-124-01:** `go test ./internal/scaffold/...` e os `grep` do `criteria.md`; um `forge init` novo já sai completo.
- **feat-124-02:** testes de acréscimo, segunda execução sem gravar, arquivo com CRLF, ausência de `## IDs Canônicos` e `--dry-run` sem escrita.
- **Release:** só depois das duas tasks. Com apenas a primeira, um projeto existente receberia a rule citando IDs que não tem.
- **Reversão:** `git revert` do PR da task. Quem já recebeu a seção no `update` continua com ela.

## Fora do plano
- Réplica na linha 6.0, depois do merge na `main`.
- Adoção das regras `UX` no próprio repositório do forge.
