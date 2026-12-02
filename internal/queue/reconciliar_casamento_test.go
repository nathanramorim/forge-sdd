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

// ghCasamento é um vcs.Runner falso (TST-04) que separa as duas listagens pelo --json: a dos PRs
// mesclados (lista) e a dos arquivos (arquivos, só no modo profundo).
type ghCasamento struct {
	mu       sync.Mutex
	lista    string
	arquivos string
	chamada  [][]string
}

func (g *ghCasamento) run(_ string, name string, args ...string) (string, error) {
	g.mu.Lock()
	g.chamada = append(g.chamada, append([]string{name}, args...))
	g.mu.Unlock()
	if name != "gh" || len(args) < 2 || args[1] != "list" {
		return "", fmt.Errorf("chamada inesperada: %s %v", name, args)
	}
	if args[len(args)-1] == "number,files" {
		return g.arquivos, nil
	}
	return g.lista, nil
}

func (g *ghCasamento) chamadas() [][]string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([][]string(nil), g.chamada...)
}

func reconciliarCom(t *testing.T, dir, ini string, g *ghCasamento, profundo bool) Relatorio {
	t.Helper()
	ad, err := vcs.Novo("github", g.run)
	require.NoError(t, err)
	rel, err := Reconciliar(dir, OpcoesReconciliar{Iniciativa: ini, Adaptador: ad, Profundo: profundo,
		Agora: func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) }})
	require.NoError(t, err)
	require.False(t, rel.Pulada, rel.Avisos)
	return rel
}

// filaDe grava o queue.json da iniciativa ini com a branch dada e devolve o caminho.
func filaDe(t *testing.T, dir, ini, branch string, items ...QueueItem) string {
	t.Helper()
	base, err := layout.Initiative(dir, ini)
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(base, 0o755))
	path := filepath.Join(base, layout.QueueFileName)
	data, err := json.Marshal(Queue{Branch: branch, SpecStatus: "reviewed", Items: items})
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

func TestCasamentoPorTitulo(t *testing.T) {
	casos := []struct{ titulo, tipo, num string }{
		{"feat(104-21b): guarda da fila por versão", "feat", "104-21b"},
		{"fix-119-01 reconcilia a fila", "fix", "119-01"},
		{"docs: feat/84-03 no fim", "feat", "84-03"},
		{"FEAT(104-21B): maiúsculas", "feat", "104-21b"},
		{"feat(77-01) e feat(77-02): duas", "feat", "77-02"},
		{"chore: fecha fix-119-01", "fix", "119-01"},
	}
	for _, c := range casos {
		assert.True(t, tituloServe(c.titulo, c.tipo, c.num), "%q deveria servir a %s-%s", c.titulo, c.tipo, c.num)
	}

	dir := t.TempDir()
	path := filaDe(t, dir, testInitiative, "feat/77-auth",
		QueueItem{TaskID: "feat-77-21b", Status: StatusQueued},
		QueueItem{TaskID: "fix-77-03", Status: StatusApproved},
		QueueItem{TaskID: "feat-77-05", Status: StatusApproved},
		QueueItem{TaskID: "feat-77-06", Status: StatusApproved},
		QueueItem{TaskID: "feat-77-07", Status: StatusApproved},
	)
	g := &ghCasamento{lista: `[
		{"number":369,"headRefName":"claude/xyz","mergedAt":"2026-12-01T10:00:00Z","title":"feat(77-21b): guarda"},
		{"number":370,"headRefName":"worktree-agent-abc","mergedAt":"2026-12-01T11:00:00Z","title":"fix-77-03: algo"},
		{"number":371,"headRefName":"chore/varias","mergedAt":"2026-12-01T12:00:00Z","title":"feat(77-05) e feat(77-06): juntas"},
		{"number":372,"headRefName":"feat/77-07-x","mergedAt":"2026-12-01T13:00:00Z","title":"feat(77-07): título e branch no mesmo PR"}]`}
	rel := reconciliarCom(t, dir, testInitiative, g, false)

	assert.Equal(t, map[string]int{
		testInitiative + "/feat-77-21b": 369,
		testInitiative + "/fix-77-03":   370,
		testInitiative + "/feat-77-05":  371,
		testInitiative + "/feat-77-06":  371,
		testInitiative + "/feat-77-07":  372,
	}, promovidasPorTask(rel), "título serve a várias tasks do mesmo PR; título e branch no mesmo PR não é ambiguidade")
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "feat-77-21b: estado local defasado (queued → merged, PR #369)")
	itens := lerItens(t, path)
	assert.Equal(t, StatusMerged, itens["feat-77-21b"].Status)
	assert.Equal(t, "2026-12-01T10:00:00Z", itens["feat-77-21b"].MergedAt)
	for _, c := range g.chamadas() {
		assert.NotEqual(t, "number,files", c[len(c)-1], "sem --profundo não lista arquivos")
	}
}

// Negativo (TST-03): tipo trocado, número vizinho com prefixo ou sufixo e PR de revert não
// servem; a fila fica byte a byte igual.
func TestCasamentoTituloNaoCasaTipoOuNumeroVizinho(t *testing.T) {
	casos := []struct{ titulo, tipo, num string }{
		{"fix(69-01): conserta", "feat", "69-01"},
		{"feat(169-01): outra", "feat", "69-01"},
		{"feat(104-21): sem sufixo", "feat", "104-21b"},
		{"feat(104-21b): com sufixo", "feat", "104-21"},
		{"feat(104-210): número maior", "feat", "104-21"},
		{"hotfix-69-01", "fix", "69-01"},
		{"feat 69-01 sem separador", "feat", "69-01"},
		{`Revert "feat(69-01): x"`, "feat", "69-01"},
		{"", "feat", "69-01"},
	}
	for _, c := range casos {
		assert.False(t, tituloServe(c.titulo, c.tipo, c.num), "%q não pode servir a %s-%s", c.titulo, c.tipo, c.num)
	}

	dir := t.TempDir()
	fila69 := filaDe(t, dir, "69-vizinhos", "", QueueItem{TaskID: "feat-69-01", Status: StatusApproved})
	fila104 := filaDe(t, dir, "104-vizinhos", "", QueueItem{TaskID: "feat-104-21b", Status: StatusApproved})
	antes69, antes104 := lerBytes(t, fila69), lerBytes(t, fila104)
	g := &ghCasamento{lista: `[
		{"number":10,"headRefName":"a","mergedAt":"2026-12-01T10:00:00Z","title":"fix(69-01): o fix, não a feature"},
		{"number":11,"headRefName":"b","mergedAt":"2026-12-01T10:00:00Z","title":"feat(169-01): outra iniciativa"},
		{"number":12,"headRefName":"c","mergedAt":"2026-12-01T10:00:00Z","title":"feat(104-21): a irmã sem sufixo"}]`}
	rel := reconciliarCom(t, dir, "", g, false)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes69, lerBytes(t, fila69))
	assert.Equal(t, antes104, lerBytes(t, fila104))
}

// Negativo: o título que cita a task da iniciativa X nunca promove a task de mesmo número na Y.
func TestCasamentoOutraIniciativaNaoCasa(t *testing.T) {
	t.Run("PR registrado na X", func(t *testing.T) {
		dir := t.TempDir()
		filaDe(t, dir, "77-auth-oauth", "", QueueItem{TaskID: "feat-77-01", Status: StatusMerged, PR: 10, MergedAt: "2026-12-01T10:00:00Z"})
		filaY := filaDe(t, dir, "77-outra", "", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		antes := lerBytes(t, filaY)
		g := &ghCasamento{lista: `[{"number":10,"headRefName":"x","mergedAt":"2026-12-01T10:00:00Z","title":"feat(77-01): da X"}]`}
		rel := reconciliarCom(t, dir, "", g, false)
		assert.Empty(t, rel.Promovidas, "o PR já é da task da X")
		assert.Equal(t, antes, lerBytes(t, filaY))
	})
	t.Run("as duas sem PR", func(t *testing.T) {
		dir := t.TempDir()
		filaX := filaDe(t, dir, "77-auth-oauth", "", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		filaY := filaDe(t, dir, "77-outra", "", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		antesX, antesY := lerBytes(t, filaX), lerBytes(t, filaY)
		g := &ghCasamento{lista: `[{"number":11,"headRefName":"x","mergedAt":"2026-12-01T10:00:00Z","title":"feat(77-01): qual delas?"}]`}
		rel := reconciliarCom(t, dir, "", g, false)
		assert.Empty(t, rel.Promovidas)
		assert.Contains(t, strings.Join(rel.Avisos, "\n"), "feat-77-01: sem PR registrado e o PR #11 cita tasks de mais de uma iniciativa")
		assert.Equal(t, antesX, lerBytes(t, filaX))
		assert.Equal(t, antesY, lerBytes(t, filaY))
	})
	t.Run("número de outra iniciativa", func(t *testing.T) {
		dir := t.TempDir()
		filaX := filaDe(t, dir, "77-auth-oauth", "", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		filaY := filaDe(t, dir, "78-outra", "", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		antesY := lerBytes(t, filaY)
		g := &ghCasamento{lista: `[{"number":12,"headRefName":"x","mergedAt":"2026-12-01T10:00:00Z","title":"feat(77-01): da 77"}]`}

		rel := reconciliarCom(t, dir, "78-outra", g, false)
		assert.Empty(t, rel.Promovidas, "só a 78 lida: o 77-01 não é dela")
		rel = reconciliarCom(t, dir, "", g, false)
		assert.Equal(t, map[string]int{"77-auth-oauth/feat-77-01": 12}, promovidasPorTask(rel))
		assert.Equal(t, StatusMerged, lerItens(t, filaX)["feat-77-01"].Status)
		assert.Equal(t, antesY, lerBytes(t, filaY))
	})
}

// O PR de consolidação da branch da iniciativa (#77, feat/81-tokens-por-janela-e-reset-suave)
// promove só as concluídas sem PR; com dois PRs dessa branch, nada muda.
func TestCasamentoBranchDaIniciativa(t *testing.T) {
	const ini, branch = "81-tokens", "feat/81-tokens-por-janela-e-reset-suave"
	itens := []QueueItem{
		{TaskID: "feat-81-01", Status: StatusApproved},
		{TaskID: "feat-81-02", Status: StatusApproved},
		{TaskID: "feat-81-03", Status: StatusQueued},
	}
	assert.True(t, branchDaIniciativaServe(" "+branch, branch))
	assert.False(t, branchDaIniciativaServe(branch+"-2", branch))
	assert.False(t, branchDaIniciativaServe("", ""), "fila sem branch não casa")

	t.Run("um PR da branch", func(t *testing.T) {
		dir := t.TempDir()
		path := filaDe(t, dir, ini, branch, itens...)
		g := &ghCasamento{lista: `[{"number":77,"headRefName":"` + branch + `","mergedAt":"2026-11-20T10:00:00Z","title":"feat: consolidação v4.6.1"}]`}
		rel := reconciliarCom(t, dir, ini, g, false)
		assert.Equal(t, map[string]int{ini + "/feat-81-01": 77, ini + "/feat-81-02": 77}, promovidasPorTask(rel))
		got := lerItens(t, path)
		assert.Equal(t, StatusQueued, got["feat-81-03"].Status, "fora de concluída a branch da iniciativa não prova a task")
		assert.Equal(t, "2026-11-20T10:00:00Z", got["feat-81-01"].MergedAt)
	})
	t.Run("dois PRs da branch", func(t *testing.T) {
		dir := t.TempDir()
		path := filaDe(t, dir, ini, branch, itens...)
		antes := lerBytes(t, path)
		g := &ghCasamento{lista: `[
			{"number":77,"headRefName":"` + branch + `","mergedAt":"2026-11-20T10:00:00Z","title":"feat: consolidação"},
			{"number":79,"headRefName":"` + branch + `","mergedAt":"2026-11-21T10:00:00Z","title":"feat: ajuste"}]`}
		rel := reconciliarCom(t, dir, ini, g, false)
		assert.Empty(t, rel.Promovidas)
		assert.Equal(t, antes, lerBytes(t, path))
	})
}

func specDe(t *testing.T, dir, ini, nome string) string {
	t.Helper()
	return writeSpecFile(t, dir, "sdd/discovery/"+ini+"/features/"+nome, "# "+nome+"\n")
}

// O PR com a iniciativa inteira (#78, #307: branch sem número) toca as specs e código: com
// --profundo promove as concluídas cujas specs ele toca; sem, nem lista os arquivos.
func TestCasamentoArquivosProfundo(t *testing.T) {
	const ini = "84-inteira"
	dir := t.TempDir()
	s1, s2, s3 := specDe(t, dir, ini, "feat-84-01-a.md"), specDe(t, dir, ini, "feat-84-02-b.md"), specDe(t, dir, ini, "feat-84-03-c.md")
	path := filaDe(t, dir, ini, "feat/84-geral",
		QueueItem{TaskID: "feat-84-01", Status: StatusApproved, SpecPath: s1},
		QueueItem{TaskID: "feat-84-02", Status: StatusApproved, SpecPath: "features/feat-84-02-b.md"},
		QueueItem{TaskID: "feat-84-03", Status: StatusQueued, SpecPath: s3},
	)
	g := &ghCasamento{
		lista:    `[{"number":78,"headRefName":"consolida-tudo","mergedAt":"2026-11-20T10:00:00Z","title":"chore: entrega a 84"}]`,
		arquivos: `[{"number":78,"files":[{"path":"` + s1 + `"},{"path":"` + s2 + `"},{"path":"` + s3 + `"},{"path":"internal/tokens/janela.go"}]}]`,
	}
	antes := lerBytes(t, path)
	rel := reconciliarCom(t, dir, ini, g, false)
	assert.Empty(t, rel.Promovidas, "sem --profundo os arquivos não contam")
	assert.Equal(t, antes, lerBytes(t, path))
	assert.Len(t, g.chamadas(), 1)

	rel = reconciliarCom(t, dir, ini, g, true)
	assert.Equal(t, map[string]int{ini + "/feat-84-01": 78, ini + "/feat-84-02": 78}, promovidasPorTask(rel),
		"o spec_path curto vale da pasta da iniciativa; a queued não é promovida pelos arquivos")
	assert.Equal(t, StatusQueued, lerItens(t, path)["feat-84-03"].Status)
	assert.Contains(t, g.chamadas(), []string{"gh", "pr", "list", "--state", "merged", "--limit", "100", "--json", "number,files"})
}

// Negativo: PR que só toca sdd/ (a spec e o status) não prova entrega; PR com código que não
// toca a spec também não.
func TestCasamentoArquivosSoComCodigo(t *testing.T) {
	const ini = "125-inteira"
	dir := t.TempDir()
	s1 := specDe(t, dir, ini, "feat-125-01-a.md")
	path := filaDe(t, dir, ini, "", QueueItem{TaskID: "feat-125-01", Status: StatusApproved, SpecPath: s1})
	antes := lerBytes(t, path)
	g := &ghCasamento{
		lista: `[{"number":300,"headRefName":"docs/so-spec","mergedAt":"2026-11-20T10:00:00Z","title":"docs: spec"},
		         {"number":307,"headRefName":"outra","mergedAt":"2026-11-21T10:00:00Z","title":"chore: código"}]`,
		arquivos: `[{"number":300,"files":[{"path":"` + s1 + `"},{"path":"sdd/discovery/` + ini + `/status.md"}]},
		            {"number":307,"files":[{"path":"internal/x.go"},{"path":"sdd/discovery/` + ini + `/features/feat-125-02-b.md"}]}]`,
	}
	rel := reconciliarCom(t, dir, ini, g, true)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes, lerBytes(t, path))
	assert.False(t, arquivosServem([]string{"internal/x.go", s1}, ""), "task sem spec não casa por arquivo")
}

// Negativo: o título aponta o #10 e a branch aponta o #11 para a mesma task; nada muda e o aviso
// cita os dois. Com --profundo, título e arquivos em PRs diferentes também.
func TestCasamentoAmbiguoNaoPromove(t *testing.T) {
	dir := t.TempDir()
	spec := specDe(t, dir, testInitiative, "feat-77-08-x.md")
	path := filaDe(t, dir, testInitiative, "", QueueItem{TaskID: "feat-77-08", Status: StatusApproved, SpecPath: spec})
	antes := lerBytes(t, path)
	g := &ghCasamento{lista: `[
		{"number":10,"headRefName":"claude/qualquer","mergedAt":"2026-12-01T10:00:00Z","title":"feat(77-08): pelo título"},
		{"number":11,"headRefName":"feat/77-08-b","mergedAt":"2026-12-01T10:30:00Z","title":"b"}]`}
	rel := reconciliarCom(t, dir, testInitiative, g, false)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes, lerBytes(t, path))
	assert.Contains(t, strings.Join(rel.Avisos, "\n"),
		"feat-77-08: sem PR registrado e mais de um PR mesclado casa com a task (#10 pelo título, #11 pela branch); nada muda, rode forge queue merged --pr <n>")

	g = &ghCasamento{
		lista: `[{"number":10,"headRefName":"claude/qualquer","mergedAt":"2026-12-01T10:00:00Z","title":"feat(77-08): pelo título"},
		         {"number":12,"headRefName":"outra","mergedAt":"2026-12-01T11:00:00Z","title":"c"}]`,
		arquivos: `[{"number":12,"files":[{"path":"` + spec + `"},{"path":"cmd/x.go"}]}]`,
	}
	rel = reconciliarCom(t, dir, testInitiative, g, true)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes, lerBytes(t, path))
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "(#10 pelo título, #12 pelos arquivos da spec)")
}

// Negativo: no modo profundo, VCS sem a listagem de arquivos ou falha do PR na listagem só avisam;
// o casamento por branch e título segue.
func TestCasamentoProfundoSemListagemSoAvisa(t *testing.T) {
	dir := t.TempDir()
	filaDe(t, dir, testInitiative, "", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
	g := &ghCasamento{
		lista:    `[{"number":40,"headRefName":"feat/77-01-x","mergedAt":"2026-12-01T10:00:00Z","title":"a"}]`,
		arquivos: "não é json",
	}
	rel := reconciliarCom(t, dir, testInitiative, g, true)
	assert.Equal(t, map[string]int{testInitiative + "/feat-77-01": 40}, promovidasPorTask(rel))
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "modo profundo pulado: saída do gh pr list --json number,files inválida")

	ad, err := vcs.Novo("github", (&ghCasamento{}).run)
	require.NoError(t, err)
	_, aviso, err := listarArquivos(dir, semListagem{ad}, time.Now().Add(time.Second))
	require.NoError(t, err)
	assert.Equal(t, "modo profundo indisponível no VCS github; casamento só por branch e título", aviso)
}

// semListagem esconde a listagem de arquivos de um adaptador (VCS sem o modo profundo).
type semListagem struct{ vcs.Adaptador }

func TestSpecDaRaiz(t *testing.T) {
	assert.Equal(t, "sdd/discovery/84-x/features/a.md", specDaRaiz("84-x", "sdd/discovery/84-x/features/a.md"))
	assert.Equal(t, "sdd/discovery/84-x/features/a.md", specDaRaiz("84-x", "./features/a.md"))
	assert.Equal(t, "", specDaRaiz("84-x", ""))
	assert.Equal(t, "", specDaRaiz("84-x", "/abs/a.md"))
}
