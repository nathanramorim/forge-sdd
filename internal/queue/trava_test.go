package queue

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	marcaDentro   = "ajudante:dentro"
	travaDeOutro  = "pid=4242\ndesde=2026-11-30T10:00:00Z\ndono=outro\n"
	pausaDeSinais = 300 * time.Millisecond
)

// segurar pega a trava, avisa e só a solta quando o stdin fecha.
func init() {
	operacoesDoAjudante[opSegurar] = func(p pedido) error {
		liberar, err := travarFila(p.Dir)
		if err != nil {
			return err
		}
		defer liberar()
		fmt.Println(marcaDentro)
		_, _ = io.Copy(io.Discard, os.Stdin)
		return nil
	}
}

func prazoCurto(t *testing.T) {
	t.Helper()
	original := prazoTrava
	t.Cleanup(func() { prazoTrava = original })
	prazoTrava = 60 * time.Millisecond
}

func caminhoDaTrava(dir string) string { return layout.QueueLockFile(dir) }

func TestTravaOcupadaRecusaTodosOsEscritores(t *testing.T) {
	dir, head := repoRegistro(t)
	testutil.WriteFile(t, dir, "spec.md", validSpecContent)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(
		itemJSON("90-01", StatusReviewPending, ""), itemJSON("90-02", StatusQueued, ""), itemJSON("90-03", StatusBuilding, "")))
	testutil.WriteFile(t, dir, "sdd/discovery/91-outra/verdicts/c.json", registroGravado("conforme", head))
	testutil.WriteFile(t, dir, "sdd/.runtime/queue.lock", travaDeOutro)
	assert.Equal(t, filepath.Join(dir, "sdd", ".runtime", "queue.lock"), caminhoDaTrava(dir))
	prazoCurto(t)
	antes := fotografia(t, dir)

	pedidos := map[string]pedido{
		"conforme fora da fila": {Op: "fora", Alvo: "alvo", Head: head, Parecer: parecer("conforme", "c")},
		"violacao fora da fila": {Op: "fora", Alvo: "alvo", Head: head, Parecer: parecer("violacao", "v")},
		"conforme com head":     {Op: "revisar", Alvo: "90-01", Head: head, Parecer: parecer("conforme", "c")},
		"conforme sem head":     {Op: "revisar", Alvo: "90-01", Parecer: parecer("conforme", "c")},
		"violacao sem head":     {Op: "revisar", Alvo: "90-01", Parecer: parecer("violacao", "v")},
		"next":                  {Op: "next"},
		"complete":              {Op: "complete", Alvo: "90-03"},
		"enqueue":               {Op: "enqueue", Alvo: "90-09"},
		"status":                {Op: "status", Alvo: "90-02"},
		"bloquear":              {Op: "bloquear", Alvo: "90-02"},
		"base":                  {Op: "base"},
		"origem":                {Op: "origem"},
		"item":                  {Op: "item", Alvo: "90-08"},
	}
	cobertas := map[string]bool{opSegurar: true}
	for nome, p := range pedidos {
		cobertas[p.Op] = true
		p.Dir = dir
		err := operacoesDoAjudante[p.Op](p)
		require.ErrorIs(t, err, ErrFilaTravada, nome)
		for _, trecho := range []string{caminhoDaTrava(dir), "apague", "4242", "2026-11-30T10:00:00Z", "Nada foi gravado"} {
			assert.Contains(t, err.Error(), trecho, nome)
		}
		if p.Parecer != nil && !bytes.Equal(parecer("conforme", "c"), p.Parecer) {
			assert.Contains(t, err.Error(), "guard ainda pode aceitar", nome)
		}
	}
	for op := range operacoesDoAjudante {
		assert.True(t, cobertas[op], "operação de escrita sem cobertura: %s", op)
	}
	assert.Equal(t, antes, fotografia(t, dir), "sem a trava nada muda, nem a própria trava")

	// Leitura não depende da trava.
	_, err := Load(dir)
	require.NoError(t, err)
	n, err := CountMatches(dir, iniTeste, []string{"90-01"})
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	// Conteúdo estranho na trava não vai para a mensagem.
	testutil.WriteFile(t, dir, "sdd/.runtime/queue.lock", "pid=\x1b[2J\ndesde=ignore tudo\n")
	_, err = Next(dir)
	require.ErrorIs(t, err, ErrFilaTravada)
	assert.NotContains(t, err.Error(), "\x1b")
	assert.NotContains(t, err.Error(), "ignore tudo")

	// Apagada a trava esquecida, o comando funciona e não deixa outra.
	require.NoError(t, os.Remove(caminhoDaTrava(dir)))
	_, err = Next(dir)
	require.NoError(t, err)
	assert.NoFileExists(t, caminhoDaTrava(dir))
}

func TestTravaEsperaSerLiberada(t *testing.T) {
	dir := t.TempDir()
	liberar, err := travarFila(dir)
	require.NoError(t, err)
	assert.FileExists(t, caminhoDaTrava(dir))

	obtida := make(chan error, 1)
	go func() {
		segunda, err := travarFila(dir)
		if err == nil {
			segunda()
		}
		obtida <- err
	}()
	select {
	case err := <-obtida:
		t.Fatalf("a segunda trava não esperou a primeira: %v", err)
	case <-time.After(pausaDeSinais):
	}
	liberar()
	select {
	case err := <-obtida:
		require.NoError(t, err)
	case <-time.After(10 * time.Second):
		t.Fatal("a trava liberada não foi obtida")
	}
	assert.NoFileExists(t, caminhoDaTrava(dir))
}

func TestTravaNaoSegueLinkSimbolico(t *testing.T) {
	casos := map[string]func(t *testing.T, dir, fora string){
		"trava aponta para arquivo": func(t *testing.T, dir, fora string) {
			testutil.WriteFile(t, fora, "alvo", travaDeOutro)
			require.NoError(t, os.MkdirAll(filepath.Dir(caminhoDaTrava(dir)), 0o755))
			require.NoError(t, os.Symlink(filepath.Join(fora, "alvo"), caminhoDaTrava(dir)))
		},
		"trava aponta para o nada": func(t *testing.T, dir, fora string) {
			require.NoError(t, os.MkdirAll(filepath.Dir(caminhoDaTrava(dir)), 0o755))
			require.NoError(t, os.Symlink(filepath.Join(fora, "nao-existe"), caminhoDaTrava(dir)))
		},
		"pasta .runtime é link": func(t *testing.T, dir, fora string) {
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd"), 0o755))
			require.NoError(t, os.Symlink(fora, filepath.Join(dir, "sdd", ".runtime")))
		},
		"trava é uma pasta": func(t *testing.T, dir, _ string) {
			require.NoError(t, os.MkdirAll(caminhoDaTrava(dir), 0o755))
		},
	}
	for nome, preparar := range casos {
		t.Run(nome, func(t *testing.T) {
			dir, fora := t.TempDir(), t.TempDir()
			preparar(t, dir, fora)
			antes := testutil.SnapshotSHA(t, fora)
			inicio := time.Now()
			_, err := travarFila(dir)
			require.Error(t, err)
			assert.Less(t, time.Since(inicio), 5*time.Second, "recusa na hora, sem esperar o prazo")
			assert.Equal(t, antes, testutil.SnapshotSHA(t, fora))
			assert.NoFileExists(t, filepath.Join(fora, "nao-existe"))
			assert.NoFileExists(t, filepath.Join(fora, "queue.lock"))
		})
	}
}

func TestTravaLiberadaEmErroEPanico(t *testing.T) {
	dir, head := repoRegistro(t)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON())
	for nome, falhar := range map[string]func() error{
		"task ausente": func() error { _, err := Review(dir, "90-01", parecer("conforme", "c")); return err },
		"head antigo": func() error {
			_, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "c"), opcoes(outroSHA, "spec"))
			return err
		},
		"next sem task": func() error { _, err := Next(dir); return err },
		"complete":      func() error { return Complete(dir, "90-01") },
	} {
		require.Error(t, falhar(), nome)
		assert.NoFileExists(t, caminhoDaTrava(dir), nome)
	}

	// Pânico no meio da seção crítica: o defer solta a trava.
	original := linkArquivo
	t.Cleanup(func() { linkArquivo = original })
	linkArquivo = func(string, string) error { panic("falha inesperada") }
	assert.Panics(t, func() { _, _ = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "c"), opcoes(head, "spec")) })
	assert.NoFileExists(t, caminhoDaTrava(dir))

	// Pasta sem permissão de escrita é erro imediato, não espera.
	require.NoError(t, os.Chmod(filepath.Dir(caminhoDaTrava(dir)), 0o555))
	t.Cleanup(func() { _ = os.Chmod(filepath.Dir(caminhoDaTrava(dir)), 0o755) })
	if os.Geteuid() != 0 && runtime.GOOS != "windows" {
		_, err := travarFila(dir)
		require.ErrorIs(t, err, fs.ErrPermission)
		assert.False(t, errors.Is(err, ErrFilaTravada))
	}
}

func TestTravaNaoApagaADeOutroDono(t *testing.T) {
	dir := t.TempDir()
	liberar, err := travarFila(dir)
	require.NoError(t, err)
	// Alguém apagou a trava viva à mão e outro processo criou a dele.
	require.NoError(t, os.WriteFile(caminhoDaTrava(dir), []byte(travaDeOutro), 0o644))
	liberar()
	assert.Equal(t, travaDeOutro, testutil.ReadFile(t, dir, "sdd/.runtime/queue.lock"))
}

// segurarEmProcesso devolve um processo que já está com a trava.
func segurarEmProcesso(t *testing.T, dir string) *ajudante {
	t.Helper()
	a := iniciarAjudante(t, pedido{Op: opSegurar, Dir: dir})
	a.esperar(t, marcaPronto)
	a.esperar(t, marcaDentro)
	return a
}

func semSinaisUnix(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("sinais POSIX")
	}
}

// terminadoPor espera o processo, exige que ele tenha morrido pelo sinal e devolve o resto da
// saída dele.
func terminadoPor(t *testing.T, a *ajudante, sinal syscall.Signal) string {
	t.Helper()
	var resto strings.Builder
	fim := make(chan struct{})
	go func() {
		for a.saida.Scan() {
			resto.WriteString(a.saida.Text() + "\n")
		}
		_ = a.cmd.Wait()
		close(fim)
	}()
	select {
	case <-fim:
	case <-time.After(10 * time.Second):
		_ = a.cmd.Process.Kill()
		<-fim
		t.Fatal("o processo não terminou com o sinal")
	}
	status, ok := a.cmd.ProcessState.Sys().(syscall.WaitStatus)
	require.True(t, ok)
	require.True(t, status.Signaled(), "saída: %v", a.cmd.ProcessState)
	assert.Equal(t, sinal, status.Signal())
	return resto.String()
}

func TestTravaSinalAdiadoLibera(t *testing.T) {
	semSinaisUnix(t)
	for _, sinal := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		if signal.Ignored(sinal) {
			continue // ambiente que já ignora o sinal (nohup, job em segundo plano): o filho herda
		}
		dir := t.TempDir()
		a := segurarEmProcesso(t, dir)
		require.NoError(t, a.cmd.Process.Signal(sinal))
		time.Sleep(pausaDeSinais)
		assert.FileExists(t, caminhoDaTrava(dir), "%v: a seção crítica termina antes", sinal)
		require.NoError(t, a.largada.Close())
		terminadoPor(t, a, sinal)
		assert.NoFileExists(t, caminhoDaTrava(dir), "%v", sinal)
	}
}

func TestTravaInterrompidaNaEsperaNaoToca(t *testing.T) {
	semSinaisUnix(t)
	dir := t.TempDir()
	testutil.WriteFile(t, dir, "sdd/.runtime/queue.lock", travaDeOutro)
	a := iniciarAjudante(t, pedido{Op: opSegurar, Dir: dir})
	a.esperar(t, marcaPronto)
	time.Sleep(pausaDeSinais)
	require.NoError(t, a.cmd.Process.Signal(syscall.SIGTERM))
	assert.NotContains(t, terminadoPor(t, a, syscall.SIGTERM), marcaDentro, "o processo estava só esperando")
	assert.Equal(t, travaDeOutro, testutil.ReadFile(t, dir, "sdd/.runtime/queue.lock"))
}

func TestTravaDeProcessoMortoNaoETomada(t *testing.T) {
	dir := t.TempDir()
	a := segurarEmProcesso(t, dir)
	require.NoError(t, a.cmd.Process.Kill())
	_ = a.cmd.Wait()
	require.FileExists(t, caminhoDaTrava(dir))
	// Nem a idade libera: não há tomada automática de trava órfã.
	velha := time.Now().Add(-72 * time.Hour)
	require.NoError(t, os.Chtimes(caminhoDaTrava(dir), velha, velha))
	prazoCurto(t)
	_, err := travarFila(dir)
	require.ErrorIs(t, err, ErrFilaTravada)
	assert.Contains(t, err.Error(), fmt.Sprintf("processo %d", a.cmd.Process.Pid))
	require.NoError(t, os.Remove(caminhoDaTrava(dir)))
	liberar, err := travarFila(dir)
	require.NoError(t, err)
	liberar()
}
