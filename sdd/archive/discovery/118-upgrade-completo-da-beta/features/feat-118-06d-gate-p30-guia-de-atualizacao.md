# feat-118-06d: gate P-30, o commit de release exige a seção da versão no guia de atualização

**Iniciativa:** 118-upgrade-completo-da-beta
**Origem:** `fix-118-06` (`fixes/fix-118-06-guia-de-atualizacao-obrigatorio.md`), itens 1 a 3 do Comportamento esperado
**Versão alvo:** 5.3.5-beta
**Status:** spec aprovada (split do fix-118-06, 01/12/2026)
**Tamanho:** S
**Depende de:** nenhuma

## Objetivo

O commit `release: X.Y.Z` passava no `forge gate` sem a seção da versão em `docs/atualizar.md`. O P-30 novo reprova o release sem a seção `## X.Y.Z` (ou `## X.Y.Z-<sufixo>`) com pelo menos um passo. A leitura das seções vive num pacote pequeno de domínio, `internal/guia`, que a feat-118-06e reusa no `forge update`.

## Modelo do módulo

**Enxuto** (`ARQ-11`): pacote novo `internal/guia` (sem I/O além de receber o texto), um check novo em `internal/gate` e a extração da detecção de release que o P-28 já faz. Sem comando, flag ou estado novo.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/guia/guia.go` (novo) | `Secao`, `Secoes(texto)`, `TemPasso(secao)` |
| `internal/guia/guia_test.go` (novo) | `TestGuia_SecoesEPassos` (lê o `docs/atualizar.md` real) |
| `internal/gate/p28_history.go` | `:61-71`: o laço do `git log` com `releaseRe` vira `releaseVersions(dir, mb) ([]string, error)`, usado pelo P-28 sem mudar o comportamento |
| `internal/gate/p30_guia.go` (novo) | `checkP30Guia(dir, base string) CheckResult` |
| `internal/gate/p30_guia_test.go` (novo) | testes dos critérios, com repositório git temporário |
| `internal/gate/gate.go` | `:175`: acrescenta `checkP30Guia(dir, opts.Base)` ao lado do P-28 e do P-29 |
| `sdd/spec/concepts.md` | linha "guia de atualização" apontando para `internal/guia` |

### Contrato

```go
// Secao é um bloco "## <titulo>" do guia, até o próximo "## ".
type Secao struct {
    Titulo string // texto após "## ", sem espaços nas pontas
    Versao string // "5.3.4-beta" quando o título é uma versão X.Y.Z[-sufixo]; vazio nas demais ("Em toda atualização")
    Corpo  string
}

func Secoes(texto string) []Secao
// TemPasso: item de lista ("- ", "* ", "N. ") ou bloco de código cercado por crases no Corpo.
func TemPasso(s Secao) bool
```

### Regra do P-30

1. Lê `releaseVersions(dir, mb)` de `merge-base(base, HEAD)..HEAD`. Sem release: passa, evidência "sem commit de release na branch".
2. `docs/atualizar.md` ausente no merge-base e no HEAD: passa, evidência "projeto sem guia de atualização".
3. Presente no merge-base e ausente no HEAD com release na branch: reprova.
4. Para cada versão `X.Y.Z` de release: precisa existir seção com `Versao` igual a `X.Y.Z` ou começando por `X.Y.Z-`, com `TemPasso`. Faltando ou vazia: reprova, com remediação "escreva `## X.Y.Z-beta` em docs/atualizar.md com os passos".
5. O conteúdo do HEAD é lido por `layout.Git(dir, "show", "HEAD:docs/atualizar.md")` (argv explícito, `SEG-03`).

## Decisões do projeto aplicadas

- **Decisão do dono (fix-118-06, A confirmar 2 e 3):** **reprova** no commit de release e é um **P-30 novo**; o P-28 continua só com o `history.md` (`FLX-07`).
- **A confirmar 6:** a rule `sdd-fluxo-e-portao` não é alterada.
- **feat-106-41c (P-27 a P-29):** mesmo formato (`CheckResult`, `--base`, `branchMergeBase`, `layout.Git`).
- `DUP-01`: uma detecção de release só (`releaseVersions`) para P-28 e P-30; uma leitura de seções só (`internal/guia`) para gate e update.
- `ARQ-01`, `ARQ-02`: `internal/guia` não importa `gate` nem `cmd`; o gate depende do domínio, não o contrário.
- `SEG-03`: git com argv explícito e refs validadas, como no P-28.
- `GOV-01`: sem mudança na Constituição; sem ADR nova.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Detecção do commit de release | `internal/gate/p28_history.go:17` `releaseRe`, laço `:61-71` | `release: X.Y.Z` no intervalo, dentro do P-28 | estender | Extrair `releaseVersions` e usar no P-28 e no P-30 (`DUP-01`) |
| Merge-base e git seguro | `internal/gate/p28_history.go:22` `branchMergeBase`, `layout.Git` | refs validadas, argv explícito | reusar | `SEG-03` |
| Registro dos checks com `--base` | `internal/gate/gate.go:174-176` | P-28 e P-29 juntos | estender | Uma chamada a mais, mesma condição |
| Leitura de seções do guia | `internal/` | não há | criar | `internal/guia/guia.go` |
| Conceito "guia de atualização" | `sdd/spec/concepts.md` | ausente | criar | Linha nova (`DUP-02`) |

## Dependências novas

`Nenhuma` (`SEG-07`): `regexp` e `strings` da stdlib.

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-11`, `COD-01`, `COD-03`, `COD-05`, `DUP-01`, `DUP-02`, `SEG-03`, `SEG-07`, `TST-01`, `TST-02`, `TST-03`, `TST-05`, `FLX-07`, `GOV-01`.

Rules: `sdd-arquitetura`, `sdd-codigo-e-testes`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
T='^(TestP30_ReleaseComSecaoPassa|TestP30_ReleaseComSecaoBetaPassa|TestGuia_SecoesEPassos)$'
[ "$(go test ./internal/gate ./internal/guia -list "$T" | grep -o '^Test' | wc -l)" -eq 3 ]
go test ./internal/gate ./internal/guia -run "$T" -count=1
# negativo: release sem seção ou com seção vazia reprova; sem commit de release não exige seção; guia apagado no release reprova
N='^(TestP30_ReleaseSemSecaoReprova|TestP30_SecaoSemPassoReprova|TestP30_SemCommitDeReleaseNaoExigeSecao|TestP30_GuiaApagadoNoReleaseReprova|TestP30_ProjetoSemGuiaPassa)$'
[ "$(go test ./internal/gate -list "$N" | grep -o '^Test' | wc -l)" -eq 5 ]
go test ./internal/gate -run "$N" -count=1
go test ./internal/gate -run '^TestP28_' -count=1   # o P-28 segue igual depois da extração
grep -q 'internal/guia' sdd/spec/concepts.md
go vet ./... && go test ./... -count=1
```

- `TestP30_ReleaseComSecaoPassa`: branch com `release: 9.9.9` e `## 9.9.9` com um item de lista passa.
- `TestP30_ReleaseComSecaoBetaPassa`: `release: 9.9.9-beta (...)` com `## 9.9.9-beta` e só um bloco de código passa.
- `TestGuia_SecoesEPassos`: lê o `docs/atualizar.md` real, acha `5.3.2-beta` a `5.3.4-beta`, cada uma com passo, e "Em toda atualização" com `Versao` vazia.
- `TestP30_SemCommitDeReleaseNaoExigeSecao`: branch com `feat(x): ...` e guia sem a seção da versão passa.

**Teste negativo obrigatório (`TST-03`):** `TestP30_ReleaseSemSecaoReprova` e `TestP30_SecaoSemPassoReprova` falham se o P-30 passar com a seção ausente ou só com prosa; `TestP30_GuiaApagadoNoReleaseReprova` falha se o release que apaga o guia passar.
