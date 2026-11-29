package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	constComSubsecoes = "# C\n\n## IDs Canônicos da Constituição (O Quê)\n\n### Código e Testes (`COD` / `TST`)\n- **COD-01:** meu texto.\n\n### Fluxo SDD (`FLX`)\n- **FLX-01:** spec antes.\n\n## Roteamento\ntexto do usuário\n"
	constSemCanonicos = "# C\n\n## Regras\n### Código e Testes\n- **COD-01:** meu texto.\n"
)

// inseridas confere que o novo texto é o original com um único bloco contíguo de linhas novas e
// devolve o que veio antes e o bloco: nenhuma linha existente muda nem some.
func inseridas(t *testing.T, orig, novo string) (antes, bloco string) {
	t.Helper()
	o, n := strings.SplitAfter(orig, "\n"), strings.SplitAfter(novo, "\n")
	require.Greater(t, len(n), len(o))
	i := 0
	for i < len(o) && o[i] == n[i] {
		i++
	}
	fim := i + len(n) - len(o)
	require.Equal(t, strings.Join(o[i:], ""), strings.Join(n[fim:], ""), "o que vinha depois do bloco fica intacto")
	return strings.Join(n[:i], ""), strings.Join(n[i:fim], "")
}

func p23De(t *testing.T, dir string) gate.CheckResult {
	t.Helper()
	results, err := gate.RunChecks(dir, gate.Options{})
	require.NoError(t, err)
	for _, r := range results {
		if r.ID == "P-23" {
			return r
		}
	}
	t.Fatal("P-23 ausente do relatório do portão")
	return gate.CheckResult{}
}

func TestAcrescentaSecaoUX(t *testing.T) {
	// Projeto 5.0 congelado: o update entrega a rule e o acréscimo entrega os IDs que ela cita.
	dir := copiaLegado50(t)
	upgradeDe50(t, dir)
	orig := leConst(t, dir)
	require.NotContains(t, orig, marcadorSecaoUX)
	require.False(t, p23De(t, dir).Passed, "sem a seção, a rule nova cita ID inexistente")

	var w bytes.Buffer
	ok, err := AcrescentaSecaoUX(dir, &w)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Empty(t, w.String())

	novo := leConst(t, dir)
	antes, bloco := inseridas(t, orig, novo)
	assert.Equal(t, 1, strings.Count(novo, marcadorSecaoUX))
	assert.Contains(t, antes, "### Código e Testes")
	assert.NotContains(t, antes, "### Fluxo SDD", "a seção entra no fim de Código e Testes")
	assert.True(t, strings.HasPrefix(novo[len(antes)+len(bloco):], "### Fluxo SDD") || strings.HasPrefix(novo[len(antes)+len(bloco):], "\n### Fluxo SDD"))
	assert.True(t, p23De(t, dir).Passed, p23De(t, dir).Evidence)

	// O texto é o do template embutido, o mesmo que um projeto novo recebe.
	golden, err := os.ReadFile(filepath.Join("testdata", "golden", "sdd", "memory", "constitution.md"))
	require.NoError(t, err)
	assert.Contains(t, string(golden), strings.TrimSpace(bloco))
	assert.Len(t, gate.ConstitutionIDLines(bloco), 4)

	t.Run("sem Código e Testes vai para o fim dos IDs Canônicos, dentro do bloco de governança", func(t *testing.T) {
		orig := "# C\n\n<!-- forge-sdd-governanca:inicio -->\n## IDs Canônicos\n- **ARQ-01:** meu texto.\n<!-- forge-sdd-governanca:fim -->\n\n## Outra\n"
		dir := escreveConst(t, orig)
		ok, err := AcrescentaSecaoUX(dir, &bytes.Buffer{})
		require.NoError(t, err)
		require.True(t, ok)
		antes, bloco := inseridas(t, orig, leConst(t, dir))
		assert.True(t, strings.HasSuffix(antes, "- **ARQ-01:** meu texto.\n"), antes)
		assert.Contains(t, bloco, marcadorSecaoUX)
		assert.Contains(t, leConst(t, dir)[len(antes)+len(bloco):], "<!-- forge-sdd-governanca:fim -->")
	})

	t.Run("Código e Testes fora dos IDs Canônicos não conta", func(t *testing.T) {
		orig := "# C\n\n## Antes\n### Código e Testes\nlivre\n\n## IDs Canônicos\n- **ARQ-01:** meu texto."
		dir := escreveConst(t, orig)
		ok, err := AcrescentaSecaoUX(dir, &bytes.Buffer{})
		require.NoError(t, err)
		require.True(t, ok)
		novo := leConst(t, dir)
		assert.True(t, strings.HasPrefix(novo, orig+"\n\n"+marcadorSecaoUX), novo)
		assert.True(t, strings.HasSuffix(novo, "\n"))
	})

	t.Run("sem Constituição não há o que fazer", func(t *testing.T) {
		dir := t.TempDir()
		var w bytes.Buffer
		ok, err := AcrescentaSecaoUX(dir, &w)
		require.NoError(t, err)
		assert.False(t, ok)
		assert.Empty(t, w.String())
		assert.NoFileExists(t, constPath(dir))
	})

	t.Run("link simbólico para fora do projeto é recusado", func(t *testing.T) {
		fora := t.TempDir()
		testutil.WriteFile(t, fora, "c.md", constComSubsecoes)
		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Dir(constPath(dir)), 0o755))
		require.NoError(t, os.Symlink(filepath.Join(fora, "c.md"), constPath(dir)))
		ok, err := AcrescentaSecaoUX(dir, &bytes.Buffer{})
		require.Error(t, err)
		assert.False(t, ok)
		assert.Equal(t, constComSubsecoes, testutil.ReadFile(t, fora, "c.md"))
	})
}

func TestAcrescentaSecaoUXSegundaExecucaoNaoGrava(t *testing.T) {
	dir := escreveConst(t, constComSubsecoes)
	ok, err := AcrescentaSecaoUX(dir, &bytes.Buffer{})
	require.NoError(t, err)
	require.True(t, ok)
	antes := leConst(t, dir)
	passado := time.Now().Add(-time.Hour).Truncate(time.Second)
	require.NoError(t, os.Chtimes(constPath(dir), passado, passado))

	var w bytes.Buffer
	ok, err = AcrescentaSecaoUX(dir, &w)
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Empty(t, w.String())
	assert.Equal(t, antes, leConst(t, dir))
	fi, err := os.Stat(constPath(dir))
	require.NoError(t, err)
	assert.True(t, fi.ModTime().Equal(passado), "segunda execução não pode regravar")

	// Seção colada à mão, com o título do usuário: o marcador basta para não gravar.
	orig := constComSubsecoes + "\n" + marcadorSecaoUX + " do meu jeito\n"
	dir2 := escreveConst(t, orig)
	ok, err = AcrescentaSecaoUX(dir2, &bytes.Buffer{})
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, orig, leConst(t, dir2))
}

func TestAcrescentaSecaoUXCRLF(t *testing.T) {
	for nome, orig := range map[string]string{
		"no meio do arquivo":     constComSubsecoes,
		"no fim, sem nova linha": "# C\n\n## IDs Canônicos\n- **ARQ-01:** meu texto.",
	} {
		t.Run(nome, func(t *testing.T) {
			crlf := strings.ReplaceAll(orig, "\n", "\r\n")
			dir := escreveConst(t, crlf)
			ok, err := AcrescentaSecaoUX(dir, &bytes.Buffer{})
			require.NoError(t, err)
			require.True(t, ok)
			novo := leConst(t, dir)
			assert.NotContains(t, strings.ReplaceAll(novo, "\r\n", ""), "\n", "nenhuma quebra solta em LF")
			assert.NotContains(t, novo, "\r\r")
			assert.True(t, strings.HasSuffix(novo, "\r\n"))
			assert.Len(t, gate.ConstitutionIDLines(strings.ReplaceAll(novo, "\r\n", "\n")), len(gate.ConstitutionIDLines(orig))+4)

			ok, err = AcrescentaSecaoUX(dir, &bytes.Buffer{})
			require.NoError(t, err)
			assert.False(t, ok)
			assert.Equal(t, novo, leConst(t, dir))
			assert.Equal(t, 1, strings.Count(novo, marcadorSecaoUX))
		})
	}

	t.Run("quebras misturadas: a linha existente mantém a sua", func(t *testing.T) {
		orig := "# C\r\n\r\n## IDs Canônicos\n- **ARQ-01:** meu texto.\n\n## Outra\r\n"
		dir := escreveConst(t, orig)
		ok, err := AcrescentaSecaoUX(dir, &bytes.Buffer{})
		require.NoError(t, err)
		require.True(t, ok)
		_, bloco := inseridas(t, orig, leConst(t, dir))
		assert.NotContains(t, bloco, "\r", "o bloco segue a quebra da linha onde entra")
	})
}

func TestAcrescentaSecaoUXSemIDsCanonicos(t *testing.T) {
	dir := escreveConst(t, constSemCanonicos)
	passado := time.Now().Add(-time.Hour).Truncate(time.Second)
	require.NoError(t, os.Chtimes(constPath(dir), passado, passado))

	var w bytes.Buffer
	ok, err := AcrescentaSecaoUX(dir, &w)
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, constSemCanonicos, leConst(t, dir))
	fi, err := os.Stat(constPath(dir))
	require.NoError(t, err)
	assert.True(t, fi.ModTime().Equal(passado))
	for _, trecho := range []string{"aviso", "## IDs Canônicos", marcadorSecaoUX, "P-23", "abertura de PR pelo forge", "à mão"} {
		assert.Contains(t, w.String(), trecho)
	}

	// O plano do --dry-run usa a mesma decisão: nada a acrescentar, mesmo aviso.
	var plano bytes.Buffer
	seria, err := PlanoSecaoUX(dir, &plano)
	require.NoError(t, err)
	assert.False(t, seria)
	assert.Equal(t, w.String(), plano.String())
}
