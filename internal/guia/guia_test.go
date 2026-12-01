package guia

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGuia_SecoesEPassos(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "atualizar.md"))
	require.NoError(t, err)
	por := map[string]Secao{}
	for _, s := range Secoes(string(b)) {
		por[s.Titulo] = s
	}
	toda, ok := por["Em toda atualização"]
	require.True(t, ok, "seção 'Em toda atualização' ausente")
	assert.Empty(t, toda.Versao)
	for _, v := range []string{"5.3.2-beta", "5.3.3-beta", "5.3.4-beta"} {
		s, ok := por[v]
		require.True(t, ok, "seção %s ausente", v)
		assert.Equal(t, v, s.Versao)
		assert.True(t, TemPasso(s), "seção %s sem passo", v)
	}
}

func TestGuia_CasosDeBorda(t *testing.T) {
	texto := "# Guia\n\nintro\n\n## 1.0.0\n\nsó prosa aqui\n\n## 1.1.0-beta\n\n```bash\n## não é seção\nforge x\n```\n\n## 2.0.0 (nota)\n\n3. passo\n"
	secoes := Secoes(texto)
	require.Len(t, secoes, 3)
	assert.Equal(t, "1.0.0", secoes[0].Versao)
	assert.False(t, TemPasso(secoes[0]), "prosa não é passo")
	assert.Equal(t, "1.1.0-beta", secoes[1].Versao)
	assert.Contains(t, secoes[1].Corpo, "## não é seção")
	assert.True(t, TemPasso(secoes[1]))
	assert.Empty(t, secoes[2].Versao, "título com texto além da versão não é versão")
	assert.True(t, TemPasso(secoes[2]))

	assert.True(t, secoes[1].DaVersao("1.1.0"))
	assert.False(t, secoes[1].DaVersao("1.1"))
	assert.False(t, Secao{Versao: "5.3.40"}.DaVersao("5.3.4"))
	assert.False(t, Secao{}.DaVersao(""))
	assert.Empty(t, Secoes(""))
}
