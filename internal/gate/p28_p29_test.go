package gate

import (
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const historyBase = "# Histórico\n\n## Entregas\n\n### Versão 5.3.3 — Anterior (Beta)\n\n- item\n"

// repoComBranch cria um repositório com o diretório do gate commitado na main e a branch
// "trabalho" aberta; devolve o diretório.
func repoComBranch(t *testing.T, arquivos map[string]string) string {
	t.Helper()
	dir := setupGateDir(t)
	for rel, c := range arquivos {
		testutil.WriteFile(t, dir, rel, c)
	}
	testutil.InitRepo(t, dir, "main")
	testutil.Git(t, dir, "add", "-A")
	testutil.Git(t, dir, "commit", "-q", "-m", "base")
	testutil.Git(t, dir, "checkout", "-q", "-b", "trabalho")
	return dir
}

func commitar(t *testing.T, dir, msg string, arquivos map[string]string) {
	t.Helper()
	for rel, c := range arquivos {
		testutil.WriteFile(t, dir, rel, c)
	}
	testutil.Git(t, dir, "add", "-A")
	testutil.Git(t, dir, "commit", "-q", "-m", msg)
}

func checkComBase(t *testing.T, dir, id string) CheckResult {
	t.Helper()
	results, err := RunChecks(dir, Options{Base: "main"})
	require.NoError(t, err)
	r, ok := findCheck(results, id)
	require.True(t, ok, "%s deve rodar com --base", id)
	return r
}

func TestP28_VersaoEmFeatureReprova(t *testing.T) {
	cases := map[string]string{
		"versão sem release": "### Versão 5.3.4 — Nova (Beta)",
		"formato livre":      "### Novidade da semana",
		"sem título":         "### Em preparação para a 5.3.4:",
	}
	for name, heading := range cases {
		t.Run(name, func(t *testing.T) {
			dir := repoComBranch(t, map[string]string{historyRel: historyBase})
			novo := strings.Replace(historyBase, "## Entregas\n", "## Entregas\n\n"+heading+"\n\n- item novo\n", 1)
			commitar(t, dir, "feat(1): algo", map[string]string{historyRel: novo})
			r := checkComBase(t, dir, "P-28")
			assert.False(t, r.Passed, r.Evidence)
			assert.Contains(t, r.Evidence, "fora da regra")
		})
	}
}

func TestP28_EmPreparacaoPassa(t *testing.T) {
	dir := repoComBranch(t, map[string]string{historyRel: historyBase})
	novo := strings.Replace(historyBase, "## Entregas\n", "## Entregas\n\n### Em preparação para a 5.3.4-beta: checagens no gate\n\n- item\n\n### Em preparação para a 5.3.4: outra\n", 1)
	commitar(t, dir, "feat(1): algo", map[string]string{historyRel: novo})
	r := checkComBase(t, dir, "P-28")
	assert.True(t, r.Passed, r.Evidence)
	assert.Contains(t, r.Evidence, "2 entrada(s)")
}

func TestP28_CommitDeReleaseComVersaoPassa(t *testing.T) {
	dir := repoComBranch(t, map[string]string{historyRel: historyBase})
	novo := strings.Replace(historyBase, "## Entregas\n", "## Entregas\n\n### Versão 5.3.4 — Checagens no Gate (Beta)\n\n- item\n", 1)
	commitar(t, dir, "release: 5.3.4-beta (bump, README, LP e npm)", map[string]string{historyRel: novo})
	r := checkComBase(t, dir, "P-28")
	assert.True(t, r.Passed, r.Evidence)

	// Negativo: o release de outra versão não libera a "### Versão" desta.
	outro := repoComBranch(t, map[string]string{historyRel: historyBase})
	commitar(t, outro, "release: 5.3.5-beta", map[string]string{historyRel: novo})
	assert.False(t, checkComBase(t, outro, "P-28").Passed)
}

func TestP28_BranchSemHistoryPassa(t *testing.T) {
	dir := repoComBranch(t, map[string]string{historyRel: historyBase})
	commitar(t, dir, "feat(1): outro arquivo", map[string]string{"a.txt": "x\n"})
	r := checkComBase(t, dir, "P-28")
	assert.True(t, r.Passed, r.Evidence)
	assert.Contains(t, r.Evidence, "não acrescenta")
}

func TestP28_BaseInvalidaReprova(t *testing.T) {
	dir := repoComBranch(t, nil)
	for _, base := range []string{"--output=/tmp/x", "nao-existe"} {
		results, err := RunChecks(dir, Options{Base: base})
		require.NoError(t, err)
		r, ok := findCheck(results, "P-28")
		require.True(t, ok)
		assert.False(t, r.Passed, "base %q: %s", base, r.Evidence)
	}
}

func TestP28_SemBaseNaoRoda(t *testing.T) {
	dir := repoComBranch(t, map[string]string{historyRel: historyBase})
	commitar(t, dir, "feat(1): algo", map[string]string{historyRel: historyBase + "\n### Versão 9.9.9\n"})
	results, err := RunChecks(dir, Options{})
	require.NoError(t, err)
	for _, id := range []string{"P-28", "P-29"} {
		_, ok := findCheck(results, id)
		assert.False(t, ok, "%s não pode aparecer sem --base", id)
	}
}

func TestP29_InstrucaoTocadaAcimaReprova(t *testing.T) {
	dir := repoComBranch(t, map[string]string{"CLAUDE.md": "curto\n"})
	commitar(t, dir, "feat(1): instrução", map[string]string{"CLAUDE.md": strings.Repeat("a", MaxInstructionBytes+1)})
	r := checkComBase(t, dir, "P-29")
	assert.False(t, r.Passed, r.Evidence)
	assert.Contains(t, r.Evidence, "CLAUDE.md")

	// No limite exato, passa.
	ok := repoComBranch(t, map[string]string{"AGENTS.md": "curto\n"})
	commitar(t, ok, "feat(1): instrução", map[string]string{"AGENTS.md": strings.Repeat("a", MaxInstructionBytes)})
	assert.True(t, checkComBase(t, ok, "P-29").Passed)
}

func TestP29_InstrucaoNaoTocadaSoAvisa(t *testing.T) {
	dir := repoComBranch(t, map[string]string{"CLAUDE.md": strings.Repeat("a", MaxInstructionBytes+1)})
	commitar(t, dir, "feat(1): outro arquivo", map[string]string{"a.txt": "x\n"})
	results, err := RunChecks(dir, Options{Base: "main"})
	require.NoError(t, err)
	p29, ok := findCheck(results, "P-29")
	require.True(t, ok)
	assert.True(t, p29.Passed, p29.Evidence)
	p24, ok := findCheck(results, "P-24")
	require.True(t, ok)
	assert.True(t, p24.Passed)
	assert.Contains(t, p24.Evidence, "aviso")
}
