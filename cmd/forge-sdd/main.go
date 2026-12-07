package main

import (
	"fmt"
	"github.com/mattn/go-isatty"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/scaffold"
	"github.com/forge-sdd/cli/internal/survey"
	"github.com/spf13/cobra"
)

// version é injetada via ldflags: -X main.version=5.4.0-beta
var version = "5.4.0-beta"

func init() {
	config.SetBinaryVersion(version)
	queue.DefinirVersao(version)
}

var rootCmd = &cobra.Command{
	Use:   "forge",
	Short: "Scaffolda estruturas Forge-SDD em qualquer projeto",
	Long: `forge é um CLI que gera a estrutura completa Forge-SDD
(sdd/, .agents/, arquivos de instrução por agente) e conduz o fluxo em 3 sessões
(Discovery, Builder, Reviewer) com aprovação humana. Funciona com Claude Code,
Gemini CLI, Codex e GitHub Copilot.`,
	// Ponto único: grava a flag --iniciativa e, nos comandos que leem a fila ou o status da
	// iniciativa, falha cedo se ela for ambígua ou inexistente (nada lê a fila legada).
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		id, _ := cmd.Flags().GetString("iniciativa")
		layout.SetOverride(id)
		cmd.SilenceUsage, cmd.SilenceErrors = false, false
		path := cmd.CommandPath()
		interativo, _ := cmd.Flags().GetBool("interactive")
		if !requerIniciativa[path] && !(path == "forge queue" && interativo) {
			return nil
		}
		dir := "."
		if f := cmd.Flags().Lookup("dir"); f != nil {
			dir = f.Value.String()
		}
		if err := layout.RequireInitiative(dir); err != nil {
			// Uma só mensagem clara (main a imprime), sem uso nem eco duplicado do cobra.
			cmd.SilenceUsage = true
			cmd.SilenceErrors = true
			return err
		}
		return nil
	},
}

// requerIniciativa lista os comandos que chamam layout.RequireInitiative antes de ler a fila.
var requerIniciativa = map[string]bool{
	"forge queue enqueue":  true,
	"forge queue next":     true,
	"forge queue complete": true,
	"forge queue review":   true,
	"forge queue list":     true,
	"forge queue panel":    true,
	"forge context":        true,
	"forge status":         true,
	"forge archive":        true,
	"forge doctor":         true,
	"forge gate":           true,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Exibe a versão do forge",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version)
	},
}

var initCmd = &cobra.Command{
	Use:   "init [diretório]",
	Short: "Inicializa a estrutura Forge-SDD no diretório alvo",
	Long: `Cria toda a árvore Forge-SDD no diretório especificado (default: diretório atual).
Preenche os templates com as informações do projeto coletadas interativamente ou via flags.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var dirArg string
		if len(args) == 1 {
			dirArg = args[0]
		}
		return runInitFlow(cmd, dirArg)
	},
}

var updateCmd = &cobra.Command{
	Use:   "update [diretório]",
	Short: "Adiciona agente(s) e/ou atualiza a versão de uma estrutura Forge-SDD existente",
	Long: `Lê a configuração atual em sdd/.sddrc e sdd/.sdd-version, então:
  • Informa se a estrutura está desatualizada em relação ao binário instalado
  • Permite atualizar para a versão mais recente ou uma versão específica
  • Permite adicionar novos agentes de IA

A estrutura de domínio em sdd/ (features, spec, memory) nunca é alterada.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir := "."
		if len(args) == 1 {
			targetDir = args[0]
		}
		return runUpdateFlow(cmd, targetDir)
	},
}

func runInitFlow(cmd *cobra.Command, dirArg string) error {
	yes, _ := cmd.Flags().GetBool("yes")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	tutorial, _ := cmd.Flags().GetBool("tutorial")
	nameFlag, _ := cmd.Flags().GetString("name")

	var targetDir string
	var defaultProjectName string

	// CASO A: Usuário especificou diretório (ex: init . ou init meu-projeto)
	if dirArg != "" {
		targetDir = dirArg
		// Se a pasta física já tiver Forge-SDD, redireciona para update
		if config.DetectProject(targetDir) {
			fmt.Printf("\n→ Estrutura Forge-SDD já detectada em %s. Redirecionando para atualização...\n", targetDir)
			return runUpdateFlow(cmd, targetDir)
		}

		// Extrair nome do projeto padrão a partir do caminho físico
		absPath, err := filepath.Abs(targetDir)
		if err == nil {
			defaultProjectName = filepath.Base(absPath)
		} else {
			defaultProjectName = filepath.Base(targetDir)
		}
	}

	cfg := config.FromFlags(cmd)
	if f := cmd.Flags().Lookup("agent"); f != nil && f.Changed {
		agents, err := config.ParseAgents(f.Value.String())
		if err != nil {
			return err
		}
		cfg.Agents = agents
	}
	// Caso A (diretório informado): o nome vem da pasta, a menos que --name diga outro.
	if dirArg != "" && nameFlag == "" {
		cfg.Project = defaultProjectName
	}
	// A organização vem da detecção (130-05): o assistente mostra marcada e a pessoa confirma ou
	// troca; com --yes vale a detecção, sem perguntar.
	cfg.DetectarOrganizacao(targetDir)
	if !yes {
		// Modo interativo: o assistente em páginas pergunta só nome, organização, linguagem e assistente de IA;
		// telemetria, nomenclatura, idioma e banco seguem do padrão e das flags (130 RN-3 e D1).
		var err error
		cfg, err = perguntarInit(cfg)
		if err != nil {
			return fmt.Errorf("instalação cancelada; nada foi gravado: %w", err)
		}
	}
	cfg.DryRun = dryRun
	if dirArg == "" {
		// Caso B (sem diretório): cria a subpasta com o nome do projeto.
		targetDir = "./" + cfg.Project
	}

	if cfg.SddVersion == config.Defaults().SddVersion && version != "dev" {
		cfg.SddVersion = version
	}

	ci, _ := cmd.Flags().GetBool("ci")
	// Vários repositórios com a pasta de cima sem git: o assistente oferece o git init (--yes aceita).
	gitInit := !cfg.DryRun && scaffold.PrecisaGitInit(cfg, targetDir)
	if gitInit && !yes {
		var err error
		if gitInit, err = perguntarGitInit(); err != nil {
			return fmt.Errorf("instalação cancelada; nada foi gravado: %w", err)
		}
	}
	if !yes && !cfg.DryRun {
		// Nada é gravado antes do "Instalar" (ADR-0018, 130 RN-2): o resumo vem do plano do --dry-run.
		resumo, err := resumoDoInit(cfg, targetDir, ci, gitInit)
		if err != nil {
			return err
		}
		instalar, err := confirmarResumo(resumo)
		if err != nil {
			return fmt.Errorf("instalação cancelada; nada foi gravado: %w", err)
		}
		if !instalar {
			fmt.Fprintln(cmd.OutOrStdout(), "Instalação cancelada. Nada foi gravado.")
			return nil
		}
	}

	// Criar a pasta se ela não for o diretório atual e se não for dry-run
	if targetDir != "." && !cfg.DryRun {
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return fmt.Errorf("falha ao criar diretório %s: %w", targetDir, err)
		}
	}

	created, err := scaffold.Run(cfg, targetDir)
	if err != nil {
		return fmt.Errorf("scaffold falhou: %w", err)
	}
	if gitInit {
		if _, err := scaffold.GitInitComFilhos(targetDir, cfg); err != nil {
			return fmt.Errorf("git init na pasta de cima falhou: %w", err)
		}
	}
	if ci {
		ciFiles, err := scaffold.RenderCI(cfg, targetDir)
		if err != nil {
			return fmt.Errorf("workflow forge-pronto falhou: %w", err)
		}
		created = append(created, ciFiles...)
	}

	if !yes && !cfg.DryRun {
		printPronto(cmd.OutOrStdout(), targetDir, len(created))
	} else {
		printSummaryReport(cfg, targetDir, len(created))
		if !cfg.DryRun {
			printCheatSheet(cfg)
		}
	}
	if tutorial && !cfg.DryRun {
		printTutorialHint()
	}
	conferirGh(cmd.ErrOrStderr(), targetDir, isInteractive() && !yes, cfg.DryRun)
	return nil
}

// runUpdateFlow atualiza a estrutura e, no fim, confere o gh (conferirGh).
func runUpdateFlow(cmd *cobra.Command, targetDir string) error {
	if err := updateFlow(cmd, targetDir); err != nil {
		return err
	}
	yes, _ := cmd.Flags().GetBool("yes")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	conferirGh(cmd.ErrOrStderr(), targetDir, isInteractive() && !yes, dryRun)
	return nil
}

func updateFlow(cmd *cobra.Command, targetDir string) error {
	rc, err := config.ReadSddrc(targetDir)
	if err != nil {
		return err
	}

	// 5.0 não guardava stack/banco: recupera uma vez dos arquivos do projeto; sem valor, fica vazio.
	if rc.Stack == "" || rc.DB == "" {
		stack, db := scaffold.RecoverStack(targetDir)
		if rc.Stack == "" {
			rc.Stack = stack
		}
		if rc.DB == "" {
			rc.DB = db
		}
	}

	namingConventionChanged := false
	if f := cmd.Flags().Lookup("naming-convention"); f != nil && f.Changed {
		rc.NamingConvention = f.Value.String()
		namingConventionChanged = true
	}

	projectVersion, err := config.ReadProjectVersion(targetDir)
	if err != nil {
		projectVersion = rc.Version
	}

	yes, _ := cmd.Flags().GetBool("yes")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	ci, _ := cmd.Flags().GetBool("ci")
	if err := reportClaudeIntegration(cmd, targetDir, rc.Agents, dryRun); err != nil {
		return err
	}
	if err := reportAgentModels(cmd, targetDir, dryRun); err != nil {
		return err
	}
	if dryRun {
		// Plano da atualização de estrutura: não consulta o NPM, não pergunta nada e não grava.
		planCfg := rc.ToConfig()
		fmt.Fprintf(cmd.OutOrStdout(), "[DRY-RUN] Nada será gravado. Plano para %s:\n", targetDir)
		if _, err := printUpgradePlan(cmd.OutOrStdout(), targetDir, planCfg); err != nil {
			return err
		}
		planCfg.DryRun = true
		if planCfg.NamingConvention == "" {
			planCfg.NamingConvention = config.DetectNamingConvention(targetDir)
		}
		planCfg.SddVersion = version
		rotulo := version
		if v, _ := cmd.Flags().GetString("version"); v != "" {
			planCfg.SddVersion, rotulo = v, v
		} else if up, _ := cmd.Flags().GetBool("upgrade"); up {
			rotulo = version + " (a do binário; com --upgrade o update real grava a mais recente do NPM)"
		}
		if err := printPlanoCompleto(cmd.OutOrStdout(), targetDir, planCfg, ci, rotulo); err != nil {
			return err
		}
		imprimirGuia(cmd.OutOrStdout(), projectVersion, planCfg.SddVersion)
		return nil
	}
	upgradeFlag, _ := cmd.Flags().GetBool("upgrade")
	versionFlag, _ := cmd.Flags().GetString("version")

	var toAdd []string
	var targetVersion string

	if yes {
		agentFlag, _ := cmd.Flags().GetString("agent")

		if agentFlag != "" {
			parsed, err := config.ParseAgents(agentFlag)
			if err != nil {
				return err
			}
			toAdd = config.FilterNewAgents(rc.Agents, parsed)
		}

		switch {
		case versionFlag != "":
			targetVersion = versionFlag
		case upgradeFlag:
			latest, beta, fetchErr := config.FetchNpmVersions()
			if fetchErr != nil {
				return fmt.Errorf("--upgrade: falha ao consultar o NPM Registry: %w", fetchErr)
			}
			targetVersion = config.ResolveUpgradeTarget(latest, beta)
			if targetVersion == "" {
				return fmt.Errorf("--upgrade: NPM Registry não retornou nenhuma versão (latest/beta) publicada")
			}
		}

		if len(toAdd) == 0 && targetVersion == "" && !namingConventionChanged && !ci {
			versionOutdated := config.CompareVersions(projectVersion, version) < 0
			if versionOutdated {
				fmt.Printf("Versão desatualizada: projeto v%s → CLI v%s\n", projectVersion, version)
				fmt.Println("Use --upgrade para atualizar ou --version X.Y.Z para uma versão específica.")
			} else {
				fmt.Printf("Nenhuma atualização necessária (versão %s, agentes: %s)\n", projectVersion, strings.Join(rc.Agents, ", "))
			}
			return nil
		}
	} else {
		if !stdinIsTerminal() {
			return fmt.Errorf("sem terminal interativo para perguntar: use --yes para rodar sem perguntas (ex.: forge update --upgrade --yes)")
		}
		// Modo interativo: busca versões remoto no NPM Registry
		fmt.Print("Buscando versões disponíveis no NPM Registry...")
		latest, beta, fetchErr := config.FetchNpmVersions()
		if fetchErr != nil {
			fmt.Fprintf(os.Stderr, "\n⚠ Falha ao consultar o NPM Registry (%v).\n  A versão beta mais recente pode não estar disponível nesta execução — usando apenas a versão local do binário (v%s).\n", fetchErr, version)
			latest = version
			beta = ""
		} else {
			fmt.Println(" [ok]")
		}

		if versionFlag != "" {
			targetVersion = versionFlag
		} else {
			chosenVersion, err := survey.RunSmartUpgradePrompt(projectVersion, latest, beta, upgradeFlag)
			if err != nil {
				return fmt.Errorf("formulário cancelado: %w", err)
			}
			targetVersion = chosenVersion
		}

		choice, err := survey.RunUpdate(rc.Agents, projectVersion, version)
		if err != nil {
			return fmt.Errorf("formulário cancelado: %w", err)
		}
		toAdd = choice.AgentsToAdd
		if targetVersion == "" {
			targetVersion = choice.TargetVersion
		}
	}

	mergedAgents := config.MergeAgents(rc.Agents, toAdd)
	baseCfg := rc.ToConfig()
	baseCfg.Agents = mergedAgents
	if baseCfg.NamingConvention == "" {
		baseCfg.NamingConvention = config.DetectNamingConvention(targetDir)
	}

	var created []string

	if targetVersion != "" {
		baseCfg.SddVersion = targetVersion
		if _, err := printUpgradePlan(cmd.OutOrStdout(), targetDir, baseCfg); err != nil {
			return err
		}
		created, err = scaffold.Run(baseCfg, targetDir)
		if err != nil {
			return fmt.Errorf("upgrade falhou: %w", err)
		}
		// Passo à parte (ADR-0028): a Constituição do usuário segue preservada por Run.
		if n, err := scaffold.AcrescentaCamposDeModo(targetDir, cmd.ErrOrStderr()); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "aviso: campos de modo não acrescentados: %v\n", err)
		} else if n > 0 {
			fmt.Fprintf(cmd.OutOrStdout(), "✓ Constituição: %d campo(s) de modo acrescentado(s) com padrão seguro\n", n)
		}
		// Mesmo ponto (ADR-0031): leva aos projetos existentes a seção que a rule de frontend cita.
		if ok, err := scaffold.AcrescentaSecaoUX(targetDir, cmd.ErrOrStderr()); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "aviso: seção %s não acrescentada: %v\n", scaffold.TituloSecaoUX, err)
		} else if ok {
			fmt.Fprintf(cmd.OutOrStdout(), "✓ Constituição: seção %s acrescentada\n", scaffold.TituloSecaoUX)
		}
	} else if len(toAdd) > 0 {
		baseCfg.Agents = toAdd
		created, err = scaffold.RunAgents(baseCfg, toAdd, targetDir)
		if err != nil {
			return fmt.Errorf("scaffold falhou: %w", err)
		}
		baseCfg.Agents = mergedAgents
		if err := scaffold.UpdateSddrc(baseCfg, targetDir); err != nil {
			return fmt.Errorf("atualizar sdd/.sddrc: %w", err)
		}
	} else if namingConventionChanged {
		if err := scaffold.UpdateSddrc(baseCfg, targetDir); err != nil {
			return fmt.Errorf("atualizar sdd/.sddrc: %w", err)
		}
		fmt.Printf("✓ Convenção de nomenclatura atualizada para: %s\n", baseCfg.NamingConvention)
	} else if !ci {
		fmt.Println("Nenhuma modificação realizada.")
		return nil
	}

	if ci {
		ciFiles, err := scaffold.RenderCI(baseCfg, targetDir)
		if err != nil {
			return fmt.Errorf("workflow forge-pronto falhou: %w", err)
		}
		created = append(created, ciFiles...)
	}

	// Recria a config base atualizada com as escolhas finais
	finalCfg := baseCfg
	if targetVersion != "" {
		finalCfg.SddVersion = targetVersion
	}

	printSummaryReport(finalCfg, targetDir, len(created))

	// Próximos passos adicionais específicos para agentes recém-adicionados
	if len(toAdd) > 0 {
		fmt.Println("\nInstruções dos Agentes Adicionados:")
		for _, a := range toAdd {
			switch a {
			case config.AgentClaude:
				fmt.Println("  • Claude: leia CLAUDE.md e abra o projeto no Claude Code")
			case config.AgentGemini:
				fmt.Println("  • Gemini: leia GEMINI.md e abra o projeto no Gemini")
			case config.AgentOpenAI:
				fmt.Println("  • OpenAI/Codex: leia AGENTS.md (é o arquivo que o Codex lê) e configure sua chave de API")
			case config.AgentCopilot:
				fmt.Println("  • Copilot: aceite as extensões recomendadas no VS Code")
			}
		}
	}
	if targetVersion != "" {
		imprimirGuia(cmd.OutOrStdout(), projectVersion, targetVersion)
	}
	return nil
}

// perguntarInit, perguntarGitInit e confirmarResumo são as telas do init interativo; variáveis para
// os testes.
var (
	perguntarInit    = survey.Run
	perguntarGitInit = survey.RunGitInit
	confirmarResumo  = survey.RunResumo
)

// resumoDoInit monta o resumo que o assistente mostra antes de gravar, a partir do mesmo plano do
// --dry-run (scaffold.PlanoDoUpdate, que lista as raízes de scaffold.Run; DUP-01). Não grava nada.
func resumoDoInit(cfg config.Config, targetDir string, ci, gitInit bool) (survey.Resumo, error) {
	itens, err := scaffold.PlanoDoUpdate(targetDir, cfg)
	if err != nil {
		return survey.Resumo{}, fmt.Errorf("plano da instalação: %w", err)
	}
	r := survey.Resumo{Projeto: cfg.Project, Pasta: pastaLegivel(targetDir), Linguagem: cfg.Stack, Assistentes: cfg.Agents,
		Organizacao: cfg.Organizacao, Projetos: cfg.Projetos, GitInit: gitInit}
	for _, it := range itens {
		switch it.Acao {
		case scaffold.AcaoCriar:
			r.Criar++
		case scaffold.AcaoReescrever:
			r.Atualizar++
		default:
			r.Manter++
		}
	}
	if ci {
		r.Criar++
	}
	return r, nil
}

// printPronto fecha o init interativo com um único próximo passo: a /constitution.
func printPronto(w io.Writer, targetDir string, n int) {
	pasta := pastaLegivel(targetDir)
	fmt.Fprintf(w, "\nPronto! O forge foi instalado em %s (%d arquivos).\n", pasta, n)
	fmt.Fprintf(w, "Próximo passo: abra o seu assistente de IA na pasta %s e rode /constitution.\n", pasta)
}

// pastaLegivel mostra o caminho completo da pasta ("." não diz nada a quem está começando).
func pastaLegivel(targetDir string) string {
	if abs, err := filepath.Abs(targetDir); err == nil {
		return abs
	}
	return targetDir
}

// stdinIsTerminal é variável para os testes simularem terminal interativo ou ausência dele.
var stdinIsTerminal = func() bool {
	return isatty.IsTerminal(os.Stdin.Fd()) || isatty.IsCygwinTerminal(os.Stdin.Fd())
}

func printSummaryReport(cfg config.Config, targetDir string, fileCount int) {
	telemetryStatus := "Ativo (Local)"
	if !cfg.Telemetry {
		telemetryStatus = "Desativado"
	}

	fmt.Printf("\n✓ Estrutura Forge-SDD inicializada/atualizada com sucesso! (%d arquivos)\n\n", fileCount)
	fmt.Println("Resumo do Projeto:")
	fmt.Printf("  • Nome:           %s\n", cfg.Project)
	fmt.Printf("  • Diretório:      %s\n", targetDir)
	if cfg.Organizacao != "" {
		fmt.Printf("  • Organização:    %s (%d pasta(s) de projeto)\n", cfg.Organizacao, len(cfg.Filhos()))
	}
	fmt.Printf("  • Stack:          %s\n", cfg.Stack)
	fmt.Printf("  • Banco de Dados: %s\n", cfg.DB)
	fmt.Printf("  • Idioma:         %s\n", cfg.Lang)
	fmt.Printf("  • Agentes:        %s\n", strings.Join(cfg.Agents, ", "))
	fmt.Printf("  • Telemetria:     %s\n", telemetryStatus)
	fmt.Println("\nPróximos passos:")
	fmt.Println("  1. Rode /constitution no seu agente de IA para alinhar stack, arquitetura e regras")
	fmt.Println("  2. Abra o projeto no VS Code ou sua IDE de preferência")
	fmt.Println("  3. Aceite as extensões recomendadas (Copilot, MCP, etc.)")
	fmt.Println("  4. Rode /discovery com a sua primeira demanda (ou forge status para ver as iniciativas)")
	printPipelineHint(targetDir)
}

// printPipelineHint mostra como iniciar o pipeline multi-sessão logo depois da instalação. Com o modo
// já ativo (forge.json existe), só lembra de abrir as sessões.
func printPipelineHint(targetDir string) {
	if _, found, err := config.LoadForgeConfig(targetDir); err == nil && found {
		fmt.Println("\nPipeline multi-sessão ATIVO: rode forge (menu) ou forge up para abrir forge-discovery, forge-builder e forge-reviewer.")
		fmt.Println("  Guia: .forge/LEIA-ME.md")
		return
	}
	fmt.Println("\nQuer que o Builder e o Reviewer trabalhem em outras sessões enquanto você conversa? (opcional)")
	fmt.Println("  Mais fácil: rode forge e escolha Pipeline multi-sessão (menu, com o agente de cada sessão).")
	fmt.Println("  1. forge pipeline init      ativa o modo (cria .forge/config/forge.json)")
	fmt.Println("  2. forge up --discovery claude --builder codex --reviewer gemini   abre as 3 sessões")
	fmt.Println("  3. /implementar <feature>       na sessão forge-discovery: valida o card e despacha")
	fmt.Println("  Guia rápido: .forge/LEIA-ME.md")
}

func printTutorialHint() {
	fmt.Println("\n🎓 Modo tutorial ativado: abra seu agente de IA e peça \"/tutorial\" para aprender o ciclo SDD com um exemplo guiado e descartável antes de começar sua demanda real.")
}

func printCheatSheet(cfg config.Config) {
	commands := scaffold.CommandCheatSheet(cfg)
	if len(commands) == 0 {
		return
	}
	fmt.Println("\nComandos SDD disponíveis:")
	for _, c := range commands {
		fmt.Printf("  %-18s %s\n", c.Command, c.Description)
	}
}

func init() {
	initCmd.Flags().Bool("yes", false, "Pular prompts e usar flags/defaults")
	initCmd.Flags().Bool("dry-run", false, "Listar arquivos que seriam criados sem gravar no disco")
	initCmd.Flags().Bool("tutorial", false, "Ao final, sugerir rodar /tutorial para aprender o ciclo SDD com um exemplo guiado")
	initCmd.Flags().String("name", "", "Nome do projeto")
	initCmd.Flags().String("stack", "", "Stack principal: go, node, python, rust, other")
	initCmd.Flags().String("db", "", "Banco de dados: postgres, sqlite, mongo, none")
	initCmd.Flags().String("lang", "", "Idioma: pt-BR, en")
	initCmd.Flags().String("version", "", "Versão Forge-SDD (default: 5.0.0)")
	initCmd.Flags().Bool("no-telemetry", false, "Desabilitar telemetria local")
	initCmd.Flags().String("agent", "", "Agente(s) de IA: copilot, claude, gemini (csv, default: copilot)")
	initCmd.Flags().Bool("ci", false, "Criar .github/workflows/forge-pronto.yml (job pronto? que registra a transição de draft para pronto); opt-in")
	initCmd.Flags().String("naming-convention", "", "Convenção de nomenclatura: sequencial, hash, workitem")
	rootCmd.PersistentFlags().String("iniciativa", "", "Iniciativa a usar (id <N>-<nome>); vence FORGE_INICIATIVA e a branch")
	rootCmd.AddCommand(initCmd)

	updateCmd.Flags().Bool("yes", false, "Pular prompts e usar flags")
	updateCmd.Flags().Bool("dry-run", false, "Mostrar a migração de layout e a limpeza de obsoletos sem gravar nada")
	updateCmd.Flags().String("agent", "", "Agente(s) a adicionar: copilot, claude, gemini, openai (csv)")
	updateCmd.Flags().Bool("upgrade", false, "Atualizar estrutura para a versão mais recente do binário")
	updateCmd.Flags().String("version", "", "Atualizar estrutura para uma versão específica (ex: 5.0.0)")
	updateCmd.Flags().Bool("ci", false, "Criar .github/workflows/forge-pronto.yml (job pronto? que registra a transição de draft para pronto); opt-in")
	updateCmd.Flags().String("naming-convention", "", "Convenção de nomenclatura: sequencial, hash, workitem")
	rootCmd.AddCommand(updateCmd)

	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(doctorCmd)
	rootCmd.AddCommand(destroyCmd)
	rootCmd.AddCommand(sessionCmd)
	rootCmd.AddCommand(reportCmd)
	rootCmd.AddCommand(lessonsCmd)
	rootCmd.AddCommand(queueCmd)
	rootCmd.AddCommand(gateCmd)
	rootCmd.AddCommand(skillsCmd)
	rootCmd.AddCommand(governanceCmd)
	rootCmd.AddCommand(acpCmd)
	rootCmd.AddCommand(attachCmd)
	rootCmd.AddCommand(evalCmd)
}

type exitCoder interface {
	ExitCode() int
}

func main() {
	if precisaCarregarModulos(rootCmd, os.Args[1:]) {
		registrarModulos(rootCmd, ".", depsModulos())
	}
	if err := rootCmd.Execute(); err != nil {
		if ec, ok := err.(exitCoder); ok {
			if err.Error() != "" {
				fmt.Fprintln(os.Stderr, err)
			}
			os.Exit(ec.ExitCode())
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
