package scaffold

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/eol"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	regraNovoRel     = ".agents/rules/sdd-fluxo-e-portao.novo.md"
	regraFrontendRel = ".agents/rules/sdd-frontend-e-ux.md"
)

// fixturesPublicadas: cada texto publicado, hoje diferente do template, que o update tem de
// reconhecer. Ao substituir um texto que saiu em tag, guarde aqui a cópia dele.
var fixturesPublicadas = map[string]string{
	"ef71a944-sdd-fluxo-e-portao.md": regraRel,
}

func fixturePublicada(t *testing.T, nome string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "regras-publicadas", nome))
	require.NoError(t, err)
	return eol.LF(b)
}

// projetoComRegra cria um projeto atual e troca a rule de fluxo pelo conteúdo dado.
func projetoComRegra(t *testing.T, conteudo []byte) (string, config.Config) {
	t.Helper()
	dir := t.TempDir()
	cfg := cfgInstrucao()
	_, err := Run(cfg, dir)
	require.NoError(t, err)
	escreverRel(t, dir, regraRel, string(conteudo))
	return dir, cfg
}

func templateAtual(t *testing.T, rel string) string {
	t.Helper()
	b, err := templatesFS.ReadFile("templates/" + rel + ".tmpl")
	require.NoError(t, err)
	return string(b)
}

func acaoNoPlano(t *testing.T, dir string, cfg config.Config, rel string) string {
	t.Helper()
	itens, err := PlanoDoUpdate(dir, cfg)
	require.NoError(t, err)
	for _, i := range itens {
		if i.Rel == rel {
			return i.Acao
		}
	}
	t.Fatalf("%s fora do plano", rel)
	return ""
}

func TestRulePublicadaIntocadaEAtualizada(t *testing.T) {
	publicado := fixturePublicada(t, "ef71a944-sdd-fluxo-e-portao.md")
	for nome, conteudo := range map[string][]byte{
		"LF":   publicado,
		"CRLF": bytes.ReplaceAll(publicado, []byte("\n"), []byte("\r\n")),
	} {
		t.Run(nome, func(t *testing.T) {
			dir, cfg := projetoComRegra(t, conteudo)
			require.NotEqual(t, templateAtual(t, regraRel), string(publicado), "a fixture precisa diferir do atual")
			_, err := Run(cfg, dir)
			require.NoError(t, err)
			assert.Equal(t, templateAtual(t, regraRel), lerRel(t, dir, regraRel))
			assert.NoFileExists(t, filepath.Join(dir, filepath.FromSlash(regraNovoRel)))
		})
	}
}

func TestRulePublicadaMesmaDecisaoNoDryRun(t *testing.T) {
	publicado := fixturePublicada(t, "ef71a944-sdd-fluxo-e-portao.md")
	dir, cfg := projetoComRegra(t, publicado)

	atualizar, manter := PlanoRegras(dir, cfg)
	assert.Equal(t, []string{regraRel}, atualizar)
	assert.Empty(t, manter)
	assert.Equal(t, AcaoReescrever, acaoNoPlano(t, dir, cfg, regraRel))

	assert.Equal(t, string(publicado), lerRel(t, dir, regraRel), "o plano não grava")
	assert.NoFileExists(t, filepath.Join(dir, filepath.FromSlash(regraNovoRel)))
}

func TestRulePublicadaEditadaContinuaPreservada(t *testing.T) {
	publicado := fixturePublicada(t, "ef71a944-sdd-fluxo-e-portao.md")
	for nome, caso := range map[string]struct {
		rel      string
		conteudo string
	}{
		"uma linha a mais":         {regraRel, string(publicado) + "MINHA LINHA\n"},
		"um byte a menos":          {regraRel, strings.TrimSuffix(string(publicado), "\n")},
		"texto no caminho errado":  {".agents/rules/sdd-seguranca.md", string(publicado)},
		"schema com texto de rule": {schemaMetricasRel, string(publicado)},
	} {
		t.Run(nome, func(t *testing.T) {
			dir := t.TempDir()
			cfg := cfgInstrucao()
			_, err := Run(cfg, dir)
			require.NoError(t, err)
			escreverRel(t, dir, caso.rel, caso.conteudo)

			_, manter := PlanoRegras(dir, cfg)
			assert.Equal(t, []string{caso.rel}, manter)
			assert.Equal(t, AcaoPreservar, acaoNoPlano(t, dir, cfg, caso.rel))

			_, err = Run(cfg, dir)
			require.NoError(t, err)
			assert.Equal(t, caso.conteudo, lerRel(t, dir, caso.rel))
			assert.FileExists(t, NovoPath(filepath.Join(dir, filepath.FromSlash(caso.rel))))
		})
	}
}

func TestLinkSimbolicoParaTextoPublicadoNaoEAdotado(t *testing.T) {
	publicado := fixturePublicada(t, "ef71a944-sdd-fluxo-e-portao.md")
	dir, cfg := projetoComRegra(t, publicado)
	alvo := filepath.Join(t.TempDir(), "alvo.md")
	require.NoError(t, os.WriteFile(alvo, publicado, 0o644))
	dest := filepath.Join(dir, filepath.FromSlash(regraRel))
	require.NoError(t, os.Remove(dest))
	if err := os.Symlink(alvo, dest); err != nil {
		t.Skipf("sem suporte a link simbólico: %v", err)
	}
	intacto := func() {
		t.Helper()
		apontado, err := os.Readlink(dest)
		require.NoError(t, err, "o destino segue sendo link")
		assert.Equal(t, alvo, apontado)
		b, err := os.ReadFile(alvo)
		require.NoError(t, err)
		assert.Equal(t, string(publicado), string(b), "o alvo não é escrito")
	}

	assert.False(t, arquivoDoForge(regraRel, dest, []byte(templateAtual(t, regraRel)), cfg))
	atualizar, manter := PlanoRegras(dir, cfg)
	assert.Empty(t, atualizar)
	assert.Equal(t, []string{regraRel}, manter)
	assert.Equal(t, AcaoPreservar, acaoNoPlano(t, dir, cfg, regraRel))
	intacto()
	assert.NoFileExists(t, filepath.Join(dir, filepath.FromSlash(regraNovoRel)))

	_, err := Run(cfg, dir)
	require.NoError(t, err)
	intacto()
	assert.Equal(t, templateAtual(t, regraRel), lerRel(t, dir, regraNovoRel))
}

// dispensaFrontend é o único texto de template fora das tabelas: a rule de frontend nunca saiu em
// release e o fix-124-01 a muda antes disso. Quando o template mudar, registre o sha256 novo em
// regrasPublicadas e apague esta dispensa. Se uma release sair com este texto antes do fix-124-01,
// ele passa a ser publicado: vá para a tabela, com fixture.
var dispensaFrontend = map[string]string{
	regraFrontendRel: "4072595ff05bf2da857ff837ad15e280a7d365208795210e535517c1236ffaa5",
}

// semRegistro lista os templates gerenciados de fsys que o update não reconheceria depois da
// próxima mudança: sem o sha256 em v50Table nem em regrasPublicadas, ou com diretiva.
func semRegistro(t *testing.T, fsys fs.FS) []string {
	t.Helper()
	var faltam []string
	require.NoError(t, fs.WalkDir(fsys, "templates", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := strings.TrimSuffix(strings.TrimPrefix(p, "templates/"), ".tmpl")
		if !regraGerenciada(rel) {
			return nil
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		h := sha256LF(b)
		dispensado, temDispensa := dispensaFrontend[rel]
		switch {
		case bytes.Contains(b, []byte("{{")):
			faltam = append(faltam, rel+": usa diretiva; a tabela de sha256 só vale para texto fixo")
		case temDispensa && h == dispensado:
		case temDispensa:
			faltam = append(faltam, rel+": o template mudou; registre em regrasPublicadas o sha256 "+h+" e apague a dispensa")
		case v50Table[rel].sha != h && !textoPublicado(rel, b):
			faltam = append(faltam, rel+": acrescente em regrasPublicadas o sha256 "+h)
		}
		return nil
	}))
	sort.Strings(faltam)
	return faltam
}

func TestTemplatesGerenciadosEstaoRegistrados(t *testing.T) {
	assert.Empty(t, semRegistro(t, templatesFS))
}

func TestTemplateMudadoSemRegistroEApontado(t *testing.T) {
	atual := templateAtual(t, regraRel)
	faltam := semRegistro(t, fstest.MapFS{
		"templates/" + regraRel + ".tmpl":                {Data: []byte(atual + "mudou\n")},
		"templates/.agents/rules/sdd-nova.md.tmpl":       {Data: []byte("nova\n")},
		"templates/.agents/rules/sdd-seguranca.md.tmpl":  {Data: []byte("{{.Project}}\n")},
		"templates/.agents/rules/regra-de-outro.md.tmpl": {Data: []byte("fora\n")},
		"templates/" + regraFrontendRel + ".tmpl":        {Data: []byte(templateAtual(t, regraFrontendRel) + "mudou\n")},
	})
	require.Len(t, faltam, 4)
	assert.Contains(t, faltam[0], regraRel+": acrescente")
	assert.Contains(t, faltam[1], regraFrontendRel+": ", "com ou sem a dispensa, template mudado é apontado")
	assert.Contains(t, faltam[2], "sdd-nova.md: acrescente")
	assert.Contains(t, faltam[3], "sdd-seguranca.md: usa diretiva")
}

func TestTextosPublicadosSeguemReconhecidos(t *testing.T) {
	arquivos, err := os.ReadDir(filepath.Join("testdata", "regras-publicadas"))
	require.NoError(t, err)
	assert.Len(t, arquivos, len(fixturesPublicadas))
	for nome, rel := range fixturesPublicadas {
		b := fixturePublicada(t, nome)
		assert.True(t, strings.HasPrefix(nome, sha256LF(b)[:8]+"-"), "%s: fixture alterada", nome)
		assert.True(t, textoPublicado(rel, b), "%s saiu de regrasPublicadas", nome)
	}
}
