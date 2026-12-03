package pipeline

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Nenhum agente mescla na principal (feat-126-06, ADR-0035 D-5, D-8 e D-10). Só o dono mescla, com
// duas exceções estreitas e presas ao HEAD revisado: a spec inicial no modo `sem-humano` e o PR de
// feature que o dono liberou para aquele PR e aquele HEAD. Toda a decisão lê da principal
// (origin/<base>) e do GitHub: o parecer da spec é um comentário do dono no próprio PR, preso ao HEAD
// que o GitHub informa, e a liberação carrega uma prova (HMAC) que o agente não gera. Nada vale por
// estar na árvore de trabalho, que o agente escreve sem passar pelo guard de Bash.

const caminhoConstituicao = "sdd/memory/constitution.md"

// arquivosDaSpecInicial são os três arquivos que provam que a iniciativa já passou da spec inicial.
var arquivosDaSpecInicial = []string{"discovery.md", "criteria.md", "plan.md"}

var (
	hexaSHA               = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
	adrNovaRe             = regexp.MustCompile(`^sdd/spec/adr/[^/]+\.md$`)
	metricaDeSessaoRe     = regexp.MustCompile(`^sdd/\.metrics/session-[^/]+\.json$`)
	arquivoDaIniciativaRe = regexp.MustCompile(`^sdd/discovery/([a-z0-9]+(?:-[a-z0-9]+)+)/(.+)$`)
	avisoSemHumanoRe      = regexp.MustCompile(`(?m)^Riscos do modo sem-humano aceitos pelo dono em [0-9]{4}-[0-9]{2}-[0-9]{2}[ \t]*\r?$`)
)

// ViaDaMescla diz por qual exceção a mescla foi autorizada.
type ViaDaMescla string

const (
	ViaSpecSemHumano ViaDaMescla = "spec-sem-humano"
	ViaLiberacao     ViaDaMescla = "liberacao-por-pr"
	// ViaIntegracao é a junção de um PR de task na integração da própria iniciativa (ADR-0035 D-2, D-5).
	ViaIntegracao ViaDaMescla = "integracao-da-iniciativa"
)

// PedidoDeMescla é o que o comando `gh pr merge` pede, como o guard o leu.
type PedidoDeMescla struct {
	PR      int
	Metodo  string // `merge` ou `squash`
	HeadSHA string // o valor de --match-head-commit
	Admin   bool
	Auto    bool
}

// DecisaoDeMescla é a resposta da consulta: Pode, a exceção usada e o motivo da recusa.
type DecisaoDeMescla struct {
	Pode   bool
	Via    ViaDaMescla
	Motivo string
}

func recusa(formato string, a ...any) DecisaoDeMescla {
	return DecisaoDeMescla{Motivo: fmt.Sprintf(formato, a...)}
}

// contextoDaMescla é o que as duas exceções leem uma vez só: a principal, a Constituição dela e o PR.
type contextoDaMescla struct {
	dir          string
	principal    gate.Principal
	constituicao string
	modos        vcs.Modos
	pr           vcs.DetalhesPR
	// baseIntegracao diz que a base do PR é uma `-integracao` e não a principal; só a junção da
	// esteira fluida (decideIntegracao) aceita isso.
	baseIntegracao bool
}

// carregaMescla lê a principal (com um `git fetch`) e o PR. Qualquer leitura que falha recusa.
func carregaMescla(dir string, pr int, run vcs.Runner) (contextoDaMescla, string) {
	c := contextoDaMescla{dir: dir}
	if pr <= 0 {
		return c, "número de PR inválido"
	}
	p, ok := gate.LePrincipal(dir, true)
	if !ok {
		return c, "a branch principal não pôde ser lida"
	}
	c.principal = p
	txt, ok := p.Arquivo(caminhoConstituicao)
	if !ok {
		return c, "a Constituição da principal não pôde ser lida"
	}
	modos, err := vcs.LeModosDaBranchBase(txt)
	if err != nil {
		return c, "a Constituição da principal é inválida: " + err.Error()
	}
	if modos.VCS != "github" {
		return c, fmt.Sprintf("o VCS da principal é %q: só o github tem PR para mesclar", modos.VCS)
	}
	adapt, err := vcs.Novo(modos.VCS, run)
	if err != nil {
		return c, err.Error()
	}
	det, err := adapt.DetalhesDoPR(dir, pr)
	if err != nil {
		return c, "o PR não pôde ser lido no GitHub: " + err.Error()
	}
	if det.Numero != pr || !hexaSHA.MatchString(det.HeadSHA) {
		return c, "o GitHub não informou o HEAD do PR"
	}
	if det.Estado != vcs.EstadoAberto {
		return c, fmt.Sprintf("o PR #%d não está aberto (%s)", pr, det.Estado)
	}
	if det.Base != p.Nome() {
		if _, ok := IniciativaDaIntegracao(det.Base); !ok || !destinoValido(det.Base, p.Nome()) {
			return c, fmt.Sprintf("o PR #%d tem base %q, não a principal %q", pr, det.Base, p.Nome())
		}
		c.baseIntegracao = true
	}
	c.constituicao, c.modos, c.pr = txt, modos, det
	return c, ""
}

// specSemHumano é a casa única da exceção `sem-humano` (a regra que `AutorizaMescla` consulta): diz
// se o PR é a spec inicial de uma iniciativa, no modo sem-humano, com aviso aceito e Conferência 1 do
// HEAD, e o que falta.
func (c contextoDaMescla) specSemHumano() (bool, string) {
	if !c.modos.SpecSemDono() {
		return false, "o Modo de revisão humana da principal não é sem-humano: o dono mescla a spec"
	}
	if !avisoSemHumanoRe.MatchString(c.constituicao) {
		return false, "o aviso de riscos do sem-humano não está registrado como aceito na Constituição da principal"
	}
	if !parecerNoPR(c.pr, harness.PontoSpec) {
		return false, "não há Conferência 1 conforme do dono, no próprio PR, para o HEAD atual (commit depois do parecer?)"
	}
	if len(c.pr.Arquivos) == 0 {
		return false, "o PR não tem arquivos no diff"
	}
	iniciativa := ""
	for _, a := range c.pr.Arquivos {
		if a.Status != "added" {
			return false, fmt.Sprintf("%s não é arquivo novo (%s): só arquivo adicionado entra na exceção", a.Caminho, a.Status)
		}
		ini, ok := arquivoPermitidoDaSpec(a.Caminho)
		if !ok {
			return false, fmt.Sprintf("%s está fora do que a exceção alcança (spec da iniciativa, ADR nova, métrica de sessão)", a.Caminho)
		}
		if ini == "" {
			continue
		}
		if iniciativa != "" && iniciativa != ini {
			return false, "o PR mexe em mais de uma iniciativa"
		}
		iniciativa = ini
	}
	if iniciativa == "" {
		return false, "o PR não traz a spec de uma iniciativa"
	}
	for _, nome := range arquivosDaSpecInicial {
		existe, ok := c.principal.Existe("sdd/discovery/" + iniciativa + "/" + nome)
		if !ok {
			return false, "a principal não pôde ser lida para saber se a spec é a inicial"
		}
		if existe {
			return false, fmt.Sprintf("%s já existe na principal: não é a spec inicial, o dono mescla a ampliação", nome)
		}
	}
	return true, "spec inicial, sem-humano, com aviso aceito e Conferência 1 do HEAD"
}

// arquivoPermitidoDaSpec diz se o caminho de um arquivo adicionado pode entrar na exceção e devolve a
// iniciativa dele (vazia para ADR e métrica).
func arquivoPermitidoDaSpec(caminho string) (iniciativa string, ok bool) {
	if strings.Contains(caminho, "..") || strings.Contains(caminho, "//") || strings.HasPrefix(caminho, "/") {
		return "", false
	}
	switch {
	case adrNovaRe.MatchString(caminho), metricaDeSessaoRe.MatchString(caminho):
		return "", true
	}
	m := arquivoDaIniciativaRe.FindStringSubmatch(caminho)
	if m == nil || strings.HasPrefix(m[2], "fixes/") {
		return "", false
	}
	return m[1], true
}

// marcaDeParecerRe é a linha que o Reviewer deixa no PR: `forge-parecer: ponto=spec veredito=conforme head=<sha>`.
var marcaDeParecerRe = regexp.MustCompile(`^forge-parecer: ponto=(spec|entrega) veredito=([a-z]+) head=([0-9a-f]{40})[ \t]*\r?$`)

// parecerNoPR diz se o PR traz um parecer `conforme` do ponto, em comentário de OWNER ou MEMBER, para o HEAD
// que o GitHub informa agora. Um parecer não conforme do mesmo HEAD, em qualquer comentário confiável,
// desfaz o conforme. Comentário de quem não é do repositório é dado, nunca prova.
func parecerNoPR(pr vcs.DetalhesPR, ponto string) bool {
	conforme := false
	for _, c := range pr.Comentarios {
		if c.Associacao != "OWNER" && c.Associacao != "MEMBER" {
			continue
		}
		for _, linha := range strings.Split(c.Corpo, "\n") {
			m := marcaDeParecerRe.FindStringSubmatch(linha)
			if m == nil || m[1] != ponto || m[3] != pr.HeadSHA {
				continue
			}
			if m[2] != harness.VereditoConforme {
				return false
			}
			conforme = true
		}
	}
	return conforme
}
