package config

import (
	"encoding/json"
	"strings"
	"unicode"

	"github.com/forge-sdd/cli/internal/workspace"
)

// Projeto é uma pasta de projeto ou repositório gravada no .sddrc (130-05): a pasta relativa à raiz,
// com barras normais ("." é a própria raiz), e a linguagem achada pela detecção (vazia se nenhuma).
type Projeto struct {
	Pasta     string `json:"pasta"`
	Linguagem string `json:"linguagem,omitempty"`
}

// OrganizacaoValida diz se o valor é uma das organizações de internal/workspace.
func OrganizacaoValida(v string) bool {
	switch workspace.Organizacao(v) {
	case workspace.UmProjeto, workspace.Monorepo, workspace.VariosRepositorios:
		return true
	}
	return false
}

// pastaSegura recusa nome de pasta que quebraria o .sddrc, o stack.md ou o .gitignore (SEG-01):
// caractere de controle, aspas, barra invertida, crase, barra vertical, ".." ou caminho absoluto.
func pastaSegura(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.ContainsAny(p, "\"\\`|") {
		return false
	}
	for _, parte := range strings.Split(p, "/") {
		if parte == ".." || parte == "" {
			return false
		}
	}
	return !strings.ContainsFunc(p, unicode.IsControl)
}

// AplicarDeteccao põe em c a organização e os projetos sugeridos por workspace.Detectar. Pasta com
// nome inseguro fica de fora da lista (SEG-01); a detecção continua só sugestão.
func (c *Config) AplicarDeteccao(d workspace.Deteccao) {
	c.Organizacao = string(d.Organizacao)
	c.Projetos = nil
	for _, p := range d.Projetos {
		if pastaSegura(p.Pasta) {
			c.Projetos = append(c.Projetos, Projeto{Pasta: p.Pasta, Linguagem: p.Linguagem})
		}
	}
}

// DetectarOrganizacao aplica workspace.Detectar(pasta) em c. Pasta que ainda não existe (o init sem
// diretório cria a subpasta depois) ou ilegível vira um projeto só, sem lista.
func (c *Config) DetectarOrganizacao(pasta string) {
	d, err := workspace.Detectar(pasta)
	if err != nil {
		d = workspace.Deteccao{Organizacao: workspace.UmProjeto, Projetos: []workspace.Projeto{{Pasta: "."}}}
	}
	c.AplicarDeteccao(d)
}

// ProjetosJSON devolve a lista de projetos em JSON, para o template do .sddrc (escapa nomes).
func (c Config) ProjetosJSON() string {
	if len(c.Projetos) == 0 {
		return "[]"
	}
	data, err := json.Marshal(c.Projetos)
	if err != nil {
		return "[]"
	}
	return string(data)
}

// Filhos devolve as pastas dos projetos que não são a raiz ("."): os repositórios filhos em vários
// repositórios ou os projetos de um monorepo.
func (c Config) Filhos() []string {
	var out []string
	for _, p := range c.Projetos {
		if p.Pasta != "." {
			out = append(out, p.Pasta)
		}
	}
	return out
}
