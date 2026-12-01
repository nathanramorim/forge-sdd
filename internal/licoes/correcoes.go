package licoes

import (
	"path/filepath"

	"github.com/forge-sdd/cli/internal/harness"
)

// Correcao é uma correção distinta de uma assinatura, com o parecer de onde veio.
type Correcao struct {
	Texto   string `json:"texto"`
	Parecer string `json:"parecer"`
}

// AssinaturaDe devolve a assinatura de um achado que conta para repetição, ou "" (a mesma regra
// de RegistrarRepeticoes).
func AssinaturaDe(a harness.Retorno) string {
	return assinaturaDoAchado(a.Regra, a.Padrao, a.Classificacao)
}

// Correcoes relê os pareceres da ocorrência e devolve as correções distintas dos achados com a
// assinatura dela, na ordem dos pareceres, cada uma numa linha só (feat-106-41b). Parecer que
// sumiu ou ficou ilegível é ignorado.
func (o Ocorrencia) Correcoes(dir string) []Correcao {
	var out []Correcao
	vistas := map[string]bool{}
	for _, rel := range o.Pareceres {
		arq := filepath.FromSlash(rel)
		if !filepath.IsAbs(arq) {
			arq = filepath.Join(dir, arq)
		}
		p, ok := lerParecer(arq)
		if !ok {
			continue
		}
		for _, a := range p.Achados {
			if assinaturaDoAchado(a.Regra, a.Padrao, a.Classificacao) != o.Assinatura {
				continue
			}
			texto := umaLinha(a.Correcao)
			if texto == "" || vistas[texto] {
				continue
			}
			vistas[texto] = true
			out = append(out, Correcao{Texto: texto, Parecer: rel})
		}
	}
	return out
}
