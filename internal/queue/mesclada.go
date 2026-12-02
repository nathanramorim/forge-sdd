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

// Concluida é a única regra de "concluída" para exibir, arquivar, reconciliar e liberar worktree
// (DUP-01): approved, merged e os legados completed e done.
func Concluida(status string) bool {
	switch status {
	case StatusApproved, StatusMerged, statusLegadoCompleted, statusLegadoDone:
		return true
	}
	return false
}

// Status legados de filas antigas que já contam como concluídos (feat-119-01a).
const (
	statusLegadoCompleted = "completed"
	statusLegadoDone      = "done"
)

// defasadosAceitos são os status que a saída manual (queue merged) promove a merged com aviso:
// o PR foi mesclado, mas a fila local não acompanhou (fix-119-01, item 16). "completed" e "done"
// são os status legados de filas antigas, que já contam como concluídos (Concluida).
var defasadosAceitos = map[string]bool{
	StatusQueued:          true,
	StatusReviewPending:   true,
	statusLegadoCompleted: true,
	statusLegadoDone:      true,
}

// MarcarMesclada grava merged, PR e MergedAt nas tasks citadas, sob a trava da fila (ADR-0015:
// quem grava é o Líder, na raiz). Idempotente: task já merged não muda (ADR-0012). approved vira
// merged sem aviso; queued, review_pending, completed e done viram merged com um aviso por task (estado
// local defasado). Qualquer outro status (building, running, blocked, changes_requested) recusa o
// lote inteiro sem gravar nada, com erro que cita a task, a iniciativa e o status atual (COD-03).
// Task desconhecida também é erro. Devolve quantas mudaram e os avisos.
func MarcarMesclada(dir, iniciativa string, taskIDs []string, pr int, mergedAt time.Time) (int, []string, error) {
	if strings.TrimSpace(iniciativa) == "" {
		return 0, nil, errors.New("iniciativa vazia: informe a iniciativa das tasks mescladas")
	}
	if len(taskIDs) == 0 {
		return 0, nil, errors.New("nenhuma task informada para marcar como merged")
	}
	if pr < 0 {
		return 0, nil, fmt.Errorf("número de PR inválido: %d", pr)
	}
	quando := mergedAt.UTC().Format(time.RFC3339)
	liberar, err := travarFila(dir)
	if err != nil {
		return 0, nil, err
	}
	defer liberar()

	// Primeira passada só lê (fn devolve false): valida o lote antes de gravar qualquer task.
	vistas := map[string]bool{}
	var avisos []string
	var recusa error
	if _, err := aplicarEmTasks(dir, iniciativa, taskIDs, func(it *QueueItem) bool {
		for _, id := range taskIDs {
			if matchesTask(it.TaskID, id) {
				vistas[id] = true
			}
		}
		switch {
		case it.Status == StatusApproved || Mesclada(it.Status):
		case defasadosAceitos[it.Status]:
			avisos = append(avisos, avisoDefasado(it.TaskID, it.Status, pr))
		case recusa == nil:
			recusa = fmt.Errorf("task %s da iniciativa %s está em %q: só approved, queued, review_pending, completed ou done viram merged; conclua ou desbloqueie a task antes", it.TaskID, iniciativa, it.Status)
		}
		return false
	}); err != nil {
		return 0, nil, err
	}
	if recusa != nil {
		return 0, nil, recusa
	}
	for _, id := range taskIDs {
		if !vistas[id] {
			return 0, nil, fmt.Errorf("task %s não encontrada na fila da iniciativa %s", id, iniciativa)
		}
	}
	n, err := gravarMesclada(dir, iniciativa, taskIDs, pr, quando)
	if err != nil {
		return 0, nil, err
	}
	return n, avisos, nil
}

// avisoDefasado segue o texto do aviso do Reconciliar, marcando que o PR veio à mão.
func avisoDefasado(taskID, status string, pr int) string {
	if pr == 0 {
		return fmt.Sprintf("%s: estado local defasado (%s → merged, merge local informado à mão)", taskID, status)
	}
	return fmt.Sprintf("%s: estado local defasado (%s → merged, PR #%d informado à mão)", taskID, status, pr)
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
