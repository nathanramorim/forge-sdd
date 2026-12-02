package doctor

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/forge-sdd/cli/internal/pipeline"
)

// checaFilaSemWorker avisa (nunca falha) quando há job na fila (estado pending) e nenhum worker
// ativo. Usa o detector de workers do monitor e a fila do bus.
func checaFilaSemWorker(dir string, d Deps) Checagem {
	const id = "fila-sem-worker"
	if d.Runner == nil {
		return ok(id, "listagem de processos indisponível")
	}
	jobs := 0
	for _, role := range []string{layout.RoleBuilder, layout.RoleReviewer} {
		es, err := bus.List(dir, role, layout.StatePending)
		if err != nil {
			return ok(id, "fila ilegível: nada a avisar")
		}
		jobs += len(es)
	}
	if jobs == 0 {
		return ok(id, "nenhum job na fila")
	}
	n, err := monitor.ActiveWorkers(dir, d.Runner)
	if err == nil && n > 0 {
		return ok(id, fmt.Sprintf("%d job(s) na fila e %d worker(s) ativo(s)", jobs, n))
	}
	return aviso(id, fmt.Sprintf("%d job(s) na fila e nenhum worker ativo", jobs), "o agente roda \"forge worker --role <papel> --once\" em segundo plano ou orquestra subagentes no chat (veja a skill)")
}

// linhasDeArquivo lê o progress-log e devolve as contagens por ID válido de iniciativa; IDs fora do
// formato <id>-<nome> são ignorados (SEG-01: nada de caminho vindo do arquivo).
func linhasDeArquivo(dir string) (map[string]int, bool) {
	data, err := os.ReadFile(filepath.Join(layout.Memory(dir), pipeline.ProgressLogName))
	if err != nil {
		return nil, false
	}
	out := map[string]int{}
	for id, n := range pipeline.LinhasDeArquivo(string(data)) {
		if layout.ValidInitiative(id) {
			out[id] = n
		}
	}
	return out, true
}

// checaArquivadaSemMover avisa (nunca corrige) quando o progress-log diz que a iniciativa foi
// arquivada e a pasta continua em sdd/discovery.
func checaArquivadaSemMover(dir string) Checagem {
	const id = "arquivada-sem-mover"
	linhas, lido := linhasDeArquivo(dir)
	if !lido {
		return ok(id, "sem progress-log: nada a conferir")
	}
	var presas []string
	for ini := range linhas {
		if info, err := os.Stat(filepath.Join(layout.Discovery(dir), ini)); err == nil && info.IsDir() {
			presas = append(presas, ini)
		}
	}
	if len(presas) == 0 {
		return ok(id, "toda iniciativa registrada como arquivada saiu de sdd/discovery")
	}
	sort.Strings(presas)
	return aviso(id, "no progress-log e ainda em sdd/discovery: "+listar(presas),
		"na branch principal, rode \"forge archive --initiative <id>\" (não repete a linha); se a iniciativa não terminou, apague a linha de sdd/memory/progress-log.md")
}

// checaArquivadaDuplicada avisa (nunca corrige) quando o progress-log tem mais de uma linha
// "arquivada" para o mesmo ID.
func checaArquivadaDuplicada(dir string) Checagem {
	const id = "arquivada-duplicada"
	linhas, lido := linhasDeArquivo(dir)
	if !lido {
		return ok(id, "sem progress-log: nada a conferir")
	}
	var dup []string
	for ini, n := range linhas {
		if n > 1 {
			dup = append(dup, fmt.Sprintf("%s (%d)", ini, n))
		}
	}
	if len(dup) == 0 {
		return ok(id, "uma linha \"arquivada\" por iniciativa no progress-log")
	}
	sort.Strings(dup)
	return aviso(id, "linha repetida no progress-log: "+listar(dup),
		"apague as linhas repetidas de sdd/memory/progress-log.md e mantenha a mais antiga")
}

// iniciativasEntregues lista as iniciativas de sdd/discovery classificadas como concluídas
// (pipeline.ClassificarIniciativa), a mesma regra do status e do archive (DUP-01).
func iniciativasEntregues(dir string) []string {
	entries, err := os.ReadDir(layout.Discovery(dir))
	if err != nil {
		return nil
	}
	ids := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() && layout.ValidInitiative(e.Name()) {
			ids = append(ids, e.Name())
		}
	}
	return pipeline.ClassificarTodas(dir, ids).Concluidas
}

// checaIniciativaEntregue avisa (nunca falha) quando há iniciativa concluída ainda em sdd/discovery.
func checaIniciativaEntregue(entregues []string) Checagem {
	const id = "iniciativa-entregue-nao-arquivada"
	if len(entregues) == 0 {
		return ok(id, "nenhuma iniciativa entregue esperando o archive")
	}
	return aviso(id, fmt.Sprintf("%d iniciativa(s) entregue(s) em sdd/discovery: %s", len(entregues), listar(entregues)), "rode /archive (forge archive --concluidas) na branch principal")
}

// checaFixRascunhoEmEntregue avisa os fixes em rascunho que o archive levará junto com a pasta.
func checaFixRascunhoEmEntregue(dir string, entregues []string) Checagem {
	const id = "fix-rascunho-em-iniciativa-entregue"
	var fixes []string
	for _, ini := range entregues {
		fixes = append(fixes, pipeline.FixesEmRascunho(dir, ini)...)
	}
	if len(fixes) == 0 {
		return ok(id, "nenhum fix em rascunho em iniciativa entregue")
	}
	return aviso(id, fmt.Sprintf("%d fix(es) em rascunho em iniciativa entregue: %s", len(fixes), listar(fixes)), "o /archive leva o fix junto; retome com /novo-fix se ainda valer")
}
