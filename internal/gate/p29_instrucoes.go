package gate

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/forge-sdd/cli/internal/layout"
)

// rootInstructions são as instruções raiz medidas com MaxInstructionBytes, tiradas de budgetGroups
// (fonte única do P-24, DUP-04).
func rootInstructions() []string {
	var out []string
	for _, g := range budgetGroups {
		if g.limit == MaxInstructionBytes {
			out = append(out, g.pattern)
		}
	}
	return out
}

// checkP29Instructions reprova a instrução raiz que a branch alterou e que, no HEAD, passa de
// MaxInstructionBytes (DUP-10). A que a branch não tocou segue só com o aviso do P-24.
func checkP29Instructions(dir, base string) CheckResult {
	res := CheckResult{ID: "P-29", Rule: "DUP-10"}
	mb, err := branchMergeBase(dir, base)
	if err != nil {
		res.Evidence = fmt.Sprintf("não consegui calcular merge-base(%s, HEAD): %v", base, err)
		res.Remediation = "Informar em --base uma ref existente (ex.: origin/main, depois de git fetch origin)."
		return res
	}
	names, err := layout.Git(dir, "diff", "--name-only", "--no-renames", mb, "HEAD")
	if err != nil {
		res.Evidence = fmt.Sprintf("não consegui listar os arquivos alterados: %v", err)
		return res
	}
	touched := map[string]bool{}
	for _, n := range strings.Split(names, "\n") {
		touched[strings.TrimSpace(n)] = true
	}

	var over []string
	checked := 0
	for _, rel := range rootInstructions() {
		if !touched[rel] {
			continue
		}
		out, err := layout.Git(dir, "cat-file", "-s", "HEAD:"+rel)
		if err != nil {
			continue // removida pela branch
		}
		size, err := strconv.Atoi(strings.TrimSpace(out))
		if err != nil {
			continue
		}
		checked++
		if size > MaxInstructionBytes {
			over = append(over, fmt.Sprintf("%s (%d/%d bytes)", rel, size, MaxInstructionBytes))
		}
	}
	if len(over) > 0 {
		res.Evidence = "instrução raiz alterada pela branch acima do orçamento: " + strings.Join(over, "; ")
		res.Remediation = "Enxugar a instrução raiz (o detalhe vai para as skills) e rodar go test ./internal/scaffold antes do push."
		return res
	}
	res.Passed = true
	if checked == 0 {
		res.Evidence = "a branch não altera instrução raiz"
	} else {
		res.Evidence = fmt.Sprintf("%d instrução(ões) raiz alterada(s), dentro do orçamento", checked)
	}
	return res
}
