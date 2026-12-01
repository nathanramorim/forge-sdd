// Package guia lê o guia de atualização (docs/atualizar.md): as seções "## <título>" e, em cada
// seção, se há pelo menos um passo. Recebe o texto pronto; não faz I/O nem importa gate ou cmd
// (ARQ-01, ARQ-02). É a fonte única dessa leitura para o gate (P-30) e o forge update (DUP-01).
package guia

import (
	"regexp"
	"strings"
)

// Secao é um bloco "## <titulo>" do guia, até o próximo "## ".
type Secao struct {
	Titulo string // texto após "## ", sem espaços nas pontas
	Versao string // "5.3.4-beta" quando o título é uma versão X.Y.Z[-sufixo]; vazio nas demais ("Em toda atualização")
	Corpo  string
}

var (
	versaoRe = regexp.MustCompile(`^\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$`)
	itemRe   = regexp.MustCompile(`^\s*([-*]|\d+\.)\s+\S`)
	cercaRe  = regexp.MustCompile("^\\s*```")
)

// Secoes devolve as seções "## " do texto, na ordem em que aparecem. O que vem antes da primeira
// seção (título "# " e introdução) fica de fora; linha "## " dentro de bloco de código cercado
// não abre seção.
func Secoes(texto string) []Secao {
	var (
		out    []Secao
		atual  *Secao
		corpo  []string
		dentro bool
	)
	fechar := func() {
		if atual != nil {
			atual.Corpo = strings.Trim(strings.Join(corpo, "\n"), "\n")
			out = append(out, *atual)
		}
	}
	for _, l := range strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n") {
		if cercaRe.MatchString(l) {
			dentro = !dentro
		}
		if !dentro && strings.HasPrefix(l, "## ") {
			fechar()
			titulo := strings.TrimSpace(strings.TrimPrefix(l, "## "))
			atual = &Secao{Titulo: titulo}
			if versaoRe.MatchString(titulo) {
				atual.Versao = titulo
			}
			corpo = nil
			continue
		}
		if atual != nil {
			corpo = append(corpo, l)
		}
	}
	fechar()
	return out
}

// TemPasso diz se o corpo da seção tem um passo: item de lista ("- ", "* ", "N. ") ou bloco de
// código cercado por crases. Só prosa não conta.
func TemPasso(s Secao) bool {
	for _, l := range strings.Split(s.Corpo, "\n") {
		if itemRe.MatchString(l) || cercaRe.MatchString(l) {
			return true
		}
	}
	return false
}

// DaVersao diz se a seção é da versão X.Y.Z informada: Versao igual a ela ou com sufixo
// ("5.3.4" casa "5.3.4" e "5.3.4-beta", não "5.3.40").
func (s Secao) DaVersao(xyz string) bool {
	return xyz != "" && (s.Versao == xyz || strings.HasPrefix(s.Versao, xyz+"-"))
}
