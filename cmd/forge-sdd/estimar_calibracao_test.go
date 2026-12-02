package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/estimativa"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// congelarEstimativa grava, em t.TempDir, um estimativa.md congelado com n features de mediana 100.
func congelarEstimativa(t *testing.T, dir, raiz, ini string, n int) {
	t.Helper()
	e := estimativa.Estimativa{Versao: estimativa.VersaoArquivo, Iniciativa: ini, Congelada: true, Features: []estimativa.FeatureEstimada{}}
	for i := 0; i < n; i++ {
		m := int64(100)
		e.Features = append(e.Features, estimativa.FeatureEstimada{
			Nome: fmt.Sprintf("feat-%s-%02d-a.md", strings.SplitN(ini, "-", 2)[0], i), Tipo: estimativa.TipoFeature, Tamanho: "M", Mediana: &m,
		})
	}
	dados, err := estimativa.Renderizar(e)
	require.NoError(t, err)
	pasta := filepath.Join(dir, raiz, ini)
	require.NoError(t, os.MkdirAll(pasta, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(pasta, estimativa.NomeArquivo), dados, 0o644))
}

func sessoesReais(t *testing.T, dir, ini string, n, real int, medicao string) {
	t.Helper()
	id := strings.SplitN(ini, "-", 2)[0]
	for i := 0; i < n; i++ {
		nome := fmt.Sprintf("sdd/discovery/%s/features/feat-%s-%02d-a.md", ini, id, i)
		for j, papel := range []string{"builder", "reviewer"} {
			_, err := WriteSessionMetrics(dir, sessionMetrics{
				Feature: nome, AgentPath: []string{papel}, Medicao: medicao, TokensInput: real / 2,
			}, time.Date(2026, 11, 1, 10, i, j, 0, time.UTC))
			require.NoError(t, err)
		}
	}
}

func rodarCalibracao(t *testing.T, dir string, extra ...string) string {
	t.Helper()
	out, err := rodarEstimarIni(t, dir, append([]string{"--calibracao"}, extra...)...)
	require.NoError(t, err)
	return out
}

func TestCalibracaoMostraErroMetodoDefinicaoERotulo(t *testing.T) {
	dir := t.TempDir()
	congelarEstimativa(t, dir, "sdd/discovery", "900-x", 3)
	sessoesReais(t, dir, "900-x", 3, 200, "real")

	out := rodarCalibracao(t, dir)

	assert.Contains(t, out, "Features avaliadas (com medição real): 3. Erro mediano: 50 %")
	assert.Contains(t, out, "Maiores diferenças")
	assert.Contains(t, out, "Método:")
	assert.Contains(t, out, "mediana")
	assert.Contains(t, out, "Definição: token = entrada+saída")
	assert.True(t, strings.HasSuffix(strings.TrimSpace(out), "Régua: calibrando."), out)
}

func TestCalibracaoJSONTemOMesmoConteudo(t *testing.T) {
	dir := t.TempDir()
	congelarEstimativa(t, dir, "sdd/discovery", "900-x", 3)
	congelarEstimativa(t, dir, "sdd/archive/discovery", "800-y", 2)
	sessoesReais(t, dir, "900-x", 3, 200, "real")
	sessoesReais(t, dir, "800-y", 2, 100, "real")

	out := rodarCalibracao(t, dir, "--json")

	var c struct {
		Avaliadas      int    `json:"avaliadas"`
		ErroMedianoPct int64  `json:"erro_mediano_pct"`
		Rotulo         string `json:"rotulo"`
		Metodo         string `json:"metodo"`
		Maiores        []any  `json:"maiores_diferencas"`
		Descartes      struct {
			Rascunhos int `json:"rascunhos"`
		} `json:"descartes_leitura"`
		Ilegiveis *int `json:"sessoes_ilegiveis"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &c))
	assert.Equal(t, 5, c.Avaliadas, "o archive entra")
	assert.EqualValues(t, 50, c.ErroMedianoPct, "três com 50 % e duas com 0 %")
	assert.Equal(t, "calibrando", c.Rotulo)
	assert.NotEmpty(t, c.Metodo)
	assert.Len(t, c.Maiores, 5)
	require.NotNil(t, c.Ilegiveis)
}

func TestCalibracaoSoSessoesEstimadasApareceSemMedicaoReal(t *testing.T) {
	dir := t.TempDir()
	congelarEstimativa(t, dir, "sdd/discovery", "900-x", 2)
	sessoesReais(t, dir, "900-x", 2, 9000, "estimado")

	out := rodarCalibracao(t, dir)

	assert.Contains(t, out, "Features avaliadas (com medição real): 0. Erro mediano: -.")
	assert.Contains(t, out, "2 sem medição real")
}

func TestCalibracaoRotuloEmQuinzeEntraNaMeta(t *testing.T) {
	dir := t.TempDir()
	congelarEstimativa(t, dir, "sdd/discovery", "900-x", 15)
	sessoesReais(t, dir, "900-x", 15, 100, "real")
	out := rodarCalibracao(t, dir)
	assert.True(t, strings.HasSuffix(strings.TrimSpace(out), "Régua: calibrada."), out)

	dir = t.TempDir()
	congelarEstimativa(t, dir, "sdd/discovery", "900-x", 15)
	sessoesReais(t, dir, "900-x", 15, 400, "real")
	out = rodarCalibracao(t, dir)
	assert.True(t, strings.HasSuffix(strings.TrimSpace(out), "Régua: fora da meta (erro mediano 75 %)."), out)
}

func TestCalibracaoNaoGravaNada(t *testing.T) {
	dir := t.TempDir()
	congelarEstimativa(t, dir, "sdd/discovery", "900-x", 3)
	congelarEstimativa(t, dir, "sdd/archive/discovery", "800-y", 1)
	sessoesReais(t, dir, "900-x", 3, 200, "real")
	antes := fotografiaDir(t, dir)

	rodarCalibracao(t, dir)
	rodarCalibracao(t, dir, "--json")
	rodarEstimar(t, dir)
	_, err := rodarEstimarIni(t, dir, "--dry-run", "900-x")
	require.NoError(t, err)

	assert.Equal(t, antes, fotografiaDir(t, dir), "nenhum arquivo criado ou alterado")
}

func TestFotografiaDirDetectaArquivoNovo(t *testing.T) {
	dir := t.TempDir()
	antes := fotografiaDir(t, dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "novo"), []byte("x"), 0o644))
	assert.NotEqual(t, antes, fotografiaDir(t, dir))
}

func fotografiaDir(t *testing.T, raiz string) map[string]string {
	t.Helper()
	f := map[string]string{}
	require.NoError(t, filepath.Walk(raiz, func(p string, i os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if i.IsDir() {
			f[p] = "dir"
			return nil
		}
		b, _ := os.ReadFile(p)
		f[p] = fmt.Sprintf("%d:%s:%s", i.Size(), i.ModTime(), b)
		return nil
	}))
	return f
}

func TestCalibracaoRecusaFlagsDeEscritaEIniciativa(t *testing.T) {
	dir := t.TempDir()
	congelarEstimativa(t, dir, "sdd/discovery", "900-x", 1)
	for _, extra := range [][]string{{"--forcar"}, {"--congelar"}, {"--dry-run"}} {
		_, err := rodarEstimarIni(t, dir, append([]string{"--calibracao"}, extra...)...)
		assert.Error(t, err, extra)
	}
	_, err := rodarEstimarIni(t, dir, "--calibracao", "900-x")
	assert.Error(t, err)
	_, statErr := os.Stat(filepath.Join(dir, "sdd", "discovery", "900-x", "estimativa.md"))
	require.NoError(t, statErr)
}

func TestCalibracaoSessaoHostilELinkNaoChegamAoTerminal(t *testing.T) {
	dir := t.TempDir()
	e := estimativa.Estimativa{Versao: estimativa.VersaoArquivo, Congelada: true}
	m := int64(100)
	e.Features = []estimativa.FeatureEstimada{{Nome: "feat\x1b[2J-‮x.md", Tipo: "feature", Tamanho: "M", Mediana: &m}}
	dados, err := estimativa.Renderizar(e)
	require.NoError(t, err)
	pasta := filepath.Join(dir, "sdd", "discovery", "900-x")
	require.NoError(t, os.MkdirAll(pasta, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(pasta, "estimativa.md"), dados, 0o644))

	for _, saida := range []string{rodarCalibracao(t, dir), rodarCalibracao(t, dir, "--json")} {
		for _, r := range saida {
			if r == '\n' || r == '\t' {
				continue
			}
			assert.False(t, r < 0x20 || (r >= 0x7f && r <= 0x9f), "controle %U na saída", r)
		}
		assert.NotContains(t, saida, "‮")
	}
}

func TestCalibracaoSessaoMalformadaGrandeELinkSaoContadas(t *testing.T) {
	dir := t.TempDir()
	congelarEstimativa(t, dir, "sdd/discovery", "900-x", 1)
	sessoesReais(t, dir, "900-x", 1, 100, "real")
	metricas := filepath.Join(dir, "sdd", ".metrics")
	require.NoError(t, os.WriteFile(filepath.Join(metricas, "session-2026-11-02T100000Z.json"), []byte("{quebrado"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(metricas, "session-2026-11-02T100100Z.json"), []byte(`{"tokens_input":"muitos"}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(metricas, "session-2026-11-02T100200Z.json"), []byte(strings.Repeat(" ", maxBytesSessao+5)), 0o644))
	fora := filepath.Join(t.TempDir(), "fora.json")
	require.NoError(t, os.WriteFile(fora, []byte(`{"feature":"feat-900-00-a.md","agent_path":["builder"],"tokens_input":999999,"medicao":"real"}`), 0o644))
	require.NoError(t, os.Symlink(fora, filepath.Join(metricas, "session-2026-11-02T100300Z.json")))

	out := rodarCalibracao(t, dir)

	assert.Contains(t, out, "4 arquivo(s) ilegível(is)")
	assert.Contains(t, out, "Erro mediano: 0 %", "a sessão do link não entra no real")
}

func TestCalibracaoDescartesDaLeituraSaoMostrados(t *testing.T) {
	dir := t.TempDir()
	congelarEstimativa(t, dir, "sdd/discovery", "900-x", 1)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sdd", "discovery", "900-x", "estimativa.md"), []byte("lixo"), 0o644))
	out := rodarCalibracao(t, dir)
	assert.Contains(t, out, "1 estimativa.md ilegível(is)")
}

func TestReguaNaUltimaLinhaDasOutrasSaidas(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	sessoesDoTamanhoM(t, dir, 6)

	assert.True(t, strings.HasSuffix(strings.TrimSpace(rodarEstimar(t, dir)), "Régua: calibrando."))

	out, err := rodarEstimarIni(t, dir, "--dry-run", iniEstimar)
	require.NoError(t, err)
	assert.Contains(t, out, "fora da célula por tamanho: 0.\nRégua: calibrando.\n", "a régua é a última linha da saída")

	var j struct {
		Regua string `json:"regua"`
	}
	require.NoError(t, json.Unmarshal([]byte(rodarEstimar(t, dir, "--json")), &j))
	assert.Equal(t, "calibrando", j.Regua)
}

func TestSessaoDeMetricasLimitadaRecusaLinkEGrande(t *testing.T) {
	dir := t.TempDir()
	grande := filepath.Join(dir, "grande.json")
	require.NoError(t, os.WriteFile(grande, []byte(strings.Repeat(" ", maxBytesSessao+1)), 0o644))
	_, err := lerSessaoLimitada(grande)
	assert.Error(t, err)

	ok := filepath.Join(dir, "ok.json")
	require.NoError(t, os.WriteFile(ok, []byte("{}"), 0o644))
	dados, err := lerSessaoLimitada(ok)
	require.NoError(t, err)
	assert.Equal(t, "{}", string(dados))

	link := filepath.Join(dir, "link.json")
	require.NoError(t, os.Symlink(ok, link))
	_, err = lerSessaoLimitada(link)
	assert.Error(t, err)
}
