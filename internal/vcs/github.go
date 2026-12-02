package vcs

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type github struct{ run Runner }

func (g *github) Nome() string { return "github" }

// CriarPRDraft cria o PR sempre em draft (RN-7); `--draft` vem por último.
func (g *github) CriarPRDraft(dir string, p NovoPR) (PR, error) {
	corpo := []string{"--body-file", p.CorpoArquivo}
	if p.Corpo != "" || p.CorpoArquivo == "" {
		corpo = []string{"--body", p.Corpo}
	}
	args := append([]string{"pr", "create", "--base", p.Base, "--head", p.Branch, "--title", p.Titulo}, corpo...)
	out, err := g.run(dir, "gh", append(args, "--draft")...)
	if err != nil {
		return PR{}, err
	}
	url := ultimaLinha(out)
	n, err := numeroDaURL(url)
	if err != nil {
		return PR{}, err
	}
	return PR{Numero: n, URL: url, Base: p.Base}, nil
}

func (g *github) ProcurarPRAberto(dir, branch string) (*PR, error) {
	out, err := g.run(dir, "gh", "pr", "list", "--head", branch, "--state", "open",
		"--json", "number,url,baseRefName", "--limit", "1")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out) == "" {
		return nil, nil
	}
	var list []struct {
		Number      int    `json:"number"`
		URL         string `json:"url"`
		BaseRefName string `json:"baseRefName"`
	}
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		return nil, fmt.Errorf("saída do gh pr list inválida: %w", err)
	}
	if len(list) == 0 {
		return nil, nil
	}
	return &PR{Numero: list[0].Number, URL: list[0].URL, Base: list[0].BaseRefName}, nil
}

// CorrigirBase troca a base de um PR já aberto.
func (g *github) CorrigirBase(dir string, numero int, base string) error {
	_, err := g.run(dir, "gh", "pr", "edit", strconv.Itoa(numero), "--base", base)
	return err
}

func (g *github) MarcarPronto(dir string, numero int) error {
	_, err := g.run(dir, "gh", "pr", "ready", strconv.Itoa(numero))
	return err
}

func (g *github) Mesclar(dir string, m Mescla) error {
	_, err := g.run(dir, "gh", "pr", "merge", strconv.Itoa(m.Numero))
	return err
}

// ListarPRsMesclados roda `gh pr list --state merged` uma vez, por argv (SEG-03).
func (g *github) ListarPRsMesclados(dir string, limite int) ([]PRMesclado, error) {
	if limite <= 0 {
		return nil, fmt.Errorf("limite de PRs inválido: %d", limite)
	}
	out, err := g.run(dir, "gh", "pr", "list", "--state", "merged", "--limit", strconv.Itoa(limite),
		"--json", "number,headRefName,mergedAt,title")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out) == "" {
		return nil, nil
	}
	var list []struct {
		Number      int    `json:"number"`
		HeadRefName string `json:"headRefName"`
		MergedAt    string `json:"mergedAt"`
		Title       string `json:"title"`
	}
	if err := json.Unmarshal([]byte(jsonDaSaida(out)), &list); err != nil {
		return nil, fmt.Errorf("saída do gh pr list --state merged inválida: %w", err)
	}
	prs := make([]PRMesclado, 0, len(list))
	for _, p := range list {
		prs = append(prs, PRMesclado{Numero: p.Number, Branch: p.HeadRefName, MergedAt: p.MergedAt, Titulo: p.Title})
	}
	return prs, nil
}

// ListarArquivosDosPRs roda `gh pr list --state merged --json number,files` uma vez, por argv
// (SEG-03). Caminho vazio é descartado.
func (g *github) ListarArquivosDosPRs(dir string, limite int) ([]PRArquivos, error) {
	if limite <= 0 {
		return nil, fmt.Errorf("limite de PRs inválido: %d", limite)
	}
	out, err := g.run(dir, "gh", "pr", "list", "--state", "merged", "--limit", strconv.Itoa(limite),
		"--json", "number,files")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out) == "" {
		return nil, nil
	}
	var list []prComArquivos
	if err := json.Unmarshal([]byte(jsonDaSaida(out)), &list); err != nil {
		return nil, fmt.Errorf("saída do gh pr list --json number,files inválida: %w", err)
	}
	prs := make([]PRArquivos, 0, len(list))
	for _, p := range list {
		prs = append(prs, PRArquivos{Numero: p.Number, Arquivos: p.caminhos()})
	}
	return prs, nil
}

// ArquivosDoPR roda `gh pr view <n> --json files`, por argv (SEG-03).
func (g *github) ArquivosDoPR(dir string, numero int) ([]string, error) {
	if numero <= 0 {
		return nil, fmt.Errorf("número de PR inválido: %d", numero)
	}
	out, err := g.run(dir, "gh", "pr", "view", strconv.Itoa(numero), "--json", "files")
	if err != nil {
		return nil, err
	}
	var p prComArquivos
	if err := json.Unmarshal([]byte(jsonDaSaida(out)), &p); err != nil {
		return nil, fmt.Errorf("saída do gh pr view %d --json files inválida: %w", numero, err)
	}
	return p.caminhos(), nil
}

// prComArquivos é o JSON de `--json number,files` do gh.
type prComArquivos struct {
	Number int `json:"number"`
	Files  []struct {
		Path string `json:"path"`
	} `json:"files"`
}

// caminhos devolve os caminhos dos arquivos, sem os vazios.
func (p prComArquivos) caminhos() []string {
	out := make([]string, 0, len(p.Files))
	for _, f := range p.Files {
		if c := strings.TrimSpace(f.Path); c != "" {
			out = append(out, c)
		}
	}
	return out
}

// EstadoDoPR roda `gh pr view <n> --json state,mergedAt`, por argv (SEG-03).
func (g *github) EstadoDoPR(dir string, numero int) (EstadoPR, error) {
	if numero <= 0 {
		return EstadoPR{}, fmt.Errorf("número de PR inválido: %d", numero)
	}
	out, err := g.run(dir, "gh", "pr", "view", strconv.Itoa(numero), "--json", "state,mergedAt")
	if err != nil {
		return EstadoPR{}, err
	}
	var v struct {
		State    string `json:"state"`
		MergedAt string `json:"mergedAt"`
	}
	if err := json.Unmarshal([]byte(jsonDaSaida(out)), &v); err != nil {
		return EstadoPR{}, fmt.Errorf("saída do gh pr view %d inválida: %w", numero, err)
	}
	return EstadoPR{Estado: strings.ToUpper(strings.TrimSpace(v.State)), MergedAt: v.MergedAt}, nil
}

// jsonDaSaida corta avisos que um executor de saída combinada (stdout e stderr juntos) põe antes
// do JSON: começa no primeiro '[' ou '{'.
func jsonDaSaida(out string) string {
	if i := strings.IndexAny(out, "[{"); i > 0 {
		return out[i:]
	}
	return out
}

func ultimaLinha(s string) string {
	l := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(l[len(l)-1])
}
