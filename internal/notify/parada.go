package notify

import (
	"strconv"
	"strings"
)

// NovoPRFinalPronto avisa o dono de que o PR final saiu do draft com parecer conforme do HEAD e CI
// verde: só falta o merge, que é dele (ADR-0035 D-4). Texto fixo; iniciativa e HEAD saneados.
func NovoPRFinalPronto(iniciativa string, pr int, head string) Notification {
	alvo := Sanitize(iniciativa, 100, false)
	return Notification{
		Type:    TypeInfo,
		Title:   "PR final pronto para mesclar: " + alvo,
		Message: "O PR final de " + alvo + " (#" + strconv.Itoa(pr) + ") tem parecer conforme do HEAD " + Sanitize(head, 7, false) + " e a CI verde. O merge é seu; nenhum agente mescla.",
		Feature: alvo,
	}
}

// Motivos de parada da esteira (feat-126-09, ADR-0035 D-6). O pacote não importa o pipeline: os
// valores são os mesmos de `pipeline.Parada*` e a correspondência é conferida por teste.
const (
	ParadaTentativas = "tentativas"
	ParadaEscopo     = "escopo"
	ParadaInformacao = "informacao"
	ParadaFix        = "fix"
)

// opcoesDaParada é o menu que o dono recebe, a recomendada primeiro. Texto fixo: nada do que o
// agente escreveu entra aqui.
var opcoesDaParada = map[string][]string{
	ParadaTentativas: {"Corrigir a spec e liberar nova rodada (recomendada)", "Assumir a task e corrigir à mão", "Cancelar a task"},
	ParadaEscopo:     {"Revisar a ampliação e mesclar o PR da spec ou do fix (recomendada)", "Recusar e voltar ao escopo aprovado"},
	ParadaFix:        {"Mesclar o PR do fix (recomendada)", "Recusar o fix"},
	ParadaInformacao: {"Responder ao pedido (recomendada)", "Resolver o conflito", "Cancelar a task"},
}

// Parada descreve por que a esteira parou. Task é o ID da task (vazio quando a parada é da
// iniciativa); Tipo, quando houver, é um valor do enum fechado de ampliação.
type Parada struct {
	Motivo     string
	Iniciativa string
	Task       string
	Tipo       string
}

// NovaParada monta o aviso ao dono: motivo e opções em texto fixo; iniciativa, task e tipo
// saneados. Motivo desconhecido devolve ok=false e nada é avisado como se fosse uma parada válida.
func NovaParada(p Parada) (Notification, bool) {
	opcoes, ok := opcoesDaParada[p.Motivo]
	if !ok {
		return Notification{}, false
	}
	alvo := Sanitize(p.Iniciativa, 100, false)
	if t := Sanitize(p.Task, 60, false); t != "" {
		alvo += "/" + t
	}
	var b strings.Builder
	b.WriteString("A esteira parou em " + alvo + ".\nMotivo: " + p.Motivo + ".")
	if t := Sanitize(p.Tipo, 40, false); t != "" {
		b.WriteString("\nTipo: " + t + ".")
	}
	b.WriteString("\nOpções:")
	for i, o := range opcoes {
		b.WriteString("\n" + string(rune('1'+i)) + ") " + o)
	}
	return Notification{
		Type:    TypeEscalation,
		Title:   "Esteira parada (" + p.Motivo + "): " + alvo,
		Message: b.String(),
		Feature: Sanitize(p.Iniciativa, 100, false),
	}, true
}
