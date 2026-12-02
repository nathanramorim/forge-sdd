package main

import (
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// `queue enqueue` recusa spec e fix sem a Aprovação da spec na principal (ADR-0035 D-8); a feature do
// split dentro do aprovado entra direto.
func TestQueueEnqueueSoComAprovacaoNaPrincipal(t *testing.T) {
	const feature = "sdd/discovery/77-auth-oauth/features/feat-77-01-auth.md"
	const fix = "sdd/discovery/77-auth-oauth/fixes/fix-77-01-corrige.md"
	const statusRel = "sdd/discovery/77-auth-oauth/status.md"
	const linha = "# Status\n\nAprovação da spec: aprovada (vale com o merge deste PR pelo dono)\n"

	dir := dispatchProject(t) // a principal já traz a aprovação da iniciativa
	testutil.WriteFile(t, dir, fix, dispatchTask)

	// Fix sem a linha dele na principal: recusado, mesmo com a iniciativa aprovada.
	_, err := runRoot(t, "queue", "enqueue", "--dir", dir, "--task", fix)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "branch principal")

	// Linha só na árvore de trabalho do fix: continua recusado.
	testutil.WriteFile(t, dir, fix, "Aprovação da spec: aprovada\n\n"+dispatchTask)
	_, err = runRoot(t, "queue", "enqueue", "--dir", dir, "--task", fix)
	require.Error(t, err)

	// Feature do split dentro do aprovado entra direto.
	_, err = runRoot(t, "queue", "enqueue", "--dir", dir, "--task", feature)
	require.NoError(t, err)

	// Iniciativa sem a aprovação na principal (a linha só no disco): a feature é recusada.
	testutil.ComitaNaPrincipal(t, dir, statusRel, "# Status\n\nAprovação da spec: pendente\n", true)
	testutil.WriteFile(t, dir, statusRel, linha)
	testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/features/feat-77-02-outra.md", dispatchTask)
	_, err = runRoot(t, "queue", "enqueue", "--dir", dir, "--task", "sdd/discovery/77-auth-oauth/features/feat-77-02-outra.md")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "branch principal")

	// O dono mescla o fix: agora entra.
	testutil.ComitaNaPrincipal(t, dir, fix, linha+dispatchTask, true)
	_, err = runRoot(t, "queue", "enqueue", "--dir", dir, "--task", fix)
	require.NoError(t, err)
}
