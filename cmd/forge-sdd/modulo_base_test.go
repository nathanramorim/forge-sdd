package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	constNenhum = "| Módulos permitidos | nenhum |\n"
	constQuadro = "| Módulos permitidos | quadro |\n"
)

func escreveConst(t *testing.T, dir, txt string) {
	t.Helper()
	p := filepath.Join(dir, "sdd", "memory", "constitution.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
	require.NoError(t, os.WriteFile(p, []byte(txt), 0o644))
}

// repoComOrigem cria um repositório real com origin (bare) e `main` publicada com a Constituição
// dada. Devolve o diretório de trabalho.
func repoComOrigem(t *testing.T, constMain string) string {
	t.Helper()
	bare := t.TempDir()
	gitT(t, bare, "init", "-q", "--bare", "-b", "main")
	dir := t.TempDir()
	gitT(t, dir, "init", "-q", "-b", "main")
	escreveConst(t, dir, constMain)
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-q", "-m", "base")
	gitT(t, dir, "remote", "add", "origin", bare)
	gitT(t, dir, "push", "-q", "-u", "origin", "main")
	return dir
}

// ativosReais usa as leituras reais da Constituição (local e git) com a pasta de módulos injetada.
func ativosReais(dir string) []modulo.Ativo { return modulo.Ativos(dir, withRaiz(depsModulos())) }

func withRaiz(d modulo.Deps) modulo.Deps { d.Raiz = moduloRaiz; return d }

func TestBaseDaConstituicaoVemDaPrincipalNaoDaArvore(t *testing.T) {
	moduloAutorizadoTeste(t, "quadro", true)

	// Controle: principal publicada lista o módulo, a árvore também: o módulo é ativo.
	ok := repoComOrigem(t, constQuadro)
	assert.Len(t, ativosReais(ok), 1, "controle: sem ele o teste seria vazio")

	// Principal sem módulo; uma branch local libera o módulo e a árvore aponta base_branch para ela.
	dir := repoComOrigem(t, constNenhum)
	gitT(t, dir, "checkout", "-q", "-b", "feat/x")
	escreveConst(t, dir, constQuadro)
	forgeJSON := filepath.Join(dir, ".forge", "config", "forge.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(forgeJSON), 0o755))
	require.NoError(t, os.WriteFile(forgeJSON, []byte(`{"base_branch":"feat/x"}`), 0o644))
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-q", "-m", "libera módulo na branch")
	assert.Empty(t, ativosReais(dir), "base_branch da árvore não escolhe a base")

	// Nem com a feat/x publicada em origin: o forge.json que vale é o da principal.
	gitT(t, dir, "push", "-q", "origin", "feat/x")
	assert.Empty(t, ativosReais(dir))
}

func TestSemOrigemDaPrincipalNaoCaiNaBranchLocal(t *testing.T) {
	moduloAutorizadoTeste(t, "quadro", true)
	dir := t.TempDir()
	gitT(t, dir, "init", "-q", "-b", "main")
	escreveConst(t, dir, constQuadro) // `main` local lista o módulo, mas não há origin/main
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-q", "-m", "base")
	_, ok := lerConstituicaoBase(dir)
	assert.Error(t, ok, "sem refs/remotes/origin/<base> não há leitura da principal")
	assert.Empty(t, ativosReais(dir))
}

func TestReservadosNaoViramComandoDeModulo(t *testing.T) {
	for _, nome := range []string{"help", "completion", "__complete", "modulo"} {
		assert.True(t, existe(rootCmd, nome), nome)
	}
}

func TestTituloDeAutorizacaoAvisaDoGHToken(t *testing.T) {
	com := tituloAutorizacao(modulo.Resumo{Nome: "q", Versao: "1.0.0", RecebeGHToken: true})
	assert.Contains(t, com, "este módulo receberá o seu GH_TOKEN")
	sem := tituloAutorizacao(modulo.Resumo{Nome: "q", Versao: "1.0.0"})
	assert.NotContains(t, sem, "GH_TOKEN")
}

func TestLinkSimbolicoComoConstituicaoDaPrincipalNaoLibera(t *testing.T) {
	moduloAutorizadoTeste(t, "quadro", true)
	bare := t.TempDir()
	gitT(t, bare, "init", "-q", "--bare", "-b", "main")
	dir := t.TempDir()
	gitT(t, dir, "init", "-q", "-b", "main")
	// O alvo do link é, ele mesmo, um texto que parece o campo: se o link fosse lido como arquivo
	// o módulo seria liberado (modo 120000 tem de ser recusado).
	caminho := filepath.Join(dir, "sdd", "memory", "constitution.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(caminho), 0o755))
	require.NoError(t, os.Symlink("| Módulos permitidos | quadro |", caminho))
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-q", "-m", "link")
	gitT(t, dir, "remote", "add", "origin", bare)
	gitT(t, dir, "push", "-q", "-u", "origin", "main")
	// A árvore tem um arquivo comum que lista o módulo (passa o filtro barato).
	require.NoError(t, os.Remove(caminho))
	escreveConst(t, dir, constQuadro)

	_, err := lerConstituicaoBase(dir)
	assert.Error(t, err)
	assert.Empty(t, ativosReais(dir))
}

func TestHelpNaoFazFetch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("wrapper sh")
	}
	moduloAutorizadoTeste(t, "quadro", true)
	dir := repoComOrigem(t, constQuadro)
	real, err := exec.LookPath("git")
	require.NoError(t, err)
	log := filepath.Join(t.TempDir(), "git.log")
	bin := t.TempDir()
	script := "#!/bin/sh\necho \"$@\" >> '" + log + "'\nexec '" + real + "' \"$@\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	assert.Len(t, ativosReais(dir), 1)
	dados, _ := os.ReadFile(log)
	assert.NotEmpty(t, dados, "o wrapper enxerga as chamadas ao git")
	assert.NotContains(t, string(dados), "fetch", "o --help não faz rede")

	// Controle: com atualizar=true o fetch aparece no log.
	_, ok := gate.ArquivoDaPrincipal(dir, "sdd/memory/constitution.md", true)
	require.True(t, ok)
	dados, _ = os.ReadFile(log)
	assert.True(t, strings.Contains(string(dados), "fetch"))
}
