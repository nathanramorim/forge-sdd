package pipeline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPersistVerdict_GravaLicaoNaRepeticao (fix-106-41a): o caminho do `forge bus review` grava a
// lição quando a assinatura já apareceu em outra feature; a primeira ocorrência não grava.
func TestPersistVerdict_GravaLicaoNaRepeticao(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery", "90-x"), 0o755))
	achado := harness.Retorno{
		Regra: "ARQ-01", Padrao: "dominio-em-cmd", Classificacao: harness.VereditoViolacao, Arquivo: "a.go", Linha: 1,
		Evidencia: "x", Explicacao: "Domínio dentro de cmd. Resto.", Correcao: "mover para internal",
	}
	v := harness.Parecer{Veredito: harness.VereditoViolacao, Resumo: "r", Achados: []harness.Retorno{achado}}
	licao := filepath.Join(dir, "sdd", "memory", "licoes", "ARQ-01.md")

	_, linhas, err := persistVerdict(dir, bus.Job{ID: "job-a-review", Feature: "feat-a", Initiative: "90-x"}, harness.PontoEntrega, v)
	require.NoError(t, err)
	assert.Empty(t, linhas, "primeira ocorrência não grava lição")
	assert.NoFileExists(t, licao)

	_, linhas, err = persistVerdict(dir, bus.Job{ID: "job-a-rework-2-review", Feature: "feat-a", Initiative: "90-x"}, harness.PontoEntrega, v)
	require.NoError(t, err)
	assert.Empty(t, linhas, "nova rodada da mesma feature não conta")

	_, linhas, err = persistVerdict(dir, bus.Job{ID: "job-b-review", Feature: "feat-b", Initiative: "90-x"}, harness.PontoEntrega, v)
	require.NoError(t, err)
	assert.Equal(t, []string{"lição gravada: sdd/memory/licoes/ARQ-01.md [ARQ-01/dominio-em-cmd]"}, linhas)
	data, err := os.ReadFile(licao)
	require.NoError(t, err)
	assert.Contains(t, string(data), "- Domínio dentro de cmd → mover para internal (sdd/discovery/90-x/verdicts/job-b-review.json) [ARQ-01/dominio-em-cmd]")
	assert.Nil(t, lerCopia(t, dir, "job-b-review").CandidateSkill, "na segunda feature não há candidate_skill")

	// feat-106-41b: na terceira feature o Go preenche o candidate_skill; o do agente é mantido
	gravado, _, err := persistVerdict(dir, bus.Job{ID: "job-c-review", Feature: "feat-c", Initiative: "90-x"}, harness.PontoEntrega, v)
	require.NoError(t, err)
	esperado := harness.CandidateSkill{Name: "reincidencia-arq-01-dominio-em-cmd", Reason: "DUP-05", ProposedPath: ".agents/skills/reincidencia-arq-01-dominio-em-cmd/SKILL.md"}
	require.NotNil(t, gravado.CandidateSkill)
	assert.Equal(t, esperado, *gravado.CandidateSkill)
	assert.Equal(t, esperado, *lerCopia(t, dir, "job-c-review").CandidateSkill)

	doAgente := harness.CandidateSkill{Name: "do-agente", Reason: "GOV-03", ProposedPath: ".agents/skills/do-agente/SKILL.md"}
	v.CandidateSkill = &doAgente
	gravado, _, err = persistVerdict(dir, bus.Job{ID: "job-d-review", Feature: "feat-d", Initiative: "90-x"}, harness.PontoEntrega, v)
	require.NoError(t, err)
	assert.Equal(t, doAgente, *gravado.CandidateSkill)
}

func lerCopia(t *testing.T, dir, job string) harness.Parecer {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "sdd", "discovery", "90-x", "verdicts", job+".json"))
	require.NoError(t, err)
	var p harness.Parecer
	require.NoError(t, json.Unmarshal(data, &p))
	return p
}
