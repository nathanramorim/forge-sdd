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
	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/survey"
	"github.com/spf13/cobra"
)

var newLaunchEnv = pipeline.DefaultLaunchEnv

// Executores do forge up que tocam processos e o tmux; os testes trocam por falsos (TST-04).
var (
	upProcessos monitor.CommandRunner = monitor.DefaultCommandRunner
	upTmux                            = pipeline.DefaultTmuxRunner
	upSinal     monitor.Signaler      = monitor.DefaultSignaler
)

var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Abre as 3 sessões do pipeline: forge-discovery, forge-builder e forge-reviewer",
	Long: `Abre três terminais nomeados no sistema operacional atual (macOS, Linux, WSL ou Windows):
  forge-discovery   sessão interativa do agente
  forge-builder     forge worker --role builder
  forge-reviewer    forge worker --role reviewer
O agente de cada sessão (claude, gemini, copilot ou codex) vem de --discovery, --builder e
--reviewer, depois de "sessions" em .forge/config/forge.json; --cli vale para as três sessões que
não tiverem escolha própria. --dry-run só imprime os comandos.
Antes de reconectar à sessão tmux ou abrir janelas, o up confere a versão dos workers do projeto:
com algum de outra versão, recusa e lista cada um. --reiniciar fecha a sessão tmux do projeto,
manda SIGTERM só aos workers registrados dele (.forge/runtime/workers) e abre tudo com o binário
atual; workers sem registro (anteriores à 5.3.5) não são encerrados: ele os lista para você
fechá-los à mão e sai com erro se algum continuar aberto.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		if dir == "" {
			dir = "."
		}
		cfg, found, err := config.LoadForgeConfig(dir)
		if err != nil {
			return err
		}
		if !found {
			return fmt.Errorf("%w (sem .forge/config/forge.json não há pipeline para abrir)", pipeline.ErrNotPipelineMode)
		}
		cfg, err = applySessionFlags(cmd, cfg)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if avisos := pipeline.AvisosPerfilDelegado(cfg); len(avisos) > 0 {
			fmt.Fprint(out, pipeline.FormatPreflight(avisos))
		}
		dry, _ := cmd.Flags().GetBool("dry-run")
		if semLimpeza, _ := cmd.Flags().GetBool("sem-limpeza"); !dry && !semLimpeza {
			checkStaleWorktrees(dir, cmd.OutOrStdout())
		}
		abs, err := absDir(dir)
		if err != nil {
			return err
		}
		env := newLaunchEnv(runtime.GOOS, abs, pipeline.ResolveBin())
		termFlag, _ := cmd.Flags().GetString("terminal")
		decision, err := pipeline.DecideTerminal(termFlag, cfg, pipeline.TerminalPrompt{Env: env})
		if err != nil {
			return err
		}
		reiniciar, _ := cmd.Flags().GetBool("reiniciar")
		if decision.Terminal == config.TerminalTmux {
			plan, err := pipeline.BuildTmuxPlan(env, cfg, os.Getenv("TMUX") != "")
			if err != nil {
				return err
			}
			existe := upTmux().Run([]string{"tmux", "has-session", "-t", "=" + plan.Session}) == nil
			if err := conferirJanelas(out, abs, plan.Session, existe, reiniciar, dry); err != nil {
				return err
			}
			for _, step := range append(append([][]string{}, plan.Create...), plan.Attach) {
				fmt.Fprintln(out, strings.Join(quoteArgs(step), " "))
			}
			if dry {
				mode := cfg.SessionMode
				if mode == "" {
					mode = config.SessionModeHeadless
				}
				fmt.Fprintf(out, "[DRY-RUN] Nada foi aberto (sessão tmux %s, modo %s).\n", plan.Session, mode)
				return nil
			}
			nativeFallback := func() error {
				if cfg.SessionMode == config.SessionModeLive {
					fmt.Fprintln(out, "modo live requer tmux; caindo para headless nas janelas do sistema")
					cfg.SessionMode = config.SessionModeHeadless
				}
				natPlan, err := pipeline.LaunchPlanFor(env, cfg)
				if err != nil {
					return err
				}
				return pipeline.Launch(natPlan)
			}
			created, fellBack, err := pipeline.LaunchTerminalTmux(plan, upTmux(), decision.Auto, out, nativeFallback)
			if err == nil && !created && !fellBack {
				fmt.Fprintf(out, "A sessão %s já existia: reconectado.\n", plan.Session)
			}
			return err
		}
		if cfg.SessionMode == config.SessionModeLive {
			fmt.Fprintln(out, "modo live requer tmux; caindo para headless nas janelas do sistema")
			cfg.SessionMode = config.SessionModeHeadless
		}
		if err := conferirJanelas(out, abs, "", false, reiniciar, dry); err != nil {
			return err
		}
		plan, err := pipeline.LaunchPlanFor(env, cfg)
		if err != nil {
			return err
		}
		for _, c := range plan {
			fmt.Fprintf(out, "%-16s %s\n", c.Title, strings.Join(quoteArgs(c.Argv), " "))
		}
		if dry {
			fmt.Fprintln(out, "[DRY-RUN] Nenhuma sessão foi aberta (modo headless).")
			return nil
		}
		return pipeline.Launch(plan)
	},
}

// conferirJanelas confere a versão dos workers do projeto antes de reconectar ou abrir. Sem
// --reiniciar, worker de outra versão recusa com a lista. Com --reiniciar, imprime o que fecha e,
// fora do --dry-run, fecha a sessão e sinaliza só os workers do projeto (ARQ-05).
func conferirJanelas(out io.Writer, dir, sessao string, existe, reiniciar, dry bool) error {
	versao := config.BinaryVersion()
	conf, err := pipeline.ConferirUp(dir, versao, sessao, existe, reiniciar, upProcessos)
	if conf.Aviso != "" {
		fmt.Fprintln(out, conf.Aviso)
	}
	var recusa *pipeline.ErrJanelasDeOutraVersao
	if errors.As(err, &recusa) {
		fmt.Fprintf(out, "Workers de outra versão (este binário é a %s):\n%s", versao, pipeline.FormatarWorkers(recusa.Workers))
	}
	if err != nil || !reiniciar {
		return err
	}
	linhas := conf.Reinicio.Linhas()
	if len(linhas) == 0 && len(conf.Reinicio.SemRegistro) == 0 {
		fmt.Fprintln(out, "--reiniciar: nenhuma sessão nem worker do projeto aberto.")
		return nil
	}
	fmt.Fprintf(out, "--reiniciar: fecha o que está aberto e abre com a %s:\n", versao)
	if len(conf.Ativos) > 0 {
		fmt.Fprint(out, pipeline.FormatarWorkers(conf.Ativos))
	}
	for _, l := range linhas {
		fmt.Fprintln(out, l)
	}
	if len(conf.Reinicio.SemRegistro) > 0 {
		fmt.Fprintf(out, "Workers sem registro (anteriores à 5.3.5): o --reiniciar não os encerra; feche-os à mão se continuarem abertos:\n%s",
			pipeline.FormatarSemRegistro(conf.Reinicio.SemRegistro))
	}
	if dry {
		return nil
	}
	res, err := pipeline.Reiniciar(dir, conf.Reinicio, upTmux(), upProcessos, upSinal)
	if len(res.Sinalizados) > 0 {
		fmt.Fprintf(out, "SIGTERM enviado a %d worker(s) registrado(s) do projeto.\n", len(res.Sinalizados))
	}
	if err != nil {
		return err
	}
	if len(res.Abertos) > 0 {
		fmt.Fprintf(out, "Continuam abertos (feche-os à mão):\n%s", pipeline.FormatarSemRegistro(res.Abertos))
		return &pipeline.ErrWorkersSemRegistroAbertos{Workers: res.Abertos}
	}
	return nil
}

func quoteArgs(argv []string) []string {
	out := make([]string, len(argv))
	for i, a := range argv {
		if strings.ContainsAny(a, " \t\"'$;&|<>()") {
			out[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		} else {
			out[i] = a
		}
	}
	return out
}

func init() {
	upCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	upCmd.Flags().String("cli", "", "Agente das três sessões sem escolha própria (padrão: forge.json)")
	upCmd.Flags().String("discovery", "", "Agente da sessão forge-discovery: claude, gemini, copilot ou codex")
	upCmd.Flags().String("builder", "", "Agente da sessão forge-builder: claude, gemini, copilot ou codex")
	upCmd.Flags().String("reviewer", "", "Agente da sessão forge-reviewer: claude, gemini, copilot ou codex")
	upCmd.Flags().String("terminal", "", "Onde abrir: native ou auto (janelas do sistema, padrão) ou tmux (opção: três painéis; sem tmux, usa janelas)")
	upCmd.Flags().Bool("dry-run", false, "Só imprime os comandos de abertura")
	upCmd.Flags().Bool("reiniciar", false, "Fecha a sessão tmux e os workers registrados do projeto (SIGTERM) e abre de novo com este binário")
	upCmd.Flags().Bool("sem-limpeza", false, "Não pergunta pelos worktrees ociosos (o menu já perguntou)")
	_ = upCmd.Flags().MarkHidden("sem-limpeza")
	rootCmd.AddCommand(upCmd)
}

func absDir(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolver %q: %w", dir, err)
	}
	return abs, nil
}

// staleMultiSelect é a seleção múltipla dos worktrees ociosos; variável para os testes.
var staleMultiSelect = survey.RunMultiSelect

// checkStaleWorktrees pergunta, uma vez, quais worktrees ociosos e seguros remover. Silencioso sem
// terminal. As falhas da remoção viram uma linha só; o detalhe fica em forge pipeline worktree gc.
func checkStaleWorktrees(dir string, out io.Writer) []error {
	if !isInteractive() {
		return nil
	}
	stale, err := pipeline.ListStaleWorktrees(dir)
	if err != nil || len(stale) == 0 {
		return nil
	}
	options := make([]survey.MultiSelectOption, 0, len(stale))
	porEntrada := make(map[string]pipeline.StaleWorktree, len(stale))
	for _, w := range stale {
		if !w.Safe {
			continue
		}
		entrada := w.Entrada()
		options = append(options, survey.MultiSelectOption{Label: entrada + ": " + w.Reason, Value: entrada})
		porEntrada[entrada] = w
	}
	if len(options) == 0 {
		return nil
	}
	selected, err := staleMultiSelect("Worktrees ociosos", "Selecione os worktrees seguros que deseja remover", options)
	if err != nil {
		fmt.Fprintf(out, "não foi possível selecionar worktrees: %v\n", err)
		return nil
	}
	targets := make([]pipeline.StaleWorktree, 0, len(selected))
	for _, entrada := range selected {
		if w, ok := porEntrada[entrada]; ok {
			targets = append(targets, w)
		}
	}
	if len(targets) == 0 {
		return nil
	}
	errs := pipeline.SweepWorktrees(dir, targets)
	if len(errs) > 0 {
		fmt.Fprintf(out, "%d worktree(s) não removido(s); detalhe em forge pipeline worktree gc\n", len(errs))
	}
	return errs
}

// applySessionFlags aplica --cli e --discovery/--builder/--reviewer sobre a configuração, sem gravar.
// Precedência: flag da sessão > sessions de forge.json > --cli > cli de forge.json.
func applySessionFlags(cmd *cobra.Command, cfg config.ForgeConfig) (config.ForgeConfig, error) {
	if c, _ := cmd.Flags().GetString("cli"); c != "" {
		if !config.KnownCLI(c) {
			return cfg, fmt.Errorf("--cli %q inválido (use %s)", c, strings.Join(config.OfferedCLIs(), ", "))
		}
		cfg.CLI = c
	}
	sessions := map[string]string{}
	for role, cli := range cfg.Sessions {
		sessions[role] = cli
	}
	for _, role := range config.SessionRoles() {
		if c, _ := cmd.Flags().GetString(role); c != "" {
			sessions[role] = c
		}
	}
	cfg.Sessions = sessions
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}
