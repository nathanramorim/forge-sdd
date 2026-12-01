package queue

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/ferramentas"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ghFalso é um vcs.Runner que nunca chama o gh de verdade (TST-04): responde a `pr list` e a
// `pr view <n>` pelo mapa, e registra cada chamada.
type ghFalso struct {
	mu      sync.Mutex
	lista   string
	views   map[string]string
	erro    error
	espera  time.Duration
	chamada [][]string
}

func (g *ghFalso) run(_ string, name string, args ...string) (string, error) {
	g.mu.Lock()
	g.chamada = append(g.chamada, append([]string{name}, args...))
	g.mu.Unlock()
	if g.espera > 0 {
		time.Sleep(g.espera)
	}
	if g.erro != nil {
		return "", g.erro
	}
	if name != "gh" || len(args) < 2 {
		return "", fmt.Errorf("chamada inesperada: %s %v", name, args)
	}
	switch args[1] {
	case "list":
		return g.lista, nil
	case "view":
		if out, ok := g.views[args[2]]; ok {
			return out, nil
		}
		return "", fmt.Errorf("GraphQL: Could not resolve to a PullRequest with the number of %s", args[2])
	}
	return "", fmt.Errorf("chamada inesperada: %v", args)
}

func (g *ghFalso) chamadas() [][]string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([][]string(nil), g.chamada...)
}

func adaptadorGh(t *testing.T, g *ghFalso) vcs.Adaptador {
	t.Helper()
	ad, err := vcs.Novo("github", g.run)
	require.NoError(t, err)
	return ad
}

func opcoesTeste(ad vcs.Adaptador) OpcoesReconciliar {
	return OpcoesReconciliar{Iniciativa: testInitiative, Adaptador: ad,
		Agora: func() time.Time { return time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC) }}
}

func lerBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}

func TestReconciliar_PRRegistradoMesclado(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-01", Status: StatusApproved, PR: 40},
		QueueItem{TaskID: "feat-77-02", Status: StatusQueued, PR: 41},
		QueueItem{TaskID: "feat-77-03", Status: StatusApproved, PR: 7},
		QueueItem{TaskID: "feat-77-04", Status: StatusMerged, PR: 5, MergedAt: "2026-11-01T00:00:00Z"},
	)
	g := &ghFalso{
		lista: `[{"number":40,"headRefName":"feat/77-01-x","mergedAt":"2026-12-01T10:00:00Z","title":"a"},
		         {"number":41,"headRefName":"feat/77-02-y","mergedAt":"2026-12-01T11:00:00Z","title":"b"}]`,
		views: map[string]string{"7": `{"state":"MERGED","mergedAt":"2026-10-01T09:00:00Z"}`},
	}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)
	assert.False(t, rel.Pulada)
	require.Len(t, rel.Promovidas, 3)

	itens := lerItens(t, path)
	assert.Equal(t, StatusMerged, itens["feat-77-01"].Status)
	assert.Equal(t, "2026-12-01T10:00:00Z", itens["feat-77-01"].MergedAt)
	// queued com PR mesclado: promove com o aviso de estado defasado (decisão 1 do dono).
	assert.Equal(t, StatusMerged, itens["feat-77-02"].Status)
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "feat-77-02: estado local defasado (queued → merged, PR #41)")
	// PR registrado fora da lista: uma consulta avulsa decide.
	assert.Equal(t, StatusMerged, itens["feat-77-03"].Status)
	assert.Equal(t, 7, itens["feat-77-03"].PR)
	assert.Equal(t, "2026-10-01T09:00:00Z", itens["feat-77-03"].MergedAt)
	// merged é terminal: não muda e não é regravado.
	assert.Equal(t, "2026-11-01T00:00:00Z", itens["feat-77-04"].MergedAt)

	views := 0
	for _, c := range g.chamadas() {
		if c[2] == "view" {
			views++
			assert.Equal(t, []string{"gh", "pr", "view", "7", "--json", "state,mergedAt"}, c)
		} else {
			assert.Equal(t, []string{"gh", "pr", "list", "--state", "merged", "--limit", "300", "--json", "number,headRefName,mergedAt,title"}, c)
		}
	}
	assert.Equal(t, 1, views)
}

// Negativo: PR registrado ainda aberto, ou fechado sem merge, não promove; a fila fica igual.
func TestReconciliar_PRAbertoNaoMuda(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-01", Status: StatusApproved, PR: 50},
		QueueItem{TaskID: "feat-77-02", Status: StatusApproved, PR: 51},
	)
	antes := lerBytes(t, path)
	g := &ghFalso{
		// Um PR mesclado de outra task com a mesma branch não muda a decisão: o PR registrado decide.
		lista: `[{"number":60,"headRefName":"feat/77-01-x","mergedAt":"2026-12-01T10:00:00Z","title":"a"}]`,
		views: map[string]string{
			"50": `{"state":"OPEN","mergedAt":null}`,
			"51": `{"state":"CLOSED","mergedAt":null}`,
		},
	}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes, lerBytes(t, path))
}

func TestReconciliar_LegadoPorBranch(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-19c", Status: StatusApproved},
		QueueItem{TaskID: "fix-77-05", Status: StatusQueued},
		QueueItem{TaskID: "feat-77-19", Status: StatusQueued},
	)
	g := &ghFalso{lista: `[
		{"number":344,"headRefName":"feat/77-19c-handoff","mergedAt":"2026-12-01T10:00:00Z","title":"a"},
		{"number":345,"headRefName":"fix/77-05","mergedAt":"2026-12-01T11:00:00Z","title":"b"}]`}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)

	itens := lerItens(t, path)
	assert.Equal(t, StatusMerged, itens["feat-77-19c"].Status)
	assert.Equal(t, 344, itens["feat-77-19c"].PR)
	assert.Equal(t, StatusMerged, itens["fix-77-05"].Status, "branch que termina em /<sufixo>")
	assert.Equal(t, 345, itens["fix-77-05"].PR)
	// 77-19 não casa com feat/77-19c-handoff: o sufixo exige "-" ou fim depois dele.
	assert.Equal(t, StatusQueued, itens["feat-77-19"].Status)
	assert.Len(t, rel.Promovidas, 2)
	for _, c := range g.chamadas() {
		assert.NotEqual(t, "view", c[2], "task sem PR não gera consulta avulsa")
	}
}

// Negativo: dois PRs mesclados casam com a branch, ou o único é a branch da spec do fix.
func TestReconciliar_LegadoAmbiguoOuBranchDaSpecNaoMuda(t *testing.T) {
	dir := t.TempDir()
	base, err := layout.Initiative(dir, testInitiative)
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(base+"/fixes", 0o755))
	require.NoError(t, os.WriteFile(base+"/fixes/fix-77-20-algo.md",
		[]byte("# fix-77-20\n\n**Branch da spec:** `fix/77-20-algo-spec` (só spec)\n"), 0o644))
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-08", Status: StatusApproved},
		QueueItem{TaskID: "fix-77-20", Status: StatusApproved, SpecPath: "sdd/discovery/" + testInitiative + "/fixes/fix-77-20-algo.md"},
	)
	antes := lerBytes(t, path)
	g := &ghFalso{lista: `[
		{"number":10,"headRefName":"feat/77-08-a","mergedAt":"2026-12-01T10:00:00Z","title":"a"},
		{"number":11,"headRefName":"feat/77-08-b","mergedAt":"2026-12-01T10:30:00Z","title":"b"},
		{"number":12,"headRefName":"fix/77-20-algo-spec","mergedAt":"2026-12-01T11:00:00Z","title":"c"}]`}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes, lerBytes(t, path))
	avisos := strings.Join(rel.Avisos, "\n")
	assert.Contains(t, avisos, "feat-77-08: sem PR registrado e mais de um PR mesclado casa com a branch (#10, #11)")
	assert.Contains(t, avisos, "1 task(s) concluída(s) sem PR candidato; use --verbose para listar")
	assert.NotContains(t, avisos, "fix-77-20:", "sem --verbose, a task sem candidato só entra no resumo")

	opts := opcoesTeste(adaptadorGh(t, g))
	opts.Verbose = true
	rel, err = Reconciliar(dir, opts)
	require.NoError(t, err)
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "fix-77-20: sem PR registrado e nenhum PR mesclado")
}

// Negativo: feat-N-01 e fix-N-01 na mesma fila e só o fix tem PR mesclado (fix/N-01-...): a
// feature não casa com a branch do fix, nem quando o tipo vem só do nome da spec. A feature
// nascida de um fix (**Origem:** fix-...) casa com fix/N-03-... quando nenhum fix-N-03 existe.
func TestReconciliar_FeatEFixComMesmoNumeroNaoSeConfundem(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-01", Status: StatusApproved},
		QueueItem{TaskID: "77-02", Status: StatusApproved, SpecPath: "sdd/discovery/" + testInitiative + "/features/feat-77-02-x.md"},
		QueueItem{TaskID: "fix-77-01", Status: StatusReviewPending},
		QueueItem{TaskID: "fix-77-02", Status: StatusApproved},
		QueueItem{TaskID: "feat-77-03", Status: StatusApproved, SpecPath: writeSpecFile(t, dir,
			"sdd/discovery/"+testInitiative+"/features/feat-77-03-x.md", "# feat-77-03\n\n**Origem:** `fix-77-30` (fixes/...)\n")},
	)
	g := &ghFalso{lista: `[
		{"number":318,"headRefName":"fix/77-01-skill-por-caminho","mergedAt":"2026-12-01T10:00:00Z","title":"a"},
		{"number":321,"headRefName":"fix/77-02-flow","mergedAt":"2026-12-01T11:00:00Z","title":"b"},
		{"number":330,"headRefName":"fix/77-03-de-um-fix","mergedAt":"2026-12-01T12:00:00Z","title":"c"}]`}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)

	itens := lerItens(t, path)
	assert.Equal(t, StatusApproved, itens["feat-77-01"].Status, "fix/ não casa com feat-")
	assert.Zero(t, itens["feat-77-01"].PR)
	assert.Equal(t, StatusApproved, itens["77-02"].Status, "o tipo vem da spec: feature")
	assert.Equal(t, StatusMerged, itens["fix-77-01"].Status)
	assert.Equal(t, 318, itens["fix-77-01"].PR)
	assert.Equal(t, StatusMerged, itens["fix-77-02"].Status)
	assert.Equal(t, 321, itens["fix-77-02"].PR)
	assert.Equal(t, StatusMerged, itens["feat-77-03"].Status, "sem fix-77-03 na fila, fix/77-03 serve à feature")
	assert.Equal(t, 330, itens["feat-77-03"].PR)
	require.Len(t, rel.Promovidas, 3)
}

// Negativo: um PR mesclado que casa com duas tasks da iniciativa não decide nenhuma delas.
func TestReconciliar_MesmoPRParaDuasTasksEhAmbiguo(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "fix-77-03", Status: StatusApproved},
		QueueItem{TaskID: "fix-77-03-repetida", Status: StatusApproved},
		QueueItem{TaskID: "fix-77-04", Status: StatusApproved},
		QueueItem{TaskID: "fix-77-05", Status: StatusApproved, PR: 90},
	)
	antes := lerBytes(t, path)
	g := &ghFalso{lista: `[
		{"number":80,"headRefName":"fix/77-03-a","mergedAt":"2026-12-01T10:00:00Z","title":"a"},
		{"number":90,"headRefName":"fix/77-04-b","mergedAt":"2026-12-01T10:00:00Z","title":"b"}]`,
		views: map[string]string{}}
	opts := opcoesTeste(adaptadorGh(t, g))
	opts.DryRun = true
	rel, err := Reconciliar(dir, opts)
	require.NoError(t, err)

	promovidas := map[string]int{}
	for _, p := range rel.Promovidas {
		promovidas[p.TaskID] = p.PR
	}
	assert.NotContains(t, promovidas, "fix-77-03")
	assert.NotContains(t, promovidas, "fix-77-03-repetida")
	// O #90 já é o PR registrado da fix-77-05: não serve para a fix-77-04 pela branch.
	assert.NotContains(t, promovidas, "fix-77-04")
	assert.Equal(t, map[string]int{"fix-77-05": 90}, promovidas)
	avisos := strings.Join(rel.Avisos, "\n")
	assert.Contains(t, avisos, "fix-77-03: sem PR registrado e o PR #80 casa com mais de uma task da iniciativa")
	assert.Contains(t, avisos, "fix-77-03-repetida: sem PR registrado e o PR #80 casa com mais de uma task da iniciativa")
	assert.Equal(t, antes, lerBytes(t, path))
}

func TestReconciliar_DryRunNaoEscreve(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-01", Status: StatusApproved, PR: 40},
		QueueItem{TaskID: "feat-77-02", Status: StatusReviewPending},
	)
	antes := lerBytes(t, path)
	g := &ghFalso{lista: `[
		{"number":40,"headRefName":"feat/77-01-x","mergedAt":"2026-12-01T10:00:00Z","title":"a"},
		{"number":41,"headRefName":"feat/77-02-y","mergedAt":"2026-12-01T11:00:00Z","title":"b"}]`}
	opts := opcoesTeste(adaptadorGh(t, g))
	opts.DryRun = true
	rel, err := Reconciliar(dir, opts)
	require.NoError(t, err)
	assert.True(t, rel.DryRun)
	require.Len(t, rel.Promovidas, 2)
	assert.Equal(t, Promocao{Iniciativa: testInitiative, TaskID: "feat-77-02", De: StatusReviewPending, PR: 41, MergedAt: "2026-12-01T11:00:00Z"}, rel.Promovidas[1])
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "review_pending → merged, PR #41")
	assert.Equal(t, antes, lerBytes(t, path), "--dry-run não escreve (ARQ-05)")
}

// Negativo: sem gh (ausente, sem autenticação ou VCS nenhum) a fila fica byte a byte igual e o
// motivo sai como aviso, nunca como erro.
func TestReconciliar_SemGhNaoAlteraFila(t *testing.T) {
	casos := map[string]struct {
		ad     func(t *testing.T) vcs.Adaptador
		motivo string
	}{
		"gh ausente": {func(t *testing.T) vcs.Adaptador {
			return adaptadorGh(t, &ghFalso{erro: fmt.Errorf("gh pr: %w", &exec.Error{Name: "gh", Err: exec.ErrNotFound})})
		}, "reconciliação pulada: gh ausente"},
		"sem autenticação": {func(t *testing.T) vcs.Adaptador {
			return adaptadorGh(t, &ghFalso{erro: errors.New("gh pr: exit status 4: To get started with GitHub CLI, please run:  gh auth login")})
		}, "reconciliação pulada: gh falhou: gh pr: exit status 4"},
		"VCS nenhum": {func(t *testing.T) vcs.Adaptador {
			ad, err := vcs.Novo("nenhum", (&ghFalso{}).run)
			require.NoError(t, err)
			return ad
		}, "reconciliação pulada: VCS nenhum, não há PR para consultar"},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			dir := t.TempDir()
			path := writeInitiativeQueue(t, dir,
				QueueItem{TaskID: "feat-77-01", Status: StatusApproved, PR: 40},
				QueueItem{TaskID: "feat-77-02", Status: StatusApproved},
			)
			antes := lerBytes(t, path)
			rel, err := Reconciliar(dir, opcoesTeste(c.ad(t)))
			require.NoError(t, err, "sem gh é aviso, não erro")
			assert.True(t, rel.Pulada)
			assert.Empty(t, rel.Promovidas)
			assert.Contains(t, strings.Join(rel.Avisos, "\n"), c.motivo)
			assert.Equal(t, antes, lerBytes(t, path))
		})
	}
}

// Negativo: o prazo de 10 s do executor ou o prazo total cortam a reconciliação inteira, mesmo
// depois de a lista já ter dito que um PR foi mesclado; a fila fica byte a byte igual.
func TestReconciliar_PrazoEstouradoNaoAlteraFila(t *testing.T) {
	t.Run("prazo do executor", func(t *testing.T) {
		dir := t.TempDir()
		path := writeInitiativeQueue(t, dir, QueueItem{TaskID: "feat-77-01", Status: StatusApproved, PR: 40})
		antes := lerBytes(t, path)
		g := &ghFalso{erro: fmt.Errorf("gh pr list: %w", ferramentas.ErrPrazo)}
		rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
		require.NoError(t, err)
		assert.True(t, rel.Pulada)
		assert.Contains(t, strings.Join(rel.Avisos, "\n"), "reconciliação pulada: prazo de 10 s do gh estourado")
		assert.Equal(t, antes, lerBytes(t, path))
	})
	t.Run("prazo total na consulta avulsa", func(t *testing.T) {
		dir := t.TempDir()
		path := writeInitiativeQueue(t, dir,
			QueueItem{TaskID: "feat-77-01", Status: StatusApproved, PR: 40},
			QueueItem{TaskID: "feat-77-02", Status: StatusApproved, PR: 99},
		)
		antes := lerBytes(t, path)
		lenta := &ghFalso{
			lista: `[{"number":40,"headRefName":"feat/77-01-x","mergedAt":"2026-12-01T10:00:00Z","title":"a"}]`,
			views: map[string]string{"99": `{"state":"MERGED","mergedAt":"2026-12-01T10:00:00Z"}`},
		}
		ad := adaptadorGh(t, lenta)
		opts := opcoesTeste(ad)
		opts.PrazoTotal = 50 * time.Millisecond
		lenta.espera = 30 * time.Millisecond
		rel, err := Reconciliar(dir, opts)
		require.NoError(t, err)
		assert.True(t, rel.Pulada)
		assert.Empty(t, rel.Promovidas, "a promoção do PR #40 também é descartada")
		assert.Contains(t, strings.Join(rel.Avisos, "\n"), "reconciliação pulada: prazo total de 50ms estourado")
		assert.Equal(t, antes, lerBytes(t, path))
	})
}

func TestReconciliar_LimiteDeConsultasAvulsas(t *testing.T) {
	dir := t.TempDir()
	var itens []QueueItem
	views := map[string]string{}
	for i := 1; i <= LimiteConsultasPR+2; i++ {
		itens = append(itens, QueueItem{TaskID: fmt.Sprintf("feat-77-%02d", i), Status: StatusApproved, PR: 100 + i})
		views[fmt.Sprint(100+i)] = `{"state":"OPEN"}`
	}
	writeInitiativeQueue(t, dir, itens...)
	g := &ghFalso{lista: `[]`, views: views}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)
	assert.Len(t, g.chamadas(), 1+LimiteConsultasPR)
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "não consultado (limite de 20 consultas)")
}

func TestReconciliar_PRInexistenteSoAvisa(t *testing.T) {
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-01", Status: StatusApproved, PR: 404},
		QueueItem{TaskID: "feat-77-02", Status: StatusApproved, PR: 40},
	)
	g := &ghFalso{lista: `[{"number":40,"headRefName":"feat/77-02-x","mergedAt":"2026-12-01T10:00:00Z","title":"a"}]`}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)
	assert.False(t, rel.Pulada)
	assert.Contains(t, strings.Join(rel.Avisos, "\n"), "feat-77-01: PR #404 não consultado")
	itens := lerItens(t, path)
	assert.Equal(t, StatusApproved, itens["feat-77-01"].Status)
	assert.Equal(t, StatusMerged, itens["feat-77-02"].Status)
}

func TestReconciliar_FilaSemCandidatasNaoChamaGh(t *testing.T) {
	dir := t.TempDir()
	writeInitiativeQueue(t, dir, QueueItem{TaskID: "feat-77-01", Status: StatusMerged, PR: 1})
	g := &ghFalso{}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)
	assert.Empty(t, rel.Promovidas)
	assert.Empty(t, g.chamadas())
}

func TestReconciliar_SemAdaptadorEhErro(t *testing.T) {
	_, err := Reconciliar(t.TempDir(), OpcoesReconciliar{})
	require.Error(t, err)
}

// Negativo: fix-N-02 existe só como spec em fixes/ (fora da fila) e o PR mesclado está em
// fix/N-02-...; a feat-N-02, mesmo nascida de um fix, não muda: o número é do fix.
func TestReconciliar_FixSoEmFixesReservaONumero(t *testing.T) {
	dir := t.TempDir()
	writeSpecFile(t, dir, "sdd/discovery/"+testInitiative+"/fixes/fix-77-02-fila-defasada.md", "# fix-77-02\n")
	writeSpecFile(t, dir, "sdd/archive/discovery/76-velha/fixes/fix-77-09-arquivado.md", "# fix-77-09\n")
	origem := "# feat\n\n**Origem:** `fix-77-01`\n"
	path := writeInitiativeQueue(t, dir,
		QueueItem{TaskID: "feat-77-02", Status: StatusApproved, SpecPath: writeSpecFile(t, dir, "sdd/discovery/"+testInitiative+"/features/feat-77-02-a.md", origem)},
		QueueItem{TaskID: "feat-77-09", Status: StatusApproved, SpecPath: writeSpecFile(t, dir, "sdd/discovery/"+testInitiative+"/features/feat-77-09-b.md", origem)},
		QueueItem{TaskID: "feat-77-05", Status: StatusApproved, SpecPath: writeSpecFile(t, dir, "sdd/discovery/"+testInitiative+"/features/feat-77-05-c.md", "# sem origem\n")},
	)
	antes := lerBytes(t, path)
	g := &ghFalso{lista: `[
		{"number":80,"headRefName":"fix/77-02-fila-defasada","mergedAt":"2026-12-01T10:00:00Z","title":"fix-77-02"},
		{"number":81,"headRefName":"fix/77-09-x","mergedAt":"2026-12-01T10:00:00Z","title":"fix-77-09"},
		{"number":82,"headRefName":"fix/77-05-y","mergedAt":"2026-12-01T10:00:00Z","title":"fix(77-05)"}]`}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)
	assert.Empty(t, rel.Promovidas, "fix em fixes/ ou no arquivo reserva o número; sem **Origem:** de fix não há tipo cruzado")
	assert.Equal(t, antes, lerBytes(t, path))
}

// Negativo: a spec do fix declara a branch em **Branch:** (sem "da spec"); o PR dessa branch não
// casa com a task do fix nem com outra.
func TestReconciliar_BranchDaSpecComCabecalhoBranchEhExcluida(t *testing.T) {
	dir := t.TempDir()
	spec := writeSpecFile(t, dir, "sdd/discovery/"+testInitiative+"/fixes/fix-77-04-up-repete.md",
		"# fix-77-04\n\n**Branch:** `fix/77-04-up-repete` (só a spec)\n")
	path := writeInitiativeQueue(t, dir, QueueItem{TaskID: "fix-77-04", Status: StatusApproved, SpecPath: spec})
	antes := lerBytes(t, path)
	g := &ghFalso{lista: `[{"number":331,"headRefName":"fix/77-04-up-repete","mergedAt":"2026-12-01T10:00:00Z","title":"docs: spec do fix-77-04"}]`}
	rel, err := Reconciliar(dir, opcoesTeste(adaptadorGh(t, g)))
	require.NoError(t, err)
	assert.Empty(t, rel.Promovidas)
	assert.Equal(t, antes, lerBytes(t, path))
	assert.Equal(t, "fix/77-04-up-repete", branchDaSpec("**Branch:** fix/77-04-up-repete (a partir de main)"), "sem crases também vale")
}
