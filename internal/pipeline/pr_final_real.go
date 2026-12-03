package pipeline

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Ganchos reais do PR final (feat-126-10).

const prazoGateLocal = 10 * time.Minute

// ExecutarGate roda `<exe> gate ...` em dir e devolve o código de saída; o erro só vale quando o
// processo nem chegou a rodar. Injetável nos testes (TST-04).
type ExecutarGate func(dir, exe string, args []string) (int, error)

func executarGateReal(dir, exe string, args []string) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), prazoGateLocal)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), nil
	}
	if err != nil {
		return -1, err
	}
	return 0, nil
}

// ChecagemLocalReal confere o HEAD informado pelo GitHub numa worktree descartável: busca o commit,
// cria a worktree solta nele, roda o `forge gate --mode bloqueio` (o próprio binário) e remove a
// worktree. Verde só com saída 0; qualquer falha de execução é não verde (falha fechada).
func ChecagemLocalReal(git GitReal, principal string, exe func() (string, error), run ExecutarGate) func(dir, iniciativa, head string) (bool, error) {
	if exe == nil {
		exe = os.Executable
	}
	if run == nil {
		run = executarGateReal
	}
	return func(_, iniciativa, head string) (bool, error) {
		if len(head) < 40 || !hexaSHA.MatchString(head) {
			return false, errors.New("HEAD inválido")
		}
		integ, err := BranchDeIntegracao(iniciativa)
		if err != nil {
			return false, err
		}
		bin, err := exe()
		if err != nil {
			return false, fmt.Errorf("achar o binário do forge: %w", err)
		}
		if _, _, err := git.run(nil, "fetch", "--quiet", "--no-write-fetch-head", "origin", head); err != nil {
			return false, err
		}
		tmp, err := os.MkdirTemp("", "forge-pr-final-")
		if err != nil {
			return false, err
		}
		defer os.RemoveAll(tmp)
		wt := filepath.Join(tmp, "wt")
		if _, _, err := git.run(nil, "worktree", "add", "--detach", wt, head); err != nil {
			return false, err
		}
		defer func() { _, _, _ = git.run(nil, "worktree", "remove", "--force", wt) }()
		code, err := run(wt, bin, []string{"gate", "--mode", "bloqueio", "--dir", wt, "--branch", integ, "--base", "origin/" + principal})
		if err != nil {
			return false, fmt.Errorf("rodar o gate: %w", err)
		}
		return code == 0, nil
	}
}

// AbrirFixReal enfileira ao Builder um job `pr_rework` do PR final, com feedback de texto fixo
// (motivo e HEAD). O id é `<motivo>-<head>`: o mesmo pedido não duplica o job.
func AbrirFixReal(principal string, ad vcs.Adaptador) func(dir, iniciativa string, f FixDoPRFinal) error {
	return func(dir, iniciativa string, f FixDoPRFinal) error {
		if f.Motivo != "violacao" && f.Motivo != "ci" {
			return fmt.Errorf("motivo de fix %q desconhecido", LimparTextoDelegacao(f.Motivo, 20))
		}
		cfg, _, err := config.LoadForgeConfig(dir)
		if err != nil {
			return err
		}
		job, err := jobDoPRFinal(dir, cfg, principal, ad, iniciativa, f.PR, f.HeadSHA, f.Motivo+"-"+f.HeadSHA)
		if err != nil {
			return err
		}
		job.Type = bus.TypePRRework
		job.Priority = bus.PriorityHigh
		job.Title = "Fix do PR final de " + iniciativa
		job.ReworkFeedback = []bus.Feedback{{
			Rule:        "pr-final",
			Description: "O PR final tem " + f.Motivo + " no HEAD " + curtoSHA(f.HeadSHA) + ".",
			Fix:         "Corrija na branch da integração e empurre; o parecer do HEAD novo é refeito.",
		}}
		_, _, err = bus.Enqueue(dir, layout.RoleBuilder, job, time.Now())
		return err
	}
}

// jobDoPRFinal monta o job base do PR final: o PR com número e URL (lidos do VCS, nunca inventados), a
// integração como branch, e o HEAD pedido.
func jobDoPRFinal(dir string, cfg config.ForgeConfig, principal string, ad vcs.Adaptador, iniciativa string, pr int, head, id string) (bus.Job, error) {
	integ, err := BranchDeIntegracao(iniciativa)
	if err != nil {
		return bus.Job{}, err
	}
	aberto, err := ad.ProcurarPRAberto(dir, integ)
	if err != nil {
		return bus.Job{}, fmt.Errorf("procurar o PR final: %w", err)
	}
	if aberto == nil || aberto.Numero != pr || aberto.URL == "" {
		return bus.Job{}, fmt.Errorf("o PR final #%d não está aberto ou não tem URL", pr)
	}
	url := aberto.URL
	now := time.Now()
	job := goalJob(cfg, principal, iniciativa, "sdd/discovery/"+iniciativa+"/plan.md", nil, id, now)
	job.Type = bus.TypePRReview
	job.PR = bus.PR{Number: &pr, URL: &url, Branch: integ, BaseBranch: principal}
	job.HeadSHA = head
	return job, nil
}

// PedirRevisaoDoPRFinal enfileira o job de revisão do HEAD final. O id leva o HEAD (o mesmo HEAD não
// gera job duplicado; commit novo gera outro) e o job carrega o HEAD: o parecer fica preso a ele, não
// ao checkout do revisor. O revisor lê o diff do GitHub (`gh pr diff`), que é o do HEAD do PR.
func PedirRevisaoDoPRFinal(principal string, ad vcs.Adaptador) func(dir, iniciativa string, pr int, head string) error {
	return func(dir, iniciativa string, pr int, head string) error {
		cfg, _, err := config.LoadForgeConfig(dir)
		if err != nil {
			return err
		}
		job, err := jobDoPRFinal(dir, cfg, principal, ad, iniciativa, pr, head, "pr-final-"+iniciativa+"-"+curtoSHA(head))
		if err != nil {
			return err
		}
		job.Title = "PR final de " + iniciativa
		_, _, err = bus.Enqueue(dir, layout.RoleReviewer, job, time.Now())
		return err
	}
}
