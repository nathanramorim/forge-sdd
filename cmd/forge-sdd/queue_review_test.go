package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const pareceConforme = `{"veredito":"conforme","resumo":"ok","achados":[]}`

// runReview roda `queue review` com as flags zeradas: o rootCmd é global.
func runReview(t *testing.T, args ...string) (string, error) {
	t.Helper()
	zerar := func() {
		queueReviewCmd.Flags().VisitAll(func(f *pflag.Flag) {
			_ = f.Value.Set(f.DefValue)
			f.Changed = false
		})
	}
	zerar()
	t.Cleanup(zerar)
	return runRoot(t, append([]string{"queue", "review"}, args...)...)
}

func projetoDeReview(t *testing.T) (dir, head string) {
	t.Helper()
	t.Setenv("FORGE_INICIATIVA", "")
	layout.SetOverride("")
	t.Cleanup(func() { layout.SetOverride("") })
	dir = t.TempDir()
	testutil.InitRepo(t, dir, "feat/90-registro")
	testutil.WriteFile(t, dir, "sdd/discovery/90-registro/queue.json",
		`{"spec_status":"reviewed","items":[{"task_id":"90-01-\u001b[2Jnome","title":"t","status":"review_pending","spec_path":"x.md"}]}`)
	return dir, strings.TrimSpace(testutil.Git(t, dir, "rev-parse", "HEAD"))
}

func verdicts(t *testing.T, dir string) []string {
	t.Helper()
	achados, err := filepath.Glob(filepath.Join(dir, "sdd/discovery/90-registro/verdicts/*.json"))
	require.NoError(t, err)
	return achados
}

func TestQueueReviewForaDaFilaExigePontoEHead(t *testing.T) {
	dir, head := projetoDeReview(t)
	base := []string{"alvo", "--dir", dir, "--fora-da-fila", "--verdict-json", pareceConforme}
	for nome, c := range map[string]struct {
		args   []string
		contem string
	}{
		"sem ponto":   {[]string{"--head", head}, "--ponto"},
		"sem head":    {[]string{"--ponto", "spec"}, "--head"},
		"head vazio":  {[]string{"--ponto", "spec", "--head", ""}, "--head"},
		"sem parecer": {nil, "--"},
	} {
		_, err := runReview(t, append(append([]string{}, base...), c.args...)...)
		require.ErrorContains(t, err, c.contem, nome)
	}
	// --head vazio nunca cai no fluxo sem --head, e --ponto sozinho não é ignorado.
	for _, args := range [][]string{{"--head", ""}, {"--ponto", "spec"}} {
		_, err := runReview(t, append([]string{"90-01", "--dir", dir, "--verdict-json", pareceConforme, "--no-pr"}, args...)...)
		require.ErrorContains(t, err, "--head", "%v", args)
	}
	assert.Empty(t, verdicts(t, dir))
	assert.Contains(t, testutil.ReadFile(t, dir, "sdd/discovery/90-registro/queue.json"), "review_pending")

	// modo vem do forge.json; caminho, SHA e veredito saem na tela.
	file := filepath.Join(t.TempDir(), "v.json")
	require.NoError(t, os.WriteFile(file, []byte(pareceConforme), 0o644))
	out, err := runReview(t, "alvo", "--dir", dir, "--fora-da-fila", "--ponto", "spec", "--head", head, "--verdict-file", file)
	require.NoError(t, err)
	gravados := verdicts(t, dir)
	require.Len(t, gravados, 1)
	for _, trecho := range []string{filepath.Base(gravados[0]), head, "conforme"} {
		assert.Contains(t, out, trecho)
	}
	assert.NotContains(t, out, "aviso")
	assert.Contains(t, testutil.ReadFile(t, dir, "sdd/discovery/90-registro/verdicts/"+filepath.Base(gravados[0])), `"modo": "normal"`)

	// Na fila, com --head: mostra o arquivo e o SHA.
	out, err = runReview(t, "90-01", "--dir", dir, "--head", head, "--verdict-json", pareceConforme, "--no-pr")
	require.NoError(t, err)
	assert.Contains(t, out, "status=approved")
	assert.Contains(t, out, "fila-entrega-90-01")
	assert.Contains(t, out, head)
	assert.NotContains(t, out, "aviso")
}

func TestQueueReviewForaDaFilaOrientaAsDuasSaidas(t *testing.T) {
	dir, _ := projetoDeReview(t)
	_, err := runReview(t, "feat-90-spec", "--dir", dir, "--verdict-json", pareceConforme)
	require.Error(t, err)
	for _, trecho := range []string{"não encontrada na fila", "--fora-da-fila", "--ponto spec|entrega", "--head", "forge queue enqueue"} {
		assert.Contains(t, err.Error(), trecho)
	}
}

func TestQueueReviewSaidaSaneada(t *testing.T) {
	dir, head := projetoDeReview(t)
	semControle := func(s string) {
		t.Helper()
		for _, r := range strings.ReplaceAll(s, "\n", "") {
			assert.False(t, r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || r == 0x202e, "controle %U em %q", r, s)
		}
	}
	out, err := runReview(t, "90-01", "--dir", dir, "--verdict-json", pareceConforme, "--no-pr")
	require.NoError(t, err)
	assert.Contains(t, out, "90-01-")
	semControle(out)

	for _, args := range [][]string{
		{"x\x1b[31m\nfalso", "--dir", dir, "--verdict-json", pareceConforme},
		{"x\x1b[31m", "--dir", dir, "--fora-da-fila", "--ponto", "spec", "--head", head, "--verdict-json", pareceConforme},
		{"alvo", "--dir", dir, "--fora-da-fila", "--ponto", "p\u202e\x1b", "--head", head, "--verdict-json", pareceConforme},
		{"alvo", "--dir", dir, "--fora-da-fila", "--ponto", "spec", "--head", "a\x1b]0;x\a", "--verdict-json", pareceConforme},
		{"alvo", "--dir", dir, "--verdict-file", "/nao/\x1b[2J"},
	} {
		_, err := runReview(t, args...)
		require.Error(t, err)
		semControle(err.Error())
		assert.NotContains(t, err.Error(), "\n")
	}
}

func TestQueueReviewSemHeadAvisa(t *testing.T) {
	dir, _ := projetoDeReview(t)
	out, err := runReview(t, "90-01", "--dir", dir, "--no-pr", "--verdict-json",
		`{"veredito":"conforme","resumo":"ok","achados":[],"head_sha":"1111111"}`)
	require.NoError(t, err)
	assert.Contains(t, out, "aviso: sem --head, a barreira de PR não vê este registro")
	assert.Contains(t, out, "head_sha do JSON foi descartado")
	assert.Empty(t, verdicts(t, dir))

	// Negativo registrado, mas retirada incompleta: o registro é mostrado e o comando falha.
	testutil.WriteFile(t, dir, "sdd/discovery/91-outra/verdicts/ruim.json", "{")
	out, err = runReview(t, "90-01", "--dir", dir, "--verdict-json", `{"veredito":"duvida","resumo":"d","achados":[]}`)
	require.ErrorContains(t, err, "guard ainda pode aceitar")
	assert.Contains(t, out, "veredito=duvida")
	assert.NotContains(t, out, "a barreira de PR não vê")
}
