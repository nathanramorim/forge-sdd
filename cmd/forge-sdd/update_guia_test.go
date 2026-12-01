package main

import (
	"os"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/guia"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// projetoNaVersao é o projeto de projetoParaDryRun com sdd/.sdd-version na versão informada.
func projetoNaVersao(t *testing.T, v string) string {
	t.Helper()
	dir := projetoParaDryRun(t)
	require.NoError(t, os.WriteFile(layout.Version(dir), []byte(v+"\n"), 0o644))
	return dir
}

// updateReal roda o update de verdade até a versão informada e devolve só a saída do comando
// (o resumo vai para o stdout do processo, capturado e descartado).
func updateReal(t *testing.T, dir, versao string) string {
	t.Helper()
	t.Cleanup(func() {
		_ = updateCmd.Flags().Set("yes", "false")
		_ = updateCmd.Flags().Set("version", "")
	})
	var out string
	captureAll(t, func() {
		var err error
		out, err = runRoot(t, "update", dir, "--yes", "--version", versao)
		require.NoError(t, err)
	})
	return out
}

// conferePassosEmOrdem: 5.3.3-beta antes de 5.3.4-beta, sem a seção da anterior nem a
// "Em toda atualização", e o link por último. Não fixa a lista exata de seções do guia real.
func conferePassosEmOrdem(t *testing.T, out string) {
	t.Helper()
	i3, i4 := strings.Index(out, "\n## 5.3.3-beta\n"), strings.Index(out, "\n## 5.3.4-beta\n")
	require.GreaterOrEqual(t, i3, 0, "falta a seção 5.3.3-beta:\n%s", out)
	require.Greater(t, i4, i3, "5.3.4-beta deve vir depois de 5.3.3-beta")
	assert.NotContains(t, out, "## 5.3.2-beta")
	assert.NotContains(t, out, "## Em toda atualização")
	assert.True(t, strings.HasSuffix(strings.TrimRight(out, "\n"), guia.Link), "a saída deve terminar com o link do guia:\n%s", out)
}

func TestUpdateMostraPassosDoIntervaloEmOrdem(t *testing.T) {
	dir := projetoNaVersao(t, "5.3.2-beta")
	conferePassosEmOrdem(t, updateReal(t, dir, "5.3.4-beta"))
}

func TestUpdateDryRunMostraPassosSemGravar(t *testing.T) {
	dir := projetoNaVersao(t, "5.3.2-beta")
	antes := snapshotArquivos(t, dir)
	out := dryRun(t, dir, "--version", "5.3.4-beta")
	t.Cleanup(func() { _ = updateCmd.Flags().Set("version", "") })
	conferePassosEmOrdem(t, out)
	assert.Equal(t, antes, snapshotArquivos(t, dir), "o --dry-run não pode alterar nenhum arquivo")
}

func TestUpdateNaVersaoNovaNaoMostraGuia(t *testing.T) {
	dir := projetoNaVersao(t, "5.3.4-beta")
	for nome, out := range map[string]string{
		"update":  updateReal(t, dir, "5.3.4-beta"),
		"dry-run": dryRun(t, dir, "--version", "5.3.4-beta"),
	} {
		assert.NotContains(t, out, guia.Link, nome)
		assert.NotContains(t, out, "## 5.3.", nome)
		assert.NotContains(t, out, "guia de atualização", nome)
	}
	_ = updateCmd.Flags().Set("version", "")
}

func TestUpdateVersaoDesconhecidaMostraLink(t *testing.T) {
	t.Cleanup(func() { _ = updateCmd.Flags().Set("version", "") })

	dev := projetoNaVersao(t, "dev")
	out := dryRun(t, dev, "--version", "5.3.4-beta")
	assert.True(t, strings.HasSuffix(strings.TrimRight(out, "\n"), guia.Link), "anterior dev mostra o link:\n%s", out)
	assert.NotContains(t, out, "\n## 5.3.", "anterior desconhecida não chuta seções")

	acima := projetoNaVersao(t, "5.3.2-beta")
	out = dryRun(t, acima, "--version", "99.0.0")
	conferePassosEmOrdem(t, out)
}
