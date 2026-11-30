package scaffold

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const citacaoFlow = "Fluxo por feature em `sdd/FLOW.md`."

var instrucoesComStack = []string{"CLAUDE.md", "GEMINI.md", "AGENTS.md", ".github/copilot-instructions.md"}

const operacaoSkill = ".agents/skills/sdd-operacao/SKILL.md"

func TestScaffoldNaoCitaFlowAusente(t *testing.T) {
	dir := renderAllAgents(t)

	assert.NoFileExists(t, filepath.Join(dir, "sdd", "FLOW.md"))
	lidos := 0
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		rel, rerr := filepath.Rel(dir, path)
		if rerr != nil {
			return rerr
		}
		lidos++
		assert.NotContains(t, lerRel(t, dir, filepath.ToSlash(rel)), "FLOW.md", rel)
		return nil
	})
	require.NoError(t, err)
	require.NotZero(t, lidos)

	for _, rel := range instrucoesComStack {
		assert.Contains(t, strings.Split(lerRel(t, dir, rel), "\n"), "demo: stack go.", rel)
	}
	assert.Contains(t, lerRel(t, dir, "OPENAI.md"), "estão em `AGENTS.md`")
}

func TestUpdateRemoveCitacaoDoFlow(t *testing.T) {
	cfg := cfgInstrucao()
	const flowProprio = "# meu fluxo\r\nsem quebra final"
	arquivos := append([]string{"OPENAI.md", operacaoSkill}, instrucoesComStack...)

	// projetoCom grava o projeto gerado mais um sdd/FLOW.md escrito pelo usuário.
	projetoCom := func(t *testing.T) string {
		t.Helper()
		dir := t.TempDir()
		_, err := Run(cfg, dir)
		require.NoError(t, err)
		require.NoFileExists(t, filepath.Join(dir, "sdd", "FLOW.md"))
		escreverRel(t, dir, "sdd/FLOW.md", flowProprio)
		return dir
	}

	t.Run("com marcador perde a citacao", func(t *testing.T) {
		dir := projetoCom(t)
		for _, rel := range arquivos {
			escreverRel(t, dir, rel, lerRel(t, dir, rel)+citacaoFlow+"\n")
		}
		_, err := Run(cfg, dir)
		require.NoError(t, err)
		for _, rel := range arquivos {
			assert.NotContains(t, lerRel(t, dir, rel), "FLOW.md", rel)
		}
		assert.Equal(t, flowProprio, lerRel(t, dir, "sdd/FLOW.md"))
	})

	t.Run("do usuario fica intacto e o novo nao cita", func(t *testing.T) {
		dir := projetoCom(t)
		meu := "# meu arquivo\n" + citacaoFlow + "\n"
		instrucoesDoDono := append([]string{"OPENAI.md"}, instrucoesComStack...)
		for _, rel := range instrucoesDoDono {
			escreverRel(t, dir, rel, meu)
		}
		_, err := Run(cfg, dir)
		require.NoError(t, err)
		for _, rel := range instrucoesDoDono {
			assert.Equal(t, meu, lerRel(t, dir, rel), rel)
			assert.NotContains(t, lerRel(t, dir, strings.TrimSuffix(rel, ".md")+".novo.md"), "FLOW.md", rel)
		}
		assert.Equal(t, flowProprio, lerRel(t, dir, "sdd/FLOW.md"))
	})
}
