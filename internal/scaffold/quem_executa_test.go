package scaffold

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	linhaPLAN       = "2. **PLAN:** só pergunte em produto, gate humano ou ação irreversível; execute o resto."
	fraseCasaUnica  = "Nunca mande abrir outro terminal"
	raizRepositorio = "../.."
)

// instrucoesComPLAN são as instruções raiz geradas que trazem o passo PLAN do ciclo.
var instrucoesComPLAN = []string{
	"CLAUDE.md", "GEMINI.md", "AGENTS.md", ".github/copilot-instructions.md",
	".gemini/system_instructions.md", ".openai/system_instructions.md",
}

// instrucoesDoRepositorio são as cópias das instruções raiz versionadas neste repositório.
var instrucoesDoRepositorio = []string{
	"CLAUDE.md", "GEMINI.md", ".github/copilot-instructions.md", ".gemini/system_instructions.md",
}

func conferePLAN(t *testing.T, raiz, rel string) {
	t.Helper()
	c := lerRel(t, raiz, rel)
	assert.Contains(t, strings.Split(c, "\n"), linhaPLAN, rel)
	assert.NotContains(t, c, "aguarde confirmação", rel)
	assert.NotContains(t, c, "pergunte se vai para um subagente", rel)
	assert.NotContains(t, c, "o detalhe vai para as skills", rel)
}

func TestInstrucoesRaizPlanPerguntaSoNoNecessario(t *testing.T) {
	for _, cfg := range []struct {
		nome string
		dir  string
	}{{"curto", renderAllAgents(t)}, {"longo", renderNomeLongo(t)}} {
		for _, rel := range instrucoesComPLAN {
			conferePLAN(t, cfg.dir, rel)
		}
	}
	for _, rel := range instrucoesDoRepositorio {
		conferePLAN(t, raizRepositorio, rel)
	}
}

func renderNomeLongo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	_, err := Run(cfgNomeLongo(), dir)
	require.NoError(t, err)
	return dir
}

// comFraseForaDaRule percorre raiz e devolve os arquivos que repetem a regra "Quem executa".
func comFraseForaDaRule(t *testing.T, raiz string) (fora []string, naRule bool) {
	t.Helper()
	require.NoError(t, filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		if !strings.Contains(string(b), fraseCasaUnica) {
			return nil
		}
		rel, rerr := filepath.Rel(raiz, p)
		if rerr != nil {
			return rerr
		}
		if filepath.ToSlash(rel) == regraRel {
			naRule = true
			return nil
		}
		fora = append(fora, filepath.ToSlash(rel))
		return nil
	}))
	return fora, naRule
}

func TestRegraQuemExecutaTemCasaUnica(t *testing.T) {
	fora, naRule := comFraseForaDaRule(t, renderAllAgents(t))
	assert.True(t, naRule, "a rule de fluxo é a casa da regra Quem executa")
	assert.Empty(t, fora, "a regra Quem executa só mora em %s (DUP-01)", regraRel)

	for _, sub := range []string{".agents/skills", ".claude/agents", ".claude/commands"} {
		f, _ := comFraseForaDaRule(t, filepath.Join(raizRepositorio, filepath.FromSlash(sub)))
		assert.Empty(t, f, sub)
	}
	for _, rel := range instrucoesDoRepositorio {
		assert.NotContains(t, lerRel(t, raizRepositorio, rel), fraseCasaUnica, rel)
	}
	assert.Contains(t, lerRel(t, raizRepositorio, regraRel), fraseCasaUnica)
}

func TestComFraseForaDaRuleApontaCopia(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{".agents/rules", ".agents/skills/sdd-build"} {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, filepath.FromSlash(sub)), 0o755))
	}
	escreverRel(t, dir, regraRel, fraseCasaUnica+"\n")
	escreverRel(t, dir, ".agents/skills/sdd-build/SKILL.md", "texto\n"+fraseCasaUnica+" nem rodar algo.\n")
	fora, naRule := comFraseForaDaRule(t, dir)
	assert.True(t, naRule)
	assert.Equal(t, []string{".agents/skills/sdd-build/SKILL.md"}, fora)
}

// linhaQuemExecuta devolve a linha da regra na rule de fluxo, ou "" se ela não existir.
func linhaQuemExecuta(rule string) string {
	for _, l := range strings.Split(rule, "\n") {
		if strings.HasPrefix(l, "**Quem executa:**") {
			return l
		}
	}
	return ""
}

// gatesHumanosFaltando lista os gates que a linha deixa de devolver ao humano.
func gatesHumanosFaltando(linha string) []string {
	devolve, _, _ := strings.Cut(linha, "O resto ele executa")
	var faltam []string
	for _, g := range []string{"Aprovação da spec", "[Seguir]", "[Continuar]", "merge", "`gh pr ready`", "`gh auth login`", "decisão de produto", "ação irreversível"} {
		if !strings.Contains(devolve, g) {
			faltam = append(faltam, g)
		}
	}
	return faltam
}

func TestRegraQuemExecutaPreservaGatesHumanos(t *testing.T) {
	for _, raiz := range []string{renderAllAgents(t), filepath.Join("testdata", "golden"), raizRepositorio} {
		linha := linhaQuemExecuta(lerRel(t, raiz, regraRel))
		require.NotEmpty(t, linha, raiz)
		assert.Empty(t, gatesHumanosFaltando(linha), raiz)
	}

	semMerge := "**Quem executa:** o agente só devolve ao humano: Aprovação da spec, [Seguir], [Continuar] e `gh auth login`. O resto ele executa: merge e `gh pr ready`."
	assert.ElementsMatch(t, []string{"merge", "`gh pr ready`", "decisão de produto", "ação irreversível"}, gatesHumanosFaltando(semMerge))
	assert.Empty(t, linhaQuemExecuta("**Modo de trabalho:** Só ofereça workers se a pessoa pedir."))
}
