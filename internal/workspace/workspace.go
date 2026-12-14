// Package workspace é o dono da organização do projeto (130 RN-5, ADR-0040 rascunho): um projeto,
// monorepo ou vários repositórios, a lista de manifestos de dependência e os subprojetos de uma
// pasta. É pacote folha (só stdlib) e só lê: a detecção é sugestão, quem chama pergunta e grava.
package workspace

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Organizacao é a forma da pasta aberta; os valores são os mesmos do sandbox da 130-01.
type Organizacao string

const (
	UmProjeto          Organizacao = "um-projeto"
	Monorepo           Organizacao = "monorepo"
	VariosRepositorios Organizacao = "varios-repositorios"
)

// NivelMaximo é a profundidade da busca a partir da pasta aberta (RN-5).
const NivelMaximo = 2

// Projeto é uma pasta com manifesto ou com `.git` próprio. Pasta é relativa à pasta aberta, com
// barras normais ("." é a própria pasta); Linguagem vazia quando nenhum manifesto foi reconhecido.
type Projeto struct {
	Pasta     string
	Linguagem string
}

// Deteccao é a sugestão devolvida por Detectar; nada nela foi gravado.
type Deteccao struct {
	Organizacao Organizacao
	Projetos    []Projeto
}

// Manifesto é um arquivo de dependências reconhecido pelo nome (em minúsculas) e a linguagem dele.
type Manifesto struct {
	// Padrao é o nome exato ("go.mod") ou o padrão por extensão ("*.csproj", "requirements*.txt").
	Padrao    string
	Linguagem string
	re        *regexp.Regexp
}

// Corresponde diz se o nome de arquivo (sem pasta) é este manifesto, sem diferença de caixa.
func (m Manifesto) Corresponde(nome string) bool {
	return m.re.MatchString(strings.ToLower(nome))
}

func manifesto(padrao, linguagem, re string) Manifesto {
	if re == "" {
		re = "^" + regexp.QuoteMeta(padrao) + "$"
	}
	return Manifesto{Padrao: padrao, Linguagem: linguagem, re: regexp.MustCompile(re)}
}

func exatos(linguagem string, nomes ...string) []Manifesto {
	out := make([]Manifesto, 0, len(nomes))
	for _, n := range nomes {
		out = append(out, manifesto(n, linguagem, ""))
	}
	return out
}

// manifestos segue a prioridade da linguagem quando uma pasta tem mais de um: node por último,
// porque o package.json costuma ser só ferramenta de apoio em projetos de outra linguagem.
var manifestos = func() []Manifesto {
	var l []Manifesto
	l = append(l, exatos("go", "go.mod", "go.sum", "go.work", "go.work.sum")...)
	l = append(l, manifesto("*.csproj", "dotnet", `\.csproj$`), manifesto("*.sln", "dotnet", `\.sln$`))
	l = append(l, exatos("rust", "cargo.toml", "cargo.lock")...)
	l = append(l, exatos("java", "pom.xml", "build.gradle", "build.gradle.kts")...)
	l = append(l, manifesto("requirements*.txt", "python", `^requirements[-_a-z0-9]*\.txt$`))
	l = append(l, exatos("python", "pyproject.toml", "poetry.lock", "pipfile", "pipfile.lock", "setup.py", "setup.cfg", "uv.lock")...)
	l = append(l, exatos("ruby", "gemfile", "gemfile.lock")...)
	l = append(l, exatos("php", "composer.json", "composer.lock")...)
	return append(l, exatos("node", "package.json", "package-lock.json", "pnpm-lock.yaml", "yarn.lock", "bun.lockb", "bun.lock")...)
}()

// Manifestos devolve uma cópia da lista de manifestos de dependência, na ordem de prioridade.
func Manifestos() []Manifesto {
	return append([]Manifesto(nil), manifestos...)
}

// LinguagemDoManifesto devolve a linguagem do nome de arquivo e se ele é manifesto.
func LinguagemDoManifesto(nome string) (string, bool) {
	for _, m := range manifestos {
		if m.Corresponde(nome) {
			return m.Linguagem, true
		}
	}
	return "", false
}

// EhManifesto diz se o nome de arquivo (sem pasta) é manifesto ou lockfile de dependências.
func EhManifesto(nome string) bool {
	_, ok := LinguagemDoManifesto(nome)
	return ok
}

// Subprojetos devolve, em ordem, os filhos diretos da pasta que são pastas de verdade (link simbólico
// nunca entra, ADR-0025). Não filtra nada além disso: cada chamador aplica o próprio critério.
func Subprojetos(pasta string) ([]string, error) {
	entradas, err := os.ReadDir(pasta)
	if err != nil {
		return nil, err
	}
	var subs []string
	for _, e := range entradas {
		if e.IsDir() {
			subs = append(subs, filepath.Join(pasta, e.Name()))
		}
	}
	sort.Strings(subs)
	return subs, nil
}

func ignorada(nome string) bool {
	return strings.HasPrefix(nome, ".") || nome == "node_modules" || nome == "vendor"
}

// TemGitProprio diz se a pasta tem `.git` próprio, como pasta ou arquivo (worktree e submódulo); link
// simbólico não conta. É a mesma regra da detecção, reusada pelo scaffold para nunca gravar num filho.
func TemGitProprio(dir string) bool {
	fi, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil && (fi.IsDir() || fi.Mode().IsRegular())
}

// linguagemDaPasta olha só os arquivos regulares da própria pasta e escolhe a linguagem de maior
// prioridade entre os manifestos achados.
func linguagemDaPasta(dir string) (linguagem string, temManifesto bool) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	melhor := len(manifestos)
	for _, e := range entradas {
		if !e.Type().IsRegular() {
			continue
		}
		for i, m := range manifestos[:melhor] {
			if m.Corresponde(e.Name()) {
				melhor = i
				break
			}
		}
	}
	if melhor == len(manifestos) {
		return "", false
	}
	return manifestos[melhor].Linguagem, true
}

// Detectar sugere a organização da pasta (RN-5): olha só dentro dela, até NivelMaximo níveis, sem
// seguir link simbólico e ignorando node_modules, vendor, .git e pastas ocultas. Uma pasta com
// manifesto ou `.git` próprio é um projeto e a busca não desce nela. Algum projeto com `.git`
// próprio sugere vários repositórios; dois projetos ou mais, sem `.git` próprio, sugerem monorepo;
// o resto é um projeto. Nunca grava nada.
func Detectar(pasta string) (Deteccao, error) {
	if strings.TrimSpace(pasta) == "" {
		return Deteccao{}, errors.New("pasta vazia")
	}
	raiz, err := filepath.Abs(pasta)
	if err != nil {
		return Deteccao{}, err
	}
	if fi, err := os.Stat(raiz); err != nil || !fi.IsDir() {
		return Deteccao{}, fmt.Errorf("%q não é uma pasta", pasta)
	}
	if _, err := os.ReadDir(raiz); err != nil {
		return Deteccao{}, err
	}
	var achados []Projeto
	repos := 0
	var visitar func(dir, rel string, nivel int)
	visitar = func(dir, rel string, nivel int) {
		subs, err := Subprojetos(dir)
		if err != nil {
			return
		}
		for _, sub := range subs {
			nome := filepath.Base(sub)
			if ignorada(nome) {
				continue
			}
			relSub := path.Join(rel, nome)
			ling, temManifesto := linguagemDaPasta(sub)
			if git := TemGitProprio(sub); git || temManifesto {
				if git {
					repos++
				}
				achados = append(achados, Projeto{Pasta: relSub, Linguagem: ling})
				continue
			}
			if nivel < NivelMaximo {
				visitar(sub, relSub, nivel+1)
			}
		}
	}
	visitar(raiz, "", 1)

	var projetos []Projeto
	if ling, ok := linguagemDaPasta(raiz); ok {
		projetos = append(projetos, Projeto{Pasta: ".", Linguagem: ling})
	}
	projetos = append(projetos, achados...)
	switch {
	case repos > 0:
		return Deteccao{Organizacao: VariosRepositorios, Projetos: projetos}, nil
	case len(projetos) > 1:
		return Deteccao{Organizacao: Monorepo, Projetos: projetos}, nil
	}
	if len(projetos) == 0 {
		projetos = []Projeto{{Pasta: "."}}
	}
	return Deteccao{Organizacao: UmProjeto, Projetos: projetos}, nil
}
