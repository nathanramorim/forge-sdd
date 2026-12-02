package pipeline

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/queue"
)

// Classes de iniciativa (feat-119-01a).
const (
	ClasseConcluida = "concluida"
	ClasseBacklog   = "backlog"
	ClasseAtiva     = "ativa"
)

// MotivoDivergencia abre o motivo da iniciativa com `Estado: concluida` e item aberto na fila.
const MotivoDivergencia = "divergência: status.md diz Estado: concluida e a fila tem item aberto"

// estadoConcluidaRe casa a linha `Estado: concluida` do status.md (com ou sem negrito, crase ou acento).
var estadoConcluidaRe = regexp.MustCompile("(?im)^[ \t]*(?:[-*][ \t]+)?(?:\\*\\*)?Estado:(?:\\*\\*)?[ \t]*`?conclu[ií]da`?(?:[ \t.,;(—]|$)")

// maxSpecBytes limita a leitura de status.md e das specs de fix (dado não confiável, SEG-01).
const maxSpecBytes = 256 << 10

// ClassificarIniciativa classifica a iniciativa id em concluida, backlog ou ativa, com o motivo.
// Concluída: fila com itens todos concluídos e sem fix que segure, ou sem fila com `Estado: concluida`.
// Backlog: sem fila (ou fila vazia), sem `Estado: concluida` e sem fix que segure. Ativa: o resto,
// inclusive `Estado: concluida` com item aberto na fila (divergência, nunca arquiva).
func ClassificarIniciativa(dir, id string) (string, string) {
	q, err := queue.LoadForInitiative(dir, id)
	if err != nil {
		return ClasseAtiva, fmt.Sprintf("não consegui ler a fila da iniciativa: %v", err)
	}
	marcada := estadoConcluidaMarcado(dir, id)
	for _, it := range q.Items {
		if !queue.Concluida(it.Status) {
			if marcada {
				return ClasseAtiva, fmt.Sprintf("%s (tarefa %s: %s)", MotivoDivergencia, it.TaskID, it.Status)
			}
			return ClasseAtiva, fmt.Sprintf("tarefa %s ainda pendente (status: %s)", it.TaskID, it.Status)
		}
	}
	if motivo := fixQueSegura(dir, id, q.Items); motivo != "" {
		return ClasseAtiva, motivo
	}
	switch {
	case len(q.Items) > 0:
		return ClasseConcluida, "fila toda concluída"
	case marcada:
		return ClasseConcluida, "sem fila, com Estado: concluida no status.md"
	}
	return ClasseBacklog, "sem fila e sem Estado: concluida"
}

// fixQueSegura devolve o motivo do primeiro fix de fixes/ que segura a iniciativa; vazio se nenhum.
func fixQueSegura(dir, id string, itens []queue.QueueItem) string {
	for _, f := range fixesDaIniciativa(dir, id) {
		if estado, motivo := queue.EstadoDoFix(f.id, f.conteudo, itens); estado.Segura() {
			return motivo
		}
	}
	return ""
}

// FixesEmRascunho lista os fixes em rascunho da iniciativa (vão junto para o arquivo, com aviso).
func FixesEmRascunho(dir, id string) []string {
	q, err := queue.LoadForInitiative(dir, id)
	if err != nil {
		return nil
	}
	var out []string
	for _, f := range fixesDaIniciativa(dir, id) {
		if estado, _ := queue.EstadoDoFix(f.id, f.conteudo, q.Items); estado == queue.FixRascunho {
			out = append(out, f.id)
		}
	}
	return out
}

type fixDaIniciativa struct{ id, conteudo string }

// fixesDaIniciativa lê os fixes de sdd/discovery/<id>/fixes, em ordem de nome; ignora pastas e links.
func fixesDaIniciativa(dir, id string) []fixDaIniciativa {
	pasta := filepath.Join(layout.Discovery(dir), id, "fixes")
	entries, _ := os.ReadDir(pasta)
	var out []fixDaIniciativa
	for _, e := range entries {
		m := fixFileRe.FindStringSubmatch(e.Name())
		if m == nil || !e.Type().IsRegular() {
			continue
		}
		if conteudo, ok := lerLimitado(filepath.Join(pasta, e.Name())); ok {
			out = append(out, fixDaIniciativa{id: m[1], conteudo: conteudo})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].id < out[j].id })
	return out
}

func estadoConcluidaMarcado(dir, id string) bool {
	conteudo, ok := lerLimitado(filepath.Join(layout.Discovery(dir), id, "status.md"))
	return ok && estadoConcluidaRe.MatchString(conteudo)
}

func lerLimitado(path string) (string, bool) {
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return "", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	if len(data) > maxSpecBytes {
		data = data[:maxSpecBytes]
	}
	return string(data), true
}

// ResumoDasIniciativas separa as iniciativas em ativas, backlog e concluídas pela classificação.
type ResumoDasIniciativas struct {
	Ativas, Backlog, Concluidas []string
}

// ClassificarTodas classifica as iniciativas informadas (sdd/discovery), na ordem recebida.
func ClassificarTodas(dir string, ids []string) ResumoDasIniciativas {
	var r ResumoDasIniciativas
	for _, id := range ids {
		switch classe, _ := ClassificarIniciativa(dir, id); classe {
		case ClasseConcluida:
			r.Concluidas = append(r.Concluidas, id)
		case ClasseBacklog:
			r.Backlog = append(r.Backlog, id)
		default:
			r.Ativas = append(r.Ativas, id)
		}
	}
	return r
}

// LinhasDeBacklogEEntregues devolve a linha `Backlog (N): 107, 109` e a sugestão de /archive
// (o status nunca arquiva sozinho); vazio quando não há nenhuma das duas.
func LinhasDeBacklogEEntregues(backlog, concluidas []string) string {
	var b strings.Builder
	if len(backlog) > 0 {
		nums := make([]string, 0, len(backlog))
		for _, id := range backlog {
			nums = append(nums, numeroDaIniciativa(id))
		}
		fmt.Fprintf(&b, "%s\n", clip(fmt.Sprintf("Backlog (%d): %s", len(backlog), strings.Join(nums, ", ")), shortLineMax))
	}
	if len(concluidas) > 0 {
		fmt.Fprintf(&b, "%d iniciativa(s) entregue(s), rode /archive\n", len(concluidas))
	}
	return b.String()
}

func numeroDaIniciativa(id string) string {
	if i := strings.Index(id, "-"); i > 0 {
		return id[:i]
	}
	return id
}
