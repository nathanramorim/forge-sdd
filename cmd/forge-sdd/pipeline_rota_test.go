package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func projetoComAgentes(t *testing.T, nomes ...string) string {
	t.Helper()
	dir := t.TempDir()
	ag := filepath.Join(dir, ".claude", "agents")
	require.NoError(t, os.MkdirAll(ag, 0o755))
	for _, n := range nomes {
		require.NoError(t, os.WriteFile(filepath.Join(ag, n+".md"), []byte("# "+n), 0o644))
	}
	return dir
}

func TestPipelineRotaMostraARota(t *testing.T) {
	dir := projetoComAgentes(t, "builder")
	out, err := runRoot(t, "pipeline", "rota", "--dir", dir, "--intencao", "implementar", "--json")
	require.NoError(t, err)
	assert.Contains(t, out, `"papel": "builder"`)
	assert.Contains(t, out, `"isolamento": "worktree-da-feature"`)
}

func TestPipelineRotaRecusaIntencaoDesconhecida(t *testing.T) {
	dir := projetoComAgentes(t, "builder")
	for _, i := range []string{"mesclar", "implementar; id", ""} {
		out, err := runRoot(t, "pipeline", "rota", "--dir", dir, "--intencao", i)
		require.Error(t, err, "%q", i)
		assert.NotContains(t, out, "papel:")
	}
	// Papel ausente de .claude/agents também sai com erro.
	_, err := runRoot(t, "pipeline", "rota", "--dir", projetoComAgentes(t), "--intencao", "implementar")
	require.Error(t, err)
}
