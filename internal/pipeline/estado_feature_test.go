package pipeline

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const initEstado = "79-clareza"

func iniciativaComStatus(t *testing.T, status string) string {
	t.Helper()
	dir := t.TempDir()
	testutil.WriteFile(t, dir, "sdd/discovery/"+initEstado+"/features/feat-79-01-a.md", "# a\n")
	if status != "" {
		testutil.WriteFile(t, dir, "sdd/discovery/"+initEstado+"/status.md", status)
	}
	return dir
}

// A Aprovação da spec só vale lida da principal (ADR-0035 D-8): a árvore de trabalho e a
// queue.json antiga não liberam mais nada.
func TestGoalSpecApprovedPeloStatusDaPrincipal(t *testing.T) {
	status := "sdd/discovery/" + initEstado + "/status.md"
	naPrincipal := func(conteudo string) string {
		dir := iniciativaComStatus(t, "")
		testutil.ComitaNaPrincipal(t, dir, status, conteudo, true)
		return dir
	}

	assert.True(t, goalSpecApproved(naPrincipal("# Status\n\nGate 1: aprovado em 2026-11-20\n"), initEstado), "marcador na principal")
	assert.True(t, goalSpecApproved(naPrincipal("# Status\n\n**Gate 1:** aprovado\n"), initEstado))
	assert.True(t, goalSpecApproved(naPrincipal("# Status\n\nAprovação da spec: aprovada (vale com o merge deste PR pelo dono)\n"), initEstado), "texto novo")
	assert.False(t, goalSpecApproved(naPrincipal("# Status\n\nGate 1 pendente\n"), initEstado), "sem marcador")
	assert.False(t, goalSpecApproved(naPrincipal("# Status\n\nainda falta o Gate 1: aprovado pelo dono\n"), initEstado), "o marcador vale só como linha própria")
	assert.False(t, goalSpecApproved(naPrincipal("# Status\n"), "../fora"), "id inválido")

	// queue.json antiga não aprova.
	legada := naPrincipal("# Status\n")
	testutil.WriteFile(t, legada, "sdd/discovery/"+initEstado+"/queue.json", `{"items":[]}`)
	assert.False(t, goalSpecApproved(legada, initEstado), "a queue.json deixou de aprovar")

	// Sem repositório não há principal para ler.
	assert.False(t, goalSpecApproved(iniciativaComStatus(t, "Aprovação da spec: aprovada\n"), initEstado), "só na árvore de trabalho")

	// status.md que é link simbólico na principal não é lido (SEG-02).
	lnk := iniciativaComStatus(t, "")
	alvo := filepath.Join(lnk, "alvo.md")
	require.NoError(t, os.WriteFile(alvo, []byte("Aprovação da spec: aprovada\n"), 0o644))
	require.NoError(t, os.Symlink(alvo, filepath.Join(lnk, "sdd", "discovery", initEstado, "status.md")))
	testutil.Git(t, lnk, "init", "-q", "-b", "main")
	testutil.Git(t, lnk, "add", "-f", "--", status)
	testutil.Git(t, lnk, "commit", "-q", "-m", "link")
	bare := t.TempDir()
	testutil.Git(t, bare, "init", "-q", "--bare", "-b", "main")
	testutil.Git(t, lnk, "remote", "add", "origin", bare)
	testutil.Git(t, lnk, "push", "-q", "origin", "main")
	assert.False(t, goalSpecApproved(lnk, initEstado))
}

func iniciativaComEstado(t *testing.T, status string) string {
	t.Helper()
	dir := t.TempDir()
	base := "sdd/discovery/" + initEstado
	testutil.WriteFile(t, dir, base+"/status.md", "# Status\n")
	testutil.WriteFile(t, dir, base+"/queue.json", `{"items":[{"task_id":"79-01","status":"queued"}]}`)
	require.NoError(t, queue.WriteFeatureState(dir, initEstado, queue.FeatureState{TaskID: "79-01", Status: status}))
	return dir
}

// archive roda da principal e enxerga o estado por feature, não o status do plano.
func TestArchiveRodaDaPrincipal(t *testing.T) {
	at := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)

	dir := iniciativaComEstado(t, queue.StatusApproved)
	assert.Equal(t, []string{initEstado}, ListArchiveCandidates(dir), "estado approved libera, mesmo com o plano queued")
	res, err := AutoArchiveInitiative(dir, initEstado, at, onBranch("main"))
	require.NoError(t, err)
	require.True(t, res.Archived, res.Reason)
	assert.NoDirExists(t, filepath.Join(dir, "sdd", "discovery", initEstado))

	pend := iniciativaComEstado(t, queue.StatusReviewPending)
	assert.Empty(t, ListArchiveCandidates(pend))
	res, err = AutoArchiveInitiative(pend, initEstado, at, onBranch("main"))
	require.NoError(t, err)
	assert.False(t, res.Archived)
	assert.Contains(t, res.Reason, "ainda pendente")

	outra := iniciativaComEstado(t, queue.StatusApproved)
	res, err = AutoArchiveInitiative(outra, initEstado, at, onBranch("chore/qualquer"))
	require.NoError(t, err)
	assert.False(t, res.Archived)
	assert.Contains(t, res.Reason, "principal")

	legada := archiveFixture(t, queue.StatusApproved)
	res, err = AutoArchiveInitiative(legada, "79-clareza", at, onBranch("feat/79-clareza"))
	require.NoError(t, err)
	assert.True(t, res.Archived, "a branch da iniciativa segue valendo (compatibilidade)")
}

// O archive decide pelo que está na árvore da principal; a fila de uma branch da iniciativa que
// ficou para trás (com task pendente) não é lida.
func TestBuilderNaoLeAFilaDaBranchDaIniciativa(t *testing.T) {
	dir := t.TempDir()
	testutil.InitRepo(t, dir, "main")
	base := "sdd/discovery/" + initEstado
	testutil.WriteFile(t, dir, base+"/status.md", "# Status\n")
	testutil.WriteFile(t, dir, base+"/queue.json", `{"items":[{"task_id":"79-01","status":"approved"}]}`)
	testutil.Git(t, dir, "add", "-A")
	testutil.Git(t, dir, "commit", "-q", "-m", "plano")
	testutil.Git(t, dir, "checkout", "-q", "-b", "feat/79-clareza")
	testutil.WriteFile(t, dir, base+"/queue.json", `{"items":[{"task_id":"79-01","status":"review_pending"}]}`)
	testutil.Git(t, dir, "commit", "-q", "-am", "fila velha da branch")
	testutil.Git(t, dir, "checkout", "-q", "main")

	res, err := AutoArchiveInitiative(dir, initEstado, time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC), nil)
	require.NoError(t, err)
	require.True(t, res.Archived, res.Reason)
}
