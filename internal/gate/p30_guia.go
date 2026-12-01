package gate

import (
	"fmt"
	"strings"

	"github.com/forge-sdd/cli/internal/guia"
	"github.com/forge-sdd/cli/internal/layout"
)

// guiaRel é o guia de atualização que o P-30 confere.
const guiaRel = "docs/atualizar.md"

// lerNoCommit devolve o conteúdo de rel no commit rev e se ele existe lá (argv explícito, SEG-03).
func lerNoCommit(dir, rev, rel string) (string, bool) {
	out, err := layout.Git(dir, "show", rev+":"+rel)
	if err != nil {
		return "", false
	}
	return out, true
}

// checkP30Guia exige, para cada commit "release: X.Y.Z" em merge-base(base, HEAD)..HEAD, a seção
// "## X.Y.Z" (ou "## X.Y.Z-<sufixo>") com pelo menos um passo no docs/atualizar.md do HEAD. Sem
// release na branch, ou num projeto que nunca teve o guia, passa sem olhar o guia.
func checkP30Guia(dir, base string) CheckResult {
	res := CheckResult{ID: "P-30", Rule: "FLX-07"}
	mb, err := branchMergeBase(dir, base)
	if err != nil {
		res.Evidence = fmt.Sprintf("não consegui calcular merge-base(%s, HEAD): %v", base, err)
		res.Remediation = "Informar em --base uma ref existente (ex.: origin/main, depois de git fetch origin)."
		return res
	}
	versoes, err := releaseVersions(dir, mb)
	if err != nil {
		res.Evidence = err.Error()
		return res
	}
	if len(versoes) == 0 {
		res.Passed = true
		res.Evidence = "sem commit de release na branch"
		return res
	}
	texto, temHead := lerNoCommit(dir, "HEAD", guiaRel)
	if !temHead {
		if _, temBase := lerNoCommit(dir, mb, guiaRel); !temBase {
			res.Passed = true
			res.Evidence = "projeto sem guia de atualização"
			return res
		}
		res.Evidence = fmt.Sprintf("o release %s apaga o %s", strings.Join(versoes, ", "), guiaRel)
		res.Remediation = fmt.Sprintf("Restaurar o %s e escrever a seção da versão com os passos.", guiaRel)
		return res
	}

	secoes := guia.Secoes(texto)
	var faltando []string
	for _, v := range versoes {
		if !temSecaoComPasso(secoes, v) {
			faltando = append(faltando, v)
		}
	}
	if len(faltando) > 0 {
		res.Evidence = fmt.Sprintf("release sem seção com passo no %s: %s", guiaRel, strings.Join(faltando, ", "))
		res.Remediation = fmt.Sprintf("Escreva `## %s-beta` em %s com os passos (o que rodar antes, depois e os cuidados).", faltando[0], guiaRel)
		return res
	}
	res.Passed = true
	res.Evidence = fmt.Sprintf("seção com passo no %s para o release %s", guiaRel, strings.Join(versoes, ", "))
	return res
}

func temSecaoComPasso(secoes []guia.Secao, xyz string) bool {
	for _, s := range secoes {
		if s.DaVersao(xyz) && guia.TemPasso(s) {
			return true
		}
	}
	return false
}
