package queue

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var instanteDoCache = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func TestDigitalDasCandidatas_EstavelEMudaComAFila(t *testing.T) {
	dir := t.TempDir()
	writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-01", Status: StatusApproved},
		QueueItem{TaskID: "feat-77-02", Status: StatusQueued, PR: 12},
		QueueItem{TaskID: "feat-77-03", Status: StatusMerged, PR: 9})
	d1, n, err := DigitalDasCandidatas(dir, testInitiative)
	require.NoError(t, err)
	assert.Equal(t, 2, n, "a task merged não é candidata")
	assert.Len(t, d1, 64)

	// Mesma fila em outra ordem: mesma digital.
	writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-03", Status: StatusMerged, PR: 9},
		QueueItem{TaskID: "feat-77-02", Status: StatusQueued, PR: 12},
		QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
	d2, _, err := DigitalDasCandidatas(dir, testInitiative)
	require.NoError(t, err)
	assert.Equal(t, d1, d2)

	// Status ou PR diferentes mudam a digital.
	writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-01", Status: StatusApproved},
		QueueItem{TaskID: "feat-77-02", Status: StatusApproved, PR: 12})
	d3, _, err := DigitalDasCandidatas(dir, testInitiative)
	require.NoError(t, err)
	assert.NotEqual(t, d1, d3)
	writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-01", Status: StatusApproved, PR: 30},
		QueueItem{TaskID: "feat-77-02", Status: StatusQueued, PR: 12})
	d4, _, err := DigitalDasCandidatas(dir, testInitiative)
	require.NoError(t, err)
	assert.NotEqual(t, d1, d4)
}

// Borda: sem candidatas (tudo merged), a contagem é zero e o status não consulta o gh.
func TestDigitalDasCandidatas_SemCandidatas(t *testing.T) {
	dir := t.TempDir()
	writeInitiativeQueue(t, dir, QueueItem{TaskID: "feat-77-01", Status: StatusMerged, PR: 3})
	_, n, err := DigitalDasCandidatas(dir, testInitiative)
	require.NoError(t, err)
	assert.Zero(t, n)
}

func TestCacheValido(t *testing.T) {
	quando := instanteDoCache.Format(time.RFC3339)
	casos := map[string]struct {
		c       CacheReconciliacao
		digital string
		agora   time.Time
		valido  bool
	}{
		"recente":                {CacheReconciliacao{Digital: "a", Quando: quando}, "a", instanteDoCache.Add(9 * time.Minute), true},
		"expirado":               {CacheReconciliacao{Digital: "a", Quando: quando}, "a", instanteDoCache.Add(10 * time.Minute), false},
		"fila mudada":            {CacheReconciliacao{Digital: "a", Quando: quando}, "b", instanteDoCache.Add(time.Minute), false},
		"pulada recente":         {CacheReconciliacao{Digital: "a", Quando: quando, Pulada: true}, "a", instanteDoCache.Add(time.Minute), true},
		"pulada depois de 2 min": {CacheReconciliacao{Digital: "a", Quando: quando, Pulada: true}, "a", instanteDoCache.Add(2 * time.Minute), false},
		"instante no futuro":     {CacheReconciliacao{Digital: "a", Quando: quando}, "a", instanteDoCache.Add(-time.Minute), false},
		"instante ilegível":      {CacheReconciliacao{Digital: "a", Quando: "ontem"}, "a", instanteDoCache, false},
		"cache vazio":            {CacheReconciliacao{}, "", instanteDoCache, false},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			assert.Equal(t, c.valido, CacheValido(c.c, c.digital, c.agora))
		})
	}
}

func TestLerGravarCache(t *testing.T) {
	dir := t.TempDir()
	_, ok := LerCache(dir)
	assert.False(t, ok, "sem arquivo não há cache")

	c := CacheReconciliacao{Digital: "abc", Quando: instanteDoCache.Format(time.RFC3339), Pulada: true}
	require.NoError(t, GravarCache(dir, c))
	assert.FileExists(t, filepath.Join(dir, ".forge", "runtime", "reconciliacao.json"))
	lido, ok := LerCache(dir)
	require.True(t, ok)
	assert.Equal(t, c, lido)

	// Negativo: arquivo corrompido vale sem cache (o status consulta de novo).
	require.NoError(t, os.WriteFile(CaminhoCacheReconciliacao(dir), []byte("{quebrado"), 0o644))
	_, ok = LerCache(dir)
	assert.False(t, ok)
}

// TestStatusCacheNaoChamaGh prova a regra que o forge status usa para decidir a consulta: com a
// mesma digital e o cache recente, a reconciliação não roda (o gh falso não é chamado); mudar o
// status de uma task muda a digital e invalida o cache.
func TestStatusCacheNaoChamaGh(t *testing.T) {
	dir := t.TempDir()
	writeInitiativeQueue(t, dir, QueueItem{TaskID: "feat-77-01", Status: StatusQueued})
	g := &ghFalso{lista: "[]"}
	ad := adaptadorGh(t, g)
	consultarSePreciso := func(agora time.Time) {
		digital, _, err := DigitalDasCandidatas(dir, testInitiative)
		require.NoError(t, err)
		if c, ok := LerCache(dir); ok && CacheValido(c, digital, agora) {
			return
		}
		rel, err := Reconciliar(dir, OpcoesReconciliar{Iniciativa: testInitiative, Adaptador: ad})
		require.NoError(t, err)
		require.NoError(t, GravarCache(dir, CacheReconciliacao{Digital: digital, Quando: agora.Format(time.RFC3339), Pulada: rel.Pulada}))
	}

	consultarSePreciso(instanteDoCache)
	consultarSePreciso(instanteDoCache.Add(time.Minute))
	assert.Len(t, g.chamadas(), 1, "mesma digital e cache válido: uma consulta só")

	writeInitiativeQueue(t, dir, QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
	consultarSePreciso(instanteDoCache.Add(2 * time.Minute))
	assert.Len(t, g.chamadas(), 2, "status mudado invalida o cache")

	consultarSePreciso(instanteDoCache.Add(13 * time.Minute))
	assert.Len(t, g.chamadas(), 3, "cache expirado consulta de novo")
}
