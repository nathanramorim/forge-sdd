package vcs

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// PRAberto é um PR ainda aberto, lido só para contar o que espera o dono (feat-126-04). Título e
// nomes de branch vêm do VCS e são dado não confiável: quem os mostra os sanea (SEG-01).
type PRAberto struct {
	Numero   int
	Titulo   string
	Branch   string // headRefName
	Base     string // baseRefName
	CriadoEm string // RFC 3339, como o gh devolve
}

// ListadorDePRsAbertos é a leitura opcional dos PRs abertos. Só o github a tem: o `nenhum` não
// tem PR e nenhum outro VCS é consultado sem adaptador verificado.
type ListadorDePRsAbertos interface {
	// ListarPRsAbertos lê até limite PRs abertos, só leitura. Saída vazia ou que não seja uma
	// lista JSON é erro: nunca vira "zero PRs" por engano.
	ListarPRsAbertos(dir string, limite int) ([]PRAberto, error)
}

// ListarPRsAbertos roda `gh pr list --state open` uma vez, por argv (SEG-03).
func (g *github) ListarPRsAbertos(dir string, limite int) ([]PRAberto, error) {
	if limite <= 0 {
		return nil, fmt.Errorf("limite de PRs inválido: %d", limite)
	}
	out, err := g.run(dir, "gh", "pr", "list", "--state", "open", "--limit", strconv.Itoa(limite),
		"--json", "number,title,headRefName,baseRefName,createdAt")
	if err != nil {
		return nil, err
	}
	// O gh sempre devolve ao menos `[]`: saída vazia ou `null` não é "zero PRs".
	if strings.TrimSpace(out) == "" {
		return nil, fmt.Errorf("saída do gh pr list --state open vazia")
	}
	var list []struct {
		Number      int    `json:"number"`
		Title       string `json:"title"`
		HeadRefName string `json:"headRefName"`
		BaseRefName string `json:"baseRefName"`
		CreatedAt   string `json:"createdAt"`
	}
	if err := json.Unmarshal([]byte(jsonDaSaida(out)), &list); err != nil {
		return nil, fmt.Errorf("saída do gh pr list --state open inválida: %w", err)
	}
	if list == nil {
		return nil, fmt.Errorf("saída do gh pr list --state open inválida: não é uma lista")
	}
	prs := make([]PRAberto, 0, len(list))
	for _, p := range list {
		prs = append(prs, PRAberto{Numero: p.Number, Titulo: p.Title, Branch: p.HeadRefName, Base: p.BaseRefName, CriadoEm: p.CreatedAt})
	}
	return prs, nil
}
