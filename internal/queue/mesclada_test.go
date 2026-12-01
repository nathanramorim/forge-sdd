package queue

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func lerItens(t *testing.T, path string) map[string]QueueItem {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	var q Queue
	require.NoError(t, json.Unmarshal(data, &q))
	out := map[string]QueueItem{}
	for _, it := range q.Items {
		out[it.TaskID] = it
	}
	return out
}

func TestConcluida_ApprovedEMerged(t *testing.T) {
	assert.True(t, Concluida(StatusApproved))
	assert.True(t, Concluida(StatusMerged))
	assert.True(t, Mesclada(StatusMerged))
	assert.False(t, Mesclada(StatusApproved), "approved ainda não é mesclada")
	for _, s := range []string{StatusQueued, StatusBuilding, StatusReviewPending, StatusChangesRequested, StatusBlocked, "", "done"} {
		assert.False(t, Concluida(s), s)
		assert.False(t, Mesclada(s), s)
	}
}

func TestMarcarMesclada_ApprovedViraMerged(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "77-01-login", Status: StatusApproved},
		QueueItem{TaskID: "77-02", Status: StatusApproved},
		QueueItem{TaskID: "77-03", Status: StatusQueued},
	)
	quando := time.Date(2026, 12, 1, 10, 0, 0, 0, time.FixedZone("BRT", -3*3600))

	n, err := MarcarMesclada(dir, testInitiative, []string{"77-01", "77-02"}, 42, quando)
	require.NoError(t, err)
	assert.Equal(t, 2, n)
	itens := lerItens(t, path)
	for _, id := range []string{"77-01-login", "77-02"} {
		assert.Equal(t, StatusMerged, itens[id].Status, id)
		assert.Equal(t, 42, itens[id].PR, id)
		assert.Equal(t, "2026-12-01T13:00:00Z", itens[id].MergedAt, id)
	}
	assert.Equal(t, StatusQueued, itens["77-03"].Status)
	assert.Zero(t, itens["77-03"].PR)

	// Idempotente: de novo não muda nada, nem os bytes.
	antes, err := os.ReadFile(path)
	require.NoError(t, err)
	n, err = MarcarMesclada(dir, testInitiative, []string{"77-01"}, 99, quando.Add(time.Hour))
	require.NoError(t, err)
	assert.Zero(t, n)
	depois, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, antes, depois)

	// Etapa transitória: dependência merged libera a dependente.
	q, err := LoadForInitiative(dir, testInitiative)
	require.NoError(t, err)
	q.Items[2].DependsOn = []string{"77-02"}
	el, err := EligibleTasks(q, 0)
	require.NoError(t, err)
	require.Len(t, el, 1)
	assert.Equal(t, "77-03", el[0].TaskID)
}

func TestMarcarMesclada_EstadoPorFeaturePreservaPR(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir, QueueItem{TaskID: "77-01", Status: StatusApproved})
	require.NoError(t, os.MkdirAll(filepath.Join(filepath.Dir(path), StateDirName), 0o755))
	antes, err := os.ReadFile(path)
	require.NoError(t, err)

	_, err = MarcarMesclada(dir, testInitiative, []string{"77-01"}, 7, time.Now())
	require.NoError(t, err)
	depois, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, antes, depois, "com state/ o queue.json não é regravado")
	st, err := ReadFeatureState(dir, testInitiative, "77-01")
	require.NoError(t, err)
	require.NotNil(t, st)
	assert.Equal(t, StatusMerged, st.Status)
	assert.Equal(t, 7, st.PR)
	assert.NotEmpty(t, st.MergedAt)
}

func TestMarcarMesclada_RecusaForaDeApproved(t *testing.T) {
	for _, status := range []string{StatusQueued, StatusReviewPending} {
		t.Run(status, func(t *testing.T) {
			dir := t.TempDir()
			path := writeInitiativeQueue(t, dir,
				QueueItem{TaskID: "77-01", Status: StatusApproved},
				QueueItem{TaskID: "77-02", Status: status},
			)
			antes, err := os.ReadFile(path)
			require.NoError(t, err)

			n, err := MarcarMesclada(dir, testInitiative, []string{"77-01", "77-02"}, 5, time.Now())
			require.Error(t, err)
			assert.Zero(t, n)
			assert.Contains(t, err.Error(), status, "o erro cita o status atual")
			assert.Contains(t, err.Error(), "77-02")
			assert.Contains(t, err.Error(), testInitiative)
			depois, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, antes, depois, "nenhuma task do lote é gravada")
		})
	}
}

func TestMarcarMesclada_RecusaTaskDesconhecidaEEntradaVazia(t *testing.T) {
	dir := t.TempDir()
	writeInitiativeQueue(t, dir, QueueItem{TaskID: "77-01", Status: StatusApproved})
	_, err := MarcarMesclada(dir, testInitiative, []string{"77-09"}, 1, time.Now())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "77-09")
	_, err = MarcarMesclada(dir, testInitiative, nil, 1, time.Now())
	require.Error(t, err)
	_, err = MarcarMesclada(dir, "", []string{"77-01"}, 1, time.Now())
	require.Error(t, err)
	_, err = MarcarMesclada(dir, testInitiative, []string{"77-01"}, -1, time.Now())
	require.Error(t, err)
}

func TestSetTaskStatuses_NaoRegrideMerged(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir, QueueItem{TaskID: "77-01", Status: StatusMerged, PR: 3, MergedAt: "2026-12-01T13:00:00Z"})

	n, err := SetTaskStatuses(dir, testInitiative, []string{"77-01"}, StatusReviewPending)
	require.NoError(t, err)
	assert.Zero(t, n)
	n, err = BlockTasks(dir, testInitiative, []string{"77-01"}, "motivo")
	require.NoError(t, err)
	assert.Zero(t, n)
	it := lerItens(t, path)["77-01"]
	assert.Equal(t, StatusMerged, it.Status)
	assert.Equal(t, 3, it.PR)
}

func TestGravarPR_SemMudarStatus(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir, QueueItem{TaskID: "77-01", Status: StatusReviewPending})
	n, err := GravarPR(dir, testInitiative, []string{"77-01"}, 15)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	it := lerItens(t, path)["77-01"]
	assert.Equal(t, 15, it.PR)
	assert.Equal(t, StatusReviewPending, it.Status)
	n, err = GravarPR(dir, testInitiative, []string{"77-01"}, 0)
	require.NoError(t, err)
	assert.Zero(t, n, "PR zero não grava")
}

func TestFeatureState_RecusaMergedAtInvalido(t *testing.T) {
	st := FeatureState{Schema: StateSchemaVersion, TaskID: "77-01", Status: StatusMerged, MergedAt: "ontem"}
	assert.Error(t, st.Validate())
	st.MergedAt, st.PR = "", -1
	assert.Error(t, st.Validate())
	st.PR = 2
	assert.NoError(t, st.Validate())
}
