package scaffold

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/forge-sdd/cli/internal/eol"
)

// TituloSecaoUX é como a seção de frontend e UX aparece nas saídas do `update`.
const TituloSecaoUX = marcadorSecaoUX + " (`UXI`)"

const (
	marcadorSecaoUX      = "### Frontend e UX"
	subsecaoCodigo       = "### Código e Testes"
	secaoIDsCanonicos    = "## IDs Canônicos"
	fimDoBlocoGovernanca = "<!-- forge-sdd-governanca:fim"
	templateConstituicao = "templates/sdd/memory/constitution.md.tmpl"
)

// AcrescentaSecaoUX é o passo à parte do `update` que leva a seção de frontend e UX aos projetos
// existentes (ADR-0031, com as garantias da ADR-0028): sem o marcador da seção, insere o texto do
// template no fim de `### Código e Testes` ou, sem essa subseção, no fim de `## IDs Canônicos`.
// Nunca altera linha existente (SEG-02); sem acréscimo não grava. Sem `## IDs Canônicos`: não grava
// e avisa em warn. Constituição ausente: nada a fazer. Devolve true quando gravou.
func AcrescentaSecaoUX(targetDir string, warn io.Writer) (bool, error) {
	path, out, err := calculaSecaoUX(targetDir, warn)
	if err != nil || out == "" {
		return false, err
	}
	if err := writeFileSafe(targetDir, path, []byte(out)); err != nil {
		return false, fmt.Errorf("gravar a Constituição: %w", err)
	}
	return true, nil
}

// PlanoSecaoUX diz se AcrescentaSecaoUX acrescentaria a seção, sem gravar nada (ARQ-05). Mesma
// decisão do update real (DUP-06).
func PlanoSecaoUX(targetDir string, warn io.Writer) (bool, error) {
	_, out, err := calculaSecaoUX(targetDir, warn)
	return out != "", err
}

// calculaSecaoUX decide se falta a seção e devolve o novo texto da Constituição (vazio quando não há
// o que gravar), sem gravar.
func calculaSecaoUX(targetDir string, warn io.Writer) (path, out string, err error) {
	path = filepath.Join(targetDir, "sdd", "memory", "constitution.md")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return path, "", nil
		}
		return path, "", fmt.Errorf("ler a Constituição: %w", err)
	}
	texto := string(data)
	linhas := strings.Split(texto, "\n")

	if indiceDoTitulo(linhas, 0, len(linhas), marcadorSecaoUX) >= 0 {
		return path, "", nil
	}
	ids := indiceDoTitulo(linhas, 0, len(linhas), secaoIDsCanonicos)
	if ids < 0 {
		fmt.Fprintf(warn, "aviso: sdd/memory/constitution.md não tem a seção %q; a seção %q não foi acrescentada. A rule .agents/rules/sdd-frontend-e-ux.md cita IDs que a Constituição não define: o P-23 reprova (inclusive na abertura de PR pelo forge) até a seção ser colada à mão (o texto está na Constituição de um projeto novo, criado com forge init)\n", secaoIDsCanonicos, marcadorSecaoUX)
		return path, "", nil
	}

	fim := fimDoTrecho(linhas, ids+1, len(linhas), "# ", "## ", fimDoBlocoGovernanca)
	if codigo := indiceDoTitulo(linhas, ids+1, fim, subsecaoCodigo); codigo >= 0 {
		ids, fim = codigo, fimDoTrecho(linhas, codigo+1, fim, "### ")
	}
	ultima := fim - 1
	for ultima > ids && strings.TrimSpace(linhas[ultima]) == "" {
		ultima--
	}

	secao, err := secaoUXDoTemplate()
	if err != nil {
		return path, "", err
	}
	bloco := append([]string{""}, secao...)
	// Linha em branco antes do que vem depois; no fim do arquivo, o elemento vazio é a nova linha final.
	if ultima+1 == len(linhas) || strings.TrimSpace(linhas[ultima+1]) != "" {
		bloco = append(bloco, "")
	}
	res := slices.Concat(linhas[:ultima+1], bloco, linhas[ultima+1:])
	// As linhas novas seguem a quebra da linha onde entram. Se ela é a última e não tem quebra, vale a
	// do arquivo e ela ganha a sua. O último elemento nunca leva "\r" solto.
	semQuebra := ultima == len(linhas)-1
	if strings.HasSuffix(linhas[ultima], "\r") || semQuebra && strings.Contains(texto, "\r\n") {
		for i := ultima + 1; i <= ultima+len(bloco) && i < len(res)-1; i++ {
			res[i] += "\r"
		}
		if semQuebra {
			res[ultima] += "\r"
		}
	}
	return path, strings.Join(res, "\n"), nil
}

// indiceDoTitulo devolve a primeira linha em [de, ate) que começa por titulo, ou -1.
func indiceDoTitulo(linhas []string, de, ate int, titulo string) int {
	for i := de; i < ate; i++ {
		if strings.HasPrefix(linhas[i], titulo) {
			return i
		}
	}
	return -1
}

// fimDoTrecho devolve a primeira linha em [de, ate) que começa por um dos limites, ou ate.
func fimDoTrecho(linhas []string, de, ate int, limites ...string) int {
	for i := de; i < ate; i++ {
		for _, l := range limites {
			if strings.HasPrefix(linhas[i], l) {
				return i
			}
		}
	}
	return ate
}

// secaoUXDoTemplate lê a seção do template embutido da Constituição, fonte única do texto (DUP-06).
func secaoUXDoTemplate() ([]string, error) {
	data, err := templatesFS.ReadFile(templateConstituicao)
	if err != nil {
		return nil, fmt.Errorf("ler o template da Constituição: %w", err)
	}
	linhas := strings.Split(string(eol.LF(data)), "\n")
	ini := indiceDoTitulo(linhas, 0, len(linhas), marcadorSecaoUX)
	if ini < 0 {
		return nil, fmt.Errorf("template da Constituição sem a seção %q", marcadorSecaoUX)
	}
	fim := fimDoTrecho(linhas, ini+1, len(linhas), "# ", "## ", "### ", fimDoBlocoGovernanca)
	for fim > ini+1 && strings.TrimSpace(linhas[fim-1]) == "" {
		fim--
	}
	return linhas[ini:fim], nil
}
