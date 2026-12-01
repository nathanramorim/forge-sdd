package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// runGc roda o gc em um projeto temporário, sem deixar flags para o próximo teste, e falha se o
// comando pedir confirmação quando ela não é esperada.
func runGc(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	flags := pipelineWorktreeGcCmd.Flags()
	require.NoError(t, flags.Set("dry-run", "false"))
	require.NoError(t, flags.Lookup("remover").Value.(pflag.SliceValue).Replace(nil))
	anterior := gcAskConfirm
	t.Cleanup(func() { gcAskConfirm = anterior })
	gcAskConfirm = func(string) (bool, error) {
		t.Error("o gc pediu confirmação")
		return false, nil
	}
	return runRoot(t, append([]string{"pipeline", "worktree", "gc", "--dir", dir}, args...)...)
}

func projetoComWorktrees(t *testing.T, rels ...string) string {
	t.Helper()
	dir := t.TempDir()
	testutil.InitRepo(t, dir, "main")
	for _, rel := range rels {
		path := filepath.Join(layout.Worktrees(dir), filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		testutil.Git(t, dir, "worktree", "add", "-q", "--detach", path, "HEAD")
	}
	return dir
}

func TestWorktreeGcRemoverSemTTY(t *testing.T) {
	dir := projetoComWorktrees(t, "um", "job/task", "fica", "travado")
	raiz := layout.Worktrees(dir)
	testutil.Git(t, dir, "worktree", "lock", filepath.Join(raiz, "travado"))

	out, err := runGc(t, dir, "--dry-run", "--remover", "um")
	require.NoError(t, err)
	assert.Contains(t, out, "[dry-run] removeria 3 worktree(s).")
	assert.DirExists(t, filepath.Join(raiz, "um"))

	out, err = runGc(t, dir, "--remover", "um", "--remover", "job/task")
	require.NoError(t, err)
	assert.Contains(t, out, "2 worktree(s) removido(s).")
	assert.NoDirExists(t, filepath.Join(raiz, "um"))
	assert.NoDirExists(t, filepath.Join(raiz, "job", "task"))
	assert.DirExists(t, filepath.Join(raiz, "fica"))

	out, err = runGc(t, dir, "--remover", "travado", "--remover", "../fora", "--remover", "fica")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "2 entrada(s) recusada(s) ou com falha")
	assert.Contains(t, out, `recusado: "travado" está protegido`)
	assert.Contains(t, out, `recusado: "../fora" não está na lista`)
	assert.DirExists(t, filepath.Join(raiz, "travado"))
	assert.NoDirExists(t, filepath.Join(raiz, "fica"), "as demais entradas seguem")
}

func TestWorktreeGcRemoverComFalhaOuListaVaziaTerminaEmErro(t *testing.T) {
	dir := projetoComWorktrees(t, "sujo")
	sujo := filepath.Join(layout.Worktrees(dir), "sujo")
	testutil.WriteFile(t, sujo, "novo.txt", "x")

	out, err := runGc(t, dir, "--remover", "sujo")
	require.Error(t, err)
	assert.Contains(t, out, "erro: remover sujo: ")
	assert.Contains(t, out, "0 worktree(s) removido(s).")
	assert.FileExists(t, filepath.Join(sujo, "novo.txt"))

	out, err = runGc(t, projetoComWorktrees(t), "--remover", "sujo")
	require.Error(t, err)
	assert.Contains(t, out, "nenhum worktree ocioso encontrado.")
	assert.Contains(t, out, "não está na lista")
}

func TestWorktreeGcListaUmNivelComoUmaEntrada(t *testing.T) {
	dir := projetoComWorktrees(t, "f50d-painel")
	path := filepath.Join(layout.Worktrees(dir), "f50d-painel")
	testutil.WriteFile(t, path, ".agents/regra.md", "x")
	testutil.WriteFile(t, path, "docs/guia.md", "x")
	testutil.WriteFile(t, dir, ".forge/runtime/worktrees/lixo/docs/nota.md", "x")

	out, err := runGc(t, dir, "--dry-run")

	require.NoError(t, err)
	assert.Contains(t, out, "1 worktree(s) encontrado(s):")
	assert.Contains(t, out, "  [pode remover] f50d-painel: job não encontrado no barramento (orphan)\n")
	assert.Equal(t, 1, strings.Count(out, "[pode remover]"))
	assert.NotContains(t, out, "lixo")
	assert.NotContains(t, out, "\u2014")
	assert.DirExists(t, path)
}
