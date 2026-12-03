package scaffold

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// As instruções não mandam o agente mesclar: só o dono mescla, ou o Líder com a liberação do dono por
// PR (feat-126-06). A regra vale para os arquivos do repositório e para os templates que o forge instala.
func TestInstrucoesDeMesclaDizemSoOdono(t *testing.T) {
	arquivos := map[string]bool{ // arquivo -> deve citar a liberação
		"../../.agents/skills/sdd-build/references/implementar.md":              true,
		"../../.agents/rules/sdd-modos-de-projeto.md":                           true,
		"../../.agents/skills/sdd-operacao/references/upgrade-sdd.md":           true,
		"templates/.agents/skills/sdd-build/references/implementar.md.tmpl":     true,
		"templates/.agents/skills/sdd-operacao/references/upgrade-sdd.md.tmpl":  true,
		"testdata/golden/.agents/skills/sdd-build/references/implementar.md":    true,
		"testdata/golden/.agents/skills/sdd-operacao/references/upgrade-sdd.md": true,
	}
	antigos := []string{
		"`gh pr create --draft`, `gh pr ready`, `gh pr merge` pelo adaptador",
		"Depois do merge (`gh pr merge` ou o aviso",
		"bloqueia `gh pr ready` e `gh pr merge` sem parecer",
	}
	for rel, citaLiberacao := range arquivos {
		b, err := os.ReadFile(filepath.FromSlash(rel))
		require.NoError(t, err, rel)
		texto := string(b)
		for _, antigo := range antigos {
			assert.NotContains(t, texto, antigo, "%s ainda manda ou admite mesclar sem o dono", rel)
		}
		if citaLiberacao {
			assert.Contains(t, texto, "liberar-merge", "%s precisa dizer que só o dono libera a mescla", rel)
		}
	}
}
