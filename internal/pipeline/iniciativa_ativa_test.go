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

func jobDeFiltro() bus.Job {
	return bus.Job{ID: "job-1", Type: bus.TypeFeatureBuild, Initiative: "77-auth-oauth", SpecPath: "sdd/discovery/77-auth-oauth/criteria.md", CreatedAt: now}
}

func TestFiltroDeIniciativaDecideSemLerATarvoreDeTrabalho(t *testing.T) {
	novo := func(t *testing.T, aprovada bool) (*FiltroDeIniciativa, string, *[]string) {
		dir := workerProject(t)
		testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "x")
		var chamadas []string
		f := &FiltroDeIniciativa{Now: func() time.Time { return now },
			Aprovada:    func(_, id string) bool { chamadas = append(chamadas, "ini:"+id); return aprovada },
			AprovadaFix: func(_, spec string) bool { chamadas = append(chamadas, "fix:"+spec); return aprovada }}
		return f, dir, &chamadas
	}

	t.Run("aprovada na principal e spec da própria iniciativa é elegível", func(t *testing.T) {
		f, dir, _ := novo(t, true)
		assert.True(t, f.Ativa(dir, jobDeFiltro()))
	})
	t.Run("sem aprovação na principal é inelegível, qualquer que seja a data", func(t *testing.T) {
		f, dir, _ := novo(t, false)
		for nome, quando := range map[string]time.Time{"agora": now, "futuro": now.Add(23 * time.Hour), "sem data": {}, "antigo": now.Add(-100 * time.Hour)} {
			j := jobDeFiltro()
			j.CreatedAt = quando
			assert.False(t, f.Ativa(dir, j), nome)
			f.cache = nil // cada caso decide de novo
		}
	})
	t.Run("job sem iniciativa é inelegível", func(t *testing.T) {
		f, dir, _ := novo(t, true)
		j := jobDeFiltro()
		j.Initiative = ""
		assert.False(t, f.Ativa(dir, j))
		assert.False(t, f.Ativa(dir, bus.Job{}))
	})
	t.Run("iniciativa aprovada não libera spec_path de outra iniciativa", func(t *testing.T) {
		f, dir, _ := novo(t, true)
		for _, spec := range []string{
			"sdd/discovery/88-outra-coisa/criteria.md",
			"sdd/discovery/77-auth-oauth-x/criteria.md",
			"sdd/discovery/77-auth-oauth/../88-outra/criteria.md",
			"outro/lugar.md", "", "/etc/passwd",
		} {
			j := jobDeFiltro()
			j.SpecPath = spec
			assert.False(t, f.Ativa(dir, j), spec)
		}
	})
	t.Run("sem pasta (arquivada) é inelegível mesmo aprovada", func(t *testing.T) {
		f, _, _ := novo(t, true)
		assert.False(t, f.Ativa(t.TempDir(), jobDeFiltro()))
	})
	t.Run("pasta que é link simbólico é recusada", func(t *testing.T) {
		f, _, _ := novo(t, true)
		dir := workerProject(t)
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery"), 0o755))
		require.NoError(t, os.Symlink(t.TempDir(), filepath.Join(dir, "sdd", "discovery", "77-auth-oauth")))
		assert.False(t, f.Ativa(dir, jobDeFiltro()))
	})
	t.Run("fix vale pela aprovação do próprio arquivo", func(t *testing.T) {
		f, dir, chamadas := novo(t, true)
		fix := jobDeFiltro()
		fix.SpecPath = "sdd/discovery/77-auth-oauth/fixes/fix-77-01-x.md"
		assert.True(t, f.Ativa(dir, fix))
		assert.Equal(t, []string{"fix:" + fix.SpecPath}, *chamadas)
		f2, dir2, _ := novo(t, false)
		assert.False(t, f2.Ativa(dir2, fix))
	})
	t.Run("spec_review confere a spec antes do merge, mas só dentro da própria iniciativa", func(t *testing.T) {
		f, dir, _ := novo(t, false)
		j := jobDeFiltro()
		j.Type = bus.TypeSpecReview
		j.SpecPath = "sdd/discovery/77-auth-oauth/plan.md"
		assert.True(t, f.Ativa(dir, j))
		j.SpecPath = "sdd/discovery/88-outra/plan.md"
		assert.False(t, f.Ativa(dir, j))
		j.SpecPath, j.Initiative = "sdd/discovery/77-auth-oauth/plan.md", ""
		assert.False(t, f.Ativa(dir, j))
	})
	t.Run("pr_review e pr_rework herdam a regra do build", func(t *testing.T) {
		f, dir, _ := novo(t, false)
		for _, tp := range []string{bus.TypePRReview, bus.TypePRRework} {
			j := jobDeFiltro()
			j.Type = tp
			assert.False(t, f.Ativa(dir, j), tp)
		}
	})
	t.Run("a decisão é guardada por iniciativa, não por job, por um minuto", func(t *testing.T) {
		f, dir, chamadas := novo(t, true)
		agora := now
		f.Now = func() time.Time { return agora }
		for _, id := range []string{"a", "b", "c"} {
			j := jobDeFiltro()
			j.ID = id
			f.Ativa(dir, j)
		}
		assert.Len(t, *chamadas, 1)
		agora = now.Add(2 * time.Minute)
		f.Ativa(dir, jobDeFiltro())
		assert.Len(t, *chamadas, 2)
	})
	t.Run("o filtro real, fora de um repositório, não aprova nada", func(t *testing.T) {
		dir := workerProject(t)
		testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "Aprovação da spec: aprovada\n")
		j := jobDeFiltro()
		j.CreatedAt = time.Now()
		assert.False(t, NovoFiltroDeIniciativa().Ativa(dir, j))
	})
}

// Um agente pode enfileirar qualquer JSON com `forge bus enqueue` (sem portão): o job só abre
// sessão se a iniciativa dele está aprovada na principal e o spec_path é dela.
func TestCondutorNaoSobeParaJobEnfileiradoPorBusEnqueueSemAprovacao(t *testing.T) {
	casos := map[string]func(j *bus.Job){
		"sem aprovação na principal":      func(j *bus.Job) {},
		"iniciativa omitida":              func(j *bus.Job) { j.Initiative = "" },
		"created_at no futuro":            func(j *bus.Job) { j.CreatedAt = time.Now().Add(23 * time.Hour) },
		"created_at agora":                func(j *bus.Job) { j.CreatedAt = time.Now() },
		"spec_path de outra iniciativa":   func(j *bus.Job) { j.SpecPath = "sdd/discovery/88-outra/criteria.md" },
		"spec_path fora de sdd/discovery": func(j *bus.Job) { j.SpecPath = "docs/pipeline.md" },
		"tipo de revisão sem aprovação":   func(j *bus.Job) { j.Type, j.Priority = bus.TypePRRework, bus.PriorityHigh },
	}
	for nome, muda := range casos {
		t.Run(nome, func(t *testing.T) {
			dir := workerProject(t)
			testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "x")
			j := bus.Job{
				SchemaVersion: bus.SchemaVersion, ID: "job-forjado", Type: bus.TypeFeatureBuild, Priority: bus.PriorityNormal, Feature: "auth-oauth", Title: "Auth",
				Initiative: "77-auth-oauth", SpecPath: "sdd/discovery/77-auth-oauth/criteria.md",
				PR: bus.PR{Branch: "feat/77-auth-oauth", BaseBranch: "main"}, Attempt: 1, MaxReworkAttempts: 3,
			}
			muda(&j)
			_, _, err := bus.Enqueue(dir, layout.RoleBuilder, j, time.Now())
			require.NoError(t, err, "o enqueue não tem portão")
			// Nos casos de caminho e de iniciativa omitida a 77 está aprovada na principal: só a regra
			// do spec_path e da iniciativa é que segura o job.
			aprovada77 := nome == "spec_path de outra iniciativa" || nome == "spec_path fora de sdd/discovery" || nome == "iniciativa omitida"
			f := &FiltroDeIniciativa{Aprovada: func(_, id string) bool { return aprovada77 && id == "77-auth-oauth" }}
			s := &subidas{}
			deps := depsDeTeste(s)
			deps.Ativa = f.Ativa
			_, err = Passada(context.Background(), dir, deps)
			require.NoError(t, err)
			assert.Empty(t, s.lista(), "o condutor não sobe worker para o job forjado")

			// E o worker também não o reivindica.
			runner := &fakeRunner{fn: func(RunSpec) (RunResult, error) { return RunResult{}, nil }}
			var out strings.Builder
			require.NoError(t, RunWorker(context.Background(), WorkerOptions{PS: semProcessos, Dir: dir, Role: layout.RoleBuilder, Once: true,
				Out: &out, Runner: runner, Now: time.Now, IniciativaAtiva: f.Ativa}))
			assert.Empty(t, runner.prompts)
			pend, _ := bus.List(dir, layout.RoleBuilder, layout.StatePending)
			assert.Len(t, pend, 1)
		})
	}
}

func TestCondutorSobeParaJobDeIniciativaAprovada(t *testing.T) {
	dir := workerProject(t)
	testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "x")
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	s := &subidas{}
	deps := depsDeTeste(s)
	deps.Ativa = (&FiltroDeIniciativa{Aprovada: func(_, id string) bool { return id == "77-auth-oauth" }}).Ativa
	_, err := Passada(context.Background(), dir, deps)
	require.NoError(t, err)
	assert.Equal(t, []string{layout.RoleBuilder}, s.lista())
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
