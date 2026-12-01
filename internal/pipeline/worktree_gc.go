package pipeline

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/queue"
)

// WorktreeGit é uma entrada de `git worktree list --porcelain`.
type WorktreeGit struct {
	Path   string // caminho absoluto resolvido (EvalSymlinks)
	Branch string // "refs/heads/..." ou "" (detached)
	Locked bool
}

// ListarWorktreesGit lê `git worktree list --porcelain` e devolve todas as entradas, inclusive o
// worktree principal. Uma entrada cuja pasta sumiu mantém o caminho como o git o informa. Em erro,
// quem chama não deve oferecer nem remover nada (SEG-01).
func ListarWorktreesGit(dir string) ([]WorktreeGit, error) {
	out, err := layout.Git(dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, fmt.Errorf("listar worktrees de %q: %w", dir, err)
	}
	var lista []WorktreeGit
	for _, linha := range strings.Split(out, "\n") {
		chave, valor, _ := strings.Cut(linha, " ")
		if chave == "worktree" {
			path := filepath.Clean(filepath.FromSlash(valor))
			if real, err := filepath.EvalSymlinks(path); err == nil {
				path = real
			}
			lista = append(lista, WorktreeGit{Path: path})
			continue
		}
		if len(lista) == 0 {
			continue
		}
		switch chave {
		case "branch":
			lista[len(lista)-1].Branch = valor
		case "locked":
			lista[len(lista)-1].Locked = true
		}
	}
	return lista, nil
}

// StaleWorktree representa um worktree encontrado em disco com o estado do job associado.
type StaleWorktree struct {
	JobID      string
	TaskID     string
	Path       string
	JobState   string // estado no barramento; "" se orphan
	TaskStatus string // status da task em queue.json; "" se não encontrada
	Safe       bool
	Reason     string
}

// Entrada é o rótulo estável: "job/task" (dois níveis) ou "nome" (um nível, TaskID vazio).
func (w StaleWorktree) Entrada() string {
	if w.TaskID == "" {
		return w.JobID
	}
	return w.JobID + "/" + w.TaskID
}

// gcMatchesTask casa o ID de uma task do worktree com o da fila, tolerando o prefixo "feat-" e
// sufixos de nome (ex.: "88-01" casa com "feat-88-01-nome").
func gcMatchesTask(itemID, id string) bool {
	a, b := queue.NormalizeTaskID(itemID), queue.NormalizeTaskID(id)
	if b == "" {
		return false
	}
	return a == b || strings.HasPrefix(a, b+"-")
}

// ListStaleWorktrees classifica os worktrees registrados no git sob .forge/runtime/worktrees, em
// <job>/<task> ou em <nome>. Pasta que o git não conhece como worktree nunca é listada.
func ListStaleWorktrees(dir string) ([]StaleWorktree, error) {
	wtRoot, err := filepath.Abs(layout.Worktrees(dir))
	if err != nil {
		return nil, fmt.Errorf("resolver a raiz de worktrees: %w", err)
	}
	raiz, err := filepath.EvalSymlinks(wtRoot)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("resolver %q: %w", wtRoot, err)
	}
	lista, err := ListarWorktreesGit(dir)
	if err != nil {
		return nil, err
	}

	// Chave: caminho relativo à raiz, com "/"; só entra worktree que ainda está em disco.
	registrados := map[string]WorktreeGit{}
	for _, g := range lista {
		rel, ok := relativoDentro(raiz, g.Path)
		if !ok || rel == "." {
			continue
		}
		if _, err := os.Lstat(filepath.Join(g.Path, ".git")); errors.Is(err, os.ErrNotExist) {
			continue // registro sem pasta, ou pasta que deixou de ser worktree
		}
		registrados[filepath.ToSlash(rel)] = g
	}

	var result []StaleWorktree
	for rel, g := range registrados {
		partes := strings.Split(rel, "/")
		if len(partes) > 2 {
			continue
		}
		wt := StaleWorktree{JobID: partes[0], Path: g.Path}
		if len(partes) == 2 {
			if _, subpasta := registrados[partes[0]]; subpasta {
				continue
			}
			wt.TaskID = partes[1]
		}
		classificarWorktree(dir, &wt)
		if contemWorktree(registrados, rel) {
			wt.Safe, wt.Reason = false, "contém outro worktree registrado"
		}
		if g.Locked {
			wt.Safe, wt.Reason = false, "worktree travado (git worktree lock)"
		}
		result = append(result, wt)
	}
	slices.SortFunc(result, func(a, b StaleWorktree) int { return strings.Compare(a.Entrada(), b.Entrada()) })
	return result, nil
}

// contemWorktree diz se há outro worktree registrado dentro de rel: removê-lo apagaria o de dentro.
func contemWorktree(registrados map[string]WorktreeGit, rel string) bool {
	for outro := range registrados {
		if strings.HasPrefix(outro, rel+"/") {
			return true
		}
	}
	return false
}

// classificarWorktree decide, pelo barramento e pela fila, se o worktree é seguro para remover.
func classificarWorktree(dir string, wt *StaleWorktree) {
	// Busca job no barramento: tenta builder primeiro, depois reviewer.
	entry, err := bus.Find(dir, layout.RoleBuilder, wt.JobID)
	if errors.Is(err, bus.ErrNotFound) {
		entry, err = bus.Find(dir, layout.RoleReviewer, wt.JobID)
	}
	if err != nil {
		if errors.Is(err, bus.ErrNotFound) {
			// Nenhum dos papéis conhece o job: orphan seguro.
			wt.Safe = true
			wt.Reason = "job não encontrado no barramento (orphan)"
		} else {
			// Erro de leitura: conservador, não remove.
			wt.Reason = fmt.Sprintf("erro ao consultar o barramento: %v", err)
		}
		return
	}

	wt.JobState = entry.State
	switch entry.State {
	case layout.StatePending:
		wt.Reason = "job aguardando execução"
	case layout.StateProcessing:
		wt.Reason = "job em execução"
	case layout.StateFailed:
		wt.Reason = "job falhou; pode ser retentado"
	case layout.StateDone:
		q, err := queue.LoadForInitiative(dir, entry.Job.Initiative)
		if err != nil || q == nil {
			wt.Reason = "não foi possível verificar a fila da iniciativa"
			return
		}
		for _, item := range q.Items {
			if gcMatchesTask(item.TaskID, wt.TaskID) {
				wt.TaskStatus = item.Status
				if item.Status == queue.StatusApproved {
					wt.Safe = true
					wt.Reason = "job concluído e aprovado"
				} else {
					wt.Reason = fmt.Sprintf("task não aprovada (status: %s)", item.Status)
				}
				return
			}
		}
		wt.Reason = "task não encontrada na fila (tratar como ativa)"
	default:
		wt.Reason = fmt.Sprintf("estado desconhecido: %s", entry.State)
	}
}

// SelecionarWorktrees resolve as entradas pedidas contra a lista: devolve os alvos seguros e uma
// recusa para cada entrada fora da lista ou protegida (SEG-01). Entrada repetida conta uma vez.
func SelecionarWorktrees(lista []StaleWorktree, entradas []string) (alvos []StaleWorktree, recusas []error) {
	vistas := map[string]bool{}
	for _, entrada := range entradas {
		if vistas[entrada] {
			continue
		}
		vistas[entrada] = true
		i := slices.IndexFunc(lista, func(w StaleWorktree) bool { return w.Entrada() == entrada })
		switch {
		case i < 0:
			recusas = append(recusas, fmt.Errorf("%q não está na lista de worktrees", entrada))
		case !lista[i].Safe:
			recusas = append(recusas, fmt.Errorf("%q está protegido: %s", entrada, lista[i].Reason))
		default:
			alvos = append(alvos, lista[i])
		}
	}
	return alvos, recusas
}

// SweepWorktrees remove os worktrees com Safe=true e executa git worktree prune ao final. Só a
// entrada de dois níveis é removida à força; na de um nível o git recusa se houver alteração ou
// arquivo não rastreado.
func SweepWorktrees(dir string, targets []StaleWorktree) []error {
	var errs []error
	removed := 0
	for _, t := range targets {
		if !t.Safe {
			continue
		}
		if err := RemoveWorktreePath(dir, t.Path, t.TaskID != ""); err != nil {
			errs = append(errs, fmt.Errorf("remover %s: %w", t.Entrada(), err))
			continue
		}
		removed++
	}
	if removed > 0 {
		if _, err := layout.Git(dir, "worktree", "prune"); err != nil {
			errs = append(errs, fmt.Errorf("git worktree prune: %w", err))
		}
	}
	return errs
}
