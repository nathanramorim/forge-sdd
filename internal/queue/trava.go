package queue

// Trava da fila (fix-106-40, emenda de 30/11/2026): toda sequência que lê, decide e grava
// queue.json, state/, verdicts/ ou o histórico roda com a trava da cópia de trabalho, entre
// processos e entre iniciativas. É um arquivo criado com exclusividade (O_EXCL, que não segue
// link simbólico), igual em Linux, macOS e Windows. Não há tomada automática de trava órfã:
// quem não a obtém no prazo falha sem gravar, e só uma pessoa apaga uma trava esquecida.
// A trava é independente de harness.AdquirirLock (lease e recuperação de órfão), que desde a
// fix-104-18 (ADR-0037) fica sob guarda do kernel; aqui não há recuperação automática.

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
)

// ErrFilaTravada indica que a trava não foi obtida no prazo: outro comando a detém, ou ela
// ficou esquecida.
var ErrFilaTravada = errors.New("a fila deste projeto está travada")

// prazoTrava é quanto um comando espera pela trava; injetável nos testes (TST-04).
var prazoTrava = 30 * time.Second

const (
	esperaTrava      = 20 * time.Millisecond
	tentativasSoltar = 100
	maxTravaBytes    = 256
	// saidaInterrompida é o código de saída quando o sistema não deixa repassar o sinal.
	saidaInterrompida = 130
)

var (
	travaPIDRe   = regexp.MustCompile(`(?m)^pid=([0-9]{1,10})$`)
	travaDesdeRe = regexp.MustCompile(`(?m)^desde=([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:]{8}Z)$`)
)

// travarFila espera a trava de dir e devolve a função que a solta, a ser chamada com defer.
// Um sinal de término recebido durante a espera encerra na hora; recebido com a trava, é
// repassado só depois de soltá-la, para não deixar a escrita pela metade nem a trava para trás.
func travarFila(dir string) (liberar func(), err error) {
	caminho, err := prepararTrava(dir)
	if err != nil {
		return nil, err
	}
	conteudo, err := identificacaoDaTrava()
	if err != nil {
		return nil, err
	}
	sinais := make(chan os.Signal, 1)
	for _, s := range []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP} {
		if !signal.Ignored(s) {
			signal.Notify(sinais, s)
		}
	}
	repassarPendente := func() {
		signal.Stop(sinais)
		select {
		case s := <-sinais:
			repassar(s)
		default:
		}
	}

	prazo := time.Now().Add(prazoTrava)
	for {
		err := criarTrava(caminho, conteudo)
		if err == nil {
			return func() {
				soltarTrava(caminho, conteudo)
				repassarPendente()
			}, nil
		}
		// Link simbólico ou pasta no lugar da trava não é espera: é recusa (SEG-02).
		if fi, lerr := os.Lstat(caminho); lerr == nil && !fi.Mode().IsRegular() {
			signal.Stop(sinais)
			if fi.Mode()&fs.ModeSymlink != 0 {
				return nil, fmt.Errorf("a trava %s é link simbólico: recusada; nada foi gravado", caminho)
			}
			return nil, fmt.Errorf("a trava %s não é um arquivo regular: recusada; nada foi gravado", caminho)
		}
		if !travaOcupada(err) {
			signal.Stop(sinais)
			return nil, fmt.Errorf("não foi possível criar a trava %s; nada foi gravado: %w", caminho, err)
		}
		if !time.Now().Before(prazo) {
			repassarPendente()
			return nil, erroDeTrava(caminho, err)
		}
		select {
		case s := <-sinais:
			signal.Stop(sinais)
			repassar(s)
			return nil, fmt.Errorf("interrompido à espera da trava %s; nada foi gravado", caminho)
		case <-time.After(esperaTrava):
		}
	}
}

// prepararTrava cria sdd/.runtime, que não pode ser link simbólico, e devolve o caminho da trava.
func prepararTrava(dir string) (string, error) {
	if err := os.MkdirAll(layout.Root(dir), 0o755); err != nil {
		return "", fmt.Errorf("não foi possível preparar a trava; nada foi gravado: %w", err)
	}
	pasta := layout.Runtime(dir)
	if err := refuseSymlink(pasta); err != nil {
		return "", fmt.Errorf("não foi possível preparar a trava; nada foi gravado: %w", err)
	}
	if err := os.Mkdir(pasta, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("não foi possível preparar a trava; nada foi gravado: %w", err)
	}
	if fi, err := os.Lstat(pasta); err != nil || !fi.IsDir() {
		return "", fmt.Errorf("não foi possível preparar a trava; nada foi gravado: %s não é uma pasta", filepath.Clean(pasta))
	}
	return layout.QueueLockFile(dir), nil
}

// identificacaoDaTrava diz quem a detém; o dono aleatório impede soltar a trava de outro.
func identificacaoDaTrava() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("não foi possível identificar a trava; nada foi gravado: %w", err)
	}
	return fmt.Sprintf("pid=%d\ndesde=%s\ndono=%s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339), hex.EncodeToString(b)), nil
}

func criarTrava(caminho, conteudo string) error {
	f, err := os.OpenFile(caminho, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, werr := f.WriteString(conteudo)
	if err := errors.Join(werr, f.Close()); err != nil {
		_ = os.Remove(caminho)
		// %v: uma falha de escrita nunca conta como trava ocupada.
		return fmt.Errorf("falha ao escrever a trava: %v", err)
	}
	return nil
}

// travaOcupada diz se vale esperar. No Windows, um arquivo em remoção responde "acesso negado".
func travaOcupada(err error) bool {
	return errors.Is(err, fs.ErrExist) || (runtime.GOOS == "windows" && errors.Is(err, fs.ErrPermission))
}

func lerTrava(caminho string) (string, error) {
	fi, err := os.Lstat(caminho)
	if err != nil {
		return "", err
	}
	if !fi.Mode().IsRegular() {
		return "", nil
	}
	f, err := os.Open(caminho)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxTravaBytes))
	return string(b), err
}

// soltarTrava apaga a trava só se ela ainda for a nossa. Insiste porque, no Windows, outro
// processo lendo o arquivo adia a remoção; se não conseguir, o próximo comando diz como apagar.
func soltarTrava(caminho, conteudo string) {
	for i := 0; i < tentativasSoltar; i++ {
		atual, err := lerTrava(caminho)
		if errors.Is(err, fs.ErrNotExist) || (err == nil && atual != conteudo) {
			return
		}
		if err == nil {
			if err = os.Remove(caminho); err == nil || errors.Is(err, fs.ErrNotExist) {
				return
			}
		}
		time.Sleep(esperaTrava)
	}
}

// erroDeTrava ensina a saída. O conteúdo da trava é dado não confiável: só número e data entram.
func erroDeTrava(caminho string, causa error) error {
	var quem []string
	conteudo, _ := lerTrava(caminho)
	if m := travaPIDRe.FindStringSubmatch(conteudo); m != nil {
		quem = append(quem, "processo "+m[1])
	}
	if m := travaDesdeRe.FindStringSubmatch(conteudo); m != nil {
		quem = append(quem, "desde "+m[1])
	}
	detalhe := ""
	if len(quem) > 0 {
		detalhe = " (" + strings.Join(quem, ", ") + ")"
	}
	return fmt.Errorf("%w: a trava %s não foi obtida em %s%s. Nada foi gravado. Se outro comando forge estiver rodando "+
		"neste projeto, espere e repita; se nenhum estiver, a trava ficou esquecida: apague o arquivo %s e repita (%v)",
		ErrFilaTravada, caminho, prazoTrava, detalhe, caminho, causa)
}

// repassar devolve ao processo o sinal adiado. Sem outro interessado, ele termina o processo
// como terminaria sem a trava; onde o sistema não permite reenviar (Windows), encerra aqui.
func repassar(s os.Signal) {
	p, err := os.FindProcess(os.Getpid())
	if err == nil {
		err = p.Signal(s)
	}
	if err != nil {
		os.Exit(saidaInterrompida)
	}
	time.Sleep(time.Second) // a entrega é assíncrona: não segue gravando enquanto o sinal chega
}
