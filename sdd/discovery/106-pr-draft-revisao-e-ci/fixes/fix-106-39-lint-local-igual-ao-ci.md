# fix-106-39 — O lint local usa outra versão que a do CI

**Branch da spec:** `fix/106-39-lint-local-igual-ao-ci`; **da correção:** uma branch própria, a partir da principal
**Origem:** iniciativa 106, `scripts/ci-local.sh` (fix-106-10)
**Tamanho:** `S`
**Status:** implementado, aguardando revisão (Gate 1 em 29/11/2026)

## Sintoma

Em 29/11/2026, numa máquina com golangci-lint 2.15.0, o `scripts/ci-local.sh` reprovou a `main` com 45 apontamentos e não gravou o selo. O CI, com a 1.64.8, apontava só um (corrigido no #302).

## Feature Correlacionada

- **Arquivo de origem:** `scripts/ci-local.sh` e `.github/workflows/ci.yml` (fix-106-10).
- **Causa-raiz:** o workflow pede `version: latest` à `golangci-lint-action@v6`, e o script usa o primeiro `golangci-lint` do `PATH`. Nenhum dos dois fixa a versão.
- **Segunda falha:** sem `golangci-lint` instalado, o script só avisa e grava o selo, sem ter rodado o lint.
- **Evidência:** o log do run `46166152469` mostra `Installing golangci-lint binary v1.64.8`; a 1.64.8 sob o Go 1.27.4 local falha ao ler os dados da biblioteca padrão (`export data version 5 is greater than maximum supported version 2`) e passa com `GOTOOLCHAIN=go1.22.12`.

## Comportamento esperado

1. Um arquivo `scripts/lint-versao.env` declara `GOLANGCI_VERSION=1.64.8` e `LINT_GOTOOLCHAIN=go1.22.12`. É a única casa dos dois valores.
2. O job `lint` do `ci.yml` lê a versão desse arquivo, valida o formato `X.Y.Z` antes de escrever em `GITHUB_OUTPUT` e passa **`v<versão>`** (aqui `v1.64.8`) à action, no lugar de `latest`. A `golangci-lint-action@v6` recusa a versão sem o `v`. `TestCIWorkflowLeVersaoDoArquivo` confere que o valor entregue à action leva o `v`.
3. No modo completo, o `ci-local.sh` procura o binário em `.forge/bin/golangci-lint` e depois no `PATH`, confere a versão e roda o lint com o `GOTOOLCHAIN` do arquivo. Só o lint usa esse toolchain; build, vet e testes seguem com o Go local.
4. Binário ausente, versão diferente ou arquivo ausente ou ilegível: o script falha, **não grava selo** e diz qual versão baixar e onde colocar.
5. O script lê o arquivo sem executá-lo e só aceita valores no formato de versão (`SEG-01`). Continua sem baixar o linter por conta própria. O próprio Go pode baixar o toolchain na primeira execução.
6. O modo `test` não muda: não exige lint.

## Modelo do módulo

**Enxuto** (`ARQ-11`): um arquivo de valores, o script e o workflow. Sem código Go de produção.

## Decisões do projeto aplicadas

- ADR-0022 e fix-106-10: o CI local repete os passos do CI; versão igual é parte disso.
- `DUP-06`: versão e toolchain declarados uma vez.
- `SEG-01`: valor lido do arquivo é validado; o selo só sai com todos os passos executados.
- `ARQ-04`, `SEG-07`: o linter é ferramenta de desenvolvimento, não dependência do binário.

## O que já existe

| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| passos do CI local | `scripts/ci-local.sh` | roda o lint do `PATH`, ou pula | **estender** | mesmo script, com conferência de versão |
| job de lint | `.github/workflows/ci.yml` | `version: latest` | **estender** | passa a ler o arquivo |
| testes do script | `scripts/ci_local_test.go` | repositório temporário que copia só o script | **estender** | copiar o arquivo novo e usar um linter falso no `PATH` |
| versão fixada em outro lugar | `.github/`, `scripts/`, `go.mod` | nenhuma | **criar** `scripts/lint-versao.env` | não há casa para o valor |

## Arquivos que toca

`scripts/lint-versao.env` (novo), `scripts/ci-local.sh` (inclusive o cabeçalho, que hoje diz "sem rede" e passa a registrar o download do toolchain pelo Go), `scripts/ci_local_test.go`, `.github/workflows/ci.yml`, `CONTRIBUTING.md` (que manda rodar o lint sem versão), `.agents/rules/sdd-fluxo-e-portao.md` (como instalar a versão certa). O script não é entregue a projetos gerados, então a frase da rule vale só neste repositório: o template e o golden não mudam.

## Impacto e riscos

- Quem não tem a versão fixada deixa de conseguir o selo até instalar o binário.
- Subir a versão do linter passa a ser uma mudança explícita no arquivo.
- Os testes existentes que rodam o script no modo completo precisam do linter falso, porque o job `test` do CI não instala o linter. Isso inclui `TestCILocalFalhaComTesteQuebradoESemSelo`, que deve continuar falhando pelo teste quebrado, e não pelo linter.
- O teste sem linter monta um `PATH` controlado, porque o `go` e o `golangci-lint` podem estar na mesma pasta.
- `.forge/bin` é por worktree: com outra versão no `PATH`, cada worktree precisa do seu binário.

## Decisão do Gate 1 (dono, 29/11/2026)

- **G1:** sem o linter na versão fixada, o script **falha e não grava selo**.

## Dependências novas

Nenhuma (`SEG-07`).

## Rules e IDs da Constituição Aplicáveis

Rules `sdd-codigo-e-testes.md`, `sdd-fluxo-e-portao.md`, `sdd-reuso-e-duplicacao.md`, `sdd-seguranca.md`.
IDs: `ARQ-11`, `DUP-02`, `DUP-06`, `SEG-01`, `SEG-07`, `TST-01`, `TST-03`, `TST-04`, `TST-05`, `FLX-06`.

## Critérios de Aceitação Executáveis

```bash
set -o pipefail
T='^(TestCILocalAceitaLintFixadoEGravaSelo|TestCILocalModoTestDispensaLint|TestCIWorkflowLeVersaoDoArquivo|TestCILocalPrefereLintDoForgeBin|TestCILocalGotoolchainSoNoLint)$'
[ "$(go test ./scripts -list "$T" | grep -o '^Test' | wc -l)" -eq 5 ]
go test ./scripts -run "$T" -count=1
grep -q '^GOLANGCI_VERSION=1.64.8$' scripts/lint-versao.env
grep -q '^LINT_GOTOOLCHAIN=go1.22.12$' scripts/lint-versao.env
grep -q 'lint-versao.env' .github/workflows/ci.yml
grep -q 'lint-versao.env' CONTRIBUTING.md
! grep -q 'version: latest' .github/workflows/ci.yml || exit 1
grep -q 'lint-versao.env' .agents/rules/sdd-fluxo-e-portao.md
# negativo: sem linter, versão errada, valor inválido ou arquivo ausente, o script falha e não grava selo
[ "$(go test ./scripts -list 'TestCILocalRecusaSemLintESemSelo|TestCILocalRecusaOutraVersaoESemSelo|TestCILocalRecusaValorInvalido|TestCILocalRecusaArquivoAusente' | grep -o '^Test' | wc -l)" -eq 4 ]
go test ./scripts -run 'TestCILocalRecusaSemLintESemSelo|TestCILocalRecusaOutraVersaoESemSelo|TestCILocalRecusaValorInvalido|TestCILocalRecusaArquivoAusente' -count=1
go vet ./...
go test ./...
```

## Fora do escopo

- Corrigir os apontamentos que só a 2.x faz, ou migrar para ela.
- Atualizar o Go do `go.mod`.
- Réplica na linha 6.0.
