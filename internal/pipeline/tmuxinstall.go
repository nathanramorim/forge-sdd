package pipeline

import (
	"errors"
	"fmt"
	"io"

	"github.com/forge-sdd/cli/internal/config"
)

// TerminalPrompt é o que a decisão do terminal precisa; injetável nos testes.
type TerminalPrompt struct {
	Env LaunchEnv
}

// TerminalDecision é onde as sessões abrem. Auto vale false só quando as sessões vão abrir no tmux
// pedido; nas janelas do sistema (inclusive com o tmux pedido e ausente) vale true.
type TerminalDecision struct {
	Terminal string
	Auto     bool
}

// DecideTerminal resolve o terminal (ResolveTerminal). O tmux é opção (ADR-0024): pedido e ausente,
// segue em janelas do sistema, sem erro, aviso ou dica de instalação.
func DecideTerminal(flag string, cfg config.ForgeConfig, p TerminalPrompt) (TerminalDecision, error) {
	term, err := ResolveTerminal(flag, cfg, p.Env)
	if err != nil {
		return TerminalDecision{}, err
	}
	return TerminalDecision{Terminal: term, Auto: term != config.TerminalTmux}, nil
}

// TmuxAttachError diz que a sessão tmux foi criada e está de pé, mas não deu para conectar a ela.
// Não é motivo de contingência: abrir janelas do sistema duplicaria os agentes.
type TmuxAttachError struct {
	Session string
	Err     error
}

func (e *TmuxAttachError) Error() string {
	return fmt.Sprintf("a sessão %s está pronta, mas não consegui conectar a ela (%v; sem terminal interativo?). Rode: tmux attach -t =%s", e.Session, e.Err, e.Session)
}

func (e *TmuxAttachError) Unwrap() error { return e.Err }

// LaunchTerminalTmux abre o tmux e, em `auto`, cai para a contingência (fallback) quando o tmux não
// consegue montar a sessão: LaunchTmux já desfez o que criou, então o motivo vai para warn e as
// janelas do sistema abrem. `tmux` explícito mantém o erro, e falha só de conexão nunca cai.
func LaunchTerminalTmux(plan *TmuxPlan, r TmuxRunner, auto bool, warn io.Writer, fallback func() error) (created, fellBack bool, err error) {
	created, err = LaunchTmux(plan, r)
	if err == nil {
		return created, false, nil
	}
	var attachErr *TmuxAttachError
	if !auto || fallback == nil || errors.As(err, &attachErr) {
		return created, false, err
	}
	if warn != nil {
		fmt.Fprintf(warn, "O tmux não conseguiu abrir as sessões (%v). Abrindo em janelas do sistema.\n", err)
	}
	return false, true, fallback()
}
