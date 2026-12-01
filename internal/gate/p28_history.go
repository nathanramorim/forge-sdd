package gate

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/forge-sdd/cli/internal/layout"
)

// historyRel é o histórico de entregas que o P-28 confere.
const historyRel = "sdd/releases/history.md"

var (
	emPreparacaoRe = regexp.MustCompile(`^### Em preparação para a \d+\.\d+\.\d+(-[a-z0-9.]+)?: .+`)
	versaoRe       = regexp.MustCompile(`^### Versão (\d+\.\d+\.\d+)`)
	releaseRe      = regexp.MustCompile(`^release: (\d+\.\d+\.\d+)`)
)

// branchMergeBase devolve merge-base(base, HEAD) em dir, por argv explícito (SEG-03). Refs que
// começam com "-" ou trazem controle são recusadas para não virarem opção do git (SEG-01).
func branchMergeBase(dir, base string) (string, error) {
	if strings.HasPrefix(base, "-") || strings.ContainsAny(base, " \t\r\n\x00") {
		return "", fmt.Errorf("ref de base inválida %q", base)
	}
	out, err := layout.Git(dir, "merge-base", base, "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// releaseVersions devolve as versões X.Y.Z dos commits "release: X.Y.Z" em mb..HEAD, sem
// repetição e na ordem do git log. É a detecção única de release do P-28 e do P-30 (DUP-01).
func releaseVersions(dir, mb string) ([]string, error) {
	logOut, err := layout.Git(dir, "log", "--format=%s", mb+"..HEAD")
	if err != nil {
		return nil, fmt.Errorf("não consegui ler os commits de %s..HEAD: %v", mb, err)
	}
	var out []string
	visto := map[string]bool{}
	for _, s := range strings.Split(logOut, "\n") {
		if m := releaseRe.FindStringSubmatch(strings.TrimSpace(s)); m != nil && !visto[m[1]] {
			visto[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out, nil
}

// checkP28History confere as linhas "### " que a branch acrescenta ao history.md (FLX-07): entrada
// de feature é "### Em preparação para a X.Y.Z: ..."; "### Versão X.Y.Z" só com o commit
// "release: X.Y.Z" da mesma versão no intervalo merge-base(base, HEAD)..HEAD.
func checkP28History(dir, base string) CheckResult {
	res := CheckResult{ID: "P-28", Rule: "FLX-07"}
	mb, err := branchMergeBase(dir, base)
	if err != nil {
		res.Evidence = fmt.Sprintf("não consegui calcular merge-base(%s, HEAD): %v", base, err)
		res.Remediation = "Informar em --base uma ref existente (ex.: origin/main, depois de git fetch origin)."
		return res
	}
	diff, err := layout.Git(dir, "diff", "--unified=0", "--no-color", "--no-ext-diff", mb, "HEAD", "--", historyRel)
	if err != nil {
		res.Evidence = fmt.Sprintf("não consegui ler o diff de %s: %v", historyRel, err)
		return res
	}
	var added []string
	for _, l := range strings.Split(diff, "\n") {
		if strings.HasPrefix(l, "+### ") {
			added = append(added, strings.TrimSpace(strings.TrimPrefix(l, "+")))
		}
	}
	if len(added) == 0 {
		res.Passed = true
		res.Evidence = "a branch não acrescenta entrada ao " + historyRel
		return res
	}

	versoes, err := releaseVersions(dir, mb)
	if err != nil {
		res.Evidence = err.Error()
		return res
	}
	releases := map[string]bool{}
	for _, v := range versoes {
		releases[v] = true
	}

	var bad []string
	for _, h := range added {
		if m := versaoRe.FindStringSubmatch(h); m != nil {
			if !releases[m[1]] {
				bad = append(bad, fmt.Sprintf("%q sem commit 'release: %s' na branch", truncateRunes(h, 60), m[1]))
			}
			continue
		}
		if !emPreparacaoRe.MatchString(h) {
			bad = append(bad, fmt.Sprintf("%q fora do formato", truncateRunes(h, 60)))
		}
	}
	if len(bad) > 0 {
		res.Evidence = "entrada do history.md fora da regra: " + strings.Join(bad, "; ")
		res.Remediation = "Usar '### Em preparação para a X.Y.Z: ...' na feature; '### Versão X.Y.Z' só no commit 'release: X.Y.Z'."
		return res
	}
	res.Passed = true
	res.Evidence = fmt.Sprintf("%d entrada(s) do history.md no formato", len(added))
	return res
}
