package gate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/forge-sdd/cli/internal/layout"
)

// Artefatos da iniciativa que a P-26 olha.
const (
	discoveryFileName = "discovery.md"
	planFileName      = "plan.md"
)

// checkP26Plan (FLX-01): iniciativa com discovery.md precisa de plan.md quando a spec avaliada é
// dela ou quando ela já está aprovada no status.md. Olha só a árvore de trabalho.
func checkP26Plan(dir, specPath string) CheckResult {
	res := CheckResult{ID: "P-26", Rule: "FLX-01"}
	raiz := layout.Discovery(dir)
	entradas, err := os.ReadDir(raiz)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		res.Evidence = fmt.Sprintf("erro ao listar as iniciativas: %v", err)
		res.Remediation = "Verificar sdd/discovery: precisa ser um diretório com permissão de leitura."
		return res
	}
	daSpec := iniciativaDaSpec(dir, specPath)

	var semPlano []string // ReadDir entrega em ordem e cada pasta entra no máximo uma vez
	for _, e := range entradas {
		id := e.Name()
		if !e.IsDir() || !layout.ValidInitiative(id) {
			continue
		}
		base := filepath.Join(raiz, id)
		if !arquivoRegular(filepath.Join(base, discoveryFileName)) || arquivoRegular(filepath.Join(base, planFileName)) {
			continue
		}
		if id == daSpec || AprovacaoMarcada(dir, id) {
			semPlano = append(semPlano, id)
		}
	}

	if len(semPlano) > 0 {
		res.Evidence = fmt.Sprintf("iniciativa(s) sem plan.md, com spec avaliada ou aprovada: %s", strings.Join(semPlano, ", "))
		res.Remediation = "Gerar o plan.md de cada iniciativa listada pelo passo 7 do /discovery."
		return res
	}
	res.Passed = true
	res.Evidence = "nenhuma iniciativa com spec avaliada ou aprovada sem plan.md"
	return res
}

// iniciativaDaSpec devolve o nome da pasta de sdd/discovery que contém a spec, ou vazio quando não
// há spec ou ela está fora dali. specPath é relativo a dir ou absoluto, como no P-02. A pasta é
// comparada pelo arquivo no disco, para um caminho absoluto que passa por link (como /var no macOS)
// casar com --dir relativo.
func iniciativaDaSpec(dir, specPath string) string {
	if specPath == "" {
		return ""
	}
	if !filepath.IsAbs(specPath) {
		specPath = filepath.Join(dir, specPath)
	}
	raiz, err := os.Stat(layout.Discovery(dir))
	if err != nil {
		return ""
	}
	for pasta := filepath.Dir(filepath.Clean(specPath)); pasta != filepath.Dir(pasta); pasta = filepath.Dir(pasta) {
		if pai, err := os.Stat(filepath.Dir(pasta)); err == nil && os.SameFile(pai, raiz) {
			return filepath.Base(pasta)
		}
	}
	return ""
}
