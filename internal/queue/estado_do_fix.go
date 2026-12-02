package queue

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/forge-sdd/cli/internal/gate"
)

// EstadoFix é a situação de um fix de fixes/ para encerrar a iniciativa (feat-119-01a).
type EstadoFix int

const (
	// FixEntregue: concluído na fila, dividido em features todas concluídas ou com `**Status:**` de entregue.
	FixEntregue EstadoFix = iota
	// FixRascunho: spec sem aprovação; não segura a iniciativa e vai junto para o arquivo.
	FixRascunho
	// FixAprovadoSemFila: spec aprovada que ninguém enfileirou.
	FixAprovadoSemFila
	// FixEmAndamento: implementado ou em revisão, sem task na fila.
	FixEmAndamento
	// FixPendenteNaFila: task do fix (ou feature do split) aberta ou ausente da fila.
	FixPendenteNaFila
)

// Segura diz se o fix impede a iniciativa de ser concluída e arquivada.
func (e EstadoFix) Segura() bool {
	return e == FixAprovadoSemFila || e == FixEmAndamento || e == FixPendenteNaFila
}

var (
	statusDoFixRe   = regexp.MustCompile(`(?m)^\*\*Status:\*\*[ \t]*(.*)$`)
	termoEntregueRe = regexp.MustCompile("^`?(done|approved|merged)\\b")
	emAndamentoRe   = regexp.MustCompile(`\b(implementado|review)\b`)
	aprovadoRe      = regexp.MustCompile(`\b(aprovada|aprovado|ready)\b`)
	gate1PendenteRe = regexp.MustCompile(`aguarda[a-z]*\s+(?:o\s+)?gate\s*1`)
	featCompletaRe  = regexp.MustCompile(`^feat-([0-9]+)-([0-9]{2})([a-z]?)$`)
	tokenDoSplitRe  = regexp.MustCompile(`feat-[0-9]+-[0-9]{2}[a-z]?\b|\b[0-9]{2}[a-z]?\b|\ba\b`)
)

// EstadoDoFix classifica o fix idCurto (`fix-101-01`) pelo conteúdo da spec e pelos itens da fila
// da iniciativa. Função pura: a fila decide quando há task do fix; senão vale a linha `**Status:**`
// e a Aprovação da spec (lida pela casa única do gate, ADR-0033). Devolve o motivo quando segura.
func EstadoDoFix(idCurto, conteudoSpec string, itens []QueueItem) (EstadoFix, string) {
	idCurto = strings.ToLower(strings.TrimSpace(idCurto))
	if estado, motivo, achou := estadoPelaFila(idCurto, itens); achou {
		return estado, motivo
	}
	status := linhaDeStatus(conteudoSpec)
	switch {
	case termoEntregueRe.MatchString(status):
		return FixEntregue, ""
	case strings.Contains(status, "split"):
		return estadoDoSplit(idCurto, status, itens)
	case emAndamentoRe.MatchString(status):
		return FixEmAndamento, fmt.Sprintf("fix %s em andamento (status: %s) e sem task na fila", idCurto, resumoDoStatus(status))
	case aprovacaoMarcada(conteudoSpec) || aprovadoNoStatus(status):
		return FixAprovadoSemFila, fmt.Sprintf("fix %s aprovado e não enfileirado; rode /split-features ou marque done", idCurto)
	}
	return FixRascunho, fmt.Sprintf("fix %s em rascunho", idCurto)
}

// estadoPelaFila casa o fix com as tasks pelo tipo e número, com fronteira (matchesTask): fix-10-01
// não casa fix-101-01-*. achou é falso quando nenhuma task é do fix.
func estadoPelaFila(idCurto string, itens []QueueItem) (EstadoFix, string, bool) {
	achou := false
	for _, it := range itens {
		if !matchesTask(strings.ToLower(it.TaskID), idCurto) {
			continue
		}
		achou = true
		if !Concluida(it.Status) {
			return FixPendenteNaFila, fmt.Sprintf("fix %s ainda pendente na fila (task %s: %s)", idCurto, it.TaskID, it.Status), true
		}
	}
	return FixEntregue, "", achou
}

// estadoDoSplit: entregue quando todas as features citadas no `**Status:**` estão concluídas na fila.
func estadoDoSplit(idCurto, status string, itens []QueueItem) (EstadoFix, string) {
	feats := featuresDoSplit(status)
	if len(feats) == 0 {
		return FixPendenteNaFila, fmt.Sprintf("fix %s dividido sem feature citada no **Status:**", idCurto)
	}
	for _, f := range feats {
		achou := false
		for _, it := range itens {
			if !matchesTask(strings.ToLower(it.TaskID), f) {
				continue
			}
			achou = true
			if !Concluida(it.Status) {
				return FixPendenteNaFila, fmt.Sprintf("fix %s dividido; %s ainda pendente (status: %s)", idCurto, f, it.Status)
			}
		}
		if !achou {
			return FixPendenteNaFila, fmt.Sprintf("fix %s dividido; %s ausente da fila", idCurto, f)
		}
	}
	return FixEntregue, ""
}

// featuresDoSplit lê as features citadas depois de "split": IDs completos (`feat-104-20a`),
// abreviados depois do primeiro (`20b`, `06e`) e faixas com "a" (`feat-106-41a` a `feat-106-41d`,
// `feat-104-19a a 19d`). Para no primeiro `)` ou `;` depois da primeira feature.
func featuresDoSplit(status string) []string {
	resto := status[strings.Index(status, "split"):]
	inicio := strings.Index(resto, "feat-")
	if inicio < 0 {
		return nil
	}
	resto = resto[inicio:]
	if fim := strings.IndexAny(resto, ");"); fim >= 0 {
		resto = resto[:fim]
	}
	var out []string
	vistos := map[string]bool{}
	add := func(id string) {
		if !vistos[id] {
			vistos[id] = true
			out = append(out, id)
		}
	}
	ini, faixa := "", false
	var anterior []string
	for _, tok := range tokenDoSplitRe.FindAllString(resto, -1) {
		if tok == "a" {
			faixa = anterior != nil
			continue
		}
		atual := partesDaFeature(tok, ini)
		if atual == nil {
			continue
		}
		ini = atual[0]
		if faixa {
			for _, id := range expandirFaixa(anterior, atual) {
				add(id)
			}
		}
		add(montarFeature(atual))
		anterior, faixa = atual, false
	}
	return out
}

// partesDaFeature devolve iniciativa, número e letra de um token; o abreviado herda a iniciativa.
func partesDaFeature(tok, ini string) []string {
	if m := featCompletaRe.FindStringSubmatch(tok); m != nil {
		return m[1:]
	}
	if ini == "" {
		return nil
	}
	return []string{ini, tok[:2], tok[2:]}
}

func montarFeature(p []string) string { return "feat-" + p[0] + "-" + p[1] + p[2] }

// expandirFaixa devolve os IDs estritamente entre de e ate: letras do mesmo número (`19a a 19d`) ou
// números sem letra (`01 a 05`). Outras combinações não expandem.
func expandirFaixa(de, ate []string) []string {
	var out []string
	switch {
	case de[0] != ate[0]:
	case de[1] == ate[1] && len(de[2]) == 1 && len(ate[2]) == 1:
		for c := de[2][0] + 1; c < ate[2][0]; c++ {
			out = append(out, montarFeature([]string{de[0], de[1], string(c)}))
		}
	case de[2] == "" && ate[2] == "":
		a, _ := strconv.Atoi(de[1])
		b, _ := strconv.Atoi(ate[1])
		for n := a + 1; n < b; n++ {
			out = append(out, montarFeature([]string{de[0], fmt.Sprintf("%02d", n), ""}))
		}
	}
	return out
}

func linhaDeStatus(conteudo string) string {
	m := statusDoFixRe.FindStringSubmatch(conteudo)
	if m == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(m[1]))
}

// aprovacaoMarcada lê `Aprovação da spec: aprovada` (ou o legado `Gate 1: aprovado`) pela casa única
// do gate (ADR-0033).
func aprovacaoMarcada(conteudo string) bool {
	return gate.LeGate1DoStatus(conteudo).Aprovado()
}

// aprovadoNoStatus: `aprovada`, `ready` ou "Gate 1 aprovado" no `**Status:**`, sem "aguarda Gate 1".
func aprovadoNoStatus(status string) bool {
	return aprovadoRe.MatchString(status) && !gate1PendenteRe.MatchString(status)
}

func resumoDoStatus(status string) string {
	return strings.Trim(strings.Fields(status)[0], "`,;")
}
