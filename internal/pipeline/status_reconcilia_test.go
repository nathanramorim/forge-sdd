package pipeline

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ghDoStatus é um vcs.Runner falso (TST-04): nunca chama o gh real; conta as chamadas, pode
// demorar e pode falhar.
type ghDoStatus struct {
	mu      sync.Mutex
	lista   string
	erro    error
	espera  time.Duration
	chamada int
}

func (g *ghDoStatus) run(_ string, name string, args ...string) (string, error) {
	g.mu.Lock()
	g.chamada++
	g.mu.Unlock()
	if g.espera > 0 {
		time.Sleep(g.espera)
	}
	if g.erro != nil {
		return "", g.erro
	}
	if name != "gh" || len(args) < 2 || args[1] != "list" {
		return "", fmt.Errorf("chamada inesperada: %s %v", name, args)
	}
	return g.lista, nil
}

func (g *ghDoStatus) chamadas() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.chamada
}

func (g *ghDoStatus) adaptador(t *testing.T) vcs.Adaptador {
	t.Helper()
	ad, err := vcs.Novo("github", g.run)
	require.NoError(t, err)
	return ad
}

const (
	iniDoStatus      = "77-auth"
	mescladoDoStatus = `[{"number":40,"headRefName":"feat/77-01-login","mergedAt":"2026-12-01T10:00:00Z","title":"feat(77-01): login"}]`
)

var agoraDoStatus = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// projetoDoStatus cria uma iniciativa com uma task aprovada sem PR registrado e devolve o
// caminho da fila. Nada lê a fila real do repositório.
func projetoDoStatus(t *testing.T, status string) (dir, fila string) {
	t.Helper()
	dir = t.TempDir()
	iniciativaClassificada(t, dir, iniDoStatus, "# Status\n",
		`{"spec_status":"reviewed","items":[{"task_id":"77-01","title":"login","status":"`+status+`","spec_path":"features/feat-77-01-login.md"}]}`, nil)
	testutil.WriteFile(t, filepath.Join(dir, "sdd", "discovery", iniDoStatus), "features/feat-77-01-login.md", "# feat-77-01\n")
	return dir, filepath.Join(dir, "sdd", "discovery", iniDoStatus, "queue.json")
}

func opcoesDoStatus(ad vcs.Adaptador, naRaiz bool, agora time.Time) OpcoesStatusReconcilia {
	return OpcoesStatusReconcilia{Adaptador: ad, NaRaiz: naRaiz, Agora: func() time.Time { return agora }}
}

func lerFila(t *testing.T, fila string) []byte {
	t.Helper()
	data, err := os.ReadFile(fila)
	require.NoError(t, err)
	return data
}

func TestStatusReconciliaAntesDeMostrar(t *testing.T) {
	dir, fila := projetoDoStatus(t, queue.StatusApproved)
	g := &ghDoStatus{lista: mescladoDoStatus}

	avisos, err := ReconciliarParaStatus(dir, opcoesDoStatus(g.adaptador(t), true, agoraDoStatus))
	require.NoError(t, err)
	assert.Contains(t, strings.Join(avisos, "\n"), "1 task(s) entregue(s) gravada(s) como merged")
	assert.Contains(t, string(lerFila(t, fila)), `"merged"`)

	curto, err := FormatShortStatusAll(dir, false)
	require.NoError(t, err)
	assert.Contains(t, curto, "1 iniciativa(s) entregue(s), rode /archive", "o status já mostra a iniciativa entregue")
	assert.NotContains(t, curto, "77-01")
}

// Negativo (TST-03): o adaptador bloqueia além do prazo de 4 s; o status volta em até 5 s, sem
// erro, com a fila byte a byte igual e o aviso.
func TestStatusSemRedeNaoGravaNemTrava(t *testing.T) {
	dir, fila := projetoDoStatus(t, queue.StatusApproved)
	antes := lerFila(t, fila)
	g := &ghDoStatus{lista: mescladoDoStatus, espera: 8 * time.Second}

	inicio := time.Now()
	avisos, err := ReconciliarParaStatus(dir, OpcoesStatusReconcilia{Adaptador: g.adaptador(t), NaRaiz: true})
	duracao := time.Since(inicio)

	require.NoError(t, err)
	assert.Less(t, duracao, 5*time.Second, "o status não pode travar além do prazo")
	assert.Equal(t, antes, lerFila(t, fila))
	require.NotEmpty(t, avisos)
	assert.Contains(t, avisos[0], "GitHub não consultado (prazo total de 4s estourado); lista pode estar defasada")
	c, ok := queue.LerCache(dir)
	require.True(t, ok)
	assert.True(t, c.Pulada, "a consulta pulada vale por 2 min")
}

// Negativo: sem gh, a fila fica intacta e o aviso diz o motivo.
func TestStatusSemGhNaoGrava(t *testing.T) {
	dir, fila := projetoDoStatus(t, queue.StatusApproved)
	antes := lerFila(t, fila)
	g := &ghDoStatus{erro: fmt.Errorf("gh pr list: %w", exec.ErrNotFound)}

	avisos, err := ReconciliarParaStatus(dir, opcoesDoStatus(g.adaptador(t), true, agoraDoStatus))
	require.NoError(t, err)
	assert.Equal(t, antes, lerFila(t, fila))
	assert.Equal(t, []string{"GitHub não consultado (gh ausente); lista pode estar defasada"}, avisos)

	// Dentro dos 2 min do pulo não consulta de novo, mas segue avisando.
	avisos, err = ReconciliarParaStatus(dir, opcoesDoStatus(g.adaptador(t), true, agoraDoStatus.Add(time.Minute)))
	require.NoError(t, err)
	assert.Equal(t, 1, g.chamadas())
	assert.Contains(t, avisos[0], "GitHub não consultado (consulta recente falhou")
	assert.Equal(t, antes, lerFila(t, fila))
}

// Negativo: VCS nenhum ou Constituição ilegível também degradam sem gravar.
func TestStatusVCSNenhumOuIlegivelNaoGrava(t *testing.T) {
	dir, fila := projetoDoStatus(t, queue.StatusApproved)
	antes := lerFila(t, fila)
	nenhum, err := vcs.Novo("nenhum", nil)
	require.NoError(t, err)
	avisos, err := ReconciliarParaStatus(dir, opcoesDoStatus(nenhum, true, agoraDoStatus))
	require.NoError(t, err)
	assert.Contains(t, avisos[0], "GitHub não consultado (VCS nenhum")

	dir2, fila2 := projetoDoStatus(t, queue.StatusApproved)
	avisos, err = ReconciliarParaStatus(dir2, opcoesDoStatus(nil, true, agoraDoStatus))
	require.NoError(t, err)
	assert.Equal(t, []string{"GitHub não consultado (VCS da Constituição ilegível); lista pode estar defasada"}, avisos)
	assert.Equal(t, antes, lerFila(t, fila))
	assert.Equal(t, antes, lerFila(t, fila2))
}

// Negativo: fora da raiz principal nada é gravado; o aviso manda rodar na raiz e se repete (o
// cache não guarda a simulação).
func TestStatusEmWorktreeNaoGrava(t *testing.T) {
	dir, fila := projetoDoStatus(t, queue.StatusApproved)
	antes := lerFila(t, fila)
	g := &ghDoStatus{lista: mescladoDoStatus}

	for i := 0; i < 2; i++ {
		avisos, err := ReconciliarParaStatus(dir, opcoesDoStatus(g.adaptador(t), false, agoraDoStatus))
		require.NoError(t, err)
		assert.Contains(t, avisos, "1 task(s) entregue(s) não gravadas; rode forge status na raiz principal")
		assert.Equal(t, antes, lerFila(t, fila))
	}
	assert.Equal(t, 2, g.chamadas())
	_, ok := queue.LerCache(dir)
	assert.False(t, ok)
}

// Negativo: a iniciativa entregue continua em sdd/discovery; o status só sugere /archive.
func TestStatusNuncaArquiva(t *testing.T) {
	dir, _ := projetoDoStatus(t, queue.StatusApproved)
	g := &ghDoStatus{lista: mescladoDoStatus}
	_, err := ReconciliarParaStatus(dir, opcoesDoStatus(g.adaptador(t), true, agoraDoStatus))
	require.NoError(t, err)

	assert.DirExists(t, filepath.Join(dir, "sdd", "discovery", iniDoStatus))
	assert.NoDirExists(t, filepath.Join(dir, "sdd", "archive"))
	curto, err := FormatShortStatusAll(dir, false)
	require.NoError(t, err)
	assert.Contains(t, curto, "rode /archive")
	assert.DirExists(t, filepath.Join(dir, "sdd", "discovery", iniDoStatus))
}

// TestStatusCacheNaoChamaGh: com a mesma digital, a segunda chamada não consulta; mudar o status
// de uma task ou passar o tempo invalida o cache.
func TestStatusCacheNaoChamaGh(t *testing.T) {
	dir, fila := projetoDoStatus(t, queue.StatusQueued)
	g := &ghDoStatus{lista: "[]"}
	ad := g.adaptador(t)

	_, err := ReconciliarParaStatus(dir, opcoesDoStatus(ad, true, agoraDoStatus))
	require.NoError(t, err)
	_, err = ReconciliarParaStatus(dir, opcoesDoStatus(ad, true, agoraDoStatus.Add(time.Minute)))
	require.NoError(t, err)
	assert.Equal(t, 1, g.chamadas(), "cache válido: sem consulta")

	conteudo := strings.Replace(string(lerFila(t, fila)), `"queued"`, `"review_pending"`, 1)
	require.NoError(t, os.WriteFile(fila, []byte(conteudo), 0o644))
	_, err = ReconciliarParaStatus(dir, opcoesDoStatus(ad, true, agoraDoStatus.Add(2*time.Minute)))
	require.NoError(t, err)
	assert.Equal(t, 2, g.chamadas(), "fila mudada: consulta de novo")

	_, err = ReconciliarParaStatus(dir, opcoesDoStatus(ad, true, agoraDoStatus.Add(13*time.Minute)))
	require.NoError(t, err)
	assert.Equal(t, 3, g.chamadas(), "cache expirado: consulta de novo")
}

// Depois de gravar as promoções, o cache guarda a digital nova: o próximo status não consulta.
func TestStatusCacheAposGravarNaoReconsulta(t *testing.T) {
	dir, _ := projetoDoStatus(t, queue.StatusApproved)
	iniciativaClassificada(t, dir, "78-outra", "# Status\n",
		`{"items":[{"task_id":"78-01","title":"x","status":"queued","spec_path":"features/feat-78-01-x.md"}]}`, nil)
	g := &ghDoStatus{lista: mescladoDoStatus}
	_, err := ReconciliarParaStatus(dir, opcoesDoStatus(g.adaptador(t), true, agoraDoStatus))
	require.NoError(t, err)
	_, err = ReconciliarParaStatus(dir, opcoesDoStatus(g.adaptador(t), true, agoraDoStatus.Add(time.Minute)))
	require.NoError(t, err)
	assert.Equal(t, 1, g.chamadas())
}

// Borda: sem candidatas, nenhuma chamada ao gh e nenhum aviso.
func TestStatusSemCandidatasNaoChamaGh(t *testing.T) {
	dir, _ := projetoDoStatus(t, queue.StatusMerged)
	g := &ghDoStatus{erro: errors.New("não devia consultar")}
	avisos, err := ReconciliarParaStatus(dir, opcoesDoStatus(g.adaptador(t), true, agoraDoStatus))
	require.NoError(t, err)
	assert.Empty(t, avisos)
	assert.Zero(t, g.chamadas())
}

// Negativo (SEG-01): sequência ANSI e caracteres de controle vindos do gh não chegam ao aviso.
func TestStatusAvisoSaneado(t *testing.T) {
	dir, _ := projetoDoStatus(t, queue.StatusApproved)
	g := &ghDoStatus{erro: errors.New("\x1b[31mboom\x07 ‮falso")}
	avisos, err := ReconciliarParaStatus(dir, opcoesDoStatus(g.adaptador(t), true, agoraDoStatus))
	require.NoError(t, err)
	require.Len(t, avisos, 1)
	assert.NotContains(t, avisos[0], "\x1b")
	assert.NotContains(t, avisos[0], "\x07")
	assert.NotContains(t, avisos[0], "‮")
	assert.Contains(t, avisos[0], "GitHub não consultado (gh falhou: boom")
}

// Borda: os avisos do reconciliador são limitados; o resto vira uma linha.
func TestStatusAvisosLimitados(t *testing.T) {
	rel := queue.Relatorio{Avisos: []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7"}}
	avisos := avisosDoStatus(rel, true)
	require.Len(t, avisos, maxAvisosDoStatus+1)
	assert.Equal(t, "mais 2 aviso(s) da reconciliação; rode forge queue reconcile --dry-run para ver", avisos[maxAvisosDoStatus])
}

func TestEhRaizPrincipal(t *testing.T) {
	raiz := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(raiz, ".git"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(raiz, "sub"), 0o755))
	assert.True(t, EhRaizPrincipal(raiz))
	assert.True(t, EhRaizPrincipal(filepath.Join(raiz, "sub")))

	wt := t.TempDir()
	testutil.WriteFile(t, wt, ".git", "gitdir: /outro/.git/worktrees/x\n")
	assert.False(t, EhRaizPrincipal(wt), "worktree: .git é arquivo")
}
