package gate

import (
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
)

const guiaBase = "# Guia de atualização\n\n## Em toda atualização\n\n1. Instale.\n\n## 9.9.8-beta\n\n- passo antigo\n"

func TestP30_ReleaseComSecaoPassa(t *testing.T) {
	dir := repoComBranch(t, map[string]string{guiaRel: guiaBase})
	commitar(t, dir, "release: 9.9.9", map[string]string{guiaRel: guiaBase + "\n## 9.9.9\n\n- rode forge update\n"})
	r := checkComBase(t, dir, "P-30")
	assert.True(t, r.Passed, r.Evidence)
	assert.Contains(t, r.Evidence, "9.9.9")
}

func TestP30_ReleaseComSecaoBetaPassa(t *testing.T) {
	dir := repoComBranch(t, map[string]string{guiaRel: guiaBase})
	commitar(t, dir, "release: 9.9.9-beta (bump, README, LP e npm)", map[string]string{
		guiaRel: guiaBase + "\n## 9.9.9-beta\n\n```bash\nforge queue reconcile\n```\n",
	})
	r := checkComBase(t, dir, "P-30")
	assert.True(t, r.Passed, r.Evidence)
}

func TestP30_ReleaseSemSecaoReprova(t *testing.T) {
	dir := repoComBranch(t, map[string]string{guiaRel: guiaBase})
	commitar(t, dir, "release: 9.9.9-beta (bump)", map[string]string{"sdd/notas.md": "x\n"})
	r := checkComBase(t, dir, "P-30")
	assert.False(t, r.Passed, r.Evidence)
	assert.Contains(t, r.Evidence, "9.9.9")
	assert.Contains(t, r.Remediation, "## 9.9.9-beta")
}

func TestP30_SecaoSemPassoReprova(t *testing.T) {
	dir := repoComBranch(t, map[string]string{guiaRel: guiaBase})
	commitar(t, dir, "release: 9.9.9", map[string]string{
		guiaRel: guiaBase + "\n## 9.9.9\n\nNada a fazer nesta versão, só prosa.\n",
	})
	r := checkComBase(t, dir, "P-30")
	assert.False(t, r.Passed, r.Evidence)
	assert.Contains(t, r.Evidence, "9.9.9")
}

func TestP30_SemCommitDeReleaseNaoExigeSecao(t *testing.T) {
	dir := repoComBranch(t, map[string]string{guiaRel: guiaBase})
	commitar(t, dir, "feat(x): algo novo", map[string]string{"sdd/notas.md": "x\n"})
	r := checkComBase(t, dir, "P-30")
	assert.True(t, r.Passed, r.Evidence)
	assert.Equal(t, "sem commit de release na branch", r.Evidence)
}

func TestP30_GuiaApagadoNoReleaseReprova(t *testing.T) {
	dir := repoComBranch(t, map[string]string{guiaRel: guiaBase})
	testutil.Git(t, dir, "rm", "-q", guiaRel)
	testutil.Git(t, dir, "commit", "-q", "-m", "release: 9.9.9-beta (bump)")
	r := checkComBase(t, dir, "P-30")
	assert.False(t, r.Passed, r.Evidence)
	assert.Contains(t, r.Evidence, "apaga")
}

func TestP30_ProjetoSemGuiaPassa(t *testing.T) {
	dir := repoComBranch(t, nil)
	commitar(t, dir, "release: 9.9.9-beta (bump)", map[string]string{"sdd/notas.md": "x\n"})
	r := checkComBase(t, dir, "P-30")
	assert.True(t, r.Passed, r.Evidence)
	assert.Equal(t, "projeto sem guia de atualização", r.Evidence)
}

func TestP30_BaseInvalidaReprova(t *testing.T) {
	dir := repoComBranch(t, map[string]string{guiaRel: guiaBase})
	r := checkP30Guia(dir, "--output=/tmp/x")
	assert.False(t, r.Passed, r.Evidence)
	assert.Contains(t, r.Evidence, "merge-base")
}
