package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/ferramentas"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestMain troca a checagem do gh por um sistema falso com o gh instalado e autenticado, para
// nenhum teste do pacote olhar o PATH real, chamar o gh ou instalar algo (TST-04). A
// reconciliação do status e do queue reconcile começa com um gh ausente; o teste que precisa
// de outro troca o executor.
func TestMain(m *testing.M) {
	ferramentasEnv = func() ferramentasDeps { return depsFalsas(nil, "gh") }
	ghAusente := func(string, string, ...string) (string, error) { return "", exec.ErrNotFound }
	statusReconcileRunner = ghAusente
	queueReconcileRunner = ghAusente
	os.Exit(m.Run())
}

// depsFalsas: macOS com os programas dados no PATH e o gh autenticado. Com t, Confirmar e Rodar
// falham o teste se forem chamados.
func depsFalsas(t *testing.T, tools ...string) ferramentasDeps {
	has := map[string]bool{}
	for _, x := range tools {
		has[x] = true
	}
	d := ferramentasDeps{
		install: ferramentas.InstallEnv{GOOS: "darwin", LookPath: func(n string) (string, error) {
			if has[n] {
				return "/bin/" + n, nil
			}
			return "", errors.New("not found")
		}},
		runGh:  func(string, ...string) (string, error) { return "", nil },
		execGh: execGhFalso(nil),
	}
	if t != nil {
		d.confirmar = func(string) (bool, error) { t.Fatal("Confirmar não devia ser chamado"); return false, nil }
		d.rodar = func([]string) error { t.Fatal("Rodar não devia ser chamado"); return nil }
	}
	return d
}

// execGhFalso responde como um repositório com o gh logado (com workflow), remoto HTTPS com o helper
// do gh e permissão de escrita; troca dá respostas diferentes por comando. Nunca roda git nem gh.
func execGhFalso(troca map[string]string) ferramentas.Executor {
	respostas := map[string]string{
		"gh auth status":            "  ✓ Logged in to github.com account contasecreta (keyring)\n  - Active account: true\n  - Token scopes: 'repo', 'workflow'\n",
		"git remote get-url origin": "https://github.com/dono/repo.git",
		"git config --get-urlmatch credential.helper https://github.com": "!gh auth git-credential",
		"git ls-remote origin HEAD":                                      "abc\tHEAD",
		"gh repo view --json viewerPermission --jq .viewerPermission":    "WRITE",
	}
	for k, v := range troca {
		respostas[k] = v
	}
	return func(_ string, _ []string, name string, args ...string) (string, error) {
		out, ok := respostas[strings.Join(append([]string{name}, args...), " ")]
		if !ok || strings.HasPrefix(out, "ERRO:") {
			return strings.TrimPrefix(out, "ERRO:"), errors.New("exit status 1")
		}
		return out, nil
	}
}

func usarDeps(t *testing.T, d ferramentasDeps) {
	t.Helper()
	old := ferramentasEnv
	ferramentasEnv = func() ferramentasDeps { return d }
	t.Cleanup(func() { ferramentasEnv = old })
}

func TestDoctorAvisaSemGh(t *testing.T) {
	usarDeps(t, depsFalsas(t, "brew"))
	var out bytes.Buffer
	reportFerramentas(&out, t.TempDir(), false)
	assert.Contains(t, out.String(), "⚠️  o gh não está no PATH; para instalar (macOS): brew install gh")
}

func TestDoctorOfereceGhComTerminal(t *testing.T) {
	d := depsFalsas(t, "brew")
	var pergunta string
	d.confirmar = func(p string) (bool, error) { pergunta = p; return false, nil }
	usarDeps(t, d)
	var out bytes.Buffer
	reportFerramentas(&out, t.TempDir(), true)
	assert.Equal(t, "Instalar o gh agora com `brew install gh`?", pergunta)
	assert.Contains(t, out.String(), "o gh não foi instalado; quando quiser: brew install gh")
}

func TestDoctorAvisaGhSemLogin(t *testing.T) {
	d := depsFalsas(t, "gh")
	d.execGh = execGhFalso(map[string]string{"gh auth status": "ERRO:Token: gho_xxx"})
	usarDeps(t, d)
	var out bytes.Buffer
	reportFerramentas(&out, t.TempDir(), true)
	assert.Contains(t, out.String(), "✗ GitHub: O gh está sem login")
	assert.Contains(t, out.String(), "→ O que fazer: rode você mesmo (o forge não roda): gh auth login")
	assert.NotContains(t, out.String(), "gho_xxx")

	out.Reset()
	usarDeps(t, depsFalsas(t, "gh"))
	reportFerramentas(&out, t.TempDir(), true)
	assert.Contains(t, out.String(), "✓ GitHub: gh autenticado.")
	assert.Contains(t, out.String(), "✓ GitHub: Push liberado")
	assert.NotContains(t, out.String(), "contasecreta")
}

func TestDoctorEPreflightMostramMesmoGitHub(t *testing.T) {
	casos := map[string]map[string]string{
		"tudo certo":   nil,
		"sem login":    {"gh auth status": "ERRO:not logged in"},
		"push negado":  {"gh repo view --json viewerPermission --jq .viewerPermission": "READ"},
		"sem workflow": {"gh auth status": "  ✓ Logged in to github.com account contasecreta (keyring)\n  - Active account: true\n  - Token scopes: 'repo'\n"},
		"sem helper":   {"git config --get-urlmatch credential.helper https://github.com": "ERRO:"},
		"sem rede": {
			"gh auth status":            "ERRO:  X Failed to log in to github.com\n  - error connecting to api.github.com",
			"git ls-remote origin HEAD": "ERRO:fatal: unable to access: Could not resolve host: github.com",
		},
	}
	for nome, troca := range casos {
		t.Run(nome, func(t *testing.T) {
			d := depsFalsas(t, "gh")
			d.execGh = execGhFalso(troca)
			usarDeps(t, d)
			dir := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(dir, ".github", "workflows"), 0o755))

			var doctor bytes.Buffer
			reportFerramentas(&doctor, dir, false)

			env := pipeline.PreflightEnv{
				LookPath: func(n string) (string, error) { return "/bin/" + n, nil },
				Exists:   func(string) bool { return true },
				GitHub:   func(dir string) []pipeline.Item { return itensGitHub(dir, ferramentasEnv(), false) },
			}
			var progresso bytes.Buffer
			env.Progresso = &progresso
			items := pipeline.Preflight(dir, config.DefaultForgeConfig(), env)
			var doPreflight []pipeline.Item
			for _, it := range items {
				if it.Session == "github" {
					doPreflight = append(doPreflight, it)
				}
			}
			require.NotEmpty(t, doPreflight)
			assert.Contains(t, doctor.String(), pipeline.FormatPreflight(doPreflight), "o doctor mostra exatamente as linhas do preflight")
			assert.NotContains(t, doctor.String(), "contasecreta")
			assert.Equal(t, pipeline.MsgConferindoGitHub+"\n", progresso.String(), "o preflight avisa antes de ir à rede")
			assert.Contains(t, doctor.String(), pipeline.MsgConferindoGitHub+"\n"+pipeline.FormatPreflight(doPreflight), "o doctor avisa antes das linhas")
			if nome == "sem rede" {
				assert.False(t, pipeline.PreflightBlocked(items), "falta de rede não bloqueia o Abrir:\n%s", pipeline.FormatPreflight(items))
				assert.NotContains(t, doctor.String(), "gh auth login")
			}
		})
	}
}

func TestDoctorMostraComandoDoTmux(t *testing.T) {
	usarDeps(t, depsFalsas(t, "gh", "brew"))
	dir := t.TempDir()
	cfg := config.DefaultForgeConfig()
	cfg.Terminal = config.TerminalTmux
	require.NoError(t, config.SaveForgeConfig(dir, cfg))
	var out bytes.Buffer
	reportFerramentas(&out, dir, true)
	assert.Contains(t, out.String(), "o tmux não está no PATH; as sessões abrem em janelas do sistema. Para instalar (macOS): brew install tmux")

	// sem terminal tmux no forge.json, o tmux não aparece
	out.Reset()
	reportFerramentas(&out, t.TempDir(), true)
	assert.NotContains(t, out.String(), "tmux")
}

func TestDoctorHarnessNaoOfereceInstalar(t *testing.T) {
	d := depsFalsas(t)
	d.install.LookPath = func(string) (string, error) { t.Fatal("o --harness não confere o gh"); return "", nil }
	d.runGh = func(string, ...string) (string, error) { t.Fatal("o --harness não chama o gh"); return "", nil }
	d.execGh = func(string, []string, string, ...string) (string, error) {
		t.Fatal("o --harness não chama o gh nem o git")
		return "", nil
	}
	usarDeps(t, d)
	dir := t.TempDir()
	for _, args := range [][]string{{"doctor", "--harness", dir}, {"doctor", "--harness", "--json", dir}} {
		out, _ := runRoot(t, args...)
		assert.NotContains(t, out, "Ferramentas do sistema")
	}
	_ = doctorCmd.Flags().Set("harness", "false")
	_ = doctorCmd.Flags().Set("json", "false")
}

func TestInitYesNaoOfereceGh(t *testing.T) {
	usarDeps(t, depsFalsas(t, "brew"))
	old := isInteractive
	isInteractive = func() bool { return true }
	t.Cleanup(func() { isInteractive = old })
	dir := t.TempDir()
	_ = initCmd.Flags().Set("yes", "true")
	_ = initCmd.Flags().Set("name", "demo")
	_ = initCmd.Flags().Set("stack", "go")
	_ = initCmd.Flags().Set("db", "none")
	var out string
	captureStdout(t, func() {
		var err error
		out, err = runRoot(t, "init", dir)
		require.NoError(t, err)
	})
	assert.Contains(t, out, "aviso: o gh não está no PATH; para instalar (macOS): brew install gh")
}

func TestUpdateSemVCSGithubNaoConfereGh(t *testing.T) {
	dir := t.TempDir()
	_ = initCmd.Flags().Set("yes", "true")
	_ = initCmd.Flags().Set("name", "demo")
	_ = initCmd.Flags().Set("stack", "go")
	_ = initCmd.Flags().Set("db", "none")
	captureStdout(t, func() {
		_, err := runRoot(t, "init", dir)
		require.NoError(t, err)
	})
	constituicao := filepath.Join(dir, "sdd", "memory", "constitution.md")
	b, err := os.ReadFile(constituicao)
	require.NoError(t, err)
	b = bytes.Replace(b, []byte("| VCS / Work Item System | github |"), []byte("| VCS / Work Item System | azure-devops |"), 1)
	require.Contains(t, string(b), "| VCS / Work Item System | azure-devops |")
	require.NoError(t, os.WriteFile(constituicao, b, 0o644))

	d := depsFalsas(t)
	d.install.LookPath = func(string) (string, error) { t.Fatal("sem VCS github, o gh não é conferido"); return "", nil }
	usarDeps(t, d)
	_ = updateCmd.Flags().Set("yes", "true")
	t.Cleanup(func() { _ = updateCmd.Flags().Set("yes", "false") })
	var out string
	captureStdout(t, func() {
		out, err = runRoot(t, "update", dir)
		require.NoError(t, err)
	})
	assert.NotContains(t, out, "gh")
}
