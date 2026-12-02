package vcs

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitHubListarPRsAbertosPorArgv(t *testing.T) {
	d := &dubla{resp: map[string]string{"gh pr list": "aviso do gh\n" +
		`[{"number":7,"title":"t","headRefName":"fix/1-a","baseRefName":"main","createdAt":"2026-12-01T10:00:00Z"}]`}}
	a, err := Novo("github", d.run)
	require.NoError(t, err)
	l, ok := a.(ListadorDePRsAbertos)
	require.True(t, ok)
	prs, err := l.ListarPRsAbertos("/proj", 200)
	require.NoError(t, err)
	assert.Equal(t, []PRAberto{{Numero: 7, Titulo: "t", Branch: "fix/1-a", Base: "main", CriadoEm: "2026-12-01T10:00:00Z"}}, prs)
	assert.Equal(t, []string{"gh pr list --state open --limit 200 --json number,title,headRefName,baseRefName,createdAt"}, d.calls)
	_, err = l.ListarPRsAbertos("/proj", 0)
	require.Error(t, err)
}

func TestGitHubListarPRsAbertosNuncaViraZeroPorEngano(t *testing.T) {
	for nome, saida := range map[string]string{"vazia": "", "null": "null", "não é json": "não é json", "objeto": `{"a":1}`} {
		a, err := Novo("github", (&dubla{resp: map[string]string{"gh pr list": saida}}).run)
		require.NoError(t, err)
		_, err = a.(ListadorDePRsAbertos).ListarPRsAbertos("/proj", 10)
		require.Error(t, err, nome)
	}
	a, err := Novo("github", (&dubla{resp: map[string]string{"gh pr list": "[]"}}).run)
	require.NoError(t, err)
	prs, err := a.(ListadorDePRsAbertos).ListarPRsAbertos("/proj", 10)
	require.NoError(t, err)
	assert.Empty(t, prs, "lista vazia legítima é zero")
}

func TestNenhumNaoTemListagemDePRsAbertos(t *testing.T) {
	a, err := Novo("nenhum", (&dubla{}).run)
	require.NoError(t, err)
	_, ok := a.(ListadorDePRsAbertos)
	assert.False(t, ok, "o nenhum não tem PR nem chamada externa")
}
