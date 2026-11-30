package scaffold

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const tmplRuleDeFrontend = "templates/.agents/rules/sdd-frontend-e-ux.md.tmpl"

// globsDaRuleDeFrontend lê a única linha `globs` do template embutido.
func globsDaRuleDeFrontend(t *testing.T) []string {
	t.Helper()
	data, err := templatesFS.ReadFile(tmplRuleDeFrontend)
	require.NoError(t, err)
	var valores []string
	for _, linha := range strings.Split(string(data), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimRight(linha, "\r"), "globs: "); ok {
			valores = append(valores, v)
		}
	}
	require.Len(t, valores, 1, "a rule tem uma única linha globs")
	var globs []string
	require.NoError(t, json.Unmarshal([]byte(valores[0]), &globs))
	return globs
}

// regexDoGlob aplica a convenção da lista: `**/` vale zero ou mais pastas, `*` não atravessa `/`,
// maiúsculas contam e padrão sem `**/` parte da raiz.
func regexDoGlob(glob string) *regexp.Regexp {
	expr := regexp.QuoteMeta(glob)
	expr = strings.ReplaceAll(expr, `\*\*/`, `(?:[^/]+/)*`)
	expr = strings.ReplaceAll(expr, `\*`, `[^/]*`)
	return regexp.MustCompile("^" + expr + "$")
}

// globsQueCasam devolve os padrões da rule que casam com o caminho.
func globsQueCasam(globs []string, caminho string) []string {
	var casam []string
	for _, g := range globs {
		if regexDoGlob(g).MatchString(caminho) {
			casam = append(casam, g)
		}
	}
	return casam
}

func TestGlobsDaRuleDeFrontend(t *testing.T) {
	globs := globsDaRuleDeFrontend(t)
	caminhos := []string{
		// passam a casar
		"src/components/Botao.ts",
		"src/pages/home.js",
		"web/src/api.ts",
		"apps/web/src/lib/formatar.ts",
		"frontend/src/store.ts",
		"client/main.js",
		"src/app/login/login.component.ts",
		"app/javascript/controllers/menu_controller.js",
		// continuam casando
		"src/App.tsx",
		"app/src/main/java/com/ex/ui/Tema.kt",
		"app/src/main/java/com/ex/MainActivity.kt",
		"app/src/main/java/com/ex/PerfilScreen.kt",
		"Loja/PerfilView.swift",
		"Loja/LoginViewController.swift",
		"Sources/App/Views/Lista.swift",
	}
	for _, c := range caminhos {
		assert.NotEmpty(t, globsQueCasam(globs, c), "%s deveria casar", c)
	}
}

func TestGlobsDaRuleDeFrontendNaoPegaBackend(t *testing.T) {
	globs := globsDaRuleDeFrontend(t)
	caminhos := []string{
		// deixam de casar
		"src/main/kotlin/com/ex/web/UsuarioController.kt",
		"src/main/kotlin/com/ex/UsuarioRepository.kt",
		"Sources/App/Controllers/UsuarioController.swift",
		"Package.swift",
		// seguem sem casar
		"src/server.ts",
		"src/users/users.service.ts",
		"scripts/build.js",
		"src/http/client/pagamentos.ts",
		"build.gradle.kts",
	}
	for _, c := range caminhos {
		assert.Empty(t, globsQueCasam(globs, c), "%s não deveria casar", c)
	}
}

func TestGlobsDaRuleDeFrontendConjuntoExato(t *testing.T) {
	esperado := []string{
		"**/*.html", "**/*.css", "**/*.scss", "**/*.jsx", "**/*.tsx", "**/*.vue",
		"**/*.svelte", "**/*.erb", "**/*.cshtml", "**/*.dart", "**/*.xaml",
		"**/*.component.ts",
		"**/components/**/*.ts", "**/components/**/*.js",
		"**/pages/**/*.ts", "**/pages/**/*.js",
		"**/views/**/*.ts", "**/views/**/*.js",
		"**/screens/**/*.ts", "**/screens/**/*.js",
		"**/ui/**/*.ts", "**/ui/**/*.js",
		"**/frontend/**/*.ts", "**/frontend/**/*.js",
		"**/app/javascript/**/*.ts", "**/app/javascript/**/*.js",
		"web/**/*.ts", "web/**/*.js",
		"apps/web/**/*.ts", "apps/web/**/*.js",
		"client/**/*.ts", "client/**/*.js",
		"**/ui/**/*.kt", "**/MainActivity.kt", "**/*Fragment.kt", "**/*Screen.kt",
		"**/UI/**/*.swift", "**/Views/**/*.swift", "**/Screens/**/*.swift",
		"**/*View.swift", "**/*ViewController.swift", "**/*Screen.swift",
	}
	require.Len(t, esperado, 42)
	assert.ElementsMatch(t, esperado, globsDaRuleDeFrontend(t))
}
