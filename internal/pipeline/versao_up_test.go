package pipeline

import (
	"errors"
	"path/filepath"
	"sort"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// psProjetos é um ps falso (TST-04): cada processo é pid -> comando completo; sem tmux. O mapa é
// lido a cada chamada, para simular processos que morrem entre duas leituras.
func psProjetos(procs *map[int]string) monitor.CommandRunner {
	return func(name string, _ ...string) ([]byte, error) {
		if name != "ps" {
			return nil, syscall.ENOENT
		}
		out := "PID PPID %CPU RSS ELAPSED COMMAND\n"
		for pid, cmd := range *procs {
			out += strconv.Itoa(pid) + " 1 0.0 1000 01:00 " + cmd + "\n"
		}
		return []byte(out), nil
	}
}

// sinaisFalsos registra cada sinal e reprova o PID fora da lista permitida.
type sinaisFalsos struct {
	t         *testing.T
	permitido map[int]bool
	enviados  []int
}

func (s *sinaisFalsos) sinal(pid int, sig syscall.Signal) error {
	if !s.permitido[pid] {
		s.t.Errorf("SIGTERM no pid %d, fora dos workers do projeto", pid)
	}
	assert.Equal(s.t, syscall.SIGTERM, sig)
	s.enviados = append(s.enviados, pid)
	return nil
}

func workerCmd(dir, papel string) string {
	return "/usr/local/bin/forge-sdd worker --role " + papel + " --name forge-" + papel + " --dir " + dir
}

// registrar grava o registro do worker no projeto dir, como o worker 5.3.5+ faz ao iniciar.
func registrar(t *testing.T, dir string, pid int, papel string) {
	t.Helper()
	require.NoError(t, monitor.GravarRegistro(dir, monitor.RegistroWorker{
		Nome: "forge-" + papel, Papel: papel, PID: pid, Versao: "5.3.5-beta", Bin: "/usr/local/bin/forge-sdd",
		IniciadoEm: inicioDoPsFalso(),
	}))
}

// inicioDoPsFalso é o iniciado_em que bate com o etime 01:00 do ps falso.
func inicioDoPsFalso() string {
	return time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
}

// semEspera troca a espera do Reiniciar por um contador (nenhum teste dorme).
func semEspera(t *testing.T) *int {
	t.Helper()
	n := 0
	orig := esperaReinicio
	esperaReinicio = func() { n++ }
	t.Cleanup(func() { esperaReinicio = orig })
	return &n
}

func TestReiniciar_SoSinalizaWorkersDoProjeto(t *testing.T) {
	semEspera(t)
	base := t.TempDir()
	dir, outro, irmao := filepath.Join(base, "proj"), t.TempDir(), filepath.Join(base, "proj-2")
	irmaoEspaco := filepath.Join(base, "proj 2")
	aninhado := filepath.Join(dir, ".claude", "worktrees", "agente")
	procs := map[int]string{
		101: workerCmd(dir, "builder"),
		102: workerCmd(dir, "reviewer"),
		201: workerCmd(outro, "builder"),  // worker de outro projeto
		202: workerCmd(irmao, "reviewer"), // projeto irmão: o caminho dele começa com o deste
		203: "bash -c cd " + irmao + " && forge-sdd worker --role builder",
		// Irmão com espaço no nome, como o ps mostra a janela do sistema no Linux/WSL.
		204: "bash -lc cd '" + irmaoEspaco + "' && /usr/local/bin/forge-sdd worker --role builder; exec bash",
		205: "/usr/local/bin/forge-sdd worker --role builder --name forge-builder",
		// Projeto forge aninhado (worktree dentro deste).
		206: workerCmd(aninhado, "builder"),
		301: "claude -n forge-discovery --dir " + dir,
		401: "/usr/bin/vim notas.txt",
	}
	registrar(t, dir, 101, "builder")
	registrar(t, dir, 102, "reviewer")
	registrar(t, outro, 201, "builder")
	registrar(t, irmao, 202, "reviewer")
	registrar(t, irmaoEspaco, 205, "builder")
	registrar(t, aninhado, 206, "builder")
	runner := psProjetos(&procs)
	ativos, err := monitor.WorkersAtivos(dir, runner)
	require.NoError(t, err)

	plano, err := PlanoDeReinicio(TmuxSessionName(dir), false, ativos)
	require.NoError(t, err)
	assert.Empty(t, plano.Kill, "sem sessão tmux, nada de kill-session")
	pids := append([]int(nil), plano.PIDs...)
	sort.Ints(pids)
	assert.Equal(t, []int{101, 102}, pids, "só os workers do registro deste projeto")

	s := &sinaisFalsos{t: t, permitido: map[int]bool{101: true, 102: true}}
	f := &fakeTmux{}
	res, err := Reiniciar(dir, plano, f, runner, s.sinal)
	require.NoError(t, err)
	sort.Ints(res.Sinalizados)
	assert.Equal(t, []int{101, 102}, res.Sinalizados)
	for pid, motivo := range map[int]string{
		201: "o worker de outro projeto",
		202: "o worker do projeto irmão (proj-2)",
		203: "o shell do painel do projeto irmão",
		204: "o shell do irmão 'proj 2'",
		205: "o worker do irmão 'proj 2'",
		206: "o worker do projeto aninhado",
		301: "o agente da Discovery",
	} {
		assert.NotContains(t, s.enviados, pid, motivo+" não recebe sinal")
	}
	assert.Empty(t, f.runs, "nas janelas do sistema o tmux não é chamado")
}

func TestReiniciar_SemRegistroNaoSinalizaEListaAoUsuario(t *testing.T) {
	semEspera(t)
	dir := t.TempDir()
	procs := map[int]string{
		101: "/opt/forge/forge-sdd worker --role builder --dir " + dir, // anterior à 5.3.5, sem registro
		102: workerCmd(dir, "reviewer"),
	}
	registrar(t, dir, 102, "reviewer")
	runner := psProjetos(&procs)
	ativos, err := monitor.WorkersAtivos(dir, runner)
	require.NoError(t, err)
	plano, err := PlanoDeReinicio(TmuxSessionName(dir), false, ativos)
	require.NoError(t, err)
	assert.Equal(t, []int{102}, plano.PIDs)
	require.Len(t, plano.SemRegistro, 1)
	assert.Equal(t, 101, plano.SemRegistro[0].PID)
	assert.Equal(t, []string{"kill -TERM 102"}, plano.Linhas(), "o sem registro não aparece como sinal")
	assert.Contains(t, FormatarSemRegistro(plano.SemRegistro), "pid 101: /opt/forge/forge-sdd worker --role builder")

	s := &sinaisFalsos{t: t, permitido: map[int]bool{102: true}}
	res, err := Reiniciar(dir, plano, &fakeTmux{}, runner, s.sinal)
	require.NoError(t, err)
	assert.Equal(t, []int{102}, res.Sinalizados)
	require.Len(t, res.Abertos, 1, "o sem registro continua aberto e volta para o usuário")
	assert.Equal(t, 101, res.Abertos[0].PID)
	e := &ErrWorkersSemRegistroAbertos{Workers: res.Abertos}
	assert.Contains(t, e.Error(), "feche-os à mão")
}

func TestReiniciar_TmuxLevaOsSemRegistroDaSessao(t *testing.T) {
	esperas := semEspera(t)
	dir := t.TempDir()
	procs := map[int]string{101: workerCmd(dir, "builder"), 102: workerCmd(dir, "reviewer")}
	registrar(t, dir, 101, "builder")
	runner := psProjetos(&procs)
	ativos, err := monitor.WorkersAtivos(dir, runner)
	require.NoError(t, err)
	sessao := TmuxSessionName(dir)
	plano, err := PlanoDeReinicio(sessao, true, ativos)
	require.NoError(t, err)
	assert.Equal(t, []string{"tmux", "kill-session", "-t", "=" + sessao}, plano.Kill, "alvo exato")

	f := &fakeTmux{}
	// O 102 (sem registro, painel da sessão) só some do ps na terceira leitura.
	leituras := 0
	contando := func(name string, args ...string) ([]byte, error) {
		if name == "ps" {
			leituras++
			if leituras == 3 {
				delete(procs, 102)
			}
		}
		return runner(name, args...)
	}
	s := &sinaisFalsos{t: t, permitido: map[int]bool{101: true}}
	res, err := Reiniciar(dir, plano, f, contando, s.sinal)
	require.NoError(t, err)
	assert.Equal(t, []int{101}, res.Sinalizados)
	assert.Empty(t, res.Abertos, "o kill-session levou o sem registro")
	assert.Equal(t, 2, *esperas)
	assert.Equal(t, [][]string{plano.Kill}, f.runs)
	assert.Nil(t, f.attached, "reiniciar não conecta: quem conecta é o plano de criação")
}

func TestReiniciar_ReconfereNaHoraDoSinal(t *testing.T) {
	semEspera(t)
	dir := t.TempDir()
	procs := map[int]string{101: workerCmd(dir, "builder"), 102: workerCmd(dir, "reviewer")}
	registrar(t, dir, 101, "builder")
	registrar(t, dir, 102, "reviewer")
	runner := psProjetos(&procs)
	ativos, err := monitor.WorkersAtivos(dir, runner)
	require.NoError(t, err)
	plano, err := PlanoDeReinicio(TmuxSessionName(dir), true, ativos)
	require.NoError(t, err)
	// O kill-session derruba o 101; o PID 102 vira outro programa; o 999 nasce depois.
	tmux := &tmuxQueMata{fakeTmux: &fakeTmux{}, aoMatar: func() {
		delete(procs, 101)
		procs[102] = "/usr/bin/vim notas.txt"
		procs[999] = workerCmd(dir, "builder")
	}}
	registrar(t, dir, 999, "builder")
	s := &sinaisFalsos{t: t, permitido: map[int]bool{}}
	res, err := Reiniciar(dir, plano, tmux, runner, s.sinal)
	require.NoError(t, err)
	assert.Empty(t, res.Sinalizados, "morto, reaproveitado e novo: ninguém recebe sinal")
}

// Registro deste projeto cujo PID agora é de um worker forge de outro projeto, com início
// diferente do registrado: é registro velho, nunca recebe sinal.
func TestReiniciar_PIDReaproveitadoPorWorkerDeOutroProjetoNaoRecebeSinal(t *testing.T) {
	semEspera(t)
	dir, outroDir := t.TempDir(), t.TempDir()
	procs := map[int]string{101: workerCmd(dir, "builder"), 500: workerCmd(outroDir, "reviewer")}
	registrar(t, dir, 101, "builder")
	require.NoError(t, monitor.GravarRegistro(dir, monitor.RegistroWorker{
		Nome: "forge-reviewer", Papel: "reviewer", PID: 500, Versao: "5.3.5-beta", Bin: "/usr/local/bin/forge-sdd",
		IniciadoEm: time.Now().Add(-5 * time.Hour).UTC().Format(time.RFC3339),
	}))
	runner := psProjetos(&procs)
	ativos, err := monitor.WorkersAtivos(dir, runner)
	require.NoError(t, err)
	plano, err := PlanoDeReinicio(TmuxSessionName(dir), false, ativos)
	require.NoError(t, err)
	assert.Equal(t, []int{101}, plano.PIDs, "o PID 500 não entra no plano")
	assert.Empty(t, plano.SemRegistro, "nem como worker deste projeto sem registro")

	// Mesmo que o plano viesse com ele (registro lido antes), a reconferência na hora do sinal barra.
	plano.PIDs = append(plano.PIDs, 500)
	s := &sinaisFalsos{t: t, permitido: map[int]bool{101: true}}
	res, err := Reiniciar(dir, plano, &fakeTmux{}, runner, s.sinal)
	require.NoError(t, err)
	assert.Equal(t, []int{101}, res.Sinalizados)
	assert.NotContains(t, s.enviados, 500)
}

type tmuxQueMata struct {
	*fakeTmux
	aoMatar func()
}

func (m *tmuxQueMata) Run(argv []string) error {
	if argv[1] == "kill-session" {
		m.aoMatar()
	}
	return m.fakeTmux.Run(argv)
}

func TestReiniciar_FalhaNoKillSessionNaoSinaliza(t *testing.T) {
	dir := t.TempDir()
	procs := map[int]string{101: workerCmd(dir, "builder")}
	registrar(t, dir, 101, "builder")
	runner := psProjetos(&procs)
	ativos, err := monitor.WorkersAtivos(dir, runner)
	require.NoError(t, err)
	plano, err := PlanoDeReinicio(TmuxSessionName(dir), true, ativos)
	require.NoError(t, err)
	s := &sinaisFalsos{t: t, permitido: map[int]bool{}}
	_, err = Reiniciar(dir, plano, &fakeTmux{failAt: "kill-session"}, runner, s.sinal)
	require.Error(t, err)
	assert.Empty(t, s.enviados)
}

func TestReiniciar_ErroDeSinalAparece(t *testing.T) {
	dir := t.TempDir()
	procs := map[int]string{101: workerCmd(dir, "builder"), 102: workerCmd(dir, "reviewer")}
	registrar(t, dir, 101, "builder")
	registrar(t, dir, 102, "reviewer")
	plano := PlanoReinicio{PIDs: []int{101, 102}}
	sinal := func(pid int, _ syscall.Signal) error {
		if pid == 101 {
			return errors.New("operation not permitted")
		}
		return nil
	}
	res, err := Reiniciar(dir, plano, &fakeTmux{}, psProjetos(&procs), sinal)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pid 101")
	assert.Equal(t, []int{102}, res.Sinalizados)
}

func TestPlanoDeReinicio_SessaoInvalidaRecusa(t *testing.T) {
	for _, nome := range []string{"", "forge", "x; rm -rf /", "outra-sessao"} {
		_, err := PlanoDeReinicio(nome, true, nil)
		assert.Error(t, err, "nome %q", nome)
	}
	reg := monitor.OrigemRegistro
	p, err := PlanoDeReinicio("x; rm -rf /", false, []monitor.WorkerAtivo{{PID: 1, Origem: reg}, {PID: 0, Origem: reg}, {PID: 7, Origem: reg}, {PID: 7, Origem: reg}})
	require.NoError(t, err, "sem sessão o nome nem é usado")
	assert.Equal(t, []int{7}, p.PIDs, "PID 0 e 1 nunca entram; repetido entra uma vez")
	assert.Equal(t, []string{"kill -TERM 7"}, p.Linhas())
}

func TestConferirVersaoDasJanelas(t *testing.T) {
	dir := t.TempDir()
	procs := map[int]string{101: workerCmd(dir, "builder"), 102: workerCmd(dir, "reviewer")}
	runner := psProjetos(&procs)
	require.NoError(t, monitor.GravarRegistro(dir, monitor.RegistroWorker{Nome: "forge-builder", Papel: "builder", PID: 101, Versao: "5.3.5-beta", Bin: "/usr/local/bin/forge-sdd", IniciadoEm: inicioDoPsFalso()}))
	require.NoError(t, monitor.GravarRegistro(dir, monitor.RegistroWorker{Nome: "forge-reviewer", Papel: "reviewer", PID: 102, Versao: "5.3.5-beta", Bin: "/usr/local/bin/forge-sdd", IniciadoEm: inicioDoPsFalso()}))

	outros, err := ConferirVersaoDasJanelas(dir, "5.3.5-beta", runner)
	require.NoError(t, err)
	assert.Empty(t, outros, "mesma versão: nada a recusar")

	outros, err = ConferirVersaoDasJanelas(dir, "5.3.6-beta", runner)
	require.NoError(t, err)
	assert.Len(t, outros, 2)

	procs[103] = "/home/u/.cache/forge-sdd/5.3.1-beta/forge-sdd worker --role builder --dir " + dir
	procs[104] = "forge-sdd worker --role reviewer --dir " + dir
	outros, err = ConferirVersaoDasJanelas(dir, "dev", runner)
	require.NoError(t, err)
	require.Len(t, outros, 1, "binário dev não compara versão; só o anterior bloqueia")
	assert.Equal(t, 104, outros[0].PID)
	assert.Equal(t, monitor.OrigemAnterior, outros[0].Origem)

	_, err = ConferirVersaoDasJanelas(dir, "5.3.5-beta", func(string, ...string) ([]byte, error) { return nil, syscall.ENOENT })
	assert.Error(t, err, "sem ps a conferência devolve o erro, sem inventar workers")
}

func TestErrJanelasDeOutraVersao_Mensagem(t *testing.T) {
	ws := []monitor.WorkerAtivo{
		{Nome: "forge-builder", PID: 11, Versao: "5.3.1-beta", Origem: monitor.OrigemCaminho},
		{Nome: "forge-reviewer", PID: 12, Versao: "5.3.1-beta", Origem: monitor.OrigemRegistro},
	}
	e := &ErrJanelasDeOutraVersao{Workers: ws, Versao: "5.3.5-beta", Tmux: true}
	assert.Equal(t, "a sessão forge já tem workers da 5.3.1-beta; rode forge up --reiniciar para fechá-la e abrir com a 5.3.5-beta", e.Error())
	e = &ErrJanelasDeOutraVersao{Workers: []monitor.WorkerAtivo{{PID: 13, Origem: monitor.OrigemAnterior}}, Versao: "5.3.5-beta"}
	assert.Equal(t, "o projeto já tem workers da versão anterior à 5.3.5; rode forge up --reiniciar para encerrá-los e abrir com a 5.3.5-beta", e.Error())
	assert.Equal(t, "  forge-builder pid 11 versão 5.3.1-beta (caminho)\n  forge-reviewer pid 12 versão 5.3.1-beta (registro)\n", FormatarWorkers(ws))
	assert.Equal(t, "  worker pid 13 versão desconhecida (anterior)\n", FormatarWorkers(e.Workers))
}
