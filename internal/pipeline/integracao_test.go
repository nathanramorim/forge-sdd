package pipeline

import (
	"errors"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const iniDemo = "126-demo"

// repoDeIntegracao cria um repositório com a principal, a integração da iniciativa (criada pelo GitReal,
// a partir da principal) e uma branch de task com um commit. Devolve o dir, o commit da task e o git real.
func repoDeIntegracao(t *testing.T) (dir, headTask string, g GitReal) {
	t.Helper()
	dir = t.TempDir()
	testutil.InitRepo(t, dir, "main")
	testutil.WriteFile(t, dir, "base.txt", "base\n")
	testutil.Git(t, dir, "add", ".")
	testutil.Git(t, dir, "commit", "-q", "-m", "base")
	g = GitReal{Dir: dir, Principal: "main"}
	sha, err := g.RevParse("refs/heads/main")
	require.NoError(t, err)
	integ, _ := BranchDeIntegracao(iniDemo)
	require.NoError(t, g.CriarBranch(integ, sha))
	testutil.Git(t, dir, "checkout", "-q", "-b", "feat/126-01-a", sha)
	testutil.WriteFile(t, dir, "a.txt", "a\n")
	testutil.Git(t, dir, "add", ".")
	testutil.Git(t, dir, "commit", "-q", "-m", "task a")
	headTask, err = g.RevParse("refs/heads/feat/126-01-a")
	require.NoError(t, err)
	testutil.Git(t, dir, "checkout", "-q", "main")
	return dir, headTask, g
}

func depsLocais(t *testing.T, g GitReal) DepsIntegracao {
	t.Helper()
	ad, err := vcs.Novo("nenhum", nil)
	require.NoError(t, err)
	return DepsIntegracao{VCS: ad, Git: g, Principal: "main"}
}

func pais(t *testing.T, dir, ref string) []string {
	t.Helper()
	return strings.Fields(testutil.Git(t, dir, "log", "-1", "--format=%P", ref))
}

// TestJuncaoNaIntegracaoSemSquash: a junção é por commit de merge; squash, rebase, método vazio, HEAD
// diferente do parecer e destino na principal são recusados sem tocar em ref nenhuma (TST-03).
func TestJuncaoNaIntegracaoSemSquash(t *testing.T) {
	dir, head, g := repoDeIntegracao(t)
	d := depsLocais(t, g)
	integ, _ := BranchDeIntegracao(iniDemo)
	antes, _ := g.RevParse("refs/heads/" + integ)
	principalAntes, _ := g.RevParse("refs/heads/main")
	pedido := PedidoJuncao{Iniciativa: iniDemo, Branch: "feat/126-01-a", Metodo: vcs.MetodoMerge, HeadParecer: head}

	t.Run("squash, rebase e método vazio são recusados", func(t *testing.T) {
		for _, m := range []string{vcs.MetodoSquash, "rebase", "", "MERGE", "merge --squash"} {
			p := pedido
			p.Metodo = m
			_, err := Juntar(dir, p, d)
			require.ErrorIs(t, err, ErrJuncaoMetodo, "método %q", m)
		}
		atual, _ := g.RevParse("refs/heads/" + integ)
		assert.Equal(t, antes, atual, "recusar não mexe na integração")
	})

	t.Run("HEAD diferente do parecer é recusado", func(t *testing.T) {
		p := pedido
		p.HeadParecer = antes // o commit da principal, não o da task
		_, err := Juntar(dir, p, d)
		require.ErrorIs(t, err, ErrJuncaoHeadDiferente)
		p.HeadParecer = "abc"
		_, err = Juntar(dir, p, d)
		require.ErrorIs(t, err, ErrJuncaoPedido)
		atual, _ := g.RevParse("refs/heads/" + integ)
		assert.Equal(t, antes, atual)
	})

	t.Run("a principal nunca é destino", func(t *testing.T) {
		dd := d
		dd.Principal = integ // a "principal" configurada seria a integração: recusa
		_, err := Juntar(dir, pedido, dd)
		require.ErrorIs(t, err, ErrJuncaoDestino)
		_, err = g.MesclarSemFF("main", head, "x")
		require.ErrorIs(t, err, ErrJuncaoDestino)
		require.ErrorIs(t, g.Publicar("main"), ErrJuncaoDestino)
		require.ErrorIs(t, g.CriarBranch("main2", head), ErrJuncaoDestino)
		atual, _ := g.RevParse("refs/heads/main")
		assert.Equal(t, principalAntes, atual)
	})

	t.Run("branch de task fora do padrão ou a própria integração é recusada", func(t *testing.T) {
		for _, b := range []string{"", "main", integ, "--upload-pack=x", "feat/../x", "feat/A b"} {
			p := pedido
			p.Branch = b
			_, err := Juntar(dir, p, d)
			require.ErrorIs(t, err, ErrJuncaoPedido, "branch %q", b)
		}
	})

	t.Run("a junção cria commit de merge e o HEAD aprovado é ancestral", func(t *testing.T) {
		res, err := Juntar(dir, pedido, d)
		require.NoError(t, err)
		assert.False(t, res.JaIntegrada)
		assert.Len(t, pais(t, dir, integ), 2, "commit de merge, nunca squash nem rebase")
		ok, err := g.Ancestral(head, "refs/heads/"+integ)
		require.NoError(t, err)
		assert.True(t, ok)
		assert.Equal(t, principalAntes, mustRev(t, g, "refs/heads/main"), "a principal não mudou")
	})

	t.Run("repetir não mescla duas vezes", func(t *testing.T) {
		tip, _ := g.RevParse("refs/heads/" + integ)
		res, err := Juntar(dir, pedido, d)
		require.NoError(t, err)
		assert.True(t, res.JaIntegrada)
		atual, _ := g.RevParse("refs/heads/" + integ)
		assert.Equal(t, tip, atual)
	})
}

func mustRev(t *testing.T, g GitReal, ref string) string {
	t.Helper()
	s, err := g.RevParse(ref)
	require.NoError(t, err)
	return s
}

func TestJuncaoComConflitoPara(t *testing.T) {
	dir, head, g := repoDeIntegracao(t)
	d := depsLocais(t, g)
	integ, _ := BranchDeIntegracao(iniDemo)
	// A integração ganha um commit que conflita com a task (mesmo arquivo, outro conteúdo).
	testutil.Git(t, dir, "checkout", "-q", integ)
	testutil.WriteFile(t, dir, "a.txt", "conflito\n")
	testutil.Git(t, dir, "add", ".")
	testutil.Git(t, dir, "commit", "-q", "-m", "outro a")
	testutil.Git(t, dir, "checkout", "-q", "main")
	antes := mustRev(t, g, "refs/heads/"+integ)
	_, err := Juntar(dir, PedidoJuncao{Iniciativa: iniDemo, Branch: "feat/126-01-a", Metodo: vcs.MetodoMerge, HeadParecer: head}, d)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "conflito")
	assert.Equal(t, antes, mustRev(t, g, "refs/heads/"+integ), "conflito não deixa a integração pela metade")
}

// ---- github, com adaptador falso --------------------------------------------------------------

// vcsFalso grava toda chamada; o que não foi previsto entra em nil e falha o teste (o campo embutido é nil).
type vcsFalso struct {
	vcs.Adaptador
	t        *testing.T
	git      *gitFalso
	detalhes vcs.DetalhesPR
	mesclas  []vcs.Mescla
	criados  []vcs.NovoPR
	abertos  map[string]*vcs.PR
	proximo  int
	// porPR dá os detalhes de cada PR; sem entrada vale `detalhes`.
	porPR map[int]vcs.DetalhesPR
	// falhaProcurar e falhaCriar fazem as próximas N chamadas falharem (falha transitória do gh).
	falhaProcurar, falhaCriar int
}

func (v *vcsFalso) Nome() string { return "github" }
func (v *vcsFalso) DetalhesDoPR(_ string, n int) (vcs.DetalhesPR, error) {
	d := v.detalhes
	if x, ok := v.porPR[n]; ok {
		d = x
	}
	d.Numero = n
	return d, nil
}
func (v *vcsFalso) Mesclar(_ string, m vcs.Mescla) error {
	v.mesclas = append(v.mesclas, m)
	if v.git != nil {
		base := v.detalhes.Base
		if x, ok := v.porPR[m.Numero]; ok {
			base = x.Base
		}
		v.git.entrou("refs/remotes/origin/"+base, m.HeadSHA)
	}
	return nil
}
func (v *vcsFalso) ProcurarPRAberto(_ string, branch string) (*vcs.PR, error) {
	if v.falhaProcurar > 0 {
		v.falhaProcurar--
		return nil, errors.New("gh fora do ar")
	}
	return v.abertos[branch], nil
}
func (v *vcsFalso) CriarPRDraft(_ string, p vcs.NovoPR) (vcs.PR, error) {
	if v.falhaCriar > 0 {
		v.falhaCriar--
		return vcs.PR{}, errors.New("gh fora do ar")
	}
	v.criados = append(v.criados, p)
	v.proximo++
	if v.porPR != nil {
		v.porPR[900+v.proximo] = vcs.DetalhesPR{Base: p.Base, Branch: p.Branch, Estado: vcs.EstadoAberto, Rascunho: true}
	}
	return vcs.PR{Numero: 900 + v.proximo, Base: p.Base}, nil
}

// gitFalso é um GitIntegracao em memória: refs e o conjunto de commits que cada ref contém.
type gitFalso struct {
	refs       map[string]string
	dentro     map[string]map[string]bool
	escritas   []string
	publicados []string
	buscas     int
	aoBuscar   func()
}

func novoGitFalso(principal string) *gitFalso {
	return &gitFalso{refs: map[string]string{"refs/heads/main": principal, "refs/remotes/origin/main": principal}, dentro: map[string]map[string]bool{}}
}

func (g *gitFalso) entrou(ref, sha string) {
	if g.dentro[ref] == nil {
		g.dentro[ref] = map[string]bool{}
	}
	g.dentro[ref][sha] = true
}
func (g *gitFalso) RevParse(ref string) (string, error) {
	if s, ok := g.refs[ref]; ok {
		return s, nil
	}
	return "", errors.New("ref ausente")
}
func (g *gitFalso) RefExiste(ref string) bool { _, ok := g.refs[ref]; return ok }
func (g *gitFalso) Buscar() error {
	g.buscas++
	if g.aoBuscar != nil {
		g.aoBuscar()
	}
	return nil
}
func (g *gitFalso) CriarBranch(nome, sha string) error {
	g.refs["refs/heads/"+nome] = sha
	g.entrou("refs/heads/"+nome, sha)
	g.escritas = append(g.escritas, "criar "+nome)
	return nil
}
func (g *gitFalso) AlinharComOrigem(string) error { return nil }
func (g *gitFalso) Publicar(nome string) error {
	g.publicados = append(g.publicados, nome)
	g.refs["refs/remotes/origin/"+nome] = g.refs["refs/heads/"+nome]
	for sha := range g.dentro["refs/heads/"+nome] {
		g.entrou("refs/remotes/origin/"+nome, sha)
	}
	return nil
}
func (g *gitFalso) MesclarSemFF(destino, origemSHA, _ string) (string, error) {
	g.escritas = append(g.escritas, destino+"<-"+origemSHA)
	g.entrou("refs/heads/"+destino, origemSHA)
	return origemSHA, nil
}
func (g *gitFalso) Ancestral(a, ref string) (bool, error) {
	if g.dentro[ref][a] {
		return true, nil
	}
	return g.refs[ref] == a, nil
}

func TestJuncaoNoGitHubExigeBaseHeadEMerge(t *testing.T) {
	const head = "0123456789abcdef0123456789abcdef01234567"
	const principal = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	integ, _ := BranchDeIntegracao(iniDemo)
	novo := func(base, headPR string) (*vcsFalso, *gitFalso, DepsIntegracao) {
		g := novoGitFalso(principal)
		require.NoError(t, g.CriarBranch(integ, principal))
		require.NoError(t, g.Publicar(integ))
		v := &vcsFalso{t: t, git: g, detalhes: vcs.DetalhesPR{HeadSHA: headPR, Base: base, Branch: "feat/126-01-a", Estado: vcs.EstadoAberto}}
		return v, g, DepsIntegracao{VCS: v, Git: g, Principal: "main"}
	}
	pedido := PedidoJuncao{Iniciativa: iniDemo, PR: 11, Branch: "feat/126-01-a", Metodo: vcs.MetodoMerge, HeadParecer: head}

	t.Run("PR com base na principal ou em outra integração é recusado sem mesclar", func(t *testing.T) {
		for _, base := range []string{"main", "master", "feat/127-outra-integracao", "develop", ""} {
			v, _, d := novo(base, head)
			_, err := Juntar("", pedido, d)
			require.ErrorIs(t, err, ErrJuncaoDestino, "base %q", base)
			assert.Empty(t, v.mesclas)
		}
	})
	t.Run("HEAD do PR diferente do parecer é recusado sem mesclar", func(t *testing.T) {
		v, _, d := novo(integ, "fedcba9876543210fedcba9876543210fedcba98")
		_, err := Juntar("", pedido, d)
		require.ErrorIs(t, err, ErrJuncaoHeadDiferente)
		assert.Empty(t, v.mesclas)
	})
	t.Run("PR fechado ou sem número é recusado", func(t *testing.T) {
		v, _, d := novo(integ, head)
		v.detalhes.Estado = vcs.EstadoFechado
		_, err := Juntar("", pedido, d)
		require.ErrorIs(t, err, ErrJuncaoPedido)
		p := pedido
		p.PR = 0
		_, err = Juntar("", p, d)
		require.ErrorIs(t, err, ErrJuncaoPedido)
		assert.Empty(t, v.mesclas)
	})
	t.Run("squash e rebase nem chegam ao VCS", func(t *testing.T) {
		v, _, d := novo(integ, head)
		for _, m := range []string{vcs.MetodoSquash, "rebase"} {
			p := pedido
			p.Metodo = m
			_, err := Juntar("", p, d)
			require.ErrorIs(t, err, ErrJuncaoMetodo)
		}
		assert.Empty(t, v.mesclas)
	})
	t.Run("a junção correta pede --merge preso ao HEAD e confere o ancestral", func(t *testing.T) {
		v, g, d := novo(integ, head)
		res, err := Juntar("", pedido, d)
		require.NoError(t, err)
		assert.False(t, res.JaIntegrada)
		require.Len(t, v.mesclas, 1)
		assert.Equal(t, vcs.Mescla{Numero: 11, Metodo: vcs.MetodoMerge, HeadSHA: head}, v.mesclas[0])
		assert.Equal(t, 1, g.buscas, "uma busca depois da junção")
		// Retomada: o HEAD já está na integração, o VCS não é chamado de novo.
		res, err = Juntar("", pedido, d)
		require.NoError(t, err)
		assert.True(t, res.JaIntegrada)
		assert.Len(t, v.mesclas, 1)
	})
	t.Run("merge que não deixa o HEAD na integração é erro", func(t *testing.T) {
		v, g, d := novo(integ, head)
		v.git = nil // o fake não registra a entrada: a integração não recebeu o commit
		_ = g
		_, err := Juntar("", pedido, d)
		require.ErrorIs(t, err, ErrNaoAncestral)
	})
}

func TestConferirAprovadosEExigeAncestral(t *testing.T) {
	g := novoGitFalso("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	integ, _ := BranchDeIntegracao(iniDemo)
	require.NoError(t, g.CriarBranch(integ, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"))
	require.NoError(t, g.Publicar(integ))
	d := DepsIntegracao{VCS: &vcsFalso{t: t}, Git: g, Principal: "main"}
	g.entrou("refs/remotes/origin/"+integ, "1111111111111111111111111111111111111111")
	require.NoError(t, ConferirAprovados(d, integ, map[string]string{"feat-126-01": "1111111111111111111111111111111111111111"}))
	err := ConferirAprovados(d, integ, map[string]string{
		"feat-126-01": "1111111111111111111111111111111111111111",
		"feat-126-02": "2222222222222222222222222222222222222222",
	})
	require.ErrorIs(t, err, ErrNaoAncestral)
	assert.Contains(t, err.Error(), "feat-126-02")
}

// PR já mesclado: a junção não mescla de novo; busca o remoto (a ref local pode estar velha) e só confere.
func TestJuncaoDePRJaMescladoBuscaEConferaSemMesclar(t *testing.T) {
	const head = "0123456789abcdef0123456789abcdef01234567"
	integ, _ := BranchDeIntegracao(iniDemo)
	pedido := PedidoJuncao{Iniciativa: iniDemo, PR: 11, Branch: "feat/126-01-a", Metodo: vcs.MetodoMerge, HeadParecer: head}
	novo := func() (*vcsFalso, *gitFalso, DepsIntegracao) {
		g := novoGitFalso("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
		require.NoError(t, g.CriarBranch(integ, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"))
		require.NoError(t, g.Publicar(integ))
		v := &vcsFalso{t: t, git: g, detalhes: vcs.DetalhesPR{HeadSHA: head, Base: integ, Branch: "feat/126-01-a", Estado: vcs.EstadoMesclado}}
		return v, g, DepsIntegracao{VCS: v, Git: g, Principal: "main"}
	}
	t.Run("ref remota velha: busca, vê o HEAD e não mescla", func(t *testing.T) {
		v, g, d := novo()
		g.aoBuscar = func() { g.entrou("refs/remotes/origin/"+integ, head) } // o fetch traz o merge
		res, err := Juntar("", pedido, d)
		require.NoError(t, err)
		assert.True(t, res.JaIntegrada)
		assert.Equal(t, 1, g.buscas)
		assert.Empty(t, v.mesclas, "PR mesclado nunca é mesclado de novo")
	})
	t.Run("mesclado mas o HEAD não está na integração: erro, sem mesclar", func(t *testing.T) {
		v, _, d := novo()
		_, err := Juntar("", pedido, d)
		require.ErrorIs(t, err, ErrNaoAncestral)
		assert.Empty(t, v.mesclas)
	})
}
