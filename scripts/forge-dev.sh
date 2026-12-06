#!/usr/bin/env bash
# forge-dev.sh: compila o binário de teste em .forge-dev/bin/forge-dev (130 D5, RN-9).
# Nunca grava fora de .forge-dev/ do repositório: não toca o PATH nem o forge instalado pelo npm.
set -euo pipefail

raiz="$(cd "$(dirname "$0")/.." && pwd -P)"
echo "forge-dev: binário de teste; não substitui o forge instalado pelo npm"
mkdir -p "$raiz/.forge-dev/bin"
(cd "$raiz" && go build -o .forge-dev/bin/forge-dev ./cmd/forge-sdd)
echo "pronto: $raiz/.forge-dev/bin/forge-dev"
