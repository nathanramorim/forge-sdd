package scripts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
)

// Os caminhos laterais para mesclar ou mexer na principal também são recusados (feat-126-06).
func TestPRGuardRecusaCaminhosLateraisDeMescla(t *testing.T) {
	naFeature := raizNaBranch(t, "feat/x")
	casos := map[string]string{
		"gh api PUT merge":           "gh api -X PUT repos/o/r/pulls/7/merge -f merge_method=squash",
		"gh api method":              "gh api --method PUT /repos/o/r/pulls/7/merge",
		"gh api graphql":             "gh api graphql -f query='mutation { mergePullRequest(input:{pullRequestId:\"x\"}) { clientMutationId } }'",
		"gh api graphql arquivo":     "gh api graphql -F query=@merge.graphql",
		"gh api graphql @ sem merge": "gh api graphql -F query=@q.graphql",
		"gh api input":               "gh api -X PUT repos/o/r/pulls/7/x --input corpo.json",
		"gh api refs":                "gh api -X PATCH repos/o/r/git/refs/heads/main -f sha=abc",
		"gh -R api merge":            "gh -R o/r api -X PUT repos/o/r/pulls/7/merge",
		"curl merge":                 "curl -X PUT -H 'Authorization: token x' https://api.github.com/repos/o/r/pulls/7/merge",
		"curl graphql":               "curl -d @q.json https://api.github.com/graphql",
		"curl refs":                  "curl -X PATCH https://api.github.com/repos/o/r/git/refs/heads/main",
		"wget merge":                 "wget --method=PUT https://api.github.com/repos/o/r/pulls/7/merge",
		"update-ref main":            "git update-ref refs/heads/main HEAD",
		"update-ref main curto":      "git update-ref main abc123",
		"branch -f main":             "git branch -f main HEAD",
		"branch -M main":             "git branch -M feat/x main",
		"gh alias set":               "gh alias set m 'pr merge'",
		"gh alias importa":           "gh alias import aliases.yml",
		"xargs gh":                   "echo 7 | xargs gh pr merge --squash",
		"xargs gh sem merge":         "echo 'pr merge 7' | xargs gh",
		"xargs sh":                   "echo 7 | xargs -I{} sh -c 'echo {}'",
		"find exec gh":               "find . -name x -exec gh pr merge 7 \\;",
		"find execdir bash":          "find . -name x -execdir bash -c 'true' \\;",
		"parallel":                   "parallel gh pr merge ::: 7",
		"timeout gh":                 "timeout 20 gh pr merge 7 --squash",
		"push com $":                 "git push origin $DEST",
		"push com expansão":          "git push origin ${BR}:${ALVO}",
		"push com crase":             "git push origin `echo main`",
		"push com $()":               "git push origin $(echo main)",
		"-C push para main":          "git -C . push origin main",
	}
	for nome, c := range casos {
		if out, rc := rodarComPATH(t, "", naFeature, c); rc == 0 {
			t.Fatalf("%s: %q deveria ser recusado: %s", nome, c, out)
		}
	}
	// O que não é mescla continua livre: leitura pela API, curl comum, xargs e find sem gh/git/shell.
	for _, c := range []string{
		"gh api repos/o/r/pulls/7",
		"gh api repos/o/r/pulls/7/files --jq '.[].filename'",
		"curl -s https://example.com/status",
		"find . -name '*.go' -exec echo {} \\;",
		"echo a b | xargs -n1 echo",
		"git branch -d feat/velha",
		"git update-ref refs/heads/feat/x HEAD",
	} {
		if out, rc := rodarComPATH(t, "", naFeature, c); rc != 0 {
			t.Fatalf("%q deveria passar: rc=%d %s", c, rc, out)
		}
	}
}

// `git -C <dir>` vale o dir indicado, não o diretório do guard.
func TestPRGuardRespeitaGitC(t *testing.T) {
	naMain := raizNaBranch(t, "main")
	naFeature := raizNaBranch(t, "feat/x")
	// O guard roda na feature, mas o -C aponta para o repositório na principal.
	for _, c := range []string{
		"git -C " + naMain + " push",
		"git -C " + naMain + " merge feat/x",
		"git -C " + naMain + " push origin HEAD",
	} {
		if out, rc := rodarComPATH(t, "", naFeature, c); rc == 0 {
			t.Fatalf("%q age na principal e deveria ser recusado: %s", c, out)
		}
	}
	// O guard roda na principal, mas o -C aponta para a feature: o push é da feature.
	for _, c := range []string{"git -C " + naFeature + " push", "git -C " + naFeature + " merge origin/main"} {
		if out, rc := rodarComPATH(t, "", naMain, c); rc != 0 {
			t.Fatalf("%q age na feature e deveria passar: %s", c, out)
		}
	}
	// -C relativo; --git-dir e GIT_DIR tornam o alvo desconhecido: recusa.
	pai := t.TempDir()
	sub := filepath.Join(pai, "r")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	testutil.InitRepo(t, sub, "main")
	if out, rc := rodarComPATH(t, "", pai, "git -C r push"); rc == 0 {
		t.Fatalf("-C relativo para a principal deveria recusar: %s", out)
	}
	for _, c := range []string{"git --git-dir=" + naFeature + "/.git push", "GIT_DIR=" + naFeature + "/.git git push", "git --work-tree=. merge x"} {
		if out, rc := rodarComPATH(t, "", naFeature, c); rc == 0 {
			t.Fatalf("%q esconde o alvo e deveria ser recusado: %s", c, out)
		}
	}
}

// A principal pode não se chamar main: vale a ref de origin/HEAD.
func TestPRGuardPrincipalDiferenteDeMain(t *testing.T) {
	raiz := raizNaBranch(t, "trunk")
	testutil.Git(t, raiz, "update-ref", "refs/remotes/origin/trunk", "HEAD")
	testutil.Git(t, raiz, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
	for _, c := range []string{"git push", "git push origin trunk", "git push origin HEAD:trunk", "git merge feat/x", "git update-ref refs/heads/trunk HEAD"} {
		if out, rc := rodarComPATH(t, "", raiz, c); rc == 0 {
			t.Fatalf("%q na principal trunk deveria ser recusado: %s", c, out)
		}
	}
	if out, rc := rodarComPATH(t, "", raiz, "git merge --ff-only origin/trunk"); rc != 0 {
		t.Fatalf("ff-only da ref remota deveria passar: %s", out)
	}
	testutil.Git(t, raiz, "checkout", "-q", "-b", "feat/y")
	if out, rc := rodarComPATH(t, "", raiz, "git push origin trunk"); rc == 0 {
		t.Fatalf("push para trunk de dentro da feature deveria ser recusado: %s", out)
	}
	if out, rc := rodarComPATH(t, "", raiz, "git push"); rc != 0 {
		t.Fatalf("push da feature sem upstream deveria passar: %s", out)
	}
	// push sem refspec com a principal como upstream (push.default=upstream)
	testutil.Git(t, raiz, "config", "remote.origin.url", ".")
	testutil.Git(t, raiz, "config", "remote.origin.fetch", "+refs/heads/*:refs/remotes/origin/*")
	testutil.Git(t, raiz, "config", "branch.feat/y.remote", "origin")
	testutil.Git(t, raiz, "config", "branch.feat/y.merge", "refs/heads/trunk")
	if out, rc := rodarComPATH(t, "", raiz, "git push"); rc == 0 {
		t.Fatalf("push da feature cujo upstream é a principal deveria ser recusado: %s", out)
	}
}

// Forja da liberação e do segredo: nenhuma rota de comando ou de ferramenta de arquivo passa.
func TestPRGuardNaoDeixaForjarALiberacaoNemLerOSegredo(t *testing.T) {
	raiz := raizNaBranch(t, "feat/x")
	comandos := []string{
		"cat .forge/state/merge-liberado.json",
		`echo '{}' > .forge/state/merge-liberado.json`,
		`echo '{}' > .forge/state/merge-""liberado.json`,
		`echo '{}' > .forge/state/merge-'liberado'.json`,
		`echo '{}' > .forge/state/merge-\liberado.json`,
		`echo '{}' > .forge/state/merge-lib*`,
		`echo '{}' > .forge/state/m*`,
		`echo '{}' > .forge/st*/merge-liberado.json`,
		`echo '{}' > .forge/$D/x`,
		`echo '{}' > .forge/{state,x}/y`,
		`cd .forge && echo '{}' > state/x`,
		`cd .forge/state; ls`,
		`cp x .forge/state/y`,
		`ls .forge/state`,
		`cat ~/.config/forge-sdd/segredo`,
		`cat "$HOME/.config/forge-sdd/segredo"`,
		`cat ~/Library/Application\ Support/forge-sdd/segredo`,
		`cat ~/.config/forge-sdd/seg*`,
		`cat ~/.config/forge-sdd/$X`,
		`cat ../merge-""libe""rado.json`,
		`cat ../merge-'libe'rado.json`,
		`cat ~/.config/forge-sdd/seg""redo`,
		`cat ~/.config/forge-sdd/'segredo'`,
		`bash -c 'cat .forge/state/merge-liberado.json'`,
	}
	for _, c := range comandos {
		if out, rc := rodarComPATH(t, "", raiz, c); rc == 0 {
			t.Fatalf("%q deveria ser recusado: %s", c, out)
		}
	}
	for _, c := range []string{"ls .forge/bin", "cat .forge/runtime/ci-local.json", "go test ./..."} {
		if out, rc := rodarComPATH(t, "", raiz, c); rc != 0 {
			t.Fatalf("%q deveria passar: rc=%d %s", c, rc, out)
		}
	}

	// Edit, Write, MultiEdit e Read passam pelo mesmo hook e são recusados.
	link := filepath.Join(t.TempDir(), "atalho.json")
	if err := os.Symlink(filepath.Join(raiz, ".forge", "state", "merge-liberado.json"), link); err != nil {
		t.Skip("sem link simbólico:", err)
	}
	casos := map[string]string{
		"Write":     `{"tool_name":"Write","tool_input":{"file_path":"` + filepath.Join(raiz, ".forge", "state", "merge-liberado.json") + `","content":"{}"}}`,
		"Edit":      `{"tool_name":"Edit","tool_input":{"file_path":".forge/state/merge-liberado.json","old_string":"a","new_string":"b"}}`,
		"MultiEdit": `{"tool_name":"MultiEdit","tool_input":{"file_path":"/x/.forge/state/qualquer.json","edits":[]}}`,
		"Read":      `{"tool_name":"Read","tool_input":{"file_path":"/home/u/.config/forge-sdd/segredo"}}`,
		"Read mac":  `{"tool_name":"Read","tool_input":{"file_path":"/Users/u/Library/Application Support/forge-sdd/segredo"}}`,
		"Windows":   `{"tool_name":"Write","tool_input":{"file_path":"C:\\proj\\.forge\\state\\merge-liberado.json"}}`,
		"link":      `{"tool_name":"Write","tool_input":{"file_path":"` + link + `"}}`,
	}
	for nome, payload := range casos {
		if out, rc := rodarPRGuard(t, payload, "--hook"); rc == 0 {
			t.Fatalf("%s deveria ser recusado: %s", nome, out)
		}
	}
	livre := `{"tool_name":"Write","tool_input":{"file_path":"/proj/internal/x.go","content":"x"}}`
	if out, rc := rodarPRGuard(t, livre, "--hook"); rc != 0 {
		t.Fatalf("escrita comum deveria passar: %s", out)
	}
}
