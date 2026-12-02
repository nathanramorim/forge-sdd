package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func rodarEstimar(t *testing.T, dir string, extra ...string) string {
	t.Helper()
	_ = estimarCmd.Flags().Set("json", "false")
	args := append([]string{"estimar", "--dir", dir}, extra...)
	out, err := runRoot(t, args...)
	require.NoError(t, err)
	return out
}

func gravarSessoes(t *testing.T, dir string, n int, m sessionMetrics, inicio time.Time) {
	t.Helper()
	for i := 0; i < n; i++ {
		m.TokensInput = 1000 * (i + 1)
		m.TokensOutput = 100
		_, err := WriteSessionMetrics(dir, m, inicio.Add(time.Duration(i)*24*time.Hour))
		require.NoError(t, err)
	}
}

func TestEstimarMostraNDefinicaoEDatas(t *testing.T) {
	dir := t.TempDir()
	inicio := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	gravarSessoes(t, dir, 6, sessionMetrics{
		Feature: "sdd/discovery/1-x/features/feat-1-01-a.md", AgentPath: []string{"builder"},
		Medicao: "real", Model: "claude-sonnet-5", Outcome: "approved",
	}, inicio)
	gravarSessoes(t, dir, 2, sessionMetrics{
		Feature: "sdd/discovery/1-x/features/feat-1-01-a.md", AgentPath: []string{"reviewer"},
		Medicao: "estimado",
	}, inicio.Add(10*24*time.Hour))

	out := rodarEstimar(t, dir)

	assert.Contains(t, out, "PAPEL")
	assert.Contains(t, out, "MODELO MAIS USADO")
	assert.Contains(t, out, "entrada+saída")
	assert.Contains(t, out, "2026-11-01 a 2026-11-12")
	assert.Contains(t, out, "amostra pequena")
	assert.Contains(t, out, "claude-sonnet-5")
	assert.Contains(t, out, "estimado pelo forge (bytes), não medido")
	assert.Contains(t, out, "nunca somadas")
	assert.Contains(t, out, "Descartadas: 0")
}

func TestEstimarNaoGravaNada(t *testing.T) {
	dir := t.TempDir()
	gravarSessoes(t, dir, 3, sessionMetrics{
		Feature: "sdd/features/fix-1-a.md", AgentPath: []string{"builder"}, Medicao: "real",
	}, time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC))

	snapshot := func() map[string]time.Time {
		m := map[string]time.Time{}
		require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			require.NoError(t, err)
			info, err := d.Info()
			require.NoError(t, err)
			m[p] = info.ModTime()
			return nil
		}))
		return m
	}
	antes := snapshot()
	rodarEstimar(t, dir)
	rodarEstimar(t, dir, "--json")
	assert.Equal(t, antes, snapshot())
}

func TestEstimarSemMetricas(t *testing.T) {
	out := rodarEstimar(t, t.TempDir())
	for _, papel := range []string{"discovery", "builder", "reviewer", "fix"} {
		assert.Contains(t, out, papel)
	}
	assert.Contains(t, out, "sem estimativa")
	assert.Contains(t, out, "datas indisponíveis")
	assert.Contains(t, out, "Sessões usadas: 0")
}

func TestEstimarJSONNaoInventaNumeroComN4(t *testing.T) {
	dir := t.TempDir()
	gravarSessoes(t, dir, 4, sessionMetrics{
		Feature: "sdd/features/feat-1-a.md", AgentPath: []string{"builder"}, Medicao: "real", Outcome: "approved", Model: "m",
	}, time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC))

	out := rodarEstimar(t, dir, "--json")
	var s struct {
		DefinicaoToken string `json:"definicao_token"`
		Linhas         []map[string]any
	}
	require.NoError(t, json.Unmarshal([]byte(out), &s))
	assert.Contains(t, s.DefinicaoToken, "entrada+saída")
	var achou bool
	for _, l := range s.Linhas {
		if l["papel"] == "builder" && l["medicao"] == "real" {
			achou = true
			assert.Equal(t, float64(4), l["n"])
			assert.Equal(t, "sem estimativa", l["rotulo"])
			for _, k := range []string{"mediana", "p25", "p75", "min", "max", "modelo_mais_usado"} {
				assert.NotContains(t, l, k)
			}
			assert.Len(t, l["observados"], 4)
		}
	}
	assert.True(t, achou)
}

func TestEstimarRealEEstimadoEmLinhasSeparadas(t *testing.T) {
	dir := t.TempDir()
	inicio := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	m := sessionMetrics{Feature: "sdd/features/feat-1-a.md", AgentPath: []string{"builder"}}
	m.Medicao = "real"
	gravarSessoes(t, dir, 3, m, inicio)
	m.Medicao = "estimado"
	gravarSessoes(t, dir, 3, m, inicio.Add(48*time.Hour))

	out := rodarEstimar(t, dir)
	assert.NotContains(t, out, "builder  real  6")
	assert.NotContains(t, out, "builder  estimado  6")
	assert.Regexp(t, `builder\s+real\s+3\s`, out)
	assert.Regexp(t, `builder\s+estimado\s+3\s`, out)
}

func TestEstimarEntradaNaoConfiavel(t *testing.T) {
	dir := t.TempDir()
	metricas := layout.Metrics(dir)
	require.NoError(t, os.MkdirAll(metricas, 0o755))
	lixo := map[string]string{
		"session-2026-11-01T100000Z.json": `{"feature": `,
		"session-2026-11-02T100000Z.json": `{"tokens_input": "muito", "agent_path": 7}`,
		"session-2026-11-03T100000Z.json": `[]`,
		"session-2026-11-04T100000Z.json": `{}`,
		"session-2026-11-05T100000Z.json": `{"agent_path":["builder"],"tokens_input":-5,"tokens_output":10}`,
		"session-2026-11-06T100000Z.json": `{"agent_path":["builder"],"tokens_input":9223372036854775807,"tokens_output":9223372036854775807,"medicao":"real"}`,
		"session-2026-11-07T100000Z.json": ``,
	}
	for nome, conteudo := range lixo {
		require.NoError(t, os.WriteFile(filepath.Join(metricas, nome), []byte(conteudo), 0o600))
	}

	out := rodarEstimar(t, dir)
	assert.Contains(t, out, "valores inválidos: 1")
	assert.Contains(t, out, "ilegíveis: 4")
	assert.Contains(t, out, "tokens zerados: 1")
	assert.Contains(t, out, "9223372036854775807")
}

func TestEstimarDescartaResumoEZerado(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	_, err := WriteSessionMetrics(dir, sessionMetrics{Feature: "x", AgentPath: []string{"archive"}, Medicao: "resumo", TokensInput: 5}, at)
	require.NoError(t, err)
	_, err = WriteSessionMetrics(dir, sessionMetrics{Feature: "x", AgentPath: []string{"builder"}, Medicao: "real"}, at.Add(time.Hour))
	require.NoError(t, err)

	out := rodarEstimar(t, dir)
	assert.Contains(t, out, "Descartadas: 2 (resumo do archive: 1; tokens zerados: 1")
}

func TestEstimarMostraColunaCacheQuandoHouver(t *testing.T) {
	dir := t.TempDir()
	gravarSessoes(t, dir, 5, sessionMetrics{
		Feature: "sdd/features/feat-1-a.md", AgentPath: []string{"builder"}, Medicao: "real", TokensCacheRead: 4000,
	}, time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC))
	assert.Contains(t, rodarEstimar(t, dir), "CACHE(MEDIANA)")
	assert.NotContains(t, rodarEstimar(t, t.TempDir()), "CACHE")
}

func TestEstimarRejeitaArgumento(t *testing.T) {
	_, err := runRoot(t, "estimar", "extra", "--dir", t.TempDir())
	assert.Error(t, err)
}
