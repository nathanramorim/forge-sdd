package estimativa

import (
	"math"
	"sort"
)

// Limiares de amostra (Gate 1 de 20/11, RN-2).
const (
	LimiarSemEstimativa  = 5
	LimiarAmostraPequena = 15
)

// Rótulos da régua.
const (
	RotuloSemEstimativa  = "sem estimativa"
	RotuloAmostraPequena = "amostra pequena"
	RotuloFaixa          = "faixa p25-p75"
)

// Resultado é a faixa de uma célula. Os ponteiros ficam nulos quando o n não permite o número:
// abaixo de 5 pontos só `Observados` é preenchido (nunca número inventado).
type Resultado struct {
	N            int     `json:"n"`
	Rotulo       string  `json:"rotulo"`
	Mediana      *int64  `json:"mediana,omitempty"`
	P25          *int64  `json:"p25,omitempty"`
	P75          *int64  `json:"p75,omitempty"`
	Min          *int64  `json:"min,omitempty"`
	Max          *int64  `json:"max,omitempty"`
	MedianaCache *int64  `json:"mediana_cache,omitempty"`
	Observados   []int64 `json:"observados,omitempty"`
	Modelo       string  `json:"modelo_mais_usado,omitempty"`
}

// Faixa calcula a faixa de uma célula. Não soma células: quem chama passa só pontos de uma origem.
func Faixa(pontos []Ponto) Resultado {
	n := len(pontos)
	f := Resultado{N: n, Rotulo: RotuloSemEstimativa}
	valores := make([]int64, n)
	for i, p := range pontos {
		valores[i] = p.Total
	}
	sort.Slice(valores, func(i, j int) bool { return valores[i] < valores[j] })
	if n < LimiarSemEstimativa {
		f.Observados = valores
		return f
	}

	f.Mediana = ptr(percentil(valores, 0.5))
	f.Min = ptr(valores[0])
	f.Max = ptr(valores[n-1])
	if n < LimiarAmostraPequena {
		f.Rotulo = RotuloAmostraPequena
	} else {
		f.Rotulo = RotuloFaixa
		f.P25 = ptr(percentil(valores, 0.25))
		f.P75 = ptr(percentil(valores, 0.75))
	}

	// Sessões sem cache entram como zero, para a mediana descrever o conjunto todo.
	cache := make([]int64, n)
	temCache := false
	for i, p := range pontos {
		cache[i] = p.Cache
		temCache = temCache || p.Cache > 0
	}
	if temCache {
		sort.Slice(cache, func(i, j int) bool { return cache[i] < cache[j] })
		f.MedianaCache = ptr(percentil(cache, 0.5))
	}
	f.Modelo = modeloMaisUsado(pontos)
	return f
}

// percentil usa interpolação linear sobre valores ordenados e não vazios; a
// diferença entre vizinhos é calculada em int64 sem estourar (valores >= 0).
func percentil(ordenados []int64, q float64) int64 {
	pos := q * float64(len(ordenados)-1)
	i := int(math.Floor(pos))
	if i >= len(ordenados)-1 {
		return ordenados[len(ordenados)-1]
	}
	lo, hi := ordenados[i], ordenados[i+1]
	dif := hi - lo
	passo := math.Round(float64(dif) * (pos - float64(i)))
	if passo >= float64(dif) {
		return hi
	}
	return lo + int64(passo)
}

// modeloMaisUsado olha só as sessões `approved` (R5); empate fica com o nome menor.
func modeloMaisUsado(pontos []Ponto) string {
	cont := map[string]int{}
	for _, p := range pontos {
		if m := SanitizarTexto(p.Modelo); p.Outcome == "approved" && m != "" {
			cont[m]++
		}
	}
	melhor, n := "", 0
	for m, c := range cont {
		if c > n || (c == n && m < melhor) {
			melhor, n = m, c
		}
	}
	return melhor
}

func ptr(v int64) *int64 { return &v }
