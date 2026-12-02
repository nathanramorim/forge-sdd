package pipeline

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/queue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEsteiraCompletaIdenticaSemModulo garante que a esteira (fila e pipeline) não conhece módulo
// externo: nenhum dos dois pacotes importa internal/modulo (ARQ-02, o ponto de emissão é injetado
// no cmd) e percorrer a fila inteira não toca a pasta de configuração do usuário (RN-1).
func TestEsteiraCompletaIdenticaSemModulo(t *testing.T) {
	for _, pacote := range []string{".", "../queue"} {
		arquivos, err := filepath.Glob(filepath.Join(pacote, "*.go"))
		require.NoError(t, err)
		require.NotEmpty(t, arquivos)
		for _, a := range arquivos {
			if strings.HasSuffix(a, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), a, nil, parser.ImportsOnly)
			require.NoError(t, err)
			for _, imp := range f.Imports {
				assert.NotContains(t, imp.Path.Value, "internal/modulo", "%s importa o módulo", a)
			}
		}
	}

	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(casa, "xdg"))
	t.Setenv("APPDATA", filepath.Join(casa, "appdata"))
	dir := t.TempDir()
	iniciativaClassificada(t, dir, "104-pipeline", "# Status\n", `{"spec_status":"reviewed","items":[{"task_id":"104-20a","title":"t","status":"queued","spec_path":"x.md"}]}`, nil)
	t.Setenv("FORGE_INICIATIVA", "104-pipeline")

	item, err := queue.Next(dir)
	require.NoError(t, err)
	assert.Equal(t, queue.StatusBuilding, item.Status)
	require.NoError(t, queue.Complete(dir, "104-20a"))
	_, _, err = queue.MarcarMesclada(dir, "104-pipeline", []string{"104-20a"}, 350, time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	classe, _ := ClassificarIniciativa(dir, "104-pipeline")
	assert.Equal(t, ClasseConcluida, classe)

	restos, err := os.ReadDir(casa)
	require.NoError(t, err)
	assert.Empty(t, restos, "nada foi criado na pasta do usuário")
}
