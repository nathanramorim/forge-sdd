package vcs

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A mescla é sempre explícita: método, HEAD revisado e nenhuma flag que fure a proteção (TST-03).
func TestGitHubMesclarExigeMetodoEHeadESemFlagsProibidas(t *testing.T) {
	d := &dubla{}
	a, err := Novo("github", d.run)
	require.NoError(t, err)

	require.NoError(t, a.Mesclar("/p", Mescla{Numero: 9, Metodo: MetodoMerge, HeadSHA: "abcdef1234567"}))
	assert.Equal(t, []string{"gh pr merge 9 --merge --match-head-commit abcdef1234567"}, d.calls)

	for _, ruim := range []Mescla{
		{Numero: 0, Metodo: MetodoMerge, HeadSHA: "abcdef1"},
		{Numero: 9, Metodo: "", HeadSHA: "abcdef1"},
		{Numero: 9, Metodo: "rebase", HeadSHA: "abcdef1"},
		{Numero: 9, Metodo: MetodoMerge, HeadSHA: ""},
		{Numero: 9, Metodo: MetodoMerge, HeadSHA: "--admin"},
		{Numero: 9, Metodo: MetodoMerge, HeadSHA: "abc"},
	} {
		d.calls = nil
		assert.Error(t, a.Mesclar("/p", ruim), "%+v", ruim)
		assert.Empty(t, d.calls, "recusa antes de chamar o gh: %+v", ruim)
	}
	d.calls = nil
	require.NoError(t, a.Mesclar("/p", Mescla{Numero: 9, Metodo: MetodoSquash, HeadSHA: "abcdef1"}))
	for _, proibida := range []string{"--admin", "--auto", "--delete-branch"} {
		assert.NotContains(t, d.calls[0], proibida)
	}
}

func TestGitHubDetalhesDoPR(t *testing.T) {
	d := &dubla{resp: map[string]string{
		"gh pr view 7": `{"headRefOid":"ABC1234","headRefName":"feat/1-x","baseRefName":"main","state":"open","isDraft":false,` +
			`"statusCheckRollup":[{"name":"a","status":"COMPLETED","conclusion":"SUCCESS"},` +
			`{"name":"b","status":"IN_PROGRESS","conclusion":""},{"context":"c","state":"failure"}]}`,
		"gh api": "added\tsdd/discovery/1-x/discovery.md\nmodified\tREADME.md\n",
	}}
	a, err := Novo("github", d.run)
	require.NoError(t, err)
	got, err := a.DetalhesDoPR("/p", 7)
	require.NoError(t, err)
	assert.Equal(t, DetalhesPR{
		Numero: 7, HeadSHA: "abc1234", Branch: "feat/1-x", Base: "main", Estado: "OPEN",
		Checks:   []CheckPR{{"a", "SUCCESS"}, {"b", "IN_PROGRESS"}, {"c", "FAILURE"}},
		Arquivos: []ArquivoPR{{"sdd/discovery/1-x/discovery.md", "added"}, {"README.md", "modified"}},
	}, got)
	_, err = a.DetalhesDoPR("/p", 0)
	assert.Error(t, err)

	d.resp["gh pr view 7"] = `{"headRefOid":"abc1234","state":"open","comments":[{"authorAssociation":"owner","body":"ok"},{"authorAssociation":"NONE","body":"` + strings.Repeat("x", 5000) + `"}]}`
	got, err = a.DetalhesDoPR("/p", 7)
	require.NoError(t, err)
	require.Len(t, got.Comentarios, 2)
	assert.Equal(t, ComentarioPR{Associacao: "OWNER", Corpo: "ok"}, got.Comentarios[0], "a associação vem em maiúsculas")
	assert.LessOrEqual(t, len([]rune(got.Comentarios[1].Corpo)), maxCorpoComentario, "o corpo é cortado")

	d.resp["gh pr view 7"] = "lixo"
	_, err = a.DetalhesDoPR("/p", 7)
	assert.ErrorContains(t, err, "inválida")
}
