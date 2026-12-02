package monitor

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/layout"
)

// CursorTranscricao guarda, por arquivo de transcrição, o uuid do último registro já contado,
// para que dois `session record` seguidos não somem a mesma mensagem.
type CursorTranscricao struct {
	Arquivos           map[string]string `json:"arquivos"`
	SubagentesAvisados map[string]bool   `json:"subagentes_avisados,omitempty"`
}

// CaminhoCursor devolve .forge/runtime/transcricao-cursor.json.
func CaminhoCursor(dir string) string {
	return filepath.Join(layout.ForgeRuntime(dir), "transcricao-cursor.json")
}

// LerCursor lê o cursor; arquivo ausente ou corrompido vira cursor vazio (conta tudo, sem bloquear).
func LerCursor(dir string) CursorTranscricao {
	c := CursorTranscricao{}
	if data, err := os.ReadFile(CaminhoCursor(dir)); err == nil {
		if json.Unmarshal(data, &c) != nil {
			c = CursorTranscricao{}
		}
	}
	if c.Arquivos == nil {
		c.Arquivos = map[string]string{}
	}
	if c.SubagentesAvisados == nil {
		c.SubagentesAvisados = map[string]bool{}
	}
	return c
}

// GravarCursor grava o cursor de forma atômica.
func GravarCursor(dir string, c CursorTranscricao) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return atomico.GravarArquivo(CaminhoCursor(dir), append(data, '\n'), 0o644)
}
