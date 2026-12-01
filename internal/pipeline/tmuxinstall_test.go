package pipeline

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTerminalDecisao(t *testing.T) {
	look := func(tools ...string) func(string) (string, error) {
		return func(n string) (string, error) {
			for _, x := range tools {
				if x == n {
					return "/bin/" + n, nil
				}
			}
			return "", errors.New("not found")
		}
	}
	decide := func(goos, flag, cfgTerm string, tools ...string) (d TerminalDecision, out string, err error) {
		out = capturarSaida(t, func() {
			d, err = DecideTerminal(flag, config.ForgeConfig{Terminal: cfgTerm}, TerminalPrompt{
				Env: LaunchEnv{GOOS: goos, LookPath: look(tools...)},
			})
		})
		return d, out, err
	}

	// padrão: janelas do sistema, mesmo com tmux instalado, sem aviso
	for _, c := range []string{"", config.TerminalAuto, config.TerminalNative} {
		d, out, err := decide("linux", "", c, "tmux")
		require.NoError(t, err)
		assert.Equal(t, config.TerminalNative, d.Terminal)
		assert.Empty(t, out)
	}
	// opção explícita (flag ou config) com tmux presente
	d, _, err := decide("linux", "tmux", "", "tmux")
	require.NoError(t, err)
	assert.Equal(t, config.TerminalTmux, d.Terminal)
	assert.False(t, d.Auto)
	d, _, err = decide("darwin", "", config.TerminalTmux, "tmux")
	require.NoError(t, err)
	assert.Equal(t, config.TerminalTmux, d.Terminal)
	// flag vence a config
	d, _, err = decide("linux", "native", config.TerminalTmux, "tmux")
	require.NoError(t, err)
	assert.Equal(t, config.TerminalNative, d.Terminal)
	// tmux ausente: cai para native em silêncio, sem erro
	d, out, err := decide("darwin", "tmux", "", "brew")
	require.NoError(t, err)
	assert.Equal(t, config.TerminalNative, d.Terminal)
	assert.True(t, d.Auto)
	assert.Empty(t, out)
	// Windows nativo: cai para native em silêncio
	d, out, err = decide("windows", "tmux", "", "tmux")
	require.NoError(t, err)
	assert.Equal(t, config.TerminalNative, d.Terminal)
	assert.True(t, d.Auto)
	assert.Empty(t, out)
	// valor inválido é recusado
	_, _, err = decide("linux", "janelas", "", "tmux")
	assert.Error(t, err)
}

// capturarSaida roda fn com stdout e stderr do processo desviados e devolve o que foi escrito.
func capturarSaida(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	defer func() { _ = r.Close() }()
	stdout, stderr := os.Stdout, os.Stderr
	defer func() { os.Stdout, os.Stderr = stdout, stderr }()
	os.Stdout, os.Stderr = w, w
	fn()
	require.NoError(t, w.Close())
	b, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(b)
}

func TestDecideTerminalSemTmuxSilencioso(t *testing.T) {
	// brew presente: havia como sugerir a instalação, e mesmo assim nada é escrito.
	env := LaunchEnv{GOOS: "darwin", LookPath: func(n string) (string, error) {
		if n == "brew" {
			return "/bin/brew", nil
		}
		return "", errors.New("not found")
	}}
	for _, c := range []struct{ nome, flag, cfgTerm string }{
		{"flag --terminal tmux", config.TerminalTmux, ""},
		{"forge.json terminal tmux", "", config.TerminalTmux},
	} {
		t.Run(c.nome, func(t *testing.T) {
			var d TerminalDecision
			var err error
			out := capturarSaida(t, func() {
				d, err = DecideTerminal(c.flag, config.ForgeConfig{Terminal: c.cfgTerm}, TerminalPrompt{Env: env})
			})
			require.NoError(t, err)
			assert.Empty(t, out)
			assert.Equal(t, config.TerminalNative, d.Terminal)
			assert.True(t, d.Auto)
		})
	}
}

type fakeTmuxRunner struct {
	hasSession bool
	errOn      map[string]error
	runs       [][]string
}

func (f *fakeTmuxRunner) Run(argv []string) error {
	f.runs = append(f.runs, argv)
	if len(argv) > 1 {
		if argv[1] == "has-session" {
			if f.hasSession {
				return nil
			}
			return errors.New("sem sessao")
		}
		if f.errOn != nil {
			if err, ok := f.errOn[argv[1]]; ok {
				return err
			}
		}
	}
	return nil
}

func (f *fakeTmuxRunner) Attach(argv []string) error {
	f.runs = append(f.runs, argv)
	if len(argv) > 1 && f.errOn != nil {
		if err, ok := f.errOn[argv[1]]; ok {
			return err
		}
	}
	return nil
}

func TestTmuxFallback(t *testing.T) {
	plan := &TmuxPlan{
		Session: "test-sess",
		Create:  [][]string{{"tmux", "new-session", "-d", "-s", "test-sess"}},
		Attach:  []string{"tmux", "attach-session", "-t", "=test-sess"},
	}

	// 1. Em auto=true, erro no new-session desfaz e aciona fallback
	var warn bytes.Buffer
	fallbackCalled := false
	runnerErr := &fakeTmuxRunner{errOn: map[string]error{"new-session": errors.New("server exited unexpectedly")}}

	created, fellBack, err := LaunchTerminalTmux(plan, runnerErr, true, &warn, func() error {
		fallbackCalled = true
		return nil
	})
	require.NoError(t, err)
	assert.False(t, created)
	assert.True(t, fellBack)
	assert.True(t, fallbackCalled)
	assert.Contains(t, warn.String(), "Abrindo em janelas do sistema")

	// 2. Em auto=false (explícito), erro não chama fallback e retorna erro
	warn.Reset()
	fallbackCalled = false
	_, fellBack, err = LaunchTerminalTmux(plan, runnerErr, false, &warn, func() error {
		fallbackCalled = true
		return nil
	})
	require.Error(t, err)
	assert.False(t, fellBack)
	assert.False(t, fallbackCalled)

	// 3. TmuxAttachError (sessão criada, attach falhou) nunca chama fallback para não duplicar agentes
	runnerAttachErr := &fakeTmuxRunner{errOn: map[string]error{"attach-session": errors.New("no tty")}}
	fallbackCalled = false
	_, fellBack, err = LaunchTerminalTmux(plan, runnerAttachErr, true, nil, func() error {
		fallbackCalled = true
		return nil
	})
	require.Error(t, err)
	var target *TmuxAttachError
	assert.True(t, errors.As(err, &target))
	assert.False(t, fellBack)
	assert.False(t, fallbackCalled)
}
