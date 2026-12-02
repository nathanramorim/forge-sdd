# feat-109-01: ADR da execução de módulos e linha de base byte a byte

**Iniciativa:** 109-modulos-externos
**Origem:** `plan.md`, tasks 109-12 (ADR antecipada, decisão do dono de 20/11/2026) e 109-01 (baseline)
**Status:** proposta (PR draft de 02/12/2026), aguarda leitura do dono; não enfileirada
**Tamanho:** M
**Depende de:** nenhuma

## Problema

Rodar um binário de terceiros quebra de propósito a lista fixa de comandos externos (`git` e `gh`, `SEG-03`). Isso exige ADR antes do código (`FLX-05`, `GOV-01`). E a regra inegociável da 109 (RN-1: sem módulo, o forge fica byte a byte igual) só se prova se o comportamento de hoje for travado **antes** de qualquer mudança. Esta feature registra a decisão e cria a rede de segurança. Não muda código de produção.

## Regras de negócio

- RN-1 (byte a byte sem módulo) passa a ter teste.
- A ADR cobre: contrato v1, modelo de confiança (pasta do usuário, `sha256`, autorização por versão, modo `sem-humano` não autoriza), ambiente por lista e a quebra da lista fixa `git`/`gh`.
- `modulo` entra na lista de comandos da `ARQ-06` (comando oculto, mas exposto). A edição da Constituição vai neste PR, coberta pela ADR (`GOV-01`).

## Modelo do módulo

**Enxuto** (`ARQ-11`): só ADR, uma linha da Constituição e testes de golden em `cmd/forge-sdd`.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `sdd/spec/adr/adr-NNNN-execucao-de-modulos-externos.md` (novo) | número no merge (próximo livre; 0029 e 0030 não constam na main, conferir reserva) |
| `sdd/memory/constitution.md` | `modulo` na lista da `ARQ-06` (hoje 9.206 de 10.240 bytes, `gate.go:814`) |
| `cmd/forge-sdd/sem_modulo_test.go` (novo) | goldens de `--help`, `doctor --harness --json`, `status --compact`, comando desconhecido e códigos de saída, num projeto de fixture em `t.TempDir()` |
| `cmd/forge-sdd/testdata/sem-modulo/` (novo) | goldens, regenerados só com `-update` |

## Decisões do projeto aplicadas

- **Decisões 1, 2 e 4 do dono (20/11):** pasta do usuário, `forge modulo` oculto, instalar só com `--de` e `--sha256`.
- **Decisão adicional (20/11):** ADR antecipada, em PR próprio, antes da execução.
- **ADR-0032:** teto da Constituição em 10.240 bytes (a conta antiga de 9.216 está obsoleta).
- **ADR-0036:** `gh` por argv e com prazo; a ADR nova cita que o módulo chama o `gh` por conta própria.
- **ADR-0028:** o campo `Módulos permitidos` já chega aos projetos por acréscimo.

## O que já existe

| Procurei | Onde | Achei | Decisão |
|---|---|---|---|
| Campo na Constituição | `sdd/memory/constitution.md:29`, template `internal/scaffold/templates/sdd/memory/constitution.md.tmpl:25` | `Módulos permitidos | nenhum` (106-08, #177; 118-03, #268) | reusar; nada a acrescentar |
| Nota da rule | `.agents/rules/sdd-modos-de-projeto.md:30-33` | texto da 109 já copiado | reusar |
| Golden em `cmd/` | `cmd/forge-sdd/testdata` | não existe | criar |
| Golden de scaffold | `internal/scaffold/testdata/golden`, flag `-update` | padrão do projeto | reusar o padrão |

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

`FLX-05`, `GOV-01`, `SEG-03`, `ARQ-06`, `TST-02`, `TST-03`, `TST-04`, `COD-05`. Rules: `sdd-fluxo-e-portao`, `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./... && go vet ./...
test -n "$(ls sdd/spec/adr/adr-*-execucao-de-modulos-externos.md 2>/dev/null)"
grep -F 'FLX-05' sdd/spec/adr/adr-*-execucao-de-modulos-externos.md
grep -F 'SEG-03' sdd/spec/adr/adr-*-execucao-de-modulos-externos.md
grep -F '`modulo`' sdd/memory/constitution.md
test "$(wc -c < sdd/memory/constitution.md)" -le 10240
go test ./internal/gate/... -run 'TestCheckP24_RepositorioDoForgeSddPassaNoProprioPortao' -count=1
go test ./cmd/forge-sdd -list 'TestSemModuloHelpIdentico' | grep -F 'TestSemModuloHelpIdentico'
go test ./cmd/forge-sdd -list 'TestSemModuloDoctorIdentico' | grep -F 'TestSemModuloDoctorIdentico'
go test ./cmd/forge-sdd -list 'TestSemModuloStatusIdentico' | grep -F 'TestSemModuloStatusIdentico'
go test ./cmd/forge-sdd -list 'TestSemModuloComandoDesconhecidoIdentico' | grep -F 'TestSemModuloComandoDesconhecidoIdentico'
go test ./cmd/forge-sdd -list 'TestSemModuloCodigosDeSaidaIdenticos' | grep -F 'TestSemModuloCodigosDeSaidaIdenticos'
go test ./cmd/forge-sdd -run 'TestSemModulo' -count=1
# só teste e documentação: nenhum .go de produção muda
test -z "$(git diff --name-only origin/main -- '*.go' | grep -v '_test\.go$' || true)"
# negativo: um golden alterado faz o teste reprovar, e o teste existe de fato
go test ./cmd/forge-sdd -list 'TestGoldenDivergenteReprova' | grep -F 'TestGoldenDivergenteReprova'
go test ./cmd/forge-sdd -run 'TestGoldenDivergenteReprova' -count=1
```

**Teste negativo (`TST-03`):** `TestGoldenDivergenteReprova` troca um byte de um golden em cópia temporária e falha se a comparação aceitar.
