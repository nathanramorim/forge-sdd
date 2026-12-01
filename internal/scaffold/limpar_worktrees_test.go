package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// adaptadorLimparWorktrees é o slash command /limpar-worktrees de cada agente com adaptador próprio.
var adaptadorLimparWorktrees = map[string]string{
	config.AgentClaude:  filepath.Join(".claude", "commands", "limpar-worktrees.md"),
	config.AgentGemini:  filepath.Join(".gemini", "prompts", "limpar-worktrees.prompt.md"),
	config.AgentCopilot: filepath.Join(".github", "prompts", "limpar-worktrees.prompt.md"),
}

func renderComAgentes(t *testing.T, agents ...string) string {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Config{Project: "demo", Stack: "go", DB: "none", Lang: "pt-BR", SddVersion: "4.0.0-beta", Agents: agents}
	_, err := Run(cfg, dir)
	require.NoError(t, err)
	return dir
}

func TestScaffoldGeraLimparWorktrees(t *testing.T) {
	ref := filepath.Join(".agents", "skills", "sdd-operacao", "references", "limpar-worktrees.md")

	t.Run("cada agente ativo recebe o comando e a referência", func(t *testing.T) {
		dir := renderAllAgents(t)
		for agent, rel := range adaptadorLimparWorktrees {
			b, err := os.ReadFile(filepath.Join(dir, rel))
			require.NoError(t, err, agent)
			assert.Contains(t, string(b), "references/limpar-worktrees.md", agent)
		}
		b, err := os.ReadFile(filepath.Join(dir, ref))
		require.NoError(t, err)
		s := string(b)
		assert.Contains(t, s, "forge pipeline worktree gc --dry-run")
		assert.Contains(t, s, "gc --remover <entrada>")
		assert.Contains(t, s, "AskUserQuestion")
		assert.Contains(t, s, "multiSelect")
		assert.Contains(t, s, "[pode remover]")
	})

	t.Run("a referência nunca manda rodar o gc sem dry-run nem remover", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join(renderAllAgents(t), ref))
		require.NoError(t, err)
		for _, l := range strings.Split(string(b), "\n") {
			if strings.Contains(l, "forge pipeline worktree gc") {
				ok := strings.Contains(l, "--dry-run") || strings.Contains(l, "--remover")
				assert.True(t, ok, "linha manda rodar gc sem --dry-run nem --remover: %s", l)
			}
		}
	})

	t.Run("agente desligado não recebe o adaptador", func(t *testing.T) {
		dir := renderComAgentes(t, config.AgentClaude)
		assert.FileExists(t, filepath.Join(dir, adaptadorLimparWorktrees[config.AgentClaude]))
		assert.FileExists(t, filepath.Join(dir, ref))
		assert.NoFileExists(t, filepath.Join(dir, adaptadorLimparWorktrees[config.AgentGemini]))
		assert.NoFileExists(t, filepath.Join(dir, adaptadorLimparWorktrees[config.AgentCopilot]))
	})
}
