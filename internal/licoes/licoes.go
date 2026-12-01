// Package licoes é a casa única das lições aprendidas (fix-106-41): grava as entradas orçadas de
// sdd/memory/lessons.md e sdd/memory/licoes/<REGRA>.md, valida a regra contra a Constituição e
// conta as assinaturas dos achados para gravar a lição quando um achado se repete em outra feature.
// O cmd/ só traduz flags; a fila e o pipeline chamam este pacote no registro do parecer (ARQ-01).
package licoes

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/forge-sdd/cli/internal/layout"
)

const (
	lessonsHeader = "# Lições Aprendidas — forge-sdd\n\nPadrões de erro já corrigidos, consultados por Builder/Revisor antes de implementar (lido no READ-MIN, feat-01-04). Entradas mais recentes primeiro; o arquivo é aparado automaticamente para respeitar o orçamento.\n\n"
	// OrcamentoBytes é o teto de cada arquivo de lições (ADR-0018).
	OrcamentoBytes = 2 * 1024
	pastaLicoes    = "licoes"
)

var (
	ruleIDPattern     = regexp.MustCompile(`^[A-Z]{3}-\d{2}$`)
	ruleFinderPattern = regexp.MustCompile(`\b[A-Z]{3}-\d{2}\b`)
)

// Pasta devolve sdd/memory/licoes do projeto.
func Pasta(dir string) string { return filepath.Join(layout.Memory(dir), pastaLicoes) }

func ruleLessonHeader(ruleID string) string {
	return fmt.Sprintf("# Lições Aprendidas — %s\n\nLições associadas à rule `%s` da Constituição (mais recentes primeiro).\n\n", ruleID, ruleID)
}

// ValidarRegra aceita só um ID no formato AAA-00 que exista na Constituição (quando ela existe).
func ValidarRegra(targetDir, ruleID string) (string, error) {
	rid := strings.TrimSpace(ruleID)
	if strings.Contains(rid, "..") || strings.ContainsAny(rid, `/\`) || !ruleIDPattern.MatchString(rid) {
		return "", fmt.Errorf("rule inválida: %s", rid)
	}
	constPath := layout.Constitution(targetDir)
	data, err := os.ReadFile(constPath)
	if err != nil {
		if os.IsNotExist(err) {
			return rid, nil
		}
		return "", fmt.Errorf("falha ao ler constituição %s: %w", constPath, err)
	}
	for _, id := range ruleFinderPattern.FindAllString(string(data), -1) {
		if id == rid {
			return rid, nil
		}
	}
	return "", fmt.Errorf("rule %s inexistente na Constituição (%s)", rid, constPath)
}

// AppendRuleLesson insere uma nova entrada no topo de sdd/memory/licoes/<RULE>.md
// validando o ID da rule e respeitando OrcamentoBytes.
func AppendRuleLesson(targetDir, ruleID, pattern, fix, ref string) (string, error) {
	return appendRuleLessonMarcada(targetDir, ruleID, pattern, fix, ref, "")
}

// Registrar é o `forge lessons add --rule`: grava em sdd/memory/licoes/<RULE>.md e no agregado
// sdd/memory/lessons.md. Com padrao, as duas entradas terminam com a marca [<regra>/<padrao>],
// que faz a lição contar na mesma assinatura dos achados dos pareceres. Devolve o arquivo da regra;
// a falha no agregado não desfaz a lição da regra (como no comando).
func Registrar(targetDir, ruleID, padrao, pattern, fix, ref string) (string, error) {
	rid, err := ValidarRegra(targetDir, ruleID)
	if err != nil {
		return "", err
	}
	assinatura := ""
	if padrao != "" {
		if err := ValidarPadrao(padrao); err != nil {
			return "", err
		}
		assinatura = Assinatura(rid, padrao)
	}
	path, err := appendRuleLessonMarcada(targetDir, rid, pattern, fix, ref, assinatura)
	if err != nil {
		return "", err
	}
	_, _ = appendLessonMarcada(targetDir, pattern, fix, ref, assinatura)
	return path, nil
}

func appendRuleLessonMarcada(targetDir, ruleID, pattern, fix, ref, assinatura string) (string, error) {
	rid, err := ValidarRegra(targetDir, ruleID)
	if err != nil {
		return "", err
	}
	licoesDir := Pasta(targetDir)
	if err := os.MkdirAll(licoesDir, 0o755); err != nil {
		return "", fmt.Errorf("falha ao criar sdd/memory/licoes: %w", err)
	}
	path := filepath.Join(licoesDir, rid+".md")
	return appendLessonToFile(path, ruleLessonHeader(rid), formatLessonEntry(pattern, fix, ref), marca(assinatura))
}

// AppendLesson insere uma nova entrada no topo da lista de lições e apara
// entradas antigas para respeitar OrcamentoBytes.
func AppendLesson(targetDir, pattern, fix, ref string) (string, error) {
	return appendLessonMarcada(targetDir, pattern, fix, ref, "")
}

func appendLessonMarcada(targetDir, pattern, fix, ref, assinatura string) (string, error) {
	memDir := layout.Memory(targetDir)
	if err := os.MkdirAll(memDir, 0o755); err != nil {
		return "", fmt.Errorf("falha ao criar sdd/memory: %w", err)
	}
	path := filepath.Join(memDir, "lessons.md")
	return appendLessonToFile(path, lessonsHeader, formatLessonEntry(pattern, fix, ref), marca(assinatura))
}

func marca(assinatura string) string {
	if assinatura == "" {
		return ""
	}
	return " [" + assinatura + "]"
}

// appendLessonToFile põe a entrada (com a marca, se houver) no topo e apara as mais antigas até
// caber no orçamento. Uma entrada que sozinha não cabe é cortada antes da marca, que nunca se perde.
func appendLessonToFile(path, header, corpo, sufixo string) (string, error) {
	existingEntries := []string{}
	if data, err := os.ReadFile(path); err == nil {
		existingEntries = parseLessonEntriesWithHeader(string(data), header)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("falha ao ler %s: %w", path, err)
	}

	entries := append([]string{corpo + sufixo}, existingEntries...)
	content := renderLessonsWithHeader(header, entries)
	for len(content) > OrcamentoBytes && len(entries) > 1 {
		entries = entries[:len(entries)-1]
		content = renderLessonsWithHeader(header, entries)
	}
	if len(content) > OrcamentoBytes {
		maxEntryLen := OrcamentoBytes - len(header) - 1 - len(sufixo)
		entries[0] = truncateLessonEntry(corpo, maxEntryLen) + sufixo
		content = renderLessonsWithHeader(header, entries)
	}

	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("falha ao gravar %s: %w", path, err)
	}
	return path, nil
}

// truncateLessonEntry corta uma entrada que sozinha excede o orçamento do arquivo, garantindo que
// o arquivo nunca ultrapasse OrcamentoBytes mesmo quando um único pattern/fix/ref é maior que o
// limite. O corte respeita a fronteira de rune para não gravar UTF-8 inválido.
func truncateLessonEntry(entry string, maxLen int) string {
	const reticencias = "…"
	if maxLen <= len(reticencias) || len(entry) <= maxLen {
		return entry
	}
	corte := maxLen - len(reticencias)
	for corte > 0 && !utf8RuneStart(entry[corte]) {
		corte--
	}
	return entry[:corte] + reticencias
}

func utf8RuneStart(b byte) bool { return b&0xC0 != 0x80 }

// Cortar encurta uma entrada para caber em max bytes, com reticências e sem partir um caractere
// UTF-8 (o mesmo corte da gravação orçada).
func Cortar(entrada string, max int) string { return truncateLessonEntry(entrada, max) }

// LicoesDaRegra lê as entradas de sdd/memory/licoes/<id>.md na ordem do arquivo (mais recente
// primeiro). Sem o arquivo não devolve nada nem erro; um ID fora do formato AAA-00 é recusado antes
// de virar caminho (SEG-01). É a leitura única por regra (DUP-01), usada pelo `forge context`.
func LicoesDaRegra(dir, id string) ([]string, error) {
	rid := strings.TrimSpace(id)
	if !ruleIDPattern.MatchString(rid) {
		return nil, fmt.Errorf("rule inválida: %s", rid)
	}
	path := filepath.Join(Pasta(dir), rid+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("falha ao ler %s: %w", path, err)
	}
	return parseLessonEntriesWithHeader(string(data), ruleLessonHeader(rid)), nil
}

func formatLessonEntry(pattern, fix, ref string) string {
	if ref != "" {
		return fmt.Sprintf("- %s → %s (%s)", pattern, fix, ref)
	}
	return fmt.Sprintf("- %s → %s", pattern, fix)
}

func parseLessonEntriesWithHeader(content, header string) []string {
	body := strings.TrimPrefix(content, header)
	var entries []string
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "- ") {
			entries = append(entries, line)
		}
	}
	return entries
}

func renderLessonsWithHeader(header string, entries []string) string {
	var b strings.Builder
	b.WriteString(header)
	for _, e := range entries {
		b.WriteString(e)
		b.WriteString("\n")
	}
	return b.String()
}
