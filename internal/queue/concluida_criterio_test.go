package queue_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/doctor"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestConcluidaCriterioUnico: queue.Concluida, pipeline.IsConcluded, o archive (pendingReason, via
// ListArchiveCandidates) e o doctor concordam em todos os status da tabela (DUP-01).
func TestConcluidaCriterioUnico(t *testing.T) {
	tabela := map[string]bool{
		"approved": true, "merged": true, "completed": true, "done": true,
		"queued": false, "building": false, "review_pending": false, "changes_requested": false,
		"blocked": false, "running": false, "": false,
	}
	for status, conclui := range tabela {
		t.Run("status="+status, func(t *testing.T) {
			assert.Equal(t, conclui, queue.Concluida(status), "queue.Concluida")
			assert.Equal(t, conclui, pipeline.IsConcluded(map[string]int{status: 1}), "pipeline.IsConcluded")

			dir := t.TempDir()
			ini := filepath.Join(dir, "sdd", "discovery", "77-criterio")
			require.NoError(t, os.MkdirAll(ini, 0o755))
			fila := `{"items":[{"task_id":"77-01","status":"` + status + `"}]}`
			require.NoError(t, os.WriteFile(filepath.Join(ini, "queue.json"), []byte(fila), 0o644))

			candidatas := pipeline.ListArchiveCandidates(dir)
			assert.Equal(t, conclui, len(candidatas) == 1, "archive (pendingReason): %v", candidatas)

			var achada *doctor.Checagem
			for _, c := range doctor.Diagnose(dir, doctor.Deps{}).Checagens {
				if c.ID == "iniciativa-entregue-nao-arquivada" {
					c := c
					achada = &c
				}
			}
			require.NotNil(t, achada, "o doctor deve trazer a checagem")
			assert.Equal(t, conclui, achada.Status == doctor.StatusAviso, "doctor: %+v", achada)
		})
	}
}
