package scaffold

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/forge-sdd/cli/internal/eol"
)

// regrasPublicadas mapeia, por caminho, o sha256 (em LF) de cada rule sdd-*, schema.json e mcp.json publicado
// pelo forge depois da 5.0 para a primeira versão que o publicou ("próxima": está na main e sai na
// release seguinte); os textos da 5.0 já estão em v50Table e os anteriores a ela ficam de fora.
// Mudou um template gerenciado: acrescente a linha nova (um teste cobra). Linha de texto que saiu em
// tag nunca é removida, senão o update volta a dizer "você editou" a quem não editou.
var regrasPublicadas = map[string]map[string]string{
	".agents/rules/sdd-fluxo-e-portao.md": {
		"ef71a94485ffd098046e8ffa179350645b3c69d92f947b2543d667b09b5ea9ba": "5.2.1-beta",
		"b6de66b5e0d09b8a3ad0e18011d0f6574d77dd450dc675a197715e000bc68f2f": "5.3.1-beta",
		"26425594571974b1c7a865b2f5c5cc4b7bdd74b3b0db7892631c75a8138d2bb2": "5.3.3-beta",
		"4c005ca74755bf28b6da7e6a1ae974bf6fb6840c7445bb64944acdd7e625fa9f": "próxima",
		"5fd223e63afaebb89667ea2138a2bd3cfa4dfc831c22eb05f3f3d8b4ae094311": "próxima",
		"357a65850667a51d286d80dec25bec86598ee00c734416c3fd90caf3ddfd7071": "próxima",
	},
	".agents/rules/sdd-frontend-e-ux.md": {
		"70733d2760221e367b8814e3d837c0f65f93881a38beae72285ecca17a17f0ba": "próxima",
	},
	// Com o servidor git (uvx mcp-server-git), igual desde antes da 5.0 até a 5.3.1-beta.
	".vscode/mcp.json": {
		"24e84f0af7d0a210019e8cefc6b633b8e07403dabd4ec245966296af8b92d00c": "5.0.0",
		"158548c71ac2c30f58a407bb093df9e8693407a175110fa1b71f4ffcfc25ca76": "próxima",
	},
	".gemini/mcp.json": {
		"24e84f0af7d0a210019e8cefc6b633b8e07403dabd4ec245966296af8b92d00c": "5.0.0",
		"158548c71ac2c30f58a407bb093df9e8693407a175110fa1b71f4ffcfc25ca76": "próxima",
	},
	schemaMetricasRel: {
		"75bb3992ad68b9c7da8d571dc9b83b91f1ef7d00865a8ea78b338036719a853a": "5.1.0-beta",
	},
}

// textoPublicado diz se conteudo é, ignorando CRLF x LF, um texto de regrasPublicadas para rel.
// Os templates gerenciados não têm diretiva, então o arquivo gravado é igual ao template.
func textoPublicado(rel string, conteudo []byte) bool {
	_, ok := regrasPublicadas[rel][sha256LF(conteudo)]
	return ok
}

// sha256LF é o sha256 em hexadecimal do conteúdo com quebras de linha em LF.
func sha256LF(b []byte) string {
	sum := sha256.Sum256(eol.LF(b))
	return hex.EncodeToString(sum[:])
}
