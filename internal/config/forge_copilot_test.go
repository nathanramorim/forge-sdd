package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Perfil copilot (131-03): flags do @github/copilot 1.0.121, papel delegado sem instruções (D9).

const copilotLegacyJSON = `{"cli":"copilot","cli_profiles":{"copilot":{"command":"copilot",` +
	`"args":["-p","{prompt}","-n","{name}","--no-ask-user","{permissions}"],` +
	`"interactive_args":["-i","{prompt}","-n","{name}"],"reset_command":"/clear"}}}`

func writeForgeJSON(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".forge", "config"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".forge", "config", "forge.json"), []byte(content), 0o644))
	return dir
}

func TestPerfilCopilotDelegadoSemInstrucoes(t *testing.T) {
	p := defaultProfiles()[CLICopilot]
	assert.Contains(t, p.Args, "--no-custom-instructions", "o worker é papel delegado")
	assert.NotContains(t, p.InteractiveArgs, "--no-custom-instructions", "a sessão do dono carrega as instruções")
	assert.Equal(t, []string{"--no-custom-instructions"}, DelegatedArgs(CLICopilot))
	for _, cli := range []string{CLIClaude, CLIGemini, CLICodex, CLIAgy, "", "desconhecida"} {
		assert.Empty(t, DelegatedArgs(cli), "só o copilot tem argumento delegado: %q", cli)
	}
	for _, a := range DelegatedArgs(CLICopilot) {
		assert.Contains(t, p.Args, a, "Args parte da mesma tabela")
	}
}

func TestPerfilCopilotSaidaJSON(t *testing.T) {
	args := defaultProfiles()[CLICopilot].Args
	i := slices.Index(args, "--output-format")
	require.GreaterOrEqual(t, i, 0, "D5: saída estruturada")
	require.Less(t, i+1, len(args))
	assert.Equal(t, "json", args[i+1])
	assert.NotContains(t, args, "-s", "D5: sem -s, as estatísticas de uso ficam")
	assert.NotContains(t, args, "--silent")
	assert.Equal(t, []string{"-p", "{prompt}", "-n", "{name}", "--no-ask-user"}, args[:5])
}

func TestPerfilCopilotSemAgenteAntesDoTeste(t *testing.T) {
	p := defaultProfiles()[CLICopilot]
	assert.NotContains(t, p.Args, "--agent", "D4: --agent só depois da 131-05")
	assert.NotContains(t, p.Args, "{agent}")
	assert.NotContains(t, p.InteractiveArgs, "--agent")
	assert.Equal(t, "/clear", p.ResetCommand, "ADR-0008 D-5")
}

func TestCopilotModeloEEsforco(t *testing.T) {
	flags, ok := FlagsForCommand("copilot")
	require.True(t, ok, "D6: o copilot aceita modelo e esforço")
	assert.Equal(t, "--model", flags.Model)
	assert.Equal(t, "--effort", flags.Effort)
	assert.Equal(t, []string{"low", "medium", "high", "xhigh", "max"}, flags.Efforts)
	assert.Empty(t, ModelPresets("copilot"), "D6: sem sugestão de nomes de modelo")

	cfg := DefaultForgeConfig()
	cfg.CLI = CLICopilot
	cfg.Models = map[string]string{SessionRoleBuilder: "auto"}
	cfg.Efforts = map[string]string{SessionRoleBuilder: "xhigh"}
	require.NoError(t, cfg.Validate())
	model, effort := cfg.SessionModelArgs(SessionRoleBuilder)
	assert.Equal(t, []string{"--model", "auto"}, model)
	assert.Equal(t, []string{"--effort", "xhigh"}, effort)
	assert.Empty(t, cfg.MissingModelMarkers(SessionRoleBuilder), "o perfil padrão tem os marcadores")

	// negativo: esforço fora da lista da CLI é recusado
	cfg.Efforts = map[string]string{SessionRoleBuilder: "turbo"}
	assert.ErrorContains(t, cfg.Validate(), "fora da lista")
}

func TestCopilotSemEscolhaArgvIgual(t *testing.T) {
	cfg := DefaultForgeConfig()
	cfg.CLI = CLICopilot
	model, effort := cfg.SessionModelArgs(SessionRoleBuilder)
	assert.Empty(t, model, "ADR-0014 D-5: sem escolha, nenhum argumento de modelo")
	assert.Empty(t, effort, "ADR-0014 D-5: sem escolha, nenhum argumento de esforço")
	p := defaultProfiles()[CLICopilot]
	for _, args := range [][]string{p.Args, p.InteractiveArgs} {
		assert.Contains(t, args, MarkerModel)
		assert.Contains(t, args, MarkerEffort)
	}
}

func TestMigraPerfilCopilotPadraoAntigo(t *testing.T) {
	dir := writeForgeJSON(t, copilotLegacyJSON)
	cfg, found, err := LoadForgeConfig(dir)
	require.NoError(t, err)
	require.True(t, found)
	def := defaultProfiles()[CLICopilot]
	assert.Equal(t, def.Args, cfg.CLIProfiles[CLICopilot].Args)
	assert.Equal(t, def.InteractiveArgs, cfg.CLIProfiles[CLICopilot].InteractiveArgs)

	// persiste: a próxima leitura já vem do disco migrado
	again, _, err := LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, def.Args, again.CLIProfiles[CLICopilot].Args)
	data, err := os.ReadFile(filepath.Join(dir, ".forge", "config", "forge.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "--no-custom-instructions")

	// MigrateLegacyProfiles (forge update) passa pelo mesmo caminho
	dir2 := writeForgeJSON(t, copilotLegacyJSON)
	ok, err := MigrateLegacyProfiles(dir2)
	require.NoError(t, err)
	require.True(t, ok)
	data, err = os.ReadFile(filepath.Join(dir2, ".forge", "config", "forge.json"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "--output-format")
}

func TestPreservaPerfilCopilotEditado(t *testing.T) {
	edited := `{"cli":"copilot","cli_profiles":{"copilot":{"command":"copilot",` +
		`"args":["-p","{prompt}","-n","{name}","--no-ask-user","--log-dir","/tmp/x","{permissions}"],` +
		`"interactive_args":["-i","{prompt}","-n","{name}","--banner"],"reset_command":"/clear"}}}`
	dir := writeForgeJSON(t, edited)
	before, err := os.ReadFile(filepath.Join(dir, ".forge", "config", "forge.json"))
	require.NoError(t, err)

	cfg, _, err := LoadForgeConfig(dir)
	require.NoError(t, err)
	p := cfg.CLIProfiles[CLICopilot]
	assert.Equal(t, []string{"-p", "{prompt}", "-n", "{name}", "--no-ask-user", "--log-dir", "/tmp/x", MarkerPermissions}, p.Args, "o editado não é sobrescrito")
	assert.Equal(t, []string{"-i", "{prompt}", "-n", "{name}", "--banner"}, p.InteractiveArgs)
	assert.False(t, cfg.ProfileHasDelegatedArgs(CLICopilot), "o preflight avisa este perfil")

	after, err := os.ReadFile(filepath.Join(dir, ".forge", "config", "forge.json"))
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after), "nada é regravado")

	// campo a campo: args editado fica, interactive_args idêntico ao antigo migra
	mixed := `{"cli":"copilot","cli_profiles":{"copilot":{"command":"copilot",` +
		`"args":["-p","{prompt}","--no-ask-user","{permissions}"],` +
		`"interactive_args":["-i","{prompt}","-n","{name}"],"reset_command":"/clear"}}}`
	cfg, _, err = LoadForgeConfig(writeForgeJSON(t, mixed))
	require.NoError(t, err)
	assert.Equal(t, []string{"-p", "{prompt}", "--no-ask-user", MarkerPermissions}, cfg.CLIProfiles[CLICopilot].Args)
	assert.Equal(t, defaultProfiles()[CLICopilot].InteractiveArgs, cfg.CLIProfiles[CLICopilot].InteractiveArgs)
}

func TestProfileHasDelegatedArgs(t *testing.T) {
	cfg := DefaultForgeConfig()
	for _, cli := range append(OfferedCLIs(), CLIAgy) {
		assert.True(t, cfg.ProfileHasDelegatedArgs(cli), "perfil padrão de %s não gera aviso", cli)
	}
	assert.True(t, cfg.ProfileHasDelegatedArgs("sem-perfil"))
}
