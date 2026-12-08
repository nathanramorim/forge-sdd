package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/scaffold"
	"github.com/forge-sdd/cli/internal/survey"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// trocarTelasDoInit troca as telas do init interativo durante o teste e restaura no fim.
func trocarTelasDoInit(t *testing.T, perguntar func(config.Config) (config.Config, error), confirmar func(survey.Resumo) (bool, error)) {
	t.Helper()
	antesP, antesC := perguntarInit, confirmarResumo
	perguntarInit, confirmarResumo = perguntar, confirmar
	zerarFlagsDoInit()
	t.Cleanup(func() {
		perguntarInit, confirmarResumo = antesP, antesC
		zerarFlagsDoInit()
	})
}

// zerarFlagsDoInit volta as flags do init ao padrão e desmarca Changed (o initCmd é global).
func zerarFlagsDoInit() {
	initCmd.Flags().VisitAll(func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	})
}

func respostas(stack string, agentes ...string) func(config.Config) (config.Config, error) {
	return func(base config.Config) (config.Config, error) {
		base.Stack = stack
		base.Agents = agentes
		return base, nil
	}
}

func arquivosEm(t *testing.T, dir string) []string {
	t.Helper()
	var achados []string
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != dir {
			achados = append(achados, p)
		}
		return nil
	})
	require.NoError(t, err)
	return achados
}

func TestInitResumoAntesDeGravar(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "loja")
	require.NoError(t, os.Mkdir(dir, 0o755))
	var visto survey.Resumo
	var base config.Config
	trocarTelasDoInit(t,
		func(b config.Config) (config.Config, error) {
			base = b
			return respostas("python", config.AgentClaude)(b)
		},
		func(r survey.Resumo) (bool, error) {
			assert.Empty(t, arquivosEm(t, dir), "nada é gravado antes do resumo")
			visto = r
			return true, nil
		})

	out, err := runRoot(t, "init", dir, "--lang", "en", "--no-telemetry")
	require.NoError(t, err)

	assert.Equal(t, "loja", base.Project, "o nome vem da pasta")
	assert.Equal(t, "en", base.Lang, "--lang segue valendo no modo interativo")
	assert.False(t, base.Telemetry, "--no-telemetry segue valendo no modo interativo")
	assert.Equal(t, "loja", visto.Projeto)
	assert.Equal(t, "python", visto.Linguagem)
	assert.Equal(t, []string{config.AgentClaude}, visto.Assistentes)
	assert.Positive(t, visto.Criar, "o resumo mostra o plano do --dry-run")
	assert.Zero(t, visto.Atualizar)

	planCfg := config.Defaults()
	planCfg.Project, planCfg.Stack, planCfg.Agents, planCfg.Lang, planCfg.Telemetry = "loja", "python", []string{config.AgentClaude}, "en", false
	planCfg.DryRun = true
	dryRun, err := scaffold.Run(planCfg, filepath.Join(t.TempDir(), "vazio"))
	require.NoError(t, err)
	assert.Equal(t, len(dryRun), visto.Criar+visto.Manter, "o resumo conta os mesmos arquivos do --dry-run")

	assert.FileExists(t, filepath.Join(dir, "sdd/.sddrc"), "Instalar grava")
	rc, err := config.ReadSddrc(dir)
	require.NoError(t, err)
	assert.Equal(t, "en", rc.Lang)
	assert.Equal(t, []string{config.AgentClaude}, rc.Agents)
	assert.Contains(t, out, "Próximo passo: abra o seu assistente de IA na pasta "+dir+" e rode /constitution.")
	assert.NotContains(t, out, "Comandos SDD disponíveis", "o fim interativo tem um único próximo passo")
}

func TestInitCancelarNoResumoNaoGrava(t *testing.T) {
	raiz := t.TempDir()
	dir := filepath.Join(raiz, "app")
	require.NoError(t, os.Mkdir(dir, 0o755))
	chamado := false
	trocarTelasDoInit(t, respostas("go", config.AgentCopilot), func(survey.Resumo) (bool, error) {
		chamado = true
		return false, nil
	})

	out, err := runRoot(t, "init", dir)
	require.NoError(t, err)
	assert.True(t, chamado, "o resumo foi mostrado")
	assert.Empty(t, arquivosEm(t, dir), "Cancelar no resumo não grava nada")
	assert.Contains(t, out, "Nada foi gravado.")

	// Sem diretório (caso B), Cancelar nem cria a subpasta do projeto.
	wd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(raiz))
	t.Cleanup(func() { _ = os.Chdir(wd) })
	_, err = runRoot(t, "init", "--name", "novo")
	require.NoError(t, err)
	assert.NoDirExists(t, filepath.Join(raiz, "novo"), "Cancelar não cria a pasta do projeto")
}

func TestInitYesSemPerguntas(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "auto")
	require.NoError(t, os.Mkdir(dir, 0o755))
	trocarTelasDoInit(t,
		func(config.Config) (config.Config, error) {
			t.Fatal("--yes não abre o assistente")
			return config.Config{}, nil
		},
		func(survey.Resumo) (bool, error) {
			t.Fatal("--yes não mostra o resumo")
			return false, nil
		})

	_, err := runRoot(t, "init", dir, "--yes")
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(dir, "sdd/.sddrc"))
}
