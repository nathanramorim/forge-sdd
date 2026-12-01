package harness

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var t0 = time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)

func TestLock_AdquireRenovaELibera(t *testing.T) {
	dir := t.TempDir()
	l, err := AdquirirLock(dir, "104-x", "a", time.Minute, t0)
	require.NoError(t, err)
	require.NoError(t, l.Renovar(t0.Add(30*time.Second)))
	info, err := lerLock(l.Caminho())
	require.NoError(t, err)
	assert.Equal(t, t0.Add(90*time.Second), info.Expira)
	require.NoError(t, l.Liberar())
	require.NoError(t, l.Liberar(), "liberar duas vezes não é erro")
	_, err = AdquirirLock(dir, "104-x", "b", time.Minute, t0)
	assert.NoError(t, err)
}

func TestLock_SegundoDonoRecusado(t *testing.T) {
	dir := t.TempDir()
	_, err := AdquirirLock(dir, "104-x", "a", time.Minute, t0)
	require.NoError(t, err)
	_, err = AdquirirLock(dir, "104-x", "b", time.Minute, t0.Add(30*time.Second))
	assert.ErrorIs(t, err, ErrLockOcupado)
	_, err = AdquirirLock(dir, "104-outra", "b", time.Minute, t0)
	assert.NoError(t, err, "outra iniciativa não é afetada")
}

func TestLock_OrfaoExpiradoERecuperado(t *testing.T) {
	dir := t.TempDir()
	_, err := AdquirirLock(dir, "104-x", "morto", time.Minute, t0) // processo "morre" sem liberar
	require.NoError(t, err)
	l, err := AdquirirLock(dir, "104-x", "vivo", time.Minute, t0.Add(2*time.Minute))
	require.NoError(t, err)
	info, err := lerLock(l.Caminho())
	require.NoError(t, err)
	assert.Equal(t, "vivo", info.Dono)
	orfaos, _ := filepath.Glob(filepath.Join(dir, "*.orfao.*"))
	assert.Empty(t, orfaos, "o arquivo órfão não pode sobrar")
}

func TestLock_ArquivoCorrompidoETratadoComoOrfao(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "104-x.lock"), []byte("{lixo"), 0o644))
	_, err := AdquirirLock(dir, "104-x", "a", time.Minute, t0)
	assert.NoError(t, err)
}

func TestLock_DonoAntigoNaoLiberaNemRenovaLockTomado(t *testing.T) {
	dir := t.TempDir()
	antigo, err := AdquirirLock(dir, "104-x", "antigo", time.Minute, t0)
	require.NoError(t, err)
	_, err = AdquirirLock(dir, "104-x", "novo", time.Minute, t0.Add(5*time.Minute))
	require.NoError(t, err)
	assert.ErrorIs(t, antigo.Renovar(t0.Add(6*time.Minute)), ErrLockPerdido)
	assert.ErrorIs(t, antigo.Liberar(), ErrLockPerdido)
}

func TestLock_ParametrosInvalidos(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		ini, dono string
		lease     time.Duration
	}{
		{"", "a", time.Minute}, {"104-x", "", time.Minute}, {"104-x", "a", 0}, {"x", "a", time.Minute},
	} {
		_, err := AdquirirLock(dir, c.ini, c.dono, c.lease, t0)
		assert.Error(t, err)
	}
}

// Concorrência de verdade: com o lock livre, só uma das goroutines pode vencer; com o lock órfão,
// também só uma recupera.
func TestLock_ConcorrenciaUmSoVence(t *testing.T) {
	for _, orfao := range []bool{false, true} {
		dir := t.TempDir()
		agora := t0
		if orfao {
			_, err := AdquirirLock(dir, "104-x", "morto", time.Minute, t0)
			require.NoError(t, err)
			agora = t0.Add(time.Hour)
		}
		var vencedores, ocupados atomic.Int32
		var wg sync.WaitGroup
		inicio := make(chan struct{})
		for i := 0; i < 32; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-inicio
				_, err := AdquirirLock(dir, "104-x", "g", time.Minute, agora)
				switch {
				case err == nil:
					vencedores.Add(1)
				case errors.Is(err, ErrLockOcupado):
					ocupados.Add(1)
				default:
					t.Errorf("erro inesperado: %v", err)
				}
			}()
		}
		close(inicio)
		wg.Wait()
		assert.EqualValues(t, 1, vencedores.Load(), "órfão=%v: exatamente um vence", orfao)
		assert.EqualValues(t, 31, ocupados.Load())
	}
}

func TestLockNomeInvalidoNaoSaiDoDiretorio(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "locks")
	ruins := []string{"../fuga", "../../fuga", "..", "a/b", "/etc/x", "", "104-x\nfuga", "104 x", "104-X", "104-x\x00", strings.Repeat("a-", 80)}
	for _, nome := range ruins {
		_, err := AdquirirLock(dir, nome, "ensaio", time.Minute, t0)
		assert.Error(t, err, "nome %q deve ser recusado", nome)
	}
	for _, dono := range []string{"", "  ", "a\nb", "a\x1b[0m", strings.Repeat("d", 65)} {
		_, err := AdquirirLock(dir, "104-x", dono, time.Minute, t0)
		assert.Error(t, err, "dono %q deve ser recusado", dono)
	}
	var achados []string
	require.NoError(t, filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			achados = append(achados, p)
		}
		return err
	}))
	assert.Empty(t, achados, "nenhum arquivo pode ser criado, dentro ou fora de dirLocks")
	l, err := AdquirirLock(dir, "104-valido", "chat", time.Minute, t0)
	require.NoError(t, err)
	assert.Equal(t, dir, filepath.Dir(l.Caminho()))
}

func TestLockSymlinkNoLugarDoLock(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "locks")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	fora := filepath.Join(base, "fora.txt")
	require.NoError(t, os.WriteFile(fora, []byte("intocado"), 0o644))

	require.NoError(t, os.Symlink(filepath.Join(base, "nao-existe"), filepath.Join(dir, "104-pendente.lock")))
	l, err := AdquirirLock(dir, "104-pendente", "a", time.Minute, t0)
	require.NoError(t, err, "symlink pendente não trava a iniciativa")
	fi, err := os.Lstat(l.Caminho())
	require.NoError(t, err)
	assert.True(t, fi.Mode().IsRegular())

	require.NoError(t, os.Symlink(fora, filepath.Join(dir, "104-fora.lock")))
	_, err = AdquirirLock(dir, "104-fora", "a", time.Minute, t0)
	require.NoError(t, err)
	data, err := os.ReadFile(fora)
	require.NoError(t, err)
	assert.Equal(t, "intocado", string(data), "o alvo do symlink não é escrito")
}

// pararEm faz a primeira chamada de ganchoLock no ponto dado esperar até soltar ser chamado.
func pararEm(t *testing.T, ponto string) (<-chan struct{}, func()) {
	t.Helper()
	parou, solta := make(chan struct{}), make(chan struct{})
	var primeira atomic.Bool
	antigo := ganchoLock
	ganchoLock = func(p string) {
		if p == ponto && primeira.CompareAndSwap(false, true) {
			close(parou)
			<-solta
		}
	}
	var uma sync.Once
	soltar := func() { uma.Do(func() { close(solta) }) }
	t.Cleanup(func() { soltar(); ganchoLock = antigo })
	return parou, soltar
}

func comPrazoGuarda(t *testing.T, d time.Duration) {
	t.Helper()
	antigo := prazoGuarda
	prazoGuarda = d
	t.Cleanup(func() { prazoGuarda = antigo })
}

func emSegundoPlano(f func() error) <-chan error {
	c := make(chan error, 1)
	go func() { c <- f() }()
	return c
}

func adquirirAo(dir, dono string, now time.Time) func() error {
	return func() error {
		_, err := AdquirirLock(dir, "104-x", dono, time.Minute, now)
		return err
	}
}

func naoRetornaEm(t *testing.T, c <-chan error, d time.Duration, oque string) {
	t.Helper()
	select {
	case err := <-c:
		t.Fatalf("%s retornou (%v) enquanto o outro segurava o guarda", oque, err)
	case <-time.After(d):
	}
}

func donoDoLock(t *testing.T, dir string) string {
	t.Helper()
	info, err := lerLock(filepath.Join(dir, "104-x.lock"))
	require.NoError(t, err)
	return info.Dono
}

func segurarGuarda(t *testing.T, dir string) func() {
	t.Helper()
	soltar, ok, err := tentarGuarda(filepath.Join(dir, "104-x.lock.guarda"))
	require.NoError(t, err)
	require.True(t, ok)
	var uma sync.Once
	soltarUmaVez := func() { uma.Do(soltar) }
	t.Cleanup(soltarUmaVez)
	return soltarUmaVez
}

// J1: quem leu o órfão e vai removê-lo segura o guarda; ninguém publica nem remove no meio.
func TestLock_RemocaoSoComGuarda(t *testing.T) {
	dir := t.TempDir()
	_, err := AdquirirLock(dir, "104-x", "morto", time.Minute, t0)
	require.NoError(t, err)
	agora := t0.Add(time.Hour)
	parou, soltar := pararEm(t, "adquirir:leu")
	a := emSegundoPlano(adquirirAo(dir, "a", agora))
	<-parou
	b := emSegundoPlano(adquirirAo(dir, "b", agora))
	naoRetornaEm(t, b, 100*time.Millisecond, "B")
	soltar()
	require.NoError(t, <-a)
	assert.ErrorIs(t, <-b, ErrLockOcupado)
	assert.Equal(t, "a", donoDoLock(t, dir))
}

// Controle (TST-03): sem o guarda, o mesmo roteiro de J1 dá dois donos; prova que o teste acima enxerga a corrida.
func TestLock_SemGuardaACorridaReaparece(t *testing.T) {
	antigo := tentarGuarda
	tentarGuarda = func(string) (func(), bool, error) { return func() {}, true, nil }
	t.Cleanup(func() { tentarGuarda = antigo })
	dir := t.TempDir()
	_, err := AdquirirLock(dir, "104-x", "morto", time.Minute, t0)
	require.NoError(t, err)
	agora := t0.Add(time.Hour)
	parou, soltar := pararEm(t, "adquirir:leu")
	a := emSegundoPlano(adquirirAo(dir, "a", agora))
	<-parou
	require.NoError(t, adquirirAo(dir, "b", agora)(), "sem guarda, B vence enquanto A está parado")
	soltar()
	require.NoError(t, <-a, "sem guarda, A apaga o lock de B e também vence: dois donos")
}

// J2, J3 e J4: Renovar e Liberar não atravessam uma tomada, nem a tomada os atravessa.
func TestLock_RenovarELiberarNaoAtravessamATomada(t *testing.T) {
	t.Run("J2 Liberar do dono vencido durante a tomada", func(t *testing.T) {
		dir := t.TempDir()
		l, err := AdquirirLock(dir, "104-x", "dono", time.Minute, t0)
		require.NoError(t, err)
		parou, soltar := pararEm(t, "adquirir:leu")
		tomada := emSegundoPlano(adquirirAo(dir, "tomador", t0.Add(5*time.Minute)))
		<-parou
		lib := emSegundoPlano(l.Liberar)
		naoRetornaEm(t, lib, 100*time.Millisecond, "Liberar")
		soltar()
		require.NoError(t, <-tomada)
		assert.ErrorIs(t, <-lib, ErrLockPerdido)
		assert.Equal(t, "tomador", donoDoLock(t, dir))
		assert.ErrorIs(t, adquirirAo(dir, "terceiro", t0.Add(5*time.Minute))(), ErrLockOcupado)
	})
	t.Run("J3 Renovar lido antes da tomada", func(t *testing.T) {
		dir := t.TempDir()
		l, err := AdquirirLock(dir, "104-x", "dono", time.Minute, t0)
		require.NoError(t, err)
		parou, soltar := pararEm(t, "renovar:leu")
		ren := emSegundoPlano(func() error { return l.Renovar(t0.Add(50 * time.Second)) })
		<-parou
		tomada := emSegundoPlano(adquirirAo(dir, "tomador", t0.Add(90*time.Second)))
		naoRetornaEm(t, tomada, 100*time.Millisecond, "a tomada")
		soltar()
		require.NoError(t, <-ren)
		assert.ErrorIs(t, <-tomada, ErrLockOcupado, "a lease renovada vale até t0+110s")
		assert.Equal(t, "dono", donoDoLock(t, dir))
	})
	t.Run("J4 Liberar lido antes da tomada", func(t *testing.T) {
		dir := t.TempDir()
		l, err := AdquirirLock(dir, "104-x", "dono", time.Minute, t0)
		require.NoError(t, err)
		parou, soltar := pararEm(t, "liberar:leu")
		lib := emSegundoPlano(l.Liberar)
		<-parou
		tomada := emSegundoPlano(adquirirAo(dir, "tomador", t0.Add(5*time.Minute)))
		naoRetornaEm(t, tomada, 100*time.Millisecond, "a tomada")
		soltar()
		require.NoError(t, <-lib)
		require.NoError(t, <-tomada)
		assert.Equal(t, "tomador", donoDoLock(t, dir), "Liberar não apaga o lock de quem tomou depois")
		assert.ErrorIs(t, adquirirAo(dir, "terceiro", t0.Add(5*time.Minute))(), ErrLockOcupado)
	})
}

// J5: não há descarte por idade; um guarda em uso, mesmo com mtime antigo, continua valendo.
func TestLock_GuardaAntigaContinuaValendo(t *testing.T) {
	dir := t.TempDir()
	_, err := AdquirirLock(dir, "104-x", "morto", time.Minute, t0)
	require.NoError(t, err)
	soltar := segurarGuarda(t, dir)
	velho := time.Now().Add(-24 * time.Hour)
	require.NoError(t, os.Chtimes(filepath.Join(dir, "104-x.lock.guarda"), velho, velho))
	comPrazoGuarda(t, 200*time.Millisecond)
	err = adquirirAo(dir, "novo", t0.Add(time.Hour))()
	assert.ErrorIs(t, err, ErrGuardaOcupada)
	assert.ErrorIs(t, err, ErrLockOcupado)
	assert.Equal(t, "morto", donoDoLock(t, dir))
	soltar()
	require.NoError(t, adquirirAo(dir, "novo", t0.Add(time.Hour))())
	assert.Equal(t, "novo", donoDoLock(t, dir))
}

// J6: erro de E/S ao ler um lock válido não o transforma em órfão.
func TestLock_ErroDeLeituraNaoViraOrfao(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod 000 não impede a leitura no Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root lê o arquivo mesmo com chmod 000")
	}
	dir := t.TempDir()
	l, err := AdquirirLock(dir, "104-x", "a", time.Minute, t0)
	require.NoError(t, err)
	require.NoError(t, os.Chmod(l.Caminho(), 0o000))
	t.Cleanup(func() { _ = os.Chmod(l.Caminho(), 0o644) })

	err = adquirirAo(dir, "b", t0.Add(time.Hour))()
	require.Error(t, err)
	assert.ErrorIs(t, err, os.ErrPermission)
	err = l.Renovar(t0.Add(10 * time.Second))
	assert.ErrorIs(t, err, os.ErrPermission)
	assert.NotErrorIs(t, err, ErrLockPerdido)
	err = l.Liberar()
	assert.ErrorIs(t, err, os.ErrPermission)
	assert.NotErrorIs(t, err, ErrLockPerdido)

	require.NoError(t, os.Chmod(l.Caminho(), 0o644))
	assert.Equal(t, "a", donoDoLock(t, dir), "o lock válido permanece")
}

// J7: mesmo dono e mesmo PID não bastam; a posse antiga não renova nem libera a nova.
func TestLock_PosseAntigaNaoRenovaNemLibera(t *testing.T) {
	dir := t.TempDir()
	antiga, err := AdquirirLock(dir, "104-x", "a", time.Minute, t0)
	require.NoError(t, err)
	nova, err := AdquirirLock(dir, "104-x", "a", time.Minute, t0.Add(5*time.Minute))
	require.NoError(t, err)
	assert.NotEqual(t, antiga.posse, nova.posse)
	assert.ErrorIs(t, antiga.Renovar(t0.Add(5*time.Minute+10*time.Second)), ErrLockPerdido)
	assert.ErrorIs(t, antiga.Liberar(), ErrLockPerdido)
	info, err := lerLock(nova.Caminho())
	require.NoError(t, err)
	assert.Equal(t, nova.posse, info.Posse)
	require.NoError(t, nova.Renovar(t0.Add(5*time.Minute+10*time.Second)))
	require.NoError(t, nova.Liberar())
}

// SEG-01: o guarda não segue link nem aceita diretório.
func TestLock_GuardaQueNaoEArquivoRegularERecusada(t *testing.T) {
	semLock := func(t *testing.T, dir string) {
		t.Helper()
		_, err := os.Lstat(filepath.Join(dir, "104-x.lock"))
		assert.ErrorIs(t, err, os.ErrNotExist, "sem guarda válido, nenhum lock é criado")
	}
	t.Run("link", func(t *testing.T) {
		base := t.TempDir()
		dir := filepath.Join(base, "locks")
		require.NoError(t, os.MkdirAll(dir, 0o755))
		fora := filepath.Join(base, "fora.txt")
		require.NoError(t, os.WriteFile(fora, []byte("intocado"), 0o644))
		if err := os.Symlink(fora, filepath.Join(dir, "104-x.lock.guarda")); err != nil {
			t.Skipf("symlink indisponível: %v", err)
		}
		require.Error(t, adquirirAo(dir, "a", t0)())
		data, err := os.ReadFile(fora)
		require.NoError(t, err)
		assert.Equal(t, "intocado", string(data), "o alvo do link não é escrito")
		semLock(t, dir)
	})
	t.Run("link pendente", func(t *testing.T) {
		base := t.TempDir()
		dir := filepath.Join(base, "locks")
		require.NoError(t, os.MkdirAll(dir, 0o755))
		alvo := filepath.Join(base, "nao-existe")
		if err := os.Symlink(alvo, filepath.Join(dir, "104-x.lock.guarda")); err != nil {
			t.Skipf("symlink indisponível: %v", err)
		}
		require.Error(t, adquirirAo(dir, "a", t0)())
		_, err := os.Lstat(alvo)
		assert.ErrorIs(t, err, os.ErrNotExist, "o alvo do link não é criado")
		semLock(t, dir)
	})
	t.Run("diretório", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.Mkdir(filepath.Join(dir, "104-x.lock.guarda"), 0o755))
		require.Error(t, adquirirAo(dir, "a", t0)())
		semLock(t, dir)
	})
}

// Prazo do guarda estourado: AdquirirLock diz ocupado; Renovar e Liberar não declaram a posse perdida.
func TestLock_PrazoDaGuardaDevolveErro(t *testing.T) {
	dir := t.TempDir()
	l, err := AdquirirLock(dir, "104-x", "a", time.Minute, t0)
	require.NoError(t, err)
	soltar := segurarGuarda(t, dir)
	comPrazoGuarda(t, 100*time.Millisecond)

	err = adquirirAo(dir, "b", t0)()
	assert.ErrorIs(t, err, ErrGuardaOcupada)
	assert.ErrorIs(t, err, ErrLockOcupado)
	err = l.Renovar(t0.Add(10 * time.Second))
	assert.ErrorIs(t, err, ErrGuardaOcupada)
	assert.NotErrorIs(t, err, ErrLockPerdido)
	err = l.Liberar()
	assert.ErrorIs(t, err, ErrGuardaOcupada)
	assert.NotErrorIs(t, err, ErrLockPerdido)

	soltar()
	require.NoError(t, l.Renovar(t0.Add(10*time.Second)))
	require.NoError(t, l.Liberar())
}

// Processos filhos: o binário de teste é reexecutado com envFilho, e TestMain desvia para filhoLock.
const (
	envFilho    = "FORGE_LOCK_FILHO"
	envFilhoDir = "FORGE_LOCK_FILHO_DIR"
)

func TestMain(m *testing.M) {
	if modo := os.Getenv(envFilho); modo != "" {
		os.Exit(filhoLock(modo, os.Getenv(envFilhoDir)))
	}
	os.Exit(m.Run())
}

// filhoLock: "segurar" toma o guarda, avisa "pronto" e o segura até a entrada padrão fechar;
// "disputar" avisa "pronto", espera a largada (entrada fechada) e disputa o lock órfão.
func filhoLock(modo, dir string) int {
	switch modo {
	case "segurar":
		var soltar func()
		for {
			s, ok, err := tentarGuarda(filepath.Join(dir, "104-x.lock.guarda"))
			if err != nil {
				fmt.Println("erro:", err)
				return 1
			}
			if ok {
				soltar = s
				break
			}
			time.Sleep(time.Millisecond)
		}
		fmt.Println("pronto")
		_, _ = io.Copy(io.Discard, os.Stdin)
		soltar()
		return 0
	case "disputar":
		fmt.Println("pronto")
		_, _ = io.Copy(io.Discard, os.Stdin)
		_, err := AdquirirLock(dir, "104-x", "p", time.Minute, t0.Add(time.Hour))
		switch {
		case err == nil:
			fmt.Println("venceu")
		case errors.Is(err, ErrLockOcupado):
			fmt.Println("ocupado")
		default:
			fmt.Println("erro:", err)
		}
		return 0
	}
	fmt.Println("modo desconhecido:", modo)
	return 2
}

type filho struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
}

func iniciarFilho(t *testing.T, modo, dir string) *filho {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), envFilho+"="+modo, envFilhoDir+"="+dir)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return &filho{cmd: cmd, stdin: stdin, stdout: bufio.NewReader(stdout)}
}

func (f *filho) linha(t *testing.T) string {
	t.Helper()
	s, err := f.stdout.ReadString('\n')
	require.NoError(t, err)
	return strings.TrimSpace(s)
}

func TestLock_GuardaValeEntreProcessos(t *testing.T) {
	dir := t.TempDir()
	f := iniciarFilho(t, "segurar", dir)
	require.Equal(t, "pronto", f.linha(t))
	comPrazoGuarda(t, 150*time.Millisecond)
	assert.ErrorIs(t, adquirirAo(dir, "pai", t0)(), ErrGuardaOcupada, "o guarda do filho vale no pai")

	prazoGuarda = 10 * time.Second
	pai := emSegundoPlano(adquirirAo(dir, "pai", t0))
	naoRetornaEm(t, pai, 100*time.Millisecond, "o pai")
	require.NoError(t, f.stdin.Close())
	require.NoError(t, <-pai)
	require.NoError(t, f.cmd.Wait())
	assert.Equal(t, "pai", donoDoLock(t, dir))
}

func TestLock_ProcessoMortoSoltaAGuarda(t *testing.T) {
	dir := t.TempDir()
	f := iniciarFilho(t, "segurar", dir)
	require.Equal(t, "pronto", f.linha(t))
	require.NoError(t, f.cmd.Process.Kill())
	_ = f.cmd.Wait()
	comPrazoGuarda(t, 5*time.Second)
	inicio := time.Now()
	require.NoError(t, adquirirAo(dir, "pai", t0)())
	assert.Less(t, time.Since(inicio), 5*time.Second, "o sistema soltou o guarda do processo morto")
}

func TestLock_ProcessosDisputamOrfaoUmSoVence(t *testing.T) {
	const rodadas, processos = 100, 8
	for r := 0; r < rodadas; r++ {
		dir := t.TempDir()
		_, err := AdquirirLock(dir, "104-x", "morto", time.Minute, t0)
		require.NoError(t, err)
		filhos := make([]*filho, processos)
		for i := range filhos {
			filhos[i] = iniciarFilho(t, "disputar", dir)
		}
		for _, f := range filhos {
			require.Equal(t, "pronto", f.linha(t))
		}
		for _, f := range filhos {
			require.NoError(t, f.stdin.Close())
		}
		vencedores := 0
		for _, f := range filhos {
			switch res := f.linha(t); res {
			case "venceu":
				vencedores++
			case "ocupado":
			default:
				t.Fatalf("rodada %d: resultado inesperado %q", r, res)
			}
			require.NoError(t, f.cmd.Wait())
		}
		require.Equal(t, 1, vencedores, "rodada %d: exatamente um processo vence", r)
	}
}
