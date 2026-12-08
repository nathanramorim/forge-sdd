package workspace

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// arvore cria arquivos (caminho relativo → conteúdo); caminho terminado em "/" vira pasta vazia.
func arvore(t *testing.T, raiz string, arquivos ...string) {
	t.Helper()
	for _, a := range arquivos {
		p := filepath.Join(raiz, filepath.FromSlash(a))
		if a[len(a)-1] == '/' {
			require.NoError(t, os.MkdirAll(p, 0o755))
			continue
		}
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte("x\n"), 0o644))
	}
}

func detectar(t *testing.T, raiz string) Deteccao {
	t.Helper()
	d, err := Detectar(raiz)
	require.NoError(t, err)
	return d
}

func TestDetectaUmProjeto(t *testing.T) {
	raiz := t.TempDir()
	arvore(t, raiz, ".git/HEAD", "go.mod", "package.json", "cmd/app/main.go", "internal/x/x.go")
	assert.Equal(t, Deteccao{Organizacao: UmProjeto, Projetos: []Projeto{{".", "go"}}}, detectar(t, raiz),
		"go tem prioridade sobre o package.json de apoio e pastas sem manifesto não são projetos")

	vazia := t.TempDir()
	assert.Equal(t, Deteccao{Organizacao: UmProjeto, Projetos: []Projeto{{Pasta: "."}}}, detectar(t, vazia))

	// negativo: um único manifesto numa subpasta não vira monorepo
	so := t.TempDir()
	arvore(t, so, "app/package.json")
	assert.Equal(t, Deteccao{Organizacao: UmProjeto, Projetos: []Projeto{{"app", "node"}}}, detectar(t, so))
}

func TestDetectaMonorepo(t *testing.T) {
	raiz := t.TempDir()
	arvore(t, raiz, ".git/HEAD", "README.md", "apps/web/package.json", "apps/api/go.mod", "libs/py/pyproject.toml", "docs/")
	assert.Equal(t, Deteccao{Organizacao: Monorepo, Projetos: []Projeto{
		{"apps/api", "go"}, {"apps/web", "node"}, {"libs/py", "python"},
	}}, detectar(t, raiz))

	comRaiz := t.TempDir()
	arvore(t, comRaiz, "go.mod", "web/package.json", "web/src/app/package.json")
	assert.Equal(t, Deteccao{Organizacao: Monorepo, Projetos: []Projeto{{".", "go"}, {"web", "node"}}}, detectar(t, comRaiz),
		"a busca não desce num projeto já achado")
}

func TestDetectaVariosRepositorios(t *testing.T) {
	raiz := t.TempDir()
	arvore(t, raiz, "web/.git/HEAD", "web/package.json", "api/.git/HEAD", "api/go.mod", "infra/.git", "notas/")
	assert.Equal(t, Deteccao{Organizacao: VariosRepositorios, Projetos: []Projeto{
		{"api", "go"}, {"infra", ""}, {"web", "node"},
	}}, detectar(t, raiz), "`.git` como arquivo (worktree ou submódulo) também é repositório próprio")

	// negativo: `.git` que é link simbólico não faz da pasta um repositório
	sem := t.TempDir()
	alvo := t.TempDir()
	arvore(t, sem, "a/", "b/")
	arvore(t, alvo, ".git/")
	require.NoError(t, os.Symlink(filepath.Join(alvo, ".git"), filepath.Join(sem, "a", ".git")))
	assert.Equal(t, UmProjeto, detectar(t, sem).Organizacao)
}

func TestDetectaDotnetPorCsproj(t *testing.T) {
	raiz := t.TempDir()
	arvore(t, raiz, "Loja.sln", "src/Loja.Api/Loja.Api.CSPROJ", "src/Loja.Web/Loja.Web.csproj")
	assert.Equal(t, Deteccao{Organizacao: Monorepo, Projetos: []Projeto{
		{".", "dotnet"}, {"src/Loja.Api", "dotnet"}, {"src/Loja.Web", "dotnet"},
	}}, detectar(t, raiz))

	// negativo: código-fonte .cs e um .csproj que é pasta não são manifesto
	nao := t.TempDir()
	arvore(t, nao, "Program.cs", "Falso.csproj/")
	assert.Equal(t, Deteccao{Organizacao: UmProjeto, Projetos: []Projeto{{Pasta: "."}}}, detectar(t, nao))
}

func TestIgnoraNodeModulesEOcultas(t *testing.T) {
	raiz := t.TempDir()
	arvore(t, raiz, "package.json", "node_modules/lib/package.json", "vendor/mod/go.mod",
		".cache/x/go.mod", ".git/modules/go.mod", "src/node_modules/package.json")
	assert.Equal(t, Deteccao{Organizacao: UmProjeto, Projetos: []Projeto{{".", "node"}}}, detectar(t, raiz))
}

func TestNaoSaiDaPasta(t *testing.T) {
	fora := t.TempDir()
	arvore(t, fora, "api/.git/HEAD", "api/go.mod", "web/package.json")
	raiz := t.TempDir()
	arvore(t, raiz, "go.mod")
	require.NoError(t, os.Symlink(filepath.Join(fora, "api"), filepath.Join(raiz, "api")))
	require.NoError(t, os.Symlink(fora, filepath.Join(raiz, "tudo")))
	require.NoError(t, os.Symlink(filepath.Join(fora, "web", "package.json"), filepath.Join(raiz, "package.json")))
	assert.Equal(t, Deteccao{Organizacao: UmProjeto, Projetos: []Projeto{{".", "go"}}}, detectar(t, raiz),
		"link simbólico para fora nunca é seguido, nem como pasta nem como manifesto")

	subs, err := Subprojetos(raiz)
	require.NoError(t, err)
	assert.Empty(t, subs, "link simbólico nunca é subprojeto")

	_, err = Detectar(filepath.Join(raiz, "go.mod"))
	assert.Error(t, err, "arquivo não é pasta")
	_, err = Detectar(filepath.Join(raiz, "nao-existe"))
	assert.Error(t, err)
	_, err = Detectar("  ")
	assert.Error(t, err)
}

func TestLimiteDeDoisNiveis(t *testing.T) {
	raiz := t.TempDir()
	arvore(t, raiz, "a/b/go.mod", "a/c/package.json", "x/y/z/go.mod", "p/q/r/.git/HEAD")
	assert.Equal(t, Deteccao{Organizacao: Monorepo, Projetos: []Projeto{{"a/b", "go"}, {"a/c", "node"}}}, detectar(t, raiz),
		"manifesto e `.git` no terceiro nível ficam de fora")
}

// retrato guarda caminho, modo, tamanho e data de cada entrada, sem seguir link simbólico.
func retrato(t *testing.T, raiz string) map[string]string {
	t.Helper()
	out := map[string]string{}
	require.NoError(t, filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		out[p] = fmt.Sprint(fi.Mode(), fi.ModTime(), fi.Size())
		return nil
	}))
	return out
}

func TestDeteccaoNuncaImpoe(t *testing.T) {
	raiz := t.TempDir()
	arvore(t, raiz, "web/.git/HEAD", "web/package.json", "api/.git/HEAD", "api/go.mod")
	antes := retrato(t, raiz)
	require.NoError(t, os.Chmod(raiz, 0o555))
	t.Cleanup(func() { _ = os.Chmod(raiz, 0o755) })

	primeira := detectar(t, raiz)
	assert.Equal(t, primeira, detectar(t, raiz), "a mesma pasta dá a mesma sugestão")
	require.NoError(t, os.Chmod(raiz, 0o755))
	assert.Equal(t, antes, retrato(t, raiz), "Detectar não grava, não cria .sddrc nem muda nada")
	assert.NoFileExists(t, filepath.Join(raiz, "sdd", ".sddrc"))

	// a sugestão é só um valor: quem chama pode descartá-la sem efeito no disco
	primeira.Organizacao = UmProjeto
	assert.Equal(t, VariosRepositorios, detectar(t, raiz).Organizacao)
}

func TestManifestos(t *testing.T) {
	for _, nome := range []string{"go.mod", "Cargo.toml", "requirements.txt", "requirements-dev.txt", "App.csproj", "Loja.SLN", "bun.lock", "Pipfile"} {
		assert.True(t, EhManifesto(nome), nome)
	}
	for _, nome := range []string{"main.go", "requirements.in.txt", "package.json.bak", "Program.cs", "csproj", ""} {
		assert.False(t, EhManifesto(nome), nome)
	}
	ling, ok := LinguagemDoManifesto("Loja.sln")
	assert.True(t, ok)
	assert.Equal(t, "dotnet", ling)

	copia := Manifestos()
	copia[0] = Manifesto{Padrao: "x"}
	assert.Equal(t, "go.mod", Manifestos()[0].Padrao, "Manifestos devolve cópia")
}
