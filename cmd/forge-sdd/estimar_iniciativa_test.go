package main

import (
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

const iniEstimar = "900-teste"

func prepararIniciativaEstimar(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	base := filepath.Join(dir, "sdd", "discovery", iniEstimar, "features")
	require.NoError(t, os.MkdirAll(base, 0o755))
	for _, s := range []string{"feat-900-01-a.md", "feat-900-02-b.md"} {
		require.NoError(t, os.WriteFile(filepath.Join(base, s), []byte("**Tamanho:** M\n\n## Critérios de Aceitação Executáveis\n\n```bash\ngo test ./...\n```\n"), 0o644))
	}
	return dir
}

// sessoesDoTamanhoM grava n features M já concluídas, com builder e reviewer reais.
func sessoesDoTamanhoM(t *testing.T, dir string, n int) {
	t.Helper()
	base := filepath.Join(dir, "sdd", "discovery", "800-historico", "features")
	require.NoError(t, os.MkdirAll(base, 0o755))
	inicio := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	for i := 0; i < n; i++ {
		nome := fmt.Sprintf("feat-800-%02d-h.md", i)
		require.NoError(t, os.WriteFile(filepath.Join(base, nome), []byte("**Tamanho:** M\n"), 0o644))
		for j, papel := range []string{"builder", "reviewer"} {
			_, err := WriteSessionMetrics(dir, sessionMetrics{
				Feature: "sdd/discovery/800-historico/features/" + nome, AgentPath: []string{papel},
				Medicao: "real", TokensInput: 1000 + i*10, TokensOutput: 100,
			}, inicio.Add(time.Duration(i*2+j)*time.Hour))
			require.NoError(t, err)
		}
	}
}

func rodarEstimarIni(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	resetarFlagsEstimar()
	t.Cleanup(resetarFlagsEstimar)
	return runRoot(t, append([]string{"estimar", "--dir", dir}, args...)...)
}

func arquivoEstimativa(dir string) string {
	return filepath.Join(dir, "sdd", "discovery", iniEstimar, "estimativa.md")
}

func TestEstimarIniciativaGravaEstimativaMd(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	sessoesDoTamanhoM(t, dir, 6)

	out, err := rodarEstimarIni(t, dir, iniEstimar)
	require.NoError(t, err)
	for _, esperado := range []string{
		"soma simples das faixas, não é intervalo de confiança",
		"token = entrada+saída",
		"interpolação linear",
		"Descartadas:",
		"feat-900-01-a.md",
		"builder+reviewer por tamanho",
	} {
		assert.Contains(t, out, esperado)
	}
	dados, err := os.ReadFile(arquivoEstimativa(dir))
	require.NoError(t, err)
	assert.Contains(t, string(dados), "```json")
	assert.Contains(t, string(dados), "feat-900-02-b.md")
}

func TestEstimarDryRunNaoGrava(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	out, err := rodarEstimarIni(t, dir, iniEstimar, "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "feat-900-01-a.md")
	_, err = os.Stat(arquivoEstimativa(dir))
	assert.True(t, os.IsNotExist(err))
}

func TestEstimarIdHostilNaoGrava(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	externo := filepath.Join(dir, "sdd", "x")
	require.NoError(t, os.MkdirAll(externo, 0o755))
	for _, id := range []string{"../x", "a/b", "../../etc", "..", "900-teste/../.."} {
		_, err := rodarEstimarIni(t, dir, id)
		assert.Error(t, err, id)
	}
	var arquivos []string
	_ = filepath.Walk(dir, func(p string, i os.FileInfo, _ error) error {
		if !i.IsDir() && filepath.Base(p) == "estimativa.md" {
			arquivos = append(arquivos, p)
		}
		return nil
	})
	assert.Empty(t, arquivos)
}

func TestEstimarIniciativaInexistente(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	_, err := rodarEstimarIni(t, dir, "999-nao-existe")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "iniciativa não encontrada")
}

func TestEstimarCongeladaExigeForcar(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	_, err := rodarEstimarIni(t, dir, iniEstimar, "--congelar")
	require.NoError(t, err)
	antes, _ := os.ReadFile(arquivoEstimativa(dir))

	_, err = rodarEstimarIni(t, dir, iniEstimar)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "congelada")
	depois, _ := os.ReadFile(arquivoEstimativa(dir))
	assert.Equal(t, antes, depois)

	_, err = rodarEstimarIni(t, dir, iniEstimar, "--forcar")
	require.NoError(t, err)
}

func TestEstimarSemTamanhoESemHistoricoMostraSemEstimativaEFora(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	out, err := rodarEstimarIni(t, dir, iniEstimar, "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "Fora da soma: 2 feature(s) sem estimativa")
	assert.Contains(t, out, "nenhuma feature com estimativa")
}

func TestEstimarSpecComControleNaoChegaAoTerminal(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	base := filepath.Join(dir, "sdd", "discovery", iniEstimar, "features")
	require.NoError(t, os.WriteFile(filepath.Join(base, "feat-\x1b[2J-x.md"), []byte("**Tamanho:** \x1b]0;x\x07M"), 0o644))
	out, err := rodarEstimarIni(t, dir, iniEstimar, "--dry-run")
	require.NoError(t, err)
	assert.NotContains(t, out, "\x1b")
	assert.False(t, strings.ContainsRune(out, '\x07'))
}

func TestEstimarLinkNoLugarDoArquivoNaoEscreveFora(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	alvo := filepath.Join(t.TempDir(), "alvo.txt")
	require.NoError(t, os.WriteFile(alvo, []byte("intocado"), 0o644))
	require.NoError(t, os.Symlink(alvo, arquivoEstimativa(dir)))
	_, err := rodarEstimarIni(t, dir, iniEstimar, "--forcar")
	assert.Error(t, err)
	dados, _ := os.ReadFile(alvo)
	assert.Equal(t, "intocado", string(dados))
}

func TestEstimarFlagsDaIniciativaSemArgumentoErram(t *testing.T) {
	dir := prepararIniciativaEstimar(t)
	for _, f := range []string{"--dry-run", "--forcar", "--congelar"} {
		_, err := rodarEstimarIni(t, dir, f)
		assert.Error(t, err, f)
	}
}

// resetarFlagsEstimar devolve as flags do comando ao estado inicial: o cobra guarda o valor entre execuções.
func resetarFlagsEstimar() {
	for _, f := range []string{"json", "dry-run", "forcar", "congelar", "calibracao"} {
		_ = estimarCmd.Flags().Set(f, "false")
		estimarCmd.Flags().Lookup(f).Changed = false
	}
}

func TestSaidaDeTextoAvisaTotaisSeparadosDeRealEEstimado(t *testing.T) {
	e := estimativa.Estimativa{
		Iniciativa: iniEstimar, Data: "2026-12-02", FraseSoma: estimativa.FraseSoma,
		Totais: []estimativa.Total{
			{Medicao: "real", Features: 1, Mediana: 300, Baixo: 100, Alto: 500},
			{Medicao: "estimado", Features: 1, Mediana: 3000, Baixo: 1000, Alto: 5000},
		},
	}
	var b strings.Builder
	require.NoError(t, escreverEstimarIniciativa(&b, e, "calibrando"))
	out := b.String()
	assert.Contains(t, out, "Real e estimado ficam em totais separados")
	assert.Contains(t, out, "Total (real): mediana 300, faixa 100–500")
	assert.Contains(t, out, "Total (estimado): mediana 3000, faixa 1000–5000")

	e.Totais = e.Totais[:1]
	b.Reset()
	require.NoError(t, escreverEstimarIniciativa(&b, e, "calibrando"))
	assert.NotContains(t, b.String(), "Real e estimado ficam")
}
