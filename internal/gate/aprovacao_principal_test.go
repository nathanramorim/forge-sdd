package gate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// O marcador dos status.md que já estão na main (iniciativas em curso e antigas) continua aceito
// pelo leitor da principal: sem isso o `forge status` e o portão quebrariam para elas.
func TestAprovacaoNaPrincipalAceitaOsMarcadoresReaisDoRepositorio(t *testing.T) {
	raiz, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)
	iniciativas := []string{
		"126-sessoes-sob-demanda-e-orquestrador",
		"109-modulos-externos",
		"110-estimativa-de-tokens",
		"120-fatiamento-vertical-e-strangler",
		"106-pr-draft-revisao-e-ci",
		"113-criacao-automatica-issue-concepcao",
	}
	visto := 0
	for _, ini := range iniciativas {
		rel := "sdd/discovery/" + ini + "/status.md"
		dados, err := os.ReadFile(filepath.Join(raiz, rel))
		if err != nil {
			continue // iniciativa já arquivada
		}
		visto++
		dir := t.TempDir()
		testutil.ComitaNaPrincipal(t, dir, rel, string(dados), true)
		assert.True(t, AprovacaoNaPrincipal(dir, ini), "o marcador real de %s precisa continuar aprovando", ini)
	}
	assert.Positive(t, visto, "nenhuma iniciativa real encontrada para conferir")
}

func TestAprovacaoNaPrincipalRecusaOQueNaoEMarcadorRegular(t *testing.T) {
	const rel = "sdd/discovery/77-x/status.md"
	dir := t.TempDir()
	testutil.ComitaNaPrincipal(t, dir, rel, "# Status\n\nAprovação da spec: pendente\n", true)
	assert.False(t, AprovacaoNaPrincipal(dir, "77-x"))
	assert.False(t, AprovacaoNaPrincipal(dir, "../77-x"), "id inválido")
	assert.False(t, AprovacaoNaPrincipal(t.TempDir(), "77-x"), "sem repositório")

	// Fix: o caminho precisa estar dentro do projeto e ser .md.
	assert.False(t, AprovacaoDoFixNaPrincipal(dir, "../fora.md"))
	assert.False(t, AprovacaoDoFixNaPrincipal(dir, "/etc/passwd"))
	assert.False(t, AprovacaoDoFixNaPrincipal(dir, "sdd/discovery/77-x/status.txt"))
}
