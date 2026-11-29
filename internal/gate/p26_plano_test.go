package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// iniciativaP26 grava os arquivos de uma iniciativa em sdd/discovery.
func iniciativaP26(t *testing.T, dir, id string, arquivos map[string]string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery", id), 0o755))
	for nome, conteudo := range arquivos {
		testutil.WriteFile(t, dir, "sdd/discovery/"+id+"/"+nome, conteudo)
	}
}

func p26(t *testing.T, dir, spec string) CheckResult {
	t.Helper()
	results, err := RunChecks(dir, Options{SpecPath: spec})
	require.NoError(t, err)
	r, ok := findCheck(results, "P-26")
	require.True(t, ok, "a P-26 aparece em todo relatório")
	assert.Equal(t, "FLX-01", r.Rule)
	return r
}

func TestP26SpecSemPlano(t *testing.T) {
	dir := setupGateDir(t)
	iniciativaP26(t, dir, "124-nova", map[string]string{"discovery.md": "# d\n", "criteria.md": "# c\n"})
	const rel = "sdd/discovery/124-nova/criteria.md"

	for _, spec := range []string{
		rel,
		"./" + rel,
		"sdd/discovery/124-nova/../124-nova/criteria.md",
		filepath.Join(dir, filepath.FromSlash(rel)),
		"sdd/discovery/124-nova/features/ainda-nao-existe.md",
	} {
		r := p26(t, dir, spec)
		assert.False(t, r.Passed, spec)
		assert.Contains(t, r.Evidence, "124-nova", spec)
		assert.Contains(t, r.Remediation, "plan.md", spec)
		assert.Contains(t, r.Remediation, "/discovery", spec)
	}

	// --dir relativo com spec absoluta também casa.
	anterior, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { require.NoError(t, os.Chdir(anterior)) })
	assert.False(t, p26(t, ".", filepath.Join(dir, filepath.FromSlash(rel))).Passed)
	assert.False(t, p26(t, "", rel).Passed)

	// Sem --spec e sem aprovação, a mesma iniciativa não reprova.
	assert.True(t, p26(t, dir, "").Passed)

	// plan.md que é pasta não é arquivo regular: vale como ausente.
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery", "124-nova", "plan.md"), 0o755))
	assert.False(t, p26(t, dir, rel).Passed)
}

func TestP26AprovadaSemPlano(t *testing.T) {
	for rotulo, marcador := range map[string]string{
		"nome novo": "Aprovação da spec: aprovada em 29/11/2026",
		"masculino": "**Aprovação da spec:** aprovado",
		"legado":    "**Gate 1:** aprovado (29/11/2026)",
	} {
		t.Run(rotulo, func(t *testing.T) {
			dir := setupGateDir(t)
			iniciativaP26(t, dir, "124-nova", map[string]string{
				"discovery.md": "# d\n", "status.md": "# Status\n\n" + marcador + "\n"})
			r := p26(t, dir, "")
			assert.False(t, r.Passed)
			assert.Contains(t, r.Evidence, "124-nova")
			assert.Contains(t, r.Remediation, "plan.md")
		})
	}

	// A lista sai em ordem e sem repetição, mesmo quando os dois casos pegam a mesma iniciativa.
	dir := setupGateDir(t)
	for _, id := range []string{"130-b", "124-a", "129-c"} {
		iniciativaP26(t, dir, id, map[string]string{"discovery.md": "# d\n", "status.md": "Gate 1: aprovado\n"})
	}
	// Reprova por qualquer iniciativa aprovada, não só pela da spec avaliada.
	iniciativaP26(t, dir, "131-ok", map[string]string{"discovery.md": "# d\n", "plan.md": "# p\n", "criteria.md": "# c\n"})
	r := p26(t, dir, "sdd/discovery/131-ok/criteria.md")
	assert.False(t, r.Passed)
	assert.Contains(t, r.Evidence, "124-a, 129-c, 130-b")

	r = p26(t, dir, "sdd/discovery/129-c/discovery.md")
	assert.Equal(t, 1, strings.Count(r.Evidence, "129-c"), r.Evidence)
}

func TestP26ConformeComPlano(t *testing.T) {
	dir := setupGateDir(t)
	iniciativaP26(t, dir, "124-nova", map[string]string{
		"discovery.md": "# d\n", "criteria.md": "# c\n", "plan.md": "# p\n",
		"status.md": "Aprovação da spec: aprovada\n"})

	r := p26(t, dir, "sdd/discovery/124-nova/criteria.md")
	assert.True(t, r.Passed, r.Evidence)
	assert.Empty(t, r.Remediation)

	// Sem sdd/discovery a verificação passa.
	assert.True(t, p26(t, setupGateDir(t), "").Passed)
}

func TestP26SemAprovacaoNaoReprova(t *testing.T) {
	for nome, status := range map[string]string{
		"sem marcador":            "# Status\n",
		"pendente":                "Aprovação da spec: pendente\n",
		"ajustar":                 "Gate 1: ajustar\n",
		"escrita recusada":        "Gate 1: aprovado;\n",
		"prosa":                   "falta o Gate 1: aprovado\n",
		"primeira linha pendente": "Aprovação da spec: pendente\nGate 1: aprovado\n",
		"primeira linha ajustar":  "Gate 1: ajustar\nAprovação da spec: aprovada\n",
		"sem status.md":           "",
	} {
		t.Run(nome, func(t *testing.T) {
			dir := setupGateDir(t)
			arquivos := map[string]string{"discovery.md": "# d\n"}
			if status != "" {
				arquivos["status.md"] = status
			}
			iniciativaP26(t, dir, "124-nova", arquivos)
			r := p26(t, dir, "")
			assert.True(t, r.Passed, r.Evidence)
		})
	}
}

func TestP26SemDiscoveryNaoReprova(t *testing.T) {
	dir := setupGateDir(t)
	// Formato enxuto do /nova-feature: status.md e features/, com marcador aprovado.
	iniciativaP26(t, dir, "116-enxuta", map[string]string{"status.md": "Aprovação da spec: aprovada\n"})
	testutil.WriteFile(t, dir, "sdd/discovery/116-enxuta/features/feat-116-01-a.md", "# a\n")
	r := p26(t, dir, "sdd/discovery/116-enxuta/features/feat-116-01-a.md")
	assert.True(t, r.Passed, r.Evidence)

	// Pasta com nome recusado pelo layout e sdd/archive ficam de fora.
	aprovada := map[string]string{"discovery.md": "# d\n", "status.md": "Gate 1: aprovado\n"}
	iniciativaP26(t, dir, "Rascunho", aprovada)
	for nome, conteudo := range aprovada {
		testutil.WriteFile(t, dir, "sdd/archive/90-antiga/"+nome, conteudo)
	}
	r = p26(t, dir, "sdd/discovery/Rascunho/discovery.md")
	assert.True(t, r.Passed, r.Evidence)
	r = p26(t, dir, "sdd/archive/90-antiga/discovery.md")
	assert.True(t, r.Passed, r.Evidence)
}

func TestP26IgnoraSpecForaDeDiscovery(t *testing.T) {
	dir := setupGateDir(t)
	iniciativaP26(t, dir, "124-nova", map[string]string{"discovery.md": "# d\n"})
	testutil.WriteFile(t, dir, "sdd/features/feat-01-a.md", "# a\n")
	testutil.WriteFile(t, dir, "sdd/discovery/solta.md", "# s\n")

	for _, spec := range []string{
		"sdd/features/feat-01-a.md",
		"sdd/discovery/solta.md",
		"sdd/discovery/124-nova",
		"sdd/discovery/124-nova/../solta.md",
		"sdd/discovery/124-nova-outra/criteria.md",
		filepath.Join(t.TempDir(), "sdd", "discovery", "124-nova", "criteria.md"),
	} {
		r := p26(t, dir, spec)
		assert.True(t, r.Passed, "%s: %s", spec, r.Evidence)
	}
}

func TestP26RecusaLinkSimbolico(t *testing.T) {
	fora := t.TempDir()
	testutil.WriteFile(t, fora, "alvo.md", "Gate 1: aprovado\n")
	link := func(dir, id, nome string) {
		t.Helper()
		require.NoError(t, os.Symlink(filepath.Join(fora, "alvo.md"),
			filepath.Join(dir, "sdd", "discovery", id, nome)))
	}

	// plan.md por link vale como ausente.
	dir := setupGateDir(t)
	iniciativaP26(t, dir, "124-nova", map[string]string{"discovery.md": "# d\n", "status.md": "Gate 1: aprovado\n"})
	link(dir, "124-nova", "plan.md")
	r := p26(t, dir, "")
	assert.False(t, r.Passed)
	assert.Contains(t, r.Evidence, "124-nova")

	// discovery.md por link deixa a iniciativa fora da verificação.
	dir = setupGateDir(t)
	iniciativaP26(t, dir, "124-nova", map[string]string{"status.md": "Gate 1: aprovado\n"})
	link(dir, "124-nova", "discovery.md")
	r = p26(t, dir, "sdd/discovery/124-nova/status.md")
	assert.True(t, r.Passed, r.Evidence)

	// status.md por link vale como não aprovada.
	dir = setupGateDir(t)
	iniciativaP26(t, dir, "124-nova", map[string]string{"discovery.md": "# d\n"})
	link(dir, "124-nova", "status.md")
	r = p26(t, dir, "")
	assert.True(t, r.Passed, r.Evidence)
}
