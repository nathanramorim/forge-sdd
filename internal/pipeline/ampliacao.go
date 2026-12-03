package pipeline

import (
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/harness"
)

// Detecção de ampliação de escopo pelo Go (feat-126-09, ADR-0004 e FLX-08): task fora do plano,
// manifesto de dependência alterado sem constar em `Dependências novas`, e spec, critério,
// Constituição ou ADR no diff sem previsão. Tudo é função pura sobre dados já lidos; a previsão vem
// da spec na principal, nunca da árvore da branch (que é justamente o que está sob suspeita).

// Previsao é o que a spec aprovada na principal diz que a task pode tocar.
type Previsao struct {
	// Arquivos são os caminhos da tabela `Arquivos-alvo`.
	Arquivos []string
	// DependenciasNovas é verdadeiro quando a seção `Dependências novas` não diz `Nenhuma`.
	DependenciasNovas bool
}

// EntradaAmpliacao reúne o que a detecção compara.
type EntradaAmpliacao struct {
	Iniciativa string
	// SpecDaTask é o caminho da spec da própria task: o Builder marca `[x]` nela, então ela é prevista.
	SpecDaTask string
	// Alterados são os caminhos do diff da task contra a integração.
	Alterados []string
	Previsao  Previsao
}

var manifestosDeDependencia = map[string]bool{
	"go.mod": true, "go.sum": true, "package.json": true, "package-lock.json": true, "pnpm-lock.yaml": true,
	"yarn.lock": true, "requirements.txt": true, "pyproject.toml": true, "poetry.lock": true, "pipfile": true,
	"pipfile.lock": true, "cargo.toml": true, "cargo.lock": true, "gemfile": true, "gemfile.lock": true,
	"composer.json": true, "go.work": true, "go.work.sum": true, "setup.py": true, "setup.cfg": true, "uv.lock": true, "bun.lockb": true, "bun.lock": true, "composer.lock": true, "pom.xml": true, "build.gradle": true, "build.gradle.kts": true,
}

var (
	reRequisitos  = regexp.MustCompile(`^requirements[-_a-z0-9]*\.txt$`)
	reSpecDeTask  = regexp.MustCompile(`^sdd/discovery/[^/]+/features/[^/]+\.md$`)
	reCriterios   = regexp.MustCompile(`^sdd/discovery/[^/]+/(criteria|plan|discovery)\.md$|^sdd/discovery/[^/]+/fixes/[^/]+\.md$`)
	reADR         = regexp.MustCompile(`^sdd/spec/adr/[^/]+\.md$`)
	caminhoConsti = "sdd/memory/constitution.md"
)

// normalizarCaminho deixa o caminho comparável: barras normais, sem `./`, em minúsculas (sistemas de
// arquivos sem diferença de caixa não podem esconder a mudança).
func normalizarCaminho(p string) string {
	p = strings.ReplaceAll(strings.TrimSpace(p), "\\", "/")
	return strings.ToLower(strings.TrimPrefix(path.Clean(p), "./"))
}

// EhManifestoDeDependencia diz se o caminho é um manifesto ou lockfile de dependências.
func EhManifestoDeDependencia(p string) bool {
	base := path.Base(normalizarCaminho(p))
	return manifestosDeDependencia[base] || reRequisitos.MatchString(base) || path.Ext(base) == ".csproj"
}

// DetectarAmpliacao devolve cada ampliação do diff, em ordem estável e sem repetir (tipo, caminho).
// Diff vazio não amplia nada.
func DetectarAmpliacao(e EntradaAmpliacao) []harness.Ampliacao {
	previstos := map[string]bool{normalizarCaminho(e.SpecDaTask): e.SpecDaTask != ""}
	for _, a := range e.Previsao.Arquivos {
		previstos[normalizarCaminho(a)] = true
	}
	vistos := map[string]bool{}
	var out []harness.Ampliacao
	add := func(tipo, caminho string) {
		chave := tipo + "|" + normalizarCaminho(caminho)
		if vistos[chave] {
			return
		}
		vistos[chave] = true
		out = append(out, harness.Ampliacao{Tipo: tipo, Evidencia: LimparTextoDelegacao(caminho, 200)})
	}
	for _, bruto := range e.Alterados {
		p := normalizarCaminho(bruto)
		switch {
		case EhManifestoDeDependencia(p):
			if !e.Previsao.DependenciasNovas {
				add(harness.AmpliacaoDependenciaNova, bruto)
			}
		case previstos[p]:
		case p == caminhoConsti:
			add(harness.AmpliacaoConstituicaoAlter, bruto)
		case reADR.MatchString(p):
			add(harness.AmpliacaoADRNaoPrevista, bruto)
		case reCriterios.MatchString(p), reSpecDeTask.MatchString(p):
			add(harness.AmpliacaoCriterioAlterado, bruto)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Tipo != out[j].Tipo {
			return out[i].Tipo < out[j].Tipo
		}
		return out[i].Evidencia < out[j].Evidencia
	})
	return out
}

// ForaDoPlano devolve as tasks da fila que não estão no plano aprovado (as ondas já limitadas ao que
// existe na principal). Ordem estável.
func ForaDoPlano(fila []string, ondas [][]Task) []string {
	noPlano := map[string]bool{}
	for _, onda := range ondas {
		for _, t := range onda {
			noPlano[t.ID] = true
		}
	}
	var fora []string
	for _, id := range fila {
		if id != "" && !noPlano[id] {
			fora = append(fora, id)
		}
	}
	sort.Strings(fora)
	return fora
}

var (
	reCrase      = regexp.MustCompile("`([^`\n]+)`")
	reTituloH    = regexp.MustCompile(`^#{1,6}\s`)
	reNenhuma    = regexp.MustCompile("(?i)^[`*_ ]*(nenhuma|nenhum|none)[`*_ ]*(\\([^)]*\\))?[ .]*$")
	reSecaoDeps  = regexp.MustCompile(`(?i)^##\s+Depend[êe]ncias novas\s*$`)
	reSecaoAlvos = regexp.MustCompile(`(?i)^###\s+Arquivos-alvo\s*$`)
)

// PrevisaoDaSpec lê a previsão do texto da spec (da principal): os caminhos entre crases na tabela
// `Arquivos-alvo` e se `Dependências novas` diz algo além de `Nenhuma`.
func PrevisaoDaSpec(texto string) Previsao {
	var p Previsao
	secao := ""
	for _, linha := range strings.Split(texto, "\n") {
		l := strings.TrimRight(linha, "\r ")
		switch {
		case reSecaoAlvos.MatchString(l):
			secao = "alvos"
			continue
		case reSecaoDeps.MatchString(l):
			secao = "deps"
			continue
		case reTituloH.MatchString(l):
			secao = ""
			continue
		}
		switch secao {
		case "alvos":
			if !strings.HasPrefix(strings.TrimSpace(l), "|") {
				continue
			}
			celula := strings.SplitN(strings.TrimSpace(l), "|", 3)
			if len(celula) < 3 {
				continue
			}
			for _, m := range reCrase.FindAllStringSubmatch(celula[1], -1) {
				if strings.ContainsAny(m[1], "/.") {
					p.Arquivos = append(p.Arquivos, m[1])
				}
			}
		case "deps":
			t := strings.TrimSpace(l)
			if t == "" {
				continue
			}
			// Só "Nenhuma" exata (com ID entre parênteses) é sem dependência: "Nenhuma, exceto X" não é.
			if !reNenhuma.MatchString(t) {
				p.DependenciasNovas = true
			}
		}
	}
	return p
}
