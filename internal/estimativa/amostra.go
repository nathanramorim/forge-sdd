// Package estimativa calcula a régua de tokens por papel a partir das sessões
// já registradas em sdd/.metrics. É regra pura: não lê nem grava arquivos.
package estimativa

import (
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/monitor"
)

// Papéis da régua.
const (
	PapelDiscovery = "discovery"
	PapelBuilder   = "builder"
	PapelReviewer  = "reviewer"
	PapelFix       = "fix"
)

// Papeis é a ordem em que a régua mostra os papéis.
var Papeis = []string{PapelDiscovery, PapelBuilder, PapelReviewer, PapelFix}

// Origem da medição: real e estimado nunca se misturam (ADR-0014).
const (
	MedicaoReal     = "real"
	MedicaoEstimado = "estimado"
)

// Registro é uma sessão lida de sdd/.metrics com a data tirada do nome do arquivo (zero se desconhecida).
type Registro struct {
	Sessao monitor.SessionMetrics
	Data   time.Time
}

// Celula identifica um grupo da amostra: um papel numa origem de medição.
type Celula struct {
	Papel   string
	Medicao string
}

// Ponto é uma sessão aceita na amostra.
type Ponto struct {
	Total   int64 // entrada + saída
	Cache   int64 // leitura + criação de cache
	Modelo  string
	Outcome string
	Data    time.Time
}

// Descartes conta as sessões que ficaram fora da amostra, por motivo.
type Descartes struct {
	Resumo    int `json:"resumo"`
	Zeradas   int `json:"zeradas"`
	SemPapel  int `json:"sem_papel"`
	Invalidas int `json:"invalidas"`
	// Ilegiveis são os arquivos que não viraram sessão (JSON inválido, tipo errado, vazio); quem lê os preenche.
	Ilegiveis int `json:"ilegiveis"`
}

// Total soma os descartes.
func (d Descartes) Total() int { return d.Resumo + d.Zeradas + d.SemPapel + d.Invalidas + d.Ilegiveis }

// Conjunto é o resultado da separação das sessões em células.
type Conjunto struct {
	Celulas   map[Celula][]Ponto
	Descartes Descartes
	Inicio    time.Time // primeira data da amostra aceita (zero se nenhuma tem data)
	Fim       time.Time
}

// Papel decide o papel da sessão: fix pelo nome do arquivo da spec, discovery
// pelo bloco `spec`, e o resto pelo último agente reconhecido do `agent_path`.
// Devolve vazio quando não há como decidir (sessão sem papel).
func Papel(m monitor.SessionMetrics) string {
	feature := filepath.ToSlash(m.Feature)
	if monitor.ClassificarSessao(feature) == "fix" || strings.HasPrefix(filepath.Base(feature), "fix-") {
		return PapelFix
	}
	if m.Spec != nil {
		return PapelDiscovery
	}
	for i := len(m.AgentPath) - 1; i >= 0; i-- {
		if p := monitor.NormalizeRole(m.AgentPath[i]); p != "" {
			return p
		}
	}
	return ""
}

// Amostra separa as sessões por papel e origem de medição. Descarta o resumo do
// archive, as sessões com tokens zerados ou negativos e as sem papel; registros
// sem `medicao` contam como estimados, como em monitor.SumUsage.
func Amostra(registros []Registro) Conjunto {
	r := Conjunto{Celulas: map[Celula][]Ponto{}}
	for _, reg := range registros {
		m := reg.Sessao
		if m.Medicao == monitor.MedicaoResumo {
			r.Descartes.Resumo++
			continue
		}
		if m.TokensInput < 0 || m.TokensOutput < 0 || m.TokensCacheRead < 0 || m.TokensCacheCreation < 0 {
			r.Descartes.Invalidas++
			continue
		}
		total := somaSaturada(int64(m.TokensInput), int64(m.TokensOutput))
		cache := somaSaturada(int64(m.TokensCacheRead), int64(m.TokensCacheCreation))
		if total == 0 && cache == 0 {
			r.Descartes.Zeradas++
			continue
		}
		papel := Papel(m)
		if papel == "" {
			r.Descartes.SemPapel++
			continue
		}
		medicao := MedicaoEstimado
		if m.Medicao == monitor.MedicaoReal {
			medicao = MedicaoReal
		}
		c := Celula{Papel: papel, Medicao: medicao}
		r.Celulas[c] = append(r.Celulas[c], Ponto{Total: total, Cache: cache, Modelo: m.Model, Outcome: m.Outcome, Data: reg.Data})
		if !reg.Data.IsZero() {
			if r.Inicio.IsZero() || reg.Data.Before(r.Inicio) {
				r.Inicio = reg.Data
			}
			if r.Fim.IsZero() || reg.Data.After(r.Fim) {
				r.Fim = reg.Data
			}
		}
	}
	return r
}

func somaSaturada(a, b int64) int64 {
	if a > math.MaxInt64-b {
		return math.MaxInt64
	}
	return a + b
}
