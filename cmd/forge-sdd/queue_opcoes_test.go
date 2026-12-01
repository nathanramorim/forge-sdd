package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func gravarFilaDeOpcoes(t *testing.T, dir string) {
	t.Helper()
	pasta := filepath.Join(dir, "sdd", ".queue")
	require.NoError(t, os.MkdirAll(pasta, 0o755))
	data, err := json.Marshal(&queue.Queue{
		FeatureID: "1-x",
		Items: []queue.QueueItem{
			{TaskID: "a1", Title: "A um", SpecPath: "features/feat-1-01-a.md", Status: queue.StatusQueued},
			{TaskID: "a2", Title: "A dois", SpecPath: "features/feat-1-01-a.md", Status: queue.StatusQueued, DependsOn: []string{"a1"}},
			{TaskID: "b1", Title: "B um", SpecPath: "features/feat-1-02-b.md", Status: queue.StatusQueued, DependsOn: []string{"a2"}},
		},
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(pasta, "queue.json"), data, 0o644))
}

func TestQueueOpcoesJSON(t *testing.T) {
	dir := t.TempDir()
	gravarFilaDeOpcoes(t, dir)

	out, err := runRoot(t, "queue", "opcoes", "--dir", dir, "--json")
	require.NoError(t, err)

	var h pipeline.Handoff
	require.NoError(t, json.Unmarshal([]byte(out), &h), out)
	require.Len(t, h.Features, 1)
	assert.Equal(t, "feat-1-01", h.Features[0].ID)
	assert.Equal(t, []string{"a1", "a2"}, h.Features[0].Tasks)
	assert.Empty(t, h.Tasks)
	assert.Contains(t, h.Bloqueadas, pipeline.Bloqueio{ID: "b1", Motivo: "espera a2 mesclada"})
}

func TestQueueOpcoesTexto(t *testing.T) {
	dir := t.TempDir()
	gravarFilaDeOpcoes(t, dir)

	out, err := runRoot(t, "queue", "opcoes", "--dir", dir, "--json=false")
	require.NoError(t, err)
	assert.Contains(t, out, "Feature inteira: feat-1-01")
	assert.Contains(t, out, "Bloqueada: b1 (espera a2 mesclada)")
}

func TestQueueOpcoesFilaVazia(t *testing.T) {
	out, err := runRoot(t, "queue", "opcoes", "--dir", t.TempDir(), "--json=false")
	require.NoError(t, err)
	assert.Contains(t, out, "Nenhuma task na fila")
}
