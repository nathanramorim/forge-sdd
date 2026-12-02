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

// Status legados de concluída (filas antigas): só eles aceitam as evidências fracas.
const (
	stCompleted = "completed"
	stDone      = "done"
)

// ghCasamento é um vcs.Runner falso (TST-04): separa as duas listagens pelo --json (lista dos
// PRs mesclados; arquivos, só no modo profundo) e responde `pr view <n> --json files` por views.
type ghCasamento struct {
	mu       sync.Mutex
	lista    string
	arquivos string
	views    map[string]string
	chamada  [][]string
}

func (g *ghCasamento) run(_ string, name string, args ...string) (string, error) {
	g.mu.Lock()
	g.chamada = append(g.chamada, append([]string{name}, args...))
	g.mu.Unlock()
	if name != "gh" || len(args) < 2 {
		return "", fmt.Errorf("chamada inesperada: %s %v", name, args)
	}
	switch {
	case args[1] == "view" && args[len(args)-1] == "files":
		if out, ok := g.views[args[2]]; ok {
			return out, nil
		}
		return "", fmt.Errorf("GraphQL: Could not resolve to a PullRequest with the number of %s", args[2])
	case args[1] == "list" && args[len(args)-1] == "number,files":
		return g.arquivos, nil
	case args[1] == "list":
		return g.lista, nil
	}
	return "", fmt.Errorf("chamada inesperada: %v", args)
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

// pr monta um PR mesclado no JSON do gh.
func pr(n int, branch, titulo string) string {
	return fmt.Sprintf(`{"number":%d,"headRefName":%q,"mergedAt":"2026-11-20T10:00:00Z","title":%q}`, n, branch, titulo)
}

func lista(prs ...string) string { return "[" + strings.Join(prs, ",") + "]" }

// arquivosJSON monta a resposta de `gh pr view --json files`.
func arquivosJSON(caminhos ...string) string {
	partes := make([]string, 0, len(caminhos))
	for _, c := range caminhos {
		partes = append(partes, fmt.Sprintf(`{"path":%q}`, c))
	}
	return `{"files":[` + strings.Join(partes, ",") + `]}`
}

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
	path := filaDe(t, dir, testInitiative, "feat/77-auth",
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
	rel := reconciliarCom(t, dir, testInitiative, g, false)

	assert.Equal(t, map[string]int{
		testInitiative + "/feat-77-21b": 369,
		testInitiative + "/fix-77-03":   370,
		testInitiative + "/feat-77-05":  371,
		testInitiative + "/feat-77-06":  371,
		testInitiative + "/feat-77-07":  372,
	}, promovidasPorTask(rel), "título de vários IDs serve a cada um; título e branch no mesmo PR não é ambiguidade")
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "feat-77-21b: estado local defasado (queued → merged, PR #369)")
	assert.Equal(t, StatusMerged, lerItens(t, path)["feat-77-21b"].Status)
	for _, c := range g.chamadas() {
		assert.Equal(t, "list", c[2], "sem branch da iniciativa legada nem --profundo, só a listagem")
	}
}

// Negativo (TST-03): tipo trocado, número vizinho, citação fora do prefixo convencional, título
// sem ":" e revert não servem; a fila fica byte a byte igual.
func TestCasamentoTituloNaoCasaTipoOuNumeroVizinho(t *testing.T) {
	casos := []struct{ titulo, tipo, num string }{
		{"fix(69-01): conserta", "feat", "69-01"},
		{"feat(169-01): outra", "feat", "69-01"},
		{"feat(104-21): sem sufixo", "feat", "104-21b"},
		{"feat(104-21b): com sufixo", "feat", "104-21"},
		{"feat(104-21bc): sufixo maior", "feat", "104-21b"},
		{"feat(104-210): número maior", "feat", "104-21"},
		{"hotfix-69-01: x", "fix", "69-01"},
		{"feat(77-05) e fix(77-06): tipos trocados", "feat", "77-06"},
		{"docs: pré-requisito da feat-119-01c", "feat", "119-01c"},
		{"chore: fecha fix-119-01", "fix", "119-01"},
		{"fix-119-01 sem dois-pontos", "fix", "119-01"},
		{`Revert "feat(69-01): x"`, "feat", "69-01"},
		{"", "feat", "69-01"},
	}
	for _, c := range casos {
		assert.False(t, tituloServe(c.titulo, c.tipo, c.num), "%q não pode servir a %s-%s", c.titulo, c.tipo, c.num)
	}

	dir := t.TempDir()
	fila69 := filaDe(t, dir, "69-vizinhos", "", QueueItem{TaskID: "feat-69-01", Status: StatusApproved})
	fila104 := filaDe(t, dir, "104-vizinhos", "", QueueItem{TaskID: "feat-104-21b", Status: StatusApproved})
	fila119 := filaDe(t, dir, "119-vizinhos", "", QueueItem{TaskID: "feat-119-01c", Status: StatusApproved})
	antes69, antes104, antes119 := lerBytes(t, fila69), lerBytes(t, fila104), lerBytes(t, fila119)
	g := &ghCasamento{lista: lista(
		pr(10, "a", "fix(69-01): o fix, não a feature"),
		pr(11, "b", "feat(169-01): outra iniciativa"),
		pr(12, "c", "feat(104-21): a irmã sem sufixo"),
		pr(13, "d", "feat(119-01b): pré-requisito da feat-119-01c"))}
	rel := reconciliarCom(t, dir, "", g, false)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes69, lerBytes(t, fila69))
	assert.Equal(t, antes104, lerBytes(t, fila104))
	assert.Equal(t, antes119, lerBytes(t, fila119))
}

// Negativo: o título que cita a task da iniciativa X nunca promove a task de mesmo número na Y.
func TestCasamentoOutraIniciativaNaoCasa(t *testing.T) {
	t.Run("PR registrado na X", func(t *testing.T) {
		dir := t.TempDir()
		filaDe(t, dir, "77-auth-oauth", "", QueueItem{TaskID: "feat-77-01", Status: StatusMerged, PR: 10, MergedAt: "2026-12-01T10:00:00Z"})
		filaY := filaDe(t, dir, "77-outra", "", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		antes := lerBytes(t, filaY)
		g := &ghCasamento{lista: lista(pr(10, "x", "feat(77-01): da X"))}
		rel := reconciliarCom(t, dir, "", g, false)
		assert.Empty(t, rel.Promovidas, "o PR já é da task da X")
		assert.Equal(t, antes, lerBytes(t, filaY))
	})
	t.Run("as duas sem PR", func(t *testing.T) {
		dir := t.TempDir()
		filaX := filaDe(t, dir, "77-auth-oauth", "", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		filaY := filaDe(t, dir, "77-outra", "", QueueItem{TaskID: "feat-77-01", Status: StatusApproved})
		antesX, antesY := lerBytes(t, filaX), lerBytes(t, filaY)
		g := &ghCasamento{lista: lista(pr(11, "x", "feat(77-01): qual delas?"))}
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
		g := &ghCasamento{lista: lista(pr(12, "x", "feat(77-01): da 77"))}

		rel := reconciliarCom(t, dir, "78-outra", g, false)
		assert.Empty(t, rel.Promovidas, "só a 78 lida: o 77-01 não é dela")
		rel = reconciliarCom(t, dir, "", g, false)
		assert.Equal(t, map[string]int{"77-auth-oauth/feat-77-01": 12}, promovidasPorTask(rel))
		assert.Equal(t, StatusMerged, lerItens(t, filaX)["feat-77-01"].Status)
		assert.Equal(t, antesY, lerBytes(t, filaY))
	})
}

// O PR de consolidação da branch da iniciativa (#77, feat/81-tokens-por-janela-e-reset-suave)
// promove só as legadas (completed, done) sem PR, e só se tocar código; approved e queued não
// mudam; com dois PRs dessa branch, ou PR só de sdd/ (caso do #120), nada muda.
func TestCasamentoBranchDaIniciativa(t *testing.T) {
	const ini, branch = "81-tokens", "feat/81-tokens-por-janela-e-reset-suave"
	itens := []QueueItem{
		{TaskID: "feat-81-01", Status: stCompleted},
		{TaskID: "feat-81-02", Status: stDone},
		{TaskID: "feat-81-03", Status: StatusQueued},
		{TaskID: "feat-81-04", Status: StatusApproved},
	}
	assert.True(t, branchDaIniciativaServe(" "+branch, branch))
	assert.False(t, branchDaIniciativaServe(branch+"-2", branch))
	assert.False(t, branchDaIniciativaServe("", ""), "fila sem branch não casa")

	t.Run("um PR da branch, com código", func(t *testing.T) {
		dir := t.TempDir()
		path := filaDe(t, dir, ini, branch, itens...)
		g := &ghCasamento{lista: lista(pr(77, branch, "feat: consolidação v4.6.1")),
			views: map[string]string{"77": arquivosJSON("sdd/discovery/81-tokens/status.md", "internal/tokens/janela.go")}}
		rel := reconciliarCom(t, dir, ini, g, false)
		assert.Equal(t, map[string]int{ini + "/feat-81-01": 77, ini + "/feat-81-02": 77}, promovidasPorTask(rel))
		got := lerItens(t, path)
		assert.Equal(t, StatusQueued, got["feat-81-03"].Status)
		assert.Equal(t, StatusApproved, got["feat-81-04"].Status, "approved, com PR aberto, não é promovida pela branch da iniciativa")
		assert.Equal(t, "2026-11-20T10:00:00Z", got["feat-81-01"].MergedAt)
		assert.Contains(t, g.chamadas(), []string{"gh", "pr", "view", "77", "--json", "files"})
	})
	t.Run("dois PRs da branch", func(t *testing.T) {
		dir := t.TempDir()
		path := filaDe(t, dir, ini, branch, itens...)
		antes := lerBytes(t, path)
		g := &ghCasamento{lista: lista(pr(77, branch, "feat: consolidação"), pr(79, branch, "feat: ajuste"))}
		rel := reconciliarCom(t, dir, ini, g, false)
		assert.Empty(t, rel.Promovidas)
		assert.Equal(t, antes, lerBytes(t, path))
	})
}

// Negativo obrigatório (caso do #120 na 106): o único PR mesclado da branch da iniciativa é só
// discovery em sdd/. Nem a feat-106-42a approved sem PR (PR dela ainda aberto) nem uma legada
// completed são promovidas.
func TestCasamentoBranchDaIniciativaCaso120(t *testing.T) {
	const ini, branch = "106-pr-draft-revisao-e-ci", "feat/106-pr-draft-revisao-e-ci"
	soDiscovery := arquivosJSON("sdd/discovery/"+ini+"/discovery.md", "sdd/discovery/"+ini+"/plan.md")

	t.Run("approved sem PR", func(t *testing.T) {
		dir := t.TempDir()
		path := filaDe(t, dir, ini, branch, QueueItem{TaskID: "feat-106-42a", Status: StatusApproved})
		antes := lerBytes(t, path)
		g := &ghCasamento{lista: lista(pr(120, branch, "docs(106): discovery")), views: map[string]string{"120": soDiscovery}}
		rel := reconciliarCom(t, dir, ini, g, false)
		assert.Empty(t, rel.Promovidas)
		assert.Equal(t, antes, lerBytes(t, path))
		for _, c := range g.chamadas() {
			assert.Equal(t, "list", c[2], "sem task legada, nem consulta os arquivos do PR")
		}
	})
	t.Run("approved com PR de código", func(t *testing.T) {
		dir := t.TempDir()
		path := filaDe(t, dir, ini, branch, QueueItem{TaskID: "feat-106-42a", Status: StatusApproved})
		antes := lerBytes(t, path)
		g := &ghCasamento{lista: lista(pr(120, branch, "feat: consolidação")), views: map[string]string{"120": arquivosJSON("internal/x.go")}}
		rel := reconciliarCom(t, dir, ini, g, false)
		assert.Empty(t, rel.Promovidas, "sem o instante da conclusão, approved nunca casa pela branch da iniciativa")
		assert.Equal(t, antes, lerBytes(t, path))
	})
	t.Run("legada com PR só de sdd/", func(t *testing.T) {
		dir := t.TempDir()
		path := filaDe(t, dir, ini, branch, QueueItem{TaskID: "feat-106-41", Status: stCompleted})
		antes := lerBytes(t, path)
		g := &ghCasamento{lista: lista(pr(120, branch, "docs(106): discovery")), views: map[string]string{"120": soDiscovery}}
		rel := reconciliarCom(t, dir, ini, g, false)
		assert.Empty(t, rel.Promovidas)
		assert.Equal(t, antes, lerBytes(t, path))
		assert.Contains(t, strings.Join(rel.Avisos, "\n"), ini+": o PR #120 da branch da iniciativa só toca sdd/; não prova entrega")
	})
}

func specDe(t *testing.T, dir, ini, nome string) string {
	t.Helper()
	return writeSpecFile(t, dir, "sdd/discovery/"+ini+"/features/"+nome, "# "+nome+"\n")
}

// O PR com a iniciativa inteira (#78, #307: branch sem número) toca as specs e código: com
// --profundo promove as legadas cujas specs ele toca; sem, nem lista os arquivos. A approved
// sem PR registrado (PR dela aberto) cuja spec um PR irmão editou não é promovida.
func TestCasamentoArquivosProfundo(t *testing.T) {
	const ini = "84-inteira"
	dir := t.TempDir()
	s1, s2, s3, s4 := specDe(t, dir, ini, "feat-84-01-a.md"), specDe(t, dir, ini, "feat-84-02-b.md"),
		specDe(t, dir, ini, "feat-84-03-c.md"), specDe(t, dir, ini, "feat-84-04-d.md")
	path := filaDe(t, dir, ini, "feat/84-geral",
		QueueItem{TaskID: "feat-84-01", Status: stCompleted, SpecPath: s1},
		QueueItem{TaskID: "feat-84-02", Status: stDone, SpecPath: "features/feat-84-02-b.md"},
		QueueItem{TaskID: "feat-84-03", Status: StatusQueued, SpecPath: s3},
		QueueItem{TaskID: "feat-84-04", Status: StatusApproved, SpecPath: s4},
	)
	g := &ghCasamento{
		lista: lista(pr(78, "consolida-tudo", "chore: entrega a 84"), pr(80, "irma", "chore: ajusta a spec da 84-04")),
		arquivos: `[{"number":78,"files":[{"path":"` + s1 + `"},{"path":"` + s2 + `"},{"path":"` + s3 + `"},{"path":"internal/tokens/janela.go"}]},
		            {"number":80,"files":[{"path":"` + s4 + `"},{"path":"internal/outra.go"}]}]`,
	}
	antes := lerBytes(t, path)
	rel := reconciliarCom(t, dir, ini, g, false)
	assert.Empty(t, rel.Promovidas, "sem --profundo os arquivos não contam")
	assert.Equal(t, antes, lerBytes(t, path))
	assert.Len(t, g.chamadas(), 1)

	rel = reconciliarCom(t, dir, ini, g, true)
	assert.Equal(t, map[string]int{ini + "/feat-84-01": 78, ini + "/feat-84-02": 78}, promovidasPorTask(rel),
		"o spec_path curto vale da pasta da iniciativa; queued e approved não são promovidas pelos arquivos")
	got := lerItens(t, path)
	assert.Equal(t, StatusQueued, got["feat-84-03"].Status)
	assert.Equal(t, StatusApproved, got["feat-84-04"].Status, "PR irmão que edita a spec da approved não a promove")
	assert.Contains(t, g.chamadas(), []string{"gh", "pr", "list", "--state", "merged", "--limit", "100", "--json", "number,files"})
}

// Negativo: PR que só toca sdd/ (a spec e o status) não prova entrega; PR com código que não
// toca a spec também não.
func TestCasamentoArquivosSoComCodigo(t *testing.T) {
	const ini = "125-inteira"
	dir := t.TempDir()
	s1 := specDe(t, dir, ini, "feat-125-01-a.md")
	path := filaDe(t, dir, ini, "", QueueItem{TaskID: "feat-125-01", Status: stCompleted, SpecPath: s1})
	antes := lerBytes(t, path)
	g := &ghCasamento{
		lista: lista(pr(300, "docs/so-spec", "docs: spec"), pr(307, "outra", "chore: código")),
		arquivos: `[{"number":300,"files":[{"path":"` + s1 + `"},{"path":"sdd/discovery/` + ini + `/status.md"}]},
		            {"number":307,"files":[{"path":"internal/x.go"},{"path":"sdd/discovery/` + ini + `/features/feat-125-02-b.md"}]}]`,
	}
	rel := reconciliarCom(t, dir, ini, g, true)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes, lerBytes(t, path))
	assert.False(t, arquivosServem([]string{"internal/x.go", s1}, ""), "task sem spec não casa por arquivo")
}

// Negativo: listagem no limite (300 PRs, ou 100 com arquivos) não prova que o PR é único: a
// branch da iniciativa e os arquivos não promovem, com aviso; branch da task e título seguem.
func TestCasamentoJanelaCheiaNaoPromovePorEvidenciaFraca(t *testing.T) {
	const ini, branch = "81-tokens", "feat/81-tokens-por-janela-e-reset-suave"
	dir := t.TempDir()
	spec := specDe(t, dir, ini, "feat-81-05-e.md")
	path := filaDe(t, dir, ini, branch,
		QueueItem{TaskID: "feat-81-01", Status: stCompleted},
		QueueItem{TaskID: "feat-81-02", Status: StatusApproved},
		QueueItem{TaskID: "feat-81-03", Status: StatusApproved},
		QueueItem{TaskID: "feat-81-05", Status: stDone, SpecPath: spec},
	)
	prs := []string{pr(77, branch, "feat: consolidação"), pr(78, "feat/81-02-x", "b"), pr(79, "outra", "feat(81-03): pelo título"), pr(90, "y", "chore: tudo")}
	for n := 1000; len(prs) < LimiteListaMesclados; n++ {
		prs = append(prs, pr(n, fmt.Sprintf("enchimento/%d", n), "chore: enche"))
	}
	arquivos := []string{`{"number":90,"files":[{"path":"` + spec + `"},{"path":"internal/x.go"}]}`}
	for n := 1000; len(arquivos) < LimiteListaArquivos; n++ {
		arquivos = append(arquivos, fmt.Sprintf(`{"number":%d,"files":[{"path":"internal/y.go"}]}`, n))
	}
	g := &ghCasamento{lista: lista(prs...), arquivos: "[" + strings.Join(arquivos, ",") + "]",
		views: map[string]string{"77": arquivosJSON("internal/tokens/janela.go")}}
	rel := reconciliarCom(t, dir, ini, g, true)

	assert.Equal(t, map[string]int{ini + "/feat-81-02": 78, ini + "/feat-81-03": 79}, promovidasPorTask(rel))
	got := lerItens(t, path)
	assert.Equal(t, stCompleted, got["feat-81-01"].Status)
	assert.Equal(t, stDone, got["feat-81-05"].Status)
	avisos := strings.Join(rel.Avisos, "\n")
	assert.Contains(t, avisos, "branch da iniciativa não conferida: a listagem veio cheia (300 PRs)")
	assert.Contains(t, avisos, "modo profundo sem casamento por arquivo: a listagem veio cheia (100 PRs)")
	for _, c := range g.chamadas() {
		assert.NotEqual(t, "view", c[2], "janela cheia: nem consulta os arquivos do PR da iniciativa")
	}
}

// Negativo: o título aponta o #10 e a branch aponta o #11 para a mesma task; nada muda e o aviso
// cita os dois. Com --profundo, título e arquivos em PRs diferentes também.
func TestCasamentoAmbiguoNaoPromove(t *testing.T) {
	dir := t.TempDir()
	spec := specDe(t, dir, testInitiative, "feat-77-08-x.md")
	path := filaDe(t, dir, testInitiative, "", QueueItem{TaskID: "feat-77-08", Status: stCompleted, SpecPath: spec})
	antes := lerBytes(t, path)
	g := &ghCasamento{lista: lista(pr(10, "claude/qualquer", "feat(77-08): pelo título"), pr(11, "feat/77-08-b", "b"))}
	rel := reconciliarCom(t, dir, testInitiative, g, false)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes, lerBytes(t, path))
	assert.Contains(t, strings.Join(rel.Avisos, "\n"),
		"feat-77-08: sem PR registrado e mais de um PR mesclado casa com a task (#10 pelo título, #11 pela branch); nada muda, rode forge queue merged --pr <n>")

	g = &ghCasamento{
		lista:    lista(pr(10, "claude/qualquer", "feat(77-08): pelo título"), pr(12, "outra", "c")),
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
	g := &ghCasamento{lista: lista(pr(40, "feat/77-01-x", "a")), arquivos: "não é json"}
	rel := reconciliarCom(t, dir, testInitiative, g, true)
	assert.Equal(t, map[string]int{testInitiative + "/feat-77-01": 40}, promovidasPorTask(rel))
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "modo profundo pulado: saída do gh pr list --json number,files inválida")

	ad, err := vcs.Novo("github", (&ghCasamento{}).run)
	require.NoError(t, err)
	_, cheia, aviso, err := listarArquivos(dir, semListagem{ad}, time.Now().Add(time.Second))
	require.NoError(t, err)
	assert.False(t, cheia)
	assert.Equal(t, "modo profundo indisponível no VCS github; casamento só por branch e título", aviso)
}

// semListagem esconde a leitura de arquivos de um adaptador (VCS sem o modo profundo).
type semListagem struct{ vcs.Adaptador }

func TestConcluidaLegadaNaoIncluiApproved(t *testing.T) {
	assert.True(t, concluidaLegada(stCompleted))
	assert.True(t, concluidaLegada(stDone))
	for _, s := range []string{StatusApproved, StatusMerged, StatusQueued, StatusReviewPending, ""} {
		assert.False(t, concluidaLegada(s), s)
	}
}

func TestSpecDaRaiz(t *testing.T) {
	assert.Equal(t, "sdd/discovery/84-x/features/a.md", specDaRaiz("84-x", "sdd/discovery/84-x/features/a.md"))
	assert.Equal(t, "sdd/discovery/84-x/features/a.md", specDaRaiz("84-x", "./features/a.md"))
	assert.Equal(t, "", specDaRaiz("84-x", ""))
	assert.Equal(t, "", specDaRaiz("84-x", "/abs/a.md"))
}
