# feat-130-04: detectar a organização do projeto (internal/workspace)

**Iniciativa:** 130-instalacao-guiada-e-referencias
**Origem:** 130 RN-5, D4 (`plan.md`, onda 2)
**Status:** aprovada em 06/12/2026 (spec mesclada em 390ce24)
**Tamanho:** M
**Depende de:** nenhuma

## Objetivo

O forge não sabe se a pasta é um projeto, um monorepo ou vários repositórios. Esta feature cria `internal/workspace` com `Detectar(pasta)`: devolve a organização (um projeto; monorepo = subpastas com manifesto e sem `.git` próprio; vários repositórios = subpastas com `.git` próprio), a lista de projetos e a linguagem detectada de cada um. Só dentro da pasta, até 2 níveis, ignorando `node_modules`, `vendor`, `.git` e pastas ocultas; a detecção é sugestão, nunca imposição (RN-5). O pacote também passa a ser a casa única da lista de manifestos e dos subprojetos, hoje espalhados.

## Modelo do módulo

**Enxuto** (`ARQ-11`): `internal/workspace` é pacote folha (sem import interno); `pipeline → workspace` e `scaffold → workspace`, sem ciclo (`ARQ-02`). Conceito novo sem casa (`DUP-01`).

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/workspace/workspace.go` e testes (novos) | `Detectar`, `Organizacao`, `Projeto{Pasta, Linguagem}`, `Manifestos()` (com correspondência por extensão: `*.csproj`, `*.sln`), `Subprojetos(pasta)` |
| `internal/pipeline/ampliacao.go` | `manifestosDeDependencia` e o teste de `.csproj` passam a usar `workspace.Manifestos()` (comportamento igual) |
| `internal/scaffold/instalar_skill.go` | `ListarDestinosInstalacao` usa `workspace.Subprojetos` (comportamento igual) |
| `sdd/spec/concepts.md`, `sdd/spec/modules.md` | linha de "organização do projeto" → `internal/workspace` |
| `sdd/discovery/130-instalacao-guiada-e-referencias/adr-rascunho-organizacao-e-referencias.md` | parte de organização revisada (número na Aprovação da spec) |

## Decisões do projeto aplicadas

- **ADR-0025:** leitura só dentro do projeto aberto; recusa link simbólico que sai da pasta (`SEG-01`).
- **ADR-0040 (rascunho nesta pasta):** organização do projeto como conceito próprio.
- **Exceção de fatia vertical:** feature de domínio sem tela; o comportamento observável é a detecção pelos testes e a ampliação de stack que passa a reconhecer `*.sln`. A pergunta ao usuário vem na 130-05 (`plan.md`).

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Detectar organização | busca por `monorepo`/`multirepo` em `internal/` e `cmd/` | não achei | **criar** | `internal/workspace` |
| Manifestos de dependência | `internal/pipeline/ampliacao.go:35` e `:60` | mapa não exportado mais `.csproj` por extensão | **estender** | vira `workspace.Manifestos()` (`DUP-01`) |
| Destinos de subprojeto | `internal/scaffold/instalar_skill.go:45` (`ListarDestinosInstalacao`) | filhos diretos com `sdd/.sddrc` | **estender** | passa por `workspace.Subprojetos` |

## Dependências novas

`Nenhuma` (`SEG-07`): só stdlib (`io/fs`, `path/filepath`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-02`, `ARQ-11`, `DUP-01`, `SEG-01`, `FLX-05`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go test ./internal/workspace -run '^(TestDetectaUmProjeto|TestDetectaMonorepo|TestDetectaVariosRepositorios|TestDetectaDotnetPorCsproj|TestIgnoraNodeModulesEOcultas|TestNaoSaiDaPasta|TestLimiteDeDoisNiveis)$' -count=1
go test ./internal/pipeline -run '^TestAmpliacaoReconheceManifestoPorExtensao$' -count=1
grep -q 'internal/workspace' sdd/spec/concepts.md
grep -q 'internal/workspace' sdd/spec/modules.md
# workspace é pacote folha
test -z "$(go list -f '{{join .Imports "\n"}}' ./internal/workspace | grep 'forge-sdd/cli/internal')"
# negativo: a detecção nunca impõe a organização
go test ./internal/workspace -list '^TestDeteccaoNuncaImpoe$' | grep -x TestDeteccaoNuncaImpoe >/dev/null
go test ./internal/workspace -run '^TestDeteccaoNuncaImpoe$' -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestNaoSaiDaPasta` falha se um link simbólico para fora for seguido; `TestDeteccaoNuncaImpoe` falha se `Detectar` gravar algo no disco ou decidir sem a confirmação de quem chama.

## Contrato para quem reusa

`import "github.com/forge-sdd/cli/internal/workspace"` (só lê; nunca grava):

- `Detectar(pasta) (Deteccao, error)`: `Deteccao{Organizacao, Projetos []Projeto}`. Erro só para pasta vazia, inexistente, ilegível ou que não é pasta; subpasta ilegível é pulada.
- `Organizacao`: `UmProjeto` (`"um-projeto"`), `Monorepo` (`"monorepo"`), `VariosRepositorios` (`"varios-repositorios"`), os valores para o `.sddrc`.
- `Projeto{Pasta, Linguagem}`: `Pasta` relativa, com `/` (`"."` é a raiz, que só entra se tiver manifesto; em um projeto sem manifesto, vem `[{".", ""}]`). `Linguagem` usa os valores do assistente (`go`, `dotnet`, `python`, `node`) mais `rust`, `java`, `ruby` e `php`; vazia sem manifesto (equivale ao `other` do assistente). Ordem: raiz, depois por pasta.
- Regras: até `NivelMaximo` (2) níveis; uma pasta com manifesto ou `.git` próprio é projeto e a busca não desce nela; algum `.git` próprio → vários repositórios; dois projetos ou mais → monorepo; senão, um projeto. Várias linguagens na mesma pasta: vale a ordem de `Manifestos()` (node por último).
- `Manifestos() []Manifesto` (cópia; `Padrao`, `Linguagem`, `Corresponde(nome)`), `EhManifesto(nome)`, `LinguagemDoManifesto(nome)`: nome de arquivo sem pasta, sem diferença de caixa.
- `Subprojetos(pasta) ([]string, error)`: filhos diretos que são pastas de verdade, caminho absoluto se a pasta for, em ordem; sem link simbólico e sem outro filtro.

## Fica para depois

A pergunta e a gravação da organização: 130-05.
