package guia

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/docs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const guiaDeTeste = "# Guia\n\n## Em toda atualização\n\n1. sempre\n\n## 1.2.0-beta\n\n- doze\n\n## 1.1.0\n\n- onze\n\n## 1.0.0-beta\n\n- dez\n"

func versoes(s []Secao) []string {
	out := []string{}
	for _, x := range s {
		out = append(out, x.Versao)
	}
	return out
}

func TestGuiaEmbutidoIgualAoArquivo(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "atualizar.md"))
	require.NoError(t, err)
	assert.Equal(t, string(b), docs.Atualizar, "docs.Atualizar difere de docs/atualizar.md")
	assert.NotEmpty(t, docs.Atualizar)
}

func TestIntervaloSoSufixoNaoMostraNada(t *testing.T) {
	secoes, link := Intervalo(guiaDeTeste, "1.2.0-beta", "1.2.0")
	assert.Empty(t, secoes)
	assert.False(t, link)
	// mesma versão e downgrade também não mostram nada
	for _, par := range [][2]string{{"1.1.0", "1.1.0"}, {"1.2.0-beta", "1.0.0-beta"}} {
		secoes, link = Intervalo(guiaDeTeste, par[0], par[1])
		assert.Empty(t, secoes, "%v", par)
		assert.False(t, link, "%v", par)
	}
}

func TestIntervalo_OrdemEExtremos(t *testing.T) {
	secoes, link := Intervalo(guiaDeTeste, "1.0.0-beta", "1.2.0-beta")
	assert.Equal(t, []string{"1.1.0", "1.2.0-beta"}, versoes(secoes), "exclui a anterior, inclui a nova, em ordem crescente")
	assert.True(t, link)

	secoes, link = Intervalo(guiaDeTeste, "v0.9.0", "1.1.0")
	assert.Equal(t, []string{"1.0.0-beta", "1.1.0"}, versoes(secoes))
	assert.True(t, link)

	// intervalo sem seção abaixo da maior: nada
	secoes, link = Intervalo(guiaDeTeste, "1.1.0", "1.1.5")
	assert.Empty(t, secoes)
	assert.False(t, link)
}

func TestIntervalo_VersaoDesconhecida(t *testing.T) {
	for _, anterior := range []string{"", "dev", "lixo"} {
		secoes, link := Intervalo(guiaDeTeste, anterior, "1.2.0-beta")
		assert.Empty(t, secoes, "anterior %q", anterior)
		assert.True(t, link, "anterior %q", anterior)
	}
	secoes, link := Intervalo(guiaDeTeste, "1.0.0", "dev")
	assert.Empty(t, secoes)
	assert.True(t, link)

	// nova acima da maior seção: as seções conhecidas do intervalo e o link
	secoes, link = Intervalo(guiaDeTeste, "1.0.0-beta", "9.0.0")
	assert.Equal(t, []string{"1.1.0", "1.2.0-beta"}, versoes(secoes))
	assert.True(t, link)
	secoes, link = Intervalo(guiaDeTeste, "1.2.0-beta", "1.3.0")
	assert.Empty(t, secoes)
	assert.True(t, link, "nova acima do guia sem seção conhecida ainda mostra o link")
}

func TestIntervalo_NuncaDevolveEmTodaAtualizacao(t *testing.T) {
	secoes, _ := Intervalo(guiaDeTeste, "0.0.1", "9.0.0")
	for _, s := range secoes {
		assert.NotEqual(t, "Em toda atualização", s.Titulo)
		assert.NotEmpty(t, s.Versao)
	}
}
