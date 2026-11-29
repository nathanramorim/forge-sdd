package main

import (
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
)

const (
	linhaDryRunUX  = "  acrescentar seção ### Frontend e UX (`UXI`)"
	constParaSecao = "# Constituição\n\n## IDs Canônicos\n\n### Código e Testes (`COD` / `TST`)\n- **COD-01:** meu texto.\n"
)

func TestUpdateDryRunSecaoUX(t *testing.T) {
	dir := projetoParaDryRun(t)
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", constParaSecao)
	antes := snapshotArquivos(t, dir)

	out := dryRun(t, dir, "--upgrade")
	assert.Contains(t, out, linhaDryRunUX)
	assert.Contains(t, out, "Serão acrescentados na Constituição (6):", "5 campos de modo e a seção")
	assert.Equal(t, antes, snapshotArquivos(t, dir), "o --dry-run não pode gravar")

	// Já com a seção, o plano não a lista.
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", constParaSecao+"\n### Frontend e UX (`UXI`)\n")
	assert.NotContains(t, dryRun(t, dir), linhaDryRunUX)

	// negativo: sem "## IDs Canônicos" o plano avisa e não promete o acréscimo
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", constituicaoSemModos)
	out = dryRun(t, dir)
	assert.NotContains(t, out, linhaDryRunUX)
	assert.Contains(t, out, "P-23")
	assert.Equal(t, constituicaoSemModos, testutil.ReadFile(t, dir, "sdd/memory/constitution.md"))
}

func TestUpdateAcrescentaSecaoUXPeloComando(t *testing.T) {
	dir := projetoParaDryRun(t)
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", constParaSecao)

	out := updateExplicito(t, dir)
	assert.Contains(t, out, "✓ Constituição: seção ### Frontend e UX (`UXI`) acrescentada")
	depois := testutil.ReadFile(t, dir, "sdd/memory/constitution.md")
	assert.True(t, strings.HasPrefix(depois, constParaSecao), "o texto do usuário fica como estava")
	assert.Equal(t, 1, strings.Count(depois, "### Frontend e UX"))

	out = updateExplicito(t, dir)
	assert.NotContains(t, out, "acrescentada")
	assert.Equal(t, depois, testutil.ReadFile(t, dir, "sdd/memory/constitution.md"))

	// negativo: sem "## IDs Canônicos" o update real não grava a seção e avisa em stderr
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", constituicaoSemModos)
	out = updateExplicito(t, dir)
	assert.Contains(t, out, "P-23")
	assert.NotContains(t, testutil.ReadFile(t, dir, "sdd/memory/constitution.md"), "### Frontend e UX")
}
