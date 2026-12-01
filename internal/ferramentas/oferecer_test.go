package ferramentas

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ofertaFalsa: macOS com brew e sem gh; Confirmar e Rodar falham o teste se forem chamados.
func ofertaFalsa(t *testing.T, out *bytes.Buffer) OfertaEnv {
	t.Helper()
	return OfertaEnv{
		Install:    envFalso("darwin", false, "brew"),
		Interativo: true,
		Confirmar: func(string) (bool, error) {
			t.Fatal("Confirmar não devia ser chamado")
			return false, nil
		},
		Rodar: func([]string) error {
			t.Fatal("Rodar não devia ser chamado")
			return nil
		},
		Saida: out,
	}
}

func TestOferecerPresenteNaoPergunta(t *testing.T) {
	var out bytes.Buffer
	env := ofertaFalsa(t, &out)
	env.Install = envFalso("darwin", false, "brew", "gh")
	assert.True(t, Oferecer(GH, env))
	assert.Empty(t, out.String())
}

func TestOferecerSemTTYSoAvisa(t *testing.T) {
	var out bytes.Buffer
	env := ofertaFalsa(t, &out)
	env.Interativo = false
	assert.False(t, Oferecer(GH, env))
	assert.Equal(t, "aviso: o gh não está no PATH; para instalar (macOS): brew install gh\n", out.String())
}

func TestOferecerDryRunNaoPergunta(t *testing.T) {
	var out bytes.Buffer
	env := ofertaFalsa(t, &out)
	env.DryRun = true
	assert.False(t, Oferecer(GH, env))
	assert.Contains(t, out.String(), "brew install gh")
}

func TestOferecerSemConfirmacaoNaoRoda(t *testing.T) {
	for nome, resposta := range map[string]error{"não": nil, "Esc": errors.New("cancelado")} {
		t.Run(nome, func(t *testing.T) {
			var out bytes.Buffer
			env := ofertaFalsa(t, &out)
			var pergunta string
			env.Confirmar = func(p string) (bool, error) { pergunta = p; return false, resposta }
			assert.False(t, Oferecer(GH, env))
			assert.Equal(t, "Instalar o gh agora com `brew install gh`?", pergunta)
			assert.Contains(t, out.String(), "brew install gh")
		})
	}
}

func TestOferecerConfirmadoRodaArgvSemShell(t *testing.T) {
	var out bytes.Buffer
	instalado := false
	env := ofertaFalsa(t, &out)
	env.Install = InstallEnv{
		GOOS: "linux",
		LookPath: func(n string) (string, error) {
			if n == "apt-get" || n == "sudo" || (n == "gh" && instalado) {
				return "/usr/bin/" + n, nil
			}
			return "", errors.New("not found")
		},
	}
	env.Confirmar = func(p string) (bool, error) {
		assert.Contains(t, p, "sudo apt-get install -y gh", "o sudo aparece antes da pergunta")
		return true, nil
	}
	var rodado []string
	env.Rodar = func(argv []string) error { rodado = argv; instalado = true; return nil }

	assert.True(t, Oferecer(GH, env))
	assert.Equal(t, []string{"sudo", "apt-get", "install", "-y", "gh"}, rodado, "argv explícito, sem sh -c")
	assert.Empty(t, out.String())
}

func TestOferecerFalhaNaInstalacaoAvisa(t *testing.T) {
	var out bytes.Buffer
	env := ofertaFalsa(t, &out)
	env.Confirmar = func(string) (bool, error) { return true, nil }
	env.Rodar = func([]string) error { return errors.New("exit status 1") }
	assert.False(t, Oferecer(GH, env))
	assert.Contains(t, out.String(), "a instalação do gh falhou")

	out.Reset()
	env.Rodar = func([]string) error { return nil }
	assert.False(t, Oferecer(GH, env), "rodou sem erro, mas o gh segue fora do PATH")
	assert.Contains(t, out.String(), "ainda não está no PATH")
}

func TestOferecerSemPlanoSoExplica(t *testing.T) {
	var out bytes.Buffer
	env := ofertaFalsa(t, &out)
	env.Install = envFalso("windows", false)
	env.Prefixo = "  ⚠️  "
	assert.False(t, Oferecer(Tmux, env))
	assert.Equal(t, "  ⚠️  o tmux não está no PATH e não sei instalá-lo aqui (o tmux não existe no Windows nativo (use o WSL ou --terminal native))\n", out.String())
}

func TestAutenticadoNaoEcoaSaida(t *testing.T) {
	var chamado []string
	run := func(name string, args ...string) (string, error) {
		chamado = append([]string{name}, args...)
		return "Token: gho_xxx\nLogged in to github.com account fulano", errors.New("exit status 1")
	}
	out := capturarStdout(t, func() { assert.False(t, Autenticado(run)) })
	assert.Equal(t, []string{"gh", "auth", "status"}, chamado)
	assert.NotContains(t, out, "gho_xxx")
	assert.Empty(t, out)

	require.True(t, Autenticado(func(string, ...string) (string, error) { return "Token: gho_yyy", nil }))
	assert.False(t, Autenticado(nil))
}

// capturarStdout roda fn com stdout e stderr do processo desviados e devolve o que foi escrito.
func capturarStdout(t *testing.T, fn func()) string {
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
