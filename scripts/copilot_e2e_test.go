package scripts

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func compilaForgeParaTeste(t *testing.T, destino string) string {
	t.Helper()
	raizRepo := filepath.Clean(filepath.Join(scriptsDir(t), ".."))
	bin := filepath.Join(destino, "forge-test")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/forge-sdd")
	cmd.Dir = raizRepo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("falha ao compilar forge para o teste: %v\n%s", err, out)
	}
	return bin
}

func TestCopilotE2EMontaProjetoNoTmp(t *testing.T) {
	raiz, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(raiz, "tmp")
	fora := filepath.Join(raiz, "fora")
	binDir := filepath.Join(raiz, "bin")
	fakePath := filepath.Join(raiz, "fakepath")
	for _, d := range []string{tmp, fora, binDir, fakePath} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(fora, "sentinela.txt"), []byte("intacto"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Armadilha: um binário `copilot` falso que grava se for chamado. Com --so-montar ele NUNCA pode rodar.
	copilotChamado := filepath.Join(raiz, "copilot-foi-chamado")
	fakeCopilot := filepath.Join(fakePath, "copilot")
	scriptFake := "#!/usr/bin/env bash\necho chamado > \"" + copilotChamado + "\"\nexit 99\n"
	if err := os.WriteFile(fakeCopilot, []byte(scriptFake), 0o755); err != nil {
		t.Fatal(err)
	}

	forgeBin := compilaForgeParaTeste(t, binDir)
	antesFora := fotografa(t, fora)

	tokenFalsoCopilot := "ghu_TOKEN_FALSO_COPILOT_NAO_GRAVAR_123456"
	tokenFalsoGH := "ghp_TOKEN_FALSO_GH_NAO_GRAVAR_654321"
	tokenFalsoGitHub := "github_pat_TOKEN_FALSO_GITHUB_987654"

	script := filepath.Join(scriptsDir(t), "copilot-e2e.sh")
	cmd := exec.Command("bash", script, "--forge", forgeBin, "--so-montar")
	cmd.Env = append(os.Environ(),
		"TMPDIR="+tmp,
		"PATH="+fakePath+string(os.PathListSeparator)+os.Getenv("PATH"),
		"COPILOT_GITHUB_TOKEN="+tokenFalsoCopilot,
		"GH_TOKEN="+tokenFalsoGH,
		"GITHUB_TOKEN="+tokenFalsoGitHub,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("copilot-e2e.sh --so-montar falhou: %v\n%s", err, out)
	}

	// 1. Não pode ter chamado o copilot em --so-montar.
	if _, err := os.Stat(copilotChamado); err == nil {
		t.Fatal("com --so-montar o script não pode invocar o binário copilot")
	}

	// 2. Não pode escrever fora do TMPDIR / t.TempDir().
	if !reflect.DeepEqual(antesFora, fotografa(t, fora)) {
		t.Fatal("o script escreveu fora do TMPDIR do teste")
	}

	// 3. Verifica projeto montado em $TMPDIR/forge-copilot-e2e/.
	saida := filepath.Join(tmp, "forge-copilot-e2e")
	ultimoBytes, err := os.ReadFile(filepath.Join(saida, "ultimo-projeto.txt"))
	if err != nil {
		t.Fatalf("ultimo-projeto.txt ausente: %v", err)
	}
	projeto := strings.TrimSpace(string(ultimoBytes))
	if !strings.HasPrefix(projeto, saida+string(filepath.Separator)) {
		t.Fatalf("projeto montado fora de %s: %s", saida, projeto)
	}
	for _, rel := range []string{
		"sdd/.sddrc",
		".forge/config/forge.json",
		"sdd/discovery/01-ola-copilot/queue.json",
		"sdd/discovery/01-ola-copilot/features/feat-01-01-ola.md",
	} {
		if _, err := os.Stat(filepath.Join(projeto, filepath.FromSlash(rel))); err != nil {
			t.Errorf("artefato esperado ausente no projeto montado (%s): %v", rel, err)
		}
	}

	// 4. Negativo (SEG-04 / SEG-05): nenhum token falso pode aparecer na saída nem em arquivo gravado.
	for _, tok := range []string{tokenFalsoCopilot, tokenFalsoGH, tokenFalsoGitHub} {
		if strings.Contains(string(out), tok) {
			t.Fatalf("a saída padrão/erro vazou um token do ambiente")
		}
	}
	err = filepath.WalkDir(saida, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		conteudo := string(b)
		for _, tok := range []string{tokenFalsoCopilot, tokenFalsoGH, tokenFalsoGitHub} {
			if strings.Contains(conteudo, tok) {
				t.Errorf("arquivo %s gravou o valor de um token do ambiente", p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// 5. Negativo: recusa --dir apontando para a raiz do repositório do forge.
	raizRepo := filepath.Clean(filepath.Join(scriptsDir(t), ".."))
	recusaCmd := exec.Command("bash", script, "--forge", forgeBin, "--dir", raizRepo, "--so-montar")
	recusaCmd.Env = append(os.Environ(), "TMPDIR="+tmp)
	recusaOut, recusaErr := recusaCmd.CombinedOutput()
	if recusaErr == nil || !strings.Contains(string(recusaOut), "recusado") {
		t.Fatalf("esperava recusa para --dir igual à raiz do repositório: err=%v out=%s", recusaErr, recusaOut)
	}
}
