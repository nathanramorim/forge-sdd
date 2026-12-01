package pipeline

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/forge-sdd/cli/internal/layout"
)

var (
	wtIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,80}$`)
	refRe  = regexp.MustCompile(`^[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*$`)
)

// WorktreePath devolve .forge/runtime/worktrees/<job>/<task>, validando os componentes (SEG-01).
func WorktreePath(dir, jobID, taskID string) (string, error) {
	if !wtIDRe.MatchString(jobID) || !wtIDRe.MatchString(taskID) {
		return "", fmt.Errorf("job %q ou task %q inválido para worktree", jobID, taskID)
	}
	return filepath.Join(layout.Worktrees(dir), jobID, taskID), nil
}

// CreateWorktree cria um worktree isolado para a task a partir de baseRef, em uma branch própria
// forge/<job>-<task>. Todos os argumentos do git são explícitos.
func CreateWorktree(dir, jobID, taskID, baseRef string) (string, error) {
	path, err := WorktreePath(dir, jobID, taskID)
	if err != nil {
		return "", err
	}
	if !refRe.MatchString(baseRef) || strings.HasPrefix(baseRef, "-") || strings.Contains(baseRef, "..") {
		return "", fmt.Errorf("ref base %q inválida", baseRef)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := confirmarDentroDeWorktrees(dir, path); err != nil {
		return "", err
	}
	branch := "forge/" + jobID + "-" + taskID
	if _, err := layout.Git(dir, "worktree", "add", "-b", branch, path, baseRef); err != nil {
		return "", fmt.Errorf("criar worktree: %w", err)
	}
	return path, nil
}

// RemoveWorktree remove o worktree da task e a branch auxiliar. Um worktree que já não está em
// disco conta como removido.
func RemoveWorktree(dir, jobID, taskID string) error {
	path, err := WorktreePath(dir, jobID, taskID)
	if err != nil {
		return err
	}
	if _, err := filepath.EvalSymlinks(path); errors.Is(err, os.ErrNotExist) {
		return nil // já removido
	}
	return RemoveWorktreePath(dir, path, true)
}

// RemoveWorktreePath remove um worktree pelo caminho. Depois de resolver links simbólicos, o caminho
// precisa estar dentro de .forge/runtime/worktrees e constar em ListarWorktreesGit (SEG-01). Sem
// force, o git recusa um worktree com alteração ou arquivo não rastreado. A branch auxiliar
// forge/<job>-<task> só é apagada no layout de dois níveis.
func RemoveWorktreePath(dir, path string, force bool) error {
	repo, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("resolver %q: %w", dir, err)
	}
	alvo, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolver %q: %w", path, err)
	}
	if err := confirmarDentroDeWorktrees(repo, alvo); err != nil {
		return err
	}
	raiz, err := filepath.EvalSymlinks(layout.Worktrees(repo))
	if err != nil {
		return fmt.Errorf("resolver a raiz de worktrees: %w", err)
	}
	real, err := filepath.EvalSymlinks(alvo)
	if err != nil {
		return fmt.Errorf("resolver %q: %w", alvo, err)
	}
	rel, ok := relativoDentro(raiz, real)
	if !ok || rel == "." {
		return fmt.Errorf("worktree %q fora de %s: recusado", path, layout.Worktrees(dir))
	}
	lista, err := ListarWorktreesGit(repo)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(lista, func(g WorktreeGit) bool { return g.Path == real }) {
		return fmt.Errorf("%q não é um worktree registrado no git: recusado", path)
	}
	// A configuração do usuário não pode esconder arquivo não rastreado da conferência do git.
	args := []string{"-c", "status.showUntrackedFiles=normal", "worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	if _, err := layout.Git(repo, append(args, real)...); err != nil {
		return fmt.Errorf("remover worktree: %w", err)
	}
	if partes := strings.Split(filepath.ToSlash(rel), "/"); len(partes) == 2 {
		// Melhor esforço: a branch pode não existir e a pasta do job só sai quando vazia.
		_, _ = layout.Git(repo, "branch", "-D", "forge/"+partes[0]+"-"+partes[1])
		_ = os.Remove(filepath.Dir(real))
	}
	return nil
}

// relativoDentro devolve o caminho de alvo relativo a base e se alvo está em base (ou é a própria).
func relativoDentro(base, alvo string) (string, bool) {
	rel, err := filepath.Rel(base, alvo)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

// confirmarDentroDeWorktrees recusa um caminho cujo pai, depois de resolver links simbólicos, saia
// de .forge/runtime/worktrees (ou cuja raiz saia do repositório), e um caminho que já seja link.
func confirmarDentroDeWorktrees(dir, path string) error {
	repo, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	raiz, err := filepath.EvalSymlinks(layout.Worktrees(dir))
	if err != nil {
		return err
	}
	pai, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return err
	}
	_, raizNoRepo := relativoDentro(repo, raiz)
	_, paiNaRaiz := relativoDentro(raiz, pai)
	if !raizNoRepo || !paiNaRaiz {
		return fmt.Errorf("caminho de worktree %q sai de %s: recusado", path, layout.Worktrees(dir))
	}
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("caminho de worktree %q é link simbólico: recusado", path)
	}
	return nil
}
