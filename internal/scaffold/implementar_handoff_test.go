package scaffold

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

const implementarRel = ".agents/skills/sdd-build/references/implementar.md"

// TestImplementarSemConfirmacaoEntreTasks: o /implementar pergunta uma vez (handoff em multiSelect)
// e roda o selecionado em paralelo, sem confirmar entre uma task e outra (feat-104-19c).
func TestImplementarSemConfirmacaoEntreTasks(t *testing.T) {
	for _, raiz := range []string{renderAllAgents(t), filepath.Join("testdata", "golden"), raizRepositorio} {
		c := lerRel(t, raiz, implementarRel)
		for _, deve := range []string{
			"forge queue opcoes --json", "multiSelect", "feature inteira", "tasks soltas",
			"de 4 em 4", "bloqueada: espera X mesclada", "builder.max_parallel_tasks",
			"worktree isolado", "A seleção é a confirmação", "Não pergunte entre uma task e outra",
		} {
			assert.Contains(t, c, deve, raiz)
		}
		for _, proibido := range []string{"aguarde confirmação", "Para cada task", "Laço da fila", "forge queue next`"} {
			assert.NotContains(t, c, proibido, raiz)
		}
		// O comando depreciado da ADR-0021 não é o handoff do /implementar.
		assert.NotContains(t, c, "forge queue handoff", raiz)
	}
}
