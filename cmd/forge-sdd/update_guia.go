package main

import (
	"fmt"
	"io"

	"github.com/forge-sdd/cli/docs"
	"github.com/forge-sdd/cli/internal/guia"
)

// imprimirGuia mostra, no fim do forge update e do --dry-run, os passos do guia embutido entre a
// versão do projeto e a nova (guia.Intervalo) e, por último, o link do guia. Intervalo vazio: nada.
func imprimirGuia(w io.Writer, anterior, nova string) {
	secoes, link := guia.Intervalo(docs.Atualizar, anterior, nova)
	if len(secoes) == 0 && !link {
		return
	}
	if len(secoes) > 0 {
		fmt.Fprintf(w, "\nO que rodar ao atualizar de %s para %s (guia de atualização):\n", anterior, nova)
		for _, s := range secoes {
			fmt.Fprintf(w, "\n## %s\n\n%s\n", s.Titulo, s.Corpo)
		}
	}
	fmt.Fprintf(w, "\nGuia de atualização (inclui \"Em toda atualização\"): %s\n", guia.Link)
}
