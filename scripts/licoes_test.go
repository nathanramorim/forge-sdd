package scripts

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func rodarLicoes(t *testing.T, args ...string) (string, int) {
	t.Helper()
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 ausente: teste do script não roda")
	}
	dir, _ := os.Getwd()
	cmd := exec.Command(py, append([]string{"-I", filepath.Join(dir, "licoes.py")}, args...)...)
	cmd.Dir = filepath.Dir(dir)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err = cmd.Run()
	rc := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		rc = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("falha ao executar: %v", err)
	}
	return out.String(), rc
}

func TestLicoesRuleExistenteImprimeCOD02(t *testing.T) {
	out, rc := rodarLicoes(t, "--rule", "COD-02")
	if rc != 0 || !strings.Contains(out, "COD-02") {
		t.Fatalf("esperava rc=0 contendo COD-02; rc=%d out=%s", rc, out)
	}
}

func TestLicoesMigradasDUP10EFLX04(t *testing.T) {
	out, rc := rodarLicoes(t, "--rule", "DUP-10,FLX-04")
	if rc != 0 || !strings.Contains(out, "DUP-10") || !strings.Contains(out, "FLX-04") {
		t.Fatalf("esperava lições migradas DUP-10 e FLX-04; rc=%d out=%s", rc, out)
	}
}

func TestLicoesRuleInexistenteRecusada(t *testing.T) {
	out, rc := rodarLicoes(t, "--rule", "ZZZ-99")
	if rc == 0 || !strings.Contains(out, "ZZZ-99") {
		t.Fatalf("esperava falha citando ZZZ-99; rc=%d out=%s", rc, out)
	}
}

// TestLicoesPyLeMarcaDeAssinatura (fix-106-41a): o script lê a marca [<regra>/<padrao>] gravada
// pelo Go e a mantém ao regravar o arquivo, mesmo numa entrada longa que ele corta.
func TestLicoesPyLeMarcaDeAssinatura(t *testing.T) {
	raiz := t.TempDir()
	const marca = "[FLX-03/pr-fora-do-template]"
	escrever := func(rel, conteudo string) {
		p := filepath.Join(raiz, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(conteudo), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escrever("sdd/memory/constitution.md", "# Constituição\n- **FLX-03:** PR no template\n")
	longa := "- " + strings.Repeat("corpo do PR fora do template ", 20) + "→ seguir o template (ref) " + marca
	escrever("sdd/memory/licoes/FLX-03.md", "# Lições Aprendidas — FLX-03\n\n"+longa+"\n")

	out, rc := rodarLicoes(t, "--rule", "FLX-03", "--dir", raiz)
	if rc != 0 || !strings.Contains(out, marca) {
		t.Fatalf("a leitura deve mostrar a marca; rc=%d out=%s", rc, out)
	}
	out, rc = rodarLicoes(t, "--add", "--rule", "FLX-03", "--pattern", "outra", "--fix", "correção", "--dir", raiz)
	if rc != 0 {
		t.Fatalf("--add falhou: rc=%d out=%s", rc, out)
	}
	data, err := os.ReadFile(filepath.Join(raiz, "sdd", "memory", "licoes", "FLX-03.md"))
	if err != nil {
		t.Fatal(err)
	}
	linhas := strings.Split(strings.TrimSpace(string(data)), "\n")
	if got := linhas[len(linhas)-1]; !strings.HasSuffix(got, " "+marca) || len(got) > 400+len("…") {
		t.Fatalf("a entrada marcada perdeu a marca ao ser regravada: %q", got)
	}
	if !strings.Contains(string(data), "- outra → correção") || strings.Count(string(data), marca) != 1 {
		t.Fatalf("conteúdo inesperado: %s", data)
	}
}

func TestLicoesRecusaPathTraversalEControle(t *testing.T) {
	_, rc := rodarLicoes(t, "--dir", "../outro", "--rule", "COD-02")
	if rc == 0 {
		t.Fatalf("esperava recusa para --dir com ..")
	}
	_, rc = rodarLicoes(t, "--rule", "../COD-02")
	if rc == 0 {
		t.Fatalf("esperava recusa para --rule com ..")
	}
}
