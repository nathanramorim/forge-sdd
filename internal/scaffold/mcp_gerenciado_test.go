package scaffold

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	mcpVscodeRel = ".vscode/mcp.json"
	mcpGeminiRel = ".gemini/mcp.json"
)

// mcpEditado é o texto antigo (com o servidor git) com um servidor do usuário a mais.
func mcpEditado(t *testing.T) string {
	t.Helper()
	antigo := string(fixturePublicada(t, "24e84f0a-mcp.json"))
	editado := strings.Replace(antigo, `"servers": {`, `"servers": {
    "meu-servidor": { "command": "meu" },`, 1)
	require.NotEqual(t, antigo, editado)
	return editado
}

// capturarStderr roda fn com o stderr do processo desviado e devolve o que foi escrito.
func capturarStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	defer func() { _ = r.Close() }()
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()
	fn()
	require.NoError(t, w.Close())
	b, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(b)
}

func TestUpdateRemoveGitDoMcpIntocado(t *testing.T) {
	antigo := fixturePublicada(t, "24e84f0a-mcp.json")
	require.Contains(t, string(antigo), "mcp-server-git")
	for nome, conteudo := range map[string][]byte{
		"LF":   antigo,
		"CRLF": bytes.ReplaceAll(antigo, []byte("\n"), []byte("\r\n")),
	} {
		t.Run(nome, func(t *testing.T) {
			dir := t.TempDir()
			cfg := cfgInstrucao()
			_, err := Run(cfg, dir)
			require.NoError(t, err)
			for _, rel := range mcpGerenciados {
				escreverRel(t, dir, rel, string(conteudo))
			}
			_, err = Run(cfg, dir)
			require.NoError(t, err)
			for _, rel := range mcpGerenciados {
				got := lerRel(t, dir, rel)
				assert.NotContains(t, got, "mcp-server-git", rel)
				assert.Contains(t, got, "context7", rel)
				assert.NoFileExists(t, NovoPath(filepath.Join(dir, filepath.FromSlash(rel))), rel)
			}
		})
	}
}

func TestUpdatePreservaMcpAlterado(t *testing.T) {
	editado := mcpEditado(t)
	dir := t.TempDir()
	cfg := cfgInstrucao()
	_, err := Run(cfg, dir)
	require.NoError(t, err)
	escreverRel(t, dir, mcpVscodeRel, editado)

	stderr := capturarStderr(t, func() {
		_, err = Run(cfg, dir)
	})
	require.NoError(t, err)
	assert.Equal(t, editado, lerRel(t, dir, mcpVscodeRel), "byte a byte igual")
	assert.Equal(t, templateAtual(t, mcpVscodeRel), lerRel(t, dir, ".vscode/mcp.novo.json"))
	assert.Contains(t, stderr, mcpVscodeRel)
	assert.Contains(t, stderr, ".vscode/mcp.novo.json")
	assert.NotContains(t, lerRel(t, dir, mcpGeminiRel), "mcp-server-git", "o outro mcp.json segue o próprio caminho")

	t.Run("link simbólico para o texto publicado não é adotado", func(t *testing.T) {
		dir := t.TempDir()
		_, err := Run(cfg, dir)
		require.NoError(t, err)
		antigo := fixturePublicada(t, "24e84f0a-mcp.json")
		alvo := filepath.Join(t.TempDir(), "alvo.json")
		require.NoError(t, os.WriteFile(alvo, antigo, 0o644))
		dest := filepath.Join(dir, filepath.FromSlash(mcpVscodeRel))
		require.NoError(t, os.Remove(dest))
		if err := os.Symlink(alvo, dest); err != nil {
			t.Skipf("sem suporte a link simbólico: %v", err)
		}
		_, err = Run(cfg, dir)
		require.NoError(t, err)
		apontado, err := os.Readlink(dest)
		require.NoError(t, err, "o destino segue sendo link")
		assert.Equal(t, alvo, apontado)
		b, err := os.ReadFile(alvo)
		require.NoError(t, err)
		assert.Equal(t, string(antigo), string(b), "o alvo não é escrito")
	})
}

func TestUpdateMcpMesmaDecisaoNoDryRun(t *testing.T) {
	dir := t.TempDir()
	cfg := cfgInstrucao()
	_, err := Run(cfg, dir)
	require.NoError(t, err)
	antigo := string(fixturePublicada(t, "24e84f0a-mcp.json"))
	editado := mcpEditado(t)
	escreverRel(t, dir, mcpVscodeRel, editado)
	escreverRel(t, dir, mcpGeminiRel, antigo)

	atualizar, manter := PlanoRegras(dir, cfg)
	assert.Equal(t, []string{mcpGeminiRel}, atualizar)
	assert.Equal(t, []string{mcpVscodeRel}, manter)
	assert.Equal(t, AcaoPreservar, acaoNoPlano(t, dir, cfg, mcpVscodeRel))
	assert.Equal(t, AcaoReescrever, acaoNoPlano(t, dir, cfg, mcpGeminiRel))

	assert.Equal(t, editado, lerRel(t, dir, mcpVscodeRel), "o plano não grava")
	assert.Equal(t, antigo, lerRel(t, dir, mcpGeminiRel), "o plano não grava")
	assert.NoFileExists(t, filepath.Join(dir, ".vscode", "mcp.novo.json"))
}
