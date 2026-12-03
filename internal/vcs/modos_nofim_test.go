package vcs

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func constituicaoDoModo(revisao, inicio string) string {
	return "| Campo | Valor |\n|---|---|\n| VCS / Work Item System | github |\n| Modo do atestado | local |\n" +
		"| Modo de revisão humana | " + revisao + " |\n| WIP humano | 3 |\n| Módulos permitidos | nenhum |\n" +
		"| Início automático do Builder | " + inicio + " |\n"
}

// TestModoNoFimNaoAprovaSpec: `no-fim` é um valor válido da Constituição da branch base, liga a esteira
// só com `Início automático = local` e nunca deixa a spec ser aprovada sem o dono (ADR-0035 D-8).
func TestModoNoFimNaoAprovaSpec(t *testing.T) {
	casos := []struct {
		revisao, inicio string
		fluida, semDono bool
	}{
		{"no-fim", "local", true, false},
		{"no-fim", "desligado", false, false}, // só um dos dois valores: confirma no merge
		{"com-humano", "local", false, false},
		{"sem-humano", "local", false, true}, // a exceção da spec inicial continua só do sem-humano
		{"sem-humano", "desligado", false, true},
	}
	for _, c := range casos {
		m, err := LeModosDaBranchBase(constituicaoDoModo(c.revisao, c.inicio))
		require.NoError(t, err, "%s/%s", c.revisao, c.inicio)
		assert.Equal(t, c.fluida, m.EsteiraFluida(), "%s/%s: esteira fluida", c.revisao, c.inicio)
		assert.Equal(t, c.semDono, m.SpecSemDono(), "%s/%s: spec sem o dono", c.revisao, c.inicio)
	}
}

func TestModoNoFimRecusaValorDesconhecido(t *testing.T) {
	for _, v := range []string{"No-Fim", "nofim", "no_fim", "fim", "no-fim,sem-humano", "no-fim; sem-humano"} {
		_, err := LeModosDaBranchBase(constituicaoDoModo(v, "local"))
		require.Error(t, err, "o valor %q não pode valer", v)
	}
}

func TestModosPadraoNaoLigamAEsteira(t *testing.T) {
	m, err := LeModosDaBranchBase("")
	require.NoError(t, err)
	assert.False(t, m.EsteiraFluida())
	assert.False(t, m.SpecSemDono())
}
