package main

import (
	"os"
	"path/filepath"
	"testing"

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
