package pipeline

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPersistVerdict_GravaLicaoNaRepeticao (fix-106-41a): o caminho do `forge bus review` grava a
// lição quando a assinatura já apareceu em outra feature; a primeira ocorrência não grava.
func TestPersistVerdict_GravaLicaoNaRepeticao(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery", "90-x"), 0o755))
	achado := harness.Retorno{
		Regra: "ARQ-01", Padrao: "dominio-em-cmd", Classificacao: harness.VereditoViolacao, Arquivo: "a.go", Linha: 1,
		Evidencia: "x", Explicacao: "Domínio dentro de cmd. Resto.", Correcao: "mover para internal",
	}
	v := harness.Parecer{Veredito: harness.VereditoViolacao, Resumo: "r", Achados: []harness.Retorno{achado}}
	licao := filepath.Join(dir, "sdd", "memory", "licoes", "ARQ-01.md")

	_, linhas, err := persistVerdict(dir, bus.Job{ID: "job-a-review", Feature: "feat-a", Initiative: "90-x"}, harness.PontoEntrega, v)
	require.NoError(t, err)
	assert.Empty(t, linhas, "primeira ocorrência não grava lição")
	assert.NoFileExists(t, licao)

	_, linhas, err = persistVerdict(dir, bus.Job{ID: "job-a-rework-2-review", Feature: "feat-a", Initiative: "90-x"}, harness.PontoEntrega, v)
	require.NoError(t, err)
	assert.Empty(t, linhas, "nova rodada da mesma feature não conta")

	_, linhas, err = persistVerdict(dir, bus.Job{ID: "job-b-review", Feature: "feat-b", Initiative: "90-x"}, harness.PontoEntrega, v)
	require.NoError(t, err)
	assert.Equal(t, []string{"lição gravada: sdd/memory/licoes/ARQ-01.md [ARQ-01/dominio-em-cmd]"}, linhas)
	data, err := os.ReadFile(licao)
	require.NoError(t, err)
	assert.Contains(t, string(data), "- Domínio dentro de cmd → mover para internal (sdd/discovery/90-x/verdicts/job-b-review.json) [ARQ-01/dominio-em-cmd]")
}
