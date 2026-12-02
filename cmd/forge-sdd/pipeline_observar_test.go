package main

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// projetoObservar monta um projeto em modo pipeline com um job do builder pendente.
func projetoObservar(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cfg, err := json.Marshal(config.DefaultForgeConfig())
	require.NoError(t, err)
	testutil.WriteFile(t, dir, ".forge/config/forge.json", string(cfg))
	testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "# status\n\n- **Aprovação da spec:** pendente\n")
	testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/queue.json", `{"spec_status":"draft","items":[{"task_id":"01","status":"queued"}]}`)
	j := bus.Job{
		ID: "job-1", Type: bus.TypeFeatureBuild, Priority: bus.PriorityNormal, Feature: "auth-oauth", Title: "Auth", Initiative: "77-auth-oauth",
		SpecPath: "sdd/discovery/77-auth-oauth/criteria.md", PR: bus.PR{Branch: "feat/77-auth-oauth", BaseBranch: "main"}, MaxReworkAttempts: 3,
	}
	_, _, err = bus.Enqueue(dir, layout.RoleBuilder, j, time.Now())
	require.NoError(t, err)
	return dir
}

func fotografiaDoProjeto(t *testing.T, dir string, ignorar ...string) map[string]string {
	t.Helper()
	res := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		for _, i := range ignorar {
			if rel == i {
				return nil
			}
		}
		b, rerr := os.ReadFile(p)
		require.NoError(t, rerr)
		res[rel] = string(b)
		return nil
	}))
	return res
}

type observarFalso struct {
	subidas   []string
	encerrou  int
	depsPedid int
	cancel    context.CancelFunc
}

// instalaObservarFalso troca o contexto, as dependências e o git do comando por falsos: nenhum
// processo real sobe e nenhum sinal real é enviado (TST-04). cancelarEm decide a passada que
// encerra o laço.
func instalaObservarFalso(t *testing.T, gitOK bool) *observarFalso {
	t.Helper()
	f := &observarFalso{}
	antesCtx, antesDeps, antesGit := observarContexto, observarDeps, observarGit
	t.Cleanup(func() { observarContexto, observarDeps, observarGit = antesCtx, antesDeps, antesGit })
	observarContexto = func(pai context.Context) (context.Context, context.CancelFunc) {
		ctx, cancel := context.WithCancel(pai)
		f.cancel = cancel
		return ctx, cancel
	}
	observarDeps = func(dryRun bool) (pipeline.DepsCondutor, func(), error) {
		f.depsPedid++
		deps := pipeline.DepsCondutor{
			DryRun:    dryRun,
			Presentes: func(string) ([]monitor.WorkerAtivo, error) { return nil, nil },
			Ativa:     func(string, bus.Job) bool { return true },
		}
		if dryRun {
			// Sem executor no dry-run: a presença é consultada antes de decidir, e é nela que o teste encerra o laço.
			deps.Presentes = func(string) ([]monitor.WorkerAtivo, error) { f.cancel(); return nil, nil }
		} else {
			deps.Subir = func(_ context.Context, _, papel string) error {
				f.subidas = append(f.subidas, papel)
				f.cancel()
				return nil
			}
		}
		return deps, func() { f.encerrou++ }, nil
	}
	observarGit = func(_ string, args ...string) (string, error) {
		if gitOK {
			return "ok", nil
		}
		return "", errors.New("falhou")
	}
	return f
}

func resetObservarFlags() {
	_ = pipelineObservarCmd.Flags().Set("intervalo", "1m0s")
	_ = pipelineObservarCmd.Flags().Set("dry-run", "false")
	_ = pipelineObservarCmd.Flags().Set("dir", ".")
}

func TestObservarRecusaIntervaloAbaixoDoMinimoENuncaAprova(t *testing.T) {
	dir := projetoObservar(t)
	f := instalaObservarFalso(t, true)
	antes := fotografiaDoProjeto(t, dir)

	for _, intervalo := range []string{"29s", "1ns", "0s", "-5m"} {
		resetObservarFlags()
		_, err := runRoot(t, "pipeline", "observar", "--dir", dir, "--intervalo", intervalo)
		require.Error(t, err, intervalo)
		var ec exitCodeErr
		require.ErrorAs(t, err, &ec, intervalo)
		assert.Equal(t, 2, ec.code, intervalo)
	}
	assert.Zero(t, f.depsPedid, "recusado antes de montar o executor")
	assert.Empty(t, f.subidas)
	assert.Equal(t, antes, fotografiaDoProjeto(t, dir), "recusar não grava nada")

	// Com 30 s o condutor roda, abre a sessão e nunca aprova nem mexe na fila.
	resetObservarFlags()
	_, err := runRoot(t, "pipeline", "observar", "--dir", dir, "--intervalo", "30s")
	require.NoError(t, err)
	assert.Equal(t, []string{layout.RoleBuilder}, f.subidas)
	depois := fotografiaDoProjeto(t, dir, ".forge/runtime/condutor.json", ".forge/runtime/condutor/condutor-observar.lock.guarda")
	assert.Equal(t, antes, depois, "status.md, queue.json e jobs ficam como estavam: o condutor nunca aprova")
	assert.Contains(t, depois["sdd/discovery/77-auth-oauth/status.md"], "pendente")
}

func TestObservarEncerraLimpoEDryRunNaoEscreve(t *testing.T) {
	t.Run("encerra limpo e solta a trava", func(t *testing.T) {
		dir := projetoObservar(t)
		f := instalaObservarFalso(t, true)
		resetObservarFlags()
		out, err := runRoot(t, "pipeline", "observar", "--dir", dir)
		require.NoError(t, err)
		assert.Contains(t, out, "[condutor] observando")
		assert.Equal(t, []string{layout.RoleBuilder}, f.subidas)
		assert.Equal(t, 1, f.encerrou, "os workers filhos são encerrados")
		assert.NoFileExists(t, filepath.Join(dir, ".forge", "runtime", "condutor", "condutor-observar.lock"))
	})
	t.Run("dry-run não sobe nem grava", func(t *testing.T) {
		dir := projetoObservar(t)
		f := instalaObservarFalso(t, true)
		antes := fotografiaDoProjeto(t, dir)
		resetObservarFlags()
		out, err := runRoot(t, "pipeline", "observar", "--dir", dir, "--dry-run")
		require.NoError(t, err)
		assert.Contains(t, out, "dry-run")
		assert.Empty(t, f.subidas)
		assert.Equal(t, antes, fotografiaDoProjeto(t, dir), "nem estado nem trava")
	})
	t.Run("segunda instância recusa em vez de duplicar", func(t *testing.T) {
		dir := projetoObservar(t)
		f := instalaObservarFalso(t, true)
		trava, err := pipeline.AdquirirTravaCondutor(dir, time.Minute, time.Now())
		require.NoError(t, err)
		defer trava.Liberar()
		resetObservarFlags()
		_, err = runRoot(t, "pipeline", "observar", "--dir", dir)
		require.ErrorIs(t, err, pipeline.ErrCondutorAtivo)
		assert.Empty(t, f.subidas)
	})
	t.Run("sem branch principal ou remoto não inicia e pergunta", func(t *testing.T) {
		dir := projetoObservar(t)
		f := instalaObservarFalso(t, false)
		resetObservarFlags()
		out, err := runRoot(t, "pipeline", "observar", "--dir", dir)
		require.Error(t, err)
		var ec exitCodeErr
		require.ErrorAs(t, err, &ec)
		assert.Equal(t, 1, ec.code)
		assert.Contains(t, out, "pergunte ao dono")
		assert.Zero(t, f.depsPedid)
	})
	t.Run("projeto sem pipeline não inicia", func(t *testing.T) {
		instalaObservarFalso(t, true)
		resetObservarFlags()
		_, err := runRoot(t, "pipeline", "observar", "--dir", t.TempDir())
		require.ErrorIs(t, err, pipeline.ErrNotPipelineMode)
	})
}
