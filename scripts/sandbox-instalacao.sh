#!/usr/bin/env bash
# sandbox-instalacao.sh: monta cenários de instalação em $TMPDIR/forge-sandbox/<cenário>/ (130 RN-9, ADR-0025).
# Uso: sandbox-instalacao.sh <um-projeto|monorepo|varios-repositorios|referencias|todos> [--sem-interacao]
#      sandbox-instalacao.sh [<cenário>] --limpar
# --sem-interacao roda "forge-dev init . --yes" na pasta de cada cenário; FORGE_DEV troca o binário
# (padrão: .forge-dev/bin/forge-dev, gerado por scripts/forge-dev.sh). Nada é gravado fora de
# $TMPDIR/forge-sandbox/, que não pode ser link simbólico nem ficar dentro do repositório do forge.
set -euo pipefail

uso="uso: sandbox-instalacao.sh <um-projeto|monorepo|varios-repositorios|referencias|todos> [--sem-interacao] [--limpar]"
raiz="$(cd "$(dirname "$0")/.." && pwd -P)"
alvo="" sem_interacao=0 limpar=0
for a in "$@"; do
	case "$a" in
	um-projeto | monorepo | varios-repositorios | referencias | todos) alvo="$a" ;;
	--sem-interacao) sem_interacao=1 ;;
	--limpar) limpar=1 ;;
	*)
		echo "argumento desconhecido: $a" >&2
		echo "$uso" >&2
		exit 2
		;;
	esac
done
if [ -z "$alvo" ] && [ "$limpar" = 0 ]; then
	echo "$uso" >&2
	exit 2
fi

recusa() {
	echo "recusado: $1" >&2
	exit 1
}

tmp="$(cd "${TMPDIR:-/tmp}" && pwd -P)"
base="$tmp/forge-sandbox"
case "$base/" in "$raiz"/*) recusa "$base fica dentro do repositório do forge ($raiz)" ;; esac
case "$raiz/" in "$base"/*) recusa "o repositório do forge ($raiz) fica dentro de $base" ;; esac
# confere_base exige $base sem link simbólico e do próprio usuário (outro usuário pode plantá-la em /tmp).
confere_base() {
	[ -L "$base" ] && recusa "$base é link simbólico"
	[ -e "$base" ] && [ ! -O "$base" ] && recusa "$base não pertence ao usuário atual"
	return 0
}
confere_base

# apagar remove uma pasta do sandbox; nunca segue link nem sai de $base.
apagar() {
	case "$1" in "$base" | "$base"/*) ;; *) recusa "$1 fica fora de $base" ;; esac
	[ -L "$1" ] && recusa "$1 é link simbólico"
	[ -e "$1" ] || return 0
	chmod -R u+rwx "$1"
	rm -rf "$1"
}

if [ "$limpar" = 1 ]; then
	if [ -n "$alvo" ] && [ "$alvo" != todos ]; then
		apagar "$base/$alvo"
		rm -f "$base/$alvo.init.log"
		echo "apagado: $base/$alvo"
	else
		apagar "$base"
		echo "apagado: $base"
	fi
	exit 0
fi

bin="${FORGE_DEV:-$raiz/.forge-dev/bin/forge-dev}"
if [ "$sem_interacao" = 1 ] && [ ! -x "$bin" ]; then
	recusa "binário de teste ausente em $bin; rode scripts/forge-dev.sh antes"
fi

# repo cria um repositório git local com um commit; argumentos: pasta e pares arquivo=conteúdo.
repo() {
	local d="$1" par
	shift
	mkdir -p "$d"
	for par in "$@"; do
		mkdir -p "$(dirname "$d/${par%%=*}")"
		printf '%s\n' "${par#*=}" >"$d/${par%%=*}"
	done
	git -C "$d" init -q
	git -C "$d" add .
	git -C "$d" -c user.name=forge-sandbox -c user.email=sandbox@localhost \
		-c commit.gpgsign=false -c core.hooksPath=/dev/null commit -qm "cenário do sandbox"
}

monta() {
	local c="$1" d="$base/$1" projeto="$base/$1"
	apagar "$d"
	mkdir -p "$base"
	confere_base
	case "$c" in
	um-projeto) repo "$d" "README.md=# um-projeto" "go.mod=module exemplo" ;;
	monorepo) repo "$d" "README.md=# monorepo" 'apps/web/package.json={"name":"web"}' "apps/api/go.mod=module api" ;;
	varios-repositorios)
		repo "$d/web" 'package.json={"name":"web"}'
		repo "$d/api" "go.mod=module api"
		;;
	referencias)
		projeto="$d/projeto"
		repo "$projeto" "README.md=# projeto"
		repo "$d/refs/padroes-go" "README.md=# padrões Go" "go.mod=module padroes"
		repo "$d/refs/design-node" 'package.json={"name":"design"}'
		mkdir -p "$d/refs/sem-acesso"
		chmod 000 "$d/refs/sem-acesso"
		;;
	esac
	echo "cenário $c"
	echo "  pasta: $projeto"
	[ "$c" = referencias ] && echo "  referências: $d/refs/padroes-go (Go), $d/refs/design-node (Node), $d/refs/sem-acesso (sem acesso)"
	echo "  comando: cd \"$projeto\" && \"$bin\" init ."
	if [ "$sem_interacao" = 1 ]; then
		[ -L "$d.init.log" ] && recusa "$d.init.log é link simbólico"
		(cd "$projeto" && "$bin" init . --yes) >"$d.init.log" 2>&1 || recusa "init . --yes falhou em $c; veja $d.init.log"
		echo "  init . --yes: ok"
	fi
}

if [ "$alvo" = todos ]; then
	for c in um-projeto monorepo varios-repositorios referencias; do monta "$c"; done
else
	monta "$alvo"
fi
