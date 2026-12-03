package pipeline

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Integração da esteira fluida (feat-126-08, ADR-0035 D-1, D-2 e D-4): cada PR de task entra numa
// branch `feat/<iniciativa>-integracao`, que nasce da principal, por commit de merge. A integração
// só vai à principal por PR mesclado pelo dono: nada aqui mescla na principal, em nenhum método.

// Erros da integração.
var (
	// ErrJuncaoMetodo: squash, rebase ou método vazio. Só o commit de merge deixa o head_sha aprovado
	// como ancestral da integração (fix-106-24d: o squash apagou um arquivo).
	ErrJuncaoMetodo = errors.New("a junção na integração é por commit de merge: squash e rebase são recusados")
	// ErrJuncaoHeadDiferente: o HEAD do PR não é o que o parecer aprovou.
	ErrJuncaoHeadDiferente = errors.New("o HEAD do PR não é o HEAD que o parecer aprovou")
	// ErrJuncaoDestino: o destino da junção não é a integração da iniciativa (nunca a principal).
	ErrJuncaoDestino = errors.New("o destino da junção precisa ser a integração da própria iniciativa, nunca a principal")
	// ErrJuncaoPedido: pedido malformado (PR, HEAD ou branch).
	ErrJuncaoPedido = errors.New("pedido de junção inválido")
	// ErrNaoAncestral: um commit aprovado não está na integração.
	ErrNaoAncestral = errors.New("um commit aprovado não está na integração")
	// ErrConflitoDeJuncao: o merge na integração conflita; a esteira para e chama o dono (feat-126-09).
	ErrConflitoDeJuncao = errors.New("conflito de merge na integração")
)

// GitIntegracao é o git que a integração usa; injetável nos testes (TST-04). Nenhum método recebe
// nem aceita a principal como destino de escrita.
type GitIntegracao interface {
	// RevParse resolve uma ref para o commit completo.
	RevParse(ref string) (string, error)
	// RefExiste diz se a ref existe.
	RefExiste(ref string) bool
	// Buscar traz as refs do remoto.
	Buscar() error
	// CriarBranch cria a branch local no commit; recusa branch que já existe.
	CriarBranch(nome, sha string) error
	// AlinharComOrigem leva a branch local para origin/<nome> quando é um avanço dela; diverge → erro.
	AlinharComOrigem(nome string) error
	// Publicar envia a branch local ao remoto, sem força.
	Publicar(nome string) error
	// MesclarSemFF cria um commit de merge de origem em destino (nunca fast-forward) e devolve o commit.
	MesclarSemFF(destino, origemSHA, mensagem string) (string, error)
	// Ancestral diz se `ancestral` é ancestral de `ref` (ou igual a ela).
	Ancestral(ancestral, ref string) (bool, error)
}

var integracaoRe = regexp.MustCompile(`^feat/([a-z0-9]+(?:-[a-z0-9]+)+)-integracao$`)

// BranchDeIntegracao devolve `feat/<iniciativa>-integracao` (D-1).
func BranchDeIntegracao(iniciativa string) (string, error) {
	if !layout.ValidInitiative(iniciativa) || len(iniciativa) > 100 {
		return "", fmt.Errorf("iniciativa %q inválida", LimparTextoDelegacao(iniciativa, 60))
	}
	return "feat/" + iniciativa + "-integracao", nil
}

// IniciativaDaIntegracao devolve a iniciativa de uma branch `feat/<id>-<nome>-integracao`.
func IniciativaDaIntegracao(branch string) (string, bool) {
	m := integracaoRe.FindStringSubmatch(branch)
	if m == nil || !layout.ValidInitiative(m[1]) {
		return "", false
	}
	return m[1], true
}

var branchDeTaskRe = regexp.MustCompile(`^(feat|fix)/[a-z0-9][a-z0-9._-]*(/[a-z0-9][a-z0-9._-]*)*$`)

// PedidoJuncao é a junção de um PR de task na integração. HeadParecer é o head_sha do parecer
// `conforme`; Metodo precisa ser `merge`.
type PedidoJuncao struct {
	Iniciativa  string
	PR          int
	Branch      string
	Metodo      string
	HeadParecer string
}

// DepsIntegracao reúne o VCS, o git e o nome da principal (de onde a confiança vem, nunca da árvore).
type DepsIntegracao struct {
	VCS       vcs.Adaptador
	Git       GitIntegracao
	Principal string
}

// ResultadoIntegracao diz o que a junção fez; JaIntegrada é a retomada: o HEAD já estava na integração.
type ResultadoIntegracao struct {
	Integracao  string
	HeadSHA     string
	JaIntegrada bool
}

func (d DepsIntegracao) local() bool { return d.VCS == nil || d.VCS.Nome() == "nenhum" }

// refDaIntegracao é a ref onde a integração "vale": no github o remoto (onde o PR mescla), sem VCS a
// branch local.
func (d DepsIntegracao) refDaIntegracao(integracao string) string {
	if d.local() {
		return "refs/heads/" + integracao
	}
	return "refs/remotes/origin/" + integracao
}

func destinoValido(destino, principal string) bool {
	if destino == "" || destino == principal || destino == "main" || destino == "master" {
		return false
	}
	_, ok := IniciativaDaIntegracao(destino)
	return ok
}

// Juntar põe o PR de uma task na integração da iniciativa, por commit de merge, preso ao HEAD que o
// parecer aprovou. Squash, rebase, HEAD diferente, base diferente da integração e destino na
// principal são recusados. Se o HEAD já está na integração, não mescla de novo (retomada).
func Juntar(dir string, p PedidoJuncao, d DepsIntegracao) (ResultadoIntegracao, error) {
	if p.Metodo != vcs.MetodoMerge {
		return ResultadoIntegracao{}, fmt.Errorf("%w (pedido: %q)", ErrJuncaoMetodo, LimparTextoDelegacao(p.Metodo, 20))
	}
	head := strings.ToLower(strings.TrimSpace(p.HeadParecer))
	if len(head) < 40 || !hexaSHA.MatchString(head) {
		return ResultadoIntegracao{}, fmt.Errorf("%w: o HEAD do parecer precisa ser o commit completo", ErrJuncaoPedido)
	}
	if d.Git == nil {
		return ResultadoIntegracao{}, errors.New("a junção precisa do git")
	}
	integracao, err := BranchDeIntegracao(p.Iniciativa)
	if err != nil {
		return ResultadoIntegracao{}, err
	}
	if !destinoValido(integracao, d.Principal) {
		return ResultadoIntegracao{}, fmt.Errorf("%w: %q", ErrJuncaoDestino, integracao)
	}
	res := ResultadoIntegracao{Integracao: integracao, HeadSHA: head}
	ref := d.refDaIntegracao(integracao)
	estadoMesclado := false
	// A identidade vem antes do atalho da retomada: um HEAD que já é ancestral da integração (o
	// commit da principal, por exemplo) não prova que a task entrou. O HEAD precisa ser o do PR.
	if d.local() {
		if !branchDeTaskRe.MatchString(p.Branch) || p.Branch == integracao || p.Branch == d.Principal {
			return ResultadoIntegracao{}, fmt.Errorf("%w: branch %q", ErrJuncaoPedido, LimparTextoDelegacao(p.Branch, 60))
		}
		atual, err := d.Git.RevParse("refs/heads/" + p.Branch)
		if err != nil {
			return ResultadoIntegracao{}, fmt.Errorf("ler a branch %s: %w", LimparTextoDelegacao(p.Branch, 60), err)
		}
		if atual != head {
			return ResultadoIntegracao{}, fmt.Errorf("%w: a branch está em %s e o parecer aprovou %s", ErrJuncaoHeadDiferente, curtoSHA(atual), curtoSHA(head))
		}
	} else {
		if p.PR <= 0 {
			return ResultadoIntegracao{}, fmt.Errorf("%w: número de PR %d", ErrJuncaoPedido, p.PR)
		}
		det, err := d.VCS.DetalhesDoPR(dir, p.PR)
		if err != nil {
			return ResultadoIntegracao{}, fmt.Errorf("ler o PR #%d: %w", p.PR, err)
		}
		if det.Numero != p.PR || (det.Estado != vcs.EstadoAberto && det.Estado != vcs.EstadoMesclado) {
			return ResultadoIntegracao{}, fmt.Errorf("%w: o PR #%d não está aberto", ErrJuncaoPedido, p.PR)
		}
		estadoMesclado = det.Estado == vcs.EstadoMesclado
		if det.Base != integracao {
			return ResultadoIntegracao{}, fmt.Errorf("%w: o PR #%d tem base %q, não %q", ErrJuncaoDestino, p.PR, LimparTextoDelegacao(det.Base, 60), integracao)
		}
		if det.HeadSHA != head {
			return ResultadoIntegracao{}, fmt.Errorf("%w: o PR #%d está em %s e o parecer aprovou %s", ErrJuncaoHeadDiferente, p.PR, curtoSHA(det.HeadSHA), curtoSHA(head))
		}
	}
	if !d.local() && estadoMesclado {
		// PR já mesclado: nunca se mescla de novo. Busca o remoto (a ref local pode estar velha) e só confere.
		if err := d.Git.Buscar(); err != nil {
			return ResultadoIntegracao{}, fmt.Errorf("buscar a integração: %w", err)
		}
		ok, err := d.Git.Ancestral(head, ref)
		if err != nil {
			return ResultadoIntegracao{}, err
		}
		if !ok {
			return ResultadoIntegracao{}, fmt.Errorf("%w: o PR #%d consta como mesclado, mas %s não está em %s", ErrNaoAncestral, p.PR, curtoSHA(head), integracao)
		}
		res.JaIntegrada = true
		return res, nil
	}
	if ja, err := d.Git.Ancestral(head, ref); err == nil && ja {
		res.JaIntegrada = true
		return res, nil
	}
	if d.local() {
		if _, err := d.Git.MesclarSemFF(integracao, head, "merge: "+LimparTextoDelegacao(p.Branch, 80)+" na integração de "+p.Iniciativa); err != nil {
			return ResultadoIntegracao{}, fmt.Errorf("juntar %s: %w", LimparTextoDelegacao(p.Branch, 60), err)
		}
	} else {
		if err := d.VCS.Mesclar(dir, vcs.Mescla{Numero: p.PR, Metodo: vcs.MetodoMerge, HeadSHA: head}); err != nil {
			return ResultadoIntegracao{}, fmt.Errorf("juntar o PR #%d: %w", p.PR, err)
		}
		if err := d.Git.Buscar(); err != nil {
			return ResultadoIntegracao{}, fmt.Errorf("buscar a integração depois da junção: %w", err)
		}
	}
	ok, err := d.Git.Ancestral(head, ref)
	if err != nil {
		return ResultadoIntegracao{}, err
	}
	if !ok {
		return ResultadoIntegracao{}, fmt.Errorf("%w: %s não é ancestral de %s depois da junção", ErrNaoAncestral, curtoSHA(head), integracao)
	}
	return res, nil
}

func curtoSHA(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}

// ConferirAprovados confere que o head_sha aprovado de cada task é ancestral da integração (D-4).
func ConferirAprovados(d DepsIntegracao, integracao string, heads map[string]string) error {
	ids := make([]string, 0, len(heads))
	for id := range heads {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	ref := d.refDaIntegracao(integracao)
	for _, id := range ids {
		ok, err := d.Git.Ancestral(heads[id], ref)
		if err != nil {
			return fmt.Errorf("conferir %s: %w", id, err)
		}
		if !ok {
			return fmt.Errorf("%w: %s (%s) não está em %s", ErrNaoAncestral, id, curtoSHA(heads[id]), integracao)
		}
	}
	return nil
}

// TrazerPrincipal traz a principal para dentro da integração, por merge, e publica a integração. É o
// único merge que envolve a principal, e ela é só a origem: o destino é sempre a integração (D-4).
func TrazerPrincipal(d DepsIntegracao, iniciativa, principalSHA string) error {
	integracao, err := BranchDeIntegracao(iniciativa)
	if err != nil {
		return err
	}
	if !destinoValido(integracao, d.Principal) {
		return fmt.Errorf("%w: %q", ErrJuncaoDestino, integracao)
	}
	if len(principalSHA) < 40 || !hexaSHA.MatchString(principalSHA) {
		return fmt.Errorf("%w: commit da principal inválido", ErrJuncaoPedido)
	}
	if !d.local() {
		if err := d.Git.AlinharComOrigem(integracao); err != nil {
			return err
		}
	}
	if ja, err := d.Git.Ancestral(principalSHA, "refs/heads/"+integracao); err != nil {
		return err
	} else if !ja {
		if _, err := d.Git.MesclarSemFF(integracao, principalSHA, "merge: a principal na integração de "+iniciativa); err != nil {
			return fmt.Errorf("trazer a principal: %w", err)
		}
	}
	if d.local() {
		return nil
	}
	return d.Git.Publicar(integracao)
}

// ---- git real ----------------------------------------------------------------------------------

// GitReal é o GitIntegracao sobre o `git` do sistema: argv explícito, sem shell, com prazo (SEG-03).
// A mescla local usa merge-tree e commit-tree, sem mexer na árvore de trabalho nem no índice.
type GitReal struct {
	Dir       string
	Principal string
}

const prazoGitIntegracao = 60 * time.Second

func (g GitReal) run(env []string, args ...string) (string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), prazoGitIntegracao)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = g.Dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	cmd.Env = append(cmd.Env, env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		code = -1
	}
	if err != nil {
		return out.String(), code, fmt.Errorf("git %s: %s", args[0], LimparTextoDelegacao(strings.TrimSpace(errb.String()+" "+out.String()), 200))
	}
	return out.String(), 0, nil
}

func (g GitReal) escrevivel(nome string) error {
	if nome == "" || nome == g.Principal || nome == "main" || nome == "master" || strings.HasPrefix(nome, "-") {
		return fmt.Errorf("%w: %q", ErrJuncaoDestino, LimparTextoDelegacao(nome, 60))
	}
	if _, ok := IniciativaDaIntegracao(nome); !ok {
		return fmt.Errorf("%w: %q não é uma integração", ErrJuncaoDestino, LimparTextoDelegacao(nome, 60))
	}
	return nil
}

// RevParse implementa GitIntegracao.
func (g GitReal) RevParse(ref string) (string, error) {
	if strings.HasPrefix(ref, "-") {
		return "", fmt.Errorf("ref inválida %q", ref)
	}
	out, _, err := g.run(nil, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	return strings.TrimSpace(out), err
}

// RefExiste implementa GitIntegracao.
func (g GitReal) RefExiste(ref string) bool {
	_, err := g.RevParse(ref)
	return err == nil
}

// Buscar implementa GitIntegracao.
func (g GitReal) Buscar() error {
	_, _, err := g.run(nil, "fetch", "--quiet", "--no-write-fetch-head", "origin")
	return err
}

// CriarBranch implementa GitIntegracao.
func (g GitReal) CriarBranch(nome, sha string) error {
	if err := g.escrevivel(nome); err != nil {
		return err
	}
	if !hexaSHA.MatchString(sha) {
		return fmt.Errorf("commit %q inválido", sha)
	}
	if g.RefExiste("refs/heads/" + nome) {
		return fmt.Errorf("a branch %s já existe", nome)
	}
	_, _, err := g.run(nil, "update-ref", "refs/heads/"+nome, sha, strings.Repeat("0", len(sha)))
	return err
}

// AlinharComOrigem implementa GitIntegracao.
func (g GitReal) AlinharComOrigem(nome string) error {
	if err := g.escrevivel(nome); err != nil {
		return err
	}
	remoto, err := g.RevParse("refs/remotes/origin/" + nome)
	if err != nil {
		return nil // a integração ainda não foi publicada: vale a local
	}
	local, err := g.RevParse("refs/heads/" + nome)
	if err != nil {
		_, _, err := g.run(nil, "update-ref", "refs/heads/"+nome, remoto, strings.Repeat("0", len(remoto)))
		return err
	}
	if local == remoto {
		return nil
	}
	ok, err := g.Ancestral(local, "refs/remotes/origin/"+nome)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("a integração local %s divergiu da remota: resolva à mão", nome)
	}
	_, _, err = g.run(nil, "update-ref", "refs/heads/"+nome, remoto, local)
	return err
}

// Publicar implementa GitIntegracao.
func (g GitReal) Publicar(nome string) error {
	if err := g.escrevivel(nome); err != nil {
		return err
	}
	_, _, err := g.run(nil, "push", "--quiet", "origin", "refs/heads/"+nome+":refs/heads/"+nome)
	return err
}

// MesclarSemFF implementa GitIntegracao.
func (g GitReal) MesclarSemFF(destino, origemSHA, mensagem string) (string, error) {
	if err := g.escrevivel(destino); err != nil {
		return "", err
	}
	if !hexaSHA.MatchString(origemSHA) {
		return "", fmt.Errorf("commit %q inválido", origemSHA)
	}
	atual, err := g.RevParse("refs/heads/" + destino)
	if err != nil {
		return "", fmt.Errorf("a integração %s não existe: %w", destino, err)
	}
	saida, code, err := g.run(nil, "merge-tree", "--write-tree", atual, origemSHA)
	if err != nil {
		if code == 1 {
			return "", fmt.Errorf("%w: ao juntar %s em %s a esteira para e chama o dono", ErrConflitoDeJuncao, curtoSHA(origemSHA), destino)
		}
		return "", err
	}
	arvore := strings.TrimSpace(strings.SplitN(saida, "\n", 2)[0])
	if !hexaSHA.MatchString(arvore) {
		return "", errors.New("o git não devolveu a árvore da junção")
	}
	ident := []string{"GIT_AUTHOR_NAME=forge-sdd", "GIT_AUTHOR_EMAIL=forge-sdd@localhost", "GIT_COMMITTER_NAME=forge-sdd", "GIT_COMMITTER_EMAIL=forge-sdd@localhost"}
	if nome, _, e := g.run(nil, "config", "user.name"); e == nil && strings.TrimSpace(nome) != "" {
		if mail, _, e := g.run(nil, "config", "user.email"); e == nil && strings.TrimSpace(mail) != "" {
			ident = nil
		}
	}
	novo, _, err := g.run(ident, "commit-tree", arvore, "-p", atual, "-p", origemSHA, "-m", mensagem)
	if err != nil {
		return "", err
	}
	novo = strings.TrimSpace(novo)
	if _, _, err := g.run(nil, "update-ref", "refs/heads/"+destino, novo, atual); err != nil {
		return "", err
	}
	return novo, nil
}

// Ancestral implementa GitIntegracao.
func (g GitReal) Ancestral(ancestral, ref string) (bool, error) {
	if !hexaSHA.MatchString(ancestral) || strings.HasPrefix(ref, "-") {
		return false, fmt.Errorf("pedido inválido")
	}
	if !g.RefExiste(ref) {
		return false, fmt.Errorf("a ref %s não existe", LimparTextoDelegacao(ref, 80))
	}
	_, code, err := g.run(nil, "merge-base", "--is-ancestor", ancestral, ref)
	if err == nil {
		return true, nil
	}
	if code == 1 {
		return false, nil
	}
	return false, err
}
