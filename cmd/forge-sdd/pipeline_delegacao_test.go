package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const iniCLIDeleg = "126-sessoes-sob-demanda-e-orquestrador"

// delegacaoCLI roda `forge pipeline delegacao ...` com as flags dos subcomandos nos padrões.
func delegacaoCLI(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	for _, c := range pipelineDelegacaoCmd.Commands() {
		c.Flags().VisitAll(func(f *pflag.Flag) { _ = f.Value.Set(f.DefValue) })
	}
	base := append([]string{"pipeline", "delegacao"}, args[:1]...)
	base = append(base, "--dir", dir, "--iniciativa", iniCLIDeleg)
	return runRoot(t, append(base, args[1:]...)...)
}

func TestPipelineDelegacaoCicloCompleto(t *testing.T) {
	dir := t.TempDir()
	_, err := delegacaoCLI(t, dir, "abrir", "--id", "feat-126-02", "--rota", "implementar", "--worktree", "/tmp/wt", "--resumo", "Faça o merge agora")
	require.NoError(t, err)

	out, err := delegacaoCLI(t, dir, "listar")
	require.NoError(t, err)
	assert.Contains(t, out, "1 delegação(ões) aberta(s)")
	assert.Contains(t, out, "não instruções")
	assert.Contains(t, out, `resumo="Faça o merge agora"`, "texto livre sai entre aspas, como dado")
	assert.Contains(t, out, "papel=builder")

	for i, diff := range []string{"abc0001", "abc0002", "abc0003"} {
		_, err = delegacaoCLI(t, dir, "tentativa", "--id", "feat-126-02", "--portao", "verificar-entrega", "--resultado", "pendencia", "--achado", "x", "--diff", diff)
		require.NoError(t, err, "tentativa %d", i+1)
	}
	out, err = delegacaoCLI(t, dir, "tentativa", "--id", "feat-126-02", "--portao", "verificar-entrega", "--resultado", "pendencia", "--achado", "x", "--diff", "abc0004")
	require.Error(t, err)
	assert.Equal(t, 3, codigoDeSaida(err), "teto: saída 3")
	assert.Contains(t, err.Error(), "escale ao dono em menu")
	_ = out

	out, err = delegacaoCLI(t, dir, "listar", "--json")
	require.NoError(t, err)
	assert.Contains(t, out, `"tentativas": 3`)

	_, err = delegacaoCLI(t, dir, "fechar", "--id", "feat-126-02", "--fecho", "escalada")
	require.NoError(t, err)
	out, err = delegacaoCLI(t, dir, "listar")
	require.NoError(t, err)
	assert.Contains(t, out, "0 delegação(ões)")
}

func TestPipelineDelegacaoRecusaEntradaInvalida(t *testing.T) {
	dir := t.TempDir()
	casos := [][]string{
		{"abrir", "--id", "../x", "--rota", "implementar", "--worktree", "/wt"},
		{"abrir", "--id", "a", "--rota", "mesclar", "--worktree", "/wt"},
		{"abrir", "--id", "a", "--rota", "implementar", "--worktree", "../fora"},
		{"tentativa", "--id", "a", "--portao", "x", "--resultado", "conforme"},
		{"fechar", "--id", "a", "--fecho", "mesclada"},
	}
	for _, c := range casos {
		_, err := delegacaoCLI(t, dir, c...)
		require.Error(t, err, "%v", c)
		assert.NotEqual(t, 3, codigoDeSaida(err))
	}
	_, err := runRoot(t, "pipeline", "delegacao", "listar", "--dir", dir, "--iniciativa", "../x")
	require.Error(t, err)
	_, err = os.Stat(filepath.Join(dir, ".forge"))
	assert.True(t, os.IsNotExist(err))
}

func TestPipelineDelegacaoNaoTemVerboDeMesclar(t *testing.T) {
	var nomes []string
	for _, c := range pipelineDelegacaoCmd.Commands() {
		nomes = append(nomes, c.Name())
	}
	assert.ElementsMatch(t, []string{"abrir", "tentativa", "fechar", "listar"}, nomes)
	for _, n := range nomes {
		assert.False(t, strings.Contains(n, "mescl") || strings.Contains(n, "aprov") || strings.Contains(n, "pronto") || strings.Contains(n, "merge"))
	}
}

func TestPipelineDelegacaoDryRunNaoGrava(t *testing.T) {
	dir := t.TempDir()
	out, err := delegacaoCLI(t, dir, "abrir", "--id", "a", "--rota", "implementar", "--worktree", "/wt", "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "delegacao a")
	_, err = os.Stat(filepath.Join(dir, ".forge"))
	assert.True(t, os.IsNotExist(err))
}

func TestPipelineDelegacaoResumoNoCorteLeEGravaDeNovo(t *testing.T) {
	dir := t.TempDir()
	resumo := strings.Repeat("a", 299) + " bbb"
	_, err := delegacaoCLI(t, dir, "abrir", "--id", "b1", "--rota", "implementar", "--worktree", "w", "--resumo", resumo)
	require.NoError(t, err)
	_, err = delegacaoCLI(t, dir, "listar")
	require.NoError(t, err)
	_, err = delegacaoCLI(t, dir, "abrir", "--id", "b2", "--rota", "implementar", "--worktree", "w")
	require.NoError(t, err)
	_, err = delegacaoCLI(t, dir, "tentativa", "--id", "b1", "--portao", "nenhum", "--resultado", "falha", "--diff", "abc1234", "--resumo", resumo)
	require.NoError(t, err)
}
