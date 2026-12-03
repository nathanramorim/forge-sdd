package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forge-sdd/cli/internal/pipeline"
)

func executaRaiz(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errb bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&errb)
	rootCmd.SetArgs(args)
	t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil) })
	err = rootCmd.Execute()
	return out.String(), errb.String(), err
}

// Sem terminal interativo o comando não grava a liberação: um agente não a cria sozinho (TST-03).
func TestLiberarMergeExigeTerminalENaoGravaSemEle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_PROJECT_DIR", dir)
	old := isInteractive
	t.Cleanup(func() { isInteractive = old })

	isInteractive = func() bool { return false }
	_, _, err := executaRaiz(t, "liberar-merge", "5")
	require.ErrorIs(t, err, pipeline.ErrLiberacaoSemTerminal)
	_, statErr := os.Stat(filepath.Join(dir, ".forge", "state", "merge-liberado.json"))
	assert.True(t, os.IsNotExist(statErr), "sem terminal nada é gravado")

	for _, ruim := range []string{"abc", "0", "-3", "5x"} {
		_, _, err := executaRaiz(t, "liberar-merge", ruim)
		assert.Error(t, err, ruim)
	}
	_, _, err = executaRaiz(t, "liberar-merge")
	assert.Error(t, err, "sem número de PR")

	// Com terminal, mas sem principal publicada nem GitHub: a liberação é recusada, nada é gravado.
	isInteractive = func() bool { return true }
	_, _, err = executaRaiz(t, "liberar-merge", "5")
	require.Error(t, err)
	_, statErr = os.Stat(filepath.Join(dir, ".forge", "state", "merge-liberado.json"))
	assert.True(t, os.IsNotExist(statErr))
}

// A consulta do guard recusa com código 1 e nada em stdout quando a exceção não vale.
func TestHookSpecMergeRecusaSemExcecao(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_PROJECT_DIR", dir)
	out, errOut, err := executaRaiz(t, "hook", "spec-merge", "--pr", "5", "--metodo", "merge", "--head", "0123456789abcdef0123456789abcdef01234567")
	var ec exitCoder
	require.True(t, errors.As(err, &ec), "erro inesperado: %v", err)
	assert.Equal(t, 1, ec.ExitCode())
	assert.Empty(t, out)
	assert.Contains(t, errOut, "mescla recusada")

	for _, args := range [][]string{
		{"hook", "spec-merge"},
		{"hook", "spec-merge", "--pr", "5", "--metodo", "merge", "--head", "abcdef1", "--admin"},
		{"hook", "spec-merge", "--pr", "5", "--metodo", "squash", "--head", "abcdef1", "--auto"},
		{"hook", "spec-merge", "--pr", "5", "--metodo", "rebase", "--head", "abcdef1"},
	} {
		out, _, err := executaRaiz(t, args...)
		require.Error(t, err, args)
		assert.Empty(t, out, args)
	}
}
