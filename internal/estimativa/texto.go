package estimativa

import (
	"strings"
	"unicode"
)

// TamanhoMaxTexto limita o texto vindo de arquivo que chega ao terminal (SEG-01).
const TamanhoMaxTexto = 64

// SanitizarTexto remove de um valor lido de sdd/.metrics tudo o que poderia
// agir sobre o terminal ou disfarçar o texto: controles C0 e C1 (inclui ESC, BEL e DEL),
// marcas bidi (U+202A-202E, U+2066-2069, U+200E, U+200F, U+061C) e os separadores
// U+2028 e U+2029. Limita o resultado a TamanhoMaxTexto caracteres.
func SanitizarTexto(s string) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		if unicode.IsControl(r) || ehMarcaOculta(r) {
			continue
		}
		if n == TamanhoMaxTexto {
			break
		}
		b.WriteRune(r)
		n++
	}
	return strings.TrimSpace(b.String())
}

func ehMarcaOculta(r rune) bool {
	switch {
	case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069:
		return true
	}
	switch r {
	case 0x200E, 0x200F, 0x061C, 0x2028, 0x2029:
		return true
	}
	return false
}
