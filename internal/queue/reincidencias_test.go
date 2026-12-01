package queue

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const skillReincidencia = "reincidencia-arq-01-dominio-em-cmd"

// pareceresDeOutrasFeatures grava em verdicts/ os pareceres de duas outras features com a
// assinatura ARQ-01/dominio-em-cmd: o registro seguinte é a terceira feature.
func pareceresDeOutrasFeatures(t *testing.T, dir string) {
	t.Helper()
	for _, f := range []string{"feat-80-01", "feat-80-02"} {
		testutil.WriteFile(t, dir, baseTeste+"/verdicts/fila-entrega-"+f+"-aaaaaaaaaaaa.json",
			`{"veredito":"violacao","resumo":"r","feature":"`+f+`","achados":[`+achadoComPadrao+`]}`)
	}
}

// TestRevisar_FimDeOndaRodaPropostas (feat-106-41b): o registro que deixa a fila sem item em voo
// propõe a skill da assinatura vista em 3 features e diz como o dono aprova.
func TestRevisar_FimDeOndaRodaPropostas(t *testing.T) {
	dir, head := repoRegistro(t)
	pareceresDeOutrasFeatures(t, dir)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(
		itemJSON("feat-90-01", StatusReviewPending, ""), itemJSON("feat-90-00", StatusApproved, "")))

	res, err := Revisar(dir, "feat-90-01", parecerComPadrao(), opcoes(head, ""))
	require.NoError(t, err)
	require.Len(t, res.Propostas, 1)
	assert.Contains(t, res.Propostas[0], ".agents/skills/"+skillReincidencia+"/SKILL.md [ARQ-01/dominio-em-cmd]")
	assert.Contains(t, res.Propostas[0], "forge skills approve "+skillReincidencia)
	skill, err := os.ReadFile(filepath.Join(dir, ".agents", "skills", skillReincidencia, "SKILL.md"))
	require.NoError(t, err)
	assert.Contains(t, string(skill), "status: proposed")
	assert.Contains(t, string(skill), "assinatura: ARQ-01/dominio-em-cmd")

	// o índice de skills na cópia de trabalho não bloqueia o próximo registro com --head
	testutil.Git(t, dir, "add", "sdd/skills/index.md")
	testutil.Git(t, dir, "commit", "-q", "-m", "indice")
	head = headDe(t, dir)
	testutil.WriteFile(t, dir, "sdd/skills/index.md", "mudou\n")
	res, err = Revisar(dir, "feat-90-01", parecerComPadrao(), opcoes(head, ""))
	require.NoError(t, err)
	assert.Empty(t, res.Propostas, "proposta pendente não se repete")
}

// TST-03: com outro item em construção (o in_progress da fila) ou aguardando revisão, o passo de
// fim de onda não roda.
func TestRevisar_ComItemEmVooNaoRodaPropostas(t *testing.T) {
	for _, status := range []string{StatusBuilding, StatusReviewPending} {
		t.Run(status, func(t *testing.T) {
			dir, head := repoRegistro(t)
			pareceresDeOutrasFeatures(t, dir)
			testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(
				itemJSON("feat-90-01", StatusReviewPending, ""), itemJSON("feat-90-02", status, "")))

			res, err := Revisar(dir, "feat-90-01", parecerComPadrao(), opcoes(head, ""))
			require.NoError(t, err)
			assert.Empty(t, res.Propostas)
			assert.NoDirExists(t, filepath.Join(dir, ".agents", "skills", skillReincidencia))
		})
	}
	// o próprio registro em duvida deixa a task em review_pending: ainda em voo
	dir, head := repoRegistro(t)
	pareceresDeOutrasFeatures(t, dir)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("feat-90-01", StatusReviewPending, "")))
	duvida := []byte(`{"veredito":"duvida","resumo":"r","achados":[` + strings.Replace(achadoComPadrao, `"violacao"`, `"duvida"`, 1) + `]}`)
	res, err := Revisar(dir, "feat-90-01", duvida, opcoes(head, ""))
	require.NoError(t, err)
	assert.Empty(t, res.Propostas)
	assert.NoDirExists(t, filepath.Join(dir, ".agents", "skills", skillReincidencia))
}

// TestRevisar_PreencheCandidateSkillNaTerceiraFeature (feat-106-41b): o Go preenche o
// candidate_skill do parecer gravado (verdicts/ e fila) quando a assinatura chega a 3 features.
func TestRevisar_PreencheCandidateSkillNaTerceiraFeature(t *testing.T) {
	dir, head := repoRegistro(t)
	pareceresDeOutrasFeatures(t, dir)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(
		itemJSON("feat-90-01", StatusReviewPending, ""), itemJSON("feat-90-02", StatusBuilding, "")))

	res, err := Revisar(dir, "feat-90-01", parecerComPadrao(), opcoes(head, ""))
	require.NoError(t, err)
	esperado := CandidateSkill{Name: skillReincidencia, Reason: "DUP-05", ProposedPath: ".agents/skills/" + skillReincidencia + "/SKILL.md"}
	require.NotNil(t, res.Parecer.CandidateSkill)
	assert.Equal(t, esperado, *res.Parecer.CandidateSkill)
	gravado := lerVeredito(t, res.Arquivo)
	require.NotNil(t, gravado.CandidateSkill)
	assert.Equal(t, esperado, *gravado.CandidateSkill)
	item := itemDaFila(t, dir, "feat-90-01")
	require.NotNil(t, item.GovernanceVerdict.CandidateSkill)
	assert.Equal(t, esperado, *item.GovernanceVerdict.CandidateSkill)

	// negativo: na segunda feature (fora da fila, um só parecer anterior) não preenche
	dir2, head2 := repoRegistro(t)
	testutil.WriteFile(t, dir2, baseTeste+"/verdicts/fila-entrega-feat-80-01-aaaaaaaaaaaa.json",
		`{"veredito":"violacao","resumo":"r","feature":"feat-80-01","achados":[`+achadoComPadrao+`]}`)
	fora, err := RegistrarForaDaFila(dir2, "fix-90-01", parecerComPadrao(), opcoes(head2, "entrega"))
	require.NoError(t, err)
	assert.Nil(t, fora.Parecer.CandidateSkill)
	assert.Nil(t, lerVeredito(t, fora.Arquivo).CandidateSkill)
	// a terceira feature fora da fila preenche
	fora, err = RegistrarForaDaFila(dir2, "fix-90-02", parecerComPadrao(), opcoes(head2, "entrega"))
	require.NoError(t, err)
	require.NotNil(t, fora.Parecer.CandidateSkill)
	assert.Equal(t, skillReincidencia, lerVeredito(t, fora.Arquivo).CandidateSkill.Name)
}

// TestRevisar_CandidateSkillDoAgenteMantido: o candidate_skill vindo do agente não é trocado.
func TestRevisar_CandidateSkillDoAgenteMantido(t *testing.T) {
	dir, head := repoRegistro(t)
	pareceresDeOutrasFeatures(t, dir)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(
		itemJSON("feat-90-01", StatusReviewPending, ""), itemJSON("feat-90-02", StatusBuilding, "")))
	doAgente := CandidateSkill{Name: "skill-do-agente", Reason: "GOV-03", ProposedPath: ".agents/skills/skill-do-agente/SKILL.md"}
	parecer := []byte(`{"veredito":"violacao","resumo":"r","achados":[` + achadoComPadrao + `],` +
		`"candidate_skill":{"name":"skill-do-agente","reason":"GOV-03","proposed_path":".agents/skills/skill-do-agente/SKILL.md"}}`)

	res, err := Revisar(dir, "feat-90-01", parecer, opcoes(head, ""))
	require.NoError(t, err)
	require.NotNil(t, res.Parecer.CandidateSkill)
	assert.Equal(t, doAgente, *res.Parecer.CandidateSkill)
	assert.Equal(t, doAgente, *lerVeredito(t, res.Arquivo).CandidateSkill)
}
