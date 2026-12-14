package scaffold

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/workspace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// arvoreOrg cria arquivos (caminho relativo → conteúdo "x").
func arvoreOrg(t *testing.T, raiz string, arquivos ...string) {
	t.Helper()
	for _, a := range arquivos {
		p := filepath.Join(raiz, filepath.FromSlash(a))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte("x\n"), 0o644))
	}
}

// fotografia guarda caminho, modo e sha256 de tudo o que existe sob dir (inclusive o .git).
func fotografia(t *testing.T, dir string) map[string]string {
	t.Helper()
	fotos := map[string]string{}
	require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		valor := info.Mode().String()
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			soma := sha256.Sum256(data)
			valor += " " + hex.EncodeToString(soma[:])
		}
		fotos[p] = valor
		return nil
	}))
	return fotos
}

func cfgDetectada(t *testing.T, dir string, agentes ...string) config.Config {
	t.Helper()
	cfg := config.Defaults()
	cfg.Project = "org"
	cfg.Agents = agentes
	d, err := workspace.Detectar(dir)
	require.NoError(t, err)
	cfg.AplicarDeteccao(d)
	return cfg
}

func TestMonorepoListaProjetosNoStackMd(t *testing.T) {
	dir := t.TempDir()
	arvoreOrg(t, dir, "apps/api/go.mod", "apps/web/package.json", "docs/requirements.txt")
	cfg := cfgDetectada(t, dir, config.AgentClaude)
	require.Equal(t, "monorepo", cfg.Organizacao)

	_, err := Run(cfg, dir)
	require.NoError(t, err)

	stack, err := os.ReadFile(filepath.Join(dir, "sdd/spec/stack.md"))
	require.NoError(t, err)
	texto := string(stack)
	assert.Contains(t, texto, "## Projetos")
	assert.Contains(t, texto, "A pasta `sdd/` fica só na raiz")
	assert.Contains(t, texto, "| `apps/api` | go |")
	assert.Contains(t, texto, "| `apps/web` | node |")
	assert.Contains(t, texto, "| `docs` | python |")
	assert.NotContains(t, texto, "## Repositórios")
	for _, p := range []string{"apps/api", "apps/web", "docs"} {
		assert.NoDirExists(t, filepath.Join(dir, p, "sdd"), "monorepo tem uma sdd/ só, na raiz")
	}

	rc, err := config.ReadSddrc(dir)
	require.NoError(t, err)
	assert.Equal(t, "monorepo", rc.Organizacao)
	assert.Equal(t, []config.Projeto{{Pasta: "apps/api", Linguagem: "go"}, {Pasta: "apps/web", Linguagem: "node"}, {Pasta: "docs", Linguagem: "python"}}, rc.Projetos)

	// Sem organização (projeto antigo ou o golden), o stack.md segue igual ao de antes.
	semOrg := t.TempDir()
	cfg.Organizacao, cfg.Projetos = "", nil
	_, err = Run(cfg, semOrg)
	require.NoError(t, err)
	antigo, err := os.ReadFile(filepath.Join(semOrg, "sdd/spec/stack.md"))
	require.NoError(t, err)
	assert.NotContains(t, string(antigo), "## Projetos")
	rcAntigo, err := os.ReadFile(filepath.Join(semOrg, "sdd/.sddrc"))
	require.NoError(t, err)
	assert.NotContains(t, string(rcAntigo), "organizacao")
}

func TestNaoGravaDentroDosRepositoriosFilhos(t *testing.T) {
	dir := t.TempDir()
	// Dois repositórios filhos detectáveis e um repositório na pasta .claude, onde o scaffold do
	// Claude gravaria: nada pode ser criado nem alterado dentro de nenhum deles.
	arvoreOrg(t, dir, "api/.git/HEAD", "api/go.mod", "web/.git/HEAD", "web/package.json", ".claude/.git/HEAD", ".claude/notas.md")
	cfg := cfgDetectada(t, dir, config.AgentClaude, config.AgentCopilot)
	require.Equal(t, "varios-repositorios", cfg.Organizacao)

	filhos := []string{filepath.Join(dir, "api"), filepath.Join(dir, "web"), filepath.Join(dir, ".claude")}
	antes := map[string]map[string]string{}
	for _, f := range filhos {
		antes[f] = fotografia(t, f)
	}

	_, err := Run(cfg, dir)
	require.NoError(t, err, "a instalação na pasta de cima segue; só os destinos nos filhos são recusados")
	_, err = GitInitComFilhos(dir, cfg)
	require.NoError(t, err)
	assert.DirExists(t, filepath.Join(dir, ".git"), "git init só na pasta de cima")

	for _, f := range filhos {
		assert.Equal(t, antes[f], fotografia(t, f), "nada criado ou alterado dentro de %s", f)
	}
	assert.FileExists(t, filepath.Join(dir, "sdd/.sddrc"), "o forge fica na pasta de cima")

	// A regra vive no scaffold (ARQ-10): qualquer gravação segura recusa destino num filho.
	err = WriteFileSafe(dir, filepath.Join(dir, "api", "sdd", ".sddrc"), []byte("{}"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "outro repositório git")
	assert.NoDirExists(t, filepath.Join(dir, "api", "sdd"))

	// Instalar skill a partir da pasta de cima: em vários repositórios o filho nunca é destino,
	// mesmo que tenha o próprio sdd/.sddrc (restrição da decisão 3 da ADR-0025).
	arvoreOrg(t, dir, "web/sdd/.sddrc")
	destinos, err := ListarDestinosInstalacao(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{dir}, destinos)
	_, err = InstalarSkill(dir, filepath.Join(dir, "web"), "minha-skill", map[string][]byte{"SKILL.md": []byte("x")})
	require.Error(t, err)
	assert.NoDirExists(t, filepath.Join(dir, "web", ".agents"))
}

func TestGitignoreDosFilhosPreservaOQueExiste(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("node_modules/\n/api/"), 0o644))
	novas, err := acrescentarFilhosNoGitignore(dir, []string{"api", "web", "a*b"})
	require.NoError(t, err)
	assert.Equal(t, []string{"/web/", `/a\*b/`}, novas, "não repete entrada e escapa curinga")
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	require.NoError(t, err)
	assert.Contains(t, string(data), "node_modules/\n/api/\n")

	novas, err = acrescentarFilhosNoGitignore(dir, []string{"api", "web"})
	require.NoError(t, err)
	assert.Empty(t, novas, "rodar de novo não muda nada")

	cfg := config.Config{Organizacao: "varios-repositorios"}
	assert.True(t, PrecisaGitInit(cfg, t.TempDir()))
	require.NoError(t, os.Mkdir(filepath.Join(dir, ".git"), 0o755))
	assert.False(t, PrecisaGitInit(cfg, dir), "pasta de cima que já é repositório não recebe git init")
	assert.False(t, PrecisaGitInit(config.Config{Organizacao: "monorepo"}, t.TempDir()))
}
