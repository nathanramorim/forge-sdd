package vcs

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitHubListarArquivosDosPRsPorArgv(t *testing.T) {
	d := &dubla{resp: map[string]string{"gh pr list": "aviso do gh no stderr\n" +
		`[{"number":78,"files":[{"path":"sdd/discovery/84-x/features/feat-84-01-a.md","additions":3},{"path":"internal/x.go"},{"path":"  "}]},
		  {"number":79,"files":[]}]`}}
	a, err := Novo("github", d.run)
	require.NoError(t, err)
	l, ok := a.(ListadorDeArquivos)
	require.True(t, ok, "o github oferece a listagem de arquivos")
	prs, err := l.ListarArquivosDosPRs("/proj", 100)
	require.NoError(t, err)
	assert.Equal(t, []PRArquivos{
		{Numero: 78, Arquivos: []string{"sdd/discovery/84-x/features/feat-84-01-a.md", "internal/x.go"}},
		{Numero: 79, Arquivos: []string{}},
	}, prs)
	assert.Equal(t, []string{"gh pr list --state merged --limit 100 --json number,files"}, d.calls)
}

// Negativo: limite inválido não chama o gh; saída que não é JSON é erro, não lista vazia.
func TestGitHubListarArquivosDosPRsInvalido(t *testing.T) {
	d := &dubla{resp: map[string]string{"gh pr list": "não é json"}}
	a, err := Novo("github", d.run)
	require.NoError(t, err)
	l := a.(ListadorDeArquivos)
	_, err = l.ListarArquivosDosPRs("/proj", 0)
	require.ErrorContains(t, err, "limite")
	assert.Empty(t, d.calls)
	_, err = l.ListarArquivosDosPRs("/proj", 100)
	require.ErrorContains(t, err, "inválida")
}

func TestGitHubArquivosDoPRPorArgv(t *testing.T) {
	d := &dubla{resp: map[string]string{"gh pr view 77": `{"files":[{"path":"internal/x.go"},{"path":""},{"path":"sdd/a.md"}]}`}}
	a, err := Novo("github", d.run)
	require.NoError(t, err)
	l := a.(ListadorDeArquivos)
	arqs, err := l.ArquivosDoPR("/proj", 77)
	require.NoError(t, err)
	assert.Equal(t, []string{"internal/x.go", "sdd/a.md"}, arqs)
	assert.Equal(t, []string{"gh pr view 77 --json files"}, d.calls)

	_, err = l.ArquivosDoPR("/proj", 0)
	require.ErrorContains(t, err, "inválido")
	d.resp["gh pr view 78"] = "não é json"
	_, err = l.ArquivosDoPR("/proj", 78)
	require.ErrorContains(t, err, "inválida")
}

func TestNenhumNaoListaArquivos(t *testing.T) {
	d := &dubla{}
	a, err := Novo("nenhum", d.run)
	require.NoError(t, err)
	_, err = a.(ListadorDeArquivos).ListarArquivosDosPRs("/proj", 100)
	assert.True(t, errors.Is(err, ErrSemPR))
	_, err = a.(ListadorDeArquivos).ArquivosDoPR("/proj", 7)
	assert.True(t, errors.Is(err, ErrSemPR))
	assert.Empty(t, d.calls)
}
