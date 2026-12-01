package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/licoes"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rodarLessons zera as flags globais do lessons antes de executar (o rootCmd é global).
func rodarLessons(t *testing.T, args ...string) (string, error) {
	t.Helper()
	for _, f := range []string{"rule", "pattern", "fix", "ref", "padrao"} {
		_ = lessonsAddCmd.Flags().Set(f, "")
	}
	_ = lessonsPadroesCmd.Flags().Set("rule", "")
	_ = lessonsPadroesCmd.Flags().Set("json", "false")
	return runRoot(t, args...)
}

// TestLessons_AddPadraoSemRuleFalha (fix-106-41a, TST-03): --padrao sem --rule não grava nada.
func TestLessons_AddPadraoSemRuleFalha(t *testing.T) {
	dir := t.TempDir()
	_, err := rodarLessons(t, "lessons", "add", "--dir", dir, "--padrao", "pr-fora-do-template", "--pattern", "p", "--fix", "f")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--padrao exige --rule")
	assert.NoFileExists(t, filepath.Join(dir, "sdd", "memory", "lessons.md"))
}

func TestLessons_AddPadraoGravaMarcaEPadroesLista(t *testing.T) {
	dir := t.TempDir()
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", "# Constituição\n- **FLX-07:** history\n")
	out, err := rodarLessons(t, "lessons", "add", "--dir", dir, "--rule", "FLX-07", "--padrao", "conflito-no-history",
		"--pattern", "rebase com conflito no history.md", "--fix", "mesclar em ordem", "--ref", "fix-97-02")
	require.NoError(t, err, out)
	data, err := os.ReadFile(filepath.Join(dir, "sdd", "memory", "licoes", "FLX-07.md"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "(fix-97-02) [FLX-07/conflito-no-history]")

	out, err = rodarLessons(t, "lessons", "padroes", "--dir", dir, "--json")
	require.NoError(t, err, out)
	var lista []licoes.Ocorrencia
	require.NoError(t, json.Unmarshal([]byte(out), &lista), out)
	require.Len(t, lista, 1)
	assert.Equal(t, "FLX-07/conflito-no-history", lista[0].Assinatura)
	assert.True(t, lista[0].Licao)

	out, err = rodarLessons(t, "lessons", "padroes", "--dir", dir, "--rule", "COD-02", "--json")
	require.NoError(t, err, out)
	assert.JSONEq(t, "[]", out)

	_, err = rodarLessons(t, "lessons", "add", "--dir", dir, "--rule", "FLX-07", "--padrao", "Com/Barra", "--pattern", "p", "--fix", "f")
	require.Error(t, err)
}
