package estimativa

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func i64(v int64) *int64 { return &v }

func estCong(ini string, feats ...FeatureEstimada) Estimativa {
	return Estimativa{Versao: VersaoArquivo, Iniciativa: ini, Congelada: true, Features: feats}
}

func featEst(nome string, mediana int64) FeatureEstimada {
	return FeatureEstimada{Nome: nome, Tipo: TipoFeature, Tamanho: "M", Mediana: i64(mediana)}
}

func sessao(nome, papel, medicao string, total int) monitor.SessionMetrics {
	return monitor.SessionMetrics{
		Feature: "sdd/discovery/900-x/features/" + nome, AgentPath: []string{papel},
		Medicao: medicao, TokensInput: total,
	}
}

// parReal devolve builder+reviewer reais que somam total.
func parReal(nome string, total int) []monitor.SessionMetrics {
	return []monitor.SessionMetrics{sessao(nome, "builder", "real", total/2), sessao(nome, "reviewer", "real", total-total/2)}
}

// nFeatures monta n features, todas com estimado 100 e o real dado.
func nFeatures(n int, real int) ([]Estimativa, []monitor.SessionMetrics) {
	var fs []FeatureEstimada
	var ss []monitor.SessionMetrics
	for i := 0; i < n; i++ {
		nome := fmt.Sprintf("feat-900-%02d-a.md", i)
		fs = append(fs, featEst(nome, 100))
		ss = append(ss, parReal(nome, real)...)
	}
	return []Estimativa{estCong("900-x", fs...)}, ss
}

func TestCalibraErroMedianoPorFeature(t *testing.T) {
	ests := []Estimativa{estCong("900-x",
		featEst("feat-900-01-a.md", 100), featEst("feat-900-02-b.md", 200), featEst("feat-900-03-c.md", 300))}
	var ss []monitor.SessionMetrics
	ss = append(ss, parReal("feat-900-01-a.md", 200)...) // |200-100|/200 = 50 %
	ss = append(ss, parReal("feat-900-02-b.md", 200)...) // 0 %
	ss = append(ss, parReal("feat-900-03-c.md", 200)...) // |200-300|/200 = 50 %

	c := Calibrar(ests, ss)

	assert.Equal(t, 3, c.Avaliadas)
	assert.InDelta(t, 0.5, c.ErroMediano, 1e-9)
	assert.EqualValues(t, 50, c.ErroMedianoPct)
	require.Len(t, c.MaioresDiferenca, 3)
	assert.InDelta(t, 0.5, c.MaioresDiferenca[0].Erro, 1e-9)
	assert.Equal(t, "feat-900-02-b.md", c.MaioresDiferenca[2].Nome)
}

func TestCalibraMedianaDeNParEhMediaDosDoMeio(t *testing.T) {
	assert.InDelta(t, 0.3, medianaFloat([]float64{0.1, 0.2, 0.4, 0.9}), 1e-9)
	assert.InDelta(t, 0.2, medianaFloat([]float64{0.9, 0.2, 0.1}), 1e-9)
}

func TestCalibraSoAsCincoMaioresDiferencas(t *testing.T) {
	var fs []FeatureEstimada
	var ss []monitor.SessionMetrics
	for i := 0; i < 8; i++ {
		nome := fmt.Sprintf("feat-900-%02d-a.md", i)
		fs = append(fs, featEst(nome, 100))
		ss = append(ss, parReal(nome, 100+(i+1)*10)...)
	}
	c := Calibrar([]Estimativa{estCong("900-x", fs...)}, ss)
	assert.Equal(t, 8, c.Avaliadas)
	require.Len(t, c.MaioresDiferenca, MaxMaioresDiferencas)
	for i := 1; i < len(c.MaioresDiferenca); i++ {
		assert.GreaterOrEqual(t, c.MaioresDiferenca[i-1].Erro, c.MaioresDiferenca[i].Erro)
	}
}

func TestEstimadoNaoContaComoReal(t *testing.T) {
	ests := []Estimativa{estCong("900-x", featEst("feat-900-01-a.md", 100), featEst("feat-900-02-b.md", 100))}
	ss := []monitor.SessionMetrics{
		sessao("feat-900-01-a.md", "builder", "estimado", 5000),
		sessao("feat-900-01-a.md", "reviewer", "estimado", 5000),
	}
	ss = append(ss, parReal("feat-900-02-b.md", 100)...)

	c := Calibrar(ests, ss)

	assert.Equal(t, 1, c.Avaliadas, "a feature só com sessões estimadas fica fora do n")
	assert.Equal(t, 1, c.SemMedicaoReal)
	assert.Equal(t, []string{"feat-900-01-a.md"}, c.NomesSemReal)
	assert.EqualValues(t, 0, c.ErroMedianoPct, "o estimado de 10000 não pode entrar no erro")
}

func TestCalibraRealNaoSomaEstimado(t *testing.T) {
	ests := []Estimativa{estCong("900-x", featEst("feat-900-01-a.md", 100))}
	ss := append(parReal("feat-900-01-a.md", 100), sessao("feat-900-01-a.md", "builder", "estimado", 9000))
	c := Calibrar(ests, ss)
	require.Len(t, c.MaioresDiferenca, 1)
	assert.EqualValues(t, 100, c.MaioresDiferenca[0].Real)
}

func TestCalibraSessaoSemMedicaoContaComoEstimada(t *testing.T) {
	ests := []Estimativa{estCong("900-x", featEst("feat-900-01-a.md", 100))}
	c := Calibrar(ests, []monitor.SessionMetrics{sessao("feat-900-01-a.md", "builder", "", 100)})
	assert.Equal(t, 0, c.Avaliadas)
	assert.Equal(t, 1, c.SemMedicaoReal)
}

func TestCalibraRealIncompletoFicaFora(t *testing.T) {
	ests := []Estimativa{estCong("900-x", featEst("feat-900-01-a.md", 100))}
	c := Calibrar(ests, []monitor.SessionMetrics{sessao("feat-900-01-a.md", "builder", "real", 100)})
	assert.Equal(t, 0, c.Avaliadas)
	assert.Equal(t, 1, c.Incompletas)
}

func TestCalibraFixUsaSoSessoesDeFix(t *testing.T) {
	ests := []Estimativa{estCong("900-x", FeatureEstimada{Nome: "fix-900-01-a.md", Tipo: TipoFix, Mediana: i64(100)})}
	ss := []monitor.SessionMetrics{sessao("fix-900-01-a.md", "builder", "real", 150)}
	c := Calibrar(ests, ss)
	assert.Equal(t, 1, c.Avaliadas)
	assert.EqualValues(t, 33, c.ErroMedianoPct) // |150-100|/150
}

func TestCalibraSemSessoesESemEstimativa(t *testing.T) {
	ests := []Estimativa{estCong("900-x", featEst("feat-900-01-a.md", 100), FeatureEstimada{Nome: "feat-900-02-b.md", Tipo: TipoFeature})}
	c := Calibrar(ests, nil)
	assert.Equal(t, 1, c.SemSessoes)
	assert.Equal(t, 1, c.SemEstimativa)
	assert.Equal(t, RotuloCalibrando, c.Rotulo)
}

func TestCalibraNuncaDividePorZeroNemPropagaNumeroInvalido(t *testing.T) {
	ests := []Estimativa{estCong("900-x",
		featEst("feat-900-01-a.md", 100), featEst("feat-900-02-b.md", 0), featEst("feat-900-03-c.md", -5))}
	ss := []monitor.SessionMetrics{
		sessao("feat-900-01-a.md", "builder", "real", 0), sessao("feat-900-01-a.md", "reviewer", "real", 0), // real = 0
		sessao("feat-900-02-b.md", "builder", "real", 10), sessao("feat-900-02-b.md", "reviewer", "real", 10),
		sessao("feat-900-03-c.md", "builder", "real", -7), sessao("feat-900-03-c.md", "reviewer", "real", 10),
	}
	c := Calibrar(ests, ss)
	assert.Equal(t, 0, c.Avaliadas)
	assert.False(t, math.IsNaN(c.ErroMediano) || math.IsInf(c.ErroMediano, 0))
	assert.Equal(t, 2, c.Invalidas, "estimado zero e negativo são inválidos")
	assert.Equal(t, 1, c.SemSessoes, "real 0 não vira divisão por zero: não há sessão válida")
	assert.GreaterOrEqual(t, c.Leitura.SessoesInvalidas, 3, "sessões zeradas ou negativas são contadas")
}

func TestCalibraNumerosEnormesNaoEstouram(t *testing.T) {
	enorme := []monitor.SessionMetrics{
		{Feature: "feat-900-01-a.md", AgentPath: []string{"builder"}, Medicao: "real", TokensInput: math.MaxInt, TokensOutput: math.MaxInt},
		{Feature: "feat-900-01-a.md", AgentPath: []string{"reviewer"}, Medicao: "real", TokensInput: math.MaxInt, TokensOutput: 5},
	}
	c := Calibrar([]Estimativa{estCong("900-x", featEst("feat-900-01-a.md", math.MaxInt64))}, enorme)
	assert.Equal(t, 1, c.Avaliadas)
	assert.False(t, math.IsNaN(c.ErroMediano) || math.IsInf(c.ErroMediano, 0))

	c = Calibrar([]Estimativa{estCong("900-x", featEst("feat-900-01-a.md", 1))}, enorme)
	assert.LessOrEqual(t, c.ErroMedianoPct, int64(MaxErroPct))
	assert.False(t, math.IsNaN(c.ErroMediano) || math.IsInf(c.ErroMediano, 0))

	// erro gigante (real minúsculo contra estimado enorme) fica no teto, sem estourar
	c = Calibrar([]Estimativa{estCong("900-x", featEst("feat-900-01-a.md", math.MaxInt64))}, parReal("feat-900-01-a.md", 2))
	assert.EqualValues(t, MaxErroPct, c.ErroMedianoPct)
}

func TestCalibraNomeRepetidoComTamanhosDiferentesFicaFora(t *testing.T) {
	a := featEst("feat-900-01-a.md", 100)
	b := featEst("feat-900-01-a.md", 100)
	b.Tamanho = "L"
	ests := []Estimativa{estCong("900-x", a), estCong("901-y", b)}
	c := Calibrar(ests, parReal("feat-900-01-a.md", 100))
	assert.Equal(t, 0, c.Avaliadas)
	assert.Equal(t, 1, c.Ambiguas)
}

func TestCalibraNomeRepetidoIgualNaoDuplicaAvaliacao(t *testing.T) {
	a := featEst("feat-900-01-a.md", 100)
	ests := []Estimativa{estCong("900-x", a), estCong("901-y", a)}
	c := Calibrar(ests, parReal("feat-900-01-a.md", 100))
	assert.Equal(t, 1, c.Avaliadas)
	assert.Equal(t, 0, c.Ambiguas)
}

func TestCalibraLigaPeloNomeBaseDoArquivo(t *testing.T) {
	ests := []Estimativa{estCong("900-x", featEst("feat-900-01-a.md", 100))}
	ss := []monitor.SessionMetrics{
		{Feature: "sdd/archive/discovery/900-x/features/feat-900-01-a.md", AgentPath: []string{"builder"}, Medicao: "real", TokensInput: 50},
		{Feature: "feat-900-01-a.md", AgentPath: []string{"reviewer"}, Medicao: "real", TokensInput: 50},
		{Feature: "feat-900-99-outra.md", AgentPath: []string{"builder"}, Medicao: "real", TokensInput: 9999},
	}
	c := Calibrar(ests, ss)
	require.Equal(t, 1, c.Avaliadas)
	assert.EqualValues(t, 100, c.MaioresDiferenca[0].Real)
}

func TestRotuloCalibrandoAteQuinze(t *testing.T) {
	for _, tc := range []struct {
		n      int
		real   int
		rotulo string
	}{
		{0, 100, "calibrando"},
		{14, 100, "calibrando"}, // erro 0 %, mas só 14 features
		{15, 100, "calibrada"},
		{16, 100, "calibrada"},
		{14, 400, "calibrando"}, // erro 75 %, ainda calibrando
		{15, 400, "fora da meta (erro mediano 75 %)"},
		{16, 400, "fora da meta (erro mediano 75 %)"},
	} {
		ests, ss := nFeatures(tc.n, tc.real)
		c := Calibrar(ests, ss)
		assert.Equal(t, tc.n, c.Avaliadas)
		assert.Equal(t, tc.rotulo, Rotulo(c), "n=%d real=%d", tc.n, tc.real)
		assert.Equal(t, tc.rotulo, c.Rotulo)
	}
}

func TestRotuloLimiteDaMetaComArredondamento(t *testing.T) {
	// estimado 100; o erro é |real-100|/real.
	for _, tc := range []struct {
		real   int
		pct    int64
		rotulo string
	}{
		{160, 38, "calibrada"},                        // 37,5 % arredonda para 38
		{166, 40, "calibrada"},                        // 39,76 % arredonda para 40
		{167, 40, "calibrada"},                        // 40,12 % arredonda para 40
		{168, 40, "calibrada"},                        // 40,48 % arredonda para 40
		{169, 41, "fora da meta (erro mediano 41 %)"}, // 40,83 % arredonda para 41
		{170, 41, "fora da meta (erro mediano 41 %)"}, // 41,18 % arredonda para 41
	} {
		ests, ss := nFeatures(15, tc.real)
		c := Calibrar(ests, ss)
		assert.Equal(t, tc.pct, c.ErroMedianoPct, "real=%d", tc.real)
		assert.Equal(t, tc.rotulo, c.Rotulo, "real=%d", tc.real)
	}
}

func TestRotuloLimiteExatoDe40e41(t *testing.T) {
	c := Calibracao{Avaliadas: 15, ErroMedianoPct: 40}
	assert.Equal(t, "calibrada", Rotulo(c))
	c.ErroMedianoPct = 41
	assert.Equal(t, "fora da meta (erro mediano 41 %)", Rotulo(c))
	c.ErroMedianoPct = MaxErroPct
	assert.Contains(t, Rotulo(c), "mais de")
	c = Calibracao{Avaliadas: 14, ErroMedianoPct: 0}
	assert.Equal(t, "calibrando", Rotulo(c))
}

func TestPctArredondaEmVezDeTruncar(t *testing.T) {
	assert.EqualValues(t, 41, pct(0.405))
	assert.EqualValues(t, 40, pct(0.404))
	assert.EqualValues(t, 0, pct(0))
}

func TestMetodoEDefinicaoNaCalibracao(t *testing.T) {
	c := Calibrar(nil, nil)
	assert.Contains(t, c.Metodo, "mediana")
	assert.Contains(t, c.Metodo, "|real − estimado| / real")
	assert.Equal(t, DefinicaoToken, c.Definicao)
	assert.NotNil(t, c.MaioresDiferenca)
}

// --- leitura dos congelados ---

func gravarEst(t *testing.T, raiz, ini string, congelada bool, mod ...func(*Estimativa)) string {
	t.Helper()
	e := estCong(ini, featEst("feat-900-01-a.md", 100))
	e.Congelada = congelada
	for _, m := range mod {
		m(&e)
	}
	dados, err := Renderizar(e)
	require.NoError(t, err)
	pasta := filepath.Join(raiz, ini)
	require.NoError(t, os.MkdirAll(pasta, 0o755))
	alvo := filepath.Join(pasta, NomeArquivo)
	require.NoError(t, os.WriteFile(alvo, dados, 0o644))
	return alvo
}

func TestLerCongeladasLeDiscoveryEArchive(t *testing.T) {
	dir := t.TempDir()
	gravarEst(t, filepath.Join(dir, "sdd", "discovery"), "900-x", true)
	gravarEst(t, filepath.Join(dir, "sdd", "archive", "discovery"), "800-y", true)
	gravarEst(t, filepath.Join(dir, "sdd", "discovery"), "901-rasc", false)

	res, d := LerCongeladas(dir)

	require.Len(t, res, 2)
	assert.ElementsMatch(t, []string{"900-x", "800-y"}, []string{res[0].Iniciativa, res[1].Iniciativa})
	assert.Equal(t, 1, d.Rascunhos, "o rascunho é contado, não escondido")
}

func TestLerCongeladasUsaONomeDaPastaNaoODoArquivo(t *testing.T) {
	dir := t.TempDir()
	gravarEst(t, filepath.Join(dir, "sdd", "discovery"), "900-x", true, func(e *Estimativa) { e.Iniciativa = "\x1b[2Jfalso" })
	res, _ := LerCongeladas(dir)
	require.Len(t, res, 1)
	assert.Equal(t, "900-x", res[0].Iniciativa)
}

func TestLerCongeladasContaOQueNaoDaParaLer(t *testing.T) {
	dir := t.TempDir()
	disc := filepath.Join(dir, "sdd", "discovery")
	gravarEst(t, disc, "900-ok", true)

	alvo := gravarEst(t, disc, "901-malformado", true)
	require.NoError(t, os.WriteFile(alvo, []byte("```json\n{nao e json\n```"), 0o644))
	alvo = gravarEst(t, disc, "902-tipo", true)
	require.NoError(t, os.WriteFile(alvo, []byte("```json\n{\"versao\":\"um\",\"features\":7}\n```\n"), 0o644))
	alvo = gravarEst(t, disc, "903-grande", true)
	require.NoError(t, os.WriteFile(alvo, []byte(strings.Repeat("x", MaxBytesArquivo+10)), 0o644))
	alvo = gravarEst(t, disc, "904-link", true)
	fora := filepath.Join(t.TempDir(), "fora.md")
	require.NoError(t, os.Rename(alvo, fora))
	require.NoError(t, os.Symlink(fora, alvo))
	// pasta da iniciativa como link simbólico
	externa := t.TempDir()
	gravarEst(t, externa, "905-pasta", true)
	require.NoError(t, os.Symlink(filepath.Join(externa, "905-pasta"), filepath.Join(disc, "905-pasta")))

	res, d := LerCongeladas(dir)

	require.Len(t, res, 1)
	assert.Equal(t, "900-ok", res[0].Iniciativa)
	assert.Equal(t, 3, d.Ilegiveis, "malformado, tipo errado e grande demais")
	assert.Equal(t, 2, d.Recusados, "link no arquivo e link na pasta da iniciativa")
}

func TestLerCongeladasRaizDoArchiveComoLinkEhRecusada(t *testing.T) {
	dir := t.TempDir()
	fora := t.TempDir()
	gravarEst(t, fora, "800-y", true)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "archive"), 0o755))
	require.NoError(t, os.Symlink(fora, filepath.Join(dir, "sdd", "archive", "discovery")))
	res, d := LerCongeladas(dir)
	assert.Empty(t, res)
	assert.Equal(t, 1, d.Recusados)
}

func TestLerCongeladasLimitaAQuantidadeDeIniciativas(t *testing.T) {
	dir := t.TempDir()
	disc := filepath.Join(dir, "sdd", "discovery")
	for i := 0; i < MaxIniciativasCalibracao+3; i++ {
		require.NoError(t, os.MkdirAll(filepath.Join(disc, fmt.Sprintf("%d-x", i+1)), 0o755))
	}
	_, d := LerCongeladas(dir)
	assert.True(t, d.Truncada)
}

func TestLerCongeladasSemPastasNaoFalha(t *testing.T) {
	res, d := LerCongeladas(t.TempDir())
	assert.Empty(t, res)
	assert.Equal(t, DescartesLeitura{}, d)
}

func TestLerCongeladasNomeHostilNaoChegaSemSanitizar(t *testing.T) {
	dir := t.TempDir()
	gravarEst(t, filepath.Join(dir, "sdd", "discovery"), "900-x", true, func(e *Estimativa) {
		e.Features[0].Nome = "feat\x1b]0;x\x07-‮A.md"
	})
	res, _ := LerCongeladas(dir)
	require.Len(t, res, 1)
	assert.NotContains(t, res[0].Features[0].Nome, "\x1b")
	assert.NotContains(t, res[0].Features[0].Nome, "‮")
}
