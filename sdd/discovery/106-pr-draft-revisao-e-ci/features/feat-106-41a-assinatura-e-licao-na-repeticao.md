# feat-106-41a: assinatura do achado e lição gravada na repetição

**Iniciativa:** 106-pr-draft-revisao-e-ci
**Origem:** `fix-106-41` (`fixes/fix-106-41-ciclo-de-aprendizado.md`), seção "A. Assinatura do achado e lição na repetição"
**Versão alvo:** 5.3.4-beta
**Status:** implementada (PR em draft, aguarda Camada B)
**Tamanho:** L
**Depende de:** nenhuma
**Desbloqueia:** `feat-106-41b` (contagem por assinatura) e `feat-106-41d` (leitura da marca)

## Objetivo

O achado do parecer ganha identidade estável (`<regra>/<padrao>`). Quando a mesma assinatura aparece em outra feature, o Go grava a lição no mesmo registro do parecer, sem depender de um agente lembrar de rodar `forge lessons add`. A lógica de lição sai de `cmd/` e vai para `internal/licoes`, a casa única que a fila e o pipeline chamam.

## Modelo do módulo

**Completo** (`ARQ-11`). Pacote novo `internal/licoes`, que depende só de `internal/layout` e da stdlib (`ARQ-02`, `ARQ-04`). Chamadores: `cmd/forge-sdd` (lessons), `internal/queue` (registro dentro e fora da fila) e `internal/pipeline` (`persistVerdict`). `internal/licoes` não importa nenhum deles: sem ciclo. Estado persistente novo: só a marca `[<assinatura>]` no fim da entrada de lição.

### Arquivos-alvo

| Arquivo | Mudança |
|---|---|
| `internal/licoes/licoes.go` (novo) | `AppendRuleLesson`, `AppendLesson`, orçamento de 2 KB e validação da regra, movidos de `cmd/forge-sdd/lessons.go:70-195` |
| `internal/licoes/assinatura.go` (novo) | `Assinatura`, `ValidarPadrao`, `Ocorrencias(dir)` e `RegistrarRepeticoes(dir, feature, caminhoParecer, retornos)` |
| `internal/licoes/licoes_test.go` (novo) | os testes `TestLicoes_*` |
| `cmd/forge-sdd/lessons.go` | só flags; `add --padrao` (exige `--rule`) e subcomando `padroes [--rule] [--json]` |
| `internal/harness/parecer.go` | `:66` `Retorno` ganha `Padrao string \`json:"padrao,omitempty"\``; `ValidarGravacao` recusa slug inválido |
| `internal/queue/registro.go` | `:58` `RegistrarForaDaFila` e `:108` `Revisar` chamam `licoes.RegistrarRepeticoes` depois de publicar o parecer |
| `internal/pipeline/review.go` | `:283` `persistVerdict` faz a mesma chamada (caminho do `forge bus review`) |
| `scripts/licoes.py`, `scripts/licoes_test.go` | aceita a marca `[<assinatura>]` na leitura, sem gravar assinatura; `TestLicoesPyLeMarcaDeAssinatura` |
| `.agents/skills/sdd-governanca/references/veredito.md`, `pr-review.md`, `revisar.md` | o reviewer roda `forge lessons padroes` e reusa o slug da classe; goldens em `internal/scaffold/testdata/golden/` |

### Contrato

```go
// Slug ^[a-z0-9]+(-[a-z0-9]+){0,5}$, até 48 caracteres.
func ValidarPadrao(p string) error
// "<regra>/<padrao>", por exemplo "FLX-03/pr-fora-do-template".
func Assinatura(regra, padrao string) string
// Lê sdd/discovery/*/verdicts/*.json, verdicts/historico/*.json e sdd/memory/licoes/*.md.
// Rodadas da mesma feature contam como uma ocorrência.
func Ocorrencias(dir string) (map[string]Ocorrencia, error)
// Grava a lição para cada achado repetido (violacao ou duvida, com padrao) ainda sem lição marcada.
// Devolve as linhas "lição gravada: sdd/memory/licoes/<regra>.md [<assinatura>]".
func RegistrarRepeticoes(dir, feature, caminhoParecer string, r []harness.Retorno) ([]string, error)
```

`Ocorrencia` traz as features distintas, os caminhos de parecer e se já existe lição marcada. Texto da lição gravada: primeira frase de `explicacao` → `correcao` (caminho do parecer) `[<assinatura>]`.

## Decisões do projeto aplicadas

- Decisões do dono 1 e 2 (2026-12-01): quem grava é o Go, no registro do parecer; repetição é outra feature com a mesma assinatura, `violacao` ou `duvida`.
- `ARQ-01`, `DUP-01`: a gravação de lição sai de `cmd/` para `internal/licoes`; `cmd/` fica com as flags.
- `SEG-06`: a Governança continua só lendo; quem escreve é o CLI, como já faz com o parecer.
- `ADR-0018`: a gravação usa as funções seguras e orçadas existentes (2 KB por arquivo).
- `ADR-0022`, `ADR-0023`: a lição gravada fica na cópia de trabalho do registro e entra no próximo commit de release ou archive.
- `ADR-0015`: os subagentes do modo chat registram pelos mesmos comandos.
- `FLX-06`: o campo `padrao` é aditivo; pareceres antigos sem ele continuam válidos e não contam.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Gravar lição | `cmd/forge-sdd/lessons.go:100` `AppendRuleLesson`, `:117` `AppendLesson`, `:126` `appendLessonToFile` | gravação orçada, só em `cmd/` | mover | `internal/queue` e `internal/pipeline` não podem importar `cmd/` (`ARQ-01`) |
| Contrato do achado | `internal/harness/parecer.go:66` `Retorno` | sem identidade estável | estender | campo `padrao` opcional |
| Registro do parecer | `internal/queue/registro.go:58`, `:108`; `internal/pipeline/review.go:283` | os três pontos que gravam parecer | estender | ponto único de chamada da repetição |
| Glob de pareceres | `internal/doctor/harness.go:237` | só para o doctor | não reusar | outro dono; `internal/licoes` faz o próprio glob |
| Lição por regra em Python | `scripts/licoes.py` | lê e grava `licoes/<ID>.md` | reusar | só passa a aceitar a marca na leitura |

## Dependências novas

`Nenhuma` (`SEG-07`, `ARQ-04`).

## Rules e IDs da Constituição Aplicáveis

`ARQ-01`, `ARQ-02`, `ARQ-04`, `ARQ-11`, `DUP-01`, `DUP-02`, `DUP-10`, `FLX-06`, `SEG-01`, `SEG-06`, `COD-03`, `COD-04`, `TST-01`, `TST-02`, `TST-03`.

Rules: `sdd-arquitetura`, `sdd-reuso-e-duplicacao`, `sdd-fluxo-e-portao`, `sdd-seguranca`, `sdd-codigo-e-testes`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
go build ./...
go test ./internal/licoes -list 'TestLicoes_RepeticaoEmOutraFeatureGravaLicao' | grep -F 'TestLicoes_RepeticaoEmOutraFeatureGravaLicao'
go test ./internal/licoes -list 'TestLicoes_MarcaManualContaComoOcorrencia' | grep -F 'TestLicoes_MarcaManualContaComoOcorrencia'
go test ./internal/licoes -list 'TestLicoes_LicaoExistenteNaoDuplica' | grep -F 'TestLicoes_LicaoExistenteNaoDuplica'
go test ./internal/licoes -list 'TestLicoes_OrcamentoContinua2KB' | grep -F 'TestLicoes_OrcamentoContinua2KB'
# negativo: primeira ocorrência, mesma feature em duas rodadas e achado sem padrao não gravam nada
go test ./internal/licoes -list 'TestLicoes_AchadoNovoNaoGravaLicao' | grep -F 'TestLicoes_AchadoNovoNaoGravaLicao'
go test ./internal/licoes -list 'TestLicoes_MesmaFeatureNaoContaComoRepeticao' | grep -F 'TestLicoes_MesmaFeatureNaoContaComoRepeticao'
go test ./internal/licoes -list 'TestLicoes_SemPadraoNaoConta' | grep -F 'TestLicoes_SemPadraoNaoConta'
go test ./internal/licoes -list 'TestLicoes_' | grep -F 'TestLicoes_AchadoNovoNaoGravaLicao'
go test ./internal/licoes -run 'TestLicoes_' -count=1
# negativo: padrao com "/", ".." ou maiúscula é recusado
go test ./internal/harness -list 'TestParecer_PadraoInvalidoRecusado' | grep -F 'TestParecer_PadraoInvalidoRecusado'
go test ./internal/harness -run 'TestParecer_PadraoInvalidoRecusado' -count=1
go test ./internal/queue -list 'TestRevisar_RegistroGravaLicaoNaRepeticao' | grep -F 'TestRevisar_RegistroGravaLicaoNaRepeticao'
go test ./internal/queue -run 'TestRevisar_RegistroGravaLicaoNaRepeticao' -count=1
go test ./internal/pipeline -list 'TestPersistVerdict_GravaLicaoNaRepeticao' | grep -F 'TestPersistVerdict_GravaLicaoNaRepeticao'
go test ./internal/pipeline -run 'TestPersistVerdict_GravaLicaoNaRepeticao' -count=1
# negativo: lessons add --padrao sem --rule falha
go test ./cmd/forge-sdd -list 'TestLessons_AddPadraoSemRuleFalha' | grep -F 'TestLessons_AddPadraoSemRuleFalha'
go test ./cmd/forge-sdd -run 'TestLessons_AddPadraoSemRuleFalha' -count=1
go run ./cmd/forge-sdd lessons padroes --json | python3 -c 'import json,sys; json.load(sys.stdin)'
# a lógica de lição saiu de cmd/ (ARQ-01, COD-04)
if grep -nE 'func (AppendRuleLesson|AppendLesson|appendLessonToFile)' cmd/forge-sdd/*.go; then exit 1; fi
go test ./scripts -list 'TestLicoes' | grep -F 'TestLicoesPyLeMarcaDeAssinatura'
go test ./scripts -run 'TestLicoes' -count=1
go test ./internal/scaffold -count=1
go vet ./... && go test ./... -count=1
```

**Teste negativo obrigatório (`TST-03`):** `TestLicoes_AchadoNovoNaoGravaLicao`, `TestLicoes_MesmaFeatureNaoContaComoRepeticao` e `TestLicoes_SemPadraoNaoConta` falham se `sdd/memory/licoes/<regra>.md` mudar de conteúdo; `TestParecer_PadraoInvalidoRecusado` falha se `ValidarGravacao` aceitar `padrao` com `/`, `..` ou maiúscula.
