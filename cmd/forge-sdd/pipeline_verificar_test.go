package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func codigoDeSaida(err error) int {
	var ec exitCoder
	if errors.As(err, &ec) {
		return ec.ExitCode()
	}
	if err != nil {
		return 1
	}
	return 0
}

func TestPipelineVerificarSaidaDeUsoInvalidoEh2(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"pipeline", "verificar", "--dir", dir},
		{"pipeline", "verificar", "--dir", dir, "--ponto", "tudo"},
		{"pipeline", "verificar", "--dir", dir, "--ponto", "entrega"},
		{"pipeline", "verificar", "--dir", dir, "--ponto", "spec", "--feature", "feat-1-1"},
	} {
		_, err := runRoot(t, args...)
		require.Error(t, err, "%v", args)
		assert.Equal(t, 2, codigoDeSaida(err), "%v", args)
	}
}

func projetoSpecVerificar(t *testing.T, spec string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, conteudo := range map[string]string{
		"sdd/memory/constitution.md":                        "| VCS / Work Item System | nenhum |\n- ARQ-01 a\n",
		"sdd/discovery/90-x/features/feat-90-01-exemplo.md": spec,
	} {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(conteudo), 0o644))
	}
	return dir
}

func TestPipelineVerificarSpecConformeSai0(t *testing.T) {
	spec := "# x\n\n## Rules e IDs da Constituição Aplicáveis\n\n`ARQ-01`\n\n## Critérios de Aceitação Executáveis\n\nx\n"
	dir := projetoSpecVerificar(t, spec)
	out, err := runRoot(t, "pipeline", "verificar", "--dir", dir, "--ponto", "spec", "--feature", "feat-90-01")
	require.NoError(t, err)
	assert.Equal(t, 0, codigoDeSaida(err))
	assert.Contains(t, out, "seções obrigatórias")
	assert.NotContains(t, out, "FALHA")
}

func TestPipelineVerificarPendenciaSai1(t *testing.T) {
	dir := projetoSpecVerificar(t, "# x\n\n## Rules e IDs da Constituição Aplicáveis\n\n`ARQ-99`\n")
	out, err := runRoot(t, "pipeline", "verificar", "--dir", dir, "--ponto", "spec", "--feature", "feat-90-01", "--json")
	require.Error(t, err)
	assert.Equal(t, 1, codigoDeSaida(err))
	assert.Contains(t, out, `"ok": false`)
}
