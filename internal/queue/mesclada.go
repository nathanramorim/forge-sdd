package queue

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
)

var prefixoDaTaskRe = regexp.MustCompile(`^(?:feat-|fix-)?([0-9]+)-`)

// Mesclada é a única regra de "dependência mesclada" (DUP-01): só merged.
func Mesclada(status string) bool {
	return status == StatusMerged
}

// Concluida é a única regra de "concluída" para exibir, arquivar e liberar worktree (DUP-01):
// approved ou merged.
func Concluida(status string) bool {
	return status == StatusApproved || status == StatusMerged
}

// MarcarMesclada grava merged, PR e MergedAt nas tasks citadas, sob a trava da fila (ADR-0015:
// quem grava é o Líder, na raiz). Idempotente: task já merged não muda. Só approved vira merged;
// qualquer outro status recusa o lote inteiro sem gravar nada, com erro que cita a task, a
// iniciativa e o status atual (COD-03). Task desconhecida também é erro. Devolve quantas mudaram.
func MarcarMesclada(dir, iniciativa string, taskIDs []string, pr int, mergedAt time.Time) (int, error) {
	if strings.TrimSpace(iniciativa) == "" {
		return 0, errors.New("iniciativa vazia: informe a iniciativa das tasks mescladas")
	}
	if len(taskIDs) == 0 {
		return 0, errors.New("nenhuma task informada para marcar como merged")
	}
	if pr < 0 {
		return 0, fmt.Errorf("número de PR inválido: %d", pr)
	}
	quando := mergedAt.UTC().Format(time.RFC3339)
	liberar, err := travarFila(dir)
	if err != nil {
		return 0, err
	}
	defer liberar()

	// Primeira passada só lê (fn devolve false): valida o lote antes de gravar qualquer task.
	vistas := map[string]bool{}
	var recusa error
	if _, err := aplicarEmTasks(dir, iniciativa, taskIDs, func(it *QueueItem) bool {
		for _, id := range taskIDs {
			if matchesTask(it.TaskID, id) {
				vistas[id] = true
			}
		}
		if recusa == nil && !Concluida(it.Status) {
			recusa = fmt.Errorf("task %s da iniciativa %s está em %q: só approved vira merged", it.TaskID, iniciativa, it.Status)
		}
		return false
	}); err != nil {
		return 0, err
	}
	if recusa != nil {
		return 0, recusa
	}
	for _, id := range taskIDs {
		if !vistas[id] {
			return 0, fmt.Errorf("task %s não encontrada na fila da iniciativa %s", id, iniciativa)
		}
	}
	return gravarMesclada(dir, iniciativa, taskIDs, pr, quando)
}

// gravarMesclada é a única escrita de merged (MarcarMesclada e Reconciliar), sem trava: o chamador
// já a tem. merged nunca regride nem é regravado (ADR-0012); pr 0 não apaga um PR já registrado.
func gravarMesclada(dir, iniciativa string, taskIDs []string, pr int, quando string) (int, error) {
	return aplicarEmTasks(dir, iniciativa, taskIDs, func(it *QueueItem) bool {
		if Mesclada(it.Status) {
			return false
		}
		it.Status = StatusMerged
		if pr > 0 {
			it.PR = pr
		}
		it.MergedAt = quando
		return true
	})
}

// GravarPR grava o número do PR nas tasks citadas sem mudar o status (pr-opened, review --pr).
// Fila ausente ou tasks desconhecidas não são erro. Devolve quantas tasks mudaram.
func GravarPR(dir, iniciativa string, taskIDs []string, pr int) (int, error) {
	if pr <= 0 {
		return 0, nil
	}
	return mutateTasks(dir, iniciativa, taskIDs, func(it *QueueItem) bool {
		if it.PR == pr {
			return false
		}
		it.PR = pr
		return true
	})
}

// IniciativaDaTask resolve a iniciativa pelo prefixo numérico do task ID ("104-20a" e
// "feat-104-20a-x" → "104-<nome>"), sem depender da branch atual. Nenhuma ou mais de uma
// iniciativa com o prefixo é erro.
func IniciativaDaTask(dir, taskID string) (string, error) {
	m := prefixoDaTaskRe.FindStringSubmatch(strings.TrimSpace(taskID))
	if m == nil {
		return "", fmt.Errorf("task %q sem prefixo numérico de iniciativa: informe --iniciativa", taskID)
	}
	lista, err := layout.ListInitiatives(dir, false)
	if err != nil {
		return "", err
	}
	var achadas []string
	for _, ini := range lista {
		if strings.HasPrefix(ini.ID, m[1]+"-") {
			achadas = append(achadas, ini.ID)
		}
	}
	switch len(achadas) {
	case 0:
		return "", fmt.Errorf("nenhuma iniciativa %s-* para a task %s: informe --iniciativa", m[1], taskID)
	case 1:
		return achadas[0], nil
	}
	return "", fmt.Errorf("task %s casa com mais de uma iniciativa (%s): informe --iniciativa", taskID, strings.Join(achadas, ", "))
}
