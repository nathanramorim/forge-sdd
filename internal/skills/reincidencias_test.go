package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/harness"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const slugTeste = "reincidencia-arq-01-dominio-em-cmd"

// gravarParecer grava em sdd/discovery/90-x/verdicts/ um parecer da feature com o achado
// ARQ-01/dominio-em-cmd e a correção informada.
func gravarParecer(t *testing.T, dir, feature, correcao string) {
	t.Helper()
	pasta := filepath.Join(dir, "sdd", "discovery", "90-x", "verdicts")
	require.NoError(t, os.MkdirAll(pasta, 0o755))
	conteudo := fmt.Sprintf(`{"veredito":"violacao","resumo":"r","feature":%q,"achados":[{"regra":"ARQ-01","classificacao":"violacao",`+
		`"padrao":"dominio-em-cmd","correcao":%q}]}`, feature, correcao)
	require.NoError(t, os.WriteFile(filepath.Join(pasta, feature+".json"), []byte(conteudo), 0o644))
}

func skillGerada(t *testing.T, dir string) SkillInfo {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".agents", "skills", slugTeste, "SKILL.md"))
	require.NoError(t, err)
	return parseSkillFile(slugTeste, "", string(data))
}

func TestSkills_ReincidenciasPropoeNaTerceiraFeature(t *testing.T) {
	dir := t.TempDir()
	gravarParecer(t, dir, "feat-90-01", "mover para internal")
	gravarParecer(t, dir, "feat-90-02", "mover para internal")
	gravarParecer(t, dir, "feat-90-03", "extrair o domínio para internal/x")

	propostas, err := ProporReincidencias(dir, false)
	require.NoError(t, err)
	require.Len(t, propostas, 1)
	p := propostas[0]
	assert.Equal(t, slugTeste, p.Slug)
	assert.Equal(t, "ARQ-01/dominio-em-cmd", p.Assinatura)
	assert.Equal(t, []string{"feat-90-01", "feat-90-02", "feat-90-03"}, p.Features)
	assert.Equal(t, ".agents/skills/"+slugTeste+"/SKILL.md", p.Caminho)
	assert.True(t, p.Criada)

	sk := skillGerada(t, dir)
	assert.Equal(t, StatusProposed, sk.Status)
	assert.Equal(t, OriginAutoGovernance, sk.Origin)
	assert.Equal(t, "ARQ-01/dominio-em-cmd", sk.Assinatura)
	assert.Equal(t, "Evita `dominio-em-cmd` (`ARQ-01`), visto em 3 features", sk.Description)
	assert.Contains(t, sk.Body, "1. mover para internal (sdd/discovery/90-x/verdicts/feat-90-01.json)")
	assert.Contains(t, sk.Body, "2. extrair o domínio para internal/x (sdd/discovery/90-x/verdicts/feat-90-03.json)")
	assert.NotContains(t, sk.Body, "\n3. ", "correções repetidas entram uma vez")

	index, err := os.ReadFile(filepath.Join(dir, "sdd", "skills", "index.md"))
	require.NoError(t, err)
	assert.Contains(t, string(index), "| "+slugTeste+" | Evita `dominio-em-cmd` (`ARQ-01`), visto em 3 features | proposed |")
}

func TestSkills_ReincidenciasIdempotente(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"feat-90-01", "feat-90-02", "feat-90-03"} {
		gravarParecer(t, dir, f, "mover para internal")
	}
	_, err := ProporReincidencias(dir, false)
	require.NoError(t, err)
	antes, err := os.ReadFile(filepath.Join(dir, ".agents", "skills", slugTeste, "SKILL.md"))
	require.NoError(t, err)

	// a quarta feature não regrava a proposta pendente
	gravarParecer(t, dir, "feat-90-04", "outra correção")
	propostas, err := ProporReincidencias(dir, false)
	require.NoError(t, err)
	assert.Empty(t, propostas)
	depois, err := os.ReadFile(filepath.Join(dir, ".agents", "skills", slugTeste, "SKILL.md"))
	require.NoError(t, err)
	assert.Equal(t, string(antes), string(depois))

	// aprovada pelo dono, a assinatura continua sem nova proposta e a aprovação preserva a assinatura
	_, err = Approve(dir, slugTeste, []string{"nenhum"})
	require.NoError(t, err)
	assert.Equal(t, "ARQ-01/dominio-em-cmd", skillGerada(t, dir).Assinatura)
	propostas, err = ProporReincidencias(dir, false)
	require.NoError(t, err)
	assert.Empty(t, propostas)
}

// Pasta com o mesmo slug (manual, sem assinatura) não é sobrescrita.
func TestSkills_ReincidenciasNaoSobrescrevePastaExistente(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"feat-90-01", "feat-90-02", "feat-90-03"} {
		gravarParecer(t, dir, f, "mover para internal")
	}
	manual := filepath.Join(dir, ".agents", "skills", slugTeste, "SKILL.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(manual), 0o755))
	require.NoError(t, os.WriteFile(manual, []byte("manual\n"), 0o644))

	propostas, err := ProporReincidencias(dir, false)
	require.NoError(t, err)
	assert.Empty(t, propostas)
	data, err := os.ReadFile(manual)
	require.NoError(t, err)
	assert.Equal(t, "manual\n", string(data))
}

// TST-03: rodadas da mesma feature contam uma vez; 2 features não propõem nada.
func TestSkills_ReincidenciasDuasFeaturesNaoPropoe(t *testing.T) {
	dir := t.TempDir()
	gravarParecer(t, dir, "feat-90-01", "mover para internal")
	gravarParecer(t, dir, "feat-90-02", "mover para internal")
	historico := filepath.Join(dir, "sdd", "discovery", "90-x", "verdicts", "historico")
	require.NoError(t, os.MkdirAll(historico, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(historico, "feat-90-02-r1.json"),
		[]byte(`{"veredito":"violacao","resumo":"r","feature":"feat-90-02","achados":[{"regra":"ARQ-01","classificacao":"violacao","padrao":"dominio-em-cmd"}]}`), 0o644))

	for _, dry := range []bool{true, false} {
		propostas, err := ProporReincidencias(dir, dry)
		require.NoError(t, err)
		assert.Empty(t, propostas)
	}
	pastas, err := filepath.Glob(filepath.Join(dir, ".agents", "skills", "reincidencia-*"))
	require.NoError(t, err)
	assert.Empty(t, pastas)
	assert.NoFileExists(t, filepath.Join(dir, "sdd", "skills", "index.md"))
}

// TST-03: a proposta nunca nasce aprovada nem sincroniza adaptador; dry-run não grava.
func TestSkills_ReincidenciasNaoAprova(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"feat-90-01", "feat-90-02", "feat-90-03"} {
		gravarParecer(t, dir, f, "mover para internal")
	}
	propostas, err := ProporReincidencias(dir, true)
	require.NoError(t, err)
	require.Len(t, propostas, 1)
	assert.False(t, propostas[0].Criada)
	assert.NoDirExists(t, filepath.Join(dir, ".agents", "skills", slugTeste), "dry-run não grava")

	_, err = ProporReincidencias(dir, false)
	require.NoError(t, err)
	assert.Equal(t, StatusProposed, skillGerada(t, dir).Status)
	for _, adaptador := range []string{".claude", ".gemini"} {
		assert.NoDirExists(t, filepath.Join(dir, adaptador, "skills", slugTeste), "nenhum adaptador sincronizado")
	}
	synced, err := Sync(dir, nil)
	require.NoError(t, err)
	assert.Empty(t, synced, "proposed não é sincronizada")
}

func TestSkills_ReincidenciasCandidatoDoParecer(t *testing.T) {
	dir := t.TempDir()
	gravarParecer(t, dir, "feat-90-01", "c")
	gravarParecer(t, dir, "feat-90-02", "c")
	achados := []harness.Retorno{
		{Regra: "COD-01", Classificacao: "violacao", Padrao: "outro"},
		{Regra: "ARQ-01", Classificacao: "violacao", Padrao: "dominio-em-cmd"},
	}

	c, err := CandidatoDoParecer(dir, "feat-90-03", achados)
	require.NoError(t, err)
	require.NotNil(t, c)
	assert.Equal(t, harness.CandidateSkill{Name: slugTeste, Reason: "DUP-05", ProposedPath: ".agents/skills/" + slugTeste + "/SKILL.md"}, *c)

	// negativos: rodada de feature já contada, feature vazia, achado conforme
	for nome, caso := range map[string]struct {
		feature string
		achados []harness.Retorno
	}{
		"mesma feature": {"feat-90-02", achados},
		"sem feature":   {"", achados},
		"conforme":      {"feat-90-03", []harness.Retorno{{Regra: "ARQ-01", Classificacao: "conforme", Padrao: "dominio-em-cmd"}}},
	} {
		c, err := CandidatoDoParecer(dir, caso.feature, caso.achados)
		require.NoError(t, err, nome)
		assert.Nil(t, c, nome)
	}

	// assinatura com skill aprovada não vira candidato
	gravarParecer(t, dir, "feat-90-03", "c")
	_, err = ProporReincidencias(dir, false)
	require.NoError(t, err)
	_, err = Approve(dir, slugTeste, []string{"nenhum"})
	require.NoError(t, err)
	c, err = CandidatoDoParecer(dir, "feat-90-04", achados)
	require.NoError(t, err)
	assert.Nil(t, c)
}
