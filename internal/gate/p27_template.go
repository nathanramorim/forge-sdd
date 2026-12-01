package gate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// prTemplateRel é o template de PR que o P-27 compara com o corpo informado em --pr-body.
const prTemplateRel = ".github/pull_request_template.md"

var (
	htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	// modelLineRe casa o texto-modelo entre colchetes ("[Resumo ...]"); a caixa "[ ]" e a "[x]" não contam.
	modelLineRe = regexp.MustCompile(`\[[^\]\s][^\]]+\]`)
)

// checkP27Template confere o corpo do PR contra .github/pull_request_template.md (FLX-03).
// Decisão do dono 4 (2026-12-01): nesta primeira versão o P-27 só avisa (Passed sempre verdadeiro).
func checkP27Template(dir, prBodyPath, prBodyText string) CheckResult {
	res := CheckResult{ID: "P-27", Rule: "FLX-03", Passed: true}
	tpl, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(prTemplateRel)))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			res.Evidence = "sem template de PR (" + prTemplateRel + "); nada a comparar"
		} else {
			res.Evidence = fmt.Sprintf("aviso: não consegui ler %s: %v", prTemplateRel, err)
		}
		return res
	}
	body, err := readPRBody(dir, prBodyPath, prBodyText)
	if err != nil {
		res.Evidence = fmt.Sprintf("aviso: não consegui ler o corpo do PR %q: %v", prBodyPath, err)
		return res
	}

	problems := comparePRBody(string(tpl), body)
	if len(problems) == 0 {
		res.Evidence = "corpo do PR segue as seções do template"
		return res
	}
	res.Evidence = "aviso: " + strings.Join(problems, "; ")
	res.Remediation = "Preencher o corpo do PR com as seções de " + prTemplateRel + ", na ordem, trocando o texto-modelo."
	return res
}

// comparePRBody lista as divergências do corpo em relação ao template: seção ausente, fora de
// ordem ou linha-modelo deixada idêntica. Comentários HTML não contam dos dois lados.
func comparePRBody(tpl, body string) []string {
	tplLines := nonEmptyLines(htmlCommentRe.ReplaceAllString(tpl, ""))
	bodyLines := nonEmptyLines(htmlCommentRe.ReplaceAllString(body, ""))

	pos := map[string]int{}
	present := map[string]bool{}
	for i, l := range bodyLines {
		present[l] = true
		if strings.HasPrefix(l, "## ") {
			if _, ok := pos[l]; !ok {
				pos[l] = i
			}
		}
	}

	var missing, model []string
	outOfOrder := false
	last := -1
	for _, l := range tplLines {
		if strings.HasPrefix(l, "## ") {
			p, ok := pos[l]
			if !ok {
				missing = append(missing, strings.TrimPrefix(l, "## "))
				continue
			}
			if p < last {
				outOfOrder = true
			}
			last = p
			continue
		}
		if (modelLineRe.MatchString(l) || strings.Contains(l, "feat-XX")) && present[l] {
			model = append(model, l)
		}
	}

	var problems []string
	if len(missing) > 0 {
		problems = append(problems, "seção ausente: "+strings.Join(missing, ", "))
	}
	if outOfOrder {
		problems = append(problems, "seções fora da ordem do template")
	}
	if len(model) > 0 {
		problems = append(problems, fmt.Sprintf("%d linha(s)-modelo sem preencher (ex.: %q)", len(model), truncateRunes(model[0], 60)))
	}
	return problems
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, raw := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if l := strings.TrimSpace(raw); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
