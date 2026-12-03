#!/usr/bin/env python3
# /// script
# requires-python = ">=3.9"
# dependencies = []
# ///
"""Barreira de PR do Claude Code (106, task 1.4): bloqueia gh pr e az repos pr fora da política.

Uso:
  uv run scripts/pr_guard.py --check '<comando>' [--veredito ARQ.json] [--head SHA] [--raiz DIR]
  uv run scripts/pr_guard.py [--hook]   # lê payload JSON do PreToolUse (Claude Code) via stdin

Regras (RN-7, SEG-01, SEG-03, FLX-08):
- `gh pr create`: permitido somente com `--draft` ou `-d`.
- `gh pr ready` (e `az repos pr update --draft false`) exige também o selo de `scripts/ci-local.sh` do HEAD,
  mas só quando esse script existe no projeto; sem ele, exige apenas o veredito.
- `git push` com `--force`, `-f` ou `--force-with-lease` (o push que vem depois do rebase) exige o selo
  de `scripts/ci-local.sh` do HEAD, nas mesmas condições do `gh pr ready` (feat-106-41c, ADR-0027).
- `gh pr ready`: bloqueado sem veredito `conforme` válido para o HEAD atual.
- Nenhum agente mescla na principal (feat-126-06): `gh pr merge` (com ou sem número), `az repos pr update
  --status completed`, `git push` para a principal e `git merge` com a principal em uso são recusados.
  A única saída é a consulta `forge hook spec-merge`, que libera a spec inicial no modo sem-humano
  (`--merge`), a junção do PR de task na integração da própria iniciativa (`--merge`, só em `no-fim`, com
  parecer do HEAD) ou o PR de feature liberado pelo dono (`--squash`), sempre com `--match-head-commit` e
  nunca com `--admin` ou `--auto`. Consulta que falha, não existe ou responde algo ilegível recusa.
  `git merge --ff-only origin/<principal>` continua permitido (atualiza a cópia local).
  Também são recusados os caminhos laterais: `gh api` que cite merge ou refs, `gh alias`, `curl`/`wget`
  para merge ou graphql, `git update-ref`/`git branch -f` na principal, `xargs`/`find -exec`/`parallel`
  com gh, git, az, curl ou shell, e `git push` com expansão (`$`, crase). `git -C <dir>` vale o dir.
  Edit, Write, MultiEdit, NotebookEdit, Read, Grep e Glob em `.forge/state/` ou no segredo do dono são
  recusados. Comando que cite `liberar-merge` ou `hook spec-merge` é recusado (quem libera é o dono, fora do
  agente). Num comando composto o guard acompanha `cd` literal (os segmentos seguintes valem naquele
  diretório) e `checkout`/`switch` literal; merge ou push depois de ir para a principal, ou para destino que
  não dá para saber (`-`, `@{-1}`, `$`, `cd` sem alvo literal), é recusado. Limite (ADR-0027): o guard é um invólucro; a garantia forte é conta separada para
  os agentes e proteção de branch.
- `az repos pr create`: permitido somente com `--draft true` ou `--draft=true`.
- `az repos pr update`: com `--status completed`/`--status=completed`, sempre bloqueado; com
  `--draft false`/`--draft=false`, bloqueado sem veredito `conforme` válido para o HEAD atual.
- Comandos compostos (`;`, `&&`, `||`, `|`, `&`, quebras de linha, `$()`, crases e subshells)
  são decompostos e cada segmento é validado para impedir bypass.
- Outros comandos passam com código 0.

Nota de cobertura: este hook vale só no Claude Code (PreToolUse); nos outros agentes (Gemini,
Copilot) valem os passos dos comandos e o job "pronto?" da pipeline.

Códigos de saída: 0 permitido; 2 bloqueado ou entrada inválida (convenção de bloqueio de hook).
"""
import argparse
import json
import os
import re
import shlex
import shutil
import subprocess
import sys
from pathlib import Path

RE_SHA = re.compile(r"^[0-9a-f]{7,64}$")
RE_CTRL = re.compile(r"[\x00-\x1f\x7f-\x9f]")
AVISO_COBERTURA = (
    "Nota: pr_guard.py vale só no Claude Code; nos outros agentes valem os passos dos comandos "
    "e o job 'pronto?' da pipeline."
)
MSG_SELO = (
    "bloqueado (fix-106-10): '{cmd}' exige o selo do CI local para o HEAD atual. "
    "Rode scripts/ci-local.sh (grava .forge/runtime/ci-local.json) e tente de novo."
)
ENV_ASSIGN_RE = re.compile(r"^[A-Za-z_][A-Za-z0-9_]*=.*$")
WRAPPERS_COM_ARGS = {"sudo", "env", "command", "builtin", "nohup", "time", "nice", "timeout", "exec", "stdbuf", "setsid", "watch"}
SHELL_EXECS = {"sh", "bash", "zsh", "dash", "ksh"}


def limpo(valor):
    """Remove caracteres de controle de qualquer texto que vá para stderr."""
    return RE_CTRL.sub("", str(valor))[:300]


def extrair_subshells(cmd):
    """Extrai o conteúdo interno de $(...) e `...` para inspeção recursiva."""
    extras = []
    # Crases `...`
    for m in re.finditer(r"`([^`]+)`", cmd):
        extras.append(m.group(1))
    # $(...) com balanceamento de parênteses
    i = 0
    n = len(cmd)
    while i < n - 1:
        if cmd[i] == "$" and cmd[i + 1] == "(":
            prof = 1
            j = i + 2
            while j < n and prof > 0:
                if cmd[j] == "(":
                    prof += 1
                elif cmd[j] == ")":
                    prof -= 1
                j += 1
            interno = cmd[i + 2 : j - 1 if prof == 0 else j]
            if interno.strip():
                extras.append(interno)
            i = i + 2
        else:
            i += 1
    return extras


def segmentar_comando(cmd, profundidade=0):
    """Divide um comando shell em listas de tokens por segmento, incluindo subshells."""
    if profundidade > 8 or not cmd or not cmd.strip():
        return []
    segmentos = []
    for sub in extrair_subshells(cmd):
        segmentos.extend(segmentar_comando(sub, profundidade + 1))

    # Substitui parênteses de subshell fora de aspas por separador ';' usando shlex
    lex = shlex.shlex(cmd, posix=True, punctuation_chars=";&|()")
    lex.whitespace = " \t"
    lex.whitespace_split = False
    try:
        brutos = list(lex)
    except ValueError:
        # Aspas desbalanceadas: fallback conservador por regex para não deixar passar gh/az
        brutos = re.findall(r"[^\s;&|()]+|[;&|()\n\r]+", cmd)

    atual = []
    for tok in brutos:
        if set(tok) <= set(";&|()\n\r"):
            if atual:
                segmentos.append(atual)
                atual = []
        else:
            atual.append(tok)
    if atual:
        segmentos.append(atual)

    finais = []
    for seg in segmentos:
        finais.append(seg)
        # Se o segmento invoca `sh -c '...'` ou `eval ...`, analisa o argumento recursivamente
        desemp = desempacotar_wrappers(seg)
        if not desemp:
            continue
        prog = Path(desemp[0]).name.lower()
        if prog == "eval" and len(desemp) > 1:
            finais.extend(segmentar_comando(" ".join(desemp[1:]), profundidade + 1))
        elif prog == "script":
            for idx, arg in enumerate(desemp[1:], start=1):
                curta_com_c = arg.startswith("-") and not arg.startswith("--") and arg.endswith("c")
                if (arg in ("-c", "--command") or curta_com_c) and idx + 1 < len(desemp):
                    finais.extend(segmentar_comando(desemp[idx + 1], profundidade + 1))
        elif prog in SHELL_EXECS:
            for idx, arg in enumerate(desemp[1:], start=1):
                if arg in ("-c", "-lc", "-ic") and idx + 1 < len(desemp):
                    finais.extend(segmentar_comando(desemp[idx + 1], profundidade + 1))
    return finais


def desempacotar_wrappers(tokens):
    """Remove atribuições VAR=val e prefixos como env/sudo/command do início do segmento."""
    i = 0
    n = len(tokens)
    while i < n:
        t = tokens[i]
        if ENV_ASSIGN_RE.match(t):
            i += 1
            continue
        nome = Path(t).name.lower()
        if nome in WRAPPERS_COM_ARGS:
            i += 1
            while i < n and tokens[i].startswith("-"):
                # sudo -u user / env -i / command -p
                if nome == "sudo" and tokens[i] in ("-u", "-g", "-C", "-D", "-h", "-p", "-r", "-t", "-T", "-U"):
                    i += 2
                elif nome == "env" and tokens[i] in ("-u", "-C", "-S"):
                    i += 2
                elif nome == "watch" and tokens[i] in ("-n", "--interval", "-d", "--differences"):
                    i += 2 if tokens[i] in ("-n", "--interval") else 1
                else:
                    i += 1
            if nome == "timeout" and i < n:
                i += 1  # a duração
            continue
        break
    return tokens[i:]


def head_do_git(raiz):
    try:
        r = subprocess.run(
            ["git", "-C", str(raiz), "rev-parse", "HEAD"],
            capture_output=True,
            text=True,
            timeout=10,
            check=False,
        )
    except (OSError, subprocess.SubprocessError):
        return None
    saida = r.stdout.strip().lower()
    return saida if r.returncode == 0 and RE_SHA.match(saida) else None


def veredito_valido(arq, head):
    try:
        dados = json.loads(Path(arq).read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return False
    if not isinstance(dados, dict):
        return False
    if dados.get("veredito") != "conforme":
        return False
    sha = dados.get("head_sha")
    if not isinstance(sha, str) or not RE_SHA.match(sha):
        return False
    return bool(head) and (head.startswith(sha) or sha.startswith(head))


def selo_local_valido(raiz, head_arg=None):
    """Confere o selo de scripts/ci-local.sh (.forge/runtime/ci-local.json) para o HEAD atual."""
    head = head_arg.strip().lower() if isinstance(head_arg, str) and head_arg.strip() else head_do_git(raiz)
    if not head or not RE_SHA.match(head):
        return False
    try:
        dados = json.loads((Path(raiz) / ".forge" / "runtime" / "ci-local.json").read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return False
    if not isinstance(dados, dict):
        return False
    sha = dados.get("head_sha")
    if not isinstance(sha, str) or not RE_SHA.match(sha):
        return False
    return head.startswith(sha) or sha.startswith(head)


def tem_veredito_conforme(raiz, veredito_arg=None, head_arg=None):
    """Confere se existe veredito `conforme` válido para o HEAD atual."""
    head = head_arg.strip().lower() if isinstance(head_arg, str) and head_arg.strip() else head_do_git(raiz)
    if not head or not RE_SHA.match(head):
        return False
    if veredito_arg:
        p = Path(veredito_arg)
        if ".." in p.parts:
            return False
        return veredito_valido(p, head)
    for arq in sorted((Path(raiz) / "sdd" / "discovery").glob("*/verdicts/*.json")):
        if veredito_valido(arq, head):
            return True
    return False


def gh_tem_draft(args):
    """Verifica se args de `gh pr create` contêm `--draft` ou `-d` (inclusive flag curta combinada)."""
    for a in args:
        if a == "--":
            break
        if a in ("--draft", "-d") or a.startswith("--draft="):
            val = a.split("=", 1)[1].lower() if "=" in a else "true"
            if val in ("false", "0", "no"):
                return False
            return True
        if a.startswith("-") and not a.startswith("--") and len(a) > 1:
            # Flags curtas em gh pr create que consomem valor se coladas não começam com 'd' (-B, -H, -R, -t, -b, -F, -l, -a, -m, -p, -r, -T)
            if a[1] not in ("B", "H", "R", "t", "b", "F", "l", "a", "m", "p", "r", "T") and "d" in a[1:]:
                return True
    return False


# Opções de `gh pr merge` que consomem o argumento seguinte.
GH_MERGE_COM_VALOR = {"-b", "--body", "-t", "--subject", "-F", "--body-file", "-A", "--author-email",
                      "-R", "--repo"}
GH_MERGE_METODOS = {"--merge": "merge", "-m": "merge", "--squash": "squash", "-s": "squash",
                    "--rebase": "rebase", "-r": "rebase"}


def gh_merge_pedido(args):
    """Lê `gh pr merge`: devolve dict com numero, metodo, head, admin e auto.

    Valor ausente ou ambíguo vira None (ou False): a consulta recusa o que não está explícito.
    """
    pedido = {"numero": None, "metodo": None, "head": None, "admin": False, "auto": False}
    metodos = set()
    i = 0
    while i < len(args):
        a = args[i]
        if a == "--":
            break
        if a == "--admin":
            pedido["admin"] = True
        elif a == "--auto":
            pedido["auto"] = True
        elif a in GH_MERGE_METODOS:
            metodos.add(GH_MERGE_METODOS[a])
        elif a == "--match-head-commit":
            if i + 1 < len(args):
                pedido["head"] = args[i + 1].strip().lower()
            i += 1
        elif a.startswith("--match-head-commit="):
            pedido["head"] = a.split("=", 1)[1].strip().lower()
        elif a in GH_MERGE_COM_VALOR:
            i += 1
        elif a.startswith("-") and not a.startswith("--") and len(a) > 1:
            # Grupo de flags curtas (ex.: `-sd`): só `m`, `s` e `r` definem método.
            for c in a[1:]:
                if c in "msr":
                    metodos.add(GH_MERGE_METODOS["-" + c])
        elif a.isdigit() and pedido["numero"] is None:
            pedido["numero"] = int(a)
        i += 1
    if len(metodos) == 1:
        pedido["metodo"] = next(iter(metodos))
    return pedido


def consultar_mescla(raiz, pedido):
    """Consulta `forge hook spec-merge`. Só um código 0 com a resposta conhecida libera; falha,
    ausência do binário, tempo esgotado ou resposta ilegível recusam."""
    binario = shutil.which("forge") or shutil.which("forge-sdd")
    if not binario:
        return False, "o binário forge não está no PATH para consultar a exceção"
    cmd = [binario, "hook", "spec-merge", "--pr", str(pedido["numero"]), "--metodo", str(pedido["metodo"]),
           "--head", str(pedido["head"])]
    try:
        r = subprocess.run(cmd, cwd=raiz or ".", capture_output=True, text=True, timeout=90, check=False)
    except (OSError, subprocess.SubprocessError):
        return False, "a consulta da exceção falhou"
    # Cada método só aceita as respostas dele: o squash nunca vale para a integração (ADR-0035 D-2).
    aceitas = {"merge": ("spec-sem-humano", "integracao-da-iniciativa"), "squash": ("liberacao-por-pr",)}
    if r.returncode == 0 and r.stdout.strip() in aceitas.get(pedido["metodo"], ()):
        return True, ""
    return False, limpo(r.stderr.strip() or r.stdout.strip() or "sem resposta")


def msg_mescla(motivo):
    return f"bloqueado (feat-126-06): nenhum agente mescla na principal. {motivo} {AVISO_COBERTURA}"


def avaliar_gh_merge(args, raiz):
    pedido = gh_merge_pedido(args)
    if pedido["admin"] or pedido["auto"]:
        return msg_mescla("`--admin` e `--auto` furam a proteção da principal.")
    if pedido["numero"] is None:
        return msg_mescla("o comando não diz o número do PR; use `gh pr merge <n> --merge|--squash "
                          "--match-head-commit <sha>` quando a exceção valer.")
    if pedido["metodo"] not in ("merge", "squash"):
        return msg_mescla("o método precisa ser explícito: `--merge` (spec sem-humano) ou `--squash` (feature liberada).")
    if not pedido["head"] or not RE_SHA.match(pedido["head"]):
        return msg_mescla("falta `--match-head-commit <sha>` com o HEAD revisado.")
    ok, motivo = consultar_mescla(raiz, pedido)
    if not ok:
        return msg_mescla(f"Só o dono mescla (consulta: {motivo}).")
    return None


RE_MERGE_LATERAL = re.compile(r"merge|git/refs|graphql|automerge", re.IGNORECASE)
PROGRAMAS_DE_REDE = {"curl", "wget", "http", "https", "xh", "httpie"}
PROGRAMAS_DE_PROCESSO = {"gh", "git", "az", "curl", "wget", "sh", "bash", "zsh", "dash", "ksh", "python", "python3", "node", "perl", "ruby"}
EXECUTORES = {"xargs", "parallel"}


def gh_grupo(tokens):
    """Se `tokens` for `gh [flags] <grupo> ...`, devolve (grupo, resto); senão None."""
    if not tokens or Path(tokens[0]).name.lower() not in ("gh", "gh.exe"):
        return None
    i = 1
    n = len(tokens)
    while i < n:
        t = tokens[i]
        if t in ("-R", "--repo", "--hostname"):
            i += 2
            continue
        if t.startswith("-"):
            i += 1
            continue
        break
    if i >= n:
        return None
    return tokens[i], tokens[i + 1 :]


def avaliar_lateral(tokens, raiz):
    """Caminhos laterais para mesclar ou mexer na principal. Devolve a mensagem de recusa ou None."""
    prog = Path(tokens[0]).name.lower()
    grupo = gh_grupo(tokens)
    if grupo is not None:
        nome, resto = grupo
        if nome == "alias":
            return msg_mescla("`gh alias` esconde o que o guard lê; defina o atalho fora do agente.")
        if nome == "api":
            metodo = ""
            for idx, a in enumerate(resto):
                if a in ("-X", "--method") and idx + 1 < len(resto):
                    metodo = resto[idx + 1].upper()
                elif a.startswith("--method="):
                    metodo = a.split("=", 1)[1].upper()
                elif a.startswith("-X") and len(a) > 2:
                    metodo = a[2:].upper()
            if metodo in ("PUT", "PATCH", "DELETE") and any(
                re.search(r"contents|branches|protection|rulesets|/git/", a, re.IGNORECASE) for a in resto
            ):
                return msg_mescla("`gh api` que escreve em contents, branches, proteção ou git; só o dono mexe na principal.")
            for a in resto:
                if RE_MERGE_LATERAL.search(a) or a == "--input" or a.startswith("@") or "=@" in a:
                    return msg_mescla("`gh api` que cita merge, refs, graphql ou lê o corpo de arquivo; só o dono mescla.")
    if prog in PROGRAMAS_DE_REDE:
        if any(RE_MERGE_LATERAL.search(a) or a.startswith("@") or "=@" in a for a in tokens[1:]):
            return msg_mescla("chamada de rede que cita merge, refs ou graphql; só o dono mescla.")
    if prog in EXECUTORES or (prog == "find" and any(a in ("-exec", "-execdir", "-ok", "-okdir") for a in tokens)):
        for a in tokens[1:]:
            if RE_MERGE_LATERAL.search(a) or Path(a).name.lower() in PROGRAMAS_DE_PROCESSO:
                return msg_mescla(f"`{prog}` com gh, git, az, curl, shell ou merge esconde o comando do guard.")
    if prog in ("git", "git.exe"):
        principais = None
        for nome_git in ("update-ref", "branch", "symbolic-ref"):
            args = git_subcomando(tokens, nome_git)
            if args is None:
                continue
            principais = principais_locais(raiz)
            for a in args:
                limpo_ = a[len("refs/heads/") :] if a.startswith("refs/heads/") else a
                if limpo_ in principais or limpo_ in {"origin/" + x for x in principais}:
                    if nome_git == "branch" and not any(
                        f in args for f in ("-f", "--force", "-M", "-m", "-D", "-d", "--move", "--delete", "-C", "-c", "--copy")
                    ):
                        continue
                    return msg_mescla(f"`git {nome_git}` mexe na ref da principal; só o dono avança a principal.")
    return None


def rodar_git(raiz, *args):
    """Saída do git em `raiz`, ou None quando falha."""
    try:
        r = subprocess.run(["git", "-C", str(raiz), *args], capture_output=True, text=True, timeout=10, check=False)
    except (OSError, subprocess.SubprocessError):
        return None
    return r.stdout.strip() if r.returncode == 0 else None


def principais_locais(raiz):
    """Nomes que valem como principal: `main` e a ref apontada por origin/HEAD, quando existe."""
    nomes = {"main", "master"}
    saida = rodar_git(raiz, "symbolic-ref", "--short", "refs/remotes/origin/HEAD")
    if saida and saida.startswith("origin/") and len(saida) > 7:
        nomes.add(saida[7:])
    return nomes


def branch_atual(raiz):
    """Branch atual, ou None quando não dá para ler (o chamador recusa)."""
    return rodar_git(raiz, "rev-parse", "--abbrev-ref", "HEAD") or None


def git_raiz(seg, tokens, raiz):
    """Diretório em que o git age: `-C <dir>` (cumulativo, relativo ao anterior). None quando
    --git-dir, --work-tree ou GIT_DIR/GIT_WORK_TREE tornam o alvo impossível de saber."""
    if any(t.startswith(("GIT_DIR=", "GIT_WORK_TREE=")) for t in seg):
        return None
    atual = Path(raiz)
    i = 1
    n = len(tokens)
    while i < n:
        t = tokens[i]
        if t == "-C":
            if i + 1 >= n:
                return None
            atual = atual / tokens[i + 1]
            i += 2
            continue
        if t in ("--git-dir", "--work-tree") or t.startswith(("--git-dir=", "--work-tree=")):
            return None
        if t in GIT_GLOBAIS_COM_VALOR:
            i += 2
            continue
        if t.startswith("-"):
            i += 1
            continue
        break
    return atual


def git_subcomando(tokens, nome):
    """Se `tokens` for `git ... <nome> ...`, devolve os argumentos do subcomando; senão None."""
    if not tokens or Path(tokens[0]).name.lower() not in ("git", "git.exe"):
        return None
    i = 1
    n = len(tokens)
    while i < n:
        t = tokens[i]
        if t in GIT_GLOBAIS_COM_VALOR:
            i += 2
            continue
        if t.startswith("-"):
            i += 1
            continue
        break
    if i >= n or tokens[i] != nome:
        return None
    return tokens[i + 1 :]


def push_vai_para_principal(args, raiz, atual_sim=None):
    """Diz se o `git push` pode atingir a principal: destino explícito, `--all`/`--mirror`, ou a
    branch atual quando é a principal ou não dá para ler."""
    principais = principais_locais(raiz)
    posicionais = []
    pular = False
    for a in args:
        if pular:
            pular = False
            continue
        if a in ("--all", "--mirror"):
            return True
        if a in GIT_PUSH_LONGAS_COM_VALOR:
            pular = True
            continue
        if a.startswith("-") and a != "-":
            if not a.startswith("--") and a.endswith("o"):
                pular = True
            continue
        posicionais.append(a)
    refspecs = posicionais[1:]  # o primeiro é o remoto
    if not refspecs:
        atual = atual_sim or branch_atual(raiz)
        if atual is None or atual in principais:
            return True
        if atual_sim:
            return False  # branch criada neste comando: ainda não tem upstream
        # push.default=upstream: a branch de feature pode ter a principal como upstream
        upstream = rodar_git(raiz, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{upstream}")
        return bool(upstream) and upstream.split("/", 1)[-1] in principais
    for ref in refspecs:
        destino = ref.lstrip("+")
        destino = destino.split(":", 1)[1] if ":" in destino else destino
        if destino in ("", "HEAD"):
            atual = atual_sim or branch_atual(raiz)
            if atual is None or atual in principais:
                return True
            continue
        if destino.startswith("refs/heads/"):
            destino = destino[len("refs/heads/") :]
        if destino in principais:
            return True
    return False


def merge_na_principal(args, raiz, atual_sim=None):
    """Diz se o `git merge` acontece com a principal em uso. `--ff-only` da própria ref remota passa."""
    atual = atual_sim or branch_atual(raiz)
    if atual is None:
        return True
    if atual not in principais_locais(raiz):
        return False
    posicionais = [a for a in args if not a.startswith("-")]
    return not ("--ff-only" in args and len(posicionais) == 1 and posicionais[0].startswith("origin/"))


def az_valor_op(args, opcoes):
    """Extrai os valores passados para qualquer flag em `opcoes` (ex.: ('--draft',))."""
    valores = []
    i = 0
    n = len(args)
    while i < n:
        a = args[i]
        if a == "--":
            break
        for op in opcoes:
            if a == op:
                if i + 1 < n and not args[i + 1].startswith("-"):
                    valores.append(args[i + 1].lower())
                    i += 1
                else:
                    valores.append("true")
                break
            if a.startswith(op + "="):
                valores.append(a.split("=", 1)[1].lower())
                break
        i += 1
    return valores


def extrair_subcomando_gh_pr(tokens):
    """Se `tokens` for uma chamada `gh ... pr <acao> ...`, devolve (acao, resto_args), senão None."""
    if not tokens:
        return None
    prog = Path(tokens[0]).name.lower()
    if prog not in ("gh", "gh.exe"):
        return None
    # Pula flags globais antes de `pr` (ex.: `gh -R owner/repo pr create ...`)
    i = 1
    n = len(tokens)
    while i < n:
        t = tokens[i]
        if t in ("-R", "--repo", "--hostname"):
            i += 2
            continue
        if t.startswith("-"):
            i += 1
            continue
        break
    if i >= n or tokens[i] != "pr":
        return None
    i += 1
    # Procura o subcomando de `gh pr` (create, ready, merge, etc.)
    acoes = {"create", "ready", "merge", "view", "list", "status", "checks", "checkout", "diff", "edit", "close", "reopen", "review", "comment", "lock", "unlock", "update-branch"}
    resto = tokens[i:]
    for idx, t in enumerate(resto):
        if t in acoes:
            return t, resto[:idx] + resto[idx + 1 :]
    return None


# Opções globais do git que consomem o argumento seguinte (ex.: `git -C dir push`).
GIT_GLOBAIS_COM_VALOR = {"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--exec-path", "--config-env"}
# Opções curtas do `git push` que consomem valor quando aparecem num grupo (ex.: `-o x`).
GIT_PUSH_CURTAS_COM_VALOR = set("o")


def git_push_args(tokens):
    """Se `tokens` for `git ... push ...`, devolve os argumentos do push; senão None."""
    return git_subcomando(tokens, "push")


# Opções longas do `git push` que consomem o argumento seguinte (o valor não é refspec).
GIT_PUSH_LONGAS_COM_VALOR = {"--push-option", "--repo", "--receive-pack", "--exec"}


def git_push_forcado(args):
    """Diz se os argumentos do `git push` pedem força: `--force`, `-f`, `--force-with-lease` ou
    refspec com `+` (ex.: `+feat/x`, `+HEAD:feat/x`)."""
    pular = False
    for a in args:
        if pular:
            pular = False
            continue
        if a == "--":
            break
        if a in ("--force", "--force-with-lease") or a.startswith("--force-with-lease="):
            return True
        if a in GIT_PUSH_LONGAS_COM_VALOR:
            pular = True
            continue
        if a.startswith("-") and not a.startswith("--"):
            for idx, c in enumerate(a[1:], start=1):
                if c == "f":
                    return True
                if c in GIT_PUSH_CURTAS_COM_VALOR:
                    pular = idx == len(a) - 1  # `-o valor`: o valor vem no argumento seguinte
                    break
            continue
        if a.startswith("+"):
            return True
    return False


def extrair_subcomando_az_pr(tokens):
    """Se `tokens` for `az repos pr <acao> ...`, devolve (acao, resto_args), senão None."""
    if not tokens:
        return None
    prog = Path(tokens[0]).name.lower()
    if prog not in ("az", "az.cmd", "az.exe"):
        return None
    if len(tokens) >= 4 and tokens[1] == "repos" and tokens[2] == "pr":
        return tokens[3], tokens[4:]
    return None


def avaliar_segmento(seg, veredito_ok, raiz=".", selo_ok=None, trocou=False, branch_sim=None):
    """Retorna None se permitido, ou mensagem de erro caso bloqueado."""
    tokens = desempacotar_wrappers(seg)
    if not tokens:
        return None

    lateral = avaliar_lateral(tokens, raiz)
    if lateral:
        return lateral

    gh_info = extrair_subcomando_gh_pr(tokens)
    if gh_info is not None:
        acao, args = gh_info
        if acao == "create":
            if not gh_tem_draft(args):
                return (
                    "bloqueado (RN-7): 'gh pr create' exige '--draft' (ou '-d'). "
                    f"Todo PR nasce em draft. {AVISO_COBERTURA}"
                )
            return None
        if acao == "merge":
            return avaliar_gh_merge(args, raiz)
        if acao == "edit" and any(a in ("-B", "--base") or a.startswith("--base=") or (a.startswith("-B") and len(a) > 2) for a in args):
            return msg_mescla("`gh pr edit --base` troca o destino do PR; só o dono retargeteia.")
        if acao == "ready":
            if not veredito_ok():
                return (
                    f"bloqueado (RN-7): 'gh pr {acao}' exige veredito 'conforme' válido para o SHA do HEAD atual. "
                    f"{AVISO_COBERTURA}"
                )
            if selo_ok is not None and not selo_ok():
                return MSG_SELO.format(cmd="gh pr ready") + f" {AVISO_COBERTURA}"
            return None
        return None

    push = git_push_args(tokens)
    if push is not None:
        if any("$" in a or "`" in a for a in push):
            return msg_mescla("`git push` com expansão (`$`, crase): o destino não dá para conferir.")
        if any(c in a for a in push if not a.startswith("-") for c in "*?[{"):
            return msg_mescla("`git push` com glob no refspec: o destino não dá para conferir.")
        if trocou:
            return msg_mescla("`git push` depois de `git checkout`/`switch`/`cd` no mesmo comando: a branch muda no meio.")
        raiz_git = git_raiz(seg, tokens, raiz)
        sim = branch_sim if raiz_git == Path(raiz) else None
        if raiz_git is None or push_vai_para_principal(push, raiz_git, sim):
            return msg_mescla("`git push` para a principal; o merge do PR é do dono.")
        if git_push_forcado(push) and selo_ok is not None and not selo_ok():
            return MSG_SELO.format(cmd="git push --force") + f" {AVISO_COBERTURA}"
        return None

    merge = git_subcomando(tokens, "merge")
    if merge is not None and trocou:
        return msg_mescla("`git merge` depois de `git checkout`/`switch`/`cd` no mesmo comando: a branch muda no meio.")
    if merge is not None:
        raiz_git = git_raiz(seg, tokens, raiz)
    if merge is not None and (raiz_git is None or merge_na_principal(merge, raiz_git, branch_sim if raiz_git == Path(raiz) else None)):
        return msg_mescla("`git merge` com a principal em uso; o merge é do dono (só `--ff-only origin/<principal>` passa).")

    az_info = extrair_subcomando_az_pr(tokens)
    if az_info is not None:
        acao, args = az_info
        if acao == "create":
            vals = az_valor_op(args, ("--draft",))
            if not vals or vals[-1] not in ("true", "1", "yes"):
                return (
                    "bloqueado (RN-7): 'az repos pr create' exige '--draft true'. "
                    f"Todo PR nasce em draft. {AVISO_COBERTURA}"
                )
            return None
        if acao == "update":
            draft_vals = az_valor_op(args, ("--draft",))
            status_vals = az_valor_op(args, ("--status",))
            sai_do_draft = any(v in ("false", "0", "no") for v in draft_vals)
            completa_pr = any(v == "completed" for v in status_vals)
            if completa_pr:
                return msg_mescla("`az repos pr update --status completed` completa o PR; só o dono mescla.")
            if sai_do_draft and not veredito_ok():
                return (
                    "bloqueado (RN-7): 'az repos pr update' para tirar de draft "
                    f"exige veredito 'conforme' válido para o SHA do HEAD atual. {AVISO_COBERTURA}"
                )
            if sai_do_draft and selo_ok is not None and not selo_ok():
                return MSG_SELO.format(cmd="az repos pr update") + f" {AVISO_COBERTURA}"
            return None
        return None

    return None


RE_PALAVRA_FORGE = re.compile(r"\.forge[^\s;|&<>()]*")
RE_GLOB_DO_NOME = re.compile(r"(merge-|liberad|forge-sdd/)[^\s;|&<>()]*[*?\[{$]")
RE_GLOB_NA_CONFIG = re.compile(r"(application support|\.config|appdata)[^;|&<>()]*[*?\[{$]|forge-[^\s/;|&<>()]*[*?\[{]")
RE_CD_FORGE = re.compile(r"\b(cd|pushd)\s+[^;&|]*\.forge")


def referencia_protegida(cmd):
    """Diz se o comando cita a liberação da mescla, a pasta `.forge/state` ou o segredo do dono. O texto é
    normalizado (aspas, barra invertida e crase saem) para `merge-""liberado` e afins não escaparem; glob,
    `$` ou chave dentro do caminho também recusam."""
    texto = re.sub(r"[\'\"\\`]", "", cmd).replace("\\", "/")
    baixo = texto.lower()
    if "merge-liberado" in baixo or "liberado.json" in baixo or "forge-sdd/segredo" in baixo:
        return True
    if "liberar-merge" in baixo or re.search(r"hook\s+spec-merge", baixo):
        return True
    if RE_GLOB_NA_CONFIG.search(baixo):
        return True
    if RE_GLOB_DO_NOME.search(baixo) or RE_CD_FORGE.search(baixo):
        return True
    for palavra in RE_PALAVRA_FORGE.findall(baixo):
        if "state" in palavra or any(c in palavra for c in "*?[{$"):
            return True
    return False


def caminho_protegido(caminho):
    """Diz se o caminho de uma ferramenta de arquivo (Edit, Write, MultiEdit, Read) é a liberação, a pasta
    `.forge/state` ou o segredo do dono; olha o caminho escrito e o resolvido (link simbólico)."""
    if not isinstance(caminho, str) or not caminho:
        return False
    tem_glob = any(g in caminho for g in "*?[{")
    for c in (caminho,) if tem_glob else (caminho, os.path.realpath(caminho)):
        norma = "/" + c.replace("\\", "/").lower().lstrip("/")
        if "/.forge/state" in norma or "merge-liberado" in norma or "forge-sdd/segredo" in norma:
            return True
        if any(g in norma for g in "*?[{") and any(m in norma for m in (".forge", "forge-", "merge-", "liberad", "segr", "/state")):
            return True
    return False


def destino_do_checkout(tokens):
    """Para `git checkout`/`switch`, devolve (muda, destino): `muda` é falso quando o comando não troca de branch
    (sem destino, ou só caminhos); `destino` é o nome literal ou None quando não dá para saber (`-`, `@{-1}`, `$`)."""
    for nome in ("checkout", "switch"):
        args = git_subcomando(tokens, nome)
        if args is None:
            continue
        destino = None
        i = 0
        while i < len(args):
            a = args[i]
            if a == "--":
                break
            if a in ("-b", "-B", "-c", "-C", "--orphan", "--create", "--force-create"):
                destino = args[i + 1] if i + 1 < len(args) else "-"
                break
            if a.startswith("-") and a != "-":
                i += 1
                continue
            destino = a
            break
        if destino is None:
            return False, None
        if destino == "-" or destino.startswith("@") or any(c in destino for c in "$`*?[{~"):
            return True, None
        return True, destino
    return False, None


def destino_do_cd(tokens):
    """Para `cd`/`pushd`/`popd`, devolve o destino literal ou None quando não dá para saber."""
    if Path(tokens[0]).name.lower() == "popd":
        return None
    alvos = [a for a in tokens[1:] if not a.startswith("-") or a == "-"]
    if len(alvos) != 1 or alvos[0] == "-" or any(c in alvos[0] for c in "$`*?[{~"):
        return None
    return alvos[0]


class EstadoDoComando:
    """Acompanha, segmento a segmento, o que um comando composto muda: o diretório (cd literal), a branch
    (checkout/switch literal para uma branch que não é a principal) e se algo ficou impossível de saber."""

    def __init__(self, raiz):
        self.raiz = Path(raiz)
        self.trocou = False
        self.branch = None

    def avanca(self, tokens):
        if not tokens:
            return
        if Path(tokens[0]).name.lower() in ("cd", "pushd", "popd"):
            destino = destino_do_cd(tokens)
            if destino is None:
                self.trocou = True
            else:
                self.raiz = self.raiz / destino
                self.branch = None
            return
        muda, destino = destino_do_checkout(tokens)
        if not muda:
            return
        if destino is None or destino in principais_locais(self.raiz) or destino.removeprefix("origin/") in principais_locais(self.raiz):
            self.trocou = True
        else:
            self.branch = destino


def avaliar_comando(cmd, raiz=".", veredito_arg=None, head_arg=None):
    """Avalia uma string de comando completa. Retorna (permitido: bool, motivo: str)."""
    if not isinstance(cmd, str):
        return False, "comando inválido"
    if "\x00" in cmd:
        return False, "bloqueado (SEG-01): byte nulo no comando"
    if referencia_protegida(cmd):
        return False, ("bloqueado (feat-126-06): a liberação da mescla e o segredo do dono (`forge liberar-merge <pr>`) "
                       f"não são tocados por comando de agente. {AVISO_COBERTURA}")

    cache_veredito = None

    cache_selo = None

    def selo_ok():
        nonlocal cache_selo
        if cache_selo is None:
            # O ci-local.sh é do projeto (no forge-sdd é específico de Go e não é entregue): sem ele não há selo a exigir.
            cache_selo = not (Path(raiz) / "scripts" / "ci-local.sh").is_file() or selo_local_valido(raiz, head_arg)
        return cache_selo

    def veredito_ok():
        nonlocal cache_veredito
        if cache_veredito is None:
            cache_veredito = tem_veredito_conforme(raiz, veredito_arg, head_arg)
        return cache_veredito

    segmentos = segmentar_comando(cmd)
    estado = EstadoDoComando(raiz)
    for seg in segmentos:
        motivo = avaliar_segmento(seg, veredito_ok, estado.raiz, selo_ok, estado.trocou, estado.branch)
        if motivo:
            return False, motivo
        estado.avanca(desempacotar_wrappers(seg))
    return True, ""


def comando_do_stdin():
    """Lê payload JSON do PreToolUse (Claude Code) via stdin e devolve (ok, comando_ou_erro)."""
    bruto = sys.stdin.read()
    if not bruto or not bruto.strip():
        return True, ""
    try:
        dados = json.loads(bruto)
    except ValueError as e:
        return False, f"payload JSON inválido no hook PreToolUse: {limpo(e)}"
    if not isinstance(dados, dict):
        return False, "payload do hook PreToolUse deve ser um objeto JSON"
    tool_input = dados.get("tool_input")
    if tool_input is None:
        return True, ""
    if not isinstance(tool_input, dict):
        return False, "tool_input inválido no payload do hook"
    chaves = ["file_path", "notebook_path", "path", "glob"]
    if dados.get("tool_name") == "Glob":
        chaves.append("pattern")  # no Glob o padrão escolhe arquivos; no Grep ele é o texto procurado
    for chave in chaves:
        if caminho_protegido(tool_input.get(chave)):
            return False, ("bloqueado (feat-126-06): a liberação da mescla e o segredo do dono não são lidos nem "
                           f"escritos por ferramenta de agente. {AVISO_COBERTURA}")
    cmd = tool_input.get("command", "")
    if cmd is None:
        return True, ""
    if not isinstance(cmd, str):
        return False, "tool_input.command deve ser string"
    return True, cmd


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--check", metavar="COMANDO", help="comando shell a validar")
    ap.add_argument("--hook", action="store_true", help="lê payload JSON do PreToolUse via stdin")
    ap.add_argument("--veredito", help="caminho de veredito JSON para validar ready/merge")
    ap.add_argument("--head", help="SHA do HEAD a conferir (padrão: git rev-parse HEAD)")
    ap.add_argument("--raiz", default=".", help="raiz do repositório (padrão: .)")
    try:
        a = ap.parse_args(argv)
    except SystemExit as e:
        return 2 if e.code else 0

    raiz_p = Path(a.raiz)
    if ".." in raiz_p.parts:
        print("erro: --raiz com '..' recusado", file=sys.stderr)
        return 2
    if a.veredito and ".." in Path(a.veredito).parts:
        print("erro: --veredito com '..' recusado", file=sys.stderr)
        return 2
    if a.head is not None and not RE_SHA.match(a.head.strip().lower()):
        print("erro: --head inválido (hex de 7 a 64)", file=sys.stderr)
        return 2

    if a.check is not None:
        cmd = a.check
    else:
        ok_in, cmd_ou_erro = comando_do_stdin()
        if not ok_in:
            print(f"pr_guard: {limpo(cmd_ou_erro)}", file=sys.stderr)
            return 2
        cmd = cmd_ou_erro

    ok, motivo = avaliar_comando(cmd, raiz=raiz_p.resolve(), veredito_arg=a.veredito, head_arg=a.head)
    if not ok:
        print(f"pr_guard: {limpo(motivo)}", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
