package pipeline

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/ferramentas"
	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Nível de um item da checagem prévia.
const (
	LevelOK    = "ok"
	LevelWarn  = "aviso"
	LevelBlock = "bloqueio"
)

// Item é o resultado de uma verificação, no formato do doctor: ok, aviso ou bloqueio.
type Item struct {
	Session string // papel (discovery, builder, reviewer) ou vazio para o projeto
	Agent   string
	Level   string
	Message string
	Action  string // o que fazer, quando houver
}

// PreflightEnv é o ambiente da checagem; injetável nos testes. Nada aqui executa a CLI do agente.
type PreflightEnv struct {
	LookPath func(string) (string, error)
	Exists   func(string) bool
	// GitHub devolve os itens da checagem do gh e do git com VCS github; nil não confere.
	GitHub func(dir string) []Item
	// Git roda `git` em dir (argv explícito, sem shell) para conferir a branch principal e o remoto
	// (RN-12); nil não confere.
	Git PreflightGit
	// Progresso recebe a linha MsgConferindoGitHub antes da checagem do GitHub, que vai à rede.
	Progresso io.Writer
}

// MsgConferindoGitHub avisa, no preflight e no doctor, que a checagem do GitHub está rodando.
const MsgConferindoGitHub = "  conferindo gh e acesso de push…"

// DefaultPreflightEnv usa o PATH, o sistema de arquivos e a checagem do GitHub reais.
func DefaultPreflightEnv() PreflightEnv {
	return PreflightEnv{
		LookPath:  exec.LookPath,
		Exists:    func(p string) bool { _, err := os.Stat(p); return err == nil },
		GitHub:    func(dir string) []Item { return ItensGitHub(ferramentas.ChecarGitHub(AmbienteGitHub(dir))) },
		Git:       PreflightGitReal,
		Progresso: os.Stdout,
	}
}

// AmbienteGitHub é o ambiente padrão da checagem do GitHub: executor real, sem terminal (só avisa,
// nunca corrige) e as specs dos jobs do builder ainda não concluídos. O doctor parte dele.
func AmbienteGitHub(dir string) ferramentas.AmbienteGitHub {
	return ferramentas.AmbienteGitHub{Dir: dir, SpecsPendentes: SpecsPendentesDoBuilder(dir)}
}

// SpecsPendentesDoBuilder lê as specs dos jobs do builder em pending e processing (um job em
// processing de um worker que caiu volta para pending). Spec fora do projeto ou ilegível é ignorada.
func SpecsPendentesDoBuilder(dir string) []string {
	var specs []string
	for _, state := range []string{layout.StatePending, layout.StateProcessing} {
		entries, err := bus.List(dir, layout.RoleBuilder, state)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.Job.SpecPath == "" {
				continue
			}
			p, err := gate.ConfineToDir(dir, e.Job.SpecPath)
			if err != nil {
				continue
			}
			if data, err := os.ReadFile(p); err == nil {
				specs = append(specs, string(data))
			}
		}
	}
	return specs
}

// PreflightGit roda `git args...` em dir e devolve a saída; injetável nos testes (TST-04).
type PreflightGit func(dir string, args ...string) (string, error)

// PreflightGitReal roda o git de verdade, sem terminal e sem shell.
func PreflightGitReal(dir string, args ...string) (string, error) {
	return ferramentas.RodarSemTerminal(dir, ferramentas.AmbienteNaoInterativo, "git", args...)
}

// ChecarPrincipalERemoto confere, antes de qualquer sessão, a branch principal configurada e o
// remoto (RN-12): sem a branch, para e pergunta ao dono; sem remoto com VCS github, para; com VCS
// nenhum segue local (integração e merge final locais). Só lê; nunca chama gh nem az.
func ChecarPrincipalERemoto(dir, base string, git PreflightGit) []Item {
	var items []Item
	existe := func(ref string) bool {
		_, err := git(dir, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
		return err == nil
	}
	switch {
	case !config.ValidBaseBranch(base):
		items = append(items, Item{Level: LevelBlock, Message: "a branch principal configurada é inválida",
			Action: "pergunte ao dono qual é a branch principal e corrija base_branch em .forge/config/forge.json"})
	case !existe("refs/heads/"+base) && !existe("refs/remotes/origin/"+base):
		items = append(items, Item{Level: LevelBlock, Message: fmt.Sprintf("a branch principal %q não existe neste repositório", base),
			Action: "pergunte ao dono qual é a branch principal (base_branch em .forge/config/forge.json) ou crie a branch"})
	default:
		items = append(items, Item{Level: LevelOK, Message: fmt.Sprintf("branch principal %q encontrada", base)})
	}
	nome, err := vcs.LeVCS(dir)
	if err != nil {
		return append(items, Item{Level: LevelBlock, Message: "não consegui ler o VCS da Constituição: " + firstLine(err.Error())})
	}
	_, errRemoto := git(dir, "remote", "get-url", "origin")
	switch {
	case nome == "nenhum":
		items = append(items, Item{Level: LevelOK, Message: "VCS nenhum: segue local, sem remoto (integração e merge final locais)"})
	case errRemoto != nil:
		items = append(items, Item{Level: LevelBlock, Message: fmt.Sprintf("sem remoto origin com o VCS %s", nome),
			Action: "adicione o remoto (git remote add origin <url>) ou, se o projeto é só local, mude o VCS da Constituição para nenhum"})
	default:
		items = append(items, Item{Level: LevelOK, Message: "remoto origin configurado"})
	}
	return items
}

// ItensGitHub converte os achados do GitHub em itens do preflight; o doctor usa a mesma conversão
// para os dois mostrarem o mesmo resultado (DUP-01).
func ItensGitHub(achados []ferramentas.AchadoGitHub) []Item {
	items := make([]Item, 0, len(achados))
	for _, a := range achados {
		action := a.Correcao
		if a.ExigeHumano && action != "" {
			action = "rode você mesmo (o forge não roda): " + action
		}
		items = append(items, Item{Session: "github", Level: a.Nivel, Message: a.Mensagem, Action: action})
	}
	return items
}

// agentFiles são os arquivos de instrução que cada CLI lê (documentação oficial) e o agente do
// scaffold que os gera (`forge-sdd update --agent <x>`).
var agentFiles = map[string]struct {
	Files     []string // qualquer um basta
	UpdateAs  string
	InstallIt string
}{
	config.CLIClaude:  {[]string{"CLAUDE.md"}, "claude", "npm install -g @anthropic-ai/claude-code"},
	config.CLIGemini:  {[]string{"GEMINI.md"}, "gemini", "npm install -g @google/antigravity-cli"},
	config.CLICopilot: {[]string{".github/copilot-instructions.md", "AGENTS.md"}, "copilot", "npm install -g @github/copilot (exige Node.js 22+)"},
	config.CLICodex:   {[]string{"AGENTS.md"}, "openai", "npm install -g @openai/codex"},
	config.CLIAgy:     {[]string{"GEMINI.md", "AGENTS.md"}, "gemini", ""},
}

// AvisosPerfilDelegado lista os papéis delegados (Builder e Reviewer) cujo perfil gravado não traz
// config.DelegatedArgs da CLI: o perfil editado pela pessoa não é migrado, e o papel carregaria as
// instruções do projeto em cada task (131 D9). O preflight do menu e o forge up usam esta função.
func AvisosPerfilDelegado(cfg config.ForgeConfig) []Item {
	var items []Item
	for _, role := range config.SessionRoles() {
		cli := cfg.CLIFor(role)
		if role == config.SessionRoleDiscovery || cfg.ProfileHasDelegatedArgs(cli) {
			continue
		}
		flags := strings.Join(config.DelegatedArgs(cli), " ")
		items = append(items, Item{Session: role, Agent: cli, Level: LevelWarn,
			Message: fmt.Sprintf("o perfil de %s em forge.json foi editado e não tem %s: o papel %s carrega as instruções do projeto em cada task", cli, flags, role),
			Action:  "adicione " + flags + " em cli_profiles." + cli + ".args"})
	}
	return items
}

// Preflight confere, antes de abrir as sessões, se cada agente escolhido tem a CLI no PATH, os
// arquivos de instrução no projeto e, para o claude, as definições de agente que o worker usa.
// CLI ausente e configuração inválida bloqueiam; arquivo ausente avisa e indica o comando.
func Preflight(dir string, cfg config.ForgeConfig, env PreflightEnv) []Item {
	if env.LookPath == nil || env.Exists == nil {
		d := DefaultPreflightEnv()
		if env.LookPath == nil {
			env.LookPath = d.LookPath
		}
		if env.Exists == nil {
			env.Exists = d.Exists
		}
	}
	var items []Item
	if err := cfg.Validate(); err != nil {
		return []Item{{Level: LevelBlock, Message: "forge.json inválido: " + firstLine(err.Error()), Action: "corrija .forge/config/forge.json ou rode forge-sdd pipeline init"}}
	}
	seen := map[string]bool{}
	for _, role := range config.SessionRoles() {
		cli := cfg.CLIFor(role)
		profile, _ := cfg.Profile(cli)

		if _, err := env.LookPath(profile.Command); err != nil {
			item := Item{Session: role, Agent: cli, Level: LevelBlock, Message: fmt.Sprintf("a CLI %q não está no PATH", profile.Command)}
			if hint := agentFiles[cli].InstallIt; hint != "" {
				item.Action = "instale (confirme na documentação da CLI): " + hint
			} else {
				item.Action = "instale a CLI ou escolha outro agente"
			}
			items = append(items, item)
		} else {
			items = append(items, Item{Session: role, Agent: cli, Level: LevelOK, Message: "CLI " + profile.Command + " encontrada"})
		}

		if missing := cfg.MissingModelMarkers(role); len(missing) > 0 {
			items = append(items, Item{Session: role, Agent: cli, Level: LevelWarn,
				Message: fmt.Sprintf("o perfil de %s não tem %s: o modelo e o esforço escolhidos para a sessão não serão aplicados", cli, strings.Join(missing, " nem ")),
				Action:  "forge → Settings → Modelo e esforço (oferece incluir o marcador) ou adicione-o em cli_profiles." + cli + ".args"})
		}

		if seen[cli] {
			continue
		}
		seen[cli] = true
		info := agentFiles[cli]
		found := false
		for _, f := range info.Files {
			if env.Exists(filepath.Join(dir, filepath.FromSlash(f))) {
				found = true
				break
			}
		}
		if !found {
			items = append(items, Item{
				Session: role, Agent: cli, Level: LevelWarn,
				Message: fmt.Sprintf("falta o arquivo de instruções que o %s lê (%s)", cli, strings.Join(info.Files, " ou ")),
				Action:  "forge-sdd update --agent " + info.UpdateAs,
			})
		}
		if cli == config.CLIClaude {
			for _, ag := range claudeAgentsFor(cfg) {
				if !env.Exists(filepath.Join(dir, ".claude", "agents", ag+".md")) {
					items = append(items, Item{Session: role, Agent: cli, Level: LevelBlock,
						Message: fmt.Sprintf("falta .claude/agents/%s.md, que a sessão usa com --agent", ag),
						Action:  "forge-sdd update --agent claude"})
				}
			}
		}
	}

	items = append(items, AvisosPerfilDelegado(cfg)...)

	if env.Git != nil {
		items = append(items, ChecarPrincipalERemoto(dir, cfg.BaseBranch, env.Git)...)
	}

	if env.GitHub != nil && vcs.EhGitHub(dir) {
		if env.Progresso != nil {
			fmt.Fprintln(env.Progresso, MsgConferindoGitHub)
		}
		items = append(items, env.GitHub(dir)...)
	}

	if _, err := os.Stat(filepath.Join(dir, "sdd", "memory", "constitution.md")); err == nil {
		if b, err := gate.BuildBrief(dir, 0); err == nil && b.State == gate.BriefRascunho {
			msg := "Constituição em rascunho"
			if len(b.Missing) > 0 {
				msg += ": " + strings.Join(b.Missing, ", ")
			}
			items = append(items, Item{
				Level:   LevelWarn,
				Message: msg,
				Action:  "/constitution",
			})
		}
	}
	return items
}

// claudeAgentsFor lista as definições de agente do claude usadas pelas sessões que o escolheram.
func claudeAgentsFor(cfg config.ForgeConfig) []string {
	var out []string
	for _, pair := range []struct{ role, agent string }{
		{config.SessionRoleDiscovery, "lider"}, {config.SessionRoleBuilder, layout.RoleBuilder}, {config.SessionRoleReviewer, layout.RoleReviewer},
	} {
		if cfg.CLIFor(pair.role) == config.CLIClaude {
			out = append(out, pair.agent)
		}
	}
	return out
}

// PreflightBlocked diz se algum item impede abrir as sessões.
func PreflightBlocked(items []Item) bool {
	for _, it := range items {
		if it.Level == LevelBlock {
			return true
		}
	}
	return false
}

// FormatPreflight mostra cada item como uma frase, com o nome exibido da sessão (130-03): mesma
// lista de itens e mesmo nível; o terminal, o menu e o doctor usam esta saída.
func FormatPreflight(items []Item) string {
	var b strings.Builder
	for _, it := range items {
		mark := map[string]string{LevelOK: "✓", LevelWarn: "!", LevelBlock: "✗"}[it.Level]
		who := RotuloDoPapel(it.Session)
		if it.Agent != "" {
			who += " (" + it.Agent + ")"
		}
		if who != "" {
			who += ": "
		}
		fmt.Fprintf(&b, "  %s %s%s\n", mark, who, frase(it.Message))
		if it.Action != "" {
			fmt.Fprintf(&b, "      → O que fazer: %s\n", it.Action)
		}
	}
	return b.String()
}

// comandosEmMinusculas são nomes de programa que abrem mensagens e ficam como são escritos.
var comandosEmMinusculas = map[string]bool{"gh": true, "git": true, "tmux": true, "npm": true, "node": true}

// frase começa a mensagem com maiúscula e a fecha com ponto. A primeira palavra só sobe para
// maiúscula se for uma palavra comum (sem ponto, hífen ou barra, e não um nome de programa).
func frase(msg string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return msg
	}
	palavra, _, _ := strings.Cut(msg, " ")
	if !comandosEmMinusculas[palavra] && !strings.ContainsAny(palavra, "./-_") {
		r, n := utf8.DecodeRuneInString(msg)
		msg = string(unicode.ToUpper(r)) + msg[n:]
	}
	if !strings.HasSuffix(msg, ".") && !strings.HasSuffix(msg, "?") && !strings.HasSuffix(msg, "!") {
		msg += "."
	}
	return msg
}
