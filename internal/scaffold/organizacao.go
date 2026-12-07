package scaffold

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/workspace"
)

// PrecisaGitInit diz se a pasta de cima de vários repositórios ainda não é repositório git (130-05,
// ADR-0040 D-2 rascunho): aí o assistente oferece o git init. Só lê.
func PrecisaGitInit(cfg config.Config, pasta string) bool {
	return cfg.Organizacao == string(workspace.VariosRepositorios) && !workspace.TemGitProprio(pasta)
}

// GitInitComFilhos roda `git init` na pasta de cima (subprocesso com argumentos explícitos, SEG-03)
// e acrescenta cada repositório filho ao .gitignore dela, sem tocar em nada dentro dos filhos.
// Devolve as entradas novas do .gitignore.
func GitInitComFilhos(pasta string, cfg config.Config) ([]string, error) {
	abs, err := filepath.Abs(pasta)
	if err != nil {
		return nil, err
	}
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("%q não é uma pasta", pasta)
	}
	if !workspace.TemGitProprio(abs) {
		if out, err := exec.Command("git", "-C", abs, "init", "--quiet").CombinedOutput(); err != nil {
			return nil, fmt.Errorf("git init em %s: %v: %s", abs, err, strings.TrimSpace(string(out)))
		}
	}
	return acrescentarFilhosNoGitignore(abs, cfg.Filhos())
}

// escapaGitignore protege os curingas do .gitignore num nome de pasta literal.
var escapaGitignore = strings.NewReplacer(`*`, `\*`, `?`, `\?`, `[`, `\[`)

// acrescentarFilhosNoGitignore acrescenta "/<filho>/" ao .gitignore da pasta, preservando o que já
// existe e sem repetir entrada (gravação atômica, SEG-02).
func acrescentarFilhosNoGitignore(pasta string, filhos []string) ([]string, error) {
	caminho := filepath.Join(pasta, ".gitignore")
	if err := checkSafeTarget(pasta, caminho); err != nil {
		return nil, err
	}
	atual, err := os.ReadFile(caminho)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	existentes := map[string]bool{}
	for _, l := range strings.Split(string(atual), "\n") {
		existentes[strings.TrimSpace(l)] = true
	}
	var novas []string
	for _, f := range filhos {
		linha := "/" + escapaGitignore.Replace(f) + "/"
		if !existentes[linha] {
			existentes[linha] = true
			novas = append(novas, linha)
		}
	}
	if len(novas) == 0 {
		return nil, nil
	}
	texto := string(atual)
	if texto != "" && !strings.HasSuffix(texto, "\n") {
		texto += "\n"
	}
	texto += "# Repositórios filhos: cada um tem o próprio git (forge, vários repositórios)\n" + strings.Join(novas, "\n") + "\n"
	return novas, writeFileSafe(pasta, caminho, []byte(texto))
}
