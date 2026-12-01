package queue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const achadoComPadrao = `{"verificacao":"S-01","regra":"ARQ-01","classificacao":"violacao","severidade":"alta","arquivo":"a.go","linha":3,` +
	`"evidencia":"x","explicacao":"Domínio dentro de cmd. Resto.","correcao":"mover para internal","padrao":"dominio-em-cmd"}`

func parecerComPadrao() []byte {
	return []byte(`{"veredito":"violacao","resumo":"r","achados":[` + achadoComPadrao + `]}`)
}

// TestRevisar_RegistroGravaLicaoNaRepeticao (fix-106-41a): o registro com --head grava a lição
// quando a assinatura já apareceu em outra feature, e o registro seguinte do mesmo HEAD não é
// recusado pela lição na cópia de trabalho nem a duplica.
func TestRevisar_RegistroGravaLicaoNaRepeticao(t *testing.T) {
	dir, _ := repoRegistro(t)
	// a lição da regra já é rastreada: a gravação a deixa modificada na cópia de trabalho
	testutil.WriteFile(t, dir, "sdd/memory/licoes/ARQ-01.md", "# Lições Aprendidas — ARQ-01\n\n- antiga → sem marca\n")
	testutil.Git(t, dir, "add", "sdd/memory/licoes/ARQ-01.md")
	testutil.Git(t, dir, "commit", "-q", "-m", "licao")
	head := headDe(t, dir)
	testutil.WriteFile(t, dir, baseTeste+"/verdicts/fila-entrega-feat-90-00-aaaaaaaaaaaa.json",
		`{"veredito":"violacao","resumo":"r","feature":"feat-90-00","achados":[`+achadoComPadrao+`]}`)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(
		itemJSON("feat-90-01", StatusReviewPending, ""), itemJSON("feat-90-02", StatusReviewPending, "")))

	res, err := Revisar(dir, "feat-90-01", parecerComPadrao(), opcoes(head, ""))
	require.NoError(t, err)
	assert.Equal(t, []string{"lição gravada: sdd/memory/licoes/ARQ-01.md [ARQ-01/dominio-em-cmd]"}, res.Licoes)
	licao, err := os.ReadFile(filepath.Join(dir, "sdd", "memory", "licoes", "ARQ-01.md"))
	require.NoError(t, err)
	assert.Contains(t, string(licao), "- Domínio dentro de cmd → mover para internal (sdd/discovery/90-registro/verdicts/fila-entrega-feat-90-01-"+head[:12]+".json) [ARQ-01/dominio-em-cmd]")

	res, err = Revisar(dir, "feat-90-02", parecerComPadrao(), opcoes(head, ""))
	require.NoError(t, err, "a lição na cópia de trabalho não pode bloquear o próximo registro")
	assert.Empty(t, res.Licoes)
	depois, err := os.ReadFile(filepath.Join(dir, "sdd", "memory", "licoes", "ARQ-01.md"))
	require.NoError(t, err)
	assert.Equal(t, string(licao), string(depois))
	assert.Equal(t, 1, strings.Count(string(depois), "[ARQ-01/dominio-em-cmd]"))
}

// Fora da fila também grava; achado novo (primeira feature) não grava.
func TestRegistrarForaDaFila_GravaLicaoSoNaRepeticao(t *testing.T) {
	dir, head := repoRegistro(t)
	res, err := RegistrarForaDaFila(dir, "fix-90-01", parecerComPadrao(), opcoes(head, "entrega"))
	require.NoError(t, err)
	assert.Empty(t, res.Licoes)
	assert.NoFileExists(t, filepath.Join(dir, "sdd", "memory", "licoes", "ARQ-01.md"))

	res, err = RegistrarForaDaFila(dir, "fix-90-02", parecerComPadrao(), opcoes(head, "entrega"))
	require.NoError(t, err)
	assert.Equal(t, []string{"lição gravada: sdd/memory/licoes/ARQ-01.md [ARQ-01/dominio-em-cmd]"}, res.Licoes)
}
