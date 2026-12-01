package pipeline

import (
	"testing"

	"github.com/forge-sdd/cli/internal/queue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// filaDeHandoff: feature A (a1, a2, a2 depende de a1) e feature B (b1 depende de a2).
func filaDeHandoff() *queue.Queue {
	return &queue.Queue{Items: []queue.QueueItem{
		{TaskID: "a1", Title: "A um", SpecPath: "sdd/discovery/1-x/features/feat-1-01-a.md", Status: queue.StatusQueued},
		{TaskID: "a2", Title: "A dois", SpecPath: "sdd/discovery/1-x/features/feat-1-01-a.md", Status: queue.StatusQueued, DependsOn: []string{"a1"}},
		{TaskID: "b1", Title: "B um", SpecPath: "sdd/discovery/1-x/features/feat-1-02-b.md", Status: queue.StatusQueued, DependsOn: []string{"a2"}},
	}}
}

func idsDe(ops []OpcaoHandoff) []string {
	var ids []string
	for _, o := range ops {
		ids = append(ids, o.ID)
	}
	return ids
}

func TestOpcoesDeHandoffOfereceFeatureInteira(t *testing.T) {
	q := filaDeHandoff()
	h, err := OpcoesDeHandoff(q, EstadosDaFila(q))
	require.NoError(t, err)

	require.Len(t, h.Features, 1)
	assert.Equal(t, "feat-1-01", h.Features[0].ID)
	assert.Equal(t, "feat-1-01-a", h.Features[0].Titulo)
	assert.Equal(t, []string{"a1", "a2"}, h.Features[0].Tasks, "a dependência interna entra no mesmo PR")
	// a1 já está coberta pela feature inteira: não se repete como task solta.
	assert.Empty(t, h.Tasks)
}

func TestOpcoesDeHandoffNaoOfereceDependenciaNaoMesclada(t *testing.T) {
	q := filaDeHandoff()
	h, err := OpcoesDeHandoff(q, EstadosDaFila(q))
	require.NoError(t, err)

	assert.NotContains(t, idsDe(h.Features), "feat-1-02")
	assert.NotContains(t, idsDe(h.Tasks), "b1")
	assert.Contains(t, h.Bloqueadas, Bloqueio{ID: "b1", Motivo: "espera a2 mesclada"})
	assert.Contains(t, h.Bloqueadas, Bloqueio{ID: "feat-1-02", Motivo: "espera a2 mesclada"})
}

func TestOpcoesDeHandoff_MergedOferece(t *testing.T) {
	q := filaDeHandoff()
	q.Items[0].Status = queue.StatusMerged
	q.Items[1].Status = queue.StatusMerged
	h, err := OpcoesDeHandoff(q, EstadosDaFila(q))
	require.NoError(t, err)

	assert.Equal(t, []string{"feat-1-02"}, idsDe(h.Features))
	assert.Empty(t, h.Bloqueadas)
	assert.Equal(t, TaskMesclada, EstadosDaFila(q)["a2"])
}

// Negativo (fix-104-20): a feature A tem parecer conforme (approved) mas o PR não foi mesclado; a
// feature B, que depende dela, não é oferecida e cai em bloqueadas com "espera a2 mesclada".
func TestOpcoesDeHandoff_ApprovedBloqueiaComEsperaMesclada(t *testing.T) {
	q := filaDeHandoff()
	q.Items[0].Status = queue.StatusApproved
	q.Items[1].Status = queue.StatusApproved
	h, err := OpcoesDeHandoff(q, EstadosDaFila(q))
	require.NoError(t, err)

	assert.Empty(t, h.Features)
	assert.Empty(t, h.Tasks)
	assert.Equal(t, []Bloqueio{{ID: "feat-1-02", Motivo: "espera a2 mesclada"}, {ID: "b1", Motivo: "espera a2 mesclada"}}, h.Bloqueadas)
	assert.Equal(t, OndaEmAndamento, EstadosDaFila(q)["a2"])
}

func TestOpcoesDeHandoffTaskSoltaEFeatureJaIniciada(t *testing.T) {
	q := &queue.Queue{Items: []queue.QueueItem{
		{TaskID: "t1", Title: "Solta", SpecPath: "sdd/discovery/1-x/tarefa.md", Status: queue.StatusQueued},
		{TaskID: "c1", SpecPath: "features/fix-1-03-c.md", Status: queue.StatusBuilding},
		{TaskID: "c2", Title: "C dois", SpecPath: "features/fix-1-03-c.md", Status: queue.StatusQueued},
	}}
	h, err := OpcoesDeHandoff(q, EstadosDaFila(q))
	require.NoError(t, err)

	assert.Empty(t, h.Features, "feature com task em andamento não é oferecida inteira")
	assert.Equal(t, []string{"t1", "c2"}, idsDe(h.Tasks))
}

func TestOpcoesDeHandoffDependenciaForaDoQuadroBloqueia(t *testing.T) {
	q := &queue.Queue{Items: []queue.QueueItem{
		{TaskID: "d1", SpecPath: "x/tarefa.md", Status: queue.StatusQueued, DependsOn: []string{"zz-99"}},
	}}
	h, err := OpcoesDeHandoff(q, nil)
	require.NoError(t, err)

	assert.Empty(t, h.Tasks)
	assert.Equal(t, []Bloqueio{{ID: "d1", Motivo: "espera zz-99 mesclada"}}, h.Bloqueadas)
}

func TestOpcoesDeHandoffCicloDevolveErro(t *testing.T) {
	q := &queue.Queue{Items: []queue.QueueItem{
		{TaskID: "e1", Status: queue.StatusQueued, DependsOn: []string{"e2"}},
		{TaskID: "e2", Status: queue.StatusQueued, DependsOn: []string{"e1"}},
	}}
	_, err := OpcoesDeHandoff(q, EstadosDaFila(q))
	require.Error(t, err)
}

func TestOpcoesDeHandoffFilaVazia(t *testing.T) {
	h, err := OpcoesDeHandoff(nil, nil)
	require.NoError(t, err)
	assert.NotNil(t, h.Features)
	assert.NotNil(t, h.Tasks)
	assert.NotNil(t, h.Bloqueadas)
}
