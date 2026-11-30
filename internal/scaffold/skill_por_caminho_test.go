package scaffold

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const linhaACT = "3. **ACT:** leia o arquivo da skill em `.agents/skills/sdd-*` (sem a ferramenta Skill), só o do comando."

var instrucoesComSkill = []string{"CLAUDE.md", "GEMINI.md", "AGENTS.md", ".github/copilot-instructions.md"}

func cfgNomeLongo() config.Config {
	return config.Config{
		Project:    strings.Repeat("projeto-com-nome-bem-longo-", 2)[:50],
		Stack:      "typescript",
		DB:         "postgres",
		Lang:       "pt-BR",
		SddVersion: "4.0.0-beta",
		Agents:     []string{config.AgentClaude, config.AgentGemini, config.AgentCopilot, config.AgentOpenAI},
	}
}

func TestInstrucoesRaizMandamLerSkillPorCaminho(t *testing.T) {
	dir := t.TempDir()
	_, err := Run(cfgNomeLongo(), dir)
	require.NoError(t, err)
	for _, rel := range instrucoesComSkill {
		c := lerRel(t, dir, rel)
		assert.Contains(t, strings.Split(c, "\n"), linhaACT, rel)
		assert.LessOrEqual(t, len(c), maxInstructionBytes, rel)
	}
}

func TestUpdateLevaLeituraPorCaminho(t *testing.T) {
	const antiga = "3. **ACT:** siga a skill da estação em `.agents/skills/sdd-*`, só a do comando."
	cfg := cfgInstrucao()

	t.Run("com marcador recebe a linha", func(t *testing.T) {
		dir := t.TempDir()
		_, err := Run(cfg, dir)
		require.NoError(t, err)
		for _, rel := range instrucoesComSkill {
			velho := strings.Replace(lerRel(t, dir, rel), linhaACT, antiga, 1)
			require.Contains(t, velho, antiga, rel)
			escreverRel(t, dir, rel, velho)
		}
		_, err = Run(cfg, dir)
		require.NoError(t, err)
		for _, rel := range instrucoesComSkill {
			c := lerRel(t, dir, rel)
			assert.Contains(t, c, linhaACT, rel)
			assert.NotContains(t, c, antiga, rel)
		}
	})

	t.Run("do usuario fica intacto e o novo traz a linha", func(t *testing.T) {
		dir := t.TempDir()
		_, err := Run(cfg, dir)
		require.NoError(t, err)
		meu := "# meu arquivo\n" + antiga + "\n"
		for _, rel := range instrucoesComSkill {
			escreverRel(t, dir, rel, meu)
		}
		_, err = Run(cfg, dir)
		require.NoError(t, err)
		for _, rel := range instrucoesComSkill {
			assert.Equal(t, meu, lerRel(t, dir, rel), rel)
			assert.Contains(t, lerRel(t, dir, strings.TrimSuffix(rel, ".md")+".novo.md"), linhaACT, rel)
		}
	})
}

// O passo 1 do laço não casa com o padrão negativo; por isso o texto novo é conferido no projeto
// gerado, no golden e na cópia deste repositório.
func TestImplementarCitaSkillsPorCaminho(t *testing.T) {
	gerado := renderAllAgents(t)
	for _, raiz := range []string{gerado, filepath.Join("testdata", "golden"), filepath.Join("..", "..")} {
		c := lerRel(t, raiz, ".agents/skills/sdd-build/references/implementar.md")
		assert.Contains(t, c, "implemente conforme `.agents/skills/sdd-build/SKILL.md` (leia o arquivo, sem a ferramenta Skill).", raiz)
		assert.Contains(t, c, "(`.agents/skills/sdd-governanca/SKILL.md`: leia o arquivo, sem a ferramenta Skill)", raiz)
		assert.NotContains(t, c, "do `sdd-build`", raiz)
		assert.NotContains(t, c, "skill `sdd-governanca`", raiz)
	}
}

func TestSemSkillDeEstacaoCitadaPorNome(t *testing.T) {
	porNome := regexp.MustCompile("skill `sdd-[a-z]|[Ss]iga a skill")
	dir := renderAllAgents(t)
	lidos := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		data, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		lidos++
		assert.Empty(t, porNome.FindString(string(data)), path)
		return nil
	})
	require.NoError(t, err)
	require.NotZero(t, lidos)

	copiadas, err := filepath.Glob(filepath.Join(dir, ".claude", "skills", "sdd-*"))
	require.NoError(t, err)
	assert.Empty(t, copiadas)
}
