package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/gate"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPapelDelegadoCobreOCiclo: o papel delegado roda sem as instruções do projeto (131 D9), então a
// skill da Concepção e o roteiro do worker trazem o ciclo que o CLAUDE.md daria.
func TestPapelDelegadoCobreOCiclo(t *testing.T) {
	dir := t.TempDir()
	_, err := Run(config.Config{Project: "demo", Stack: "go", DB: "none", Lang: "pt-BR", SddVersion: "5.4.0-beta", Agents: []string{config.AgentCopilot}}, dir)
	require.NoError(t, err)
	read := func(rel string) string {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		require.NoError(t, err, rel)
		return string(b)
	}

	concepcao := read(".agents/skills/sdd-concepcao/SKILL.md")
	assert.LessOrEqual(t, len(concepcao), gate.MaxSkillBytes, "a skill cabe no orçamento")
	assert.Empty(t, faltasDoCiclo(concepcao), "a skill cobre o ciclo")
	regra1 := linhaQueComeca(concepcao, "1. **Início e leitura:**")
	assert.Contains(t, read(".agents/skills/sdd-build/references/worker-job.md"), "`main`", "o Builder delegado recebe o nunca em main")

	// A cópia do repositório recebe o mesmo acréscimo, mantém a prioridade da esteira e cabe no orçamento.
	repo, err := os.ReadFile(filepath.Join("..", "..", ".agents", "skills", "sdd-concepcao", "SKILL.md"))
	require.NoError(t, err)
	assert.LessOrEqual(t, len(repo), gate.MaxSkillBytes)
	assert.Empty(t, faltasDoCiclo(string(repo)))
	assert.Contains(t, string(repo), "Priorize esteira (`queued`/`review_pending`) antes de nova concepção")
	assert.Equal(t, strings.Replace(regra1, "nenhuma task viola a arquitetura.", "nenhuma task viola a arquitetura. Priorize esteira (`queued`/`review_pending`) antes de nova concepção.", 1),
		linhaQueComeca(string(repo), "1. **Início e leitura:**"))
}

// Negativo: a skill de antes da 131-03 (sem branch, status.md nem context7) é recusada, e a regra 1
// sem "antes de tudo" também.
func TestPapelDelegadoCobreOCiclo_SemCicloFalha(t *testing.T) {
	antiga := "1. **Início e leitura:** rode `forge brief` antes de tudo; se o estado for `rascunho`, proponha `/constitution`. `forge status` e `sdd/memory/lessons.md`. Carregue as ADRs (`sdd/spec/adr/`) e as rules aplicáveis (`.agents/rules/`).\n6. **Handoff:** Aprovação da spec com o Líder (`FLX-01`). Telemetria: `forge session record`.\n"
	assert.ElementsMatch(t, []string{"`main`", "`status.md` atualizado", "`context7`", "Uma branch por iniciativa"}, faltasDoCiclo(antiga))
	semBrief := strings.Replace(antiga, " antes de tudo", "", 1)
	assert.Contains(t, faltasDoCiclo(semBrief), "rode `forge brief` antes de tudo")
}

// faltasDoCiclo lista o que a skill da Concepção precisa citar e não cita; a regra 1 é conferida linha a linha.
func faltasDoCiclo(skill string) []string {
	var faltas []string
	regra1 := linhaQueComeca(skill, "1. **Início e leitura:**")
	for _, w := range []string{"rode `forge brief` antes de tudo", "`/constitution`", "`rascunho`", "`forge status`", "lessons.md", "`sdd/spec/adr/`", "`.agents/rules/`"} {
		if !strings.Contains(regra1, w) {
			faltas = append(faltas, w)
		}
	}
	for _, w := range []string{"`main`", "`status.md` atualizado", "`forge session record`", "`context7`", "Uma branch por iniciativa"} {
		if !strings.Contains(skill, w) {
			faltas = append(faltas, w)
		}
	}
	return faltas
}

func linhaQueComeca(s, prefixo string) string {
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, prefixo) {
			return l
		}
	}
	return ""
}
