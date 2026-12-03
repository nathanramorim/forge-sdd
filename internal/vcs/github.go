package vcs

import (
	"encoding/json"
	"fmt"
	"regexp"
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

// Mesclar roda `gh pr merge <n> --merge|--squash --match-head-commit <sha>`. Sem número, método
// explícito ou HEAD hexadecimal a mescla é recusada; `--admin`, `--auto` e `--delete-branch` nunca
// são usados (feat-126-06).
func (g *github) Mesclar(dir string, m Mescla) error {
	if m.Numero <= 0 {
		return fmt.Errorf("mescla recusada: número de PR inválido (%d)", m.Numero)
	}
	if m.Metodo != MetodoMerge && m.Metodo != MetodoSquash {
		return fmt.Errorf("mescla recusada: método %q não é %q nem %q", m.Metodo, MetodoMerge, MetodoSquash)
	}
	if !shaRe.MatchString(m.HeadSHA) {
		return fmt.Errorf("mescla recusada: HEAD revisado %q inválido; a mescla exige --match-head-commit", m.HeadSHA)
	}
	_, err := g.run(dir, "gh", "pr", "merge", strconv.Itoa(m.Numero), "--"+m.Metodo, "--match-head-commit", m.HeadSHA)
	return err
}

var shaRe = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

// DetalhesDoPR lê o PR com `gh pr view` e `gh api .../files`, por argv (SEG-03). O diff é paginado:
// a leitura recusa um diff que chegue ao teto, porque um arquivo fora da lista poderia escapar.
func (g *github) DetalhesDoPR(dir string, numero int) (DetalhesPR, error) {
	if numero <= 0 {
		return DetalhesPR{}, fmt.Errorf("número de PR inválido: %d", numero)
	}
	n := strconv.Itoa(numero)
	out, err := g.run(dir, "gh", "pr", "view", n, "--json", "headRefOid,headRefName,baseRefName,state,isDraft,mergeable,statusCheckRollup,comments")
	if err != nil {
		return DetalhesPR{}, err
	}
	var v struct {
		HeadRefOid  string `json:"headRefOid"`
		HeadRefName string `json:"headRefName"`
		BaseRefName string `json:"baseRefName"`
		State       string `json:"state"`
		IsDraft     bool   `json:"isDraft"`
		Mergeable   string `json:"mergeable"`
		Rollup      []struct {
			Name       string `json:"name"`
			Context    string `json:"context"`
			Status     string `json:"status"`
			Conclusion string `json:"conclusion"`
			State      string `json:"state"`
		} `json:"statusCheckRollup"`
		Comments []struct {
			Associacao string `json:"authorAssociation"`
			Body       string `json:"body"`
		} `json:"comments"`
	}
	if err := json.Unmarshal([]byte(jsonDaSaida(out)), &v); err != nil {
		return DetalhesPR{}, fmt.Errorf("saída do gh pr view %d inválida: %w", numero, err)
	}
	d := DetalhesPR{
		Numero:   numero,
		HeadSHA:  strings.ToLower(strings.TrimSpace(v.HeadRefOid)),
		Branch:   v.HeadRefName,
		Base:     v.BaseRefName,
		Estado:   strings.ToUpper(strings.TrimSpace(v.State)),
		Rascunho: v.IsDraft,
		// Só `CONFLICTING` conta: `UNKNOWN` (o GitHub ainda calcula) não é conflito.
		Conflitante: strings.EqualFold(strings.TrimSpace(v.Mergeable), "CONFLICTING"),
	}
	for _, c := range v.Rollup {
		nome, res := c.Name, strings.ToUpper(c.Conclusion)
		if nome == "" {
			nome, res = c.Context, strings.ToUpper(c.State)
		} else if strings.ToUpper(c.Status) != "COMPLETED" {
			res = strings.ToUpper(c.Status)
		}
		d.Checks = append(d.Checks, CheckPR{Nome: nome, Resultado: res})
	}
	recentes := v.Comments
	if len(recentes) > maxComentariosPR {
		recentes = recentes[len(recentes)-maxComentariosPR:] // os mais recentes valem mais
	}
	for _, c := range recentes {
		d.Comentarios = append(d.Comentarios, ComentarioPR{Associacao: strings.ToUpper(c.Associacao), Corpo: truncar(c.Body, maxCorpoComentario)})
	}
	arqs, err := g.run(dir, "gh", "api", "--paginate", "repos/{owner}/{repo}/pulls/"+n+"/files",
		"--jq", `.[] | "\(.status)\t\(.filename)"`)
	if err != nil {
		return DetalhesPR{}, err
	}
	for _, l := range strings.Split(arqs, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		st, caminho, ok := strings.Cut(l, "\t")
		if !ok || caminho == "" {
			return DetalhesPR{}, fmt.Errorf("linha de arquivo do PR %d ilegível", numero)
		}
		d.Arquivos = append(d.Arquivos, ArquivoPR{Caminho: caminho, Status: st})
	}
	if len(d.Arquivos) >= maxArquivosPR {
		return DetalhesPR{}, fmt.Errorf("o PR %d tem %d arquivos ou mais: o diff é grande demais para conferir", numero, maxArquivosPR)
	}
	return d, nil
}

// maxArquivosPR é o teto do diff lido; o GitHub só lista 3000 arquivos por PR.
const maxArquivosPR = 3000

// Limites da leitura de comentários (dado não confiável, SEG-01).
const (
	maxComentariosPR   = 200
	maxCorpoComentario = 4000
)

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
