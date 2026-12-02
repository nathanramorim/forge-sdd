package pipeline

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// subidas registra o que o condutor mandou subir; nenhum processo real nasce nos testes (TST-04).
type subidas struct {
	mu     sync.Mutex
	papeis []string
	err    error
}

func (s *subidas) Subir(_ context.Context, _, papel string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.papeis = append(s.papeis, papel)
	return s.err
}

func (s *subidas) lista() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.papeis...)
}

func depsDeTeste(s *subidas, vivos ...monitor.WorkerAtivo) DepsCondutor {
	return DepsCondutor{
		Now:       func() time.Time { return now },
		Subir:     s.Subir,
		Presentes: func(string) ([]monitor.WorkerAtivo, error) { return vivos, nil },
		Ativa:     func(string, bus.Job) bool { return true },
	}
}

// fotografia lê todos os arquivos do projeto (fora do .git e das exceções) para provar que nada mudou.
func fotografia(t *testing.T, dir string, ignorar ...string) map[string]string {
	t.Helper()
	res := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if rel == ".git" || d.IsDir() {
			return nil
		}
		for _, i := range ignorar {
			if rel == i {
				return nil
			}
		}
		b, err := os.ReadFile(p)
		require.NoError(t, err)
		res[rel] = string(b)
		return nil
	}))
	return res
}

func TestCondutorAbreSessoesSemAvancarEsteira(t *testing.T) {
	dir := workerProject(t)
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	seedJob(t, dir, layout.RoleReviewer, "pr-1", bus.TypePRReview, bus.PriorityNormal, now)
	testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/queue.json", `{"spec_status":"reviewed","items":[{"task_id":"01","status":"queued"}]}`)
	testutil.WriteFile(t, dir, "sdd/discovery/77-auth-oauth/status.md", "# status\n")
	antes := fotografia(t, dir, ".forge/runtime/condutor.json")

	s := &subidas{}
	rel, err := Passada(context.Background(), dir, depsDeTeste(s))
	require.NoError(t, err)

	assert.Equal(t, []string{layout.RoleBuilder, layout.RoleReviewer}, s.lista(), "um worker por papel com job")
	assert.Equal(t, ResSubiu, rel.Acoes[0].Resultado)
	// Sem avançar: fila, status, jobs e PRs ficam byte a byte iguais.
	assert.Equal(t, antes, fotografia(t, dir, ".forge/runtime/condutor.json"))
	for _, st := range []string{layout.StateProcessing, layout.StateDone, layout.StateFailed} {
		for _, role := range PapeisDoCondutor {
			es, _ := bus.List(dir, role, st)
			assert.Empty(t, es, "o condutor não reivindica nem move job (%s/%s)", role, st)
		}
	}
}

func TestCondutorSemJobNaoSobeNada(t *testing.T) {
	dir := workerProject(t)
	s := &subidas{}
	rel, err := Passada(context.Background(), dir, depsDeTeste(s))
	require.NoError(t, err)
	assert.Empty(t, s.lista())
	for _, a := range rel.Acoes {
		assert.Equal(t, ResSemJob, a.Resultado)
	}
}

func TestSessaoSobDemandaSemDuplicarEDryRunNaoGrava(t *testing.T) {
	t.Run("dois jobs seguidos não sobem dois workers do mesmo papel", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		seedJob(t, dir, layout.RoleBuilder, "job-2", bus.TypeFeatureBuild, bus.PriorityNormal, now.Add(time.Second))
		s := &subidas{}
		deps := depsDeTeste(s) // o registro do worker ainda não apareceu
		_, err := Passada(context.Background(), dir, deps)
		require.NoError(t, err)
		rel, err := Passada(context.Background(), dir, deps)
		require.NoError(t, err)
		assert.Equal(t, []string{layout.RoleBuilder}, s.lista())
		assert.Equal(t, ResRecente, rel.Acoes[0].Resultado)
	})

	t.Run("passada depois da graça sobe de novo se o worker sumiu", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		s := &subidas{}
		deps := depsDeTeste(s)
		_, err := Passada(context.Background(), dir, deps)
		require.NoError(t, err)
		deps.Now = func() time.Time { return now.Add(gracaDeSubida + time.Second) }
		_, err = Passada(context.Background(), dir, deps)
		require.NoError(t, err)
		assert.Len(t, s.lista(), 2)
	})

	t.Run("worker vivo do papel é presença", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		s := &subidas{}
		rel, err := Passada(context.Background(), dir, depsDeTeste(s, monitor.WorkerAtivo{Nome: "forge-builder", Papel: layout.RoleBuilder, PID: 1}))
		require.NoError(t, err)
		assert.Empty(t, s.lista())
		assert.Equal(t, ResPresente, rel.Acoes[0].Resultado)
	})

	t.Run("worker de outro papel não conta", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		s := &subidas{}
		_, err := Passada(context.Background(), dir, depsDeTeste(s, monitor.WorkerAtivo{Papel: layout.RoleReviewer, PID: 1}))
		require.NoError(t, err)
		assert.Equal(t, []string{layout.RoleBuilder}, s.lista())
	})

	t.Run("job em processing com lease vivo conta como presença", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		seedJob(t, dir, layout.RoleBuilder, "job-2", bus.TypeFeatureBuild, bus.PriorityNormal, now.Add(time.Second))
		_, err := bus.Claim(dir, layout.RoleBuilder, "forge-builder", time.Hour, now)
		require.NoError(t, err)
		s := &subidas{}
		_, err = Passada(context.Background(), dir, depsDeTeste(s))
		require.NoError(t, err)
		assert.Empty(t, s.lista())
	})

	t.Run("lease vencido não é presença e o job volta a ser elegível", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		_, err := bus.Claim(dir, layout.RoleBuilder, "forge-builder", time.Minute, now)
		require.NoError(t, err)
		s := &subidas{}
		deps := depsDeTeste(s)
		deps.Now = func() time.Time { return now.Add(time.Hour) }
		_, err = Passada(context.Background(), dir, deps)
		require.NoError(t, err)
		assert.Equal(t, []string{layout.RoleBuilder}, s.lista())
	})

	t.Run("dry-run não sobe nem grava nada", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		antes := fotografia(t, dir)
		s := &subidas{}
		deps := depsDeTeste(s)
		deps.DryRun = true
		rel, err := Passada(context.Background(), dir, deps)
		require.NoError(t, err)
		assert.Empty(t, s.lista())
		assert.Equal(t, ResSubiria, rel.Acoes[0].Resultado)
		assert.Equal(t, antes, fotografia(t, dir), "dry-run não grava estado")
		assert.NoFileExists(t, caminhoDoEstado(dir))
	})

	t.Run("fora do dry-run o executor é obrigatório", func(t *testing.T) {
		dir := workerProject(t)
		sem := func(string) ([]monitor.WorkerAtivo, error) { return nil, nil }
		_, err := Passada(context.Background(), dir, DepsCondutor{DryRun: true, Now: func() time.Time { return now }, Presentes: sem})
		require.NoError(t, err)
		_, err = Passada(context.Background(), dir, DepsCondutor{Presentes: sem})
		require.Error(t, err)
	})
}

func TestCondutorRespeitaStopEJobInativoEFalhaDoExecutor(t *testing.T) {
	t.Run("STOP para a esteira", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		testutil.WriteFile(t, dir, ".forge/runtime/STOP", "")
		s := &subidas{}
		rel, err := Passada(context.Background(), dir, depsDeTeste(s))
		require.NoError(t, err)
		assert.Empty(t, s.lista())
		assert.Equal(t, ResParado, rel.Acoes[0].Resultado)
	})
	t.Run("job de iniciativa inativa não abre sessão", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		s := &subidas{}
		deps := depsDeTeste(s)
		deps.Ativa = func(string, bus.Job) bool { return false }
		_, err := Passada(context.Background(), dir, deps)
		require.NoError(t, err)
		assert.Empty(t, s.lista())
	})
	t.Run("falha ao subir é relatada, sem pânico, e o texto é saneado", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		s := &subidas{err: errors.New("boom\x1b[2J" + strings.Repeat("x", 500))}
		rel, err := Passada(context.Background(), dir, depsDeTeste(s))
		require.NoError(t, err)
		assert.Equal(t, ResFalhou, rel.Acoes[0].Resultado)
		assert.NotContains(t, rel.Acoes[0].Motivo, "\x1b")
		assert.LessOrEqual(t, len(rel.Acoes[0].Motivo), 200)
	})
	t.Run("contexto cancelado não sobe nada", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		s := &subidas{}
		_, err := Passada(ctx, dir, depsDeTeste(s))
		require.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, s.lista())
	})
}

func TestCondutorEstadoCorrompidoGrandeOuSimbolicoNaoQuebra(t *testing.T) {
	t.Run("corrompido", func(t *testing.T) {
		dir := workerProject(t)
		testutil.WriteFile(t, dir, ".forge/runtime/condutor.json", "{nao e json")
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		s := &subidas{}
		rel, err := Passada(context.Background(), dir, depsDeTeste(s))
		require.NoError(t, err)
		assert.Len(t, s.lista(), 1)
		assert.NotEmpty(t, rel.Avisos)
		e, err := LerEstadoCondutor(dir)
		require.NoError(t, err, "a passada regravou um estado válido")
		assert.Equal(t, 1, e.Papeis[layout.RoleBuilder].Subidas)
	})
	t.Run("grande demais", func(t *testing.T) {
		dir := workerProject(t)
		testutil.WriteFile(t, dir, ".forge/runtime/condutor.json", strings.Repeat("a", maxEstadoCondutor+1))
		_, err := LerEstadoCondutor(dir)
		require.Error(t, err)
	})
	t.Run("link simbólico é recusado na leitura e na gravação", func(t *testing.T) {
		dir := workerProject(t)
		alvo := filepath.Join(t.TempDir(), "alvo.json")
		require.NoError(t, os.WriteFile(alvo, []byte(`{"schema":1,"papeis":{}}`), 0o600))
		require.NoError(t, os.MkdirAll(filepath.Dir(caminhoDoEstado(dir)), 0o755))
		require.NoError(t, os.Symlink(alvo, caminhoDoEstado(dir)))
		_, err := LerEstadoCondutor(dir)
		require.Error(t, err)
		require.Error(t, GravarEstadoCondutor(dir, novoEstadoCondutor()))
		b, _ := os.ReadFile(alvo)
		assert.Equal(t, `{"schema":1,"papeis":{}}`, string(b), "o alvo do link não é tocado")
	})
	t.Run("papel e dados fora da lista são descartados", func(t *testing.T) {
		dir := workerProject(t)
		testutil.WriteFile(t, dir, ".forge/runtime/condutor.json", `{"schema":1,"papeis":{"../x":{"subidas":5},"builder":{"ultima_subida":"ontem","subidas":-3}}}`)
		e, err := LerEstadoCondutor(dir)
		require.NoError(t, err)
		assert.Len(t, e.Papeis, 1)
		assert.Equal(t, PapelCondutor{}, e.Papeis[layout.RoleBuilder])
	})
}

// umaPassada encerra o laço depois da primeira passada: um teste nunca depende de dormir de verdade.
func umaPassada(context.Context, time.Duration) bool { return false }

func TestObservarUmaInstanciaPorProjeto(t *testing.T) {
	trava := func(dir string) string { return filepath.Join(dir, ".forge", "runtime", "condutor.lock") }
	t.Run("segundo condutor recusa", func(t *testing.T) {
		dir := workerProject(t)
		t1, err := AdquirirTravaCondutor(dir, func(int) bool { return true })
		require.NoError(t, err)
		defer t1.Liberar()
		_, err = AdquirirTravaCondutor(dir, func(int) bool { return true })
		require.ErrorIs(t, err, ErrCondutorAtivo)
	})
	t.Run("trava de processo morto é refeita", func(t *testing.T) {
		dir := workerProject(t)
		testutil.WriteFile(t, dir, ".forge/runtime/condutor.lock", "999999\n")
		t2, err := AdquirirTravaCondutor(dir, func(int) bool { return false })
		require.NoError(t, err)
		t2.Liberar()
		assert.NoFileExists(t, trava(dir))
	})
	t.Run("liberar não apaga trava de outro processo", func(t *testing.T) {
		dir := workerProject(t)
		testutil.WriteFile(t, dir, ".forge/runtime/condutor.lock", "1\n")
		(&TravaCondutor{path: trava(dir)}).Liberar()
		assert.FileExists(t, trava(dir))
	})
	t.Run("trava que é link simbólico é recusada", func(t *testing.T) {
		dir := workerProject(t)
		require.NoError(t, os.MkdirAll(filepath.Dir(trava(dir)), 0o755))
		require.NoError(t, os.Symlink(filepath.Join(t.TempDir(), "x"), trava(dir)))
		_, err := AdquirirTravaCondutor(dir, func(int) bool { return false })
		require.Error(t, err)
	})
	t.Run("o laço recusa quando já há condutor", func(t *testing.T) {
		dir := workerProject(t)
		t1, err := AdquirirTravaCondutor(dir, func(int) bool { return true })
		require.NoError(t, err)
		defer t1.Liberar()
		s := &subidas{}
		err = Observar(context.Background(), dir, OpcoesObservar{Intervalo: time.Minute, Deps: depsDeTeste(s), Vivo: func(int) bool { return true }, Espera: umaPassada})
		require.ErrorIs(t, err, ErrCondutorAtivo)
		assert.Empty(t, s.lista())
	})
}

func TestObservarLacoParaComContextoEDormeEntreAsPassadas(t *testing.T) {
	dir := workerProject(t)
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	s := &subidas{}
	ctx, cancel := context.WithCancel(context.Background())
	var esperas []time.Duration
	var saida strings.Builder
	encerrou := false
	err := Observar(ctx, dir, OpcoesObservar{
		Intervalo: 45 * time.Second, Deps: depsDeTeste(s), Out: &saida,
		Espera: func(c context.Context, d time.Duration) bool {
			esperas = append(esperas, d)
			if len(esperas) == 3 {
				cancel()
			}
			return c.Err() == nil
		},
		Encerrar: func() { encerrou = true },
	})
	require.NoError(t, err)
	assert.Equal(t, []time.Duration{45 * time.Second, 45 * time.Second, 45 * time.Second}, esperas)
	assert.True(t, encerrou, "os filhos são encerrados na saída")
	assert.NoFileExists(t, filepath.Join(dir, ".forge", "runtime", "condutor.lock"), "a trava é solta")
	assert.Contains(t, saida.String(), "[condutor] builder: subiu")
	assert.Len(t, s.lista(), 1, "as outras passadas caem na graça de subida")
}

func TestObservarRecusaIntervaloAbaixoDoMinimoNoPacote(t *testing.T) {
	dir := workerProject(t)
	for _, d := range []time.Duration{time.Nanosecond, 29 * time.Second, -time.Minute} {
		err := Observar(context.Background(), dir, OpcoesObservar{Intervalo: d, Deps: depsDeTeste(&subidas{}), Espera: umaPassada})
		require.Error(t, err, d.String())
	}
	assert.NoFileExists(t, filepath.Join(dir, ".forge", "runtime", "condutor.lock"))
}

func TestObservarDryRunNaoTomaTravaNemGrava(t *testing.T) {
	dir := workerProject(t)
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	antes := fotografia(t, dir)
	s := &subidas{}
	deps := depsDeTeste(s)
	deps.DryRun = true
	ctx, cancel := context.WithCancel(context.Background())
	require.NoError(t, Observar(ctx, dir, OpcoesObservar{Intervalo: 30 * time.Second, Deps: deps,
		Espera: func(context.Context, time.Duration) bool { cancel(); return false }}))
	assert.Empty(t, s.lista())
	assert.Equal(t, antes, fotografia(t, dir))
}

func TestLancadorDeWorkersRecusaPapelForaDaLista(t *testing.T) {
	l, err := NovoLancadorDeWorkers()
	require.NoError(t, err)
	defer l.Encerrar()
	for _, papel := range []string{"discovery", "builder; rm -rf /", "--role", "", "../builder"} {
		require.Error(t, l.Subir(context.Background(), t.TempDir(), papel), papel)
	}
}

func TestObservarSemVCSNemModuloNaoChamaCLI(t *testing.T) {
	dir := workerProject(t)
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", "| VCS / Work Item System | nenhum |\n| Módulos permitidos | nenhum |\n")
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	var comandos []string
	git := func(_ string, args ...string) (string, error) {
		comandos = append(comandos, "git "+strings.Join(args, " "))
		if args[0] == "remote" {
			return "", errors.New("sem remoto")
		}
		return "ok", nil
	}
	itens := ChecarPrincipalERemoto(dir, "main", git)
	assert.False(t, PreflightBlocked(itens), "VCS nenhum segue local, sem remoto")
	s := &subidas{}
	_, err := Passada(context.Background(), dir, depsDeTeste(s))
	require.NoError(t, err)
	assert.Equal(t, []string{layout.RoleBuilder}, s.lista())
	for _, c := range comandos {
		assert.True(t, strings.HasPrefix(c, "git "), "só git: %s", c)
		assert.NotContains(t, c, "gh ")
		assert.NotContains(t, c, "az ")
	}
}
