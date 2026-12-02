package estimativa

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/monitor"
)

// Metas da régua (decisão 5 de 02/12/2026; revisáveis).
const (
	// LimiarCalibrada é o n de features avaliadas, com medição real, a partir do qual a régua sai de "calibrando".
	LimiarCalibrada = 15
	// MetaErroMedianoPct é o maior erro mediano, em %, que ainda deixa a régua "calibrada".
	MetaErroMedianoPct = 40

	RotuloCalibrando = "calibrando"
	RotuloCalibrada  = "calibrada"

	// MaxIniciativasCalibracao limita quantas pastas de iniciativa a calibração lê (SEG-01).
	MaxIniciativasCalibracao = 2000
	// MaxMaioresDiferencas é quantas diferenças a saída mostra.
	MaxMaioresDiferencas = 5
	// MaxNomesListados limita os nomes de features guardados na lista de fora do erro.
	MaxNomesListados = 50
	// MaxErroPct é o teto do erro mostrado em %; no teto a saída diz "mais de".
	MaxErroPct = 1_000_000_000

	MetodoCalibracao = "erro relativo por feature = |real − estimado| / real; erro mediano = mediana desses erros (média dos dois do meio quando n é par), arredondado para inteiro em %; real = soma das sessões de medição real (builder+reviewer; fix para fix)"
)

// Diferenca é o estimado contra o real de uma feature avaliada.
type Diferenca struct {
	Iniciativa string  `json:"iniciativa"`
	Nome       string  `json:"nome"`
	Estimado   int64   `json:"estimado"`
	Real       int64   `json:"real"`
	Erro       float64 `json:"erro"` // fração: 0,25 = 25 %
	ErroPct    int64   `json:"erro_pct"`
}

// DescartesLeitura conta o que a leitura deixou de usar, sempre mostrado.
type DescartesLeitura struct {
	Ilegiveis        int  `json:"ilegiveis"`         // JSON malformado, versão errada, grande demais
	Recusados        int  `json:"recusados"`         // link simbólico ou não é arquivo comum
	Rascunhos        int  `json:"rascunhos"`         // estimativa.md sem o carimbo congelada
	SessoesInvalidas int  `json:"sessoes_invalidas"` // sessões das features com valores inválidos, zeradas ou sem papel
	Truncada         bool `json:"truncada,omitempty"`
}

// Calibracao é o resultado de comparar o estimado congelado com o real gasto.
type Calibracao struct {
	Avaliadas        int              `json:"avaliadas"`
	ErroMediano      float64          `json:"erro_mediano"`
	ErroMedianoPct   int64            `json:"erro_mediano_pct"`
	Rotulo           string           `json:"rotulo"`
	Metodo           string           `json:"metodo"`
	Definicao        string           `json:"definicao_token"`
	MaioresDiferenca []Diferenca      `json:"maiores_diferencas"`
	Iniciativas      int              `json:"iniciativas_lidas"`
	SemMedicaoReal   int              `json:"sem_medicao_real"`
	NomesSemReal     []string         `json:"sem_medicao_real_nomes,omitempty"`
	SemSessoes       int              `json:"sem_sessoes"`
	SemEstimativa    int              `json:"sem_estimativa"`
	Incompletas      int              `json:"real_incompleto"` // só builder ou só reviewer com medição real
	Invalidas        int              `json:"estimativas_invalidas"`
	Ambiguas         int              `json:"nomes_ambiguos"`
	Leitura          DescartesLeitura `json:"descartes_leitura"`
}

type chaveFeature struct{ iniciativa, nome string }

type somaReal struct {
	builder, reviewer, fix int64
	temB, temR, temF       bool
	estimadas              int
}

// Calibrar compara a mediana estimada de cada feature (estimativas congeladas) com o real
// gasto nas sessões da mesma feature, ligadas pelo nome-base do arquivo da spec (como a
// estimativa da iniciativa faz). Só medição real conta; real e estimado nunca se misturam.
// Regra pura: não lê nem grava arquivos.
func Calibrar(estimativas []Estimativa, sessoes []monitor.SessionMetrics) Calibracao {
	c := Calibracao{Rotulo: RotuloCalibrando, Metodo: MetodoCalibracao, Definicao: DefinicaoToken, MaioresDiferenca: []Diferenca{}}
	c.Iniciativas = len(estimativas)

	porNome := map[string][]chaveFeature{}
	feats := map[chaveFeature]FeatureEstimada{}
	var ordem []chaveFeature
	for _, e := range estimativas {
		for _, f := range e.Features {
			k := chaveFeature{e.Iniciativa, f.Nome}
			if _, ok := feats[k]; ok {
				continue
			}
			feats[k] = f
			ordem = append(ordem, k)
			porNome[f.Nome] = append(porNome[f.Nome], k)
		}
	}
	ambiguo := map[string]bool{}
	for nome, ks := range porNome {
		for _, k := range ks[1:] {
			a, b := feats[ks[0]], feats[k]
			if a.Tamanho != b.Tamanho || a.Tipo != b.Tipo || !mesmaMediana(a.Mediana, b.Mediana) {
				ambiguo[nome] = true
			}
		}
	}

	somas := map[chaveFeature]*somaReal{}
	for _, m := range sessoes {
		nome := filepath.Base(filepath.ToSlash(m.Feature))
		ks := porNome[nome]
		if len(ks) == 0 || ambiguo[nome] {
			continue
		}
		conj := Amostra([]Registro{{Sessao: m}}) // mesmo filtro da régua (DUP-01)
		c.Leitura.SessoesInvalidas += conj.Descartes.Total() - conj.Descartes.Resumo
		for cel, pontos := range conj.Celulas {
			s := somas[ks[0]]
			if s == nil {
				s = &somaReal{}
				somas[ks[0]] = s
			}
			for _, p := range pontos {
				acumular(s, cel, p.Total)
			}
		}
	}

	var erros []float64
	contouAmbiguo := map[string]bool{}
	for _, k := range ordem {
		f := feats[k]
		if ambiguo[k.nome] {
			if !contouAmbiguo[k.nome] {
				contouAmbiguo[k.nome] = true
				c.Ambiguas++
			}
			continue
		}
		if f.Mediana == nil {
			c.SemEstimativa++
			continue
		}
		if *f.Mediana <= 0 {
			c.Invalidas++
			continue
		}
		real, estado := realDaFeature(f.Tipo, somas[k])
		switch estado {
		case estadoSemSessoes:
			c.SemSessoes++
		case estadoSoEstimado:
			c.SemMedicaoReal++
			if len(c.NomesSemReal) < MaxNomesListados {
				c.NomesSemReal = append(c.NomesSemReal, k.nome)
			}
		case estadoIncompleto:
			c.Incompletas++
		case estadoOK:
			erro := float64(absDiff(real, *f.Mediana)) / float64(real)
			if math.IsNaN(erro) || math.IsInf(erro, 0) {
				c.Invalidas++
				continue
			}
			erros = append(erros, erro)
			c.MaioresDiferenca = append(c.MaioresDiferenca, Diferenca{
				Iniciativa: k.iniciativa, Nome: k.nome, Estimado: *f.Mediana, Real: real, Erro: erro, ErroPct: pct(erro),
			})
		}
	}
	c.Avaliadas = len(erros)
	if c.Avaliadas > 0 {
		c.ErroMediano = medianaFloat(erros)
		c.ErroMedianoPct = pct(c.ErroMediano)
	}
	sort.SliceStable(c.MaioresDiferenca, func(i, j int) bool {
		a, b := c.MaioresDiferenca[i], c.MaioresDiferenca[j]
		if a.Erro != b.Erro {
			return a.Erro > b.Erro
		}
		return a.Iniciativa+"/"+a.Nome < b.Iniciativa+"/"+b.Nome
	})
	if len(c.MaioresDiferenca) > MaxMaioresDiferencas {
		c.MaioresDiferenca = c.MaioresDiferenca[:MaxMaioresDiferencas]
	}
	c.Rotulo = Rotulo(c)
	return c
}

// Rotulo é o rótulo da régua (R4): calibrando enquanto há menos de 15 features avaliadas;
// a partir de 15, calibrada se o erro mediano (em % inteiro) é de até 40, senão fora da meta.
func Rotulo(c Calibracao) string {
	if c.Avaliadas < LimiarCalibrada {
		return RotuloCalibrando
	}
	if c.ErroMedianoPct <= MetaErroMedianoPct {
		return RotuloCalibrada
	}
	if c.ErroMedianoPct >= MaxErroPct {
		return fmt.Sprintf("fora da meta (erro mediano mais de %d %%)", int64(MaxErroPct-1))
	}
	return fmt.Sprintf("fora da meta (erro mediano %d %%)", c.ErroMedianoPct)
}

const (
	estadoOK = iota
	estadoSemSessoes
	estadoSoEstimado
	estadoIncompleto
)

func acumular(s *somaReal, cel Celula, total int64) {
	if cel.Medicao != MedicaoReal {
		s.estimadas++
		return
	}
	switch cel.Papel {
	case PapelBuilder:
		s.builder, s.temB = somaSaturada(s.builder, total), true
	case PapelReviewer:
		s.reviewer, s.temR = somaSaturada(s.reviewer, total), true
	case PapelFix:
		s.fix, s.temF = somaSaturada(s.fix, total), true
	}
}

// realDaFeature soma o real do que a estimativa cobre: builder+reviewer numa feature (os dois
// precisam existir, como no histórico por tamanho) e fix num fix.
func realDaFeature(tipo string, s *somaReal) (int64, int) {
	if s == nil {
		return 0, estadoSemSessoes
	}
	var real int64
	var completo, algum bool
	if tipo == TipoFix {
		real, completo, algum = s.fix, s.temF, s.temF
	} else {
		real, completo, algum = somaSaturada(s.builder, s.reviewer), s.temB && s.temR, s.temB || s.temR
	}
	switch {
	case !algum && s.estimadas > 0:
		return 0, estadoSoEstimado
	case !algum:
		return 0, estadoSemSessoes
	case !completo || real <= 0:
		return 0, estadoIncompleto
	}
	return real, estadoOK
}

func mesmaMediana(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func absDiff(a, b int64) uint64 {
	if a > b {
		return uint64(a) - uint64(b)
	}
	return uint64(b) - uint64(a)
}

func pct(erro float64) int64 {
	v := math.Round(erro * 100)
	if v >= MaxErroPct {
		return MaxErroPct
	}
	return int64(v)
}

func medianaFloat(v []float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return s[n/2-1] + (s[n/2]-s[n/2-1])/2
}

// LerCongeladas lê os estimativa.md congelados de sdd/discovery/* e sdd/archive/discovery/*.
// O que não dá para usar é contado em DescartesLeitura, nunca escondido. Somente leitura.
func LerCongeladas(dir string) ([]Estimativa, DescartesLeitura) {
	var res []Estimativa
	var d DescartesLeitura
	lidas := 0
	raizes := []string{layout.Discovery(dir), filepath.Join(layout.Archive(dir), layout.DiscoveryDirName)}
	for _, raiz := range raizes {
		info, err := os.Lstat(raiz)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			d.Recusados++ // link simbólico no lugar da pasta
			continue
		}
		entradas, err := os.ReadDir(raiz)
		if err != nil {
			d.Ilegiveis++
			continue
		}
		for _, e := range entradas {
			if !layout.ValidInitiative(e.Name()) {
				continue
			}
			if lidas >= MaxIniciativasCalibracao {
				d.Truncada = true
				return res, d
			}
			if !e.IsDir() {
				if e.Type()&os.ModeSymlink != 0 {
					d.Recusados++ // link simbólico no lugar da pasta da iniciativa
				}
				continue
			}
			lidas++
			est, estado := lerCongelada(filepath.Join(raiz, e.Name(), NomeArquivo))
			switch estado {
			case leituraOK:
				est.Iniciativa = e.Name() // a pasta manda, não o que o arquivo diz
				res = append(res, est)
			case leituraRascunho:
				d.Rascunhos++
			case leituraRecusada:
				d.Recusados++
			case leituraIlegivel:
				d.Ilegiveis++
			}
		}
	}
	return res, d
}

const (
	leituraAusente = iota
	leituraOK
	leituraRascunho
	leituraRecusada
	leituraIlegivel
)

func lerCongelada(alvo string) (Estimativa, int) {
	info, err := os.Lstat(alvo)
	if err != nil {
		if os.IsNotExist(err) {
			return Estimativa{}, leituraAusente
		}
		return Estimativa{}, leituraIlegivel
	}
	if !info.Mode().IsRegular() {
		return Estimativa{}, leituraRecusada
	}
	est, err := lerArquivo(alvo)
	if err != nil {
		return Estimativa{}, leituraIlegivel
	}
	if !est.Congelada {
		return Estimativa{}, leituraRascunho
	}
	return est, leituraOK
}
