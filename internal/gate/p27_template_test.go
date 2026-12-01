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

const p27Template = `## Spec / Tarefa

- **Feature / Task:** ` + "`sdd/features/feat-XX-...`" + `

## O que muda

- [Resumo objetivo das alterações]

## Checklist

- [ ] **Spec antes do código**

<!--
constitution-exception:
  regra: ARQ-04
-->
`

const p27Conforme = `## Spec / Tarefa

- **Feature / Task:** ` + "`sdd/discovery/106/features/feat-106-41c.md`" + `

## O que muda

- P-27, P-28 e P-29 no gate.

## Seção extra

- texto livre

## Checklist

- [x] **Spec antes do código**
`

func p27(t *testing.T, dir, body string) CheckResult {
	t.Helper()
	results, err := RunChecks(dir, Options{PRBodyText: body})
	require.NoError(t, err)
	r, ok := findCheck(results, "P-27")
	require.True(t, ok, "P-27 deve rodar quando há corpo de PR")
	return r
}

func TestP27_CorpoForaDoTemplateAvisa(t *testing.T) {
	dir := setupGateDir(t)
	testutil.WriteFile(t, dir, prTemplateRel, p27Template)

	cases := map[string]struct{ body, want string }{
		"seção ausente":   {strings.Replace(p27Conforme, "## O que muda\n", "", 1), "seção ausente: O que muda"},
		"fora de ordem":   {"## O que muda\n\nx\n\n## Spec / Tarefa\n\ny\n\n## Checklist\n\nz\n", "fora da ordem"},
		"linha-modelo":    {strings.Replace(p27Conforme, "- P-27, P-28 e P-29 no gate.", "- [Resumo objetivo das alterações]", 1), "linha(s)-modelo"},
		"feat-XX intacto": {strings.Replace(p27Conforme, "`sdd/discovery/106/features/feat-106-41c.md`", "`sdd/features/feat-XX-...`", 1), "linha(s)-modelo"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			r := p27(t, dir, c.body)
			assert.True(t, r.Passed, "P-27 só avisa nesta versão")
			assert.True(t, strings.HasPrefix(r.Evidence, "aviso: "), r.Evidence)
			assert.Contains(t, r.Evidence, c.want)
		})
	}
}

func TestP27_CorpoConformePassa(t *testing.T) {
	dir := setupGateDir(t)
	testutil.WriteFile(t, dir, prTemplateRel, p27Template)
	r := p27(t, dir, p27Conforme)
	assert.True(t, r.Passed)
	assert.NotContains(t, r.Evidence, "aviso", "seções extras e comentário HTML removido não geram aviso")
}

func TestP27_SemTemplatePassa(t *testing.T) {
	dir := setupGateDir(t)
	r := p27(t, dir, "qualquer corpo")
	assert.True(t, r.Passed)
	assert.Contains(t, r.Evidence, "sem template")
}

func TestP27_ForaDoTemplateNaoBloqueia(t *testing.T) {
	dir := setupGateDir(t)
	testutil.WriteFile(t, dir, prTemplateRel, p27Template)
	body := filepath.Join(dir, "pr-body.md")
	require.NoError(t, os.WriteFile(body, []byte("corpo sem nenhuma seção\n"), 0o644))

	results, err := RunChecks(dir, Options{PRBodyPath: body})
	require.NoError(t, err)
	r, ok := findCheck(results, "P-27")
	require.True(t, ok)
	assert.Contains(t, r.Evidence, "aviso: ")
	assert.False(t, HasFailures(results), "com só o P-27 divergente, o modo bloqueio não pode reprovar: %+v", results)
}

func TestP27_SemCorpoNaoRoda(t *testing.T) {
	dir := setupGateDir(t)
	testutil.WriteFile(t, dir, prTemplateRel, p27Template)
	results, err := RunChecks(dir, Options{})
	require.NoError(t, err)
	_, ok := findCheck(results, "P-27")
	assert.False(t, ok, "sem --pr-body o P-27 não roda")
}
