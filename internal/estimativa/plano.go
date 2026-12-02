package estimativa

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
)

// Constantes do arquivo e da saída da estimativa da iniciativa.
const (
	VersaoArquivo   = 1
	DefinicaoToken  = "token = entrada+saída (o cache aparece em coluna própria, quando houver)"
	MetodoPercentil = "percentis por interpolação linear, arredondados para inteiro"
	FraseSoma       = "soma simples das faixas, não é intervalo de confiança"

	OrigemCelula  = "builder+reviewer por tamanho"
	OrigemPapel   = "faixa do papel"
	OrigemNenhuma = "sem estimativa"

	TipoFeature = "feature"
	TipoFix     = "fix"

	// MaxBytesLeituraSpec limita o quanto de cada spec é lido para achar Tamanho e critérios (SEG-01).
	MaxBytesLeituraSpec = 64 << 10
	// MaxSpecs limita quantas specs de uma iniciativa são consideradas.
	MaxSpecs = 2000

	notaIlegivel = "spec ilegível"
)

var (
	// ErrIniciativaInexistente indica que a pasta da iniciativa não existe.
	ErrIniciativaInexistente = errors.New("iniciativa não encontrada")
	// ErrForaDaIniciativa indica caminho que sai de sdd/discovery (SEG-02).
	ErrForaDaIniciativa = errors.New("caminho fora da pasta da iniciativa")

	reTamanho  = regexp.MustCompile("^\\*\\*Tamanho:\\*\\*\\s*(.*)$")
	reValorTam = regexp.MustCompile("^`?(P|S|M|L)`?(?:[^A-Za-z0-9`]|$)")
	reNomeFora = regexp.MustCompile(`[^A-Za-z0-9._-]`)
)

// Spec é o que a estimativa lê de uma spec: nada do texto livre dela passa daqui.
type Spec struct {
	Nome        string `json:"nome"`
	Tipo        string `json:"tipo"`
	Tamanho     string `json:"tamanho,omitempty"`
	TamanhoNota string `json:"tamanho_nota,omitempty"`
	Bytes       int64  `json:"bytes"`
	Criterios   int    `json:"criterios"`
	Ilegivel    bool   `json:"ilegivel,omitempty"`
}

// nomeSeguro deixa só caracteres que não quebram tabela nem viram instrução.
func nomeSeguro(s string) string {
	return reNomeFora.ReplaceAllString(SanitizarTexto(s), "_")
}

// dentro informa se caminho, já resolvido, está dentro de raiz.
func dentro(raiz, caminho string) bool {
	rel, err := filepath.Rel(raiz, caminho)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// PastaDaIniciativa valida o ID (R7), exige que a pasta exista, seja diretório real e
// fique dentro de sdd/discovery (SEG-02). Devolve o caminho resolvido.
func PastaDaIniciativa(dir, iniciativa string) (string, error) {
	caminho, err := layout.Initiative(dir, iniciativa)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(caminho)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("%w: %s", ErrIniciativaInexistente, iniciativa)
		}
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%w: %s não é uma pasta", ErrForaDaIniciativa, iniciativa)
	}
	raiz, err := filepath.EvalSymlinks(layout.Discovery(dir))
	if err != nil {
		return "", err
	}
	resolvido, err := filepath.EvalSymlinks(caminho)
	if err != nil {
		return "", err
	}
	if !dentro(raiz, resolvido) || resolvido == raiz {
		return "", fmt.Errorf("%w: %s", ErrForaDaIniciativa, iniciativa)
	}
	return resolvido, nil
}

var pastasDeSpec = []struct{ pasta, tipo string }{
	{layout.FeaturesDirName, TipoFeature},
	{layout.FixesDirName, TipoFix},
}

// LerSpecs lê features/*.md e fixes/*.md da iniciativa. Spec que não dá para ler
// (link simbólico, erro de leitura) volta com Ilegivel, para ser contada e mostrada.
func LerSpecs(dir, iniciativa string) ([]Spec, error) {
	base, err := PastaDaIniciativa(dir, iniciativa)
	if err != nil {
		return nil, err
	}
	var specs []Spec
	for _, par := range pastasDeSpec {
		lidas, err := lerPasta(base, par.pasta, par.tipo)
		if err != nil {
			return nil, err
		}
		specs = append(specs, lidas...)
		if len(specs) > MaxSpecs {
			return nil, fmt.Errorf("iniciativa com mais de %d specs", MaxSpecs)
		}
	}
	return specs, nil
}

func lerPasta(base, pasta, tipo string) ([]Spec, error) {
	caminho := filepath.Join(base, pasta)
	if info, err := os.Lstat(caminho); err != nil || !info.IsDir() {
		return nil, nil // sem a pasta (ou link no lugar dela) não há specs
	}
	entradas, err := os.ReadDir(caminho)
	if err != nil {
		return nil, err
	}
	var specs []Spec
	for _, e := range entradas {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		s := Spec{Nome: nomeSeguro(e.Name()), Tipo: tipo}
		if !e.Type().IsRegular() {
			s.Ilegivel = true
		} else {
			lerSpec(filepath.Join(caminho, e.Name()), &s)
		}
		specs = append(specs, s)
	}
	return specs, nil
}

// lerSpec preenche bytes, Tamanho e critérios; só olha os primeiros MaxBytesLeituraSpec.
func lerSpec(caminho string, s *Spec) {
	f, err := os.Open(caminho)
	if err != nil {
		s.Ilegivel = true
		return
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil {
		s.Bytes = info.Size()
	}
	buf, err := io.ReadAll(io.LimitReader(f, MaxBytesLeituraSpec))
	if err != nil {
		s.Ilegivel = true
		return
	}
	s.Tamanho, s.TamanhoNota, s.Criterios = analisarSpec(string(buf))
}

// analisarSpec devolve o Tamanho (só P, S, M ou L), a nota quando falta ou é estranho e
// o número de linhas de comando da seção de critérios executáveis.
func analisarSpec(texto string) (tamanho, nota string, criterios int) {
	nota = "sem tamanho"
	emCriterios, emBloco, viuTamanho := false, false, false
	for _, linha := range strings.Split(texto, "\n") {
		linha = strings.TrimRight(linha, "\r")
		if !viuTamanho {
			if m := reTamanho.FindStringSubmatch(linha); m != nil {
				viuTamanho = true
				if v := reValorTam.FindStringSubmatch(strings.TrimSpace(m[1])); v != nil {
					tamanho, nota = v[1], ""
				} else {
					nota = "tamanho não reconhecido"
				}
				continue
			}
		}
		if strings.HasPrefix(linha, "```") {
			emBloco = !emBloco
			continue
		}
		if !emBloco && strings.HasPrefix(linha, "#") {
			emCriterios = strings.Contains(linha, "Critérios de Aceitação Executáveis")
			continue
		}
		if !emCriterios {
			continue
		}
		if t := strings.TrimSpace(linha); emBloco && t != "" && !strings.HasPrefix(t, "#") {
			criterios++
		}
	}
	return tamanho, nota, criterios
}

// TamanhosDoProjeto mapeia o nome do arquivo de cada spec de sdd/discovery para o Tamanho.
// Nome repetido com tamanhos diferentes fica fora (ambíguo). Só o nome base é a chave.
func TamanhosDoProjeto(dir string) map[string]string {
	res := map[string]string{}
	ambiguos := map[string]bool{}
	iniciativas, err := os.ReadDir(layout.Discovery(dir))
	if err != nil {
		return res
	}
	for _, ini := range iniciativas {
		if !ini.IsDir() || !layout.ValidInitiative(ini.Name()) {
			continue
		}
		base := filepath.Join(layout.Discovery(dir), ini.Name())
		for _, par := range pastasDeSpec {
			lidas, err := lerPasta(base, par.pasta, par.tipo)
			if err != nil {
				continue
			}
			for _, s := range lidas {
				if s.Ilegivel || s.Tamanho == "" {
					continue
				}
				if anterior, ok := res[s.Nome]; ok && anterior != s.Tamanho {
					ambiguos[s.Nome] = true
				}
				res[s.Nome] = s.Tamanho
			}
		}
	}
	for n := range ambiguos {
		delete(res, n)
	}
	return res
}

// CelulaTamanho é um grupo de features concluídas: o Tamanho numa origem de medição.
type CelulaTamanho struct {
	Tamanho string
	Medicao string
}

// Historico é a amostra de que a estimativa da iniciativa parte.
type Historico struct {
	Conjunto Conjunto
	// PorTamanho tem um ponto por feature: builder+reviewer somados, na mesma origem de medição.
	PorTamanho map[CelulaTamanho][]Ponto
	// ForaDaCelula conta as features com sessões que não entraram em PorTamanho
	// (sem Tamanho conhecido ou sem builder e reviewer na mesma origem).
	ForaDaCelula int
}

type acumulo struct {
	builder, reviewer *Ponto
}

// ConstruirHistorico separa as sessões por papel (Amostra) e por Tamanho da feature.
// tamanhos mapeia o nome do arquivo da spec para P/S/M/L. Real e estimado nunca se somam.
func ConstruirHistorico(registros []Registro, tamanhos map[string]string) Historico {
	h := Historico{Conjunto: Amostra(registros), PorTamanho: map[CelulaTamanho][]Ponto{}}
	porFeature := map[string]*acumulo{}
	var ordem []string
	for _, r := range registros {
		c := Amostra([]Registro{r}) // mesmo filtro da régua por papel (DUP-01)
		for cel, pontos := range c.Celulas {
			if cel.Papel != PapelBuilder && cel.Papel != PapelReviewer {
				continue
			}
			chave := cel.Medicao + "\x00" + filepath.Base(filepath.ToSlash(r.Sessao.Feature))
			a := porFeature[chave]
			if a == nil {
				a = &acumulo{}
				porFeature[chave] = a
				ordem = append(ordem, chave)
			}
			alvo := &a.builder
			if cel.Papel == PapelReviewer {
				alvo = &a.reviewer
			}
			for _, p := range pontos {
				if *alvo == nil {
					cp := p
					*alvo = &cp
					continue
				}
				(*alvo).Total = somaSaturada((*alvo).Total, p.Total)
				(*alvo).Cache = somaSaturada((*alvo).Cache, p.Cache)
			}
		}
	}
	sort.Strings(ordem)
	for _, chave := range ordem {
		a := porFeature[chave]
		medicao, nome, _ := strings.Cut(chave, "\x00")
		tam := tamanhos[nome]
		if tam == "" || a.builder == nil || a.reviewer == nil {
			h.ForaDaCelula++
			continue
		}
		k := CelulaTamanho{Tamanho: tam, Medicao: medicao}
		h.PorTamanho[k] = append(h.PorTamanho[k], Ponto{
			Total: somaSaturada(a.builder.Total, a.reviewer.Total),
			Cache: somaSaturada(a.builder.Cache, a.reviewer.Cache),
		})
	}
	return h
}

// FeatureEstimada é a estimativa de uma spec.
type FeatureEstimada struct {
	Nome      string `json:"nome"`
	Tipo      string `json:"tipo"`
	Tamanho   string `json:"tamanho,omitempty"`
	Bytes     int64  `json:"bytes"`
	Criterios int    `json:"criterios"`
	Origem    string `json:"origem"`
	Medicao   string `json:"medicao,omitempty"`
	Rotulo    string `json:"rotulo"`
	N         int    `json:"n"`
	Faixa     string `json:"faixa,omitempty"` // "p25-p75" ou "min-max"
	Mediana   *int64 `json:"mediana,omitempty"`
	Baixo     *int64 `json:"baixo,omitempty"`
	Alto      *int64 `json:"alto,omitempty"`
	Nota      string `json:"nota,omitempty"`
}

// Ilegivel informa se a spec não pôde ser lida.
func (f FeatureEstimada) Ilegivel() bool { return f.Nota == notaIlegivel }

// Total soma as features de uma origem de medição.
type Total struct {
	Medicao  string `json:"medicao"`
	Features int    `json:"features"`
	Mediana  int64  `json:"mediana"`
	Baixo    int64  `json:"baixo"`
	Alto     int64  `json:"alto"`
}

// ResumoAmostra descreve o que ficou fora, sempre mostrado.
type ResumoAmostra struct {
	Usadas       int       `json:"usadas"`
	Descartadas  Descartes `json:"descartadas"`
	ForaDaCelula int       `json:"features_fora_da_celula"`
	Inicio       string    `json:"inicio,omitempty"`
	Fim          string    `json:"fim,omitempty"`
}

// Estimativa é o conteúdo de estimativa.md (base da feat-110-04).
type Estimativa struct {
	Versao         int               `json:"versao"`
	Iniciativa     string            `json:"iniciativa"`
	Data           string            `json:"data"`
	Congelada      bool              `json:"congelada"`
	DefinicaoToken string            `json:"definicao_token"`
	Metodo         string            `json:"metodo_percentil"`
	FraseSoma      string            `json:"frase_soma"`
	Amostra        ResumoAmostra     `json:"amostra"`
	Features       []FeatureEstimada `json:"features"`
	Totais         []Total           `json:"totais"`
	SemEstimativa  int               `json:"sem_estimativa"`
	Ilegiveis      int               `json:"specs_ilegiveis"`
}

// EstimarIniciativa estima cada spec (R2) e soma o total (R3).
func EstimarIniciativa(iniciativa string, specs []Spec, h Historico, hoje time.Time) Estimativa {
	e := Estimativa{
		Versao: VersaoArquivo, Iniciativa: nomeSeguro(iniciativa), Data: hoje.UTC().Format("2006-01-02"),
		DefinicaoToken: DefinicaoToken, Metodo: MetodoPercentil, FraseSoma: FraseSoma,
		Features: []FeatureEstimada{}, Totais: []Total{},
	}
	e.Amostra = ResumoAmostra{Descartadas: h.Conjunto.Descartes, ForaDaCelula: h.ForaDaCelula}
	for _, pontos := range h.Conjunto.Celulas {
		e.Amostra.Usadas += len(pontos)
	}
	if !h.Conjunto.Inicio.IsZero() {
		e.Amostra.Inicio = h.Conjunto.Inicio.UTC().Format("2006-01-02")
		e.Amostra.Fim = h.Conjunto.Fim.UTC().Format("2006-01-02")
	}

	totais := map[string]*Total{}
	for _, s := range specs {
		f := estimarSpec(s, h)
		e.Features = append(e.Features, f)
		if f.Ilegivel() {
			e.Ilegiveis++
		}
		if f.Mediana == nil {
			e.SemEstimativa++
			continue
		}
		t := totais[f.Medicao]
		if t == nil {
			t = &Total{Medicao: f.Medicao}
			totais[f.Medicao] = t
		}
		t.Features++
		t.Mediana = somaSaturada(t.Mediana, *f.Mediana)
		t.Baixo = somaSaturada(t.Baixo, *f.Baixo)
		t.Alto = somaSaturada(t.Alto, *f.Alto)
	}
	for _, m := range []string{MedicaoReal, MedicaoEstimado} {
		if t := totais[m]; t != nil {
			e.Totais = append(e.Totais, *t)
		}
	}
	return e
}

func estimarSpec(s Spec, h Historico) FeatureEstimada {
	f := FeatureEstimada{Nome: s.Nome, Tipo: s.Tipo, Tamanho: s.Tamanho, Bytes: s.Bytes, Criterios: s.Criterios,
		Origem: OrigemNenhuma, Rotulo: RotuloSemEstimativa, Nota: s.TamanhoNota}
	if s.Ilegivel {
		f.Nota = notaIlegivel
		return f
	}
	comTamanho := s.Tipo == TipoFeature && s.Tamanho != ""
	for _, medicao := range []string{MedicaoReal, MedicaoEstimado} {
		if comTamanho {
			r := Faixa(h.PorTamanho[CelulaTamanho{Tamanho: s.Tamanho, Medicao: medicao}])
			if r.N >= LimiarSemEstimativa {
				return preencher(f, OrigemCelula, medicao, r, "")
			}
		}
		if r, ok := faixaDoPapel(s.Tipo, h, medicao); ok {
			nota := f.Nota
			if comTamanho {
				nota = "sem amostra para o tamanho " + s.Tamanho
			}
			return preencher(f, OrigemPapel, medicao, r, nota)
		}
	}
	return f
}

// faixaDoPapel usa builder+reviewer (feature) ou fix, numa origem só; soma as faixas dos papéis.
func faixaDoPapel(tipo string, h Historico, medicao string) (Resultado, bool) {
	papeis := []string{PapelBuilder, PapelReviewer}
	if tipo == TipoFix {
		papeis = []string{PapelFix}
	}
	var soma Resultado
	for i, p := range papeis {
		r := Faixa(h.Conjunto.Celulas[Celula{Papel: p, Medicao: medicao}])
		if r.Mediana == nil {
			return Resultado{}, false
		}
		if i == 0 {
			soma = r
			continue
		}
		soma = somarFaixas(soma, r)
	}
	return soma, true
}

// somarFaixas soma dois papéis; n e rótulo são os do mais fraco, e p25-p75 só vale se os dois a têm.
func somarFaixas(a, b Resultado) Resultado {
	r := Resultado{N: min(a.N, b.N), Rotulo: RotuloFaixa}
	if a.P25 == nil || b.P25 == nil {
		r.Rotulo = RotuloAmostraPequena
	} else {
		r.P25 = ptr(somaSaturada(*a.P25, *b.P25))
		r.P75 = ptr(somaSaturada(*a.P75, *b.P75))
	}
	r.Mediana = ptr(somaSaturada(*a.Mediana, *b.Mediana))
	r.Min = ptr(somaSaturada(*a.Min, *b.Min))
	r.Max = ptr(somaSaturada(*a.Max, *b.Max))
	return r
}

func preencher(f FeatureEstimada, origem, medicao string, r Resultado, nota string) FeatureEstimada {
	f.Origem, f.Medicao, f.Rotulo, f.N, f.Nota = origem, medicao, r.Rotulo, r.N, nota
	f.Mediana = r.Mediana
	if r.P25 != nil {
		f.Faixa, f.Baixo, f.Alto = "p25-p75", r.P25, r.P75
	} else {
		f.Faixa, f.Baixo, f.Alto = "min-max", r.Min, r.Max
	}
	return f
}
