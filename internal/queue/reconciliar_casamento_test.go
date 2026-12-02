package queue

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ghCasamento é um vcs.Runner falso (TST-04): responde só à listagem dos PRs mesclados e
// registra cada chamada.
type ghCasamento struct {
	mu      sync.Mutex
	lista   string
	chamada [][]string
}

func (g *ghCasamento) run(_ string, name string, args ...string) (string, error) {
	g.mu.Lock()
	g.chamada = append(g.chamada, append([]string{name}, args...))
	g.mu.Unlock()
	if name != "gh" || len(args) < 2 || args[1] != "list" {
		return "", fmt.Errorf("chamada inesperada: %s %v", name, args)
	}
	return g.lista, nil
}

func (g *ghCasamento) chamadas() [][]string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([][]string(nil), g.chamada...)
}

func reconciliarCom(t *testing.T, dir, ini string, g *ghCasamento) Relatorio {
	t.Helper()
	ad, err := vcs.Novo("github", g.run)
	require.NoError(t, err)
	rel, err := Reconciliar(dir, OpcoesReconciliar{Iniciativa: ini, Adaptador: ad,
		Agora: func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) }})
	require.NoError(t, err)
	require.False(t, rel.Pulada, rel.Avisos)
	return rel
}

// filaDe grava o queue.json da iniciativa ini e devolve o caminho.
func filaDe(t *testing.T, dir, ini string, items ...QueueItem) string {
	t.Helper()
	base, err := layout.Initiative(dir, ini)
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(base, 0o755))
	path := filepath.Join(base, layout.QueueFileName)
	data, err := json.Marshal(Queue{SpecStatus: "reviewed", Items: items})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0o644))
	return path
}

func promovidasPorTask(rel Relatorio) map[string]int {
	out := map[string]int{}
	for _, p := range rel.Promovidas {
		out[p.Iniciativa+"/"+p.TaskID] = p.PR
	}
	return out
}

// pr monta um PR mesclado no JSON do gh.
func pr(n int, branch, titulo string) string {
	return fmt.Sprintf(`{"number":%d,"headRefName":%q,"mergedAt":"2026-11-20T10:00:00Z","title":%q}`, n, branch, titulo)
}

func lista(prs ...string) string { return "[" + strings.Join(prs, ",") + "]" }

func TestCasamentoPorTitulo(t *testing.T) {
	casos := []struct{ titulo, tipo, num string }{
		{"feat(104-21b): guarda da fila por versão", "feat", "104-21b"},
		{"fix-119-01: reconcilia a fila", "fix", "119-01"},
		{"feat/84-03: no fim", "feat", "84-03"},
		{"FEAT(104-21B): maiúsculas", "feat", "104-21b"},
		{"feat(84-01, 84-02): duas", "feat", "84-01"},
		{"feat(84-01, 84-02): duas", "feat", "84-02"},
		{"feat(77-05) e feat(77-06): duas", "feat", "77-06"},
		{"feat(119-01c)!: quebra", "feat", "119-01c"},
	}
	for _, c := range casos {
		assert.True(t, tituloServe(c.titulo, c.tipo, c.num), "%q deveria servir a %s-%s", c.titulo, c.tipo, c.num)
	}

	dir := t.TempDir()
	path := filaDe(t, dir, testInitiative,
		QueueItem{TaskID: "feat-77-21b", Status: StatusQueued},
		QueueItem{TaskID: "fix-77-03", Status: StatusApproved},
		QueueItem{TaskID: "feat-77-05", Status: StatusApproved},
		QueueItem{TaskID: "feat-77-06", Status: StatusApproved},
		QueueItem{TaskID: "feat-77-07", Status: StatusApproved},
	)
	g := &ghCasamento{lista: lista(
		pr(369, "claude/xyz", "feat(77-21b): guarda"),
		pr(370, "worktree-agent-abc", "fix-77-03: algo"),
		pr(371, "chore/varias", "feat(77-05, 77-06): juntas"),
		pr(372, "feat/77-07-x", "feat(77-07): título e branch no mesmo PR"))}
	rel := reconciliarCom(t, dir, testInitiative, g)

	assert.Equal(t, map[string]int{
		testInitiative + "/feat-77-21b": 369,
		testInitiative + "/fix-77-03":   370,
		testInitiative + "/feat-77-05":  371,
		testInitiative + "/feat-77-06":  371,
		testInitiative + "/feat-77-07":  372,
	}, promovidasPorTask(rel), "título de vários IDs serve a cada um; título e branch no mesmo PR não é ambiguidade")
	// O título vale para qualquer status (a spec): a queued casada pelo título exato vira merged
	// com o aviso de estado defasado.
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "feat-77-21b: estado local defasado (queued → merged, PR #369)")
	assert.Equal(t, StatusMerged, lerItens(t, path)["feat-77-21b"].Status)
	assert.Len(t, g.chamadas(), 1, "o título não faz consulta nova ao gh")
}

// Negativo (TST-03): tipo trocado (inclusive por outra palavra de tipo no meio do prefixo),
// número vizinho ou com algo colado depois, citação fora do prefixo convencional, título sem ":"
// e revert não servem; a fila fica byte a byte igual.
func TestCasamentoTituloNaoCasaTipoOuNumeroVizinho(t *testing.T) {
	casos := []struct{ titulo, tipo, num string }{
		{"fix(69-01): conserta", "feat", "69-01"},
		{"feat(169-01): outra", "feat", "69-01"},
		{"feat(104-21): sem sufixo", "feat", "104-21b"},
		{"feat(104-21b): com sufixo", "feat", "104-21"},
		{"feat(104-21b1): dígito colado", "feat", "104-21b"},
		{"feat(104-21b-2): hífen colado", "feat", "104-21b"},
		{"feat(104-21bc): sufixo maior", "feat", "104-21b"},
		{"feat(104-210): número maior", "feat", "104-21"},
		{"feat(84-01) e docs(84-02): a", "feat", "84-02"},
		{"feat(77-05) e fix(77-06): tipos trocados", "feat", "77-06"},
		{"hotfix-69-01: x", "fix", "69-01"},
		{"feat84-01: sem separador", "feat", "84-01"},
		{"docs: pré-requisito da feat-119-01c", "feat", "119-01c"},
		{"chore: fecha fix-119-01", "fix", "119-01"},
		{"fix-119-01 sem dois-pontos", "fix", "119-01"},
		{`Revert "feat(69-01): x"`, "feat", "69-01"},
		{"feat(69-01) reverte: volta atrás", "feat", "69-01"},
		{"", "feat", "69-01"},
	}
	for _, c := range casos {
		assert.False(t, tituloServe(c.titulo, c.tipo, c.num), "%q não pode servir a %s-%s", c.titulo, c.tipo, c.num)
	}

	dir := t.TempDir()
	fila69 := filaDe(t, dir, "69-vizinhos", QueueItem{TaskID: "feat-69-01", Status: StatusApproved})
	fila84 := filaDe(t, dir, "84-vizinhos", QueueItem{TaskID: "feat-84-02", Status: StatusQueued})
	fila104 := filaDe(t, dir, "104-vizinhos", QueueItem{TaskID: "feat-104-21b", Status: StatusQueued})
	fila119 := filaDe(t, dir, "119-vizinhos", QueueItem{TaskID: "feat-119-01c", Status: StatusApproved})
	antes := map[string][]byte{fila69: lerBytes(t, fila69), fila84: lerBytes(t, fila84), fila104: lerBytes(t, fila104), fila119: lerBytes(t, fila119)}
	g := &ghCasamento{lista: lista(
		pr(10, "a", "fix(69-01): o fix, não a feature"),
		pr(11, "b", "feat(169-01): outra iniciativa"),
		pr(12, "c", "feat(104-21): a irmã sem sufixo"),
		pr(13, "d", "feat(104-21b1): número com dígito colado"),
		pr(14, "e", "feat(104-21b-2): número com hífen colado"),
		pr(15, "f", "feat(84-01) e docs(84-02): a"),
		pr(16, "g", "feat(119-01b): pré-requisito da feat-119-01c"))}
	rel := reconciliarCom(t, dir, "", g)
	assert.Empty(t, rel.Promovidas, "nem a queued muda com título vizinho")
	for path, b := range antes {
		assert.Equal(t, b, lerBytes(t, path))
	}
}

// Negativo: o título que cita a task da iniciativa X nunca promove a task de mesmo número na Y.
func TestCasamentoOutraIniciativaNaoCasa(t *testing.T) {
	t.Run("PR registrado na X", func(t *testing.T) {
		dir := t.TempDir()
		filaDe(t, dir, "77-auth-oauth", QueueItem{TaskID: "feat-77-01", Status: StatusMerged, PR: 10, MergedAt: "2026-12-01T10:00:00Z"})
		filaY := filaDe(t, dir, "77-outra", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		antes := lerBytes(t, filaY)
		rel := reconciliarCom(t, dir, "", &ghCasamento{lista: lista(pr(10, "x", "feat(77-01): da X"))})
		assert.Empty(t, rel.Promovidas, "o PR já é da task da X")
		assert.Equal(t, antes, lerBytes(t, filaY))
	})
	t.Run("as duas sem PR", func(t *testing.T) {
		dir := t.TempDir()
		filaX := filaDe(t, dir, "77-auth-oauth", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		filaY := filaDe(t, dir, "77-outra", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		antesX, antesY := lerBytes(t, filaX), lerBytes(t, filaY)
		rel := reconciliarCom(t, dir, "", &ghCasamento{lista: lista(pr(11, "x", "feat(77-01): qual delas?"))})
		assert.Empty(t, rel.Promovidas)
		assert.Contains(t, strings.Join(rel.Avisos, "\n"), "feat-77-01: sem PR registrado e o PR #11 cita tasks de mais de uma iniciativa")
		assert.Equal(t, antesX, lerBytes(t, filaX))
		assert.Equal(t, antesY, lerBytes(t, filaY))
	})
	t.Run("número de outra iniciativa", func(t *testing.T) {
		dir := t.TempDir()
		filaX := filaDe(t, dir, "77-auth-oauth", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		filaY := filaDe(t, dir, "78-outra", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		antesY := lerBytes(t, filaY)
		g := &ghCasamento{lista: lista(pr(12, "x", "feat(77-01): da 77"))}

		rel := reconciliarCom(t, dir, "78-outra", g)
		assert.Empty(t, rel.Promovidas, "só a 78 lida: o 77-01 não é dela")
		rel = reconciliarCom(t, dir, "", g)
		assert.Equal(t, map[string]int{"77-auth-oauth/feat-77-01": 12}, promovidasPorTask(rel))
		assert.Equal(t, StatusMerged, lerItens(t, filaX)["feat-77-01"].Status)
		assert.Equal(t, antesY, lerBytes(t, filaY))
	})
}

// Negativo: o título aponta o #10 e a branch aponta o #11 para a mesma task; nada muda e o aviso
// cita os dois.
func TestCasamentoAmbiguoNaoPromove(t *testing.T) {
	dir := t.TempDir()
	path := filaDe(t, dir, testInitiative, QueueItem{TaskID: "feat-77-08", Status: StatusApproved})
	antes := lerBytes(t, path)
	g := &ghCasamento{lista: lista(pr(10, "claude/qualquer", "feat(77-08): pelo título"), pr(11, "feat/77-08-b", "b"))}
	rel := reconciliarCom(t, dir, testInitiative, g)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes, lerBytes(t, path))
	assert.Contains(t, strings.Join(rel.Avisos, "\n"),
		"feat-77-08: sem PR registrado e mais de um PR mesclado casa com a task (#10 pelo título, #11 pela branch); nada muda, rode forge queue merged --pr <n>")
}
