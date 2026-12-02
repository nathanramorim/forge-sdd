package ferramentas

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// statusComWorkflow e statusSemWorkflow imitam o gh auth status; a conta e os escopos nunca podem
// aparecer num achado (SEG-05).
const (
	contaFalsa        = "contasecreta42"
	statusComWorkflow = "github.com\n  ✓ Logged in to github.com account " + contaFalsa + " (keyring)\n  - Active account: true\n  - Git operations protocol: https\n  - Token: gho_************\n  - Token scopes: 'gist', 'read:org', 'repo', 'workflow'\n"
	statusSemWorkflow = "github.com\n  ✓ Logged in to github.com account " + contaFalsa + " (keyring)\n  - Active account: true\n  - Git operations protocol: https\n  - Token: gho_************\n  - Token scopes: 'gist', 'read:org', 'repo'\n"
)

// execFalso responde por comando e registra cada chamada com o ambiente usado.
type execFalso struct {
	respostas map[string]resposta
	chamadas  []string
	ambientes [][]string
}

type resposta struct {
	out string
	err error
}

func (e *execFalso) rodar(_ string, env []string, name string, args ...string) (string, error) {
	linha := strings.Join(append([]string{name}, args...), " ")
	e.chamadas = append(e.chamadas, linha)
	e.ambientes = append(e.ambientes, env)
	if r, ok := e.respostas[linha]; ok {
		return r.out, r.err
	}
	return "", errors.New("exit status 1")
}

// execTudoCerto: gh logado com workflow, remoto HTTPS com o helper do gh e permissão de escrita.
func execTudoCerto() *execFalso {
	return &execFalso{respostas: map[string]resposta{
		"gh auth status":            {out: statusComWorkflow},
		"git remote get-url origin": {out: "https://github.com/dono/repo.git\n"},
		"git config --get-urlmatch credential.helper https://github.com": {out: "\n!/usr/bin/gh auth git-credential\n"},
		"git ls-remote origin HEAD":                                      {out: "abc123\tHEAD\n"},
		"gh repo view --json viewerPermission --jq .viewerPermission":    {out: "WRITE\n"},
	}}
}

func ambiente(t *testing.T, ex *execFalso) AmbienteGitHub {
	t.Helper()
	return AmbienteGitHub{
		Dir:      t.TempDir(),
		Rodar:    ex.rodar,
		LookPath: func(n string) (string, error) { return "/bin/" + n, nil },
		Getenv:   func(string) string { return "/tmp/agent.sock" },
		Confirmar: func(string) (bool, error) {
			t.Fatal("Confirmar não devia ser chamado")
			return false, nil
		},
		RodarNoTerminal: func([]string) error {
			t.Fatal("RodarNoTerminal não devia ser chamado")
			return nil
		},
	}
}

func achado(t *testing.T, achados []AchadoGitHub, nome string) AchadoGitHub {
	t.Helper()
	for _, a := range achados {
		if a.Nome == nome {
			return a
		}
	}
	t.Fatalf("achado %q ausente em %+v", nome, achados)
	return AchadoGitHub{}
}

func TestChecarGitHubTudoCertoSoOK(t *testing.T) {
	ex := execTudoCerto()
	achados := ChecarGitHub(ambiente(t, ex))
	require.Len(t, achados, 4)
	for _, a := range achados {
		assert.Equal(t, NivelOK, a.Nivel, a.Nome)
	}
	for _, env := range ex.ambientes {
		assert.Equal(t, AmbienteNaoInterativo, env, "toda chamada roda sem prompt e com SSH em BatchMode")
	}
	assert.Contains(t, AmbienteNaoInterativo, "GIT_TERMINAL_PROMPT=0")
	assert.Contains(t, AmbienteNaoInterativo, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
}

func TestChecarGitHubSemLoginBloqueiaEExigeHumano(t *testing.T) {
	ex := execTudoCerto()
	ex.respostas["gh auth status"] = resposta{out: "You are not logged into any GitHub hosts.", err: errors.New("exit status 1")}
	achados := ChecarGitHub(ambiente(t, ex))
	login := achado(t, achados, AchadoGhLogin)
	assert.Equal(t, NivelBloqueio, login.Nivel)
	assert.True(t, login.ExigeHumano)
	assert.Equal(t, CorrecaoLogin, login.Correcao)
	assert.NotContains(t, ex.chamadas, "gh repo view --json viewerPermission --jq .viewerPermission")
}

func TestChecarGitHubSemGhNoPath(t *testing.T) {
	ex := execTudoCerto()
	amb := ambiente(t, ex)
	amb.LookPath = func(string) (string, error) { return "", errors.New("not found") }
	achados := ChecarGitHub(amb)
	require.Len(t, achados, 1)
	assert.Equal(t, NivelBloqueio, achados[0].Nivel)
	assert.Empty(t, ex.chamadas)
}

func TestChecarGitHubSemHelperOfereceSetupGit(t *testing.T) {
	ex := execTudoCerto()
	delete(ex.respostas, "git config --get-urlmatch credential.helper https://github.com")
	amb := ambiente(t, ex)
	amb.Interativo = true
	var pergunta string
	var rodou []string
	amb.Confirmar = func(p string) (bool, error) { pergunta = p; return true, nil }
	amb.RodarNoTerminal = func(argv []string) error {
		rodou = argv
		ex.respostas["git config --get-urlmatch credential.helper https://github.com"] = resposta{out: "!gh auth git-credential\n"}
		return nil
	}
	cred := achado(t, ChecarGitHub(amb), AchadoGitCredencial)
	assert.Contains(t, pergunta, "`gh auth setup-git`")
	assert.Equal(t, []string{"gh", "auth", "setup-git"}, rodou)
	assert.Equal(t, NivelOK, cred.Nivel)
	assert.NotContains(t, ex.chamadas, "gh auth setup-git", "o setup-git roda no terminal, nunca no executor calado")
}

func TestChecarGitHubSetupGitRecusadoSoAvisa(t *testing.T) {
	ex := execTudoCerto()
	delete(ex.respostas, "git config --get-urlmatch credential.helper https://github.com")
	amb := ambiente(t, ex)
	amb.Interativo = true
	amb.Confirmar = func(string) (bool, error) { return false, nil }
	cred := achado(t, ChecarGitHub(amb), AchadoGitCredencial)
	assert.Equal(t, NivelAviso, cred.Nivel)
	assert.Equal(t, CorrecaoSetupGit, cred.Correcao)
	assert.False(t, cred.ExigeHumano)
}

func TestChecarGitHubSemTTYNaoCorrige(t *testing.T) {
	casos := map[string]func(*AmbienteGitHub){
		"sem TTY":   func(a *AmbienteGitHub) { a.Interativo = false },
		"--yes":     func(a *AmbienteGitHub) { a.Interativo, a.Sim = true, true },
		"--dry-run": func(a *AmbienteGitHub) { a.Interativo, a.DryRun = true, true },
	}
	for nome, ajuste := range casos {
		t.Run(nome, func(t *testing.T) {
			ex := execTudoCerto()
			delete(ex.respostas, "git config --get-urlmatch credential.helper https://github.com")
			amb := ambiente(t, ex) // Confirmar e RodarNoTerminal falham o teste se chamados
			ajuste(&amb)
			cred := achado(t, ChecarGitHub(amb), AchadoGitCredencial)
			assert.Equal(t, NivelAviso, cred.Nivel)
			assert.Equal(t, CorrecaoSetupGit, cred.Correcao)
			for _, c := range ex.chamadas {
				assert.NotContains(t, c, "setup-git")
			}
		})
	}
}

func TestChecarGitHubHelperSoComRemotoHTTPS(t *testing.T) {
	ex := execTudoCerto()
	ex.respostas["git remote get-url origin"] = resposta{out: "git@github.com:dono/repo.git\n"}
	achados := ChecarGitHub(ambiente(t, ex))
	for _, a := range achados {
		assert.NotEqual(t, AchadoGitCredencial, a.Nome)
	}
	assert.NotContains(t, ex.chamadas, "git config --get-urlmatch credential.helper https://github.com")
}

func TestChecarGitHubSemWorkflowComJobQueCitaWorkflowsBloqueia(t *testing.T) {
	ex := execTudoCerto()
	ex.respostas["gh auth status"] = resposta{out: statusSemWorkflow}
	amb := ambiente(t, ex)
	amb.SpecsPendentes = []string{"# feat\n| `.github/workflows/ci.yml` | novo job |\n"}
	wf := achado(t, ChecarGitHub(amb), AchadoGhWorkflow)
	assert.Equal(t, NivelBloqueio, wf.Nivel)
	assert.True(t, wf.ExigeHumano)
	assert.Equal(t, CorrecaoWorkflow, wf.Correcao)
}

func TestChecarGitHubSemWorkflowComPastaDeWorkflowsAvisa(t *testing.T) {
	ex := execTudoCerto()
	ex.respostas["gh auth status"] = resposta{out: statusSemWorkflow}
	amb := ambiente(t, ex)
	require.NoError(t, os.MkdirAll(filepath.Join(amb.Dir, ".github", "workflows"), 0o755))
	amb.SpecsPendentes = []string{"# feat sem workflows\n"}
	wf := achado(t, ChecarGitHub(amb), AchadoGhWorkflow)
	assert.Equal(t, NivelAviso, wf.Nivel)
	assert.True(t, wf.ExigeHumano)
}

func TestChecarGitHubSemWorkflowSemPastaOK(t *testing.T) {
	ex := execTudoCerto()
	ex.respostas["gh auth status"] = resposta{out: statusSemWorkflow}
	assert.Equal(t, NivelOK, achado(t, ChecarGitHub(ambiente(t, ex)), AchadoGhWorkflow).Nivel)
}

func TestChecarGitHubWorkflowDaContaAtiva(t *testing.T) {
	duasContas := "github.com\n  ✓ Logged in to github.com account outra (keyring)\n  - Active account: false\n  - Token scopes: 'repo', 'workflow'\n" +
		"  ✓ Logged in to github.com account ativa (keyring)\n  - Active account: true\n  - Token scopes: 'repo'\n"
	ex := execTudoCerto()
	ex.respostas["gh auth status"] = resposta{out: duasContas}
	amb := ambiente(t, ex)
	amb.SpecsPendentes = []string{".github/workflows/x.yml"}
	assert.Equal(t, NivelBloqueio, achado(t, ChecarGitHub(amb), AchadoGhWorkflow).Nivel)
}

func TestChecarGitHubPushNegadoBloqueia(t *testing.T) {
	t.Run("viewerPermission READ", func(t *testing.T) {
		ex := execTudoCerto()
		ex.respostas["gh repo view --json viewerPermission --jq .viewerPermission"] = resposta{out: "READ\n"}
		push := achado(t, ChecarGitHub(ambiente(t, ex)), AchadoGitPush)
		assert.Equal(t, NivelBloqueio, push.Nivel)
		assert.Contains(t, push.Mensagem, "sem permissão de push")
	})
	t.Run("SSH sem SSH_AUTH_SOCK", func(t *testing.T) {
		ex := execTudoCerto()
		ex.respostas["git remote get-url origin"] = resposta{out: "git@github.com:dono/repo.git\n"}
		ex.respostas["git ls-remote origin HEAD"] = resposta{out: "git@github.com: Permission denied (publickey).", err: errors.New("exit status 128")}
		amb := ambiente(t, ex)
		amb.Getenv = func(string) string { return "" }
		push := achado(t, ChecarGitHub(amb), AchadoGitPush)
		assert.Equal(t, NivelBloqueio, push.Nivel)
		assert.Contains(t, push.Mensagem, "SSH_AUTH_SOCK")
	})
	t.Run("SSH com chave recusada", func(t *testing.T) {
		ex := execTudoCerto()
		ex.respostas["git remote get-url origin"] = resposta{out: "git@github.com:dono/repo.git\n"}
		ex.respostas["git ls-remote origin HEAD"] = resposta{out: "git@github.com: Permission denied (publickey).", err: errors.New("exit status 128")}
		push := achado(t, ChecarGitHub(ambiente(t, ex)), AchadoGitPush)
		assert.Equal(t, NivelBloqueio, push.Nivel)
		assert.Contains(t, push.Mensagem, "chave SSH")
	})
	t.Run("HTTPS pedindo senha", func(t *testing.T) {
		ex := execTudoCerto()
		ex.respostas["git ls-remote origin HEAD"] = resposta{out: "fatal: could not read Username for 'https://github.com': terminal prompts disabled", err: errors.New("exit status 128")}
		push := achado(t, ChecarGitHub(ambiente(t, ex)), AchadoGitPush)
		assert.Equal(t, NivelBloqueio, push.Nivel)
		assert.Equal(t, CorrecaoSetupGit, push.Correcao)
	})
}

func TestChecarGitHubSemOrigemAvisa(t *testing.T) {
	ex := execTudoCerto()
	delete(ex.respostas, "git remote get-url origin")
	push := achado(t, ChecarGitHub(ambiente(t, ex)), AchadoGitPush)
	assert.Equal(t, NivelAviso, push.Nivel)
	assert.NotContains(t, ex.chamadas, "git ls-remote origin HEAD")
}

func TestChecarGitHubNuncaRodaLoginNemRefresh(t *testing.T) {
	cenarios := map[string]func(*execFalso){
		"sem login": func(e *execFalso) {
			e.respostas["gh auth status"] = resposta{out: "not logged in", err: errors.New("exit status 1")}
		},
		"sem workflow": func(e *execFalso) { e.respostas["gh auth status"] = resposta{out: statusSemWorkflow} },
		"tudo certo":   func(*execFalso) {},
	}
	for nome, ajuste := range cenarios {
		t.Run(nome, func(t *testing.T) {
			ex := execTudoCerto()
			ajuste(ex)
			amb := ambiente(t, ex)
			amb.Interativo = true
			amb.SpecsPendentes = []string{".github/workflows/ci.yml"}
			amb.Confirmar = func(string) (bool, error) { return true, nil }
			amb.RodarNoTerminal = func(argv []string) error {
				assert.Equal(t, []string{"gh", "auth", "setup-git"}, argv, "só o setup-git pode ser oferecido")
				return nil
			}
			achados := ChecarGitHub(amb)
			for _, c := range ex.chamadas {
				assert.NotContains(t, c, "gh auth login")
				assert.NotContains(t, c, "gh auth refresh")
				assert.NotContains(t, c, "gh auth logout")
			}
			for _, a := range achados {
				if strings.Contains(a.Correcao, "gh auth login") || strings.Contains(a.Correcao, "gh auth refresh") {
					assert.True(t, a.ExigeHumano, "%s: login e refresh só aparecem como ação para o humano", a.Nome)
				}
			}
		})
	}
}

func TestChecarGitHubNaoEcoaEscopos(t *testing.T) {
	segredos := []string{contaFalsa, "gho_", "gist", "read:org", "'repo'", "Token scopes"}
	for nome, status := range map[string]string{"com workflow": statusComWorkflow, "sem workflow": statusSemWorkflow} {
		t.Run(nome, func(t *testing.T) {
			ex := execTudoCerto()
			ex.respostas["gh auth status"] = resposta{out: status}
			amb := ambiente(t, ex)
			amb.SpecsPendentes = []string{".github/workflows/ci.yml"}
			for _, a := range ChecarGitHub(amb) {
				for _, s := range segredos {
					assert.NotContains(t, a.Mensagem, s, a.Nome)
					assert.NotContains(t, a.Correcao, s, a.Nome)
				}
			}
		})
	}
}

func TestChecarGitHubSemRedeAvisaSemPedirLogin(t *testing.T) {
	falhaGh := resposta{out: "github.com\n  X Failed to log in to github.com using token (GH_TOKEN)\n  - error connecting to api.github.com\n", err: errors.New("exit status 1")}
	cenarios := map[string]struct {
		remoto, lsRemote string
		errLs            error
		semAgente        bool
	}{
		"HTTPS sem DNS":       {"https://github.com/dono/repo.git", "fatal: unable to access 'https://github.com/dono/repo.git/': Could not resolve host: github.com", errors.New("exit status 128"), false},
		"SSH sem DNS":         {"git@github.com:dono/repo.git", "ssh: Could not resolve hostname github.com: nodename nor servname provided, or not known", errors.New("exit status 128"), true},
		"rede inalcançável":   {"https://github.com/dono/repo.git", "fatal: unable to access: Failed to connect to github.com port 443: Network is unreachable", errors.New("exit status 128"), false},
		"prazo do ls-remote":  {"git@github.com:dono/repo.git", "", ErrPrazo, true},
		"SSH com prazo vazio": {"git@github.com:dono/repo.git", "", context.DeadlineExceeded, false},
	}
	for nome, c := range cenarios {
		t.Run(nome, func(t *testing.T) {
			ex := execTudoCerto()
			ex.respostas["gh auth status"] = falhaGh
			ex.respostas["git remote get-url origin"] = resposta{out: c.remoto}
			ex.respostas["git ls-remote origin HEAD"] = resposta{out: c.lsRemote, err: c.errLs}
			amb := ambiente(t, ex)
			if c.semAgente {
				amb.Getenv = func(string) string { return "" }
			}
			achados := ChecarGitHub(amb)

			login := achado(t, achados, AchadoGhLogin)
			assert.Equal(t, NivelAviso, login.Nivel)
			assert.Contains(t, login.Mensagem, "sem rede")
			push := achado(t, achados, AchadoGitPush)
			assert.Equal(t, NivelAviso, push.Nivel)
			assert.Contains(t, push.Mensagem, "sem rede")
			for _, a := range achados {
				// O Abrir do forge up (pipeline.PreflightBlocked) só para em bloqueio.
				assert.NotEqual(t, NivelBloqueio, a.Nivel, "%s: falta de rede não bloqueia o Abrir", a.Nome)
				assert.NotContains(t, a.Correcao, CorrecaoLogin, a.Nome)
				assert.False(t, a.ExigeHumano, a.Nome)
				assert.NotContains(t, a.Mensagem, "SSH_AUTH_SOCK", a.Nome)
				assert.NotContains(t, a.Mensagem, "por HTTPS sem prompt", a.Nome)
			}
		})
	}
	t.Run("gh repo view sem rede", func(t *testing.T) {
		ex := execTudoCerto()
		ex.respostas["gh repo view --json viewerPermission --jq .viewerPermission"] = resposta{out: "error connecting to api.github.com", err: errors.New("exit status 1")}
		push := achado(t, ChecarGitHub(ambiente(t, ex)), AchadoGitPush)
		assert.Equal(t, NivelAviso, push.Nivel)
		assert.Contains(t, push.Mensagem, "sem rede")
	})
	t.Run("login recusado com rede continua bloqueando", func(t *testing.T) {
		ex := execTudoCerto()
		ex.respostas["gh auth status"] = resposta{out: "  X Failed to log in to github.com: the token in GH_TOKEN is invalid.", err: errors.New("exit status 1")}
		login := achado(t, ChecarGitHub(ambiente(t, ex)), AchadoGhLogin)
		assert.Equal(t, NivelBloqueio, login.Nivel)
		assert.Equal(t, CorrecaoLogin, login.Correcao)
	})
}

// TestChecarGitHubHelperGlobalReconhecido usa o git de verdade num repositório em t.TempDir(), com
// um gitconfig global falso (GIT_CONFIG_GLOBAL): o credential.helper global do gh também vale.
func TestChecarGitHubHelperGlobalReconhecido(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git fora do PATH")
	}
	casos := map[string]struct {
		global string
		ok     bool
	}{
		"helper global do gh":      {"[credential]\n\thelper = !gh auth git-credential\n", true},
		"helper do host do gh":     {"[credential]\n\thelper = osxkeychain\n[credential \"https://github.com\"]\n\thelper =\n\thelper = !/opt/bin/gh auth git-credential\n", true},
		"só o keychain do sistema": {"[credential]\n\thelper = osxkeychain\n", false},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			raiz := t.TempDir()
			global := filepath.Join(raiz, "gitconfig")
			require.NoError(t, os.WriteFile(global, []byte(c.global), 0o600))
			isolado := []string{"GIT_CONFIG_GLOBAL=" + global, "GIT_CONFIG_NOSYSTEM=1", "HOME=" + raiz}
			repo := filepath.Join(raiz, "repo")
			require.NoError(t, os.MkdirAll(repo, 0o755))
			for _, args := range [][]string{{"init", "-q"}, {"remote", "add", "origin", "https://github.com/dono/repo.git"}} {
				_, err := RodarSemTerminal(repo, isolado, "git", args...)
				require.NoError(t, err)
			}
			falso := execTudoCerto()
			amb := ambiente(t, falso)
			amb.Dir = repo
			amb.Rodar = func(dir string, env []string, name string, args ...string) (string, error) {
				if name == "git" && len(args) > 0 && (args[0] == "config" || args[0] == "remote") {
					return RodarSemTerminal(dir, append(append([]string{}, env...), isolado...), name, args...)
				}
				return falso.rodar(dir, env, name, args...)
			}
			cred := achado(t, ChecarGitHub(amb), AchadoGitCredencial)
			if c.ok {
				assert.Equal(t, NivelOK, cred.Nivel)
			} else {
				assert.Equal(t, NivelAviso, cred.Nivel)
				assert.Equal(t, CorrecaoSetupGit, cred.Correcao)
			}
		})
	}
}

// Negativo: o prazo por chamada informado corta o comando e devolve ErrPrazo (o forge status usa
// 4 s, feat-119-01b). Roda o sleep do sistema, nunca o gh.
func TestRodarSemTerminalComPrazo_CortaNoPrazo(t *testing.T) {
	if _, err := exec.LookPath("sleep"); err != nil {
		t.Skip("sem sleep no PATH")
	}
	_, err := RodarSemTerminalComPrazo(t.TempDir(), nil, 100*time.Millisecond, "sleep", "5")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrPrazo)
	assert.Contains(t, err.Error(), "100ms")
}
