// Package ferramentas confere os binários do sistema de que o forge depende (gh, tmux), planeja o
// comando que os instala pelo gerenciador de pacotes e oferece a instalação com confirmação.
package ferramentas

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// InstallEnv é o ambiente do instalador; tudo injetável para os testes nunca instalarem pacote de
// verdade nem pedirem senha (TST-04).
type InstallEnv struct {
	GOOS     string
	LookPath func(string) (string, error)
	// Geteuid devolve o usuário efetivo; nil conta como "não é root" (com sudo), para o resultado
	// não depender de quem roda o teste.
	Geteuid func() int
}

// DefaultInstallEnv usa o sistema, o PATH e o usuário reais.
func DefaultInstallEnv() InstallEnv {
	return InstallEnv{GOOS: runtime.GOOS, LookPath: exec.LookPath, Geteuid: os.Geteuid}
}

// Tem diz se o programa está no PATH.
func (e InstallEnv) Tem(name string) bool {
	if e.LookPath == nil {
		return false
	}
	_, err := e.LookPath(name)
	return err == nil
}

func (e InstallEnv) isRoot() bool { return e.Geteuid != nil && e.Geteuid() == 0 }

// Ferramenta é um binário do sistema e como cada gerenciador de pacotes o instala.
type Ferramenta struct {
	Nome string
	// Pacotes traz, por gerenciador, os argumentos depois do nome dele; gerenciador ausente aqui
	// não instala a ferramenta.
	Pacotes map[string][]string
	// MotivoSemPlano explica por que não há instalação no Windows nativo (sem winget em Pacotes).
	MotivoSemPlano string
}

// GH é o GitHub CLI (https://github.com/cli/cli#installation): no Arch e no Alpine o pacote se
// chama github-cli.
var GH = Ferramenta{
	Nome: "gh",
	Pacotes: map[string][]string{
		"brew":    {"install", "gh"},
		"apt-get": {"install", "-y", "gh"},
		"dnf":     {"install", "-y", "gh"},
		"pacman":  {"-S", "--noconfirm", "github-cli"},
		"apk":     {"add", "github-cli"},
		"zypper":  {"--non-interactive", "install", "gh"},
		"winget":  {"install", "--id", "GitHub.cli", "-e"},
	},
}

// Tmux é o multiplexador de terminal; o forge só mostra o comando, nunca o roda (ADR-0026 D-4).
var Tmux = Ferramenta{
	Nome: "tmux",
	Pacotes: map[string][]string{
		"brew":    {"install", "tmux"},
		"apt-get": {"install", "-y", "tmux"},
		"dnf":     {"install", "-y", "tmux"},
		"pacman":  {"-S", "--noconfirm", "tmux"},
		"apk":     {"add", "tmux"},
		"zypper":  {"--non-interactive", "install", "tmux"},
	},
	MotivoSemPlano: "o tmux não existe no Windows nativo (use o WSL ou --terminal native)",
}

// gerenciador é uma linha da tabela, na ordem em que os gerenciadores são tentados.
type gerenciador struct {
	nome      string
	label     string // sistema ou distribuição, para a mensagem
	needsRoot bool   // pede sudo quando a pessoa não é root
}

var gerenciadoresUnix = []gerenciador{
	{"brew", "Homebrew", false}, // o brew recusa rodar como root
	{"apt-get", "Debian/Ubuntu", true},
	{"dnf", "Fedora/RHEL", true},
	{"pacman", "Arch", true},
	{"apk", "Alpine", true},
	{"zypper", "openSUSE", true},
}

// InstallPlan escolhe o comando que instala f pelo SO e pelos programas no PATH, na ordem da tabela.
// Com ok=true, desc nomeia o sistema ("macOS", "Debian/Ubuntu"...) e argv é o comando, sem shell
// (SEG-03), com sudo na frente quando a pessoa não é root e o gerenciador pede. Com ok=false (Windows
// sem plano, sem gerenciador conhecido ou sem sudo), desc explica o motivo.
func InstallPlan(env InstallEnv, f Ferramenta) (argv []string, desc string, ok bool) {
	if env.GOOS == "windows" {
		args, temPacote := f.Pacotes["winget"]
		if !temPacote {
			return nil, f.MotivoSemPlano, false
		}
		if !env.Tem("winget") {
			return nil, "o winget não está no PATH", false
		}
		return append([]string{"winget"}, args...), "Windows", true
	}
	for _, g := range gerenciadoresUnix {
		args, temPacote := f.Pacotes[g.nome]
		if !temPacote || (env.GOOS == "darwin" && g.nome != "brew") || !env.Tem(g.nome) {
			continue
		}
		cmd := append([]string{g.nome}, args...)
		if g.needsRoot && !env.isRoot() {
			if !env.Tem("sudo") {
				return nil, fmt.Sprintf("instalar com %s exige root, e o sudo não está no PATH", g.nome), false
			}
			cmd = append([]string{"sudo"}, cmd...)
		}
		label := g.label
		if env.GOOS == "darwin" {
			label = "macOS"
		}
		return cmd, label, true
	}
	return nil, "não achei um gerenciador de pacotes conhecido (brew, apt-get, dnf, pacman, apk ou zypper)", false
}

// InstallCommandLine mostra o argv como a pessoa o digitaria (os argumentos da tabela são simples).
func InstallCommandLine(argv []string) string { return strings.Join(argv, " ") }
