package main

import (
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// resetMergedFlags devolve as flags do subcomando global aos padrões entre execuções.
func resetMergedFlags(t *testing.T) {
	t.Helper()
	for _, nome := range []string{"pr", "dir"} {
		f := queueMergedCmd.Flags().Lookup(nome)
		require.NotNil(t, f)
		require.NoError(t, f.Value.Set(f.DefValue))
		f.Changed = false
	}
}

func projetoMerged(t *testing.T, vcsNome string) (dir, fila string) {
	t.Helper()
	dir, _ = projetoPorFeature(t, "main", "104-pipeline")
	fila = filepath.Join(dir, "sdd", "discovery", "104-pipeline", "queue.json")
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"approved","spec_path":"x.md"}]}`)
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", "| VCS / Work Item System | "+vcsNome+" |\n")
	return dir, fila
}

func TestQueueMergedCmd_ExigePRNoGithub(t *testing.T) {
	dir, fila := projetoMerged(t, "github")
	antes := lerArquivo(t, fila)

	resetMergedFlags(t)
	_, err := runRoot(t, "queue", "merged", "104-20a", "--dir", dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--pr")
	assert.Equal(t, antes, lerArquivo(t, fila), "sem --pr a fila não muda")

	resetMergedFlags(t)
	out, err := runRoot(t, "queue", "merged", "104-20a", "--pr", "350", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "104-pipeline")
	conteudo := lerArquivo(t, fila)
	assert.Contains(t, conteudo, `"merged"`)
	assert.Contains(t, conteudo, `"pr": 350`)
	resetMergedFlags(t)
}

func TestQueueMergedCmd_ProibePRSemVCS(t *testing.T) {
	dir, fila := projetoMerged(t, "nenhum")
	antes := lerArquivo(t, fila)

	resetMergedFlags(t)
	_, err := runRoot(t, "queue", "merged", "104-20a", "--pr", "3", "--dir", dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nenhum")
	assert.Equal(t, antes, lerArquivo(t, fila))

	resetMergedFlags(t)
	_, err = runRoot(t, "queue", "merged", "104-20a", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, lerArquivo(t, fila), `"merged"`)
	resetMergedFlags(t)
}

func TestQueueMergedCmd_AvisaEstadoDefasado(t *testing.T) {
	dir, fila := projetoMerged(t, "github")
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"queued","spec_path":"x.md"},`+
			`{"task_id":"104-20b","title":"t","status":"review_pending","spec_path":"y.md"}]}`)

	resetMergedFlags(t)
	out, err := runRoot(t, "queue", "merged", "104-20a", "104-20b", "--pr", "371", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "aviso: 104-20a: estado local defasado (queued → merged, PR #371 informado à mão)")
	assert.Contains(t, out, "aviso: 104-20b: estado local defasado (review_pending → merged, PR #371 informado à mão)")
	assert.Contains(t, out, "2 task(s) marcada(s)")
	assert.NotContains(t, lerArquivo(t, fila), `"queued"`)
	resetMergedFlags(t)
}

func TestQueueMergedCmd_RecusaBlockedSemGravar(t *testing.T) {
	dir, fila := projetoMerged(t, "github")
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"queued","spec_path":"x.md"},`+
			`{"task_id":"104-20b","title":"t","status":"blocked","spec_path":"y.md"}]}`)
	antes := lerArquivo(t, fila)

	resetMergedFlags(t)
	_, err := runRoot(t, "queue", "merged", "104-20a", "104-20b", "--pr", "371", "--dir", dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "104-20b")
	assert.Contains(t, err.Error(), `"blocked"`)
	assert.Equal(t, antes, lerArquivo(t, fila), "a recusa não grava nenhuma task do lote")
	resetMergedFlags(t)
}
