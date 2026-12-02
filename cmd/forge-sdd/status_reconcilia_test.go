package main

import (
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gh falso do status (TST-04): nunca chama o gh de verdade.
func trocarRunnerDoStatus(t *testing.T, r vcs.Runner) {
	t.Helper()
	antes := statusReconcileRunner
	statusReconcileRunner = r
	t.Cleanup(func() { statusReconcileRunner = antes })
}

// projetoDoStatusCmd é a raiz principal (repositório git) com uma task aprovada sem PR e VCS github.
func projetoDoStatusCmd(t *testing.T) (dir, fila string) {
	t.Helper()
	dir, fila = projetoMerged(t, "github")
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"approved","spec_path":"features/feat-104-20a-x.md"}]}`)
	return dir, fila
}

func contarChamadas(n *atomic.Int32, saida string, err error) vcs.Runner {
	return func(_, _ string, _ ...string) (string, error) {
		n.Add(1)
		return saida, err
	}
}

func TestStatusReconcilia_GravaNaRaizEAvisa(t *testing.T) {
	dir, fila := projetoDoStatusCmd(t)
	var n atomic.Int32
	trocarRunnerDoStatus(t, contarChamadas(&n, listaMescladaDoReconcile, nil))

	out, err := runRoot(t, "status", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "aviso: 1 task(s) entregue(s) gravada(s) como merged")
	assert.Contains(t, lerArquivo(t, fila), `"merged"`)
	assert.Contains(t, out, "rode /archive")
	assert.DirExists(t, filepath.Join(dir, "sdd", "discovery", "104-pipeline"), "o status nunca arquiva")
	assert.Equal(t, int32(1), n.Load())
}

// Negativo: gh lento além do prazo; o status sai com código 0 em até 5 s, avisa e não grava.
func TestStatusReconcilia_GhLentoSaiComZero(t *testing.T) {
	dir, fila := projetoDoStatusCmd(t)
	antes := lerArquivo(t, fila)
	trocarRunnerDoStatus(t, func(_, _ string, _ ...string) (string, error) {
		time.Sleep(8 * time.Second)
		return listaMescladaDoReconcile, nil
	})

	inicio := time.Now()
	out, err := runRoot(t, "status", "--dir", dir)
	require.NoError(t, err)
	assert.Less(t, time.Since(inicio), 5*time.Second)
	assert.Contains(t, out, "aviso: GitHub não consultado (prazo total de 4s estourado); lista pode estar defasada")
	assert.Equal(t, antes, lerArquivo(t, fila))
}

// Negativo: --sem-reconciliar não consulta o gh nem grava.
func TestStatusReconcilia_SemReconciliarNaoConsulta(t *testing.T) {
	dir, fila := projetoDoStatusCmd(t)
	antes := lerArquivo(t, fila)
	var n atomic.Int32
	trocarRunnerDoStatus(t, contarChamadas(&n, listaMescladaDoReconcile, nil))

	out, err := runRoot(t, "status", "--sem-reconciliar", "--dir", dir)
	require.NoError(t, err)
	assert.Zero(t, n.Load())
	assert.NotContains(t, out, "aviso:")
	assert.Equal(t, antes, lerArquivo(t, fila))
}

func TestStatusReconcilia_CompactTambemReconcilia(t *testing.T) {
	dir, fila := projetoDoStatusCmd(t)
	var n atomic.Int32
	trocarRunnerDoStatus(t, contarChamadas(&n, listaMescladaDoReconcile, nil))

	_, err := runRoot(t, "status", "--compact", "--dir", dir)
	require.NoError(t, err)
	assert.Equal(t, int32(1), n.Load())
	assert.Contains(t, lerArquivo(t, fila), `"merged"`)
}

// Negativo (SEG-01): a saída do gh chega ao terminal saneada.
func TestStatusReconcilia_AvisoSaneado(t *testing.T) {
	dir, _ := projetoDoStatusCmd(t)
	trocarRunnerDoStatus(t, func(_, _ string, _ ...string) (string, error) {
		return "", errors.New("\x1b[2Jgh: \x1b]0;titulo\x07quebrou")
	})
	out, err := runRoot(t, "status", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "aviso: GitHub não consultado (gh falhou:")
	assert.NotContains(t, out, "\x1b")
	assert.NotContains(t, out, "\x07")
}

// forge queue reconcile ignora o cache e o renova: o status seguinte não consulta o gh.
func TestQueueReconcileCmd_RenovaCacheDoStatus(t *testing.T) {
	dir, _ := projetoDoStatusCmd(t)
	testutil.WriteFile(t, dir, "sdd/discovery/104-pipeline/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"queued","spec_path":"features/feat-104-20a-x.md"}]}`)
	var reconcile, status atomic.Int32
	trocarRunnerDoReconcile(t, contarChamadas(&reconcile, "[]", nil))
	trocarRunnerDoStatus(t, contarChamadas(&status, "[]", nil))

	resetReconcileFlags(t)
	_, err := runRoot(t, "queue", "reconcile", "--dir", dir)
	require.NoError(t, err)
	resetReconcileFlags(t)
	_, err = runRoot(t, "queue", "reconcile", "--dir", dir)
	require.NoError(t, err)
	assert.Equal(t, int32(2), reconcile.Load(), "o reconcile sempre consulta")

	_, err = runRoot(t, "status", "--dir", dir)
	require.NoError(t, err)
	assert.Zero(t, status.Load(), "cache renovado pelo reconcile: o status não consulta")
}
