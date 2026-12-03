package scripts

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
)

// feat-126-06: nenhum agente mescla na principal. O guard só libera `gh pr merge` quando a consulta
// `forge hook spec-merge` aprova; aqui o `forge` é um dublê no PATH, para o teste não depender do binário.

const headRevisado = "0123456789abcdef0123456789abcdef01234567"

// forgeFalso cria um `forge` que grava os argumentos em args.log e responde conforme o roteiro.
// Devolve o diretório do PATH e o caminho do log.
func forgeFalso(t *testing.T, roteiro string) (bin, log string) {
	t.Helper()
	bin = t.TempDir()
	log = filepath.Join(t.TempDir(), "args.log")
	script := "#!/bin/sh\necho \"$@\" >> " + log + "\n" + roteiro + "\n"
	if err := os.WriteFile(filepath.Join(bin, "forge"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin, log
}

// rodarComPATH roda o guard com um PATH controlado: o dublê (se houver) e o diretório do git.
func rodarComPATH(t *testing.T, bin, raiz, comando string) (string, int) {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 ausente")
	}
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git ausente")
	}
	dir, _ := os.Getwd()
	path := filepath.Dir(gitPath)
	if bin != "" {
		path = bin + string(os.PathListSeparator) + path
	}
	cmd := exec.Command(py, "-I", filepath.Join(dir, "pr_guard.py"), "--check", comando, "--raiz", raiz)
	cmd.Env = append(os.Environ(), "PATH="+path)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	rc := 0
	var ee *exec.ExitError
	if err := cmd.Run(); errors.As(err, &ee) {
		rc = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("falha ao executar: %v", err)
	}
	return out.String(), rc
}

func raizNaBranch(t *testing.T, branch string) string {
	t.Helper()
	raiz := t.TempDir()
	testutil.InitRepo(t, raiz, branch)
	return raiz
}

func lerLog(log string) string {
	b, _ := os.ReadFile(log)
	return string(b)
}

// TestPRGuardSemHumanoSoSpec: o guard libera o merge só quando a consulta aprova; consulta que nega,
// falha, responde lixo ou não existe recusa (TST-03).
func TestPRGuardSemHumanoSoSpec(t *testing.T) {
	raiz := raizNaBranch(t, "feat/x")
	spec := "gh pr merge 7 --merge --match-head-commit " + headRevisado
	feature := "gh pr merge 7 --squash --match-head-commit " + headRevisado

	t.Run("a consulta aprova e o guard libera, com o pedido exato", func(t *testing.T) {
		bin, log := forgeFalso(t, "echo spec-sem-humano")
		if out, rc := rodarComPATH(t, bin, raiz, spec); rc != 0 {
			t.Fatalf("a spec aprovada deveria passar: rc=%d %s", rc, out)
		}
		if got := lerLog(log); !strings.Contains(got, "hook spec-merge --pr 7 --metodo merge --head "+headRevisado) {
			t.Fatalf("a consulta recebeu o pedido errado: %q", got)
		}
		bin, log = forgeFalso(t, "echo liberacao-por-pr")
		if out, rc := rodarComPATH(t, bin, raiz, feature); rc != 0 {
			t.Fatalf("a feature liberada deveria passar: rc=%d %s", rc, out)
		}
		if got := lerLog(log); !strings.Contains(got, "--pr 7 --metodo squash --head "+headRevisado) {
			t.Fatalf("a consulta recebeu o pedido errado: %q", got)
		}
	})

	t.Run("a consulta que nega, falha, responde lixo ou não existe recusa", func(t *testing.T) {
		recusas := map[string]string{
			"nega":              "echo recusado >&2; exit 1",
			"falha":             "exit 127",
			"lixo com exit 0":   "echo talvez",
			"vazia com exit 0":  "true",
			"aprova mas exit 2": "echo spec-sem-humano; exit 2",
		}
		for nome, roteiro := range recusas {
			bin, _ := forgeFalso(t, roteiro)
			for _, c := range []string{spec, feature} {
				if out, rc := rodarComPATH(t, bin, raiz, c); rc == 0 {
					t.Fatalf("%s: %q deveria ser recusado: %s", nome, c, out)
				}
			}
		}
		for _, c := range []string{spec, feature} {
			if out, rc := rodarComPATH(t, "", raiz, c); rc == 0 {
				t.Fatalf("sem o binário forge, %q deveria ser recusado: %s", c, out)
			}
		}
	})

	t.Run("pedido incompleto ou furado nem chega à consulta", func(t *testing.T) {
		bin, log := forgeFalso(t, "echo spec-sem-humano")
		casos := []string{
			"gh pr merge",
			"gh pr merge --merge --match-head-commit " + headRevisado,
			"gh pr merge 7 --match-head-commit " + headRevisado,
			"gh pr merge 7 --merge",
			"gh pr merge 7 --merge --match-head-commit nao-e-sha",
			"gh pr merge 7 --rebase --match-head-commit " + headRevisado,
			"gh pr merge 7 --merge --squash --match-head-commit " + headRevisado,
			spec + " --admin",
			spec + " --auto",
			feature + " --admin",
			feature + " --auto",
			"gh pr merge 7 -sd --admin --match-head-commit " + headRevisado,
			"echo ok && gh pr merge 7",
			"bash -c '" + spec + " --auto'",
		}
		for _, c := range casos {
			if out, rc := rodarComPATH(t, bin, raiz, c); rc == 0 {
				t.Fatalf("%q deveria ser recusado: %s", c, out)
			}
		}
		if got := lerLog(log); got != "" {
			t.Fatalf("o pedido ruim não pode consultar a exceção: %q", got)
		}
	})
}

// A principal fica fechada para push, merge e conclusão de PR pelo az (feat-126-06).
func TestPRGuardFechaAPrincipal(t *testing.T) {
	naMain := raizNaBranch(t, "main")
	naFeature := raizNaBranch(t, "feat/x")

	recusadosEmQualquerBranch := []string{
		"git push origin main",
		"git push origin HEAD:main",
		"git push origin +feat/x:main",
		"git push origin :main",
		"git push origin refs/heads/main",
		"git push --all",
		"git push --mirror origin",
		"git -C . push origin main",
		"env GIT_TRACE=0 git push origin main",
		"az repos pr update --id 7 --status completed",
		"az repos pr update --id 7 --status=completed",
		"cat .forge/state/merge-liberado.json",
		"echo '{}' > .forge/state/merge-liberado.json",
	}
	for _, raiz := range []string{naMain, naFeature} {
		for _, c := range recusadosEmQualquerBranch {
			if out, rc := rodarComPATH(t, "", raiz, c); rc == 0 {
				t.Fatalf("%q deveria ser recusado: %s", c, out)
			}
		}
	}

	// Na principal, o push sem destino e o merge também recusam; o ff-only da ref remota passa.
	for _, c := range []string{"git push", "git push origin", "git push origin HEAD", "git merge feat/x", "git merge --no-ff feat/x", "git merge origin/main", "git merge --ff-only feat/x"} {
		if out, rc := rodarComPATH(t, "", naMain, c); rc == 0 {
			t.Fatalf("na principal %q deveria ser recusado: %s", c, out)
		}
	}
	for _, c := range []string{"git merge --ff-only origin/main"} {
		if out, rc := rodarComPATH(t, "", naMain, c); rc != 0 {
			t.Fatalf("na principal %q (ff-only da ref remota) deveria passar: %s", c, out)
		}
	}

	// Na branch de feature, o trabalho normal continua livre.
	for _, c := range []string{"git push", "git push -u origin feat/x", "git push origin HEAD", "git merge origin/main", "git merge main", "git log main"} {
		if out, rc := rodarComPATH(t, "", naFeature, c); rc != 0 {
			t.Fatalf("na feature %q deveria passar: rc=%d %s", c, rc, out)
		}
	}

	// Fora de um repositório a branch é ilegível: o que depende dela recusa.
	semRepo := t.TempDir()
	for _, c := range []string{"git push", "git merge feat/x"} {
		if out, rc := rodarComPATH(t, "", semRepo, c); rc == 0 {
			t.Fatalf("sem branch legível %q deveria ser recusado: %s", c, out)
		}
	}
}
