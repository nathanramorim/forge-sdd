package pipeline

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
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
	caminho := func(dir string) string { return filepath.Join(dirDaTravaCondutor(dir), chaveTravaCondutor+".lock") }
	t.Run("segundo condutor recusa e diz como limpar", func(t *testing.T) {
		dir := workerProject(t)
		t1, err := AdquirirTravaCondutor(dir, time.Minute, now)
		require.NoError(t, err)
		defer t1.Liberar()
		_, err = AdquirirTravaCondutor(dir, time.Minute, now.Add(time.Second))
		require.ErrorIs(t, err, ErrCondutorAtivo)
		assert.Contains(t, err.Error(), caminho(dir))
		assert.Contains(t, err.Error(), "apague")
	})
	t.Run("trava órfã (lease vencida) é refeita e liberar apaga", func(t *testing.T) {
		dir := workerProject(t)
		t1, err := AdquirirTravaCondutor(dir, time.Minute, now)
		require.NoError(t, err)
		_ = t1 // o dono "morreu" sem liberar
		t2, err := AdquirirTravaCondutor(dir, time.Minute, now.Add(leaseMinimaDaTrava+time.Second))
		require.NoError(t, err)
		t2.Liberar()
		assert.NoFileExists(t, caminho(dir))
	})
	t.Run("PID reciclado não mantém a trava viva: vale a lease", func(t *testing.T) {
		dir := workerProject(t)
		// Trava gravada por um PID que hoje é de outro programa (este mesmo processo): lease vencida.
		_, err := AdquirirTravaCondutor(dir, time.Minute, now.Add(-time.Hour))
		require.NoError(t, err)
		t2, err := AdquirirTravaCondutor(dir, time.Minute, now)
		require.NoError(t, err, "lease vencida vale como órfã mesmo com o PID vivo")
		t2.Liberar()
	})
	t.Run("duas aquisições simultâneas sobre trava órfã: só uma vence", func(t *testing.T) {
		for rodada := 0; rodada < 20; rodada++ {
			dir := workerProject(t)
			_, err := AdquirirTravaCondutor(dir, time.Minute, now.Add(-time.Hour))
			require.NoError(t, err)
			var venceram, recusaram atomic.Int32
			var wg sync.WaitGroup
			largada := make(chan struct{})
			for i := 0; i < 8; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-largada
					tr, err := AdquirirTravaCondutor(dir, time.Minute, now)
					if err == nil {
						venceram.Add(1)
						_ = tr
					} else if errors.Is(err, ErrCondutorAtivo) {
						recusaram.Add(1)
					}
				}()
			}
			close(largada)
			wg.Wait()
			assert.EqualValues(t, 1, venceram.Load(), "rodada %d: só uma aquisição vence", rodada)
			assert.EqualValues(t, 7, recusaram.Load())
		}
	})
	t.Run("renovar estende a lease; perder a posse para o laço", func(t *testing.T) {
		dir := workerProject(t)
		t1, err := AdquirirTravaCondutor(dir, time.Minute, now)
		require.NoError(t, err)
		require.NoError(t, t1.Renovar(now.Add(time.Minute)))
		require.NoError(t, os.Remove(caminho(dir)))
		require.Error(t, t1.Renovar(now.Add(2*time.Minute)))
	})
	t.Run("trava que é link simbólico é recusada", func(t *testing.T) {
		dir := workerProject(t)
		require.NoError(t, os.MkdirAll(dirDaTravaCondutor(dir), 0o755))
		alvo := filepath.Join(t.TempDir(), "x")
		require.NoError(t, os.Symlink(alvo, caminho(dir)))
		t1, err := AdquirirTravaCondutor(dir, time.Minute, now)
		if err == nil {
			t1.Liberar()
		}
		_, errAlvo := os.Stat(alvo)
		assert.Error(t, errAlvo, "nada é gravado através do link")
	})
	t.Run("o laço recusa quando já há condutor", func(t *testing.T) {
		dir := workerProject(t)
		t1, err := AdquirirTravaCondutor(dir, time.Minute, now)
		require.NoError(t, err)
		defer t1.Liberar()
		s := &subidas{}
		err = Observar(context.Background(), dir, OpcoesObservar{Intervalo: time.Minute, Deps: depsDeTeste(s), Espera: umaPassada})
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
	assert.NoFileExists(t, filepath.Join(dirDaTravaCondutor(dir), chaveTravaCondutor+".lock"), "a trava é solta")
	assert.Contains(t, saida.String(), "[condutor] builder: subiu")
	assert.Len(t, s.lista(), 1, "as outras passadas caem na graça de subida")
}

func TestObservarParaQuandoPerdeATrava(t *testing.T) {
	dir := workerProject(t)
	s := &subidas{}
	chamadas := 0
	err := Observar(context.Background(), dir, OpcoesObservar{Intervalo: time.Minute, Deps: depsDeTeste(s),
		Espera: func(context.Context, time.Duration) bool {
			chamadas++
			_ = os.Remove(filepath.Join(dirDaTravaCondutor(dir), chaveTravaCondutor+".lock")) // outra instância tomou a posse
			return true
		}})
	require.Error(t, err)
	assert.Equal(t, 1, chamadas, "perdeu a trava: não faz outra passada")
}

func TestObservarRecusaIntervaloAbaixoDoMinimoNoPacote(t *testing.T) {
	dir := workerProject(t)
	for _, d := range []time.Duration{time.Nanosecond, 29 * time.Second, -time.Minute} {
		err := Observar(context.Background(), dir, OpcoesObservar{Intervalo: d, Deps: depsDeTeste(&subidas{}), Espera: umaPassada})
		require.Error(t, err, d.String())
	}
	assert.NoFileExists(t, filepath.Join(dirDaTravaCondutor(dir), chaveTravaCondutor+".lock"))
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

func TestCondutorLimitaSubidasComRecuoEParaComMensagemClara(t *testing.T) {
	dir := workerProject(t)
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	s := &subidas{}
	deps := depsDeTeste(s) // o worker sobe e morre: nunca aparece como presente
	em := func(d time.Duration) RelatorioCondutor {
		deps.Now = func() time.Time { return now.Add(d) }
		rel, err := Passada(context.Background(), dir, deps)
		require.NoError(t, err)
		return rel
	}
	assert.Equal(t, ResSubiu, em(0).Acoes[0].Resultado)
	assert.Equal(t, ResRecente, em(20 * time.Second).Acoes[0].Resultado, "recuo de 30 s")
	assert.Equal(t, ResSubiu, em(31 * time.Second).Acoes[0].Resultado)
	assert.Equal(t, ResRecente, em(61 * time.Second).Acoes[0].Resultado, "recuo dobra: 60 s")
	assert.Equal(t, ResSubiu, em(95 * time.Second).Acoes[0].Resultado)
	assert.Equal(t, ResRecente, em(200 * time.Second).Acoes[0].Resultado, "recuo de 120 s")
	rel := em(220 * time.Second)
	assert.Equal(t, ResCaiu, rel.Acoes[0].Resultado, "três subidas em 10 min: para")
	assert.Contains(t, rel.Acoes[0].Motivo, "subiu 3 vezes")
	assert.Contains(t, rel.Acoes[0].Motivo, "log")
	assert.Len(t, s.lista(), 3)
	assert.Equal(t, ResCaiu, em(5 * time.Minute).Acoes[0].Resultado)
	assert.Equal(t, ResSubiu, em(11 * time.Minute).Acoes[0].Resultado, "passada a janela, tenta de novo")
	assert.Len(t, s.lista(), 4)
}

func TestCondutorLimiteVaiAlemDoArquivoDeEstado(t *testing.T) {
	dir := workerProject(t)
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	// O estado é um link simbólico: nem lê nem grava, e a memória do laço segura o limite.
	require.NoError(t, os.MkdirAll(filepath.Dir(caminhoDoEstado(dir)), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(t.TempDir(), "x.json"), caminhoDoEstado(dir)))
	s := &subidas{}
	deps := depsDeTeste(s)
	deps.Memoria = &EstadoCondutor{}
	var ultimo RelatorioCondutor
	for _, d := range []time.Duration{0, 31 * time.Second, 95 * time.Second, 300 * time.Second} {
		deps.Now = func() time.Time { return now.Add(d) }
		var err error
		ultimo, err = Passada(context.Background(), dir, deps)
		require.NoError(t, err)
	}
	assert.Len(t, s.lista(), 3)
	assert.Equal(t, ResCaiu, ultimo.Acoes[0].Resultado)
}

func TestCondutorNaoSobeSemSaberSeHaWorkerVivo(t *testing.T) {
	dir := workerProject(t)
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	s := &subidas{}
	deps := depsDeTeste(s)
	deps.Presentes = func(string) ([]monitor.WorkerAtivo, error) { return nil, errors.New("ps falhou") }
	rel, err := Passada(context.Background(), dir, deps)
	require.NoError(t, err)
	assert.Equal(t, ResSemVista, rel.Acoes[0].Resultado)
	assert.Empty(t, s.lista())
	assert.NotEmpty(t, rel.Avisos)
}

func TestCondutorDryRunNaoVaiARedeNemEscreveEmRefs(t *testing.T) {
	const rel = "sdd/discovery/77-auth-oauth/status.md"
	dir := workerProject(t)
	testutil.ComitaNaPrincipal(t, dir, rel, "# Status\n\nAprovação da spec: pendente\n", true)
	origem := strings.TrimSpace(testutil.Git(t, dir, "remote", "get-url", "origin"))
	outro := filepath.Join(t.TempDir(), "outro")
	testutil.Git(t, filepath.Dir(outro), "clone", "-q", origem, outro)
	testutil.Git(t, outro, "config", "user.email", "t@t")
	testutil.Git(t, outro, "config", "user.name", "t")
	testutil.WriteFile(t, outro, rel, "# Status\n\nAprovação da spec: aprovada\n")
	testutil.Git(t, outro, "add", "-f", "--", rel)
	testutil.Git(t, outro, "commit", "-q", "-m", "o dono mescla")
	testutil.Git(t, outro, "push", "-q", "origin", "main")
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	ref := func() string { return strings.TrimSpace(testutil.Git(t, dir, "rev-parse", "refs/remotes/origin/main")) }
	antes := ref()

	s := &subidas{}
	deps := depsDeTeste(s)
	deps.Ativa = nil // o filtro real
	deps.DryRun = true
	r, err := Passada(context.Background(), dir, deps)
	require.NoError(t, err)
	assert.Equal(t, antes, ref(), "dry-run não faz fetch")
	assert.Equal(t, ResSemJob, r.Acoes[0].Resultado, "sem rede, a aprovação nova ainda não é vista")

	deps.DryRun = false
	deps.Subir = s.Subir
	_, err = Passada(context.Background(), dir, deps)
	require.NoError(t, err)
	assert.NotEqual(t, antes, ref(), "fora do dry-run o filtro busca a principal")
	assert.Equal(t, []string{layout.RoleBuilder}, s.lista())
}

// simula10Minutos faz passadas a cada 31 s por 10 min e devolve o último resultado do builder.
func simula10Minutos(t *testing.T, dir string, deps DepsCondutor, antesDePassada func(passo int)) string {
	t.Helper()
	ultimo := ""
	for passo := 0; passo*31 < 600; passo++ {
		if antesDePassada != nil {
			antesDePassada(passo)
		}
		d := time.Duration(passo*31) * time.Second
		deps.Now = func() time.Time { return now.Add(d) }
		rel, err := Passada(context.Background(), dir, deps)
		require.NoError(t, err)
		ultimo = rel.Acoes[0].Resultado
	}
	return ultimo
}

func TestCondutorLimiteSobrevivePastaDeRuntimeSemEscritaOuEstadoApagado(t *testing.T) {
	t.Run("estado apagado entre passadas", func(t *testing.T) {
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		s := &subidas{}
		deps := depsDeTeste(s)
		deps.Memoria = &EstadoCondutor{}
		ultimo := simula10Minutos(t, dir, deps, func(int) { _ = os.Remove(caminhoDoEstado(dir)) })
		assert.Len(t, s.lista(), 3, "no máximo 3 subidas em 10 min, mesmo apagando o estado")
		assert.Equal(t, ResCaiu, ultimo)
	})
	t.Run("pasta de runtime sem permissão de escrita", func(t *testing.T) {
		if os.Getuid() == 0 || runtime.GOOS == "windows" {
			t.Skip("permissão de pasta não vale para root nem no Windows")
		}
		dir := workerProject(t)
		seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
		rt := layout.ForgeRuntime(dir)
		require.NoError(t, os.MkdirAll(rt, 0o755))
		require.NoError(t, os.Chmod(rt, 0o555))
		t.Cleanup(func() { _ = os.Chmod(rt, 0o755) })
		s := &subidas{}
		deps := depsDeTeste(s)
		deps.Memoria = &EstadoCondutor{}
		ultimo := simula10Minutos(t, dir, deps, nil)
		assert.Len(t, s.lista(), 3)
		assert.Equal(t, ResCaiu, ultimo)
	})
	t.Run("a memória vale o mais restritivo", func(t *testing.T) {
		a := novoEstadoCondutor()
		a.registraSubida(layout.RoleBuilder, now)
		b := novoEstadoCondutor()
		b.registraSubida(layout.RoleBuilder, now.Add(10*time.Second))
		b.registraSubida(layout.RoleBuilder, now.Add(40*time.Second))
		f := fundirEstados(a, b)
		assert.Len(t, f.subidasNaJanela(layout.RoleBuilder, now.Add(time.Minute)), 3)
		assert.Equal(t, 2, f.Papeis[layout.RoleBuilder].Subidas)
	})
}

func TestObservarRenovaALeaseDuranteAPassadaLonga(t *testing.T) {
	dir := workerProject(t)
	seedJob(t, dir, layout.RoleBuilder, "job-1", bus.TypeFeatureBuild, bus.PriorityNormal, now)
	seedJob(t, dir, layout.RoleReviewer, "pr-1", bus.TypePRReview, bus.PriorityNormal, now)
	relogio := now
	agora := func() time.Time { return relogio }
	s := &subidas{}
	deps := depsDeTeste(s)
	deps.Now = agora
	// Cada consulta de iniciativa "demora" 4 min (rede travada): a passada dura 8 min, mais que a lease de 5.
	deps.Ativa = func(string, bus.Job) bool { relogio = relogio.Add(4 * time.Minute); return true }
	passadas := 0
	err := Observar(context.Background(), dir, OpcoesObservar{Intervalo: time.Minute, Deps: deps,
		Espera: func(context.Context, time.Duration) bool { passadas++; return passadas < 2 }})
	require.NoError(t, err, "uma passada maior que a lease não mata o condutor")
	assert.Equal(t, 2, passadas)
}
