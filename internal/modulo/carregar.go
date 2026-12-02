package modulo

import (
	"sort"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Deps injeta as bordas de Ativos (TST-04). Campo nil usa o padrão do forge.
type Deps struct {
	// ConstituicaoLocal devolve o texto da Constituição da árvore de trabalho de dir. É a leitura
	// barata que decide se vale ir adiante; só pode restringir, nunca liberar um módulo.
	ConstituicaoLocal func(dir string) (string, error)
	// ConstituicaoBase devolve o texto da Constituição da branch base (ADR-0022). Só é chamada
	// quando a local lista algum módulo.
	ConstituicaoBase func(dir string) (string, error)
	// Raiz resolve a pasta do usuário. Só é chamada com módulo permitido nas duas Constituições.
	Raiz func() (Raiz, error)
	// Listar e Verificar leem a confiança e o disco do usuário.
	Listar    func(Raiz) ([]Item, error)
	Verificar func(Raiz, string, string) (Instalado, error)
}

// Ativo é um módulo pronto para aparecer no --help e rodar: permitido na base, instalado,
// autorizado, com hashes conferidos e contrato compatível (RN-4).
type Ativo struct {
	Nome      string
	Versao    string
	Manifesto Manifesto
}

// Ativos devolve os módulos que o forge pode oferecer em dir. Sem módulo permitido (`nenhum` ou
// campo ausente) não toca a pasta do usuário nem cria processo (RN-1). Módulo ausente, quebrado
// ou incompatível é ignorado em silêncio (RN-2); o aviso é do doctor.
func Ativos(dir string, d Deps) []Ativo {
	local := nomesPermitidos(d.ConstituicaoLocal, dir)
	if len(local) == 0 {
		return nil
	}
	base := nomesPermitidos(d.ConstituicaoBase, dir)
	var nomes []string
	for _, n := range local {
		if contem(base, n) && nomeValido.MatchString(n) {
			nomes = append(nomes, n)
		}
	}
	if len(nomes) == 0 {
		return nil
	}
	resolver := d.Raiz
	if resolver == nil {
		resolver = RaizPadrao
	}
	r, err := resolver()
	if err != nil {
		return nil
	}
	listar, verificar := d.Listar, d.Verificar
	if listar == nil {
		listar = Listar
	}
	if verificar == nil {
		verificar = Verificar
	}
	itens, err := listar(r)
	if err != nil {
		return nil
	}
	var ativos []Ativo
	for _, nome := range nomes {
		if a, ok := melhorVersao(r, nome, itens, verificar); ok {
			ativos = append(ativos, a)
		}
	}
	return ativos
}

// nomesPermitidos lê o campo `Módulos permitidos` do texto que a função devolve. Erro de leitura
// é lista vazia: na dúvida, nenhum módulo.
func nomesPermitidos(ler func(string) (string, error), dir string) []string {
	if ler == nil {
		return nil
	}
	txt, err := ler(dir)
	if err != nil {
		return nil
	}
	m, err := vcs.LeModosDaBranchBase(txt)
	if err != nil {
		return nil
	}
	return m.ModulosLista()
}

func contem(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// melhorVersao escolhe a maior versão autorizada que ainda confere no disco.
func melhorVersao(r Raiz, nome string, itens []Item, verificar func(Raiz, string, string) (Instalado, error)) (Ativo, bool) {
	var versoes []string
	for _, it := range itens {
		if it.Nome == nome && it.Autorizado {
			versoes = append(versoes, it.Versao)
		}
	}
	sort.Slice(versoes, func(i, j int) bool {
		if c := config.CompareVersions(versoes[i], versoes[j]); c != 0 {
			return c > 0
		}
		return versoes[i] > versoes[j]
	})
	for _, v := range versoes {
		inst, err := verificar(r, nome, v)
		if err == nil {
			return Ativo{Nome: nome, Versao: v, Manifesto: inst.Manifesto}, true
		}
	}
	return Ativo{}, false
}
