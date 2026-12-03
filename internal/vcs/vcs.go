// Package vcs isola o sistema de versionamento (PR, draft, merge) atrás de um adaptador lido da
// Constituição (`VCS / Work Item System`). Só `github` e `nenhum` existem; `azure-devops` está
// adiado e é recusado (ADR-0004: nenhum adaptador aprova; o merge continua sendo decisão humana).
package vcs

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Runner roda `name args...` em dir e devolve stdout; injetável nos testes (TST-04).
type Runner func(dir, name string, args ...string) (string, error)

// ErrSemPR indica que o VCS `nenhum` não tem PR: a branch fica pronta (RN-25).
var ErrSemPR = errors.New("VCS nenhum: não há PR")

// PR descreve um PR aberto.
type PR struct {
	Numero int
	URL    string
	Base   string
}

// NovoPR reúne os dados para criar um PR; CorpoArquivo é caminho relativo a dir e vale quando
// Corpo (texto) está vazio.
type NovoPR struct {
	Base, Branch, Titulo, Corpo, CorpoArquivo string
}

// NovaIssue reúne os dados para criar uma Issue.
type NovaIssue struct {
	Titulo, Corpo string
	Etiquetas     []string
}

// Issue descreve uma Issue (aberta ou recém-criada).
type Issue struct {
	Numero int
	URL    string
	Titulo string
}

// PRMesclado é um PR já mesclado, lido para reconciliar a fila (feat-104-20b).
type PRMesclado struct {
	Numero   int
	Branch   string // headRefName
	MergedAt string // RFC 3339, como o gh devolve
	Titulo   string
}

// Estados do PR como o gh devolve em `state`.
const (
	EstadoAberto   = "OPEN"
	EstadoFechado  = "CLOSED"
	EstadoMesclado = "MERGED"
)

// EstadoPR é o estado de um PR pelo número: Estado é EstadoAberto, EstadoFechado ou EstadoMesclado.
type EstadoPR struct {
	Estado   string
	MergedAt string
}

// Métodos de mescla aceitos (feat-126-06): o método é sempre explícito, nunca o padrão do gh.
const (
	MetodoMerge  = "merge"
	MetodoSquash = "squash"
)

// Mescla identifica o que mesclar no github: o PR, o método e o HEAD que foi revisado. O `gh` só
// mescla se o HEAD do PR ainda for HeadSHA (`--match-head-commit`); não há `--admin` nem `--auto`.
type Mescla struct {
	Numero  int
	Metodo  string
	HeadSHA string
}

// CheckPR é o resultado de um check de um PR: Resultado é `SUCCESS` só quando passou.
type CheckPR struct {
	Nome      string
	Resultado string
}

// ArquivoPR é um arquivo do diff do PR; Status é o do GitHub (`added`, `modified`, `removed`,
// `renamed`...).
type ArquivoPR struct {
	Caminho string
	Status  string
}

// ComentarioPR é um comentário do PR: Associacao é a do GitHub (`OWNER`, `MEMBER`, `NONE`...).
type ComentarioPR struct {
	Associacao string
	Corpo      string
}

// DetalhesPR é o que a decisão de mesclar lê de um PR: o HEAD de verdade (do GitHub, nunca o da
// cópia de trabalho), a base, o estado, os checks e os arquivos do diff.
type DetalhesPR struct {
	Numero   int
	HeadSHA  string
	Branch   string
	Base     string
	Estado   string
	Rascunho bool
	// Conflitante: o GitHub diz que o PR não mescla na base (`mergeable = CONFLICTING`).
	Conflitante bool
	Checks      []CheckPR
	Arquivos    []ArquivoPR
	// Comentarios são os comentários do PR (no máximo maxComentariosPR, cada um cortado em maxCorpoComentario).
	Comentarios []ComentarioPR
}

// Adaptador é a fronteira do VCS. Nenhum método aprova nada: mesclar exige a decisão já tomada
// pelo chamador, dentro de uma das exceções de pipeline.MesclarSpecSemHumano (feat-126-06).
type Adaptador interface {
	Nome() string
	CriarPRDraft(dir string, p NovoPR) (PR, error)
	ProcurarPRAberto(dir, branch string) (*PR, error)
	CorrigirBase(dir string, numero int, base string) error
	MarcarPronto(dir string, numero int) error
	Mesclar(dir string, m Mescla) error
	// CriarIssue cria a Issue; o `nenhum` devolve ErrSemPR sem chamada externa.
	CriarIssue(dir string, n NovaIssue) (Issue, error)
	// ProcurarIssueAberta acha a Issue aberta cujo título é o base ou termina em "] <base>".
	ProcurarIssueAberta(dir, tituloBase string) (*Issue, error)
	// ListarPRsMesclados lê até limite PRs mesclados, só leitura; o `nenhum` devolve ErrSemPR.
	ListarPRsMesclados(dir string, limite int) ([]PRMesclado, error)
	// EstadoDoPR lê o estado de um PR pelo número, só leitura; o `nenhum` devolve ErrSemPR.
	EstadoDoPR(dir string, numero int) (EstadoPR, error)
	// DetalhesDoPR lê HEAD, base, checks e arquivos de um PR, só leitura; o `nenhum` devolve ErrSemPR.
	DetalhesDoPR(dir string, numero int) (DetalhesPR, error)
}

// Novo devolve o adaptador do VCS; valor desconhecido ou adiado é recusado.
func Novo(nome string, run Runner) (Adaptador, error) {
	if run == nil {
		run = RunGitOrGh
	}
	switch strings.TrimSpace(nome) {
	case "github":
		return &github{run: run}, nil
	case "nenhum":
		return &nenhum{run: run}, nil
	case "azure-devops":
		return nil, errors.New(`VCS "azure-devops" não verificado: adaptador adiado nesta entrega`)
	}
	return nil, fmt.Errorf("VCS %q desconhecido; use github ou nenhum (Constituição, VCS / Work Item System)", nome)
}

// DaConstituicao lê o VCS da Constituição de dir e devolve o adaptador.
func DaConstituicao(dir string, run Runner) (Adaptador, error) {
	nome, err := LeVCS(dir)
	if err != nil {
		return nil, err
	}
	return Novo(nome, run)
}

var vcsLinhaRe = regexp.MustCompile(`(?m)^\|\s*VCS / Work Item System\s*\|\s*([^|]*?)\s*\|`)

// EhGitHub diz se o VCS da Constituição de dir é o github, o único que usa o gh. Constituição
// ilegível vale não.
func EhGitHub(dir string) bool {
	nome, err := LeVCS(dir)
	return err == nil && nome == "github"
}

// LeVCS lê o valor de `VCS / Work Item System` em sdd/memory/constitution.md. Sem arquivo ou sem
// a linha, vale `github` (projeto legado, comportamento anterior).
func LeVCS(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "sdd", "memory", "constitution.md"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "github", nil
		}
		return "", fmt.Errorf("ler a Constituição: %w", err)
	}
	m := vcsLinhaRe.FindSubmatch(data)
	if m == nil {
		return "github", nil
	}
	return strings.TrimSpace(string(m[1])), nil
}

// RunGitOrGh é o Runner real: argv explícito e Dir fixo, sem shell; só `git` e `gh` passam (SEG-03).
func RunGitOrGh(dir, name string, args ...string) (string, error) {
	if name != "git" && name != "gh" {
		return "", fmt.Errorf("comando %q não permitido", name)
	}
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		sub := ""
		if len(args) > 0 {
			sub = " " + args[0]
		}
		return strings.TrimSpace(stdout.String()), fmt.Errorf("%s%s: %w: %s", name, sub, err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

var prNumeroRe = regexp.MustCompile(`/pull/([0-9]+)\s*$`)

func numeroDaURL(s string) (int, error) {
	m := prNumeroRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("não consegui ler o número do PR na saída do gh: %q", truncar(s, 80))
	}
	return strconv.Atoi(m[1])
}

func truncar(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
