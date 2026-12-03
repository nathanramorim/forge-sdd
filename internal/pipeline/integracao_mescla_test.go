package pipeline

import (
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A consulta do pr_guard (forge hook spec-merge) aceita a junção na integração da própria iniciativa só nas
// condições da ADR-0035 D-2 e D-5; qualquer outra base continua recusada (feat-126-08).

const integracaoDemo = "feat/126-demo-integracao"

// principalDaIntegracao publica na principal a Constituição no-fim/local, a spec aprovada da iniciativa e a
// spec da feature 126-02.
func principalDaIntegracao(t *testing.T, revisao, inicio, status string) string {
	t.Helper()
	dir := t.TempDir()
	testutil.ComitaNaPrincipal(t, dir, "sdd/memory/constitution.md", constituicaoNoFim(revisao, inicio), true)
	testutil.ComitaNaPrincipal(t, dir, "sdd/discovery/126-demo/status.md", status, true)
	testutil.ComitaNaPrincipal(t, dir, "sdd/discovery/126-demo/features/feat-126-02-x.md", "# x\n", true)
	testutil.ComitaNaPrincipal(t, dir, "sdd/discovery/127-outra/features/feat-127-01-y.md", "# y\n", true)
	return dir
}

func prDaIntegracao() vcs.DetalhesPR {
	return vcs.DetalhesPR{Numero: 12, HeadSHA: headDoPR, Branch: "feat/126-02-x", Base: integracaoDemo, Estado: "OPEN",
		Arquivos:    []vcs.ArquivoPR{{Caminho: "internal/x.go", Status: "added"}},
		Comentarios: []vcs.ComentarioPR{{Associacao: "OWNER", Corpo: "Conferência\n" + marcaParecer("entrega", "conforme", headDoPR)}}}
}

func autorizaJuncao(dir string, pr vcs.DetalhesPR, metodo string) DecisaoDeMescla {
	gh := &ghDuble{t: nil, pr: pr}
	return autorizaMescla(dir, PedidoDeMescla{PR: pr.Numero, Metodo: metodo, HeadSHA: headDoPR}, gh.run)
}

func TestAutorizaJuncaoNaIntegracaoDaIniciativa(t *testing.T) {
	dir := principalDaIntegracao(t, "no-fim", "local", statusAprovado)
	d := autorizaJuncao(dir, prDaIntegracao(), "merge")
	require.True(t, d.Pode, d.Motivo)
	assert.Equal(t, ViaIntegracao, d.Via)
	assert.Equal(t, ViaDaMescla("integracao-da-iniciativa"), d.Via, "o guard em Python compara este texto")
}

// TestAutorizaJuncaoRecusaOQueNaoForAIntegracaoDaIniciativa: squash, base alheia, parecer de outro HEAD, modo
// só na árvore e todo o resto continuam recusados (TST-03).
func TestAutorizaJuncaoRecusaOQueNaoForAIntegracaoDaIniciativa(t *testing.T) {
	ok := principalDaIntegracao(t, "no-fim", "local", statusAprovado)
	com := func(muda func(*vcs.DetalhesPR)) vcs.DetalhesPR {
		p := prDaIntegracao()
		muda(&p)
		return p
	}
	casos := map[string]struct {
		dir    string
		pr     vcs.DetalhesPR
		metodo string
	}{
		"squash na integração":                  {ok, prDaIntegracao(), "squash"},
		"rebase":                                {ok, prDaIntegracao(), "rebase"},
		"base é a integração de outra":          {ok, com(func(p *vcs.DetalhesPR) { p.Base = "feat/127-outra-integracao" }), "merge"},
		"base é uma branch qualquer":            {ok, com(func(p *vcs.DetalhesPR) { p.Base = "develop" }), "merge"},
		"base é a iniciativa, não a integração": {ok, com(func(p *vcs.DetalhesPR) { p.Base = "feat/126-demo" }), "merge"},
		"branch de outra iniciativa":            {ok, com(func(p *vcs.DetalhesPR) { p.Branch = "feat/127-01-y" }), "merge"},
		"branch sem spec na principal":          {ok, com(func(p *vcs.DetalhesPR) { p.Branch = "feat/126-09-z" }), "merge"},
		"a própria integração":                  {ok, com(func(p *vcs.DetalhesPR) { p.Branch = integracaoDemo }), "merge"},
		"sem parecer no PR":                     {ok, com(func(p *vcs.DetalhesPR) { p.Comentarios = nil }), "merge"},
		"parecer de outro HEAD":                 {ok, com(func(p *vcs.DetalhesPR) { p.Comentarios[0].Corpo = marcaParecer("entrega", "conforme", outroHead) }), "merge"},
		"parecer da spec, não da entrega":       {ok, com(func(p *vcs.DetalhesPR) { p.Comentarios[0].Corpo = marcaParecer("spec", "conforme", headDoPR) }), "merge"},
		"parecer violação":                      {ok, com(func(p *vcs.DetalhesPR) { p.Comentarios[0].Corpo = marcaParecer("entrega", "violacao", headDoPR) }), "merge"},
		"parecer de quem não é do repo":         {ok, com(func(p *vcs.DetalhesPR) { p.Comentarios[0].Associacao = "NONE" }), "merge"},
		"PR de fix": {ok, com(func(p *vcs.DetalhesPR) {
			p.Arquivos = arquivosAdicionados("sdd/discovery/126-demo/fixes/fix-126-01-x.md")
		}), "merge"},
		"PR mexe na spec":            {ok, com(func(p *vcs.DetalhesPR) { p.Arquivos = arquivosAdicionados("sdd/discovery/126-demo/plan.md") }), "merge"},
		"PR fechado":                 {ok, com(func(p *vcs.DetalhesPR) { p.Estado = "CLOSED" }), "merge"},
		"principal com-humano":       {principalDaIntegracao(t, "com-humano", "local", statusAprovado), prDaIntegracao(), "merge"},
		"principal no-fim sem local": {principalDaIntegracao(t, "no-fim", "desligado", statusAprovado), prDaIntegracao(), "merge"},
		"principal sem-humano":       {principalDaIntegracao(t, "sem-humano", "local", statusAprovado), prDaIntegracao(), "merge"},
		"iniciativa sem aprovação":   {principalDaIntegracao(t, "no-fim", "local", statusPendente), prDaIntegracao(), "merge"},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			d := autorizaJuncao(c.dir, c.pr, c.metodo)
			assert.False(t, d.Pode, "deveria recusar")
			assert.NotEmpty(t, d.Motivo)
		})
	}

	t.Run("PR que toca o guard, a Constituição, as rules ou a config do agente fica com o dono", func(t *testing.T) {
		for _, caminho := range []string{
			"scripts/pr_guard.py", "internal/scaffold/templates/scripts/pr_guard.py.tmpl", "sdd/memory/constitution.md",
			".agents/rules/sdd-seguranca.md", ".claude/settings.json", ".claude/settings.local.json", "./scripts/pr_guard.py",
			"sdd/../scripts/pr_guard.py", "SDD/Memory/Constitution.md",
		} {
			pr := prDaIntegracao()
			pr.Arquivos = append(pr.Arquivos, vcs.ArquivoPR{Caminho: caminho, Status: "modified"})
			d := autorizaJuncao(ok, pr, "merge")
			assert.False(t, d.Pode, caminho)
		}
	})
	t.Run("modo no-fim só na árvore de trabalho não vale", func(t *testing.T) {
		dir := principalDaIntegracao(t, "com-humano", "desligado", statusAprovado)
		testutil.WriteFile(t, dir, "sdd/memory/constitution.md", constituicaoNoFim("no-fim", "local"))
		assert.False(t, autorizaJuncao(dir, prDaIntegracao(), "merge").Pode)
	})
	t.Run("parecer gravado só na árvore de trabalho não vale", func(t *testing.T) {
		dir := principalDaIntegracao(t, "no-fim", "local", statusAprovado)
		parecerGravado(t, dir, "126-demo", "p", "conforme", headDoPR, "entrega")
		pr := prDaIntegracao()
		pr.Comentarios = nil
		assert.False(t, autorizaJuncao(dir, pr, "merge").Pode)
	})
}

func TestLiberarMergeRecusaPRComBaseNaIntegracao(t *testing.T) {
	dir := principalDaIntegracao(t, "no-fim", "local", statusAprovado)
	isolaSegredo(t)
	gh := &ghDuble{t: t, pr: prDaIntegracao()}
	_, err := LiberarMerge(dir, 12, true, digita("liberar PR 12 HEAD 0123456"), gh.run, momento)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "integração")
	assert.False(t, existeLiberacao(dir))
}
