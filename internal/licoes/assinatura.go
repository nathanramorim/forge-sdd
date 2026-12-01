package licoes

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
)

// Ocorrencia é o que já se viu de uma assinatura: as features distintas (rodadas da mesma feature
// contam uma vez), os pareceres onde ela aparece e se já há lição marcada com ela.
type Ocorrencia struct {
	Assinatura string   `json:"assinatura"`
	Regra      string   `json:"regra"`
	Padrao     string   `json:"padrao"`
	Features   []string `json:"features"`
	Pareceres  []string `json:"pareceres"`
	Licao      bool     `json:"licao"`
}

// reMarca acha a marca [<regra>/<padrao>] no fim de uma entrada de lição.
var reMarca = regexp.MustCompile(`\[([A-Z]{3}-\d{2})/([a-z0-9]+(?:-[a-z0-9]+){0,5})\]\s*$`)

// ValidarPadrao é a regra do slug do campo padrao, a mesma do contrato do achado (harness).
func ValidarPadrao(p string) error { return harness.ValidarPadrao(p) }

// Assinatura é a identidade estável do achado: "<regra>/<padrao>", por exemplo
// "FLX-03/pr-fora-do-template".
func Assinatura(regra, padrao string) string {
	return strings.TrimSpace(regra) + "/" + strings.TrimSpace(padrao)
}

// assinaturaDoAchado devolve a assinatura de um achado que conta para repetição: violacao ou
// duvida, regra no formato AAA-00 e padrao válido. Os demais (inclusive os antigos, sem padrao)
// devolvem "" e não contam (FLX-06).
func assinaturaDoAchado(regra, padrao, classificacao string) string {
	if classificacao != harness.VereditoViolacao && classificacao != harness.VereditoDuvida {
		return ""
	}
	regra = strings.TrimSpace(regra)
	if padrao == "" || ValidarPadrao(padrao) != nil || !ruleIDPattern.MatchString(regra) {
		return ""
	}
	return Assinatura(regra, padrao)
}

// achadoGravado é o mínimo lido de um parecer em disco; o resto é ignorado para que registros
// antigos e campos novos não quebrem a contagem.
type achadoGravado struct {
	Regra         string `json:"regra"`
	Padrao        string `json:"padrao"`
	Classificacao string `json:"classificacao"`
	Correcao      string `json:"correcao"`
}

type parecerGravado struct {
	Feature string          `json:"feature"`
	Achados []achadoGravado `json:"achados"`
}

// Ocorrencias lê sdd/discovery/*/verdicts/*.json, verdicts/historico/*.json e
// sdd/memory/licoes/*.md. Parecer ilegível ou sem feature não conta: sem feature não dá para
// separar rodadas da mesma feature de outra feature.
func Ocorrencias(dir string) (map[string]Ocorrencia, error) {
	occ := map[string]*Ocorrencia{}
	pegar := func(sig string) *Ocorrencia {
		o := occ[sig]
		if o == nil {
			regra, padrao, _ := strings.Cut(sig, "/")
			o = &Ocorrencia{Assinatura: sig, Regra: regra, Padrao: padrao, Features: []string{}, Pareceres: []string{}}
			occ[sig] = o
		}
		return o
	}
	for _, padraoGlob := range []string{
		filepath.Join(layout.Discovery(dir), "*", "verdicts", "*.json"),
		filepath.Join(layout.Discovery(dir), "*", "verdicts", "historico", "*.json"),
	} {
		arquivos, err := filepath.Glob(padraoGlob)
		if err != nil {
			return nil, err
		}
		for _, arq := range arquivos {
			p, ok := lerParecer(arq)
			if !ok || strings.TrimSpace(p.Feature) == "" {
				continue
			}
			rel := relativo(dir, arq)
			for _, a := range p.Achados {
				sig := assinaturaDoAchado(a.Regra, a.Padrao, a.Classificacao)
				if sig == "" {
					continue
				}
				o := pegar(sig)
				o.Features = acrescentar(o.Features, strings.TrimSpace(p.Feature))
				o.Pareceres = acrescentar(o.Pareceres, rel)
			}
		}
	}
	marcas, err := marcasDasLicoes(dir)
	if err != nil {
		return nil, err
	}
	for _, sig := range marcas {
		pegar(sig).Licao = true
	}
	out := make(map[string]Ocorrencia, len(occ))
	for sig, o := range occ {
		sort.Strings(o.Features)
		sort.Strings(o.Pareceres)
		out[sig] = *o
	}
	return out, nil
}

func lerParecer(arq string) (parecerGravado, bool) {
	fi, err := os.Lstat(arq)
	if err != nil || !fi.Mode().IsRegular() {
		return parecerGravado{}, false
	}
	data, err := os.ReadFile(arq)
	if err != nil {
		return parecerGravado{}, false
	}
	var p parecerGravado
	if json.Unmarshal(data, &p) != nil {
		return parecerGravado{}, false
	}
	return p, true
}

// marcasDasLicoes devolve as assinaturas marcadas nas entradas de sdd/memory/licoes/*.md.
func marcasDasLicoes(dir string) ([]string, error) {
	entradas, err := os.ReadDir(Pasta(dir))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("falha ao ler %s: %w", Pasta(dir), err)
	}
	var sigs []string
	for _, e := range entradas {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(Pasta(dir), e.Name()))
		if err != nil {
			return nil, err
		}
		for _, linha := range strings.Split(string(data), "\n") {
			linha = strings.TrimRight(linha, "\r")
			if !strings.HasPrefix(linha, "- ") {
				continue
			}
			if m := reMarca.FindStringSubmatch(linha); m != nil {
				sigs = append(sigs, Assinatura(m[1], m[2]))
			}
		}
	}
	return sigs, nil
}

// Repetida diz se a assinatura já apareceu em outra feature que não a informada.
func (o Ocorrencia) Repetida(feature string) bool {
	for _, f := range o.Features {
		if f != feature {
			return true
		}
	}
	return false
}

// RegistrarRepeticoes grava a lição para cada achado repetido (violacao ou duvida, com padrao)
// ainda sem lição marcada: repetido é a mesma assinatura num parecer de outra feature. Chame
// depois de publicar o parecer. Devolve as linhas "lição gravada: sdd/memory/licoes/<regra>.md
// [<assinatura>]". Um erro numa lição não impede as demais: os erros vêm juntos no fim.
func RegistrarRepeticoes(dir, feature, caminhoParecer string, r []harness.Retorno) ([]string, error) {
	feature = strings.TrimSpace(feature)
	if feature == "" {
		// Sem feature não dá para separar outra feature de uma rodada da mesma: não grava.
		return nil, nil
	}
	candidatos := map[string]harness.Retorno{}
	var ordem []string
	for _, a := range r {
		sig := assinaturaDoAchado(a.Regra, a.Padrao, a.Classificacao)
		if sig == "" {
			continue
		}
		if _, visto := candidatos[sig]; !visto {
			candidatos[sig] = a
			ordem = append(ordem, sig)
		}
	}
	if len(ordem) == 0 {
		return nil, nil
	}
	occ, err := Ocorrencias(dir)
	if err != nil {
		return nil, err
	}
	ref := ""
	if caminhoParecer != "" {
		ref = relativo(dir, caminhoParecer)
	}
	var linhas []string
	var erros []error
	for _, sig := range ordem {
		o := occ[sig]
		if o.Licao || !o.Repetida(feature) {
			continue
		}
		a := candidatos[sig]
		regra := strings.TrimSpace(a.Regra)
		path, err := Registrar(dir, regra, a.Padrao, textoDoPadrao(a), textoDaCorrecao(a), ref)
		if err != nil {
			erros = append(erros, fmt.Errorf("lição de %s não gravada: %w", sig, err))
			continue
		}
		linhas = append(linhas, fmt.Sprintf("lição gravada: %s [%s]", relativo(dir, path), sig))
	}
	return linhas, errors.Join(erros...)
}

// textoDoPadrao é a primeira frase da explicação, numa linha só; sem explicação, a evidência.
func textoDoPadrao(a harness.Retorno) string {
	for _, fonte := range []string{a.Explicacao, a.Evidencia} {
		if s := primeiraFrase(umaLinha(fonte)); s != "" {
			return s
		}
	}
	return a.Padrao
}

func textoDaCorrecao(a harness.Retorno) string {
	if s := umaLinha(a.Correcao); s != "" {
		return s
	}
	return "ver o parecer"
}

// umaLinha junta espaços e quebras: a entrada de lição ocupa uma linha só.
func umaLinha(s string) string { return strings.Join(strings.Fields(s), " ") }

func primeiraFrase(s string) string {
	for i := 0; i < len(s); i++ {
		if (s[i] == '.' || s[i] == '!' || s[i] == '?') && (i+1 == len(s) || s[i+1] == ' ') {
			return s[:i]
		}
	}
	return s
}

// relativo devolve p relativo a dir, com barras, quando p está dentro de dir.
func relativo(dir, p string) string {
	absDir, err1 := filepath.Abs(dir)
	absP, err2 := filepath.Abs(p)
	if err1 == nil && err2 == nil {
		if rel, err := filepath.Rel(absDir, absP); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(p)
}

func acrescentar(lista []string, v string) []string {
	for _, x := range lista {
		if x == v {
			return lista
		}
	}
	return append(lista, v)
}
