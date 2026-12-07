package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scripted devolve respostas pré-definidas: Selects por título (prefixo) em fila, Confirms em fila.
type scripted struct {
	selects  map[string][]string // prefixo do título -> valores em ordem
	confirms []bool
	gestures []string          // gesto devolvido por SelectGesture, em ordem (vazio = sem gesto)
	defs     map[string]string // título -> default recebido
	pauses   int
	asked    []string
	opts     map[string][]menuOption // título -> opções recebidas
}

func (s *scripted) Select(title string, opts []menuOption, def string) (string, error) {
	s.asked = append(s.asked, title)
	if s.defs == nil {
		s.defs = map[string]string{}
	}
	s.defs[title] = def
	if s.opts == nil {
		s.opts = map[string][]menuOption{}
	}
	s.opts[title] = opts
	for prefix, q := range s.selects {
		if strings.HasPrefix(title, prefix) {
			if len(q) == 0 {
				return "", errBack
			}
			v := q[0]
			s.selects[prefix] = q[1:]
			if v == "<esc>" {
				return "", errBack
			}
			return v, nil
		}
	}
	return "", errBack
}

func (s *scripted) SelectGesture(title string, opts []menuOption, def string) (string, string, error) {
	v, err := s.Select(title, opts, def)
	g := ""
	if err == nil && len(s.gestures) > 0 {
		g, s.gestures = s.gestures[0], s.gestures[1:]
	}
	return v, g, err
}

func (s *scripted) Confirm(title string, def bool) (bool, error) {
	s.asked = append(s.asked, title)
	if len(s.confirms) == 0 {
		return false, errBack
	}
	v := s.confirms[0]
	s.confirms = s.confirms[1:]
	return v, nil
}

func (s *scripted) Pause(string) error { s.pauses++; return nil }

type runLog struct{ calls [][]string }

func (r *runLog) run(args ...string) error {
	r.calls = append(r.calls, args)
	return nil
}

func allFound() pipeline.PreflightEnv {
	return pipeline.PreflightEnv{
		LookPath: func(n string) (string, error) { return "/usr/bin/" + n, nil },
		Exists:   func(string) bool { return true },
	}
}

func menuFor(t *testing.T, dir string, p prompter, penv pipeline.PreflightEnv) (*menuEnv, *runLog, *bytes.Buffer) {
	t.Helper()
	rl := &runLog{}
	var out bytes.Buffer
	return &menuEnv{dir: dir, out: &out, p: p, run: rl.run, preflightEnv: penv}, rl, &out
}

func TestMenu_PipelineIniciar(t *testing.T) {
	dir := pipelineDir(t, nil)
	p := &scripted{
		selects: map[string][]string{
			"Forge SDD":                  {valUp, "<esc>"},
			"Agente da sessão":           {config.CLIClaude, config.CLICodex, config.CLIGemini},
			"Permissões do Builder e do": {config.PermissionProject},
		},
		confirms: []bool{true},
	}
	env, rl, out := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))

	cfg, found, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, config.CLIClaude, cfg.CLIFor(config.SessionRoleDiscovery))
	assert.Equal(t, config.CLICodex, cfg.CLIFor(config.SessionRoleBuilder))
	assert.Equal(t, config.CLIGemini, cfg.CLIFor(config.SessionRoleReviewer))
	assert.Equal(t, [][]string{{"up", "--dir", dir, "--sem-limpeza"}}, rl.calls, "abre pelo mesmo `up`, com a escolha já gravada")
	assert.Contains(t, out.String(), "Checagem antes de abrir")
}

func TestMenu_EscVolta(t *testing.T) {
	dir := pipelineDir(t, nil)
	p := &scripted{selects: map[string][]string{
		"Forge SDD":                     {valDiag, valConfig, "<esc>"},
		"Diagnóstico de saúde e regras": {valBack},
		"Ativar ou reconfigurar":        {valBack},
	}}
	env, rl, _ := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	assert.Empty(t, rl.calls, "voltar não executa nada")
	assert.Equal(t, 3, countPrefix(p.asked, "Forge SDD"), "Esc nos submenus volta ao principal; Esc no principal sai")
}

func countPrefix(list []string, prefix string) int {
	n := 0
	for _, s := range list {
		if strings.HasPrefix(s, prefix) {
			n++
		}
	}
	return n
}

func TestMenu_BloqueioImpedeAbrirENaoGrava(t *testing.T) {
	dir := pipelineDir(t, nil)
	before, _ := os.ReadFile(filepath.Join(dir, ".forge", "config", "forge.json"))
	penv := allFound()
	penv.LookPath = func(n string) (string, error) {
		if n == "codex" {
			return "", errors.New("não encontrado")
		}
		return "/usr/bin/" + n, nil
	}
	p := &scripted{selects: map[string][]string{
		"Forge SDD":                  {valUp, "<esc>"},
		"Agente da sessão":           {config.CLIClaude, config.CLICodex, config.CLIClaude},
		"Permissões do Builder e do": {config.PermissionProject},
	}, confirms: []bool{true}}
	env, rl, out := menuFor(t, dir, p, penv)
	require.NoError(t, runMenu(env))
	assert.Empty(t, rl.calls, "bloqueio não abre")
	assert.Contains(t, out.String(), "Há bloqueios")
	after, _ := os.ReadFile(filepath.Join(dir, ".forge", "config", "forge.json"))
	assert.Equal(t, string(before), string(after), "nada é gravado quando há bloqueio")
	assert.Equal(t, 1, len(p.confirms), "nenhuma confirmação foi consumida")
}

func TestMenu_AvisoPedeConfirmacao(t *testing.T) {
	dir := pipelineDir(t, nil)
	penv := allFound()
	penv.Exists = func(p string) bool { return !strings.HasSuffix(p, "AGENTS.md") }
	mk := func(confirms ...bool) (*runLog, *scripted) {
		p := &scripted{selects: map[string][]string{
			"Forge SDD":                  {valUp, "<esc>"},
			"Agente da sessão":           {config.CLICodex, config.CLICodex, config.CLICodex},
			"Permissões do Builder e do": {config.PermissionProject},
		}, confirms: confirms}
		env, rl, _ := menuFor(t, dir, p, penv)
		require.NoError(t, runMenu(env))
		return rl, p
	}
	rl, _ := mk(false) // não abre mesmo assim
	assert.Empty(t, rl.calls)
	rl, p := mk(true, true) // aceita o aviso e confirma
	assert.Equal(t, [][]string{{"up", "--dir", dir, "--sem-limpeza"}}, rl.calls)
	assert.Contains(t, strings.Join(p.asked, "|"), "Há avisos acima")
}

func TestMenu_LembraAEscolha(t *testing.T) {
	dir := pipelineDir(t, func(c *config.ForgeConfig) {
		c.Sessions = map[string]string{config.SessionRoleBuilder: config.CLICodex, config.SessionRoleReviewer: config.CLIGemini}
	})
	p := &scripted{selects: map[string][]string{
		"Forge SDD":                   {valUp, "<esc>"},
		"Da última vez você escolheu": {"reconfigurar"},
		"Agente da sessão":            {"<esc>"},
	}}
	env, _, _ := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	var builderDef string
	for title, def := range p.defs {
		if strings.Contains(title, "forge-discovery") {
			assert.Equal(t, config.CLIClaude, def, "sem escolha, vale o cli")
		}
		if strings.Contains(title, "forge-builder") {
			builderDef = def
		}
	}
	// Esc na primeira pergunta cancela antes da segunda; a escolha do builder volta marcada na próxima vez.
	p2 := &scripted{selects: map[string][]string{
		"Forge SDD":                   {valUp, "<esc>"},
		"Da última vez você escolheu": {"reconfigurar"},
		"Agente da sessão":            {config.CLIClaude, "<esc>"},
	}}
	env2, _, _ := menuFor(t, dir, p2, allFound())
	require.NoError(t, runMenu(env2))
	for title, def := range p2.defs {
		if strings.Contains(title, "forge-builder") {
			builderDef = def
		}
	}
	assert.Equal(t, config.CLICodex, builderDef, "a última escolha vem marcada")
}

func TestMenu_AcoesChamamOsMesmosSubcomandos(t *testing.T) {
	dir := pipelineDir(t, nil)
	p := &scripted{selects: map[string][]string{
		"Forge SDD":                     {valStatus, valQueue, valDiag, "<esc>"},
		"Diagnóstico de saúde e regras": {"doctor", "gate", valBack},
	}}
	env, rl, _ := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	assert.Equal(t, [][]string{
		{"status", "--dir", dir},
		{"queue", "panel", "--dir", dir},
		{"bus", "list", "--dir", dir, "--role", "builder"}, {"bus", "list", "--dir", dir, "--role", "reviewer"}, {"inbox", "--dir", dir},
		{"doctor", "--dir", dir},
		{"gate", "--dir", dir},
	}, rl.calls)
}

func TestMenu_ProjetoSemForgeOferecaInstalarPrimeiro(t *testing.T) {
	dir := t.TempDir()
	p := &scripted{selects: map[string][]string{"Forge SDD": {valInstall, "<esc>"}}}
	env, rl, _ := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	assert.Equal(t, "init", rl.calls[0][0])
	var foundDef string
	for title, def := range p.defs {
		if strings.HasPrefix(title, "Forge SDD") {
			foundDef = def
		}
	}
	assert.Equal(t, valInstall, foundDef, "instalar é a primeira opção marcada")
}

func TestMenu_PipelineSemForgeJSONOfereceAtivar(t *testing.T) {
	dir := t.TempDir()
	p := &scripted{selects: map[string][]string{"Forge SDD": {valUp, "<esc>"}}, confirms: []bool{false}}
	env, rl, _ := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	assert.Empty(t, rl.calls, "recusar ativar não faz nada")
}

func TestMenu_ConfigurarPermissoes(t *testing.T) {
	dir := pipelineDir(t, nil)
	p := &scripted{
		selects: map[string][]string{
			"Forge SDD":                  {valConfig, "<esc>"},
			"Ativar ou reconfigurar":     {"perms", valBack},
			"Permissões do Builder e do": {config.PermissionFull},
		},
	}
	env, _, out := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.PermissionFull, cfg.Permissions)
	assert.Contains(t, out.String(), "Gravado em .forge/config/forge.json")
}

// terminalScript monta Configurações → terminal → escolha (ou "<esc>") e sai.
func terminalScript(choice string) *scripted {
	return &scripted{selects: map[string][]string{
		"Forge SDD":              {valConfig, "<esc>"},
		"Ativar ou reconfigurar": {"terminal", valBack},
		"Onde abrir as sessões":  {choice},
	}}
}

func optionValues(opts []menuOption) []string {
	var vals []string
	for _, o := range opts {
		vals = append(vals, o.Value)
	}
	return vals
}

func tmuxAusente() pipeline.PreflightEnv {
	penv := allFound()
	penv.LookPath = func(n string) (string, error) {
		if n == "tmux" {
			return "", errors.New("not found")
		}
		return "/usr/bin/" + n, nil
	}
	return penv
}

func TestMenu_TerminalGravaTmux(t *testing.T) {
	dir := pipelineDir(t, nil)
	env, _, out := menuFor(t, dir, terminalScript(config.TerminalTmux), allFound())
	require.NoError(t, runMenu(env))
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.TerminalTmux, cfg.Terminal)
	assert.Contains(t, out.String(), "Gravado em .forge/config/forge.json")
}

func TestMenu_TerminalGravaJanelas(t *testing.T) {
	dir := pipelineDir(t, func(c *config.ForgeConfig) { c.Terminal = config.TerminalTmux })
	p := terminalScript(config.TerminalAuto)
	env, _, out := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	assert.Equal(t, config.TerminalTmux, p.defs["Onde abrir as sessões"], "pré-seleciona o tmux gravado")
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.TerminalAuto, cfg.Terminal)
	assert.Contains(t, out.String(), "Gravado em .forge/config/forge.json")
}

func TestMenu_TerminalEscNaoGrava(t *testing.T) {
	dir := pipelineDir(t, func(c *config.ForgeConfig) { c.Terminal = config.TerminalTmux })
	path := filepath.Join(dir, ".forge", "config", "forge.json")
	before, err := os.ReadFile(path)
	require.NoError(t, err)
	env, _, out := menuFor(t, dir, terminalScript("<esc>"), allFound())
	require.NoError(t, runMenu(env))
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, before, after, "Esc não grava")
	assert.NotContains(t, out.String(), "Gravado")
}

func TestMenu_TerminalSemTmuxMostraAviso(t *testing.T) {
	dir := pipelineDir(t, nil)
	p := terminalScript(config.TerminalTmux)
	env, _, out := menuFor(t, dir, p, tmuxAusente())
	env.goos = "darwin"
	require.NoError(t, runMenu(env))
	var label string
	for _, o := range p.opts["Onde abrir as sessões"] {
		if o.Value == config.TerminalTmux {
			label = o.Label
		}
	}
	assert.Contains(t, label, "(tmux não encontrado no PATH)")
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.TerminalTmux, cfg.Terminal, "grava tmux mesmo sem ele no PATH (ADR-0026 D-2)")
	assert.Equal(t, "\n✓ Gravado em .forge/config/forge.json\n", out.String(), "sem aviso além de Gravado")
}

func TestMenu_TerminalWindowsNaoOfereceTmux(t *testing.T) {
	dir := pipelineDir(t, func(c *config.ForgeConfig) { c.Terminal = config.TerminalTmux })
	p := terminalScript(config.TerminalAuto)
	env, _, _ := menuFor(t, dir, p, allFound())
	env.goos = "windows"
	require.NoError(t, runMenu(env))
	vals := optionValues(p.opts["Onde abrir as sessões"])
	assert.Equal(t, []string{config.TerminalAuto}, vals)
	assert.NotContains(t, vals, config.TerminalTmux)
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.TerminalAuto, cfg.Terminal, "o item limpa um tmux vindo de outro sistema")
}

func TestMenu_TerminalJanelasDesligaModoAoVivo(t *testing.T) {
	dir := pipelineDir(t, func(c *config.ForgeConfig) {
		c.Terminal = config.TerminalTmux
		c.SessionMode = config.SessionModeLive
	})
	env, _, out := menuFor(t, dir, terminalScript(config.TerminalAuto), allFound())
	require.NoError(t, runMenu(env))
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.TerminalAuto, cfg.Terminal)
	assert.Equal(t, config.SessionModeHeadless, cfg.SessionMode)
	assert.Contains(t, out.String(), "Modo ao vivo exige tmux")
	assert.Contains(t, out.String(), "Gravado em .forge/config/forge.json")
}

func TestMenu_TerminalTmuxMantemModoDeSessao(t *testing.T) {
	dir := pipelineDir(t, func(c *config.ForgeConfig) { c.SessionMode = config.SessionModeHeadless })
	env, _, out := menuFor(t, dir, terminalScript(config.TerminalTmux), allFound())
	require.NoError(t, runMenu(env))
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.SessionModeHeadless, cfg.SessionMode)
	assert.NotContains(t, out.String(), "Modo ao vivo exige tmux")
}

func TestMenu_RotuloConfiguracoesCorrespondeAoSubmenu(t *testing.T) {
	dir := pipelineDir(t, nil)
	p := &scripted{selects: map[string][]string{
		"Forge SDD":              {valConfig, "<esc>"},
		"Ativar ou reconfigurar": {"terminal", "mode", valBack},
		"Onde abrir as sessões":  {config.TerminalTmux},
		"Modo de sessão":         {config.SessionModeLive},
	}}
	env, _, _ := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))

	var cfgLabel string
	for title, opts := range p.opts {
		if strings.HasPrefix(title, "Forge SDD") {
			for _, o := range opts {
				if o.Value == valConfig {
					cfgLabel = o.Label
				}
			}
		}
	}
	assert.Contains(t, cfgLabel, "terminal")
	assert.Contains(t, cfgLabel, "ao vivo")
	assert.Contains(t, optionValues(p.opts["Ativar ou reconfigurar o pipeline"]), "terminal")
	assert.Contains(t, optionValues(p.opts["Modo de sessão do Builder e Reviewer"]), config.SessionModeLive)
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.TerminalTmux, cfg.Terminal)
	assert.Equal(t, config.SessionModeLive, cfg.SessionMode)
}

func TestMenu_TerminalLabelUsaGoos(t *testing.T) {
	penv := allFound()
	penv.LookPath = func(n string) (string, error) {
		if n == "wt.exe" {
			return `C:\\wt.exe`, nil
		}
		return "", errors.New("not found")
	}
	env := &menuEnv{goos: "windows", preflightEnv: penv}
	assert.Equal(t, "em painéis do Windows Terminal", env.terminalLabel(config.DefaultForgeConfig()))
	env.goos = "linux"
	assert.Equal(t, "em janelas do sistema", env.terminalLabel(config.DefaultForgeConfig()))
}

func TestRoot_SemTerminalImprimeAjudaSemPerguntar(t *testing.T) {
	old := isInteractive
	isInteractive = func() bool { return false }
	defer func() { isInteractive = old }()
	rootCmd.SetArgs(nil)
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	defer rootCmd.SetOut(nil)
	require.NoError(t, rootCmd.RunE(rootCmd, nil))
	assert.Contains(t, out.String(), "Sem terminal interativo")
	assert.Contains(t, out.String(), "forge pipeline init")
}

func TestRunSubcommand_ExecutaORunEDoSubcomando(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, runSubcommand("pipeline", "init", "--dir", dir, "--dry-run"))
	_, err := os.Stat(filepath.Join(dir, ".forge", "config", "forge.json"))
	assert.Error(t, err, "o dry-run do subcomando é respeitado")
	assert.Error(t, runSubcommand("naoexiste"))
	// As flags de uma chamada anterior não vazam para a seguinte.
	require.NoError(t, runSubcommand("pipeline", "init", "--dir", dir))
	_, err = os.Stat(filepath.Join(dir, ".forge", "config", "forge.json"))
	assert.NoError(t, err)
}

func TestRunSubcommand_NenhumFlagDeLista(t *testing.T) {
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		c.Flags().VisitAll(func(f *pflag.Flag) {
			if _, ok := f.Value.(pflag.SliceValue); ok {
				return // o reset do menu zera com Replace(nil)
			}
			assert.NotContains(t, f.Value.Type(), "Slice", "%s --%s: o reset do menu não vale para este tipo de lista", c.CommandPath(), f.Name)
			assert.NotContains(t, f.Value.Type(), "Array", "%s --%s", c.CommandPath(), f.Name)
			assert.NotContains(t, f.Value.Type(), "stringTo", "%s --%s", c.CommandPath(), f.Name)
		})
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(rootCmd)
}

func TestRunSubcommand_ZeraFlagDeListaEntreChamadas(t *testing.T) {
	dir := projetoComWorktrees(t, "um")
	_, err := runRoot(t, "pipeline", "worktree", "gc", "--dir", dir, "--dry-run", "--remover", "um")
	require.NoError(t, err)

	require.NoError(t, runSubcommand("pipeline", "worktree", "gc", "--dir", dir, "--dry-run"))

	got, err := pipelineWorktreeGcCmd.Flags().GetStringArray("remover")
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestMenu_AcaoEMesmoResultadoDoSubcomando(t *testing.T) {
	dir := pipelineDir(t, nil)
	for _, args := range [][]string{
		{"bus", "list", "--dir", dir, "--role", "builder"},
		{"inbox", "--dir", dir},
	} {
		var viaMenu, viaCLI bytes.Buffer
		rootCmd.SetOut(&viaMenu)
		resetWorkerFlags()
		require.NoError(t, runSubcommand(args...), args)

		rootCmd.SetOut(&viaCLI)
		resetWorkerFlags()
		rootCmd.SetArgs(args)
		require.NoError(t, rootCmd.Execute(), args)
		rootCmd.SetOut(nil)
		assert.Equal(t, viaCLI.String(), viaMenu.String(), "o menu e a linha de comando imprimem o mesmo: %v", args)
	}
}

func TestMenu_SettingsModelo(t *testing.T) {
	dir := pipelineDir(t, func(c *config.ForgeConfig) {
		p := c.CLIProfiles[config.CLIClaude]
		p.Args = []string{"-p", "{prompt}", "--agent", "{agent}", "-n", "{name}", config.MarkerPermissions} // perfil gravado sem marcadores
		c.CLIProfiles[config.CLIClaude] = p
	})
	p := &scripted{
		selects: map[string][]string{
			"Settings":           {valModelPrefix + config.SessionRoleBuilder, valEffortPrefix + config.SessionRoleBuilder, valBack},
			"Modelo do Builder":  {"sonnet"},
			"Esforço do Builder": {"low"},
		},
		confirms: []bool{true, true},
	}
	env, _, out := menuFor(t, dir, p, allFound())

	require.ErrorIs(t, env.settingsMenu(), errBack)

	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, "sonnet", cfg.Models[config.SessionRoleBuilder])
	assert.Equal(t, "low", cfg.Efforts[config.SessionRoleBuilder])
	assert.Empty(t, cfg.MissingModelMarkers(config.SessionRoleBuilder), "o menu incluiu os marcadores que faltavam")
	assert.Contains(t, out.String(), "Modelo do Builder: sonnet")
	assert.Contains(t, strings.Join(p.asked, "|"), "Incluir o marcador")
}

func TestMenu_SettingsModelo_PadraoDaCLIRemoveAEscolha(t *testing.T) {
	dir := pipelineDir(t, func(c *config.ForgeConfig) {
		c.Models = map[string]string{config.SessionRoleReviewer: "haiku"}
	})
	p := &scripted{selects: map[string][]string{
		"Settings":           {valModelPrefix + config.SessionRoleReviewer, valBack},
		"Modelo do Reviewer": {valDefaultCLI},
	}}
	env, _, _ := menuFor(t, dir, p, allFound())

	require.ErrorIs(t, env.settingsMenu(), errBack)

	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Empty(t, cfg.Models)
}
