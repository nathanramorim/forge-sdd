package pipeline

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"syscall"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/monitor"
)

// ConferirVersaoDasJanelas lista os workers vivos do projeto e devolve os de outra versão (ou de
// origem "anterior", anteriores à 5.3.5) em relação a versao. Só lê: ps e tmux list-panes pelo
// runner, nada é encerrado (ARQ-05). A regra de "outra versão" é a do monitor (DUP-01).
func ConferirVersaoDasJanelas(dir, versao string, runner monitor.CommandRunner) ([]monitor.WorkerAtivo, error) {
	ativos, err := monitor.WorkersAtivos(dir, runner)
	if err != nil {
		return nil, err
	}
	return monitor.WorkersDeOutraVersao(ativos, versao), nil
}

// ErrJanelasDeOutraVersao é a recusa do forge up: há worker do projeto de outra versão e reconectar
// (ou abrir janelas novas ao lado dele) misturaria binários. A saída é forge up --reiniciar.
type ErrJanelasDeOutraVersao struct {
	Workers []monitor.WorkerAtivo
	Versao  string // versão deste binário
	Tmux    bool   // a sessão tmux do projeto existe
}

func (e *ErrJanelasDeOutraVersao) Error() string {
	alvo, acao := "o projeto já tem workers", "encerrá-los"
	if e.Tmux {
		alvo, acao = "a sessão forge já tem workers", "fechá-la"
	}
	return fmt.Sprintf("%s da %s; rode forge up --reiniciar para %s e abrir com a %s",
		alvo, versoesDosWorkers(e.Workers), acao, e.Versao)
}

// versoesDosWorkers junta as versões distintas, na ordem em que aparecem; origem "anterior" vira
// "versão anterior à 5.3.5".
func versoesDosWorkers(ws []monitor.WorkerAtivo) string {
	var vs []string
	visto := map[string]bool{}
	for _, w := range ws {
		v := w.Versao
		if w.Origem == monitor.OrigemAnterior || v == "" {
			v = "versão anterior à 5.3.5"
		}
		if !visto[v] {
			visto[v] = true
			vs = append(vs, v)
		}
	}
	return strings.Join(vs, ", ")
}

// FormatarWorkers descreve cada worker em uma linha: nome, PID, versão e origem.
func FormatarWorkers(ws []monitor.WorkerAtivo) string {
	var b strings.Builder
	for _, w := range ws {
		nome := w.Nome
		if nome == "" {
			nome = "worker"
		}
		versao := w.Versao
		if versao == "" {
			versao = "desconhecida"
		}
		fmt.Fprintf(&b, "  %s pid %d versão %s (%s)\n", nome, w.PID, versao, w.Origem)
	}
	return b.String()
}

// PlanoReinicio é o que o forge up --reiniciar fecha antes de abrir de novo: a sessão tmux do
// projeto (Kill, vazio se ela não existe) e o SIGTERM nos PIDs dos workers do projeto.
type PlanoReinicio struct {
	Kill []string
	PIDs []int
}

// PlanoDeReinicio monta o plano. A sessão é validada antes de virar alvo do kill-session (SEG-01) e
// vai com "=" para casar exato, nunca por prefixo com a sessão de outro projeto. Os PIDs são só os
// de ativos (monitor.WorkersAtivos do projeto): nenhum outro processo entra.
func PlanoDeReinicio(sessao string, sessaoExiste bool, ativos []monitor.WorkerAtivo) (PlanoReinicio, error) {
	var p PlanoReinicio
	if sessaoExiste {
		if !layout.IsValidTmuxSessionName(sessao) {
			return p, fmt.Errorf("nome de sessão tmux %q inválido", sessao)
		}
		p.Kill = []string{"tmux", "kill-session", "-t", "=" + sessao}
	}
	visto := map[int]bool{}
	for _, w := range ativos {
		if w.PID > 1 && !visto[w.PID] {
			visto[w.PID] = true
			p.PIDs = append(p.PIDs, w.PID)
		}
	}
	return p, nil
}

// Linhas descreve o plano para impressão (e para o --dry-run, que não executa nada).
func (p PlanoReinicio) Linhas() []string {
	var ls []string
	if len(p.Kill) > 0 {
		ls = append(ls, strings.Join(p.Kill, " "))
	}
	for _, pid := range p.PIDs {
		ls = append(ls, "kill -TERM "+strconv.Itoa(pid))
	}
	return ls
}

// Reiniciar executa o plano: kill-session pelo TmuxRunner (argv, SEG-03) e SIGTERM pelo Signaler
// (syscall) só nos PIDs do plano. Depois do kill-session, só recebe sinal quem o runner ainda lista
// como worker vivo do projeto e já estava no plano: o worker que saiu com a sessão não é sinalizado
// e um PID novo nunca entra. Devolve os PIDs sinalizados.
func Reiniciar(dir string, p PlanoReinicio, tmux TmuxRunner, runner monitor.CommandRunner, sinal monitor.Signaler) ([]int, error) {
	if sinal == nil {
		sinal = monitor.DefaultSignaler
	}
	alvos := p.PIDs
	if len(p.Kill) > 0 {
		if err := tmux.Run(p.Kill); err != nil {
			return nil, fmt.Errorf("tmux kill-session: %w", err)
		}
		if len(alvos) > 0 {
			ainda, err := monitor.WorkersAtivos(dir, runner)
			if err != nil {
				return nil, err
			}
			vivos := map[int]bool{}
			for _, w := range ainda {
				vivos[w.PID] = true
			}
			var restantes []int
			for _, pid := range alvos {
				if vivos[pid] {
					restantes = append(restantes, pid)
				}
			}
			alvos = restantes
		}
	}
	var sinalizados []int
	var errs []error
	for _, pid := range alvos {
		if err := sinal(pid, syscall.SIGTERM); err != nil {
			errs = append(errs, fmt.Errorf("SIGTERM no pid %d: %w", pid, err))
			continue
		}
		sinalizados = append(sinalizados, pid)
	}
	return sinalizados, errors.Join(errs...)
}

// ConferenciaUp é o resultado da conferência do forge up antes de reconectar ou abrir janelas.
type ConferenciaUp struct {
	Ativos   []monitor.WorkerAtivo // workers vivos do projeto
	Outros   []monitor.WorkerAtivo // os de outra versão ou anteriores à 5.3.5
	Reinicio PlanoReinicio         // preenchido só com reiniciar
	Aviso    string                // a conferência não rodou (sem ps, por exemplo); não bloqueia
}

// ConferirUp confere os workers do projeto contra versao. Sem reiniciar, worker de outra versão
// devolve *ErrJanelasDeOutraVersao (o up não reconecta nem abre ao lado dele). Com reiniciar, monta
// o plano de fechamento. Só lê; nada é executado aqui (ARQ-05).
func ConferirUp(dir, versao, sessao string, sessaoExiste, reiniciar bool, runner monitor.CommandRunner) (ConferenciaUp, error) {
	var c ConferenciaUp
	ativos, err := monitor.WorkersAtivos(dir, runner)
	if err != nil {
		c.Aviso = fmt.Sprintf("não consegui conferir a versão dos workers do projeto (%v)", err)
	}
	c.Ativos = ativos
	c.Outros = monitor.WorkersDeOutraVersao(ativos, versao)
	if !reiniciar {
		if len(c.Outros) > 0 {
			return c, &ErrJanelasDeOutraVersao{Workers: c.Outros, Versao: versao, Tmux: sessaoExiste}
		}
		return c, nil
	}
	c.Reinicio, err = PlanoDeReinicio(sessao, sessaoExiste, ativos)
	return c, err
}
