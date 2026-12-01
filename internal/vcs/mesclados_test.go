package vcs

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitHubListarPRsMescladosPorArgv(t *testing.T) {
	d := &dubla{resp: map[string]string{"gh pr list": "aviso do gh no stderr\n" +
		`[{"number":344,"headRefName":"feat/104-19a-x","mergedAt":"2026-12-01T10:00:00Z","title":"t"}]`}}
	a, err := Novo("github", d.run)
	require.NoError(t, err)
	prs, err := a.ListarPRsMesclados("/proj", 300)
	require.NoError(t, err)
	assert.Equal(t, []PRMesclado{{Numero: 344, Branch: "feat/104-19a-x", MergedAt: "2026-12-01T10:00:00Z", Titulo: "t"}}, prs)
	assert.Equal(t, []string{"gh pr list --state merged --limit 300 --json number,headRefName,mergedAt,title"}, d.calls)

	_, err = a.ListarPRsMesclados("/proj", 0)
	require.Error(t, err)
}

func TestGitHubListarPRsMescladosSaidaInvalida(t *testing.T) {
	a, err := Novo("github", (&dubla{resp: map[string]string{"gh pr list": "não é json"}}).run)
	require.NoError(t, err)
	_, err = a.ListarPRsMesclados("/proj", 10)
	require.ErrorContains(t, err, "inválida")
}

func TestGitHubEstadoDoPR(t *testing.T) {
	d := &dubla{resp: map[string]string{"gh pr view 7": `{"state":"merged","mergedAt":"2026-12-01T10:00:00Z"}`}}
	a, err := Novo("github", d.run)
	require.NoError(t, err)
	e, err := a.EstadoDoPR("/proj", 7)
	require.NoError(t, err)
	assert.Equal(t, EstadoPR{Estado: EstadoMesclado, MergedAt: "2026-12-01T10:00:00Z"}, e)
	assert.Equal(t, []string{"gh pr view 7 --json state,mergedAt"}, d.calls)

	_, err = a.EstadoDoPR("/proj", 0)
	require.Error(t, err)
}

func TestNenhumNaoConsultaPRs(t *testing.T) {
	d := &dubla{}
	a, err := Novo("nenhum", d.run)
	require.NoError(t, err)
	_, err = a.ListarPRsMesclados("/proj", 300)
	assert.True(t, errors.Is(err, ErrSemPR))
	_, err = a.EstadoDoPR("/proj", 1)
	assert.True(t, errors.Is(err, ErrSemPR))
	assert.Empty(t, d.calls, "o nenhum não faz chamada externa")
}
