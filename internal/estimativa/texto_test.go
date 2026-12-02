package estimativa

import (
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/assert"
)

func TestSanitizarTextoRemoveCadaClasse(t *testing.T) {
	casos := map[string]string{
		"C0 ESC e BEL":   "a\x1b\x07b",
		"C0 nulo e tab":  "a\x00\tb",
		"DEL":            "a\x7fb",
		"C1":             "a\u0085\u009bb",
		"bidi embed":     "a\u202a\u202b\u202c\u202d\u202eb",
		"bidi isolados":  "a\u2066\u2067\u2068\u2069b",
		"marcas LRM RLM": "a\u200e\u200fb",
		"ALM":            "a\u061cb",
		"separadores":    "a\u2028\u2029b",
	}
	for nome, in := range casos {
		assert.Equal(t, "ab", SanitizarTexto(in), nome)
		for _, r := range SanitizarTexto(in) {
			assert.False(t, unicode.IsControl(r) || ehMarcaOculta(r), "%s: sobrou %U", nome, r)
		}
	}
	assert.Equal(t, "claude-sonnet-5", SanitizarTexto("claude-sonnet-5"))
}

func TestSanitizarTextoLimitaTamanho(t *testing.T) {
	assert.Len(t, []rune(SanitizarTexto(strings.Repeat("é", 500))), TamanhoMaxTexto)
}

func TestModeloMaisUsadoSanitizado(t *testing.T) {
	ps := sequencia(5)
	for i := range ps {
		ps[i].Outcome = "approved"
		ps[i].Modelo = "\x1b[2J\x1b]0;x\x07m\u202e"
	}
	assert.Equal(t, "[2J]0;xm", Faixa(ps).Modelo)
}
