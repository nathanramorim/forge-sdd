package estimativa

import (
	"math"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pontos(vs ...int64) []Ponto {
	out := make([]Ponto, len(vs))
	for i, v := range vs {
		out[i] = Ponto{Total: v}
	}
	return out
}

func sequencia(n int) []Ponto {
	vs := make([]int64, n)
	for i := range vs {
		vs[i] = int64((i + 1) * 100)
	}
	return pontos(vs...)
}

func TestFaixaMedianaP25P75(t *testing.T) {
	r := Faixa(pontos(500, 100, 300, 200, 400, 600, 800, 700, 900, 1000, 1100, 1200, 1300, 1400, 1500))
	require.Equal(t, 15, r.N)
	assert.Equal(t, RotuloFaixa, r.Rotulo)
	assert.Equal(t, int64(800), *r.Mediana)
	assert.Equal(t, int64(450), *r.P25)
	assert.Equal(t, int64(1150), *r.P75)
	assert.Equal(t, int64(100), *r.Min)
	assert.Equal(t, int64(1500), *r.Max)
}

func TestFaixaMedianaParInterpola(t *testing.T) {
	r := Faixa(pontos(100, 200, 300, 400, 500, 600))
	assert.Equal(t, int64(350), *r.Mediana)
}

func TestRotuloAmostraPequenaAteQuinze(t *testing.T) {
	casos := []struct {
		n      int
		rotulo string
	}{{5, RotuloAmostraPequena}, {14, RotuloAmostraPequena}, {15, RotuloFaixa}, {16, RotuloFaixa}}
	for _, c := range casos {
		r := Faixa(sequencia(c.n))
		assert.Equal(t, c.rotulo, r.Rotulo, "n=%d", c.n)
		require.NotNil(t, r.Mediana, "n=%d", c.n)
		require.NotNil(t, r.Min, "n=%d", c.n)
		if c.n < 15 {
			assert.Nil(t, r.P25, "n=%d: amostra pequena mostra min-max, não p25-p75", c.n)
			assert.Nil(t, r.P75, "n=%d", c.n)
		} else {
			require.NotNil(t, r.P25, "n=%d", c.n)
			require.NotNil(t, r.P75, "n=%d", c.n)
		}
	}
}

func TestSemAmostraNaoInventaNumero(t *testing.T) {
	for _, n := range []int{0, 1, 4} {
		r := Faixa(sequencia(n))
		assert.Equal(t, RotuloSemEstimativa, r.Rotulo, "n=%d", n)
		assert.Equal(t, n, r.N)
		assert.Nil(t, r.Mediana, "n=%d", n)
		assert.Nil(t, r.P25, "n=%d", n)
		assert.Nil(t, r.P75, "n=%d", n)
		assert.Nil(t, r.Min, "n=%d", n)
		assert.Nil(t, r.Max, "n=%d", n)
		assert.Nil(t, r.MedianaCache, "n=%d", n)
		assert.Empty(t, r.Modelo, "n=%d", n)
		assert.Len(t, r.Observados, n)
	}
}

func TestFaixaValoresIguais(t *testing.T) {
	r := Faixa(pontos(7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7, 7))
	assert.Equal(t, int64(7), *r.Mediana)
	assert.Equal(t, int64(7), *r.P25)
	assert.Equal(t, int64(7), *r.P75)
}

func TestFaixaValoresEnormesNaoEstouram(t *testing.T) {
	m := int64(math.MaxInt64)
	r := Faixa(pontos(m, m, m-1, m, m, m-3))
	assert.Equal(t, 6, r.N)
	assert.GreaterOrEqual(t, *r.Mediana, m-3)
	assert.LessOrEqual(t, *r.Mediana, m)
	assert.Equal(t, m, *r.Max)
}

func TestFaixaModeloSoComApprovedENMinimo(t *testing.T) {
	ps := sequencia(5)
	for i := range ps {
		ps[i].Modelo = "opus"
		ps[i].Outcome = "approved"
	}
	ps[0].Modelo, ps[1].Modelo = "sonnet", "sonnet"
	ps[4].Outcome = "rejected"
	assert.Equal(t, "opus", Faixa(ps).Modelo)

	assert.Empty(t, Faixa(ps[:4]).Modelo, "n<5 não mostra modelo")
	for i := range ps {
		ps[i].Outcome = "rejected"
	}
	assert.Empty(t, Faixa(ps).Modelo, "sem approved não mostra modelo")
}

func TestFaixaCacheSoQuandoHouver(t *testing.T) {
	ps := sequencia(5)
	assert.Nil(t, Faixa(ps).MedianaCache)
	for i := range ps {
		ps[i].Cache = 1000
	}
	assert.Equal(t, int64(1000), *Faixa(ps).MedianaCache)
}

func reg(medicao, feature string, in, out int, agentes ...string) Registro {
	return Registro{Sessao: monitor.SessionMetrics{Medicao: medicao, Feature: feature, TokensInput: in, TokensOutput: out, AgentPath: agentes}}
}

func TestRealEEstimadoNuncaSomados(t *testing.T) {
	var regs []Registro
	for i := 0; i < 3; i++ {
		regs = append(regs, reg("real", "sdd/discovery/1-x/features/a.md", 100, 100, "builder"))
		regs = append(regs, reg("estimado", "sdd/discovery/1-x/features/a.md", 100, 100, "builder"))
	}
	regs = append(regs, reg("", "sdd/discovery/1-x/features/a.md", 100, 100, "builder")) // antigo = estimado
	c := Amostra(regs)
	assert.Len(t, c.Celulas[Celula{PapelBuilder, MedicaoReal}], 3)
	assert.Len(t, c.Celulas[Celula{PapelBuilder, MedicaoEstimado}], 4)
	for cel, ps := range c.Celulas {
		assert.NotEqual(t, 7, len(ps), "célula %v somou real e estimado", cel)
	}
	assert.Equal(t, RotuloSemEstimativa, Faixa(c.Celulas[Celula{PapelBuilder, MedicaoReal}]).Rotulo)
}

func TestAmostraDescartes(t *testing.T) {
	d1 := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	ok := reg("real", "x", 10, 5, "reviewer")
	ok.Data = d2
	ok2 := reg("real", "x", 10, 5, "reviewer")
	ok2.Data = d1
	c := Amostra([]Registro{
		ok, ok2,
		reg("resumo", "x", 10, 5, "builder"),
		reg("real", "x", 0, 0, "builder"),
		reg("real", "x", -1, 5, "builder"),
		reg("real", "x", 10, 5),
		reg("real", "x", 10, 5, "archive"),
	})
	assert.Equal(t, Descartes{Resumo: 1, Zeradas: 1, Invalidas: 1, SemPapel: 2}, c.Descartes)
	assert.Equal(t, 5, c.Descartes.Total())
	assert.Equal(t, d1, c.Inicio)
	assert.Equal(t, d2, c.Fim)
}

func TestAmostraVazia(t *testing.T) {
	c := Amostra(nil)
	assert.Empty(t, c.Celulas)
	assert.Zero(t, c.Descartes.Total())
	assert.True(t, c.Inicio.IsZero())
}

func TestAmostraSomaSaturada(t *testing.T) {
	c := Amostra([]Registro{reg("real", "x", math.MaxInt, math.MaxInt, "builder")})
	assert.Equal(t, int64(math.MaxInt64), c.Celulas[Celula{PapelBuilder, MedicaoReal}][0].Total)
}

func TestPapel(t *testing.T) {
	spec := &monitor.SpecMetrics{}
	casos := []struct {
		nome string
		m    monitor.SessionMetrics
		want string
	}{
		{"fix pelo arquivo", monitor.SessionMetrics{Feature: "sdd/discovery/9-x/fixes/fix-9-01-a.md", AgentPath: []string{"builder"}}, PapelFix},
		{"spec vira discovery", monitor.SessionMetrics{Feature: "sdd/discovery/9-x/discovery.md", Spec: spec, AgentPath: []string{"pm-architect"}}, PapelDiscovery},
		{"último agente reconhecido", monitor.SessionMetrics{AgentPath: []string{"orquestrador", "builder"}}, PapelBuilder},
		{"lider planner", monitor.SessionMetrics{AgentPath: []string{"lider", "planner"}}, PapelDiscovery},
		{"governance", monitor.SessionMetrics{AgentPath: []string{"lider", "builder", "governance"}}, PapelReviewer},
		{"sem papel", monitor.SessionMetrics{}, ""},
		{"desconhecido", monitor.SessionMetrics{AgentPath: []string{"archive"}}, ""},
	}
	for _, c := range casos {
		assert.Equal(t, c.want, Papel(c.m), c.nome)
	}
}
