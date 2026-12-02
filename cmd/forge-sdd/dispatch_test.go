package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const dispatchTask = "# feat-77-01\n\n## Modelo do módulo\n- enxuto\n\n## O que já existe\n\n| Procurei | Onde | Achei | Decisão | Justificativa |\n|---|---|---|---|---|\n| a | b | c | criar | d |\n\n## Dependências novas\n- Nenhuma.\n\n## Rules e IDs da Constituição Aplicáveis\n- `SEG-01`.\n\n## Critérios de Aceitação Executáveis\n```bash\ngo test ./...\n```\n"

func dispatchProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	def := config.DefaultForgeConfig()
	def.PMMCP.RequireExistingCard = true // estes cenários partem do card obrigatório
	cfg, _ := json.Marshal(def)
	testutil.WriteFile(t, dir, ".forge/config/forge.json", string(cfg))
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", "- **SEG-01:** Entrada validada.\n")
	testutil.WriteFile(t, dir, ".agents/rules/sdd-seguranca.md", "---\ndescription: s\nregras: [SEG-01]\n---\n")
	base := "sdd/discovery/77-auth-oauth"
	testutil.WriteFile(t, dir, base+"/discovery.md", "# Discovery 77\n")
	testutil.WriteFile(t, dir, base+"/criteria.md", "# C\n\n## O que já existe\n\n| Procurei | Onde | Achei | Decisão | Justificativa |\n|---|---|---|---|---|\n| a | b | c | criar | d |\n")
	testutil.WriteFile(t, dir, base+"/plan.md", "# P\n")
	testutil.WriteFile(t, dir, base+"/features/feat-77-01-auth.md", dispatchTask)
	// O dono já mesclou a Aprovação da spec na principal (ADR-0035 D-8).
	testutil.ComitaNaPrincipal(t, dir, base+"/status.md", "# Status\n\nAprovação da spec: aprovada (vale com o merge deste PR pelo dono)\n", true)
	return dir
}

func resetDispatchFlags() {
	_ = dispatchCmd.Flags().Set("card-evidence", "")
	_ = dispatchCmd.Flags().Set("dry-run", "false")
}

func TestDispatchCLI_SemForgeJsonOrientaPipelineInit(t *testing.T) {
	resetDispatchFlags()
	_, err := runRoot(t, "dispatch", "auth-oauth", "--dir", t.TempDir())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pipeline init")
	assert.Contains(t, err.Error(), "4.0.0-beta")
}

func TestDispatchCLI_BloqueiaSemCardEDespachaComCard(t *testing.T) {
	dir := dispatchProject(t)
	resetDispatchFlags()
	out, err := runRoot(t, "dispatch", "auth-oauth", "--dir", dir)
	require.Error(t, err)
	assert.Contains(t, out, "Despacho bloqueado")
	assert.Contains(t, out, "falta a evidência do card")
	pend, _ := bus.List(dir, layout.RoleBuilder, layout.StatePending)
	assert.Empty(t, pend)

	ev := fmt.Sprintf(`{"provider":"clickup","id":"CU-1","url":"https://app.clickup.com/t/1","status":"To Do","feature":"auth-oauth","checked_at":%q}`, time.Now().UTC().Format(time.RFC3339))
	testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/card-evidence.json", ev)

	resetDispatchFlags()
	out, err = runRoot(t, "dispatch", "auth-oauth", "--dir", dir, "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "[DRY-RUN]")
	pend, _ = bus.List(dir, layout.RoleBuilder, layout.StatePending)
	assert.Empty(t, pend)

	resetDispatchFlags()
	out, err = runRoot(t, "dispatch", "auth-oauth", "--dir", dir)
	require.NoError(t, err)
	assert.Contains(t, out, "enfileirado em builder/pending")
	assert.Contains(t, out, `para "In Progress"`)
	pend, _ = bus.List(dir, layout.RoleBuilder, layout.StatePending)
	require.Len(t, pend, 1)
	assert.Equal(t, "CU-1", pend[0].Job.Card.ID)
	assert.FileExists(t, filepath.Join(dir, "sdd/discovery/77-auth-oauth/card-evidence.json"))
}

// dispatchComDetector despacha com o detector de worker injetado; comCard grava a evidência do card
// (card obrigatório), senão desliga pm_mcp.require_existing_card.
func dispatchComDetector(t *testing.T, workerVivo, comCard bool, extra ...string) string {
	t.Helper()
	dir := dispatchProject(t)
	if comCard {
		ev := fmt.Sprintf(`{"provider":"clickup","id":"CU-1","url":"https://app.clickup.com/t/1","status":"To Do","feature":"auth-oauth","checked_at":%q}`, time.Now().UTC().Format(time.RFC3339))
		testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/card-evidence.json", ev)
	} else {
		def := config.DefaultForgeConfig()
		def.PMMCP.RequireExistingCard = false
		cfg, _ := json.Marshal(def)
		testutil.WriteFile(t, dir, ".forge/config/forge.json", string(cfg))
	}
	workerRunner = runnerWorkers(dir, workerVivo)
	t.Cleanup(func() { workerRunner = nil })
	resetDispatchFlags()
	out, err := runRoot(t, append([]string{"dispatch", "auth-oauth", "--dir", dir}, extra...)...)
	require.NoError(t, err)
	return out
}

func assertSemOutroTerminal(t *testing.T, out string) {
	t.Helper()
	for _, proibido := range []string{"outro terminal", "forge up", "painel"} {
		assert.NotContains(t, out, proibido)
	}
}

func TestDispatchSemWorkerOrientaAgenteARodarWorker(t *testing.T) {
	out := dispatchComDetector(t, false, false)
	assert.Contains(t, out, "enfileirado em builder/pending")
	assert.Contains(t, out, `Próximo passo do agente: rode em segundo plano "forge worker --role builder --once"`)
	assert.Contains(t, out, `ao chegar em review_pending, "forge worker --role reviewer --once"`)
	assert.NotContains(t, out, "Worker ativo")
	assertSemOutroTerminal(t, out)
}

func TestDispatchComWorkerAtivoNaoSugereSegundoWorker(t *testing.T) {
	out := dispatchComDetector(t, true, false)
	assert.Regexp(t, `Worker ativo: acompanhe o job \S+\.`, out)
	assert.NotContains(t, out, "forge worker")
	assertSemOutroTerminal(t, out)
}

func TestDispatchInstrucaoDoCardSaiAntesDaLinhaDoWorker(t *testing.T) {
	out := dispatchComDetector(t, false, true)
	card, worker := strings.Index(out, `para "In Progress"`), strings.Index(out, "forge worker --role builder --once")
	require.True(t, card >= 0 && worker > card, "a instrução do card sai antes da linha do worker:\n%s", out)
	assertSemOutroTerminal(t, out)
}

func TestDispatchDryRunNaoOrientaWorker(t *testing.T) {
	out := dispatchComDetector(t, false, true, "--dry-run")
	assert.Contains(t, out, "[DRY-RUN]")
	assert.NotContains(t, out, "forge worker")
}

// dispatchSpecReview despacha no modo avançado (ADR-0013), em que o job vai para a fila do reviewer
// como spec_review; builderVivo injeta um worker ativo só do builder.
func dispatchSpecReview(t *testing.T, builderVivo bool) string {
	t.Helper()
	dir := dispatchProject(t)
	def := config.DefaultForgeConfig()
	def.PMMCP.RequireExistingCard = false
	config.ApplyAdvanced(&def)
	cfg, _ := json.Marshal(def)
	testutil.WriteFile(t, dir, ".forge/config/forge.json", string(cfg))
	// A Conferência 1 corre enquanto o PR da spec ainda espera o merge do dono.
	testutil.ComitaNaPrincipal(t, dir, "sdd/discovery/77-auth-oauth/status.md", "# Status\n\nAprovação da spec: pendente\n", true)
	workerRunner = runnerWorkers(dir, builderVivo)
	t.Cleanup(func() { workerRunner = nil })
	resetDispatchFlags()
	out, err := runRoot(t, "dispatch", "auth-oauth", "--dir", dir)
	require.NoError(t, err)
	require.Contains(t, out, "enfileirado em reviewer/pending")
	return out
}

func TestDispatchSpecReviewSobeReviewer(t *testing.T) {
	out := dispatchSpecReview(t, false)
	assert.Contains(t, out, `Próximo passo do agente: rode em segundo plano "forge worker --role reviewer --once".`)
	assert.NotContains(t, out, "--role builder")
	assert.NotContains(t, out, "Worker ativo")
	assertSemOutroTerminal(t, out)
}

func TestDispatchSoBuilderAtivoAindaSobeReviewer(t *testing.T) {
	out := dispatchSpecReview(t, true)
	assert.Contains(t, out, `"forge worker --role reviewer --once"`, "um builder ativo não consome a fila do reviewer")
	assert.NotContains(t, out, "Worker ativo")
	assertSemOutroTerminal(t, out)
}
