// Package docs embute no binário o guia de atualização (atualizar.md), fonte única do texto que o
// forge update imprime (ARQ-03, DUP-01). Só a variável; a leitura fica em internal/guia.
package docs

import _ "embed"

// Atualizar é o conteúdo de docs/atualizar.md, byte a byte.
//
//go:embed atualizar.md
var Atualizar string
