package pipeline

import (
	"context"
	"errors"
	"os"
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

func TestWorkerIgnoraIniciativaInativa(t *testing.T) {
	rodar := func(t *testing.T, ativa func(string, bus.Job) bool) (*fakeRunner, string) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		runner := &fakeRunner{fn: func(RunSpec) (RunResult, error) { return RunResult{}, nil }}
		var out strings.Builder
		require.NoError(t, RunWorker(context.Background(), WorkerOptions{PS: semProcessos, Dir: dir, Role: layout.RoleBuilder, Once: true,
			Out: &out, Runner: runner, Now: func() time.Time { return now }, IniciativaAtiva: ativa}))
		return runner, dir
	}

	runner, dir := rodar(t, func(string, bus.Job) bool { return false })
	assert.Empty(t, runner.prompts, "job de iniciativa inativa não é executado")
	pend, err := bus.List(dir, layout.RoleBuilder, layout.StatePending)
	require.NoError(t, err)
	require.Len(t, pend, 1, "o job continua em pending, intocado")
	assert.Len(t, pend[0].Job.Events, 1, "só o evento de enfileirar")
	assert.Nil(t, pend[0].Job.Lease)

	runner, _ = rodar(t, func(string, bus.Job) bool { return true })
	assert.Len(t, runner.prompts, 1, "iniciativa ativa é executada")
}

func TestWorkerPulaJobInativoEPegaOProximo(t *testing.T) {
	dir := workerProject(t)
	seedJob(t, dir, layout.RoleBuilder, "job-velho", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	seedJob(t, dir, layout.RoleBuilder, "job-novo", bus.TypeFeatureBuild, bus.PriorityNormal, now.Add(time.Second))
	e, err := bus.ClaimIf(dir, layout.RoleBuilder, "forge-builder", time.Minute, now, func(j bus.Job) bool { return j.ID != "job-velho" })
	require.NoError(t, err)
	assert.Equal(t, "job-novo", e.Job.ID)
	pend, _ := bus.List(dir, layout.RoleBuilder, layout.StatePending)
	require.Len(t, pend, 1)
	assert.Equal(t, "job-velho", pend[0].Job.ID)
	_, err = bus.ClaimIf(dir, layout.RoleBuilder, "forge-builder", time.Minute, now, func(bus.Job) bool { return false })
	assert.ErrorIs(t, err, bus.ErrEmpty)
}

func TestFiltroDeIniciativaDecideSemLerATarvoreDeTrabalho(t *testing.T) {
	novo := func(t *testing.T) (*FiltroDeIniciativa, string, *[]string) {
		dir := workerProject(t)
		var chamadas []string
		f := &FiltroDeIniciativa{Now: func() time.Time { return now },
			Aprovada:    func(_, id string) bool { chamadas = append(chamadas, "ini:"+id); return false },
			AprovadaFix: func(_, spec string) bool { chamadas = append(chamadas, "fix:"+spec); return false }}
		return f, dir, &chamadas
	}
	job := bus.Job{Initiative: "77-auth-oauth", SpecPath: "sdd/discovery/77-auth-oauth/criteria.md", CreatedAt: now.Add(-72 * time.Hour)}

	t.Run("sem pasta (arquivada) é inativa mesmo aprovada", func(t *testing.T) {
		f, dir, _ := novo(t)
		f.Aprovada = func(string, string) bool { return true }
		assert.False(t, f.Ativa(dir, job))
	})
	t.Run("aprovada na principal é ativa", func(t *testing.T) {
		f, dir, _ := novo(t)
		testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "x")
		f.Aprovada = func(string, string) bool { return true }
		assert.True(t, f.Ativa(dir, job))
	})
	t.Run("antiga e não aprovada fica parada", func(t *testing.T) {
		f, dir, _ := novo(t)
		testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "x")
		assert.False(t, f.Ativa(dir, job))
	})
	t.Run("despachada há pouco vale como despacho do dono", func(t *testing.T) {
		f, dir, _ := novo(t)
		testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "x")
		recente := job
		recente.CreatedAt = now.Add(-time.Hour)
		assert.True(t, f.Ativa(dir, recente))
		semData := job
		semData.CreatedAt = time.Time{}
		f2, dir2, _ := novo(t)
		testutil.WriteFile(t, dir2, "sdd/discovery/77-auth-oauth/status.md", "x")
		assert.False(t, f2.Ativa(dir2, semData))
	})
	t.Run("fix vale pela aprovação do próprio arquivo", func(t *testing.T) {
		f, dir, chamadas := novo(t)
		testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/fixes/fix-77-01-x.md", "x")
		fix := job
		fix.SpecPath = "sdd/discovery/77-auth-oauth/fixes/fix-77-01-x.md"
		f.AprovadaFix = func(_, s string) bool { *chamadas = append(*chamadas, "fix:"+s); return true }
		assert.True(t, f.Ativa(dir, fix))
		assert.Equal(t, []string{"fix:" + fix.SpecPath}, *chamadas)
	})
	t.Run("pasta que é link simbólico é recusada", func(t *testing.T) {
		f, dir, _ := novo(t)
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery"), 0o755))
		require.NoError(t, os.Symlink(t.TempDir(), filepath.Join(dir, "sdd", "discovery", "77-auth-oauth")))
		f.Aprovada = func(string, string) bool { return true }
		assert.False(t, f.Ativa(dir, job))
	})
	t.Run("iniciativa inválida é inativa e job sem iniciativa vale ativo", func(t *testing.T) {
		f, dir, _ := novo(t)
		assert.False(t, f.Ativa(dir, bus.Job{Initiative: "../x"}))
		assert.True(t, f.Ativa(dir, bus.Job{}))
	})
	t.Run("a decisão é reaproveitada por um minuto", func(t *testing.T) {
		f, dir, chamadas := novo(t)
		testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "x")
		agora := now
		f.Now = func() time.Time { return agora }
		f.Ativa(dir, job)
		f.Ativa(dir, job)
		assert.Len(t, *chamadas, 1)
		agora = now.Add(2 * time.Minute)
		f.Ativa(dir, job)
		assert.Len(t, *chamadas, 2)
	})
	t.Run("o filtro real, fora de um repositório, não aprova nada", func(t *testing.T) {
		dir := workerProject(t)
		testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "Aprovação da spec: aprovada\n")
		assert.False(t, NovoFiltroDeIniciativa().Ativa(dir, bus.Job{Initiative: "77-auth-oauth", SpecPath: "sdd/discovery/77-auth-oauth/criteria.md", CreatedAt: time.Now().Add(-100 * time.Hour)}))
	})
}

func TestPreflightSemPrincipalOuRemoto(t *testing.T) {
	constituicao := func(t *testing.T, vcsNome string) string {
		dir := t.TempDir()
		testutil.WriteFile(t, dir, "sdd/memory/constitution.md", "| VCS / Work Item System | "+vcsNome+" |\n")
		return dir
	}
	git := func(refs map[string]bool, remoto bool) PreflightGit {
		return func(_ string, args ...string) (string, error) {
			switch args[0] {
			case "rev-parse":
				if refs[strings.TrimSuffix(args[len(args)-1], "^{commit}")] {
					return "sha", nil
				}
				return "", errors.New("não existe")
			case "remote":
				if remoto {
					return "git@x:y.git", nil
				}
				return "", errors.New("sem remoto")
			}
			return "", errors.New("comando inesperado: " + args[0])
		}
	}
	principal := map[string]bool{"refs/heads/main": true}

	t.Run("sem branch principal bloqueia e manda perguntar ao dono", func(t *testing.T) {
		itens := ChecarPrincipalERemoto(constituicao(t, "github"), "main", git(map[string]bool{}, true))
		require.True(t, PreflightBlocked(itens))
		assert.Contains(t, FormatPreflight(itens), "pergunte ao dono")
	})
	t.Run("a principal só no remoto basta", func(t *testing.T) {
		itens := ChecarPrincipalERemoto(constituicao(t, "github"), "main", git(map[string]bool{"refs/remotes/origin/main": true}, true))
		assert.False(t, PreflightBlocked(itens))
	})
	t.Run("sem remoto com VCS github bloqueia", func(t *testing.T) {
		itens := ChecarPrincipalERemoto(constituicao(t, "github"), "main", git(principal, false))
		require.True(t, PreflightBlocked(itens))
		assert.Contains(t, FormatPreflight(itens), "sem remoto")
	})
	t.Run("sem remoto com VCS nenhum segue local", func(t *testing.T) {
		itens := ChecarPrincipalERemoto(constituicao(t, "nenhum"), "main", git(principal, false))
		assert.False(t, PreflightBlocked(itens))
		assert.Contains(t, FormatPreflight(itens), "segue local")
	})
	t.Run("VCS nenhum sem branch principal ainda pergunta", func(t *testing.T) {
		itens := ChecarPrincipalERemoto(constituicao(t, "nenhum"), "main", git(map[string]bool{}, false))
		assert.True(t, PreflightBlocked(itens))
	})
	t.Run("nome de branch com opção é recusado sem chamar o git", func(t *testing.T) {
		itens := ChecarPrincipalERemoto(constituicao(t, "github"), "--upload-pack=x", func(string, ...string) (string, error) { return "", nil })
		assert.True(t, PreflightBlocked(itens))
		for _, it := range itens {
			assert.NotContains(t, it.Message, "--upload-pack")
		}
	})
	t.Run("o Preflight completo usa o git do ambiente", func(t *testing.T) {
		dir := constituicao(t, "github")
		cfg := config.DefaultForgeConfig()
		env := PreflightEnv{
			LookPath: func(string) (string, error) { return "/bin/x", nil },
			Exists:   func(string) bool { return true },
			Git:      git(map[string]bool{}, true),
		}
		assert.True(t, PreflightBlocked(Preflight(dir, cfg, env)))
		env.Git = git(principal, true)
		assert.False(t, PreflightBlocked(Preflight(dir, cfg, env)))
		env.Git = nil
		assert.False(t, PreflightBlocked(Preflight(dir, cfg, env)), "sem git injetado nada é conferido")
	})
}
