package scaffold

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRevisarDocumentaAceiteHumano(t *testing.T) {
	const rel = ".agents/skills/sdd-governanca/references/revisar.md"
	var textos []string
	for _, p := range []string{filepath.Join("templates", rel+".tmpl"), filepath.Join("..", "..", rel), filepath.Join("testdata", "golden", rel)} {
		b, err := os.ReadFile(p)
		require.NoError(t, err)
		s := string(b)
		for _, trecho := range []string{
			"Aceite humano não se registra como parecer",
			"forge queue review <task-id> --head <sha> --verdict-file <arquivo>",
			"forge queue review <alvo> --fora-da-fila --ponto spec|entrega --head <sha> --verdict-file <arquivo>",
			"Quem registra é o Reviewer, com o commit que revisou",
			"fora da sessão do agente",
			"não grava `conforme` em nome do dono",
		} {
			assert.Contains(t, s, trecho, p)
		}
		textos = append(textos, s)
	}
	assert.Equal(t, textos[0], textos[1], "a cópia do repositório acompanha o template")
	assert.Equal(t, textos[0], textos[2])
}
