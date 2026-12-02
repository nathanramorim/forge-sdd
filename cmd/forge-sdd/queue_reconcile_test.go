package main

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gh falso da reconciliação (TST-04): nunca chama o gh de verdade.
func trocarRunnerDoReconcile(t *testing.T, r vcs.Runner) {
	t.Helper()
	antes := queueReconcileRunner
	queueReconcileRunner = r
	t.Cleanup(func() { queueReconcileRunner = antes })
}

func resetReconcileFlags(t *testing.T) {
	t.Helper()
	for _, nome := range []string{"dry-run", "verbose", "profundo", "dir"} {
		f := queueReconcileCmd.Flags().Lookup(nome)
		require.NotNil(t, f)
		require.NoError(t, f.Value.Set(f.DefValue))
		f.Changed = false
	}
}

const listaMescladaDoReconcile = `[{"number":352,"headRefName":"feat/104-20a-x","mergedAt":"2026-12-01T10:00:00Z","title":"t"}]`

func TestQueueReconcileCmd_DryRunEGravacao(t *testing.T) {
	dir, fila := projetoMerged(t, "github")
	// O tipo da task (feat) vem do nome da spec: só casa com a branch feat/.
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"approved","spec_path":"features/feat-104-20a-x.md"}]}`)
	trocarRunnerDoReconcile(t, func(_, name string, args ...string) (string, error) {
		return listaMescladaDoReconcile, nil
	})
	antes := lerArquivo(t, fila)

	resetReconcileFlags(t)
	out, err := runRoot(t, "queue", "reconcile", "--dry-run", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "promoveria: 104-20a (104-pipeline) approved → merged pelo PR #352")
	assert.Contains(t, out, "--dry-run: nada gravado")
	assert.Equal(t, antes, lerArquivo(t, fila))

	resetReconcileFlags(t)
	out, err = runRoot(t, "queue", "reconcile", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "✓ 1 task(s) promovida(s) a merged")
	assert.Contains(t, lerArquivo(t, fila), `"merged"`)
	resetReconcileFlags(t)
}

// Negativo: sem gh o comando sai com código 0, só avisa e não toca a fila.
func TestQueueReconcileCmd_SemGhSoAvisa(t *testing.T) {
	dir, fila := projetoMerged(t, "github")
	trocarRunnerDoReconcile(t, func(_, name string, args ...string) (string, error) {
		return "", errors.New("gh pr: sem rede")
	})
	antes := lerArquivo(t, fila)
	resetReconcileFlags(t)
	out, err := runRoot(t, "queue", "reconcile", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "aviso: reconciliação pulada: gh falhou")
	assert.Equal(t, antes, lerArquivo(t, fila))
	resetReconcileFlags(t)
}

func TestQueueOpcoes_AvisoAguardamMerge(t *testing.T) {
	dir, _ := projetoPorFeature(t, "main", "104-pipeline")
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[`+
			`{"task_id":"104-20a","title":"a","status":"approved","spec_path":"features/feat-104-20a-x.md"},`+
			`{"task_id":"104-20b","title":"b","status":"queued","spec_path":"features/feat-104-20b-y.md","depends_on":["104-20a"]}]}`)

	out, err := runRoot(t, "queue", "opcoes", "--dir", dir, "--iniciativa", "104-pipeline", "--json=false")
	require.NoError(t, err)
	assert.Contains(t, out, "Bloqueada: feat-104-20b (espera 104-20a mesclada)")
	assert.Contains(t, out, "aviso: 1 task(s) aprovadas aguardam merge; depois do merge rode forge queue merged ou forge queue reconcile")

	out, err = runRoot(t, "queue", "opcoes", "--dir", dir, "--iniciativa", "104-pipeline", "--json")
	require.NoError(t, err)
	var v struct {
		AguardamMerge string `json:"aguardam_merge"`
	}
	require.NoError(t, json.Unmarshal([]byte(out), &v), out)
	assert.Contains(t, v.AguardamMerge, "1 task(s) aprovadas aguardam merge")
}

func TestQueueReconcileCmd_VerboseListaSemCandidato(t *testing.T) {
	dir, _ := projetoMerged(t, "github")
	trocarRunnerDoReconcile(t, func(_, name string, args ...string) (string, error) {
		return `[]`, nil
	})
	resetReconcileFlags(t)
	out, err := runRoot(t, "queue", "reconcile", "--dry-run", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "aviso: 1 task(s) concluída(s) sem PR candidato; use --verbose para listar")
	assert.NotContains(t, out, "104-20a: sem PR registrado")

	resetReconcileFlags(t)
	out, err = runRoot(t, "queue", "reconcile", "--dry-run", "--verbose", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "aviso: 104-20a: sem PR registrado e nenhum PR mesclado com a branch da task; nada muda")
	assert.NotContains(t, out, "use --verbose")
	resetReconcileFlags(t)
}
