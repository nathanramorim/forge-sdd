package pipeline

import (
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 131-03: só a sessão do dono carrega as instruções do projeto (D9); dicas de login e instalação (D8).

func TestCopilotSessaoDoDonoComInstrucoes(t *testing.T) {
	flag := strings.Join(config.DelegatedArgs(config.CLICopilot), " ")
	require.NotEmpty(t, flag)
	cfg := config.DefaultForgeConfig()
	cfg.CLI = config.CLICopilot
	cfg.SessionMode = config.SessionModeLive

	dono, err := interactiveLineForRole(false, cfg, config.SessionRoleDiscovery, SessionDiscovery, "lider")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(dono, "copilot -i "), dono)
	assert.NotContains(t, dono, flag, "a sessão do dono carrega as instruções do projeto")

	for _, role := range []string{config.SessionRoleBuilder, config.SessionRoleReviewer} {
		line, err := interactiveLineForRole(false, cfg, role, "forge-"+role, role)
		require.NoError(t, err, role)
		assert.Contains(t, line, flag, "sessão de papel do modo live é delegada: %s", role)
		assert.Equal(t, 1, strings.Count(line, flag), role)
	}

	// No plano tmux do modo live, os painéis de Builder e Reviewer saem com a flag e o da Discovery sem.
	plan, err := BuildTmuxPlan(lenv("linux", map[string]bool{"tmux": true}, nil), cfg, false)
	require.NoError(t, err)
	c := semAmbiente(plan.Create)
	assert.Contains(t, c[4][7], flag)
	assert.Contains(t, c[5][7], flag)

	// Outra CLI não ganha argumento delegado.
	cfg.CLI = config.CLIClaude
	line, err := interactiveLineForRole(false, cfg, config.SessionRoleBuilder, "forge-builder", "builder")
	require.NoError(t, err)
	assert.NotContains(t, line, flag)
}

func TestPreflightAvisaPerfilCopilotEditado(t *testing.T) {
	cfg := config.DefaultForgeConfig()
	cfg.CLI = config.CLICopilot
	env := penv([]string{"copilot"}, ".github/copilot-instructions.md")

	// Conforme: o perfil padrão não gera aviso.
	assert.Empty(t, AvisosPerfilDelegado(cfg))
	for _, it := range Preflight("/proj", cfg, env) {
		assert.NotContains(t, it.Message, "foi editado", "%+v", it)
	}

	// Negativo: perfil editado sem DelegatedArgs avisa nos papéis delegados, não na Discovery.
	p := cfg.CLIProfiles[config.CLICopilot]
	p.Args = []string{"-p", "{prompt}", "-n", "{name}", "--no-ask-user", config.MarkerPermissions}
	cfg.CLIProfiles[config.CLICopilot] = p
	avisos := AvisosPerfilDelegado(cfg)
	require.Len(t, avisos, 2, FormatPreflight(avisos))
	for i, role := range []string{config.SessionRoleBuilder, config.SessionRoleReviewer} {
		assert.Equal(t, role, avisos[i].Session)
		assert.Equal(t, LevelWarn, avisos[i].Level)
		assert.Contains(t, avisos[i].Message, "--no-custom-instructions")
		assert.Contains(t, avisos[i].Action, "cli_profiles.copilot.args")
	}
	items := Preflight("/proj", cfg, env)
	assert.False(t, PreflightBlocked(items), "o aviso não bloqueia")
	assert.Contains(t, FormatPreflight(items), FormatPreflight(avisos), "o menu mostra o mesmo aviso")

	// Só o Builder com copilot editado: só ele é avisado.
	cfg.CLI = config.CLIClaude
	cfg.Sessions = map[string]string{config.SessionRoleBuilder: config.CLICopilot}
	avisos = AvisosPerfilDelegado(cfg)
	require.Len(t, avisos, 1)
	assert.Equal(t, config.SessionRoleBuilder, avisos[0].Session)

	// Discovery com copilot editado não avisa: é a sessão do dono.
	cfg.Sessions = map[string]string{config.SessionRoleDiscovery: config.CLICopilot}
	assert.Empty(t, AvisosPerfilDelegado(cfg))
}

func TestHintCopilotLogin(t *testing.T) {
	h := HintForCLI(config.CLICopilot)
	assert.Contains(t, h, "copilot login")
	assert.Contains(t, h, "COPILOT_GITHUB_TOKEN")
	assert.Contains(t, h, "Copilot Requests")
	assert.NotContains(t, h, "gh auth login", "o login do gh não autentica o Copilot CLI")
}

func TestPreflightCopilotNode22(t *testing.T) {
	cfg := config.DefaultForgeConfig()
	cfg.CLI = config.CLICopilot
	items := Preflight("/proj", cfg, penv(nil, ".github/copilot-instructions.md"))
	it := findItem(items, config.SessionRoleDiscovery, LevelBlock)
	require.NotNil(t, it, FormatPreflight(items))
	assert.Contains(t, it.Action, "npm install -g @github/copilot")
	assert.Contains(t, it.Action, "Node.js 22+")
	// negativo: a dica das outras CLIs não cita o Node 22
	cfg.CLI = config.CLICodex
	items = Preflight("/proj", cfg, penv(nil, "AGENTS.md"))
	it = findItem(items, config.SessionRoleDiscovery, LevelBlock)
	require.NotNil(t, it)
	assert.NotContains(t, it.Action, "Node.js 22+")
}
