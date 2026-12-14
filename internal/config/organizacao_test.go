package config

import (
	"encoding/json"
	"testing"

	"github.com/forge-sdd/cli/internal/workspace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSddrcSemOrganizacaoSegueValido(t *testing.T) {
	antigo := escreveSddrc(t, `{"project":"p","version":"5.3.0","agents":["claude"],"lang":"pt-BR","stack":"go","db":"none"}`)
	rc, err := ReadSddrc(antigo)
	require.NoError(t, err, "um .sddrc sem organizacao e projetos continua carregando")
	assert.Empty(t, rc.Organizacao)
	assert.Empty(t, rc.Projetos)
	cfg := rc.ToConfig()
	assert.Equal(t, "go", cfg.Stack)
	assert.Empty(t, cfg.Organizacao)
	assert.Equal(t, "[]", cfg.ProjetosJSON())

	novo := escreveSddrc(t, `{"project":"p","version":"5.4.1","agents":["claude"],"lang":"pt-BR","organizacao":"monorepo","projetos":[{"pasta":"apps/api","linguagem":"go"},{"pasta":"docs"}]}`)
	rc, err = ReadSddrc(novo)
	require.NoError(t, err)
	cfg = rc.ToConfig()
	assert.Equal(t, "monorepo", cfg.Organizacao)
	assert.Equal(t, []Projeto{{Pasta: "apps/api", Linguagem: "go"}, {Pasta: "docs", Linguagem: ""}}, cfg.Projetos, "ToConfig leva os projetos para o update regravar o .sddrc")

	invalido := escreveSddrc(t, `{"project":"p","version":"5.4.1","agents":["claude"],"lang":"pt-BR","organizacao":"tudo-junto"}`)
	_, err = ReadSddrc(invalido)
	require.Error(t, err, "organizacao fora das três opções é recusada (SEG-01)")
	assert.Contains(t, err.Error(), "organizacao")
}

func TestAplicarDeteccaoDescartaPastaInsegura(t *testing.T) {
	var cfg Config
	cfg.AplicarDeteccao(workspace.Deteccao{Organizacao: workspace.VariosRepositorios, Projetos: []workspace.Projeto{
		{Pasta: "api", Linguagem: "go"}, {Pasta: "web\n# injetado"}, {Pasta: `a"b`}, {Pasta: "x|y"}, {Pasta: "../fora"}, {Pasta: "web", Linguagem: "node"},
	}})
	assert.Equal(t, "varios-repositorios", cfg.Organizacao)
	assert.Equal(t, []Projeto{{Pasta: "api", Linguagem: "go"}, {Pasta: "web", Linguagem: "node"}}, cfg.Projetos)
	assert.Equal(t, []string{"api", "web"}, cfg.Filhos())

	var lidos []Projeto
	require.NoError(t, json.Unmarshal([]byte(cfg.ProjetosJSON()), &lidos))
	assert.Equal(t, cfg.Projetos, lidos)

	cfg.AplicarDeteccao(workspace.Deteccao{Organizacao: workspace.UmProjeto, Projetos: []workspace.Projeto{{Pasta: "."}}})
	assert.Empty(t, cfg.Filhos(), "a raiz não é filho")
	assert.True(t, OrganizacaoValida("monorepo"))
	assert.False(t, OrganizacaoValida(""))
}
