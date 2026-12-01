package scaffold

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/eol"
	"github.com/forge-sdd/cli/internal/notify"
)

const schemaMetricasRel = "sdd/.metrics/schema.json"

// mcpGerenciados são os mcp.json que o forge entrega (Copilot e Gemini); editados pelo usuário,
// ficam como estão e recebem o .novo ao lado (feat-97-08).
var mcpGerenciados = []string{".vscode/mcp.json", ".gemini/mcp.json"}

// arquivoGerenciado diz se o caminho (relativo, com "/") é uma rule sdd-*, o schema de métricas ou
// um mcp.json do forge, arquivos que o forge entregou e atualiza por igualdade byte a byte
// (feat-118-04). Rules de outros nomes pertencem ao usuário e nunca entram.
func arquivoGerenciado(rel string) bool {
	if rel == schemaMetricasRel || slices.Contains(mcpGerenciados, rel) {
		return true
	}
	return strings.HasPrefix(rel, ".agents/rules/sdd-") && strings.HasSuffix(rel, ".md")
}

// relDestino é o caminho no projeto de um template de templatesFS ("templates/..."): sem o prefixo,
// sem ".tmpl" e, nos templates de agente, sem "agents/<agente>/" (como em renderDir).
func relDestino(p string) string {
	rel := strings.TrimSuffix(strings.TrimPrefix(p, "templates/"), ".tmpl")
	if resto, ok := strings.CutPrefix(rel, "agents/"); ok {
		if _, depois, ok := strings.Cut(resto, "/"); ok {
			return depois
		}
	}
	return rel
}

// arquivoDoForge: o arquivo existente é regular e igual ao template atual (nada a mudar), a um texto
// que o forge publicou para o caminho (textoPublicado) ou ao template da 5.0 renderizado (renderV50),
// ignorando CRLF x LF. Qualquer outra coisa é do usuário.
func arquivoDoForge(rel, dest string, atual []byte, cfg config.Config) bool {
	fi, err := os.Lstat(dest)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		return false
	}
	if eol.Iguais(got, atual) || textoPublicado(rel, got) {
		return true
	}
	want, ok := renderV50(rel, cfg)
	return ok && eol.Iguais(got, want)
}

// avisaRegraPreservada avisa em stderr e grava `<nome>.novo.<ext>` com a versão nova do forge.
func avisaRegraPreservada(targetDir, dest, rel string, rendered []byte) {
	novo := NovoPath(dest)
	msg := "aviso: %s tem versão nova do forge e foi mantido (você o editou); revise o conteúdo novo em %s\n"
	if err := writeFileSafeMode(targetDir, novo, rendered, 0644); err != nil {
		refusals.Add(1)
		msg = "aviso: %s tem versão nova do forge e foi mantido (você o editou); %s não gravado\n"
	}
	fmt.Fprintf(os.Stderr, msg, notify.Sanitize(rel, 300, false), notify.Sanitize(filepath.ToSlash(novo), 300, false))
}

// PlanoRegras classifica os arquivos gerenciados existentes (rules sdd-*, schema.json e mcp.json): atualizar (do forge, diferem do
// template atual) e manter (editados pelo usuário). Não escreve nada (ARQ-05).
func PlanoRegras(targetDir string, cfg config.Config) (atualizar, manter []string) {
	_ = fs.WalkDir(templatesFS, "templates", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel := relDestino(p)
		if !arquivoGerenciado(rel) {
			return nil
		}
		dest := filepath.Join(targetDir, filepath.FromSlash(rel))
		if _, serr := os.Lstat(dest); serr != nil {
			return nil
		}
		data, rerr := templatesFS.ReadFile(p)
		if rerr != nil {
			return nil
		}
		rendered, rerr := renderTemplate(p, data, cfg)
		if rerr != nil {
			return nil
		}
		got, _ := os.ReadFile(dest)
		switch {
		case eol.Iguais(got, rendered):
		case arquivoDoForge(rel, dest, rendered, cfg):
			atualizar = append(atualizar, rel)
		default:
			manter = append(manter, rel)
		}
		return nil
	})
	return atualizar, manter
}
