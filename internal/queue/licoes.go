package queue

import (
	"fmt"
	"strings"

	"github.com/forge-sdd/cli/internal/licoes"
	"github.com/forge-sdd/cli/internal/skills"
)

// registrarLicoes grava, depois de o parecer estar publicado, a lição de cada achado repetido em
// outra feature (fix-106-41a). O parecer já valeu: a falha na lição vira aviso, não erro.
func registrarLicoes(dir, feature, arquivo string, v Verdict, res *Registro) {
	linhas, err := licoes.RegistrarRepeticoes(dir, feature, arquivo, v.Achados)
	res.Licoes = linhas
	if err != nil {
		res.Avisos = append(res.Avisos, err.Error())
	}
}

// featureDoRegistro é a feature carimbada (com --head) ou, sem ela, a task da fila.
func featureDoRegistro(v Verdict, taskID string) string {
	if f := strings.TrimSpace(v.Feature); f != "" {
		return f
	}
	return taskID
}

// preencherCandidato preenche o candidate_skill antes da gravação quando uma assinatura do
// parecer chega a 3 features (feat-106-41b). O candidate_skill vindo do agente é mantido; a falha
// na contagem vira aviso.
func preencherCandidato(dir, feature string, v *Verdict, res *Registro) {
	if v.CandidateSkill != nil {
		return
	}
	c, err := skills.CandidatoDoParecer(dir, feature, v.Achados)
	if err != nil {
		res.Avisos = append(res.Avisos, "candidate_skill não calculado: "+err.Error())
		return
	}
	v.CandidateSkill = c
}

// emVoo diz se a fila da iniciativa ainda tem item em andamento: em construção (building, o
// in_progress da fila) ou aguardando revisão (review_pending).
func emVoo(q *Queue) bool {
	for _, it := range q.Items {
		if it.Status == StatusBuilding || it.Status == StatusReviewPending {
			return true
		}
	}
	return false
}

// fimDeOnda roda as propostas de reincidência quando o registro deixou a fila sem item em voo
// (feat-106-41b, decisão do dono 3). A proposta nasce proposed; aprovar é do dono.
func fimDeOnda(dir string, q *Queue, res *Registro) {
	if emVoo(q) {
		return
	}
	propostas, err := skills.ProporReincidencias(dir, false)
	for _, p := range propostas {
		res.Propostas = append(res.Propostas, fmt.Sprintf("skill proposta: %s [%s]; o dono aprova com forge skills approve %s", p.Caminho, p.Assinatura, p.Slug))
	}
	if err != nil {
		res.Avisos = append(res.Avisos, err.Error())
	}
}
