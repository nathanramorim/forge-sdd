package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/survey"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pastaOrg cria arquivos (caminho relativo → "x") numa pasta nova dentro de t.TempDir().
func pastaOrg(t *testing.T, nome string, arquivos ...string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), nome)
	require.NoError(t, os.Mkdir(dir, 0o755))
	for _, a := range arquivos {
		p := filepath.Join(dir, filepath.FromSlash(a))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte("x\n"), 0o644))
	}
	return dir
}

// trocarGitInit troca a pergunta do git init durante o teste e conta quantas vezes ela apareceu.
func trocarGitInit(t *testing.T, resposta bool) *int {
	t.Helper()
	antes := perguntarGitInit
	vezes := 0
	perguntarGitInit = func() (bool, error) {
		vezes++
		return resposta, nil
	}
	t.Cleanup(func() { perguntarGitInit = antes })
	return &vezes
}

func TestInitPerguntaOrganizacaoComDetectado(t *testing.T) {
	dir := pastaOrg(t, "loja", "apps/api/go.mod", "apps/web/package.json")
	var base config.Config
	var visto survey.Resumo
	trocarTelasDoInit(t,
		func(b config.Config) (config.Config, error) {
			base = b
			return respostas("go", config.AgentClaude)(b)
		},
		func(r survey.Resumo) (bool, error) {
			visto = r
			return true, nil
		})
	trocarGitInit(t, false)

	_, err := runRoot(t, "init", dir)
	require.NoError(t, err)
	assert.Equal(t, "monorepo", base.Organizacao, "o assistente recebe a organização detectada já marcada")
	assert.Equal(t, []config.Projeto{{Pasta: "apps/api", Linguagem: "go"}, {Pasta: "apps/web", Linguagem: "node"}}, base.Projetos)
	assert.Equal(t, "monorepo", visto.Organizacao, "o resumo mostra a organização")
	assert.Equal(t, base.Projetos, visto.Projetos, "o resumo lista os projetos")
	assert.Contains(t, visto.Texto(), "Projetos achados: apps/api (Go), apps/web (Node.js / TypeScript)")

	// A pessoa troca a detecção: vale a escolha dela.
	outro := pastaOrg(t, "outro", "apps/api/go.mod", "apps/web/package.json")
	trocarTelasDoInit(t, func(b config.Config) (config.Config, error) {
		b.Organizacao = "um-projeto"
		return respostas("go", config.AgentClaude)(b)
	}, func(survey.Resumo) (bool, error) { return true, nil })
	_, err = runRoot(t, "init", outro)
	require.NoError(t, err)
	rc, err := config.ReadSddrc(outro)
	require.NoError(t, err)
	assert.Equal(t, "um-projeto", rc.Organizacao)

	// Com --yes, vale a detecção, sem perguntar nada.
	auto := pastaOrg(t, "auto", "apps/api/go.mod", "apps/web/package.json")
	trocarTelasDoInit(t,
		func(config.Config) (config.Config, error) {
			t.Fatal("--yes não abre o assistente")
			return config.Config{}, nil
		},
		func(survey.Resumo) (bool, error) {
			t.Fatal("--yes não mostra o resumo")
			return false, nil
		})
	_, err = runRoot(t, "init", auto, "--yes")
	require.NoError(t, err)
	rc, err = config.ReadSddrc(auto)
	require.NoError(t, err)
	assert.Equal(t, "monorepo", rc.Organizacao)
	assert.Len(t, rc.Projetos, 2)
}

func TestVariosRepositoriosInstalaNaPastaDeCima(t *testing.T) {
	dir := pastaOrg(t, "empresa", "api/.git/HEAD", "api/go.mod", "web/.git/HEAD", "web/package.json")
	require.NoError(t, os.Mkdir(filepath.Join(dir, ".git"), 0o755))
	trocarTelasDoInit(t, func(config.Config) (config.Config, error) {
		t.Fatal("--yes não abre o assistente")
		return config.Config{}, nil
	}, func(survey.Resumo) (bool, error) { return false, nil })
	vezes := trocarGitInit(t, true)

	_, err := runRoot(t, "init", dir, "--yes", "--agent", "claude")
	require.NoError(t, err)
	assert.Zero(t, *vezes, "a pasta de cima já é repositório: nada de git init")

	rc, err := config.ReadSddrc(dir)
	require.NoError(t, err)
	assert.Equal(t, "varios-repositorios", rc.Organizacao)
	assert.Equal(t, []config.Projeto{{Pasta: "api", Linguagem: "go"}, {Pasta: "web", Linguagem: "node"}}, rc.Projetos)

	stack, err := os.ReadFile(filepath.Join(dir, "sdd/spec/stack.md"))
	require.NoError(t, err)
	assert.Contains(t, string(stack), "## Repositórios")
	assert.Contains(t, string(stack), "| `api` | go |")
	assert.Contains(t, string(stack), "| `web` | node |")
	for _, filho := range []string{"api", "web"} {
		entradas, err := os.ReadDir(filepath.Join(dir, filho))
		require.NoError(t, err)
		var nomes []string
		for _, e := range entradas {
			nomes = append(nomes, e.Name())
		}
		assert.ElementsMatch(t, []string{".git", map[string]string{"api": "go.mod", "web": "package.json"}[filho]}, nomes, "nada novo dentro de %s", filho)
	}
	assert.NoFileExists(t, filepath.Join(dir, ".gitignore"), "sem git init, o .gitignore não é tocado")
}

func TestPastaDeCimaSemGitOfereceGitInit(t *testing.T) {
	dir := pastaOrg(t, "empresa", "api/.git/HEAD", "api/go.mod", "web/.git/HEAD", "web/package.json")
	var visto survey.Resumo
	trocarTelasDoInit(t, respostas("go", config.AgentCopilot), func(r survey.Resumo) (bool, error) {
		visto = r
		assert.NoDirExists(t, filepath.Join(dir, ".git"), "o git init só roda depois do Instalar")
		return true, nil
	})
	vezes := trocarGitInit(t, true)

	_, err := runRoot(t, "init", dir)
	require.NoError(t, err)
	assert.Equal(t, 1, *vezes, "o assistente oferece o git init uma vez")
	assert.True(t, visto.GitInit, "o resumo avisa do git init")
	assert.DirExists(t, filepath.Join(dir, ".git"))
	ignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	require.NoError(t, err)
	assert.Contains(t, string(ignore), "/api/\n/web/\n", "cada repositório filho vai para o .gitignore")

	// Recusar o git init: segue sem git e sem .gitignore.
	semGit := pastaOrg(t, "sem-git", "api/.git/HEAD", "api/go.mod")
	trocarTelasDoInit(t, respostas("go", config.AgentCopilot), func(survey.Resumo) (bool, error) { return true, nil })
	vezes = trocarGitInit(t, false)
	_, err = runRoot(t, "init", semGit)
	require.NoError(t, err)
	assert.Equal(t, 1, *vezes)
	assert.NoDirExists(t, filepath.Join(semGit, ".git"))
	assert.NoFileExists(t, filepath.Join(semGit, ".gitignore"))
	assert.FileExists(t, filepath.Join(semGit, "sdd/.sddrc"))

	// Monorepo ou um projeto: nunca oferece.
	mono := pastaOrg(t, "mono", "apps/api/go.mod", "apps/web/package.json")
	trocarTelasDoInit(t, respostas("go", config.AgentCopilot), func(survey.Resumo) (bool, error) { return true, nil })
	vezes = trocarGitInit(t, true)
	_, err = runRoot(t, "init", mono)
	require.NoError(t, err)
	assert.Zero(t, *vezes)
	assert.NoDirExists(t, filepath.Join(mono, ".git"))
}
