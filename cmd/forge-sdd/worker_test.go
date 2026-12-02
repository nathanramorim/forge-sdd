package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func resetWorkerFlags() {
	_ = pipelinePROpenedCmd.Flags().Set("worker", "")
	_ = pipelinePROpenedCmd.Flags().Set("branch", "")
	_ = workerCmd.Flags().Set("once", "false")
	_ = workerCmd.Flags().Set("name", "")
	_ = workerCmd.Flags().Set("cli", "")
	_ = workerCmd.Flags().Set("deliver", "")
	_ = workerCmd.Flags().Set("raw", "false")
	for _, f := range []string{"cli", "discovery", "builder", "reviewer", "terminal"} {
		_ = upCmd.Flags().Set(f, "")
	}
	_ = upCmd.Flags().Set("dry-run", "false")
	_ = upCmd.Flags().Set("sem-limpeza", "false")
	_ = upCmd.Flags().Set("reiniciar", "false")
}

func claimedJob(t *testing.T, dir string) {
	t.Helper()
	j := bus.Job{
		ID: "job-1", Type: bus.TypeFeatureBuild, Priority: bus.PriorityNormal, Feature: "auth-oauth", Title: "Auth", Initiative: "77-auth-oauth",
		SpecPath: "sdd/discovery/77-auth-oauth/criteria.md", Card: bus.Card{Provider: "clickup", ID: "CU-1", URL: "https://x/1"},
		PR: bus.PR{Branch: "feat/77-auth-oauth", BaseBranch: "main"}, MaxReworkAttempts: 3,
	}
	_, _, err := bus.Enqueue(dir, layout.RoleBuilder, j, time.Now())
	require.NoError(t, err)
	_, err = bus.Claim(dir, layout.RoleBuilder, "forge-builder", time.Minute, time.Now())
	require.NoError(t, err)
}

func TestPipelinePROpened_EntregaTasksDoJobParaRevisao(t *testing.T) {
	t.Setenv("FORGE_WORKER", "forge-builder")
	dir := t.TempDir()
	resetWorkerFlags()
	j := bus.Job{
		ID: "job-1", Type: bus.TypeFeatureBuild, Priority: bus.PriorityNormal, Feature: "auth-oauth", Title: "Auth", Initiative: "77-auth-oauth",
		TaskIDs:  []string{"01", "02"},
		SpecPath: "sdd/discovery/77-auth-oauth/criteria.md", PR: bus.PR{Branch: "feat/77-auth-oauth", BaseBranch: "main"}, MaxReworkAttempts: 3,
	}
	_, _, err := bus.Enqueue(dir, layout.RoleBuilder, j, time.Now())
	require.NoError(t, err)
	_, err = bus.Claim(dir, layout.RoleBuilder, "forge-builder", time.Minute, time.Now())
	require.NoError(t, err)
	q, err := json.Marshal(queue.Queue{SpecStatus: "reviewed", Items: []queue.QueueItem{
		{TaskID: "01", Status: queue.StatusQueued}, {TaskID: "02", Status: queue.StatusBuilding}, {TaskID: "03", Status: queue.StatusQueued},
	}})
	require.NoError(t, err)
	testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/queue.json", string(q))

	_, err = runRoot(t, "pipeline", "pr-opened", "--dir", dir, "--id", "job-1", "--number", "12", "--url", "https://github.com/acme/app/pull/12")
	require.NoError(t, err)

	base, err := layout.Initiative(dir, "77-auth-oauth")
	require.NoError(t, err)
	data, err := os.ReadFile(filepath.Join(base, layout.QueueFileName))
	require.NoError(t, err)
	var got queue.Queue
	require.NoError(t, json.Unmarshal(data, &got))
	status := map[string]string{}
	for _, it := range got.Items {
		status[it.TaskID] = it.Status
	}
	assert.Equal(t, map[string]string{"01": queue.StatusReviewPending, "02": queue.StatusReviewPending, "03": queue.StatusQueued}, status)
}

func TestPipelinePROpened_RegistraEValida(t *testing.T) {
	t.Setenv("FORGE_WORKER", "forge-builder")
	dir := t.TempDir()
	resetWorkerFlags()
	claimedJob(t, dir)

	out, err := runRoot(t, "pipeline", "pr-opened", "--dir", dir, "--id", "job-1", "--number", "12", "--url", "https://github.com/acme/app/pull/12")
	require.NoError(t, err)
	assert.Contains(t, out, "PR #12 registrado")
	job, state, err := bus.Get(dir, layout.RoleBuilder, "job-1")
	require.NoError(t, err)
	assert.Equal(t, layout.StateProcessing, state)
	require.NotNil(t, job.PR.URL)
	assert.Equal(t, "https://github.com/acme/app/pull/12", *job.PR.URL)

	for name, args := range map[string][]string{
		"url não http":     {"--number", "1", "--url", "javascript:alert(1)"},
		"url com controle": {"--number", "1", "--url", "https://x/\x1b[2J"},
		"número inválido":  {"--number", "0", "--url", "https://x/1"},
		"branch com opção": {"--number", "1", "--url", "https://x/1", "--branch", "--upload-pack=x"},
		"worker alheio":    {"--number", "1", "--url", "https://x/1", "--worker", "outro"},
		"url com espaço":   {"--number", "1", "--url", "https://x/a b"},
		"url com userinfo": {"--number", "1", "--url", "https://u:p@x/1"},
	} {
		resetWorkerFlags()
		_, err := runRoot(t, append([]string{"pipeline", "pr-opened", "--dir", dir, "--id", "job-1"}, args...)...)
		assert.Error(t, err, name)
	}
	_, err = runRoot(t, "pipeline", "pr-opened", "--dir", dir, "--id", "nao-existe", "--number", "1", "--url", "https://x/1")
	assert.Error(t, err)
}

func TestBusPlan_MostraOndasPorDependencia(t *testing.T) {
	dir := t.TempDir()
	cfg, _ := json.Marshal(config.DefaultForgeConfig())
	testutil.WriteFile(t, dir, ".forge/config/forge.json", string(cfg))
	base := "sdd/discovery/77-auth-oauth/features/"
	testutil.WriteFile(t, dir, base+"feat-77-01-a.md", "# a\n**Depende de:** —\n")
	testutil.WriteFile(t, dir, base+"feat-77-02-b.md", "# b\n**Depende de:** feat-77-01\n")
	testutil.WriteFile(t, dir, base+"feat-77-03-c.md", "# c\n**Depende de:** feat-77-01\n")
	claimedJob(t, dir)

	out, err := runRoot(t, "bus", "plan", "--dir", dir, "--role", "builder", "--id", "job-1")
	require.NoError(t, err)
	assert.Contains(t, out, "até 3 tarefas em paralelo")
	assert.Contains(t, out, "lote 1 (onda 0, sozinha): feat-77-01")
	assert.Contains(t, out, "em paralelo): feat-77-02, feat-77-03")

	_, err = runRoot(t, "bus", "plan", "--dir", dir, "--role", "builder", "--id", "nao-existe")
	require.Error(t, err)
	_, err = runRoot(t, "bus", "plan", "--dir", dir, "--role", "reviewer", "--id", "job-1")
	require.Error(t, err)
}

func TestWorkerCLI_OnceSemJobsSaiELimpo(t *testing.T) {
	dir := t.TempDir()
	resetWorkerFlags()
	_, err := runRoot(t, "worker", "--dir", dir, "--role", "builder", "--once")
	require.Error(t, err, "sem forge.json o worker não roda")
	assert.Contains(t, fmt.Sprint(err), "pipeline init")

	cfg, _ := json.Marshal(config.DefaultForgeConfig())
	testutil.WriteFile(t, dir, ".forge/config/forge.json", string(cfg))
	resetWorkerFlags()
	_, err = runRoot(t, "worker", "--dir", dir, "--role", "builder", "--once")
	require.NoError(t, err)

	resetWorkerFlags()
	_, err = runRoot(t, "worker", "--dir", dir, "--role", "discovery", "--once")
	require.Error(t, err)
}

func TestPipelinePROpened_SemWorkerERecusado(t *testing.T) {
	t.Setenv("FORGE_WORKER", "")
	dir := t.TempDir()
	resetWorkerFlags()
	claimedJob(t, dir)
	_, err := runRoot(t, "pipeline", "pr-opened", "--dir", dir, "--id", "job-1", "--number", "1", "--url", "https://x/1")
	require.Error(t, err, "sem worker nem FORGE_WORKER o dono do lease não é provado")
}

func TestWorker_ChatFeed_Sequence(t *testing.T) {
	dir := t.TempDir()
	cfg, _ := json.Marshal(config.DefaultForgeConfig())
	testutil.WriteFile(t, dir, ".forge/config/forge.json", string(cfg))

	// Enfileira um job para o builder
	j := bus.Job{
		ID: "job-chat-feed", Type: bus.TypeFeatureBuild, Priority: bus.PriorityNormal,
		Feature: "84-chat-feed", Title: "Painel Conversacional", Initiative: "84-painel",
		SpecPath: "sdd/discovery/84-painel/criteria.md",
		PR:       bus.PR{Branch: "feat/84-chat-feed", BaseBranch: "main"},
		Attempt:  1, MaxReworkAttempts: 3,
	}
	_, _, err := bus.Enqueue(dir, layout.RoleBuilder, j, time.Now())
	require.NoError(t, err)

	formatter := WorkerFeedFormatter()
	require.NotNil(t, formatter)

	startMsg := formatter.StartTask(j.Feature, j.Title)
	assert.Contains(t, startMsg, "💭 Analisando requisitos e critérios da task 84-chat-feed")

	editMsg := formatter.EditFiles("cmd/forge-sdd/worker.go")
	assert.Contains(t, editMsg, "🔨 Editando cmd/forge-sdd/worker.go")

	validMsg := formatter.RunValidation("testes unitários")
	assert.Contains(t, validMsg, "🧪 Executando suite de testes unitários")

	compMsg := formatter.CompleteTask(j.Feature, 45*time.Second, "Handoff despachado para a esteira.")
	assert.Contains(t, compMsg, "✅ Concluído! Task 84-chat-feed finalizada com sucesso")

	// Garante que não são saídas cruas de bash
	assert.NotContains(t, startMsg, "bash -c")
	assert.NotContains(t, compMsg, "sh: line 1:")
}

// fix-104-21: a janela que fecha (SIGHUP) e o forge up --reiniciar (SIGTERM, kill-session) encerram
// o worker pelo contexto, para o defer apagar o registro. Nenhum sinal real é enviado (TST-04): o
// apagar do registro na saída pelo contexto já é coberto em internal/pipeline (worker_test.go).
func TestWorker_EncerraComSIGHUPESIGTERM(t *testing.T) {
	nadaIgnorado := func(os.Signal) bool { return false }
	sinais := sinaisDeEncerramento(nadaIgnorado)
	assert.Contains(t, sinais, os.Interrupt)
	assert.Contains(t, sinais, syscall.SIGTERM)
	assert.Contains(t, sinais, syscall.SIGHUP)
}

// Negativo: com o SIGHUP ignorado (worker iniciado com nohup), ele não entra na lista, para não
// desfazer o ignore e derrubar o job quando o terminal fecha.
func TestWorker_NohupMantemSIGHUPIgnorado(t *testing.T) {
	hupIgnorado := func(s os.Signal) bool { return s == syscall.SIGHUP }
	sinais := sinaisDeEncerramento(hupIgnorado)
	assert.NotContains(t, sinais, syscall.SIGHUP)
	assert.Contains(t, sinais, syscall.SIGTERM)
}

// A fiação do filtro de iniciativa no comando `forge worker` (RN-15): é a única via que impede o
// worker de reivindicar job de iniciativa não aprovada na principal.
func TestWorkerComandoSoReivindicaJobDeIniciativaAprovadaNaPrincipal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("o agente falso usa o binário true")
	}
	preparar := func(t *testing.T, aprovada bool) string {
		t.Setenv("HOME", t.TempDir())
		dir := t.TempDir()
		marca := "pendente"
		if aprovada {
			marca = "aprovada"
		}
		testutil.ComitaNaPrincipal(t, dir, "sdd/discovery/77-auth-oauth/status.md", "# Status\n\nAprovação da spec: "+marca+"\n", true)
		cfg := config.DefaultForgeConfig()
		cfg.CLIProfiles[config.CLIClaude] = config.CLIProfile{Command: "true", Args: []string{"{prompt}"}}
		data, err := json.Marshal(cfg)
		require.NoError(t, err)
		testutil.WriteFile(t, dir, ".forge/config/forge.json", string(data))
		j := bus.Job{
			ID: "job-1", Type: bus.TypeFeatureBuild, Priority: bus.PriorityNormal, Feature: "auth-oauth", Title: "Auth", Initiative: "77-auth-oauth",
			SpecPath: "sdd/discovery/77-auth-oauth/criteria.md", PR: bus.PR{Branch: "feat/77-auth-oauth", BaseBranch: "main"}, Attempt: 1, MaxReworkAttempts: 3,
		}
		_, _, err = bus.Enqueue(dir, layout.RoleBuilder, j, time.Now())
		require.NoError(t, err)
		return dir
	}

	t.Run("iniciativa não aprovada na principal: o job fica em pending", func(t *testing.T) {
		dir := preparar(t, false)
		resetWorkerFlags()
		_, err := runRoot(t, "worker", "--role", "builder", "--once", "--dir", dir)
		require.NoError(t, err)
		pend, err := bus.List(dir, layout.RoleBuilder, layout.StatePending)
		require.NoError(t, err)
		require.Len(t, pend, 1, "sem claim")
		assert.Len(t, pend[0].Job.Events, 1, "só o evento de enfileirar")
		for _, st := range []string{layout.StateProcessing, layout.StateDone, layout.StateFailed} {
			es, _ := bus.List(dir, layout.RoleBuilder, st)
			assert.Empty(t, es, st)
		}
	})
	t.Run("iniciativa aprovada na principal: o worker reivindica", func(t *testing.T) {
		dir := preparar(t, true)
		resetWorkerFlags()
		_, err := runRoot(t, "worker", "--role", "builder", "--once", "--dir", dir)
		require.NoError(t, err)
		pend, _ := bus.List(dir, layout.RoleBuilder, layout.StatePending)
		assert.Empty(t, pend, "o job saiu de pending")
		falhou, _ := bus.List(dir, layout.RoleBuilder, layout.StateFailed)
		assert.Len(t, falhou, 1, "o agente falso não registra PR, então o job falha")
	})
}
