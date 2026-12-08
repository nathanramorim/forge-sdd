# feat-124-04 — O `update` acrescenta a seção nos projetos existentes

**Depende de:** feat-124-03
**Tamanho:** `M`. **Status:** `implementada` (aguarda Governança)

## Objetivo
Quem já usa o forge recebe a seção de frontend e UX por acréscimo, sem perder nem alterar nada da própria Constituição, e a vê antes no `--dry-run`.

## Entradas e saídas
- Mesmo ponto do passo da ADR-0028: depois de `Run`, quando o `update` recebe versão nova (`--upgrade`, `--version` ou escolha interativa).
- Acrescenta só se o marcador `### Frontend e UX` não existir: no fim da subseção `### Código e Testes`; sem ela, no fim de `## IDs Canônicos`. Gravação atômica (`writeFileSafe`).
- Sem seção cujo título comece por `## IDs Canônicos`: não grava e avisa em stderr, dizendo que o `P-23` reprova (inclusive na abertura de PR pelo `forge`) até a seção ser colada à mão.
- Segunda execução não grava. Arquivo com CRLF recebe a seção sem duplicar.
- `--dry-run` mostra o acréscimo pela mesma decisão, sem gravar.
- O texto da seção vem do template embutido, sem cópia no código.

## Tasks
- [x] Testes em `internal/scaffold`: acréscimo, segunda execução sem gravar, CRLF e ausência de `## IDs Canônicos` (com o aviso citando o `P-23`).
- [x] Teste em `cmd/forge-sdd`: `--dry-run` mostra a seção e não grava.
- [x] Passo de acréscimo no `internal/scaffold`, chamado pelo `update` e pelo plano do `--dry-run`.
- [x] No fim, rodar o bloco inteiro de `../criteria.md`.

## Atenção
Um `forge update --upgrade` neste repositório passaria a acrescentar a seção; se acontecer, descartar a mudança na Constituição (decisão G6) e o arquivo `.agents/rules/sdd-frontend-e-ux.md`, que sem os IDs reprova o `P-23`.

## Modelo do módulo
**Enxuto** (`ARQ-11`): um passo de acréscimo que reusa o padrão da ADR-0028, sem estado novo.

## Decisões do projeto aplicadas
- **ADR-0031 (aceita):** onde e quando acrescentar, e o que fazer sem `## IDs Canônicos`.
- **ADR-0028:** nunca reescrever, idempotente, `writeFileSafe`.
- `SEG-02`, `ARQ-05`, `ARQ-01`, `DUP-06`.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| acréscimo na Constituição | `scaffold.AcrescentaCamposDeModo` e `PlanoCamposDeModo` | acrescenta linhas que faltam, idempotente, mesma decisão no `--dry-run` | **estender** o padrão para a seção | mesma garantia, alvo diferente |
| plano do `--dry-run` | `cmd/forge-sdd/update_plan.go` `printPlanoCompleto` | lista "Serão acrescentados na Constituição" | **estender** | a seção aparece na mesma lista |
| gravação segura | `writeFileSafe` no `internal/scaffold` | atômica e confinada ao alvo | **reusar** | sem gravação nova |
| texto dos IDs | `constitution.md.tmpl` (feat-124-03) | seção no template embutido | **reusar** | fonte única |

## Dependências novas
Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis
| Rule | IDs |
|---|---|
| `sdd-arquitetura.md` | `ARQ-01`, `ARQ-05` |
| `sdd-seguranca.md` | `SEG-02` |
| `sdd-reuso-e-duplicacao.md` | `DUP-06` |
| `sdd-codigo-e-testes.md` | `TST-03`, `TST-04` |

## Critérios de Aceitação Executáveis
```bash
set -o pipefail

go test ./internal/scaffold -list '^TestAcrescentaSecaoUX$' | grep -x TestAcrescentaSecaoUX >/dev/null
go test ./internal/scaffold -run '^TestAcrescentaSecaoUX$' -count=1
go test ./internal/scaffold -list '^TestAcrescentaSecaoUXSegundaExecucaoNaoGrava$' | grep -x TestAcrescentaSecaoUXSegundaExecucaoNaoGrava >/dev/null
go test ./internal/scaffold -run '^TestAcrescentaSecaoUXSegundaExecucaoNaoGrava$' -count=1
go test ./internal/scaffold -list '^TestAcrescentaSecaoUXCRLF$' | grep -x TestAcrescentaSecaoUXCRLF >/dev/null
go test ./internal/scaffold -run '^TestAcrescentaSecaoUXCRLF$' -count=1
go test ./cmd/forge-sdd -list '^TestUpdateDryRunSecaoUX$' | grep -x TestUpdateDryRunSecaoUX >/dev/null
go test ./cmd/forge-sdd -run '^TestUpdateDryRunSecaoUX$' -count=1

# negativo: Constituição sem "## IDs Canônicos" não é gravada e o update avisa
go test ./internal/scaffold -list '^TestAcrescentaSecaoUXSemIDsCanonicos$' | grep -x TestAcrescentaSecaoUXSemIDsCanonicos >/dev/null
go test ./internal/scaffold -run '^TestAcrescentaSecaoUXSemIDsCanonicos$' -count=1

go vet ./...
go test ./... -count=1
```

## Fora do escopo
Checagem automática de UX no `forge gate`; adoção dos IDs na Constituição deste repositório; linha 6.0; release.
