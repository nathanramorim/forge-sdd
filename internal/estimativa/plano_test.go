package estimativa

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const iniTeste = "900-teste"

var hojeTeste = time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

func novaIniciativa(t *testing.T, specs map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for caminho, conteudo := range specs {
		p := filepath.Join(dir, "sdd", "discovery", iniTeste, caminho)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(conteudo), 0o644))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery", iniTeste), 0o755))
	return dir
}

func spec(tamanho string) string {
	return "# feat\n\n**Tamanho:** " + tamanho + "\n\n## Critérios de Aceitação Executáveis\n\n```bash\nset -o pipefail\n# comentário\ngo build ./...\ngo test ./...\n```\n"
}

// historicoCom cria n features de um tamanho com builder e reviewer reais.
func historicoCom(n int, tamanho string, base int) (Historico, []Registro) {
	tamanhos := map[string]string{}
	var regs []Registro
	for i := 0; i < n; i++ {
		nome := fmt.Sprintf("feat-%s-%d.md", tamanho, i)
		tamanhos[nome] = tamanho
		for _, papel := range []string{"builder", "reviewer"} {
			regs = append(regs, Registro{Sessao: monitor.SessionMetrics{
				Feature: "sdd/discovery/x/features/" + nome, AgentPath: []string{papel}, Medicao: "real",
				TokensInput: base + i*10, TokensOutput: 5,
			}})
		}
	}
	return ConstruirHistorico(regs, tamanhos), regs
}

func TestEstimativaPorFeatureESomaDaIniciativa(t *testing.T) {
	dir := novaIniciativa(t, map[string]string{
		"features/feat-a.md": spec("`M`"),
		"features/feat-b.md": spec("M"),
		"fixes/fix-a.md":     spec("S"),
	})
	specs, err := LerSpecs(dir, iniTeste)
	require.NoError(t, err)
	require.Len(t, specs, 3)

	h, _ := historicoCom(6, "M", 1000)
	e := EstimarIniciativa(iniTeste, specs, h, hojeTeste)

	var feats int
	for _, f := range e.Features {
		if f.Tipo == TipoFeature {
			feats++
			assert.Equal(t, OrigemCelula, f.Origem)
			assert.Equal(t, 6, f.N)
			assert.Equal(t, RotuloAmostraPequena, f.Rotulo)
			require.NotNil(t, f.Mediana)
			assert.Equal(t, "min-max", f.Faixa)
			assert.Equal(t, 3, f.Criterios)
		}
	}
	assert.Equal(t, 2, feats)
	require.Len(t, e.Totais, 1)
	assert.Equal(t, MedicaoReal, e.Totais[0].Medicao)
	assert.Equal(t, 2, e.Totais[0].Features)
	assert.Equal(t, 2**e.Features[0].Mediana, e.Totais[0].Mediana)
	assert.Equal(t, 1, e.SemEstimativa) // o fix não tem amostra do papel fix
	assert.Equal(t, FraseSoma, e.FraseSoma)
}

func TestCaiParaFaixaDoPapelSemAmostraDoTamanho(t *testing.T) {
	dir := novaIniciativa(t, map[string]string{"features/feat-a.md": spec("L")})
	specs, err := LerSpecs(dir, iniTeste)
	require.NoError(t, err)
	h, _ := historicoCom(6, "M", 1000) // só há amostra do tamanho M
	e := EstimarIniciativa(iniTeste, specs, h, hojeTeste)

	f := e.Features[0]
	assert.Equal(t, OrigemPapel, f.Origem)
	assert.Contains(t, f.Nota, "sem amostra para o tamanho L")
	require.NotNil(t, f.Mediana)
	// builder + reviewer, 6 sessões cada, mediana por papel somada
	assert.Equal(t, int64(2*(1000+25+5)), *f.Mediana)
}

func TestSemTamanhoOuEstranhoUsaFaixaDoPapelComNota(t *testing.T) {
	dir := novaIniciativa(t, map[string]string{
		"features/feat-a.md": "# sem tamanho\n",
		"features/feat-b.md": "**Tamanho:** XL gigante\n",
		"features/feat-c.md": "**Tamanho:** \x1b[2JM\n",
	})
	specs, err := LerSpecs(dir, iniTeste)
	require.NoError(t, err)
	h, _ := historicoCom(6, "M", 1000)
	e := EstimarIniciativa(iniTeste, specs, h, hojeTeste)
	notas := map[string]string{}
	for _, f := range e.Features {
		assert.Equal(t, OrigemPapel, f.Origem)
		assert.Empty(t, f.Tamanho)
		notas[f.Nome] = f.Nota
	}
	assert.Equal(t, "sem tamanho", notas["feat-a.md"])
	assert.Equal(t, "tamanho não reconhecido", notas["feat-b.md"])
	assert.Equal(t, "tamanho não reconhecido", notas["feat-c.md"])
}

func TestFeatureSemEstimativaForaDaSoma(t *testing.T) {
	dir := novaIniciativa(t, map[string]string{
		"features/feat-a.md": spec("M"),
		"features/feat-b.md": spec("M"),
	})
	specs, err := LerSpecs(dir, iniTeste)
	require.NoError(t, err)
	e := EstimarIniciativa(iniTeste, specs, Historico{PorTamanho: map[CelulaTamanho][]Ponto{}, Conjunto: Conjunto{Celulas: map[Celula][]Ponto{}}}, hojeTeste)
	assert.Equal(t, 2, e.SemEstimativa)
	assert.Empty(t, e.Totais)
	md, err := Renderizar(e)
	require.NoError(t, err)
	assert.Contains(t, string(md), "Fora da soma:** 2 feature(s) sem estimativa")
	assert.Contains(t, string(md), "nenhuma feature com estimativa")
	for _, f := range e.Features {
		assert.Nil(t, f.Mediana)
		assert.Equal(t, RotuloSemEstimativa, f.Rotulo)
	}
}

func TestSemEstimativaNaoEntraNaSomaMasAvisa(t *testing.T) {
	dir := novaIniciativa(t, map[string]string{
		"features/feat-a.md": spec("M"),
		"fixes/fix-a.md":     spec("S"),
	})
	specs, _ := LerSpecs(dir, iniTeste)
	h, _ := historicoCom(5, "M", 1000)
	e := EstimarIniciativa(iniTeste, specs, h, hojeTeste)
	require.Len(t, e.Totais, 1)
	assert.Equal(t, 1, e.Totais[0].Features)
	assert.Equal(t, 1, e.SemEstimativa)
	md, _ := Renderizar(e)
	assert.Contains(t, string(md), "soma simples das faixas, não é intervalo de confiança")
	assert.Contains(t, string(md), "Fora da soma:** 1 feature(s)")
}

func TestRealEEstimadoNuncaSomam(t *testing.T) {
	regs := []Registro{}
	tamanhos := map[string]string{}
	for i := 0; i < 5; i++ {
		nome := fmt.Sprintf("feat-r-%d.md", i)
		tamanhos[nome] = "M"
		for _, medicao := range []string{"real", "estimado"} {
			for _, papel := range []string{"builder", "reviewer"} {
				regs = append(regs, Registro{Sessao: monitor.SessionMetrics{Feature: nome, AgentPath: []string{papel}, Medicao: medicao, TokensInput: 100, TokensOutput: 1}})
			}
		}
	}
	h := ConstruirHistorico(regs, tamanhos)
	assert.Len(t, h.PorTamanho[CelulaTamanho{"M", MedicaoReal}], 5)
	assert.Len(t, h.PorTamanho[CelulaTamanho{"M", MedicaoEstimado}], 5)
	for _, p := range h.PorTamanho[CelulaTamanho{"M", MedicaoReal}] {
		assert.Equal(t, int64(202), p.Total) // só builder real + reviewer real
	}
}

func TestHistoricoContaFeaturesForaDaCelula(t *testing.T) {
	regs := []Registro{
		{Sessao: monitor.SessionMetrics{Feature: "feat-x.md", AgentPath: []string{"builder"}, Medicao: "real", TokensInput: 10}},
		{Sessao: monitor.SessionMetrics{Feature: "feat-y.md", AgentPath: []string{"builder"}, Medicao: "real", TokensInput: 10}},
		{Sessao: monitor.SessionMetrics{Feature: "feat-y.md", AgentPath: []string{"reviewer"}, Medicao: "real", TokensInput: 10}},
	}
	h := ConstruirHistorico(regs, map[string]string{"feat-x.md": "M"})
	assert.Equal(t, 2, h.ForaDaCelula) // x sem reviewer; y sem tamanho
	assert.Empty(t, h.PorTamanho)
}

func TestLerSpecsGiganteLeituraLimitada(t *testing.T) {
	gigante := "**Tamanho:** M\n" + strings.Repeat("x", 5<<20) + "\n**Tamanho:** L\n"
	dir := novaIniciativa(t, map[string]string{"features/feat-g.md": gigante})
	specs, err := LerSpecs(dir, iniTeste)
	require.NoError(t, err)
	require.Len(t, specs, 1)
	assert.Equal(t, "M", specs[0].Tamanho)
	assert.Equal(t, int64(len(gigante)), specs[0].Bytes)
}

func TestLerSpecsNomeHostilESanitizado(t *testing.T) {
	dir := novaIniciativa(t, map[string]string{"features/ok.md": "x"})
	nome := "a|b`c‮\x1b[2J.md"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sdd", "discovery", iniTeste, "features", nome), []byte("x"), 0o644))
	specs, err := LerSpecs(dir, iniTeste)
	require.NoError(t, err)
	for _, s := range specs {
		assert.Regexp(t, `^[A-Za-z0-9._-]+$`, s.Nome)
	}
}

func TestLerSpecsLinkSimbolicoEIlegivel(t *testing.T) {
	dir := novaIniciativa(t, map[string]string{"features/ok.md": spec("M")})
	segredo := filepath.Join(t.TempDir(), "segredo.md")
	require.NoError(t, os.WriteFile(segredo, []byte("**Tamanho:** L\n"), 0o644))
	require.NoError(t, os.Symlink(segredo, filepath.Join(dir, "sdd", "discovery", iniTeste, "features", "link.md")))
	specs, err := LerSpecs(dir, iniTeste)
	require.NoError(t, err)
	require.Len(t, specs, 2)
	var ilegiveis int
	for _, s := range specs {
		if s.Ilegivel {
			ilegiveis++
			assert.Empty(t, s.Tamanho)
		}
	}
	assert.Equal(t, 1, ilegiveis)
	e := EstimarIniciativa(iniTeste, specs, Historico{}, hojeTeste)
	assert.Equal(t, 1, e.Ilegiveis)
	assert.Equal(t, 2, e.SemEstimativa)
}

func TestLerSpecsIniciativaInexistenteEIdHostil(t *testing.T) {
	dir := novaIniciativa(t, nil)
	_, err := LerSpecs(dir, "999-nao-existe")
	assert.ErrorIs(t, err, ErrIniciativaInexistente)
	for _, id := range []string{"../x", "a/b", "..", "", "900-teste/..", "900-teste\x00"} {
		_, err := LerSpecs(dir, id)
		assert.Error(t, err, id)
	}
}

func TestPastaDaIniciativaLinkParaForaRecusada(t *testing.T) {
	dir := t.TempDir()
	fora := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery"), 0o755))
	require.NoError(t, os.Symlink(fora, filepath.Join(dir, "sdd", "discovery", "901-link")))
	_, err := LerSpecs(dir, "901-link")
	assert.ErrorIs(t, err, ErrForaDaIniciativa)
}

func TestTamanhosDoProjetoIgnoraAmbiguos(t *testing.T) {
	dir := t.TempDir()
	for ini, tam := range map[string]string{"1-a": "S", "2-b": "M"} {
		p := filepath.Join(dir, "sdd", "discovery", ini, "features")
		require.NoError(t, os.MkdirAll(p, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(p, "feat-dup.md"), []byte("**Tamanho:** "+tam), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(p, "feat-"+ini+".md"), []byte("**Tamanho:** "+tam), 0o644))
	}
	m := TamanhosDoProjeto(dir)
	assert.NotContains(t, m, "feat-dup.md")
	assert.Equal(t, "S", m["feat-1-a.md"])
	assert.Equal(t, "M", m["feat-2-b.md"])
}

func historicoManual(real, estimado []int64, tamanhoReal, tamanhoEstimado string) Historico {
	h := Historico{PorTamanho: map[CelulaTamanho][]Ponto{}, Conjunto: Conjunto{Celulas: map[Celula][]Ponto{}}}
	h.PorTamanho[CelulaTamanho{tamanhoReal, MedicaoReal}] = pontos(real...)
	h.PorTamanho[CelulaTamanho{tamanhoEstimado, MedicaoEstimado}] = pontos(estimado...)
	return h
}

func TestTotaisRealEEstimadoSeparadosPorValor(t *testing.T) {
	h := historicoManual([]int64{100, 200, 300, 400, 500}, []int64{1000, 2000, 3000, 4000, 5000}, "M", "S")
	specs := []Spec{
		{Nome: "feat-r.md", Tipo: TipoFeature, Tamanho: "M"},
		{Nome: "feat-e.md", Tipo: TipoFeature, Tamanho: "S"},
	}
	e := EstimarIniciativa(iniTeste, specs, h, hojeTeste)
	require.Len(t, e.Totais, 2)
	assert.Equal(t, Total{Medicao: MedicaoReal, Features: 1, Mediana: 300, Baixo: 100, Alto: 500}, e.Totais[0])
	assert.Equal(t, Total{Medicao: MedicaoEstimado, Features: 1, Mediana: 3000, Baixo: 1000, Alto: 5000}, e.Totais[1])
}

func TestTotalSomaBaixoEAltoPorValor(t *testing.T) {
	h := historicoManual([]int64{100, 200, 300, 400, 500}, []int64{1, 2, 3, 4, 5}, "M", "S")
	specs := []Spec{
		{Nome: "feat-a.md", Tipo: TipoFeature, Tamanho: "M"},
		{Nome: "feat-b.md", Tipo: TipoFeature, Tamanho: "M"},
	}
	e := EstimarIniciativa(iniTeste, specs, h, hojeTeste)
	require.Len(t, e.Totais, 1)
	assert.Equal(t, Total{Medicao: MedicaoReal, Features: 2, Mediana: 600, Baixo: 200, Alto: 1000}, e.Totais[0])
}

func TestTotalSatura(t *testing.T) {
	const max = int64(1<<63 - 1)
	h := historicoManual([]int64{max, max, max, max, max}, []int64{1, 2, 3, 4, 5}, "M", "S")
	specs := []Spec{
		{Nome: "feat-a.md", Tipo: TipoFeature, Tamanho: "M"},
		{Nome: "feat-b.md", Tipo: TipoFeature, Tamanho: "M"},
	}
	e := EstimarIniciativa(iniTeste, specs, h, hojeTeste)
	require.Len(t, e.Totais, 1)
	assert.Equal(t, max, e.Totais[0].Mediana)
	assert.Equal(t, max, e.Totais[0].Baixo)
	assert.Equal(t, max, e.Totais[0].Alto)
}

func TestTamanhoDepoisDoLimiteDeLeituraNaoEnxerga(t *testing.T) {
	conteudo := strings.Repeat("x", MaxBytesLeituraSpec+10) + "\n**Tamanho:** L\n"
	dir := novaIniciativa(t, map[string]string{"features/feat-t.md": conteudo})
	specs, err := LerSpecs(dir, iniTeste)
	require.NoError(t, err)
	require.Len(t, specs, 1)
	assert.Empty(t, specs[0].Tamanho)
	assert.Equal(t, "sem tamanho", specs[0].TamanhoNota)
}
