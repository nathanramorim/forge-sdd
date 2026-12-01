package queue

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
)

// matchesTask casa o ID de uma task do job com o da fila ignorando o prefixo "feat-" (o job grava
// "88-01"; a fila, "feat-88-01-<nome>"): id exato ou prefixo "<id>-". Nunca casa "88-1" com "88-10".
func matchesTask(itemID, id string) bool {
	itemID, id = NormalizeTaskID(itemID), NormalizeTaskID(id)
	if id == "" {
		return false
	}
	return itemID == id || strings.HasPrefix(itemID, id+"-")
}

// CountMatches devolve quantas tasks da fila da iniciativa casam com algum dos IDs, em qualquer
// status. Zero com IDs informados indica IDs que não pertencem à fila (aviso, não erro).
func CountMatches(dir, initiative string, taskIDs []string) (int, error) {
	matched := 0
	// Só lê: não depende da trava.
	_, err := aplicarEmTasks(dir, initiative, taskIDs, func(*QueueItem) bool {
		matched++
		return false
	})
	return matched, err
}

// SetTaskStatuses atualiza o status das tasks informadas na fila de uma iniciativa específica,
// sem depender da branch atual (a iniciativa ativa vem da branch, e o Reviewer ou o Builder podem
// estar em outra). Tasks já concluídas (approved ou merged) nunca regridem (ADR-0012). Fila ausente ou tasks desconhecidas não são
// erro: devolve quantas tasks mudaram de status.
func SetTaskStatuses(dir, initiative string, taskIDs []string, to string) (int, error) {
	return mutateTasks(dir, initiative, taskIDs, func(it *QueueItem) bool {
		if it.Status == to || Concluida(it.Status) {
			return false
		}
		it.Status = to
		return true
	})
}

// BlockTasks marca as tasks como blocked com o motivo (feat 88-06). Tasks concluídas não
// regridem. Tasks dependentes ficam paradas porque a dependência não chega a approved; as
// independentes continuam elegíveis. Devolve quantas tasks mudaram.
func BlockTasks(dir, initiative string, taskIDs []string, reason string) (int, error) {
	return mutateTasks(dir, initiative, taskIDs, func(it *QueueItem) bool {
		if Concluida(it.Status) || (it.Status == StatusBlocked && it.BlockedReason == reason) {
			return false
		}
		it.Status = StatusBlocked
		it.BlockedReason = reason
		return true
	})
}

// mutateTasks aplica fn às tasks citadas, com a trava da fila, e grava quando algo mudou.
func mutateTasks(dir, initiative string, taskIDs []string, fn func(*QueueItem) bool) (int, error) {
	if len(taskIDs) == 0 || strings.TrimSpace(initiative) == "" {
		return 0, nil
	}
	liberar, err := travarFila(dir)
	if err != nil {
		return 0, err
	}
	defer liberar()
	return aplicarEmTasks(dir, initiative, taskIDs, fn)
}

// aplicarEmTasks é o miolo sem trava: grava de forma atômica só quando fn muda alguma task.
func aplicarEmTasks(dir, initiative string, taskIDs []string, fn func(*QueueItem) bool) (int, error) {
	if len(taskIDs) == 0 || strings.TrimSpace(initiative) == "" {
		return 0, nil
	}
	base, err := layout.Initiative(dir, initiative)
	if err != nil {
		if errors.Is(err, layout.ErrInvalidInitiative) {
			return 0, nil
		}
		return 0, err
	}
	path := filepath.Join(base, layout.QueueFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, fmt.Errorf("falha ao ler %s: %w", path, err)
	}
	var q Queue
	if err := json.Unmarshal(data, &q); err != nil {
		return 0, fmt.Errorf("falha ao decodificar %s: %w", path, err)
	}
	// Estado por feature: com state/ na iniciativa, o status vive em state/<sid>.json (um arquivo
	// por feature) e queue.json não é regravado. Sem state/ nada muda (fila antiga).
	porFeature := stateModeActive(dir, initiative)
	if porFeature {
		if _, err := overlayStates(dir, initiative, &q); err != nil {
			return 0, err
		}
	}
	changedIdx := []int{}
	for i := range q.Items {
		for _, id := range taskIDs {
			if matchesTask(q.Items[i].TaskID, id) {
				if fn(&q.Items[i]) {
					changedIdx = append(changedIdx, i)
				}
				break
			}
		}
	}
	changed := len(changedIdx)
	if changed == 0 {
		return 0, nil
	}
	if porFeature {
		for _, i := range changedIdx {
			if err := WriteFeatureState(dir, initiative, stateFromItem(q.Items[i])); err != nil {
				return 0, err
			}
		}
		return changed, nil
	}
	if q.EscritoPor, err = decidirCarimbo(path, carimboDe(data)); err != nil {
		return 0, err
	}
	q.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := WriteJSONAtomic(path, &q, 0o644); err != nil {
		return 0, fmt.Errorf("falha ao gravar fila %s: %w", path, err)
	}
	return changed, nil
}
