// Package testutil reúne auxiliares compartilhados pelos testes (DUP-05): repositório git
// temporário e escrita de arquivos. Não é usado em código de produção.
package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Git executa o git em dir com argv explícito e falha o teste se der erro. Devolve a saída.
func Git(t testing.TB, dir string, args ...string) string {
	t.Helper()
	full := append([]string{"-C", dir, "-c", "user.email=t@t", "-c", "user.name=t"}, args...)
	out, err := exec.Command("git", full...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// InitRepo cria um repositório em dir na branch indicada, com um commit vazio inicial.
func InitRepo(t testing.TB, dir, branch string) {
	t.Helper()
	Git(t, dir, "init", "-q", "-b", branch)
	Git(t, dir, "commit", "-q", "--allow-empty", "-m", "init")
}

// WriteFile grava content em root/rel criando as pastas necessárias.
func WriteFile(t testing.TB, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(p), err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
}

// ComitaNaPrincipal grava content em dir/rel e o comita na `main`, como o merge do dono faria. Cria
// o repositório se faltar. Com comOrigem, publica numa origin bare (a ref `origin/main` que o portão
// lê); sem ela, fica só a `main` local (VCS `nenhum`). Volta para a branch em que estava, com a
// árvore de trabalho intacta.
func ComitaNaPrincipal(t testing.TB, dir, rel, content string, comOrigem bool) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		InitRepo(t, dir, "main")
	}
	atual := strings.TrimSpace(Git(t, dir, "rev-parse", "--abbrev-ref", "HEAD"))
	if atual != "main" {
		Git(t, dir, "checkout", "-q", "main")
	}
	WriteFile(t, dir, rel, content)
	Git(t, dir, "add", "-f", "--", rel)
	Git(t, dir, "commit", "-q", "-m", "merge do dono: "+rel)
	if comOrigem {
		if _, err := exec.Command("git", "-C", dir, "remote", "get-url", "origin").Output(); err != nil {
			bare := t.TempDir()
			Git(t, bare, "init", "-q", "--bare", "-b", "main")
			Git(t, dir, "remote", "add", "origin", bare)
		}
		Git(t, dir, "push", "-q", "origin", "main")
	}
	if atual != "main" {
		Git(t, dir, "checkout", "-q", atual)
	}
}
