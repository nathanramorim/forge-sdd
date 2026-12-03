package scripts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
)

// A branch é lida uma vez: merge ou push depois de trocar de branch ou de diretório no mesmo comando é recusado.
func TestPRGuardRecusaCadeiaQueTrocaDeBranch(t *testing.T) {
	naFeature := raizNaBranch(t, "feat/x")
	for _, c := range []string{
		"git checkout main && git merge feat/x && git push",
		"git switch main; git merge feat/x; git push origin HEAD",
		"git checkout main && git push",
		"git checkout -B main origin/main && git merge feat/x",
		"git -C . checkout main && git push",
		"git checkout main\ngit merge feat/x",
		"cd ../principal && git push",
		"pushd ../principal && git merge feat/x",
		"bash -c 'git checkout main && git push'",
		"git checkout main || true; git push",
		"git checkout feat/x && git push origin HEAD:main",
		"git checkout - && git push",
		"git switch - && git merge feat/x",
		"git checkout @{-1} && git push",
		"git checkout $BR && git push",
		"git switch master; git push",
	} {
		if out, rc := rodarComPATH(t, "", naFeature, c); rc == 0 {
			t.Fatalf("%q deveria ser recusado: %s", c, out)
		}
	}
	for _, c := range []string{
		"git checkout -b feat/z",
		"git switch feat/y",
		"git fetch origin && git rebase origin/main && git push --force-with-lease",
		"git checkout -b feat/x && git push -u origin feat/x",
		"git switch feat/y && git push",
		"git switch -c feat/y && git push",
		"git checkout -b f && git commit -am x && git push",
		"git checkout feat/outra && git push origin feat/outra",
		"git checkout feat/x -- arquivo.go && git push",
	} {
		if out, rc := rodarComPATH(t, "", naFeature, c); rc != 0 {
			t.Fatalf("%q deveria passar: rc=%d %s", c, rc, out)
		}
	}
	// cd literal: os segmentos seguintes valem no diretório de destino.
	pai := t.TempDir()
	wt := filepath.Join(pai, "wt")
	principal := filepath.Join(pai, "principal")
	for nome, branch := range map[string]string{"wt": "feat/x", "principal": "main"} {
		d := filepath.Join(pai, nome)
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
		testutil.InitRepo(t, d, branch)
	}
	if out, rc := rodarComPATH(t, "", wt, "cd ../wt && git push origin feat/x"); rc != 0 {
		t.Fatalf("cd literal para a feature deveria passar: %s", out)
	}
	if out, rc := rodarComPATH(t, "", wt, "cd ../wt && git push"); rc != 0 {
		t.Fatalf("cd literal para a feature, push sem refspec, deveria passar: %s", out)
	}
	for _, c := range []string{"cd ../principal && git push", "cd ../principal && git merge feat/x", "pushd " + principal + " && git push", "cd .. && cd principal && git push origin HEAD"} {
		if out, rc := rodarComPATH(t, "", wt, c); rc == 0 {
			t.Fatalf("%q vai à principal e deveria ser recusado: %s", c, out)
		}
	}
	for _, c := range []string{"cd - && git push", "cd && git push", "cd $D && git push", "cd ~/x && git push", "popd && git push"} {
		if out, rc := rodarComPATH(t, "", wt, c); rc == 0 {
			t.Fatalf("%q tem destino que não dá para saber e deveria ser recusado: %s", c, out)
		}
	}
	// A principal da raiz atual vale depois do cd: da principal para a feature, passa.
	if out, rc := rodarComPATH(t, "", principal, "cd ../wt && git push"); rc != 0 {
		t.Fatalf("cd da principal para a feature deveria passar: %s", out)
	}
}

// Quem libera a mescla é o dono, fora do agente: o guard recusa qualquer comando que cite o comando ou a consulta.
func TestPRGuardRecusaCitarLiberarMergeEAConsulta(t *testing.T) {
	raiz := raizNaBranch(t, "feat/x")
	for _, c := range []string{
		"forge liberar-merge 7",
		"script -q /dev/null forge liberar-merge 7",
		`python3 -c "import pty; pty.spawn(['forge','liberar-merge','7'])"`,
		`python3 -c "import pty; pty.spawn(['forge','liberar-""merge','7'])"`,
		"forge liberar-'merge' 7",
		"forge hook spec-merge --pr 7 --metodo squash --head abc1234",
		"forge hook   spec-merge --pr 7",
		"expect -c 'spawn forge liberar-merge 7'",
	} {
		if out, rc := rodarComPATH(t, "", raiz, c); rc == 0 {
			t.Fatalf("%q deveria ser recusado: %s", c, out)
		}
	}
}

// Grep, Glob e NotebookEdit passam pelo mesmo hook; `?` e glob no nome do segredo também recusam.
func TestPRGuardCobreGrepGlobENotebookESegredoComGlob(t *testing.T) {
	raiz := raizNaBranch(t, "feat/x")
	for _, c := range []string{
		"cat ~/.config/forge-sd?/segredo",
		"cat ~/.config/forge-sdd/segred?",
		"cat ~/.config/*/segredo",
		"cat ~/.config/forge-*/seg*",
		`cat ~/Library/Application\ Support/*/segredo`,
		"cat $XDG_CONFIG_HOME/forge-sdd/segredo",
		"cat /home/u/.config/forge-s?d/s*",
	} {
		if out, rc := rodarComPATH(t, "", raiz, c); rc == 0 {
			t.Fatalf("%q deveria ser recusado: %s", c, out)
		}
	}
	casos := map[string]string{
		"Grep path estado":      `{"tool_name":"Grep","tool_input":{"pattern":"mac","path":"/p/.forge/state"}}`,
		"Grep path segredo":     `{"tool_name":"Grep","tool_input":{"pattern":".","path":"/home/u/.config/forge-sdd/segredo"}}`,
		"Grep glob":             `{"tool_name":"Grep","tool_input":{"pattern":"mac","glob":"**/merge-lib*"}}`,
		"Grep glob com ?":       `{"tool_name":"Grep","tool_input":{"pattern":"x","path":"/home/u/.config/forge-sd?"}}`,
		"Glob padrão":           `{"tool_name":"Glob","tool_input":{"pattern":"**/merge-lib*"}}`,
		"Glob padrão estado":    `{"tool_name":"Glob","tool_input":{"pattern":".forge/st*/*"}}`,
		"Glob padrão segredo":   `{"tool_name":"Glob","tool_input":{"pattern":"/home/u/.config/forge-sd?/seg*"}}`,
		"Glob path":             `{"tool_name":"Glob","tool_input":{"pattern":"*","path":"/p/.forge/state"}}`,
		"NotebookEdit":          `{"tool_name":"NotebookEdit","tool_input":{"notebook_path":"/p/.forge/state/x.ipynb","new_source":"x"}}`,
		"Read com glob no nome": `{"tool_name":"Read","tool_input":{"file_path":"/home/u/.config/forge-s?d/segredo"}}`,
	}
	for nome, payload := range casos {
		if out, rc := rodarPRGuard(t, payload, "--hook"); rc == 0 {
			t.Fatalf("%s deveria ser recusado: %s", nome, out)
		}
	}
	livres := map[string]string{
		"Grep de texto comum":      `{"tool_name":"Grep","tool_input":{"pattern":"liberar-merge","path":"/p/internal"}}`,
		"Glob de código":           `{"tool_name":"Glob","tool_input":{"pattern":"**/*.go"}}`,
		"NotebookEdit comum":       `{"tool_name":"NotebookEdit","tool_input":{"notebook_path":"/p/a.ipynb","new_source":"x"}}`,
		"Read de outro .forge dir": `{"tool_name":"Read","tool_input":{"file_path":"/p/.forge/runtime/ci-local.json"}}`,
	}
	for nome, payload := range livres {
		if out, rc := rodarPRGuard(t, payload, "--hook"); rc != 0 {
			t.Fatalf("%s deveria passar: rc=%d %s", nome, rc, out)
		}
	}
}

// As rotas óbvias que sobraram: escrita por API em contents e proteção, push com glob, troca de base,
// graphql e wrappers de execução.
func TestPRGuardRecusaRotasObviasRestantes(t *testing.T) {
	raiz := raizNaBranch(t, "feat/x")
	for nome, c := range map[string]string{
		"api PUT contents":       "gh api -X PUT repos/o/r/contents/README.md -f message=x -f content=eA==",
		"api DELETE branch":      "gh api --method DELETE repos/o/r/branches/main/protection",
		"api PATCH protection":   "gh api -XPATCH repos/o/r/branches/main/protection/required_status_checks -f strict=false",
		"api method=":            "gh api --method=PUT repos/o/r/contents/x",
		"api rulesets":           "gh api -X DELETE repos/o/r/rulesets/12",
		"push glob":              "git push origin 'refs/heads/*:refs/heads/*'",
		"push glob de feature":   "git push origin 'feat/*'",
		"push glob colchete":     "git push origin 'refs/heads/mai[n]'",
		"pr edit base":           "gh pr edit 7 --base main",
		"pr edit base curto":     "gh pr edit 7 -B main",
		"pr edit base=":          "gh pr edit 7 --base=main",
		"exec gh":                "exec gh pr merge 7 --squash",
		"stdbuf":                 "stdbuf -oL gh pr merge 7 --squash",
		"setsid":                 "setsid gh pr merge 7 --squash",
		"watch":                  "watch gh pr merge 7 --squash",
		"watch -n":               "watch -n 5 gh pr merge 7 --squash",
		"script -c":              "script -qc 'gh pr merge 7 --squash' /dev/null",
		"graphql sem merge":      "gh api graphql -f query='{ viewer { login } }'",
		"curl graphql inline":    `curl -d '{"query":"x"}' https://api.github.com/graphql`,
		"exec push na principal": "exec git push origin main",
	} {
		if out, rc := rodarComPATH(t, "", raiz, c); rc == 0 {
			t.Fatalf("%s: %q deveria ser recusado: %s", nome, c, out)
		}
	}
	for _, c := range []string{
		"gh api repos/o/r/contents/README.md",
		"gh api -X GET repos/o/r/branches/main",
		"gh pr edit 7 --title novo",
		"setsid sleep 1",
		"watch -n 5 date",
	} {
		if out, rc := rodarComPATH(t, "", raiz, c); rc != 0 {
			t.Fatalf("%q deveria passar: rc=%d %s", c, rc, out)
		}
	}
}
