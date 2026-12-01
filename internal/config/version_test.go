package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVersaoDoBinario(t *testing.T) {
	t.Cleanup(func() { SetBinaryVersion("") })

	SetBinaryVersion("")
	assert.Equal(t, "dev", BinaryVersion())

	SetBinaryVersion("9.9.9-teste")
	assert.Equal(t, "9.9.9-teste", BinaryVersion())
	assert.Equal(t, "9.9.9-teste", Defaults().SddVersion)
}

func TestVersaoMenor_PreLancamentoAntesDaFinal(t *testing.T) {
	casos := []struct {
		a, b string
		quer bool
	}{
		{"4.9.1-beta", "5.0.0", true},
		{"5.0.0-beta", "5.0.0", true},
		{"5.0.0", "5.0.0", false},
		{"5.0.0", "5.0.0-beta", false},
		{"5.0.0", "5.0.1", true},
		{"5.0.1", "5.0.0", false},
		{"5.3.4-beta", "5.3.5-beta", true},
		{"5.3.5-beta", "5.3.5-beta", false},
	}
	for _, c := range casos {
		assert.Equal(t, c.quer, VersaoMenor(c.a, c.b), "VersaoMenor(%s, %s)", c.a, c.b)
	}
}

func TestVersaoComparavel_DevEVazioNao(t *testing.T) {
	assert.True(t, VersaoComparavel("5.3.5-beta"))
	assert.False(t, VersaoComparavel(""))
	assert.False(t, VersaoComparavel(" "))
	assert.False(t, VersaoComparavel("dev"))
}
