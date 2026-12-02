package pipeline

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// Rota diz quem atende uma intenção do dono no chat: papel, modo, isolamento e portão.
// A tabela é dado validável (ADR-0004: o Go decide a rota; o modelo decide o briefing).
type Rota struct {
	Intencao   string `json:"intencao"`
	Papel      string `json:"papel"`      // agente em .claude/agents ou "orquestrador"
	Modo       string `json:"modo"`       // novo | retomar-em-ajuste | sempre-novo
	Isolamento string `json:"isolamento"` // worktree-da-spec | worktree-da-feature | somente-leitura | nenhum
	Portao     string `json:"portao"`     // verificar-spec | verificar-entrega | dry-run | nenhum
	// Termina diz onde a rota acaba. Na spec, quem aprova é o dono ao mesclar o PR
	// (ADR-0035 D-8): a rota nunca mescla nem pede [Seguir].
	Termina string `json:"termina"`
}

const (
	// PapelOrquestrador é o próprio chat: a rota não delega.
	PapelOrquestrador = "orquestrador"
	// TerminaMergeDono marca a rota de spec: PR em draft, Conferência 1 e o merge do dono.
	TerminaMergeDono = "pr-draft-e-merge-do-dono"
)

// ErrIntencaoDesconhecida marca a intenção fora da tabela: nada é inferido nem executado.
var ErrIntencaoDesconhecida = errors.New("intenção fora da tabela de roteamento")

// Rotas é a tabela de roteamento. Nenhum texto vindo de entrada do usuário entra aqui (SEG-01).
var Rotas = []Rota{
	{"discovery", "pm-architect", "novo", "worktree-da-spec", "verificar-spec", TerminaMergeDono},
	{"conferencia-spec", "reviewer", "sempre-novo", "somente-leitura", "verificar-spec", TerminaMergeDono},
	{"implementar", "builder", "retomar-em-ajuste", "worktree-da-feature", "verificar-entrega", "pr-draft-da-feature"},
	{"conferencia-entrega", "governance", "sempre-novo", "somente-leitura", "verificar-entrega", "parecer"},
	{"corrigir", "builder", "retomar-em-ajuste", "worktree-da-feature", "verificar-entrega", "pr-draft-do-fix"},
	{"arquivar", "archivist", "novo", "nenhum", "dry-run", "arquivo-da-principal"},
	{"migrar", "migrator", "novo", "nenhum", "dry-run", "relatorio"},
	{"status", PapelOrquestrador, "novo", "nenhum", "nenhum", "resposta-no-chat"},
}

var nomePapelRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// Rotear devolve a rota da intenção, que precisa casar exatamente com a tabela. Papel que não
// seja o orquestrador precisa existir em agentesDir (.claude/agents/<papel>.md).
func Rotear(intencao, agentesDir string) (Rota, error) {
	for _, r := range Rotas {
		if r.Intencao != intencao {
			continue
		}
		if r.Papel == PapelOrquestrador {
			return r, nil
		}
		if !nomePapelRe.MatchString(r.Papel) {
			return Rota{}, fmt.Errorf("papel %q da rota %q é inválido", r.Papel, r.Intencao)
		}
		if _, err := os.Stat(filepath.Join(agentesDir, r.Papel+".md")); err != nil {
			return Rota{}, fmt.Errorf("papel %q da rota %q não existe em %s: %w", r.Papel, r.Intencao, agentesDir, err)
		}
		return r, nil
	}
	return Rota{}, fmt.Errorf("%w: %q", ErrIntencaoDesconhecida, intencao)
}

// Intencoes lista as intenções conhecidas, na ordem da tabela.
func Intencoes() []string {
	out := make([]string, 0, len(Rotas))
	for _, r := range Rotas {
		out = append(out, r.Intencao)
	}
	return out
}
