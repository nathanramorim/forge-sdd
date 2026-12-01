package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/licoes"
)

const (
	// MinFeaturesReincidencia é a regra de três (DUP-05), contada por features distintas.
	MinFeaturesReincidencia = 3
	// MotivoReincidencia é o reason do candidate_skill preenchido pelo Go.
	MotivoReincidencia  = "DUP-05"
	prefixoReincidencia = "reincidencia-"
	// tetoCorrecao limita cada passo gerado: o texto vem do parecer (dado não confiável).
	tetoCorrecao = 300
	tetoPassos   = 10
)

// Proposta é uma skill de reincidência: gerada (Criada) ou, com dryRun, só listada.
type Proposta struct {
	Slug       string   `json:"slug"`
	Assinatura string   `json:"assinatura"`
	Regra      string   `json:"regra"`
	Padrao     string   `json:"padrao"`
	Features   []string `json:"features"`
	Caminho    string   `json:"caminho"`
	Criada     bool     `json:"criada"`
}

// SlugReincidencia é o slug da skill de uma assinatura: reincidencia-<regra-minúscula>-<padrao>.
func SlugReincidencia(regra, padrao string) string {
	return prefixoReincidencia + strings.ToLower(strings.TrimSpace(regra)) + "-" + strings.TrimSpace(padrao)
}

func caminhoRelativo(slug string) string {
	return filepath.ToSlash(filepath.Join(".agents", "skills", slug, "SKILL.md"))
}

// assinaturasComSkill devolve as assinaturas que já têm skill proposed ou approved.
func assinaturasComSkill(dir string) (map[string]string, error) {
	lista, err := List(dir)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, sk := range lista {
		if sk.Assinatura != "" && (sk.Status == StatusProposed || sk.Status == StatusApproved) {
			out[sk.Assinatura] = sk.Status
		}
	}
	return out, nil
}

// ProporReincidencias propõe uma skill (status proposed, nunca approved: GOV-03) para cada
// assinatura vista em 3 ou mais features distintas que ainda não tem skill com a mesma
// assinatura (feat-106-41b). Com dryRun só lista. Não sincroniza adaptadores: isso é do
// forge skills approve, que fica com o dono.
func ProporReincidencias(dir string, dryRun bool) ([]Proposta, error) {
	occ, err := licoes.Ocorrencias(dir)
	if err != nil {
		return nil, err
	}
	existentes, err := assinaturasComSkill(dir)
	if err != nil {
		return nil, err
	}
	sigs := make([]string, 0, len(occ))
	for sig := range occ {
		sigs = append(sigs, sig)
	}
	sort.Strings(sigs)
	propostas := []Proposta{}
	for _, sig := range sigs {
		o := occ[sig]
		if len(o.Features) < MinFeaturesReincidencia || existentes[sig] != "" {
			continue
		}
		slug := SlugReincidencia(o.Regra, o.Padrao)
		if ValidateSlug(slug) != nil {
			continue
		}
		// Uma pasta com o mesmo slug (manual ou de outra assinatura) não é sobrescrita.
		if _, err := os.Lstat(filepath.Join(dir, ".agents", "skills", slug)); err == nil {
			continue
		}
		p := Proposta{Slug: slug, Assinatura: sig, Regra: o.Regra, Padrao: o.Padrao, Features: o.Features, Caminho: caminhoRelativo(slug)}
		if !dryRun {
			if _, err := propor(dir, slug, descricaoReincidencia(o), corpoReincidencia(dir, o), sig); err != nil {
				return propostas, fmt.Errorf("skill de %s não proposta: %w", sig, err)
			}
			p.Criada = true
		}
		propostas = append(propostas, p)
	}
	return propostas, nil
}

func descricaoReincidencia(o licoes.Ocorrencia) string {
	return fmt.Sprintf("Evita `%s` (`%s`), visto em %d features", o.Padrao, o.Regra, len(o.Features))
}

func corpoReincidencia(dir string, o licoes.Ocorrencia) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Proposta pelo forge-sdd (`DUP-05`, `GOV-03`): a assinatura `%s` apareceu em %d features (%s). Só vale depois de `forge skills approve`.\n\n",
		o.Assinatura, len(o.Features), strings.Join(o.Features, ", "))
	b.WriteString("## Passos\n\n")
	correcoes := o.Correcoes(dir)
	if len(correcoes) == 0 {
		fmt.Fprintf(&b, "1. Releia os pareceres da assinatura e evite `%s`.\n", o.Padrao)
	}
	for i, c := range correcoes {
		if i == tetoPassos {
			break
		}
		fmt.Fprintf(&b, "%d. %s (%s)\n", i+1, cortar(c.Texto, tetoCorrecao), c.Parecer)
	}
	return b.String()
}

func cortar(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// CandidatoDoParecer devolve o candidate_skill que o Go preenche quando uma assinatura dos
// achados chega a 3 features contando a feature deste parecer (feat-106-41b), ou nil. Assinatura
// que já tem skill approved não gera candidato. Sem feature, nil: não dá para contar.
func CandidatoDoParecer(dir, feature string, achados []harness.Retorno) (*harness.CandidateSkill, error) {
	feature = strings.TrimSpace(feature)
	if feature == "" {
		return nil, nil
	}
	var sigs []string
	for _, a := range achados {
		if sig := licoes.AssinaturaDe(a); sig != "" {
			sigs = append(sigs, sig)
		}
	}
	if len(sigs) == 0 {
		return nil, nil
	}
	occ, err := licoes.Ocorrencias(dir)
	if err != nil {
		return nil, err
	}
	existentes, err := assinaturasComSkill(dir)
	if err != nil {
		return nil, err
	}
	for _, sig := range sigs {
		if existentes[sig] == StatusApproved {
			continue
		}
		features := map[string]bool{feature: true}
		for _, f := range occ[sig].Features {
			features[f] = true
		}
		if len(features) < MinFeaturesReincidencia {
			continue
		}
		regra, padrao, _ := strings.Cut(sig, "/")
		slug := SlugReincidencia(regra, padrao)
		return &harness.CandidateSkill{Name: slug, Reason: MotivoReincidencia, ProposedPath: caminhoRelativo(slug)}, nil
	}
	return nil, nil
}
