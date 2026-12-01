package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Nenhum teste do pacote chama ps, tmux ou kill de verdade (TST-04): por padrão não há processo
// do projeto, não há sessão tmux e qualquer sinal falha o teste.
func init() {
	upProcessos = psDoUp(&map[int]string{})
	upTmux = func() pipeline.TmuxRunner { return &tmuxDoUp{} }
	upSinal = func(pid int, _ syscall.Signal) error {
		panic("sinal de verdade num teste: pid " + strconv.Itoa(pid))
	}
}

// psDoUp é um ps falso, relido a cada chamada; sem tmux list-panes.
func psDoUp(procs *map[int]string) monitor.CommandRunner {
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

// tmuxDoUp registra cada argv; proibirFechar reprova kill-session e attach (o dry-run só imprime).
type tmuxDoUp struct {
	t             *testing.T
	existe        bool
	proibirFechar bool
	runs          [][]string
	attached      []string
	aoMatar       func()
}

func (f *tmuxDoUp) Run(argv []string) error {
	f.runs = append(f.runs, argv)
	switch argv[1] {
	case "has-session":
		if f.existe {
			return nil
		}
		return errors.New("sem sessão")
	case "kill-session":
		if f.proibirFechar {
			f.t.Errorf("kill-session executado: %v", argv)
		}
		f.existe = false
		if f.aoMatar != nil {
			f.aoMatar()
		}
	case "new-session":
		f.existe = true
	}
	return nil
}

func (f *tmuxDoUp) Attach(argv []string) error {
	if f.proibirFechar {
		f.t.Errorf("attach executado: %v", argv)
	}
	f.attached = argv
	return nil
}

func (f *tmuxDoUp) passos(nome string) int {
	n := 0
	for _, r := range f.runs {
		if r[1] == nome {
			n++
		}
	}
	return n
}

// cenarioUp prepara projeto, versão do binário, tmux disponível e os executores falsos.
func cenarioUp(t *testing.T, versao string, existe bool, procs map[int]string) (string, *tmuxDoUp, *map[int]string) {
	t.Helper()
	dir := pipelineDir(t, nil)
	abs, err := filepath.Abs(dir)
	require.NoError(t, err)
	for pid, papel := range procs {
		procs[pid] = "/usr/local/bin/forge-sdd worker --role " + papel + " --name forge-" + papel + " --dir " + abs
	}
	prev := config.BinaryVersion()
	config.SetBinaryVersion(versao)
	f := &tmuxDoUp{t: t, existe: existe}
	origProc, origTmux, origEnv, origSinal := upProcessos, upTmux, newLaunchEnv, upSinal
	upProcessos = psDoUp(&procs)
	upTmux = func() pipeline.TmuxRunner { return f }
	newLaunchEnv = func(goos, d, bin string) pipeline.LaunchEnv {
		env := origEnv("linux", d, "/usr/local/bin/forge-sdd")
		env.LookPath = func(n string) (string, error) {
			if n == "tmux" || n == "x-terminal-emulator" {
				return "/usr/bin/" + n, nil
			}
			return "", exec.ErrNotFound
		}
		return env
	}
	t.Setenv("TMUX", "")
	t.Cleanup(func() {
		config.SetBinaryVersion(prev)
		upProcessos, upTmux, newLaunchEnv, upSinal = origProc, origTmux, origEnv, origSinal
	})
	resetWorkerFlags()
	return abs, f, &procs
}

func registrar(t *testing.T, dir string, pid int, papel, versao string) {
	t.Helper()
	require.NoError(t, monitor.GravarRegistro(dir, monitor.RegistroWorker{
		Nome: "forge-" + papel, Papel: papel, PID: pid, Versao: versao, Bin: "/usr/local/bin/forge-sdd",
		IniciadoEm: time.Now().Add(-time.Minute).UTC().Format(time.RFC3339), // etime 01:00 do ps falso
	}))
}

func TestUp_SessaoExistenteMesmaVersaoReconecta(t *testing.T) {
	dir, f, _ := cenarioUp(t, "5.3.5-beta", true, map[int]string{101: "builder", 102: "reviewer"})
	registrar(t, dir, 101, "builder", "5.3.5-beta")
	registrar(t, dir, 102, "reviewer", "5.3.5-beta")
	out, err := runRoot(t, "up", "--dir", dir, "--terminal", "tmux", "--sem-limpeza")
	require.NoError(t, err)
	assert.Contains(t, out, "já existia: reconectado")
	assert.NotContains(t, out, "outra versão", "mesma versão reconecta sem aviso")
	assert.NotContains(t, out, "--reiniciar")
	assert.NotNil(t, f.attached, "reconecta")
	assert.Zero(t, f.passos("kill-session"))
	assert.Zero(t, f.passos("new-session"), "a sessão existente não é recriada")
}

func TestUp_SessaoExistenteOutraVersaoRecusa(t *testing.T) {
	dir, f, procs := cenarioUp(t, "5.3.5-beta", true, map[int]string{101: "builder", 102: "reviewer"})
	registrar(t, dir, 101, "builder", "5.3.1-beta")
	registrar(t, dir, 102, "reviewer", "5.3.1-beta")
	out, err := runRoot(t, "up", "--dir", dir, "--terminal", "tmux", "--sem-limpeza")
	require.Error(t, err)
	assert.Equal(t, "a sessão forge já tem workers da 5.3.1-beta; rode forge up --reiniciar para fechá-la e abrir com a 5.3.5-beta", err.Error())
	assert.Contains(t, out, "forge-builder pid 101 versão 5.3.1-beta (registro)")
	assert.Contains(t, out, "forge-reviewer pid 102 versão 5.3.1-beta (registro)")
	assert.Nil(t, f.attached, "não reconecta")
	assert.Zero(t, f.passos("kill-session"), "sem --reiniciar nada é fechado")
	assert.Zero(t, f.passos("new-session"))

	// Worker sem registro e fora do cache do npm: anterior à 5.3.5, também recusa.
	(*procs)[103] = "forge-sdd worker --role builder --dir " + dir
	resetWorkerFlags()
	_, err = runRoot(t, "up", "--dir", dir, "--terminal", "tmux", "--sem-limpeza")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "versão anterior à 5.3.5")
}

func TestUp_JanelasDoSistemaOutraVersaoRecusa(t *testing.T) {
	dir, _, _ := cenarioUp(t, "5.3.5-beta", false, map[int]string{101: "builder"})
	registrar(t, dir, 101, "builder", "5.3.1-beta")
	out, err := runRoot(t, "up", "--dir", dir, "--terminal", "native", "--dry-run")
	require.Error(t, err)
	assert.Equal(t, "o projeto já tem workers da 5.3.1-beta; rode forge up --reiniciar para encerrá-los e abrir com a 5.3.5-beta", err.Error())
	assert.NotContains(t, out, "[DRY-RUN]", "nem o plano das janelas novas sai ao lado do worker antigo")
}

func TestUp_BinarioDevNaoBloqueia(t *testing.T) {
	dir, f, _ := cenarioUp(t, "dev", true, map[int]string{101: "builder"})
	registrar(t, dir, 101, "builder", "5.3.1-beta")
	_, err := runRoot(t, "up", "--dir", dir, "--terminal", "tmux", "--sem-limpeza")
	require.NoError(t, err)
	assert.NotNil(t, f.attached)
}

func TestUp_ReiniciarDryRunNaoFecha(t *testing.T) {
	dir, f, _ := cenarioUp(t, "5.3.5-beta", true, map[int]string{101: "builder", 102: "reviewer"})
	registrar(t, dir, 101, "builder", "5.3.1-beta")
	registrar(t, dir, 102, "reviewer", "5.3.1-beta")
	f.proibirFechar = true
	upSinal = func(pid int, _ syscall.Signal) error {
		t.Errorf("--dry-run sinalizou o pid %d", pid)
		return nil
	}
	out, err := runRoot(t, "up", "--dir", dir, "--terminal", "tmux", "--reiniciar", "--dry-run")
	require.NoError(t, err)
	sessao := pipeline.TmuxSessionName(dir)
	assert.Contains(t, out, "tmux kill-session -t ="+sessao, "imprime o que fecharia")
	assert.Contains(t, out, "kill -TERM 101")
	assert.Contains(t, out, "kill -TERM 102")
	assert.Contains(t, out, "[DRY-RUN]")
	assert.Equal(t, 1, len(f.runs), "só o has-session, que só lê")
	assert.Equal(t, "has-session", f.runs[0][1])
	assert.Nil(t, f.attached)

	// Nas janelas do sistema, o mesmo: imprime os PIDs e não sinaliza.
	resetWorkerFlags()
	out, err = runRoot(t, "up", "--dir", dir, "--terminal", "native", "--reiniciar", "--dry-run")
	require.NoError(t, err)
	assert.NotContains(t, out, "kill-session")
	assert.Contains(t, out, "kill -TERM 101")
}

func TestUp_ReiniciarFechaEAbreComOBinarioAtual(t *testing.T) {
	dir, f, procs := cenarioUp(t, "5.3.5-beta", true, map[int]string{101: "builder", 102: "reviewer"})
	registrar(t, dir, 101, "builder", "5.3.1-beta")
	registrar(t, dir, 102, "reviewer", "5.3.1-beta")
	outro := t.TempDir()
	(*procs)[201] = "/usr/local/bin/forge-sdd worker --role builder --dir " + outro
	// O kill-session derruba o 102; o 101 (fora da sessão) sobrevive.
	f.aoMatar = func() { delete(*procs, 102) }
	var sinalizados []int
	upSinal = func(pid int, sig syscall.Signal) error {
		assert.Equal(t, syscall.SIGTERM, sig)
		sinalizados = append(sinalizados, pid)
		return nil
	}
	out, err := runRoot(t, "up", "--dir", dir, "--terminal", "tmux", "--reiniciar", "--sem-limpeza")
	require.NoError(t, err)
	assert.Equal(t, []int{101}, sinalizados, "nunca o worker de outro projeto (201)")
	assert.Equal(t, 1, f.passos("kill-session"))
	assert.Equal(t, 1, f.passos("new-session"), "abre de novo")
	assert.NotNil(t, f.attached)
	assert.NotContains(t, out, "já existia")
	var env []string
	for _, r := range f.runs {
		if r[1] == "set-environment" {
			env = append(env, strings.Join(r[4:], "="))
		}
	}
	require.Len(t, env, 2)
	assert.Equal(t, "FORGE_SDD_BIN=/usr/local/bin/forge-sdd", env[0], "a sessão nova aponta para o binário atual")
	assert.True(t, strings.HasPrefix(env[1], "PATH=/usr/local/bin"), env[1])
}

func TestUp_ReiniciarSemRegistroListaESaiComErro(t *testing.T) {
	dir, _, procs := cenarioUp(t, "5.3.5-beta", false, map[int]string{101: "builder"})
	registrar(t, dir, 101, "builder", "5.3.1-beta")
	(*procs)[103] = "/opt/forge/forge-sdd worker --role reviewer --dir " + dir // anterior à 5.3.5
	var sinalizados []int
	upSinal = func(pid int, _ syscall.Signal) error {
		sinalizados = append(sinalizados, pid)
		return nil
	}
	out, err := runRoot(t, "up", "--dir", dir, "--terminal", "native", "--reiniciar", "--sem-limpeza")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "feche-os à mão")
	assert.Equal(t, []int{101}, sinalizados, "só o registrado recebe sinal; o 103 sem registro não")
	assert.Contains(t, out, "pid 103: /opt/forge/forge-sdd worker --role reviewer", "lista PID e comando para fechar à mão")
	assert.Contains(t, out, "Continuam abertos")
}

func TestMenu_WorkerSemRegistroAvisaQueOReinicioNaoEncerra(t *testing.T) {
	dir, _, procs := cenarioUp(t, "5.3.5-beta", false, map[int]string{})
	(*procs)[103] = "/opt/forge/forge-sdd worker --role reviewer --dir " + dir
	p := &scripted{selects: map[string][]string{
		"Forge SDD":                  {valUp, "<esc>"},
		"Agente da sessão":           {config.CLIClaude, config.CLIClaude, config.CLIClaude},
		"Permissões do Builder e do": {config.PermissionProject},
	}, confirms: []bool{true, false}}
	env, rl, out := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	assert.Contains(t, out.String(), "o reinício não os encerra; feche-os à mão")
	assert.Contains(t, out.String(), "pid 103: /opt/forge/forge-sdd worker")
	assert.Empty(t, rl.calls)
}

func TestUp_HelpTemReiniciar(t *testing.T) {
	assert.NotNil(t, upCmd.Flags().Lookup("reiniciar"))
	assert.Contains(t, upCmd.Long, "--reiniciar")
}

func TestMenu_AbrirComWorkersDeOutraVersaoPerguntaReiniciar(t *testing.T) {
	for _, sim := range []bool{true, false} {
		t.Run(strconv.FormatBool(sim), func(t *testing.T) {
			dir, _, _ := cenarioUp(t, "5.3.5-beta", true, map[int]string{101: "builder"})
			registrar(t, dir, 101, "builder", "5.3.1-beta")
			p := &scripted{selects: map[string][]string{
				"Forge SDD":                  {valUp, "<esc>"},
				"Agente da sessão":           {config.CLIClaude, config.CLIClaude, config.CLIClaude},
				"Permissões do Builder e do": {config.PermissionProject},
			}, confirms: []bool{true, sim}}
			env, rl, out := menuFor(t, dir, p, allFound())
			require.NoError(t, runMenu(env))
			assert.Contains(t, strings.Join(p.asked, "|"), "Fechar a sessão e os workers do projeto e abrir com a 5.3.5-beta?")
			assert.Contains(t, out.String(), "forge-builder pid 101 versão 5.3.1-beta")
			if sim {
				assert.Equal(t, [][]string{{"up", "--dir", dir, "--sem-limpeza", "--reiniciar"}}, rl.calls)
			} else {
				assert.Empty(t, rl.calls, "o não volta ao menu sem abrir")
				assert.Contains(t, out.String(), "Nada foi aberto")
			}
		})
	}
}
