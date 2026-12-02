package main

import (
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --profundo faz a segunda listagem (arquivos dos PRs) e casa o PR que toca a spec e código; sem
// a flag, o gh é chamado uma vez só e nada casa por arquivo.
func TestQueueReconcileCmd_Profundo(t *testing.T) {
	dir, fila := projetoMerged(t, "github")
	const spec = "sdd/discovery/104-pipeline/features/feat-104-20a-x.md"
	testutil.WriteFile(t, dir, spec, "# feat-104-20a\n")
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"completed","spec_path":"`+spec+`"}]}`)
	var chamadas []string
	trocarRunnerDoReconcile(t, func(_, name string, args ...string) (string, error) {
		chamadas = append(chamadas, name+" "+strings.Join(args, " "))
		if args[len(args)-1] == "number,files" {
			return `[{"number":78,"files":[{"path":"` + spec + `"},{"path":"internal/x.go"}]}]`, nil
		}
		return `[{"number":78,"headRefName":"consolida","mergedAt":"2026-12-01T10:00:00Z","title":"chore: tudo"}]`, nil
	})
	antes := lerArquivo(t, fila)

	resetReconcileFlags(t)
	out, err := runRoot(t, "queue", "reconcile", "--dry-run", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "0 task(s) seriam promovidas")
	assert.Len(t, chamadas, 1, "sem --profundo não lista arquivos")

	chamadas = nil
	resetReconcileFlags(t)
	out, err = runRoot(t, "queue", "reconcile", "--dry-run", "--profundo", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "promoveria: 104-20a (104-pipeline) completed → merged pelo PR #78")
	assert.Contains(t, chamadas, "gh pr list --state merged --limit 100 --json number,files")
	assert.Equal(t, antes, lerArquivo(t, fila), "--dry-run não grava")
	resetReconcileFlags(t)
}
