package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/survey"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// menuOption é uma linha do menu.
type menuOption = survey.Option

// errBack é o Esc do menu: sobe um nível (no menu principal, sai).
var errBack = survey.ErrBack

// prompter isola a interação para os testes simularem a entrada.
type prompter interface {
	Select(title string, opts []menuOption, def string) (string, error)
	// SelectGesture é o Select que também informa →/← (survey.GestureRight/GestureLeft).
	SelectGesture(title string, opts []menuOption, def string) (string, string, error)
	Confirm(title string, def bool) (bool, error)
	Pause(msg string) error
}

type huhPrompter struct{}

func (huhPrompter) Select(title string, opts []menuOption, def string) (string, error) {
	return survey.SelectOne(title, opts, def)
}
func (huhPrompter) SelectGesture(title string, opts []menuOption, def string) (string, string, error) {
	return survey.SelectGesture(title, opts, def)
}
func (huhPrompter) Confirm(title string, def bool) (bool, error) {
	return survey.ConfirmYesNo(title, def)
}
func (huhPrompter) Pause(msg string) error { return survey.Pause(msg) }

// isInteractive diz se há terminal para o menu; variável para os testes.
var isInteractive = func() bool {
	return isatty.IsTerminal(os.Stdin.Fd()) && isatty.IsTerminal(os.Stdout.Fd())
}

// menuEnv é tudo de que o menu precisa; injetável nos testes.
type menuEnv struct {
	dir string
	out io.Writer
	p   prompter
	// run executa o RunE do subcomando (o mesmo código da linha de comando, sem subprocesso).
	run          func(args ...string) error
	preflightEnv pipeline.PreflightEnv
	// goos é o sistema operacional visto pelo menu; vazio vale runtime.GOOS (testes simulam o Windows).
	goos string
}

// os devolve o sistema operacional do menu: e.goos ou, vazio, runtime.GOOS.
func (e *menuEnv) os() string {
	if e.goos == "" {
		return runtime.GOOS
	}
	return e.goos
}

// runSubcommand executa o RunE de um subcomando com as flags dele zeradas, sem reexecutar o binário.
// O reset é Value.Set(DefValue) nas flags escalares e Replace(nil) nas de lista (pflag.SliceValue,
// como --remover do gc); o teste TestRunSubcommand_NenhumFlagDeLista impede um tipo sem reset.
func runSubcommand(args ...string) error {
	sub, rest, err := rootCmd.Find(args)
	if err != nil || sub == rootCmd {
		return fmt.Errorf("comando %q não encontrado", strings.Join(args, " "))
	}
	sub.Flags().VisitAll(func(f *pflag.Flag) {
		if lista, ok := f.Value.(pflag.SliceValue); ok {
			_ = lista.Replace(nil)
		} else {
			_ = f.Value.Set(f.DefValue)
		}
		f.Changed = false
	})
	if err := sub.ParseFlags(rest); err != nil {
		return err
	}
	if sub.RunE != nil {
		return sub.RunE(sub, sub.Flags().Args())
	}
	if sub.Run != nil {
		sub.Run(sub, sub.Flags().Args())
		return nil
	}
	return sub.Help()
}

// O RunE do rootCmd é ligado aqui (e não no literal) para evitar o ciclo de inicialização
// rootCmd → runRootMenu → runSubcommand → rootCmd.
func init() {
	rootCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return runRootMenu(cmd)
		}
		return cmd.Help()
	}
}

// runRootMenu é a porta de entrada de `forge` sem argumentos.
func runRootMenu(cmd *cobra.Command) error {
	if !isInteractive() {
		fmt.Fprintln(cmd.OutOrStdout(), shortHelp())
		return nil
	}
	dir, err := filepath.Abs(".")
	if err != nil {
		return err
	}
	return runMenu(&menuEnv{
		dir: dir, out: cmd.OutOrStdout(), p: huhPrompter{}, run: runSubcommand,
		preflightEnv: pipeline.DefaultPreflightEnv(), goos: runtime.GOOS,
	})
}

func shortHelp() string {
	return `Forge SDD ` + version + `
Sem terminal interativo o menu não abre. Comandos mais usados:
  forge init | update          instala ou atualiza a estrutura
  forge pipeline init          ativa o pipeline multi-sessão
  forge up [--discovery X --builder Y --reviewer Z]   abre as 3 sessões
  forge status | gate | doctor
  forge --help                 todos os comandos`
}

const (
	valUp       = "up"
	valLive     = "live"
	valStatus   = "status"
	valQueue    = "queue"
	valDiag     = "diag"
	valConfig   = "config"
	valSettings = "settings"
	valHelp     = "help"
	valInstall  = "install"
	valExit     = "exit"
	valBack     = "back"
)

// runMenu mostra o menu principal até a pessoa sair. O menu roda uma ação por vez e não é painel ao vivo.
func runMenu(env *menuEnv) error {
	installed := config.DetectProject(env.dir)
	for {
		proj := filepath.Base(env.dir)
		state := "não instalado"
		if installed {
			state = "pronta"
			if _, err := os.Stat(filepath.Join(env.dir, "sdd", "memory", "constitution.md")); err == nil {
				if b, err := gate.BuildBrief(env.dir, 0); err == nil {
					state = b.State
				}
			}
		}
		br, err := layout.CurrentBranch(env.dir)
		if err != nil || br == "" {
			br = "—"
		}
		header := fmt.Sprintf("Forge SDD %s — %s (%s · branch: %s)", version, proj, state, br)

		var opts []menuOption
		def := valUp
		if !installed {
			opts = append(opts, menuOption{Label: "Instalar o Forge neste projeto", Value: valInstall})
			def = valInstall
		} else if state == gate.BriefRascunho {
			opts = append(opts, menuOption{Label: "Alinhar o projeto (passo 1: /constitution no seu agente de IA)", Value: "constitution"})
			def = "constitution"
		}

		opts = append(opts,
			menuOption{Label: "Iniciar esteira (up)", Value: valUp},
			menuOption{Label: "Painel vivo da esteira (status --live)", Value: valLive},
			menuOption{Label: "Status das iniciativas e esteira", Value: valStatus},
			menuOption{Label: "Fila de tasks e inbox de notificações", Value: valQueue},
			menuOption{Label: "Diagnóstico de saúde e regras (Doctor & Gate)", Value: valDiag},
			menuOption{Label: "Configurações (agentes, terminal, modo ao vivo/headless)", Value: valConfig},
			menuOption{Label: "Settings (chaves ativado/desativado)", Value: valSettings},
			menuOption{Label: "Ajuda e comandos do CLI", Value: valHelp},
			menuOption{Label: "Sair", Value: valExit},
		)

		choice, gesture, err := env.p.SelectGesture(header, opts, def)
		if errors.Is(err, errBack) || choice == valExit {
			return nil
		}
		if err != nil {
			return err
		}
		switch choice {
		case "constitution":
			fmt.Fprintln(env.out, "\nPasso 1: Alinhar o projeto")
			fmt.Fprintln(env.out, "Abra o seu agente de IA (Claude, Gemini ou Codex) e execute:")
			fmt.Fprintln(env.out, "  /constitution")
			fmt.Fprintln(env.out, "O comando vai alinhar stack, arquitetura, módulos e regras, validando com `forge brief --check`.")
			_ = env.p.Pause("Enter para voltar ao menu")
		case valInstall:
			installed = env.installOrUpdate() == nil && config.DetectProject(env.dir)
		case valUp:
			env.startSessions(gesture)
		case valLive:
			env.act("status", "--live", "--dir", env.dir)
		case valStatus:
			env.act("status", "--dir", env.dir)
		case valQueue:
			for _, a := range [][]string{
				{"queue", "panel", "--dir", env.dir},
				{"bus", "list", "--dir", env.dir, "--role", "builder"},
				{"bus", "list", "--dir", env.dir, "--role", "reviewer"},
				{"inbox", "--dir", env.dir},
			} {
				if err := env.run(a...); err != nil {
					fmt.Fprintf(env.out, "\n✗ %v\n", err)
				}
			}
			_ = env.p.Pause("Enter para voltar ao menu")
		case valDiag:
			if err := env.diagMenu(); err != nil && !errors.Is(err, errBack) {
				return err
			}
		case valSettings:
			if err := env.settingsMenu(); err != nil && !errors.Is(err, errBack) {
				return err
			}
		case valConfig:
			if err := env.configMenu(); err != nil && !errors.Is(err, errBack) {
				return err
			}
		case valHelp:
			_ = rootCmd.Help()
			_ = env.p.Pause("Enter para voltar ao menu")
		}
	}
}

// act executa uma ação, mostra o erro sem derrubar o menu e espera Enter para a saída não sumir.
func (e *menuEnv) act(args ...string) {
	if err := e.run(args...); err != nil {
		fmt.Fprintf(e.out, "\n✗ %v\n", err)
	}
	_ = e.p.Pause("Enter para voltar ao menu")
}

func (e *menuEnv) installOrUpdate() error {
	cmd := "init"
	if config.DetectProject(e.dir) {
		cmd = "update"
	}
	err := e.run(cmd, e.dir)
	if err != nil {
		fmt.Fprintf(e.out, "\n✗ %v\n", err)
	}
	return err
}

func (e *menuEnv) diagMenu() error {
	for {
		choice, err := e.p.Select("Diagnóstico de saúde e regras", []menuOption{
			{Label: "Doctor (check-up do projeto)", Value: "doctor"},
			{Label: "Gate de governança (Camada A)", Value: "gate"},
			{Label: "Processos ativos e consumo (ps)", Value: "ps"},
			{Label: "Diagnóstico do pipeline (CLI instalada, arquivos do agente)", Value: "pipeline"},
			{Label: "Recuperar jobs presos", Value: "recover"},
			{Label: "Limpar worktrees ociosos", Value: "gc"},
			{Label: "Voltar", Value: valBack},
		}, "doctor")
		if errors.Is(err, errBack) || choice == valBack {
			return errBack
		}
		if err != nil {
			return err
		}
		switch choice {
		case "doctor":
			e.act("doctor", "--dir", e.dir)
		case "gate":
			e.act("gate", "--dir", e.dir)
		case "ps":
			e.act("ps", "--dir", e.dir)
		case "pipeline":
			e.diagnose()
		case "gc":
			e.act("pipeline", "worktree", "gc", "--dir", e.dir)
		case "recover":
			for _, r := range []string{"builder", "reviewer"} {
				if err := e.run("bus", "recover", "--dir", e.dir, "--role", r); err != nil {
					fmt.Fprintf(e.out, "\n✗ %v\n", err)
				}
			}
			_ = e.p.Pause("Enter para voltar ao menu")
		}
	}
}

// loadPipeline devolve a configuração do pipeline; sem forge.json oferece ativar.
func (e *menuEnv) loadPipeline() (config.ForgeConfig, bool) {
	cfg, found, err := config.LoadForgeConfig(e.dir)
	if err != nil {
		fmt.Fprintf(e.out, "\n✗ %v\n", err)
		return cfg, false
	}
	if found {
		return cfg, true
	}
	ok, err := e.p.Confirm("O pipeline ainda não está ativo neste projeto. Ativar agora (cria .forge/config/forge.json)?", true)
	if err != nil || !ok {
		return cfg, false
	}
	if err := e.run("pipeline", "init", "--dir", e.dir); err != nil {
		fmt.Fprintf(e.out, "\n✗ %v\n", err)
		return cfg, false
	}
	cfg, _, err = config.LoadForgeConfig(e.dir)
	return cfg, err == nil
}

func roleLabel(role string) string {
	return map[string]string{
		config.SessionRoleDiscovery: "forge-discovery (conversa e decide)",
		config.SessionRoleBuilder:   "forge-builder (constrói em paralelo)",
		config.SessionRoleReviewer:  "forge-reviewer (revisa o PR)",
	}[role]
}

// chooseAgents pergunta o agente de cada sessão, com a escolha lembrada já marcada e o aviso das CLIs
// que não estão no PATH. Esc em qualquer pergunta cancela sem gravar nada.
func (e *menuEnv) chooseAgents(cfg config.ForgeConfig) (config.ForgeConfig, error) {
	sessions := map[string]string{}
	for _, role := range config.SessionRoles() {
		var opts []menuOption
		for _, cli := range config.OfferedCLIs() {
			label := cli
			profile, _ := cfg.Profile(cli)
			if e.preflightEnv.LookPath != nil {
				if _, err := e.preflightEnv.LookPath(profile.Command); err != nil {
					label += "  (não encontrado no PATH)"
				}
			}
			opts = append(opts, menuOption{Label: label, Value: cli})
		}
		cur := cfg.CLIFor(role)
		if !contains(config.OfferedCLIs(), cur) {
			cur = config.CLIClaude
		}
		choice, err := e.p.Select("Agente da sessão "+roleLabel(role), opts, cur)
		if err != nil {
			return cfg, err
		}
		sessions[role] = choice
	}
	cfg.Sessions = sessions
	return cfg, nil
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func (e *menuEnv) choosePermissions(cfg config.ForgeConfig) (config.ForgeConfig, error) {
	choice, err := e.p.Select("Permissões do Builder e do Reviewer (rodam sem você aprovar cada passo)", []menuOption{
		{Label: config.PermissionSummary(config.PermissionProject, cfg.AllowCommands), Value: config.PermissionProject},
		{Label: config.PermissionSummary(config.PermissionFull, cfg.AllowCommands), Value: config.PermissionFull},
	}, cfg.Permissions)
	if err != nil {
		return cfg, err
	}
	cfg.Permissions = choice
	return cfg, nil
}

func summary(cfg config.ForgeConfig) string {
	var parts []string
	for _, role := range config.SessionRoles() {
		parts = append(parts, pipeline.RotuloDoPapel(role)+": "+cfg.CLIFor(role))
	}
	return strings.Join(parts, " · ")
}

// applyAutonomyGesture liga (→) ou desliga (←) o modo avançado sobre cfg. Ligar exige a confirmação
// de ambiente isolado; sem ela devolve ok=false e nada é gravado (ADR-0013).
func (e *menuEnv) applyAutonomyGesture(cfg config.ForgeConfig, gesture string) (config.ForgeConfig, bool) {
	switch gesture {
	case survey.GestureRight:
		if cfg.IsAdvanced() {
			return cfg, true
		}
		ok, err := e.p.Confirm("Modo avançado (experimental): o Reviewer aprova a spec e as sessões rodam sem pedir permissão. O ambiente é isolado (contêiner, VM ou máquina descartável)?", false)
		if err != nil || !ok {
			fmt.Fprintln(e.out, "\nModo avançado não ligado: sem a confirmação de ambiente isolado nada foi gravado.")
			return cfg, false
		}
		config.ApplyAdvanced(&cfg)
	case survey.GestureLeft:
		config.ApplyNormal(&cfg)
	}
	return cfg, true
}

// startSessions é o fluxo principal: limpar worktrees, abrir com o salvo ou reconfigurar, gravar e
// abrir. gesture vem do menu principal (→ liga e ← desliga o modo avançado).
func (e *menuEnv) startSessions(gesture string) {
	cfg, ok := e.loadPipeline()
	if !ok {
		_ = e.p.Pause("Enter para voltar ao menu")
		return
	}
	cfg, ok = e.applyAutonomyGesture(cfg, gesture)
	if !ok {
		_ = e.p.Pause("Enter para voltar ao menu")
		return
	}
	checkStaleWorktrees(e.dir, e.out)
	abrir := false
	if len(cfg.Sessions) > 0 {
		choice, err := e.p.Select("Da última vez você escolheu "+e.openLine(cfg)+". Abrir assim?", []menuOption{
			{Label: "Abrir", Value: "abrir"},
			{Label: "Mudar algo", Value: "reconfigurar"},
		}, "abrir")
		if err != nil {
			return
		}
		abrir = choice == "abrir"
	}
	if abrir {
		items := pipeline.Preflight(e.dir, cfg, e.preflightEnv)
		if pipeline.PreflightBlocked(items) {
			e.reportBlocked(items)
			return
		}
	} else if !e.reconfigure(&cfg) {
		return
	}
	reiniciar, ok := e.confirmReinicio()
	if !ok {
		return
	}
	if err := config.SaveForgeConfig(e.dir, cfg); err != nil {
		fmt.Fprintf(e.out, "\n✗ %v\n", err)
		_ = e.p.Pause("Enter para voltar ao menu")
		return
	}
	args := []string{"up", "--dir", e.dir, "--sem-limpeza"}
	if reiniciar {
		args = append(args, "--reiniciar")
	}
	e.act(args...)
}

// confirmReinicio aplica no menu a mesma conferência do forge up: com worker do projeto de outra
// versão, lista os workers e pergunta se fecha e abre com este binário (o up com --reiniciar). A
// resposta padrão é não, e o não volta ao menu sem abrir nem gravar nada.
func (e *menuEnv) confirmReinicio() (reiniciar, ok bool) {
	versao := config.BinaryVersion()
	outros, err := pipeline.ConferirVersaoDasJanelas(e.dir, versao, upProcessos)
	if err != nil || len(outros) == 0 {
		return false, true
	}
	fmt.Fprintf(e.out, "\nWorkers de outra versão (este binário é a %s):\n%s", versao, pipeline.FormatarWorkers(outros))
	if sem := pipeline.SemRegistro(outros); len(sem) > 0 {
		fmt.Fprintf(e.out, "Workers sem registro (anteriores à 5.3.5): o reinício não os encerra; feche-os à mão:\n%s", pipeline.FormatarSemRegistro(sem))
	}
	sim, err := e.p.Confirm("Fechar a sessão e os workers do projeto e abrir com a "+versao+"?", false)
	if err != nil || !sim {
		fmt.Fprintln(e.out, "\nNada foi aberto: as janelas abertas seguem com a outra versão (forge up --reiniciar fecha e abre de novo).")
		_ = e.p.Pause("Enter para voltar ao menu")
		return false, false
	}
	return true, true
}

// reconfigure pergunta agentes e permissões, checa e confirma; false cancela sem gravar.
func (e *menuEnv) reconfigure(cfg *config.ForgeConfig) bool {
	next, err := e.chooseAgents(*cfg)
	if err != nil {
		return false
	}
	if !next.IsAdvanced() { // o avançado força permissions full
		next, err = e.choosePermissions(next)
		if err != nil {
			return false
		}
	}
	items := pipeline.Preflight(e.dir, next, e.preflightEnv)
	if pipeline.PreflightBlocked(items) {
		e.reportBlocked(items)
		return false
	}
	fmt.Fprintf(e.out, "\nChecagem antes de abrir:\n%s\n", pipeline.FormatPreflight(items))
	for _, it := range items {
		if it.Level == pipeline.LevelWarn {
			ok, err := e.p.Confirm("Há avisos acima. Abrir mesmo assim?", false)
			if err != nil || !ok {
				return false
			}
			break
		}
	}
	ok, err := e.p.Confirm("Abrir agora? "+e.openLine(next), true)
	if err != nil || !ok {
		return false
	}
	*cfg = next
	return true
}

// openLine resume o que vai abrir: agentes, permissões, modo e onde.
func (e *menuEnv) openLine(cfg config.ForgeConfig) string {
	mode := ""
	if cfg.IsAdvanced() {
		mode = " · avançado"
	}
	return summary(cfg) + " · permissões " + cfg.Permissions + mode + " · " + e.terminalLabel(cfg)
}

// reportBlocked mostra a checagem com bloqueio: nada foi aberto nem gravado.
func (e *menuEnv) reportBlocked(items []pipeline.Item) {
	fmt.Fprintf(e.out, "\nChecagem antes de abrir:\n%s\n", pipeline.FormatPreflight(items))
	fmt.Fprintln(e.out, "✗ Há bloqueios: nada foi aberto nem gravado. Resolva e tente de novo (ou escolha outro agente).")
	_ = e.p.Pause("Enter para voltar ao menu")
}

func (e *menuEnv) configMenu() error {
	for {
		choice, err := e.p.Select("Ativar ou reconfigurar o pipeline", []menuOption{
			{Label: "Ativar o pipeline (cria .forge/config/forge.json)", Value: "init"},
			{Label: "Escolher o agente de cada sessão (sem abrir)", Value: "agents"},
			{Label: "Permissões do Builder e do Reviewer", Value: "perms"},
			{Label: "Onde abrir as sessões (janelas do sistema ou tmux)", Value: "terminal"},
			{Label: "Modo de sessão (ao vivo no painel ou worker headless)", Value: "mode"},
			{Label: "Contexto entre jobs (limpar ou contínuo)", Value: "context"},
			{Label: "Voltar", Value: valBack},
		}, "agents")
		if errors.Is(err, errBack) || choice == valBack {
			return errBack
		}
		if err != nil {
			return err
		}
		if choice == "init" {
			e.act("pipeline", "init", "--dir", e.dir)
			continue
		}
		cfg, ok := e.loadPipeline()
		if !ok {
			continue
		}
		switch choice {
		case "agents":
			cfg, err = e.chooseAgents(cfg)
		case "perms":
			cfg, err = e.choosePermissions(cfg)
		case "terminal":
			cfg, err = e.chooseTerminal(cfg)
		case "mode":
			var mode string
			modes := []menuOption{
				{Label: "Headless (worker aguarda jobs e roda o agente em segundo plano)", Value: config.SessionModeHeadless},
			}
			if cfg.Terminal == config.TerminalTmux { // o modo ao vivo só faz sentido com o tmux (ADR-0024)
				modes = append([]menuOption{{Label: "Ao vivo (CLI aberta no painel desde o início; requer tmux)", Value: config.SessionModeLive}}, modes...)
			}
			mode, err = e.p.Select("Modo de sessão do Builder e Reviewer", modes, cfg.SessionMode)
			if err == nil {
				cfg.SessionMode = mode
			}
		case "context":
			var ctx string
			ctx, err = e.p.Select("Contexto entre jobs", []menuOption{
				{Label: "Limpar contexto a cada job (recomendado)", Value: config.ContextClear},
				{Label: "Contínuo (acumula contexto; maior consumo de tokens)", Value: config.ContextContinuous},
			}, cfg.Context)
			if err == nil {
				cfg.Context = ctx
			}
		}
		if err != nil {
			continue
		}
		if err := config.SaveForgeConfig(e.dir, cfg); err != nil {
			fmt.Fprintf(e.out, "\n✗ %v\n", err)
		} else {
			fmt.Fprintln(e.out, "\n✓ Gravado em .forge/config/forge.json")
		}
	}
}

// chooseTerminal grava onde as sessões abrem: janelas do sistema (auto) ou tmux. A decisão de fato
// continua em pipeline.ResolveTerminal (ADR-0026 D-1/D-2); no Windows nativo o tmux não é oferecido.
// Voltar para janelas com o modo ao vivo gravado devolve o modo a headless (ADR-0026 D-3).
func (e *menuEnv) chooseTerminal(cfg config.ForgeConfig) (config.ForgeConfig, error) {
	opts := []menuOption{{Label: "Janelas do sistema", Value: config.TerminalAuto}}
	if e.os() != "windows" {
		label := "tmux (3 painéis)"
		look := e.preflightEnv.LookPath
		if look == nil {
			look = pipeline.DefaultPreflightEnv().LookPath
		}
		if _, err := look("tmux"); err != nil {
			label += " (tmux não encontrado no PATH)"
		}
		opts = append(opts, menuOption{Label: label, Value: config.TerminalTmux})
	}
	def := config.TerminalAuto
	if cfg.Terminal == config.TerminalTmux {
		def = config.TerminalTmux
	}
	term, err := e.p.Select("Onde abrir as sessões", opts, def)
	if err != nil {
		return cfg, err
	}
	cfg.Terminal = term
	if term == config.TerminalAuto && cfg.SessionMode == config.SessionModeLive {
		cfg.SessionMode = config.SessionModeHeadless
		fmt.Fprintln(e.out, "\nModo ao vivo exige tmux: o modo de sessão voltou para headless.")
	}
	return cfg, nil
}

func (e *menuEnv) diagnose() {
	cfg, ok := e.loadPipeline()
	if ok {
		fmt.Fprintf(e.out, "\nAgentes: %s · permissões %s\n%s\n", summary(cfg), cfg.Permissions, pipeline.FormatPreflight(pipeline.Preflight(e.dir, cfg, e.preflightEnv)))
	}
	_ = e.p.Pause("Enter para voltar ao menu")
}

// terminalLabel diz onde as sessões vão abrir: "no tmux (3 painéis)", "em painéis do Windows Terminal" ou "em janelas do sistema".
func (e *menuEnv) terminalLabel(cfg config.ForgeConfig) string {
	look := e.preflightEnv.LookPath
	if look == nil {
		look = pipeline.DefaultPreflightEnv().LookPath
	}
	env := pipeline.LaunchEnv{GOOS: e.os(), LookPath: look}
	term, err := pipeline.ResolveTerminal("", cfg, env)
	if err != nil || term == config.TerminalNative {
		if e.os() == "windows" {
			if _, err := look("wt.exe"); err == nil {
				return "em painéis do Windows Terminal"
			}
			if _, err := look("wt"); err == nil {
				return "em painéis do Windows Terminal"
			}
		}
		return "em janelas do sistema"
	}
	return "no tmux (3 painéis)"
}

// settingKey é uma chave liga/desliga mostrada no menu Settings.
type settingKey struct {
	value string
	label string
	get   func(config.ForgeConfig) bool
	set   func(*config.ForgeConfig, bool)
}

// settingKeys é a casa única das chaves liga/desliga (DUP-01); o card e os tetos do modo avançado (todos desligados por padrão).
var settingKeys = []settingKey{{
	value: "card",
	label: "Usa gerenciador de projeto (card obrigatório no /implementar)",
	get:   func(c config.ForgeConfig) bool { return c.PMMCP.RequireExistingCard },
	set:   func(c *config.ForgeConfig, v bool) { c.PMMCP.RequireExistingCard = v },
}, {
	value: "teto-diario",
	label: fmt.Sprintf("Teto diário de jobs (%d/dia; no teto a esteira pausa até o dia seguinte)", defaultDailyJobCap),
	get:   func(c config.ForgeConfig) bool { return c.Safeguards.MaxJobsPerDay > 0 },
	set: func(c *config.ForgeConfig, v bool) {
		c.Safeguards.MaxJobsPerDay = 0
		if v {
			c.Safeguards.MaxJobsPerDay = defaultDailyJobCap
		}
	},
}, {
	value: "teto-tokens",
	label: fmt.Sprintf("Teto de tokens por job (%d; ao passar, a esteira para)", defaultJobTokenCap),
	get:   func(c config.ForgeConfig) bool { return c.Safeguards.MaxJobTokens > 0 },
	set: func(c *config.ForgeConfig, v bool) {
		c.Safeguards.MaxJobTokens = 0
		if v {
			c.Safeguards.MaxJobTokens = defaultJobTokenCap
		}
	},
}, {
	value: "teto-tempo",
	label: fmt.Sprintf("Teto de tempo por job (%d min; ao passar, a esteira para)", defaultJobMinutesCap),
	get:   func(c config.ForgeConfig) bool { return c.Safeguards.MaxJobMinutes > 0 },
	set: func(c *config.ForgeConfig, v bool) {
		c.Safeguards.MaxJobMinutes = 0
		if v {
			c.Safeguards.MaxJobMinutes = defaultJobMinutesCap
		}
	},
}}

// aliases locais das constantes de internal/config (DUP-04 fix).
const (
	defaultDailyJobCap   = config.DefaultDailyJobCap
	defaultJobTokenCap   = config.DefaultJobTokenCap
	defaultJobMinutesCap = config.DefaultJobMinutesCap
)

func onOff(v bool) string {
	if v {
		return "ativado"
	}
	return "desativado"
}

// settingsMenu lista as chaves como ativado/desativado e alterna a escolhida, gravando com SaveForgeConfig.
func (e *menuEnv) settingsMenu() error {
	for {
		cfg, ok := e.loadPipeline()
		if !ok {
			return errBack
		}
		opts := make([]menuOption, 0, len(settingKeys)+1)
		for _, k := range settingKeys {
			opts = append(opts, menuOption{Label: fmt.Sprintf("%s: %s", k.label, onOff(k.get(cfg))), Value: k.value})
		}
		for _, role := range config.SessionRoles() {
			opts = append(opts,
				menuOption{Label: fmt.Sprintf("Modelo do %s: %s", shortRole(role), orDefault(cfg.Models[role])), Value: valModelPrefix + role},
				menuOption{Label: fmt.Sprintf("Esforço do %s: %s", shortRole(role), orDefault(cfg.Efforts[role])), Value: valEffortPrefix + role})
		}
		opts = append(opts, menuOption{Label: "Voltar", Value: valBack})
		choice, err := e.p.Select("Settings (Enter alterna a chave)", opts, settingKeys[0].value)
		if errors.Is(err, errBack) || choice == valBack {
			return errBack
		}
		if err != nil {
			return err
		}
		if role, effort, ok := parseModelChoice(choice); ok {
			if err := e.chooseModel(cfg, role, effort); err != nil && !errors.Is(err, errBack) {
				return err
			}
			continue
		}
		for _, k := range settingKeys {
			if k.value != choice {
				continue
			}
			k.set(&cfg, !k.get(cfg))
			if err := config.SaveForgeConfig(e.dir, cfg); err != nil {
				fmt.Fprintf(e.out, "\n✗ %v\n", err)
			} else {
				fmt.Fprintf(e.out, "\n✓ %s: %s (gravado em .forge/config/forge.json)\n", k.label, onOff(k.get(cfg)))
			}
		}
	}
}

const (
	valModelPrefix  = "modelo:"
	valEffortPrefix = "esforco:"
	valDefaultCLI   = "__padrao__"
)

func orDefault(v string) string {
	if v == "" {
		return "padrão da CLI"
	}
	return v
}

func parseModelChoice(choice string) (role string, effort, ok bool) {
	if r, found := strings.CutPrefix(choice, valModelPrefix); found {
		return r, false, true
	}
	if r, found := strings.CutPrefix(choice, valEffortPrefix); found {
		return r, true, true
	}
	return "", false, false
}

// shortRole é o nome curto da sessão nas linhas do Settings.
func shortRole(role string) string {
	return map[string]string{
		config.SessionRoleDiscovery: "Discovery",
		config.SessionRoleBuilder:   "Builder",
		config.SessionRoleReviewer:  "Reviewer",
	}[role]
}

// economicRole diz se o papel é de trabalho mais mecânico: nele o menu sugere um modelo ou esforço menor.
func economicRole(role string) bool {
	return role == config.SessionRoleBuilder || role == config.SessionRoleReviewer
}

// chooseModel escolhe e grava o modelo ou o esforço da sessão. "Padrão da CLI" é a primeira opção e
// remove a escolha. Se o perfil gravado não tem o marcador, oferece incluí-lo.
func (e *menuEnv) chooseModel(cfg config.ForgeConfig, role string, effort bool) error {
	cli := cfg.CLIFor(role)
	profile, ok := cfg.Profile(cli)
	if !ok {
		return nil
	}
	flags, supported := config.FlagsForCommand(profile.Command)
	if !supported || (effort && flags.Effort == "") || (!effort && flags.Model == "") {
		fmt.Fprintf(e.out, "\n✗ A CLI %s ainda não tem a flag confirmada para isso; nada a escolher.\n", profile.Command)
		return nil
	}
	label, values := "Modelo", config.ModelPresets(profile.Command)
	if effort {
		label, values = "Esforço", flags.Efforts
	}
	opts := []menuOption{{Label: "Padrão da CLI", Value: valDefaultCLI}}
	for _, v := range values {
		suggestion := ""
		if economicRole(role) && (v == "haiku" || v == "sonnet" || v == "low" || v == "medium") {
			suggestion = " (econômico)"
		}
		opts = append(opts, menuOption{Label: v + suggestion, Value: v})
	}
	opts = append(opts, menuOption{Label: "Voltar", Value: valBack})
	choice, err := e.p.Select(fmt.Sprintf("%s do %s (%s)", label, shortRole(role), cli), opts, valDefaultCLI)
	if err != nil {
		return err
	}
	if choice == valBack {
		return errBack
	}
	target, marker := &cfg.Models, config.MarkerModel
	if effort {
		target, marker = &cfg.Efforts, config.MarkerEffort
	}
	if choice == valDefaultCLI {
		delete(*target, role)
	} else {
		if *target == nil {
			*target = map[string]string{}
		}
		(*target)[role] = choice
		if !hasMarker(profile.Args, marker) {
			yes, err := e.p.Confirm(fmt.Sprintf("O perfil de %s não tem %s e a escolha não seria aplicada. Incluir o marcador?", cli, marker), true)
			if err != nil {
				return err
			}
			if yes {
				addMarker(&cfg, cli, marker)
			}
		}
	}
	if err := config.SaveForgeConfig(e.dir, cfg); err != nil {
		fmt.Fprintf(e.out, "\n✗ %v\n", err)
		return nil
	}
	shown := choice
	if choice == valDefaultCLI {
		shown = ""
	}
	fmt.Fprintf(e.out, "\n✓ %s do %s: %s (gravado em .forge/config/forge.json)\n", label, shortRole(role), orDefault(shown))
	return nil
}

func hasMarker(args []string, m string) bool { return contains(args, m) }

// addMarker inclui o marcador nos argumentos do perfil gravado da CLI (e nos interativos).
func addMarker(cfg *config.ForgeConfig, cli, marker string) {
	key := cli
	if _, ok := cfg.CLIProfiles[key]; !ok && cli == config.CLIGemini {
		key = config.CLIAgy
	}
	p, ok := cfg.CLIProfiles[key]
	if !ok {
		return
	}
	if !hasMarker(p.Args, marker) {
		p.Args = append(append([]string{}, p.Args...), marker)
	}
	if len(p.InteractiveArgs) > 0 && !hasMarker(p.InteractiveArgs, marker) {
		p.InteractiveArgs = append(append([]string{}, p.InteractiveArgs...), marker)
	}
	cfg.CLIProfiles[key] = p
}
