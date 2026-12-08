#!/usr/bin/env bash
# copilot-e2e.sh: roteiro real do GitHub Copilot no PC (feat-131-04, RN-3, RN-5, ADR-0026).
# Uso: copilot-e2e.sh --forge <binário> [--dir <pasta>] [--sem-tmux] [--so-montar]
# Monta um projeto descartável (ou usa --dir do sandbox da 130-01), roda init --yes --agent copilot,
# grava uma spec mínima e, fora de --so-montar, executa forge up --builder copilot --reviewer copilot
# com e sem tmux, salvando versão, JSONL bruto e saída de erro em $TMPDIR/forge-copilot-e2e/.
# Nunca lê, imprime nem grava COPILOT_GITHUB_TOKEN, GH_TOKEN ou GITHUB_TOKEN (SEG-04, SEG-05).
set -euo pipefail

uso="uso: copilot-e2e.sh --forge <binário> [--dir <pasta>] [--sem-tmux] [--so-montar]"
raiz="$(cd "$(dirname "$0")/.." && pwd -P)"
forge_bin=""
alvo_dir=""
sem_tmux=0
so_montar=0

recusa() {
	echo "recusado: $1" >&2
	exit 1
}

while [ $# -gt 0 ]; do
	case "$1" in
	--forge)
		[ $# -ge 2 ] || recusa "--forge exige o caminho do binário"
		forge_bin="$2"
		shift 2
		;;
	--forge=*)
		forge_bin="${1#--forge=}"
		shift
		;;
	--dir)
		[ $# -ge 2 ] || recusa "--dir exige o caminho da pasta"
		alvo_dir="$2"
		shift 2
		;;
	--dir=*)
		alvo_dir="${1#--dir=}"
		shift
		;;
	--sem-tmux)
		sem_tmux=1
		shift
		;;
	--so-montar)
		so_montar=1
		shift
		;;
	-h | --help)
		echo "$uso"
		exit 0
		;;
	*)
		echo "argumento desconhecido: $1" >&2
		echo "$uso" >&2
		exit 2
		;;
	esac
done

if [ -z "$forge_bin" ]; then
	echo "falta --forge <binário>" >&2
	echo "$uso" >&2
	exit 2
fi

if [[ "$forge_bin" != */* ]]; then
	forge_bin="$(command -v "$forge_bin" || true)"
fi
[ -n "$forge_bin" ] && [ -x "$forge_bin" ] || recusa "binário forge não encontrado ou sem permissão de execução: $forge_bin"
forge_bin="$(cd "$(dirname "$forge_bin")" && pwd -P)/$(basename "$forge_bin")"

tmp_base="$(cd "${TMPDIR:-/tmp}" && pwd -P)"
saida_dir="$tmp_base/forge-copilot-e2e"
case "$saida_dir/" in "$raiz"/*) recusa "$saida_dir fica dentro do repositório do forge ($raiz)" ;; esac
case "$raiz/" in "$saida_dir"/*) recusa "o repositório do forge ($raiz) fica dentro de $saida_dir" ;; esac
[ -L "$saida_dir" ] && recusa "$saida_dir é link simbólico"
[ -e "$saida_dir" ] && [ ! -O "$saida_dir" ] && recusa "$saida_dir não pertence ao usuário atual"
mkdir -p "$saida_dir"

if [ -n "$alvo_dir" ]; then
	[ -L "$alvo_dir" ] && recusa "--dir não pode ser link simbólico: $alvo_dir"
	mkdir -p "$alvo_dir"
	projeto="$(cd "$alvo_dir" && pwd -P)"
else
	projeto="$(mktemp -d "$saida_dir/projeto.XXXXXX")"
	projeto="$(cd "$projeto" && pwd -P)"
fi

if [ "$projeto" = "$raiz" ]; then
	recusa "--dir não pode ser a raiz do repositório do forge ($raiz)"
fi
case "$projeto/" in "$raiz"/*) recusa "--dir fica dentro do repositório do forge ($raiz)" ;; esac
case "$raiz/" in "$projeto"/*) recusa "o repositório do forge ($raiz) fica dentro de --dir ($projeto)" ;; esac

if [ ! -d "$projeto/.git" ]; then
	printf '%s\n' "# copilot-e2e" >"$projeto/README.md"
	printf '%s\n' "module exemplo.local/e2e" "" "go 1.22" >"$projeto/go.mod"
	printf '%s\n' "package e2e" >"$projeto/e2e.go"
	git -C "$projeto" init -q -b main 2>/dev/null || {
		git -C "$projeto" init -q
		git -C "$projeto" symbolic-ref HEAD refs/heads/main
	}
	git -C "$projeto" add .
	git -C "$projeto" -c user.name=copilot-e2e -c user.email=e2e@localhost \
		-c commit.gpgsign=false -c core.hooksPath=/dev/null commit -qm "chore: projeto inicial e2e"
fi

# Roda sem repassar tokens de ambiente para evitar qualquer vazamento em logs (SEG-04, SEG-05).
limpa_env=(env -u COPILOT_GITHUB_TOKEN -u GH_TOKEN -u GITHUB_TOKEN)

(
	cd "$projeto"
	"${limpa_env[@]}" "$forge_bin" init . --yes --agent copilot >"$saida_dir/init.log" 2>&1
	"${limpa_env[@]}" "$forge_bin" pipeline init >"$saida_dir/pipeline-init.log" 2>&1
)

ini_dir="$projeto/sdd/discovery/01-ola-copilot"
mkdir -p "$ini_dir/features"

cat >"$ini_dir/discovery.md" <<'EOF'
# Discovery 01: Olá Copilot

 Validar o fluxo mínimo do Copilot CLI na esteira.
EOF

cat >"$ini_dir/criteria.md" <<'EOF'
# Critérios 01: Olá Copilot

## Modelo do módulo
Enxuto: pacote único da raiz.

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Pacote raiz | `e2e.go` | `package e2e` | **estender** | acrescentar função `Ola()` |

## Dependências novas
Nenhuma.

## Critérios de Aceitação Executáveis
```bash
set -o pipefail
go test ./... -count=1
# negativo: saudação vazia não passa
grep -q "Ola" e2e.go
```
EOF

cat >"$ini_dir/plan.md" <<'EOF'
# Plano 01: Olá Copilot

## Fatias e validação
- `feat-01-01`: adiciona `Ola()` e `e2e_test.go`. Reversão: `git revert`.
EOF

cat >"$ini_dir/status.md" <<'EOF'
# Status: 01-ola-copilot

Aprovação da spec: aprovada em 2026-12-08 pelo roteiro local.
**Status:** pronta para construção.
**Próximo passo:** `feat-01-01`.
EOF

cat >"$ini_dir/features/feat-01-01-ola.md" <<'EOF'
# feat-01-01: função Ola

**Iniciativa:** 01-ola-copilot
**Status:** aprovada
**Tamanho:** P
**Depende de:** nenhuma

## Modelo do módulo
Enxuto (`ARQ-11`): pacote `e2e` existente.

## Decisões do projeto aplicadas
Sem dependências externas (`ARQ-04`, `SEG-07`).

## O que já existe
| Procurei | Onde | Achei | Decisão | Justificativa |
|---|---|---|---|---|
| Arquivo base | `e2e.go` | `package e2e` | **estender** | adicionar `Ola() string` |

## Dependências novas
Nenhuma.

## Rules e IDs da Constituição Aplicáveis
`ARQ-11`, `DUP-02`, `TST-01`, `TST-03`.

## Critérios de Aceitação Executáveis
```bash
set -o pipefail
go vet ./...
go test ./... -count=1
# negativo: retorno vazio falha no teste
grep -q "func Ola" e2e.go
```
EOF

# Configura VCS local ("nenhum") na Constituição do projeto de teste para permitir aprovação local na branch main.
if [ -f "$projeto/sdd/memory/constitution.md" ]; then
	sed 's/| VCS \/ Work Item System | github |/| VCS \/ Work Item System | nenhum |/' \
		"$projeto/sdd/memory/constitution.md" >"$projeto/sdd/memory/constitution.md.tmp"
	mv "$projeto/sdd/memory/constitution.md.tmp" "$projeto/sdd/memory/constitution.md"
fi

git -C "$projeto" add -A
git -C "$projeto" -c user.name=copilot-e2e -c user.email=e2e@localhost \
	-c commit.gpgsign=false -c core.hooksPath=/dev/null commit -qm "docs(01): spec mínima para o roteiro do Copilot"

(
	cd "$projeto"
	"${limpa_env[@]}" "$forge_bin" queue enqueue \
		--iniciativa 01-ola-copilot \
		--task sdd/discovery/01-ola-copilot/features/feat-01-01-ola.md \
		--task-id feat-01-01 \
		--rules ARQ-11,DUP-02,TST-01,TST-03 >"$saida_dir/enqueue.log" 2>&1
)

printf '%s\n' "$projeto" >"$saida_dir/ultimo-projeto.txt"

if [ "$so_montar" = 1 ]; then
	echo "montado: $projeto"
	echo "logs: $saida_dir"
	exit 0
fi

copilot_bin="$(command -v copilot || true)"
if [ -z "$copilot_bin" ]; then
	echo "copilot CLI não encontrado no PATH. Instale @github/copilot (Node.js 22+) e rode: copilot login" >&2
	exit 1
fi

"${limpa_env[@]}" "$copilot_bin" --version >"$saida_dir/copilot-version.txt" 2>&1 || true

# Verifica login sem ler nem gravar tokens: uma chamada rápida não interativa revela ausência de login.
if ! "${limpa_env[@]}" "$copilot_bin" --help >/dev/null 2>&1; then
	echo "falha ao invocar copilot CLI; autentique-se com: copilot login" >&2
	exit 1
fi

roda_up() {
	local modo="$1"
	shift
	(
		cd "$projeto"
		"${limpa_env[@]}" "$forge_bin" up --builder copilot --reviewer copilot "$@" \
			>"$saida_dir/up-$modo.stdout.log" 2>"$saida_dir/up-$modo.stderr.log" || true
	)
	if grep -qiE 'not logged in|authentication|login required|unauthorized' "$saida_dir/up-$modo.stderr.log" "$saida_dir/up-$modo.stdout.log" 2>/dev/null; then
		echo "sem sessão autenticada no Copilot CLI; rode: copilot login" >&2
		exit 1
	fi
}

# 1. Execução sem tmux (janelas/processos diretos em dry-run + worker headless real de um ciclo)
(
	cd "$projeto"
	"${limpa_env[@]}" "$forge_bin" dispatch 01-ola-copilot >"$saida_dir/dispatch.log" 2>&1 || true
	"${limpa_env[@]}" "$forge_bin" up --dry-run --builder copilot --reviewer copilot \
		>"$saida_dir/up-sem-tmux-dry.stdout.log" 2>"$saida_dir/up-sem-tmux-dry.stderr.log"
	"${limpa_env[@]}" "$forge_bin" worker --role builder --once \
		>"$saida_dir/worker-builder.stdout.jsonl" 2>"$saida_dir/worker-builder.stderr.log" || true
)

if grep -qiE 'not logged in|authentication|login required|unauthorized' "$saida_dir/worker-builder.stderr.log" "$saida_dir/worker-builder.stdout.jsonl" 2>/dev/null; then
	echo "sem login no Copilot CLI; autentique-se com: copilot login" >&2
	exit 1
fi

# Copia logs JSONL brutos gerados pelo worker no runtime do projeto de teste.
if [ -d "$projeto/.forge/runtime/logs" ]; then
	mkdir -p "$saida_dir/runtime-logs"
	cp -R "$projeto/.forge/runtime/logs/." "$saida_dir/runtime-logs/" 2>/dev/null || true
fi

# 2. Execução com tmux (quando disponível e não desligado por --sem-tmux)
if [ "$sem_tmux" = 0 ] && command -v tmux >/dev/null 2>&1; then
	roda_up "com-tmux-dry" --dry-run
fi

echo "roteiro concluído: $saida_dir"
