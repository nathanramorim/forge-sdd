#!/usr/bin/env bash
# CI local primeiro (fix-106-10): mesmos passos do .github/workflows/ci.yml.
# Passou tudo => grava .forge/runtime/ci-local.json (head_sha + hora). Falha nao grava selo.
# SEG-01: o script nao baixa o linter nem escreve fora do repositorio; o proprio Go pode baixar o
# toolchain do lint na primeira execucao.
# Lint (fix-106-39): versao e toolchain vem de scripts/lint-versao.env; o binario e procurado em
# .forge/bin/golangci-lint do worktree, depois no da raiz principal (git-common-dir) e no PATH. Sem a versao exata nao ha selo.
# Gate (feat-106-41c): no modo tudo roda `forge gate --base origin/main --mode bloqueio` (P-28 e P-29
# sobre o que a branch mudou); reprovado, nao ha selo. Rode `git fetch origin` antes.
# Uso: scripts/ci-local.sh [tudo|test]   (test = sem lint e sem selo; o job lint do GitHub usa a action).
set -euo pipefail
modo="${1:-tudo}"
raiz="$(git rev-parse --show-toplevel)"
cd "$raiz"
rm -f .forge/runtime/ci-local.json

falha() {
  echo "ci-local: $*" >&2
  exit 1
}

# le_valor CHAVE REGEX: le a linha CHAVE=valor sem executar o arquivo (SEG-01).
le_valor() {
  local valor
  valor="$(sed -n "s/^$1=//p" scripts/lint-versao.env | tr -d '\r')"
  [[ "$valor" =~ $2 ]] || falha "$1 ausente ou invalida em scripts/lint-versao.env"
  printf '%s' "$valor"
}

# Confere o linter antes dos passos demorados.
if [ "$modo" = "tudo" ]; then
  [ -r scripts/lint-versao.env ] || falha "scripts/lint-versao.env ausente ou ilegivel"
  versao="$(le_valor GOLANGCI_VERSION '^[0-9]+\.[0-9]+\.[0-9]+$')"
  toolchain="$(le_valor LINT_GOTOOLCHAIN '^go[0-9]+\.[0-9]+\.[0-9]+$')"
  # worktree primeiro; depois a raiz principal (pai do diretorio git comum); por fim o PATH
  principal="$(cd "$(git rev-parse --git-common-dir)/.." && pwd)"
  lint="$raiz/.forge/bin/golangci-lint"
  [ -x "$lint" ] || lint="$principal/.forge/bin/golangci-lint"
  [ -x "$lint" ] || lint="$(command -v golangci-lint || true)"
  achada=""
  # binario que nao responde conta como "nenhum", para a mensagem de recusa aparecer
  [ -z "$lint" ] || achada="$("$lint" --version | sed -n 's/.*has version v\{0,1\}\([0-9][^ ]*\).*/\1/p')" || achada=""
  [ "$achada" = "$versao" ] || falha "preciso do golangci-lint $versao (achado: ${achada:-nenhum}). Baixe o binario em https://github.com/golangci/golangci-lint/releases/tag/v$versao e copie para .forge/bin/golangci-lint"
fi

go build ./...
go vet ./...
go test ./... -count=1
if [ "$modo" = "tudo" ]; then
  GOTOOLCHAIN="$toolchain" "$lint" run
fi
GOOS=windows go build ./... && GOOS=windows go vet ./...
GOOS=darwin go build ./... && GOOS=darwin go vet ./...

[ "$modo" = "tudo" ] || exit 0
if [ -d cmd/forge-sdd ]; then
  go run ./cmd/forge-sdd gate --base origin/main --mode bloqueio
fi
mkdir -p .forge/runtime
head_sha="$(git rev-parse HEAD)"
printf '{"head_sha": "%s", "gerado_em": "%s"}\n' "$head_sha" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" > .forge/runtime/ci-local.json
echo "ci-local: ok; selo gravado para $head_sha"
