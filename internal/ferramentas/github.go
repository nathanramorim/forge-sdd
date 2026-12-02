package ferramentas

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Nomes e níveis dos achados de ChecarGitHub; os níveis são os mesmos do preflight e do doctor.
const (
	AchadoGhLogin       = "gh-login"
	AchadoGhWorkflow    = "gh-workflow"
	AchadoGitCredencial = "git-credencial"
	AchadoGitPush       = "git-push"

	NivelOK       = "ok"
	NivelAviso    = "aviso"
	NivelBloqueio = "bloqueio"
)

// Ações que só o humano roda: o forge mostra, nunca executa (fix-104-19).
const (
	CorrecaoLogin    = "gh auth login"
	CorrecaoWorkflow = "gh auth refresh -s workflow"
	CorrecaoSetupGit = "gh auth setup-git"
)

// AmbienteNaoInterativo é o ambiente das janelas do forge up: sem prompt do git, SSH em BatchMode
// e sem prompt do gh. Toda checagem roda com ele.
var AmbienteNaoInterativo = []string{
	"GIT_TERMINAL_PROMPT=0",
	"GIT_SSH_COMMAND=ssh -o BatchMode=yes",
	"GH_PROMPT_DISABLED=1",
}

// AchadoGitHub é um resultado da checagem do GitHub. Mensagem nunca traz a conta nem os escopos
// do token (SEG-05).
type AchadoGitHub struct {
	Nome        string // AchadoGhLogin, AchadoGhWorkflow, AchadoGitCredencial ou AchadoGitPush
	Nivel       string // NivelOK, NivelAviso ou NivelBloqueio
	Mensagem    string
	Correcao    string // comando sugerido
	ExigeHumano bool   // true para gh auth login e gh auth refresh -s workflow
}

// Executor roda name com args em dir, com env somado ao ambiente, sem terminal; devolve a saída
// combinada, que nunca é impressa. Injetável nos testes (TST-04).
type Executor func(dir string, env []string, name string, args ...string) (string, error)

// limiteComando corta um gh auth status, git ls-remote ou gh repo view preso na rede.
const limiteComando = 10 * time.Second

// ErrPrazo marca o comando cortado pelo prazo (limiteComando ou o de RodarSemTerminalComPrazo);
// ChecarGitHub o trata como sem rede.
var ErrPrazo = errors.New("o comando passou do prazo")

// RodarSemTerminal é o Executor real: argv explícito, sem shell, stdin vazio e prazo de 10 s.
func RodarSemTerminal(dir string, env []string, name string, args ...string) (string, error) {
	return RodarSemTerminalComPrazo(dir, env, limiteComando, name, args...)
}

// RodarSemTerminalComPrazo é o RodarSemTerminal com o prazo por chamada informado (o forge
// status usa 4 s, feat-119-01b); prazo <= 0 vale limiteComando.
func RodarSemTerminalComPrazo(dir string, env []string, prazo time.Duration, name string, args ...string) (string, error) {
	if prazo <= 0 {
		prazo = limiteComando
	}
	ctx, cancel := context.WithTimeout(context.Background(), prazo)
	defer cancel()
	// #nosec G204 -- name e args são constantes de quem chama (git e gh), nunca entrada da pessoa (SEG-03).
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return string(out), fmt.Errorf("%s %s: %w de %s", name, strings.Join(args, " "), ErrPrazo, prazo)
	}
	return string(out), err
}

// sinaisSemRede são trechos (em minúsculas) das falhas de rede do git, do ssh e do gh.
var sinaisSemRede = []string{
	"could not resolve host",
	"could not resolve hostname",
	"temporary failure in name resolution",
	"name or service not known",
	"nodename nor servname provided",
	"network is unreachable",
	"no route to host",
	"connection timed out",
	"operation timed out",
	"failed to connect to",
	"error connecting to",
	"dial tcp",
	"no such host",
}

// semRede diz se a falha é falta de rede (DNS, rota, prazo) e não de credencial ou permissão.
func semRede(out string, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrPrazo) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	baixo := strings.ToLower(out)
	for _, s := range sinaisSemRede {
		if strings.Contains(baixo, s) {
			return true
		}
	}
	return false
}

// achadoSemRede é o aviso de quem não conseguiu conferir por falta de rede: nunca bloqueia e
// nunca sugere gh auth login.
func achadoSemRede(nome, oQue string) AchadoGitHub {
	return AchadoGitHub{Nome: nome, Nivel: NivelAviso,
		Mensagem: "sem rede: " + oQue + " não foi conferido; as janelas vão precisar de rede para o push e o PR",
		Correcao: "confira a conexão e rode forge doctor de novo"}
}

// AmbienteGitHub é o que ChecarGitHub precisa; tudo injetável.
type AmbienteGitHub struct {
	Dir string
	// Rodar executa git e gh; nil usa RodarSemTerminal.
	Rodar Executor
	// LookPath confere o gh no PATH; nil usa exec.LookPath.
	LookPath func(string) (string, error)
	// Getenv lê SSH_AUTH_SOCK para explicar a falha do SSH; nil usa os.Getenv.
	Getenv func(string) string
	// Interativo: há terminal. Sim (--yes) e DryRun (--dry-run) desligam a oferta (ADR-0026 D-4).
	Interativo bool
	Sim        bool
	DryRun     bool
	// Confirmar pergunta sim ou não; RodarNoTerminal roda a correção oferecida. Só são chamados
	// com Interativo, sem Sim e sem DryRun.
	Confirmar       func(pergunta string) (bool, error)
	RodarNoTerminal func(argv []string) error
	// SpecsPendentes traz o conteúdo das specs dos jobs pendentes do builder.
	SpecsPendentes []string
}

func (a AmbienteGitHub) rodar(name string, args ...string) (string, error) {
	run := a.Rodar
	if run == nil {
		run = RodarSemTerminal
	}
	return run(a.Dir, AmbienteNaoInterativo, name, args...)
}

// ChecarGitHub confere, do jeito que as janelas do forge up rodam (sem TTY, sem prompt do git, SSH
// em BatchMode), o login do gh, o escopo workflow, o helper de credencial e o acesso de push.
// Nunca roda gh auth login nem gh auth refresh; só oferece gh auth setup-git, com confirmação.
func ChecarGitHub(a AmbienteGitHub) []AchadoGitHub {
	look := a.LookPath
	if look == nil {
		look = exec.LookPath
	}
	if _, err := look(GH.Nome); err != nil {
		return []AchadoGitHub{{Nome: AchadoGhLogin, Nivel: NivelBloqueio,
			Mensagem: "o gh não está no PATH; os PRs do pipeline saem por ele",
			Correcao: "forge doctor (oferece instalar o gh)"}}
	}

	var status string
	var errStatus error
	logado := Autenticado(func(name string, args ...string) (string, error) {
		out, err := a.rodar(name, args...)
		status, errStatus = out, err
		return out, err
	})
	offline := !logado && semRede(status, errStatus)
	var achados []AchadoGitHub
	if offline {
		achados = append(achados, achadoSemRede(AchadoGhLogin, "o login do gh"))
	} else if !logado {
		achados = append(achados, AchadoGitHub{Nome: AchadoGhLogin, Nivel: NivelBloqueio,
			Mensagem: "o gh está sem login; as janelas não abrem PR nem fazem push por HTTPS",
			Correcao: CorrecaoLogin, ExigeHumano: true})
	} else {
		achados = append(achados, AchadoGitHub{Nome: AchadoGhLogin, Nivel: NivelOK, Mensagem: "gh autenticado"})
		achados = append(achados, a.checarWorkflow(status))
	}

	remoto, errRemoto := a.rodar("git", "remote", "get-url", "origin")
	remoto = strings.TrimSpace(remoto)
	if errRemoto != nil || remoto == "" {
		return append(achados, AchadoGitHub{Nome: AchadoGitPush, Nivel: NivelAviso,
			Mensagem: "o repositório não tem o remoto origin; o push das janelas não foi conferido",
			Correcao: "git remote add origin <url>"})
	}
	if (logado || offline) && strings.HasPrefix(remoto, "https://github.com/") {
		achados = append(achados, a.checarCredencial())
	}
	return append(achados, a.checarPush(remoto, logado)...)
}

// checarWorkflow lê o escopo workflow da saída do gh auth status, que nunca é impressa (SEG-05).
func (a AmbienteGitHub) checarWorkflow(status string) AchadoGitHub {
	escopos, listados := escoposDaContaAtiva(status)
	if !listados {
		return AchadoGitHub{Nome: AchadoGhWorkflow, Nivel: NivelOK,
			Mensagem: "o gh não lista os escopos deste token; o escopo workflow não foi conferido"}
	}
	if escopos["workflow"] {
		return AchadoGitHub{Nome: AchadoGhWorkflow, Nivel: NivelOK, Mensagem: "o token do gh tem o escopo workflow"}
	}
	for _, spec := range a.SpecsPendentes {
		if strings.Contains(spec, ".github/workflows/") {
			return AchadoGitHub{Nome: AchadoGhWorkflow, Nivel: NivelBloqueio,
				Mensagem: "um job pendente do builder mexe em .github/workflows/ e o token do gh não tem o escopo workflow; o push vai ser recusado",
				Correcao: CorrecaoWorkflow, ExigeHumano: true}
		}
	}
	if info, err := os.Stat(filepath.Join(a.Dir, ".github", "workflows")); err == nil && info.IsDir() {
		return AchadoGitHub{Nome: AchadoGhWorkflow, Nivel: NivelAviso,
			Mensagem: "o projeto tem .github/workflows/ e o token do gh não tem o escopo workflow; push que mexer neles vai ser recusado",
			Correcao: CorrecaoWorkflow, ExigeHumano: true}
	}
	return AchadoGitHub{Nome: AchadoGhWorkflow, Nivel: NivelOK,
		Mensagem: "o projeto não tem .github/workflows/; o escopo workflow não é necessário"}
}

// escoposDaContaAtiva devolve os escopos da conta ativa do github.com na saída do gh auth status e
// se a saída os lista. Só o conjunto é usado; nada daqui chega a uma mensagem (SEG-05).
func escoposDaContaAtiva(status string) (map[string]bool, bool) {
	var blocos [][]string
	for _, linha := range strings.Split(status, "\n") {
		if strings.Contains(linha, "Logged in to") {
			blocos = append(blocos, nil)
		}
		if len(blocos) > 0 {
			blocos[len(blocos)-1] = append(blocos[len(blocos)-1], linha)
		}
	}
	if len(blocos) == 0 {
		blocos = [][]string{strings.Split(status, "\n")}
	}
	escolhido := blocos[0]
	for _, b := range blocos {
		if strings.Contains(strings.Join(b, "\n"), "Active account: true") {
			escolhido = b
			break
		}
	}
	for _, linha := range escolhido {
		_, lista, ok := strings.Cut(linha, "Token scopes:")
		if !ok {
			continue
		}
		escopos := map[string]bool{}
		for _, e := range strings.Split(lista, ",") {
			if e = strings.Trim(strings.TrimSpace(e), `'"`); e != "" {
				escopos[e] = true
			}
		}
		return escopos, true
	}
	return nil, false
}

// temHelperGh diz se o git usa o gh como credencial do github.com por HTTPS. O --get-urlmatch
// resolve a seção do host e o credential.helper global, como o git faz no push.
func (a AmbienteGitHub) temHelperGh() bool {
	out, err := a.rodar("git", "config", "--get-urlmatch", "credential.helper", "https://github.com")
	return err == nil && strings.Contains(out, "gh auth git-credential")
}

// checarCredencial confere o helper e só oferece gh auth setup-git com terminal, sem --yes e sem
// --dry-run (ADR-0026 D-4, ARQ-05); nos outros casos, só avisa.
func (a AmbienteGitHub) checarCredencial() AchadoGitHub {
	if a.temHelperGh() {
		return AchadoGitHub{Nome: AchadoGitCredencial, Nivel: NivelOK, Mensagem: "o git usa o gh como credencial do github.com"}
	}
	falta := AchadoGitHub{Nome: AchadoGitCredencial, Nivel: NivelAviso,
		Mensagem: "o git não usa o gh como credencial do github.com; o push por HTTPS das janelas não tem como pedir senha",
		Correcao: CorrecaoSetupGit}
	oferta := OfertaEnv{Interativo: a.Interativo && !a.Sim, DryRun: a.DryRun, Confirmar: a.Confirmar, Rodar: a.RodarNoTerminal}
	if !oferta.podePerguntar() {
		return falta
	}
	sim, err := oferta.Confirmar(fmt.Sprintf("Configurar o git para usar o gh como credencial agora com `%s`?", CorrecaoSetupGit))
	if err != nil || !sim {
		return falta
	}
	if err := oferta.Rodar(strings.Fields(CorrecaoSetupGit)); err != nil {
		falta.Mensagem = fmt.Sprintf("git-credencial: o %s falhou (%v); rode-o à mão", CorrecaoSetupGit, err)
		return falta
	}
	if !a.temHelperGh() {
		falta.Mensagem = "git-credencial: o helper do gh ainda não aparece no git config depois do " + CorrecaoSetupGit
		return falta
	}
	return AchadoGitHub{Nome: AchadoGitCredencial, Nivel: NivelOK, Mensagem: "o git passou a usar o gh como credencial do github.com"}
}

// permissoesDePush são os valores de viewerPermission que deixam fazer push.
var permissoesDePush = map[string]bool{"WRITE": true, "MAINTAIN": true, "ADMIN": true}

// checarPush roda git ls-remote sem prompt e, com login, confere a viewerPermission. A saída do git
// não é ecoada (pode trazer a URL com credencial); só o motivo classificado.
func (a AmbienteGitHub) checarPush(remoto string, logado bool) []AchadoGitHub {
	if out, err := a.rodar("git", "ls-remote", "origin", "HEAD"); err != nil {
		if semRede(out, err) {
			return []AchadoGitHub{achadoSemRede(AchadoGitPush, "o acesso de push ao origin")}
		}
		return []AchadoGitHub{a.motivoLsRemote(remoto, out)}
	}
	if !logado {
		return []AchadoGitHub{{Nome: AchadoGitPush, Nivel: NivelOK, Mensagem: "o git alcança o origin sem prompt (permissão de push não conferida sem o gh)"}}
	}
	out, err := a.rodar("gh", "repo", "view", "--json", "viewerPermission", "--jq", ".viewerPermission")
	if semRede(out, err) {
		return []AchadoGitHub{achadoSemRede(AchadoGitPush, "a permissão de push no repositório")}
	}
	if err != nil {
		return []AchadoGitHub{{Nome: AchadoGitPush, Nivel: NivelAviso,
			Mensagem: "git-push: o gh repo view falhou; a permissão de push não foi conferida",
			Correcao: "gh repo view"}}
	}
	perm := strings.ToUpper(strings.TrimSpace(out))
	if !permissoesDePush[perm] {
		if perm == "" {
			perm = "nenhuma"
		}
		return []AchadoGitHub{{Nome: AchadoGitPush, Nivel: NivelBloqueio,
			Mensagem: fmt.Sprintf("sem permissão de push no repositório (permissão: %s); as janelas não conseguem subir a branch", perm),
			Correcao: "peça acesso de escrita ao dono do repositório ou use um fork"}}
	}
	return []AchadoGitHub{{Nome: AchadoGitPush, Nivel: NivelOK, Mensagem: "push liberado: o git alcança o origin sem prompt e a permissão é " + perm}}
}

// semMotivo descreve uma falha do ls-remote sem padrão conhecido.
const semMotivo = "o git não alcançou o origin"

// motivoLsRemote classifica a falha do git ls-remote num bloqueio com o motivo e a correção.
func (a AmbienteGitHub) motivoLsRemote(remoto, out string) AchadoGitHub {
	getenv := a.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	bloqueio := func(msg, correcao string) AchadoGitHub {
		return AchadoGitHub{Nome: AchadoGitPush, Nivel: NivelBloqueio, Mensagem: "git-push: " + msg, Correcao: correcao}
	}
	ssh := !strings.HasPrefix(remoto, "https://") && !strings.HasPrefix(remoto, "http://")
	baixo := strings.ToLower(out)
	switch {
	case ssh && strings.Contains(baixo, "host key verification failed"):
		return bloqueio("o host do origin não está no known_hosts e o SSH em BatchMode não pergunta", "ssh -T git@github.com (aceite a chave do host uma vez)")
	case ssh && getenv("SSH_AUTH_SOCK") == "":
		return bloqueio("remoto SSH sem SSH_AUTH_SOCK no ambiente (comum no tmux); a chave não chega às janelas", "inicie o ssh-agent e rode ssh-add, ou use um remoto HTTPS com gh auth setup-git")
	case ssh && strings.Contains(baixo, "permission denied"):
		return bloqueio("a chave SSH foi recusada ou não está carregada no agente", "ssh-add (e confira a chave na conta do GitHub)")
	case ssh:
		return bloqueio(semMotivo+" por SSH sem prompt", "ssh -T git@github.com")
	case strings.Contains(baixo, "terminal prompts disabled") || strings.Contains(baixo, "could not read username"):
		return bloqueio("o push por HTTPS precisaria de senha e as janelas não têm terminal", CorrecaoSetupGit)
	case strings.Contains(baixo, "403") || strings.Contains(baixo, "permission"):
		return bloqueio("o GitHub recusou o acesso por HTTPS (sem permissão)", "peça acesso de escrita ao dono do repositório ou use um fork")
	default:
		return bloqueio(semMotivo+" por HTTPS sem prompt", "git ls-remote origin HEAD")
	}
}
