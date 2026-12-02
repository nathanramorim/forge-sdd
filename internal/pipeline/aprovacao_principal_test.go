package pipeline

import (
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// marcadorSoNaBranch grava a linha aprovada numa branch que não é a principal, como um agente faria.
func marcadorSoNaBranch(t *testing.T, dir string) {
	t.Helper()
	testutil.Git(t, dir, "checkout", "-q", "-b", "feat/77-contorna")
	testutil.WriteFile(t, dir, statusDoProjeto, aprovadaNaPrincipal)
	testutil.Git(t, dir, "add", "-f", "--", statusDoProjeto)
	testutil.Git(t, dir, "commit", "-q", "-m", "linha na branch")
}

func projetoAvancado(t *testing.T) string {
	t.Helper()
	dir := advancedProject(t, true)
	return dir
}

func comVCSNenhum(t *testing.T, dir string) {
	t.Helper()
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", "\n| VCS / Work Item System | nenhum |\n")
}

// A Aprovação da spec só vale lida da principal: a linha na árvore de trabalho, numa branch, na
// queue.json ou no parecer não libera o Builder, em lote também (TST-03).
func TestAprovacaoSoValeLidaDaPrincipal(t *testing.T) {
	t.Run("na principal libera", func(t *testing.T) {
		dir := project(t, nil)
		res, err := Dispatch(dir, "auth-oauth", DispatchOptions{Now: now})
		require.NoError(t, err)
		require.False(t, res.Blocked(), "%v", res.Pending)
		assert.Len(t, builderPending(t, dir), 1)
	})

	t.Run("linha só na árvore de trabalho não libera", func(t *testing.T) {
		dir := project(t, nil)
		semAprovacaoNaPrincipal(t, dir)
		testutil.WriteFile(t, dir, statusDoProjeto, aprovadaNaPrincipal)
		res, err := Dispatch(dir, "auth-oauth", DispatchOptions{Now: now})
		require.NoError(t, err)
		assert.True(t, res.Blocked())
		assert.Contains(t, res.Pending[0], "branch principal")
		assert.Empty(t, builderPending(t, dir))
		assert.False(t, goalSpecApproved(dir, "77-auth-oauth"))
	})

	t.Run("linha só numa branch que não é a principal não libera", func(t *testing.T) {
		dir := project(t, nil)
		semAprovacaoNaPrincipal(t, dir)
		marcadorSoNaBranch(t, dir)
		res, err := Dispatch(dir, "auth-oauth", DispatchOptions{Now: now})
		require.NoError(t, err)
		assert.True(t, res.Blocked())
		assert.Empty(t, builderPending(t, dir))
		assert.False(t, goalSpecApproved(dir, "77-auth-oauth"))
	})

	t.Run("queue.json antiga não aprova", func(t *testing.T) {
		dir := project(t, nil)
		semAprovacaoNaPrincipal(t, dir)
		writeQueue(t, dir)
		res, err := Dispatch(dir, "auth-oauth", DispatchOptions{Now: now})
		require.NoError(t, err)
		assert.True(t, res.Blocked())
		assert.False(t, goalSpecApproved(dir, "77-auth-oauth"))
	})

	t.Run("autonomy alta com a linha só na branch não libera", func(t *testing.T) {
		dir := projetoAvancado(t)
		marcadorSoNaBranch(t, dir)
		res, err := Dispatch(dir, "auth-oauth", DispatchOptions{Now: now})
		require.NoError(t, err)
		require.False(t, res.Blocked(), "%v", res.Pending)
		assert.Empty(t, builderPending(t, dir), "no avançado a linha na branch também não libera o build")
		assert.Len(t, reviewerPending(t, dir), 1, "só a Conferência 1")
	})

	t.Run("em lote cada iniciativa vale pela própria principal", func(t *testing.T) {
		dir := project(t, nil)
		const outra = "78-outra"
		testutil.WriteFile(t, dir, "sdd/discovery/"+outra+"/status.md", aprovadaNaPrincipal) // só na árvore
		assert.True(t, gate.AprovacaoNaPrincipal(dir, "77-auth-oauth"))
		assert.False(t, gate.AprovacaoNaPrincipal(dir, outra), "a irmã aprovada só no disco não herda a aprovação")
		testutil.ComitaNaPrincipal(t, dir, "sdd/discovery/"+outra+"/status.md", aprovadaNaPrincipal, true)
		assert.True(t, gate.AprovacaoNaPrincipal(dir, outra))
	})

	t.Run("VCS nenhum lê a principal local", func(t *testing.T) {
		// Principal local aprovada, sem origin: o merge do dono é local.
		sem := t.TempDir()
		comVCSNenhum(t, sem)
		testutil.ComitaNaPrincipal(t, sem, "sdd/discovery/77-auth-oauth/status.md", aprovadaNaPrincipal, false)
		assert.True(t, gate.AprovacaoNaPrincipal(sem, "77-auth-oauth"))

		// A linha só numa branch local não vale: a principal local é a única fonte.
		outraBranch := t.TempDir()
		comVCSNenhum(t, outraBranch)
		testutil.ComitaNaPrincipal(t, outraBranch, "sdd/discovery/77-auth-oauth/status.md", pendenteNaPrincipal, false)
		marcadorSoNaBranch(t, outraBranch)
		assert.False(t, gate.AprovacaoNaPrincipal(outraBranch, "77-auth-oauth"))
	})

	t.Run("com github a principal local aprovada não basta sem origin", func(t *testing.T) {
		dir := t.TempDir()
		testutil.ComitaNaPrincipal(t, dir, "sdd/discovery/77-auth-oauth/status.md", aprovadaNaPrincipal, false)
		assert.False(t, gate.AprovacaoNaPrincipal(dir, "77-auth-oauth"), "VCS github lê origin/main, que não existe")
	})
}

// A fila recusa spec ou fix sem a Aprovação da spec na principal; a feature do split dentro do
// aprovado entra direto.
func TestFilaRecusaSpecOuFixSemMergeDoDono(t *testing.T) {
	const feature = "sdd/discovery/77-auth-oauth/features/feat-77-01-autenticacao.md"
	const fix = "sdd/discovery/77-auth-oauth/fixes/fix-77-01-corrige-login.md"

	dir := project(t, func(dir string) {
		testutil.WriteFile(t, dir, fix, fixSpec)
	})
	ok, motivo := gate.AprovacaoDaSpecNaPrincipal(dir, feature)
	assert.True(t, ok, "feature do split dentro do aprovado entra direto: %s", motivo)

	ok, motivo = gate.AprovacaoDaSpecNaPrincipal(dir, fix)
	assert.False(t, ok, "fix sem a linha dele na principal não entra")
	assert.Contains(t, motivo, "fix")
	res, err := Dispatch(dir, "auth-oauth", DispatchOptions{Now: now, Fix: "fix-77-01"})
	require.NoError(t, err)
	assert.True(t, res.Blocked(), "o dispatch do fix também recusa")
	assert.Empty(t, builderPending(t, dir))

	// A linha só na árvore de trabalho do fix, ou só numa branch, não vale.
	testutil.WriteFile(t, dir, fix, fixAprovado)
	ok, _ = gate.AprovacaoDaSpecNaPrincipal(dir, fix)
	assert.False(t, ok, "linha só na árvore de trabalho")
	testutil.Git(t, dir, "checkout", "-q", "-b", "fix/77-01-corrige-login")
	testutil.Git(t, dir, "add", "-f", "--", fix)
	testutil.Git(t, dir, "commit", "-q", "-m", "fix na branch")
	ok, _ = gate.AprovacaoDaSpecNaPrincipal(dir, fix)
	assert.False(t, ok, "linha só na branch do fix")
	testutil.Git(t, dir, "checkout", "-q", "main")

	// O dono mescla o PR do fix: agora entra.
	testutil.ComitaNaPrincipal(t, dir, fix, fixAprovado, true)
	ok, motivo = gate.AprovacaoDaSpecNaPrincipal(dir, fix)
	assert.True(t, ok, motivo)

	// Spec de iniciativa sem a linha na principal: recusada.
	semAprovacaoNaPrincipal(t, dir)
	ok, motivo = gate.AprovacaoDaSpecNaPrincipal(dir, feature)
	assert.False(t, ok)
	assert.Contains(t, motivo, "branch principal")
}

// No avançado, com a spec já mesclada, o despacho enfileira o build direto.
func TestAvancadoEnfileiraComSpecNaPrincipal(t *testing.T) {
	dir := advancedProject(t, true)
	aprovaNaPrincipal(t, dir)
	res, err := Dispatch(dir, "auth-oauth", DispatchOptions{Now: now})
	require.NoError(t, err)
	require.False(t, res.Blocked(), "%v", res.Pending)
	jobs := builderPending(t, dir)
	require.Len(t, jobs, 1)
	assert.Equal(t, bus.TypeFeatureBuild, jobs[0].Job.Type)
	assert.Empty(t, reviewerPending(t, dir), "spec já aprovada pelo dono não precisa de nova Conferência 1 para liberar")
}

// No avançado o parecer conforme, a queue.json e a linha numa branch não liberam o build sem a spec
// mesclada (TST-03).
func TestAvancadoNaoLiberaFilaSemSpecMesclada(t *testing.T) {
	dir := advancedProject(t, true)
	writeQueue(t, dir)
	marcadorSoNaBranch(t, dir)
	testutil.Git(t, dir, "checkout", "-q", "main")

	job := claimSpec(t, dir, now)
	deps, _ := notifyDeps(nil)
	res, err := ApplySpecVerdict(dir, job.ID, "forge-reviewer", conforme(), deps, now)
	require.NoError(t, err)
	assert.Equal(t, ActionApproved, res.Action)
	assert.Nil(t, res.BuildJob)
	assert.Empty(t, builderPending(t, dir), "parecer conforme não enfileira build sem a spec na principal")

	// Reenviar o job aplicado não libera nada.
	again, err := ApplySpecVerdict(dir, job.ID, "forge-reviewer", conforme(), deps, now.Add(time.Minute))
	require.NoError(t, err)
	assert.True(t, again.AlreadyApplied)
	assert.Equal(t, ActionApproved, again.Action)
	assert.Empty(t, builderPending(t, dir))

	// O motor do /toca-ai também espera o merge.
	goal, err := EnqueueGoalSteps(dir, "77-auth-oauth", GoalOptions{Now: now})
	require.NoError(t, err)
	assert.Empty(t, goal.Created)
	assert.Empty(t, builderPending(t, dir))

	// Depois do merge do dono a fila abre.
	aprovaNaPrincipal(t, dir)
	_, err = Dispatch(dir, "auth-oauth", DispatchOptions{Now: now.Add(2 * time.Minute)})
	require.NoError(t, err)
	assert.Len(t, builderPending(t, dir), 1)
}
