package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/licoes"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ctxLicoesProjeto monta um projeto com a task 70-01: a spec cita ARQ-01 e a fila acrescenta TST-01;
// SEG-04 existe na Constituição, mas a task não o cita.
func ctxLicoesProjeto(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", "- **ARQ-01:** Fronteiras.\n- **TST-01:** Executável.\n- **SEG-04:** Sem segredos.\n")
	testutil.WriteFile(t, dir, ".agents/skills/sdd-build/SKILL.md", "---\nname: sdd-build\nstatus: approved\nscope: core\n---\n")
	testutil.WriteFile(t, dir, "sdd/discovery/70-x/features/feat-70-01.md", "# Spec\nCita ARQ-01.\n")
	testutil.WriteFile(t, dir, "sdd/.queue/queue.json", `{"items":[{"task_id":"70-01","spec_path":"sdd/discovery/70-x/features/feat-70-01.md","status":"queued","rules":["TST-01"]}]}`)
	return dir
}

// secaoLicoes recorta a seção de lições da saída do forge context ("" se ela não existe).
func secaoLicoes(t *testing.T, out string) string {
	t.Helper()
	ini := strings.Index(out, "## Lições das regras")
	if ini < 0 {
		return ""
	}
	fim := strings.Index(out, "\n## Skills a carregar")
	require.Greater(t, fim, ini, "a seção de lições vem antes das skills")
	return out[ini:fim]
}

func TestContext_TrazLicoesDasRegrasDaTask(t *testing.T) {
	dir := ctxLicoesProjeto(t)
	_, err := licoes.AppendRuleLesson(dir, "ARQ-01", "cmd com regra de negócio", "mover para internal", "fix-1")
	require.NoError(t, err)
	_, err = licoes.AppendRuleLesson(dir, "ARQ-01", "internal importando cmd", "inverter a dependência", "fix-2")
	require.NoError(t, err)
	_, err = licoes.AppendRuleLesson(dir, "TST-01", "critério sem comando", "escrever o go test", "")
	require.NoError(t, err)

	out, err := runRoot(t, "context", "70-01", "--dir", dir)
	require.NoError(t, err)

	secao := secaoLicoes(t, out)
	require.NotEmpty(t, secao, out)
	assert.Contains(t, secao, "lições: 2 de ARQ-01")
	assert.Contains(t, secao, "lições: 1 de TST-01", "os IDs vindos da fila também trazem lições")
	nova := strings.Index(secao, "internal importando cmd")
	velha := strings.Index(secao, "cmd com regra de negócio")
	require.GreaterOrEqual(t, nova, 0)
	require.GreaterOrEqual(t, velha, 0)
	assert.Less(t, nova, velha, "a mais recente vem primeiro")
	assert.Less(t, strings.Index(out, "## Rules a carregar"), strings.Index(out, "## Lições das regras"), "lições depois das rules")
}

func TestContext_LicoesRespeitam1KB(t *testing.T) {
	dir := ctxLicoesProjeto(t)
	var arq, tst strings.Builder
	arq.WriteString("# Lições Aprendidas — ARQ-01\n\n")
	tst.WriteString("# Lições Aprendidas — TST-01\n\n")
	for i := 0; i < 15; i++ {
		fmt.Fprintf(&arq, "- arq lição %02d %s → corrigir\n", i, strings.Repeat("x", 100))
		fmt.Fprintf(&tst, "- tst lição %02d %s → corrigir\n", i, strings.Repeat("y", 100))
	}
	testutil.WriteFile(t, dir, "sdd/memory/licoes/ARQ-01.md", arq.String())
	testutil.WriteFile(t, dir, "sdd/memory/licoes/TST-01.md", tst.String())

	out, err := runRoot(t, "context", "70-01", "--dir", dir)
	require.NoError(t, err)
	secao := secaoLicoes(t, out)
	require.NotEmpty(t, secao, out)
	assert.LessOrEqual(t, len(secao), gate.MaxLicoesBytes, "a seção de lições passou de 1 KB")
	assert.Contains(t, secao, "arq lição 00", "a mais recente de cada ID entra")
	assert.Contains(t, secao, "tst lição 00", "um ID não esgota o teto sozinho")
	assert.NotContains(t, secao, "arq lição 14", "as mais antigas ficam de fora")

	// borda: uma entrada sozinha maior que o teto é cortada com reticências, sem passar de 1 KB.
	testutil.WriteFile(t, dir, "sdd/memory/licoes/ARQ-01.md", "# Lições Aprendidas — ARQ-01\n\n- enorme "+strings.Repeat("é", 900)+" → corrigir\n")
	testutil.WriteFile(t, dir, "sdd/memory/licoes/TST-01.md", "")
	out, err = runRoot(t, "context", "70-01", "--dir", dir)
	require.NoError(t, err)
	secao = secaoLicoes(t, out)
	assert.LessOrEqual(t, len(secao), gate.MaxLicoesBytes)
	assert.Contains(t, secao, "lições: 1 de ARQ-01")
	assert.Contains(t, secao, "…")
	assert.True(t, strings.ToValidUTF8(secao, "?") == secao, "o corte não parte um caractere")
}

func TestContext_IgnoraLicoesDeRegraNaoCitada(t *testing.T) {
	dir := ctxLicoesProjeto(t)
	_, err := licoes.AppendRuleLesson(dir, "SEG-04", "token no log", "mascarar segredo", "")
	require.NoError(t, err)
	_, err = licoes.AppendRuleLesson(dir, "ARQ-01", "internal importando cmd", "inverter a dependência", "")
	require.NoError(t, err)

	out, err := runRoot(t, "context", "70-01", "--dir", dir)
	require.NoError(t, err)
	assert.NotContains(t, out, "token no log", "lição de regra que a task não cita não entra")
	assert.NotContains(t, out, "SEG-04")
	assert.Contains(t, secaoLicoes(t, out), "lições: 1 de ARQ-01")
}

func TestContext_SemLicoesNaoImprimeSecao(t *testing.T) {
	dir := ctxLicoesProjeto(t)
	out, err := runRoot(t, "context", "70-01", "--dir", dir)
	require.NoError(t, err)
	assert.NotContains(t, out, "lições:")
	assert.NotContains(t, out, "## Lições das regras")

	// arquivo da regra só com o cabeçalho: sem entradas, sem seção.
	testutil.WriteFile(t, dir, "sdd/memory/licoes/ARQ-01.md", "# Lições Aprendidas — ARQ-01\n\nLições associadas à rule `ARQ-01`.\n\n")
	out, err = runRoot(t, "context", "70-01", "--dir", dir)
	require.NoError(t, err)
	assert.NotContains(t, out, "lições:")
	assert.NotContains(t, out, "## Lições das regras")
}
