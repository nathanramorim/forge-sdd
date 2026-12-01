package pipeline

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/queue"
)

// HandoffCardParams contém as informações para gerar o Card de Handoff Compacto.
type HandoffCardParams struct {
	Initiative     string
	Branch         string
	PreviousTaskID string
	PreviousStatus string
	NextTaskID     string
	NextTaskTitle  string
	Scope          string
	ContextRules   []string
	TargetRole     string
}

// BuildHandoffCard gera o card compacto de handoff (< 800 tokens de entrada) conforme Protótipo 2 e CA-05.
func BuildHandoffCard(p HandoffCardParams) string {
	var b strings.Builder
	b.WriteString("────────────────────────────────────────────────────────────────────────\n")
	b.WriteString("▶ CONTINUAÇÃO AUTOMÁTICA DA ESTEIRA — HANDOFF DE CONTEXTO\n")
	b.WriteString("────────────────────────────────────────────────────────────────────────\n")

	iniciativa := p.Initiative
	if iniciativa == "" {
		iniciativa = "iniciativa-ativa"
	}
	fmt.Fprintf(&b, "• Iniciativa: %s\n", iniciativa)

	if p.Branch != "" {
		fmt.Fprintf(&b, "• Branch:     %s\n", p.Branch)
	}

	if p.PreviousTaskID != "" {
		prevStatus := p.PreviousStatus
		if prevStatus == "" {
			prevStatus = "concluída e arquivada com sucesso"
		}
		fmt.Fprintf(&b, "• Status:     Task %s %s.\n", p.PreviousTaskID, prevStatus)
	}

	if p.NextTaskID != "" {
		taskDesc := p.NextTaskID
		if p.NextTaskTitle != "" {
			taskDesc = fmt.Sprintf("Task %s (%s)", p.NextTaskID, p.NextTaskTitle)
		}
		fmt.Fprintf(&b, "• Próxima:    %s\n", taskDesc)
	}

	if p.Scope != "" {
		fmt.Fprintf(&b, "• Escopo:     %s\n", p.Scope)
	}

	if len(p.ContextRules) > 0 {
		fmt.Fprintf(&b, "• Contexto:   Carregados IDs %s\n", strings.Join(p.ContextRules, ", "))
	}

	target := p.TargetRole
	if target == "" {
		target = "Builder"
	}
	target = strings.ToUpper(target[:1]) + target[1:]

	nextID := p.NextTaskID
	if nextID == "" {
		nextID = "próxima task"
	} else {
		nextID = "a task " + nextID
	}
	fmt.Fprintf(&b, "\n%s, continue a implementação d%s a partir deste ponto.\n", target, nextID)

	return b.String()
}

// HandoffCardFromJob monta o Card de Handoff a partir de um bus.Job.
func HandoffCardFromJob(job bus.Job, prevTaskID, prevStatus string) string {
	rules := append([]string(nil), job.RulesRefs...)
	scope := job.Title
	if scope == "" {
		scope = job.Feature
	}
	return BuildHandoffCard(HandoffCardParams{
		Initiative:     job.Feature,
		Branch:         job.PR.Branch,
		PreviousTaskID: prevTaskID,
		PreviousStatus: prevStatus,
		NextTaskID:     job.ID,
		NextTaskTitle:  job.Title,
		Scope:          scope,
		ContextRules:   rules,
		TargetRole:     "Builder",
	})
}

// EstimateTokens estima o número de tokens do texto (aproximação 1 token ~= 4 caracteres).
func EstimateTokens(text string) int {
	words := len(strings.Fields(text))
	runes := len([]rune(text))
	tokChars := (runes + 3) / 4
	if tokChars > words {
		return tokChars
	}
	return words
}

// OpcaoHandoff é uma unidade que o agente pode executar de uma vez no /implementar (feat-104-19c):
// uma feature ou fix inteira (uma branch e um PR com todas as tasks) ou uma task solta.
type OpcaoHandoff struct {
	ID     string   `json:"id"`     // feat-... / fix-... (feature inteira) ou task_id (task solta)
	Titulo string   `json:"titulo"` // nome da spec da feature ou título da task
	Tasks  []string `json:"tasks"`  // task_ids cobertos
}

// Bloqueio é uma task ou feature que não pode começar, com o motivo ("espera <id> mesclada").
type Bloqueio struct {
	ID     string `json:"id"`
	Motivo string `json:"motivo"`
}

// Handoff é a resposta de `forge queue opcoes`: features inteiras primeiro, depois tasks soltas, e
// as bloqueadas, que nunca são opção marcável.
type Handoff struct {
	Features   []OpcaoHandoff `json:"features"`
	Tasks      []OpcaoHandoff `json:"tasks"`
	Bloqueadas []Bloqueio     `json:"bloqueadas"`
}

// featureDaSpecRe extrai o ID da feature ou fix do nome do arquivo da spec da task.
var featureDaSpecRe = regexp.MustCompile(`^((?:feat|fix)-[a-z0-9]+-[0-9]{2}[a-z]?)(?:-|\.md$)`)

// featureDaTask devolve o ID e o nome da feature dona da task, ou "" quando a spec não é de feature.
func featureDaTask(it queue.QueueItem) (id, nome string) {
	base := filepath.Base(filepath.ToSlash(it.SpecPath))
	m := featureDaSpecRe.FindStringSubmatch(base)
	if m == nil {
		return "", ""
	}
	return m[1], strings.TrimSuffix(base, ".md")
}

// EstadosDaFila traduz o status da fila para o estado da onda que PodeComecar entende. Só `merged`
// é mesclada (queue.Mesclada, o mesmo marco de EligibleTasks); `approved` tem parecer conforme mas
// o PR ainda não foi mesclado, então segue em andamento e a dependente espera (fix-104-20).
func EstadosDaFila(q *queue.Queue) map[string]string {
	estados := map[string]string{}
	if q == nil {
		return estados
	}
	for _, it := range q.Items {
		var e string
		switch {
		case queue.Mesclada(it.Status):
			e = TaskMesclada
		case it.Status == queue.StatusQueued:
			e = TaskPendente
		case it.Status == queue.StatusBlocked:
			e = OndaBloqueada
		default:
			e = OndaEmAndamento
		}
		estados[queue.NormalizeTaskID(it.TaskID)] = e
	}
	return estados
}

// esperaNaoMesclada devolve a primeira dependência que não está mesclada e não pertence a dentro
// (as tasks da mesma feature, que entram juntas no mesmo PR). Usa PodeComecar dependência a
// dependência para manter uma só regra de "mesclada" (DUP-01).
func esperaNaoMesclada(taskID string, deps []string, dentro map[string]bool, estados map[string]string) string {
	for _, dep := range queue.CleanDependsOn(deps) {
		d := queue.NormalizeTaskID(dep)
		if dentro[d] {
			continue
		}
		if ok, err := PodeComecar(Task{ID: taskID, DependsOn: []string{d}}, estados); err != nil || !ok {
			return strings.TrimSpace(dep)
		}
	}
	return ""
}

// grupoDeFeature junta as tasks da fila que pertencem à mesma feature ou fix.
type grupoDeFeature struct {
	id, nome string
	itens    []queue.QueueItem
}

// agruparPorFeature agrupa as tasks pela feature da spec, na ordem da primeira task de cada uma.
func agruparPorFeature(q *queue.Queue) []*grupoDeFeature {
	var ordem []*grupoDeFeature
	porID := map[string]*grupoDeFeature{}
	for _, it := range q.Items {
		fid, nome := featureDaTask(it)
		if fid == "" {
			continue
		}
		g, ok := porID[fid]
		if !ok {
			g = &grupoDeFeature{id: fid, nome: nome}
			porID[fid] = g
			ordem = append(ordem, g)
		}
		g.itens = append(g.itens, it)
	}
	return ordem
}

// opcaoDaFeature decide se a feature é executável inteira. Devolve a opção ou o bloqueio; os dois
// vazios quando não há o que oferecer (tudo aprovado, ou alguma task dela já começou).
func opcaoDaFeature(g *grupoDeFeature, estados map[string]string) (*OpcaoHandoff, *Bloqueio) {
	dentro := map[string]bool{}
	var faltam []queue.QueueItem
	for _, it := range g.itens {
		switch {
		case queue.Concluida(it.Status):
			continue
		case it.Status == queue.StatusQueued:
			dentro[queue.NormalizeTaskID(it.TaskID)] = true
			faltam = append(faltam, it)
		default:
			return nil, nil
		}
	}
	if len(faltam) == 0 {
		return nil, nil
	}
	for _, it := range faltam {
		if espera := esperaNaoMesclada(it.TaskID, it.DependsOn, dentro, estados); espera != "" {
			return nil, &Bloqueio{ID: g.id, Motivo: "espera " + espera + " mesclada"}
		}
	}
	op := &OpcaoHandoff{ID: g.id, Titulo: g.nome}
	for _, it := range faltam {
		op.Tasks = append(op.Tasks, it.TaskID)
	}
	return op, nil
}

// OpcoesDeHandoff compõe queue.EligibleTasks com PodeComecar. Uma feature é executável inteira só
// se todas as tasks que faltam nela estão na fila (nenhuma já começou) e nenhuma tem dependência
// externa não mesclada; as dependências internas entram juntas no mesmo PR. Tasks soltas são as
// elegíveis pela fila e por PodeComecar fora de uma feature oferecida. O resto vai para bloqueadas
// com o motivo. A ordem segue a posição na fila.
func OpcoesDeHandoff(q *queue.Queue, estados map[string]string) (Handoff, error) {
	h := Handoff{Features: []OpcaoHandoff{}, Tasks: []OpcaoHandoff{}, Bloqueadas: []Bloqueio{}}
	if q == nil || len(q.Items) == 0 {
		return h, nil
	}
	elegiveis, err := queue.EligibleTasks(q, 0)
	if err != nil {
		return h, err
	}
	norm := make(map[string]string, len(estados))
	for k, v := range estados {
		norm[queue.NormalizeTaskID(k)] = v
	}
	elegivel := map[string]bool{}
	for _, it := range elegiveis {
		elegivel[queue.NormalizeTaskID(it.TaskID)] = true
	}

	coberta := map[string]bool{}
	for _, g := range agruparPorFeature(q) {
		op, bloqueio := opcaoDaFeature(g, norm)
		if bloqueio != nil {
			h.Bloqueadas = append(h.Bloqueadas, *bloqueio)
		}
		if op == nil {
			continue
		}
		for _, id := range op.Tasks {
			coberta[queue.NormalizeTaskID(id)] = true
		}
		h.Features = append(h.Features, *op)
	}

	for _, it := range q.Items {
		id := queue.NormalizeTaskID(it.TaskID)
		if it.Status != queue.StatusQueued || coberta[id] {
			continue
		}
		if espera := esperaNaoMesclada(it.TaskID, it.DependsOn, nil, norm); espera != "" {
			h.Bloqueadas = append(h.Bloqueadas, Bloqueio{ID: it.TaskID, Motivo: "espera " + espera + " mesclada"})
			continue
		}
		if !elegivel[id] {
			h.Bloqueadas = append(h.Bloqueadas, Bloqueio{ID: it.TaskID, Motivo: "dependência ainda não mesclada na fila"})
			continue
		}
		h.Tasks = append(h.Tasks, OpcaoHandoff{ID: it.TaskID, Titulo: it.Title, Tasks: []string{it.TaskID}})
	}
	return h, nil
}
