package pipeline

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	headDoPR    = "0123456789abcdef0123456789abcdef01234567"
	outroHead   = "fedcba9876543210fedcba9876543210fedcba98"
	avisoAceito = "Riscos do modo sem-humano aceitos pelo dono em 2026-12-02\n"
)

// ghDuble é o `gh` falso: responde `pr view` e `api` do PR e grava toda mescla pedida.
type ghDuble struct {
	t        *testing.T
	pr       vcs.DetalhesPR
	chamadas []string
}

func (g *ghDuble) run(_ string, name string, args ...string) (string, error) {
	linha := name + " " + strings.Join(args, " ")
	g.chamadas = append(g.chamadas, linha)
	switch {
	case strings.HasPrefix(linha, "gh pr view "):
		var rollup []map[string]string
		for _, c := range g.pr.Checks {
			rollup = append(rollup, map[string]string{"name": c.Nome, "status": "COMPLETED", "conclusion": c.Resultado})
		}
		var comentarios []map[string]string
		for _, c := range g.pr.Comentarios {
			comentarios = append(comentarios, map[string]string{"authorAssociation": c.Associacao, "body": c.Corpo})
		}
		b, _ := json.Marshal(map[string]any{
			"comments":   comentarios,
			"headRefOid": g.pr.HeadSHA, "headRefName": g.pr.Branch, "baseRefName": g.pr.Base,
			"state": g.pr.Estado, "isDraft": g.pr.Rascunho, "statusCheckRollup": rollup,
		})
		return string(b), nil
	case strings.HasPrefix(linha, "gh api "):
		var l []string
		for _, a := range g.pr.Arquivos {
			l = append(l, a.Status+"\t"+a.Caminho)
		}
		return strings.Join(l, "\n"), nil
	case strings.HasPrefix(linha, "gh pr merge "):
		return "", nil
	}
	return "", fmt.Errorf("chamada inesperada: %s", linha)
}

func (g *ghDuble) mesclas() []string {
	var m []string
	for _, c := range g.chamadas {
		if strings.HasPrefix(c, "gh pr merge ") {
			m = append(m, c)
		}
	}
	return m
}

func ck(nome, resultado string) vcs.CheckPR { return vcs.CheckPR{Nome: nome, Resultado: resultado} }

func constituicaoDeModo(modo, extra string) string {
	return "## Ferramentas e Integrações\n| Campo | Valor |\n|---|---|\n" +
		"| VCS / Work Item System | github |\n| Modo do atestado | local |\n" +
		"| Modo de revisão humana | " + modo + " |\n| WIP humano | 3 |\n" +
		"| Módulos permitidos | nenhum |\n| Início automático do Builder | desligado |\n\n" + extra
}

// projetoDaMescla cria o projeto com a principal publicada (origin/main) e a Constituição dela.
func projetoDaMescla(t *testing.T, modo, extra string) string {
	t.Helper()
	dir := t.TempDir()
	testutil.ComitaNaPrincipal(t, dir, "sdd/memory/constitution.md", constituicaoDeModo(modo, extra), true)
	return dir
}

func naPrincipal(t *testing.T, dir, rel string) {
	t.Helper()
	testutil.ComitaNaPrincipal(t, dir, rel, "conteúdo\n", true)
}

// parecerGravado grava na árvore de trabalho o parecer que o Reviewer deixaria em verdicts/.
func parecerGravado(t *testing.T, dir, ini, nome, veredito, head, ponto string) {
	t.Helper()
	conteudo := fmt.Sprintf(`{"veredito":%q,"achados":[],"resumo":"ok","head_sha":%q,"ponto":%q}`, veredito, head, ponto)
	testutil.WriteFile(t, dir, filepath.Join("sdd", "discovery", ini, "verdicts", nome+".json"), conteudo)
}

func arquivosAdicionados(caminhos ...string) []vcs.ArquivoPR {
	var out []vcs.ArquivoPR
	for _, c := range caminhos {
		out = append(out, vcs.ArquivoPR{Caminho: c, Status: "added"})
	}
	return out
}

func marcaParecer(ponto, veredito, head string) string {
	return "forge-parecer: ponto=" + ponto + " veredito=" + veredito + " head=" + head
}

func prDeSpec(arquivos ...vcs.ArquivoPR) vcs.DetalhesPR {
	return vcs.DetalhesPR{Numero: 5, HeadSHA: headDoPR, Branch: "feat/200-nova", Base: "main", Estado: "OPEN", Arquivos: arquivos,
		Comentarios: []vcs.ComentarioPR{{Associacao: "OWNER", Corpo: "Conferência 1\n" + marcaParecer("spec", "conforme", headDoPR)}}}
}

// podeMesclarSpec lê o PR como o hook lê e aplica só a exceção da spec.
func podeMesclarSpec(dir string, pr int, run vcs.Runner) (bool, string) {
	c, motivo := carregaMescla(dir, pr, run)
	if motivo != "" {
		return false, motivo
	}
	return c.specSemHumano()
}

func autorizaSpec(dir string, gh *ghDuble) DecisaoDeMescla {
	return autorizaMescla(dir, PedidoDeMescla{PR: gh.pr.Numero, Metodo: "merge", HeadSHA: gh.pr.HeadSHA}, gh.run)
}

var specInicial = arquivosAdicionados(
	"sdd/discovery/200-nova/discovery.md",
	"sdd/discovery/200-nova/criteria.md",
	"sdd/discovery/200-nova/plan.md",
	"sdd/discovery/200-nova/features/feat-200-01-a.md",
	"sdd/spec/adr/ADR-0099-nova.md",
	"sdd/.metrics/session-1.json",
)

// semHumanoPronto devolve o projeto onde a exceção vale: modo e aviso na principal e parecer do HEAD.
func semHumanoPronto(t *testing.T) string {
	t.Helper()
	dir := projetoDaMescla(t, "sem-humano", avisoAceito)
	return dir
}

func TestExcecaoSemHumanoMesclaASpec(t *testing.T) {
	dir := semHumanoPronto(t)
	gh := &ghDuble{t: t, pr: prDeSpec(specInicial...)}

	ok, motivo := podeMesclarSpec(dir, 5, gh.run)
	require.True(t, ok, motivo)
	assert.Empty(t, gh.mesclas(), "só consultar não mescla")

	assert.Empty(t, gh.mesclas(), "o Go não mescla: quem mescla é o gh do agente, depois da consulta")

	d := autorizaMescla(dir, PedidoDeMescla{PR: 5, Metodo: "merge", HeadSHA: headDoPR}, gh.run)
	assert.True(t, d.Pode, d.Motivo)
	assert.Equal(t, ViaSpecSemHumano, d.Via)
}

func TestExcecaoSemHumanoDesligadaPorPadraoEExigeAviso(t *testing.T) {
	casos := map[string]func(t *testing.T) string{
		"modo com-humano (padrão)": func(t *testing.T) string {
			dir := projetoDaMescla(t, "com-humano", avisoAceito)
			return dir
		},
		"sem-humano sem o aviso aceito": func(t *testing.T) string {
			dir := projetoDaMescla(t, "sem-humano", "")
			return dir
		},
		"aviso só na árvore de trabalho, não na principal": func(t *testing.T) string {
			dir := projetoDaMescla(t, "sem-humano", "")
			testutil.WriteFile(t, dir, "sdd/memory/constitution.md", constituicaoDeModo("sem-humano", avisoAceito))
			return dir
		},
		"sem-humano só na árvore de trabalho, principal com-humano": func(t *testing.T) string {
			dir := projetoDaMescla(t, "com-humano", avisoAceito)
			testutil.WriteFile(t, dir, "sdd/memory/constitution.md", constituicaoDeModo("sem-humano", avisoAceito))
			return dir
		},
		"sem a Constituição na principal": func(t *testing.T) string {
			dir := t.TempDir()
			testutil.ComitaNaPrincipal(t, dir, "README.md", "x", true)
			return dir
		},
	}
	for nome, monta := range casos {
		t.Run(nome, func(t *testing.T) {
			dir := monta(t)
			gh := &ghDuble{t: t, pr: prDeSpec(specInicial...)}
			ok, motivo := podeMesclarSpec(dir, 5, gh.run)
			assert.False(t, ok)
			assert.NotEmpty(t, motivo)
			assert.False(t, autorizaSpec(dir, gh).Pode)
			assert.Empty(t, gh.mesclas())
		})
	}
}

func TestExcecaoSemHumanoRecusaAmpliacaoEADRExistente(t *testing.T) {
	t.Run("a iniciativa já tem discovery, criteria ou plan na principal", func(t *testing.T) {
		for _, existente := range arquivosDaSpecInicial {
			dir := semHumanoPronto(t)
			naPrincipal(t, dir, "sdd/discovery/200-nova/"+existente)
			gh := &ghDuble{t: t, pr: prDeSpec(arquivosAdicionados("sdd/discovery/200-nova/features/feat-200-02-b.md")...)}
			ok, motivo := podeMesclarSpec(dir, 5, gh.run)
			assert.False(t, ok, existente)
			assert.Contains(t, motivo, existente)
			assert.False(t, autorizaSpec(dir, gh).Pode)
			assert.Empty(t, gh.mesclas())
		}
	})

	t.Run("arquivo modificado, removido ou renomeado não é novo", func(t *testing.T) {
		for _, status := range []string{"modified", "removed", "renamed", "changed", "copied", ""} {
			dir := semHumanoPronto(t)
			arqs := append([]vcs.ArquivoPR{}, specInicial...)
			arqs = append(arqs, vcs.ArquivoPR{Caminho: "sdd/spec/adr/ADR-0001-existente.md", Status: status})
			gh := &ghDuble{t: t, pr: prDeSpec(arqs...)}
			ok, _ := podeMesclarSpec(dir, 5, gh.run)
			assert.False(t, ok, "status %q", status)
			assert.Empty(t, gh.mesclas())
		}
	})

	t.Run("fixes da iniciativa ficam com o dono", func(t *testing.T) {
		dir := semHumanoPronto(t)
		arqs := append(append([]vcs.ArquivoPR{}, specInicial...), arquivosAdicionados("sdd/discovery/200-nova/fixes/fix-200-01-x.md")...)
		gh := &ghDuble{t: t, pr: prDeSpec(arqs...)}
		ok, motivo := podeMesclarSpec(dir, 5, gh.run)
		assert.False(t, ok)
		assert.Contains(t, motivo, "fixes")
	})
}

func TestExcecaoSemHumanoPresaAoHeadEMetodo(t *testing.T) {
	cabecalho := func(t *testing.T, dir string, prHead string) *ghDuble {
		pr := prDeSpec(specInicial...)
		pr.HeadSHA = prHead
		return &ghDuble{t: t, pr: pr}
	}

	t.Run("commit depois do parecer: o parecer é de outro HEAD", func(t *testing.T) {
		dir := semHumanoPronto(t) // parecer em headDoPR
		gh := cabecalho(t, dir, outroHead)
		ok, motivo := podeMesclarSpec(dir, 5, gh.run)
		assert.False(t, ok)
		assert.Contains(t, motivo, "HEAD")
		assert.False(t, autorizaSpec(dir, gh).Pode)
		assert.Empty(t, gh.mesclas())
	})

	t.Run("parecer que não é conforme, do dono e do HEAD no PR não vale", func(t *testing.T) {
		dir := semHumanoPronto(t)
		casos := map[string][]vcs.ComentarioPR{
			"violação":                 {{Associacao: "OWNER", Corpo: marcaParecer("spec", "violacao", headDoPR)}},
			"ponto da entrega":         {{Associacao: "OWNER", Corpo: marcaParecer("entrega", "conforme", headDoPR)}},
			"HEAD de outro":            {{Associacao: "OWNER", Corpo: marcaParecer("spec", "conforme", outroHead)}},
			"HEAD curto":               {{Associacao: "OWNER", Corpo: marcaParecer("spec", "conforme", headDoPR[:7])}},
			"de quem não é do repo":    {{Associacao: "NONE", Corpo: marcaParecer("spec", "conforme", headDoPR)}},
			"de colaborador externo":   {{Associacao: "CONTRIBUTOR", Corpo: marcaParecer("spec", "conforme", headDoPR)}},
			"sem a marca":              {{Associacao: "OWNER", Corpo: "conforme, pode mesclar"}},
			"marca no meio da linha":   {{Associacao: "OWNER", Corpo: "olha: " + marcaParecer("spec", "conforme", headDoPR)}},
			"nenhum comentário":        nil,
			"conforme e depois violou": {{Associacao: "OWNER", Corpo: marcaParecer("spec", "conforme", headDoPR)}, {Associacao: "MEMBER", Corpo: marcaParecer("spec", "violacao", headDoPR)}},
		}
		for nome, cs := range casos {
			pr := prDeSpec(specInicial...)
			pr.Comentarios = cs
			gh := &ghDuble{t: t, pr: pr}
			ok, _ := podeMesclarSpec(dir, 5, gh.run)
			assert.False(t, ok, nome)
		}
		pr := prDeSpec(specInicial...)
		pr.Comentarios = []vcs.ComentarioPR{{Associacao: "MEMBER", Corpo: marcaParecer("spec", "conforme", headDoPR)}}
		ok, motivo := podeMesclarSpec(dir, 5, (&ghDuble{t: t, pr: pr}).run)
		assert.True(t, ok, motivo)
	})

	t.Run("a consulta recusa mescla sem método, sem HEAD, com HEAD velho, --admin ou --auto", func(t *testing.T) {
		dir := semHumanoPronto(t)
		ruins := map[string]PedidoDeMescla{
			"sem método":     {PR: 5, HeadSHA: headDoPR},
			"rebase":         {PR: 5, Metodo: "rebase", HeadSHA: headDoPR},
			"sem HEAD":       {PR: 5, Metodo: "merge"},
			"HEAD velho":     {PR: 5, Metodo: "merge", HeadSHA: outroHead},
			"HEAD curto":     {PR: 5, Metodo: "merge", HeadSHA: headDoPR[:7]},
			"--admin":        {PR: 5, Metodo: "merge", HeadSHA: headDoPR, Admin: true},
			"--auto":         {PR: 5, Metodo: "merge", HeadSHA: headDoPR, Auto: true},
			"squash na spec": {PR: 5, Metodo: "squash", HeadSHA: headDoPR},
		}
		for nome, ped := range ruins {
			gh := cabecalho(t, dir, headDoPR)
			d := autorizaMescla(dir, ped, gh.run)
			assert.False(t, d.Pode, nome)
			assert.NotEmpty(t, d.Motivo, nome)
			assert.Empty(t, gh.mesclas(), nome)
		}
		assert.True(t, autorizaMescla(dir, PedidoDeMescla{PR: 5, Metodo: "merge", HeadSHA: strings.ToUpper(headDoPR)}, cabecalho(t, dir, headDoPR).run).Pode,
			"o pedido certo passa (a caixa do SHA não importa)")
	})

	t.Run("o HEAD vem do GitHub, nunca do argumento", func(t *testing.T) {
		dir := semHumanoPronto(t)
		gh := cabecalho(t, dir, headDoPR)
		assert.True(t, autorizaSpec(dir, gh).Pode)
	})
}

func TestExcecaoSemHumanoNaoAlcancaAlemDaSpec(t *testing.T) {
	casos := map[string][]vcs.ArquivoPR{
		"código":                    arquivosAdicionados("sdd/discovery/200-nova/discovery.md", "internal/pipeline/x.go"),
		"release":                   arquivosAdicionados("sdd/discovery/200-nova/discovery.md", "sdd/releases/history.md"),
		"constituição":              arquivosAdicionados("sdd/discovery/200-nova/discovery.md", "sdd/memory/constitution.md"),
		"script do guard":           arquivosAdicionados("sdd/discovery/200-nova/discovery.md", "scripts/pr_guard.py"),
		"ADR em subpasta":           arquivosAdicionados("sdd/discovery/200-nova/discovery.md", "sdd/spec/adr/sub/ADR-1.md"),
		"ADR que não é markdown":    arquivosAdicionados("sdd/discovery/200-nova/discovery.md", "sdd/spec/adr/ADR-1.sh"),
		"métrica fora do padrão":    arquivosAdicionados("sdd/discovery/200-nova/discovery.md", "sdd/.metrics/outra.json"),
		"duas iniciativas":          arquivosAdicionados("sdd/discovery/200-nova/discovery.md", "sdd/discovery/201-outra/discovery.md"),
		"travessia de pasta":        arquivosAdicionados("sdd/discovery/200-nova/../../../x.md"),
		"id de iniciativa ruim":     arquivosAdicionados("sdd/discovery/Nova/discovery.md"),
		"sem iniciativa":            arquivosAdicionados("sdd/spec/adr/ADR-0099-nova.md"),
		"diff vazio":                nil,
		"só PR final de iniciativa": arquivosAdicionados("sdd/discovery/200-nova/discovery.md", "docs/index.md"),
	}
	for nome, arqs := range casos {
		t.Run(nome, func(t *testing.T) {
			dir := semHumanoPronto(t)
			gh := &ghDuble{t: t, pr: prDeSpec(arqs...)}
			ok, _ := podeMesclarSpec(dir, 5, gh.run)
			assert.False(t, ok)
			assert.Empty(t, gh.mesclas())
		})
	}

	t.Run("PR fechado, com base fora da principal ou ilegível não passa", func(t *testing.T) {
		for nome, ajusta := range map[string]func(*vcs.DetalhesPR){
			"fechado":       func(p *vcs.DetalhesPR) { p.Estado = "MERGED" },
			"base de outra": func(p *vcs.DetalhesPR) { p.Base = "feat/200-nova" },
			"HEAD ilegível": func(p *vcs.DetalhesPR) { p.HeadSHA = "xyz" },
		} {
			dir := semHumanoPronto(t)
			pr := prDeSpec(specInicial...)
			ajusta(&pr)
			gh := &ghDuble{t: t, pr: pr}
			ok, _ := podeMesclarSpec(dir, 5, gh.run)
			assert.False(t, ok, nome)
		}
	})

	t.Run("VCS nenhum não tem PR para mesclar", func(t *testing.T) {
		dir := t.TempDir()
		testutil.ComitaNaPrincipal(t, dir, "sdd/memory/constitution.md",
			strings.Replace(constituicaoDeModo("sem-humano", avisoAceito), "| VCS / Work Item System | github |", "| VCS / Work Item System | nenhum |", 1), true)
		gh := &ghDuble{t: t, pr: prDeSpec(specInicial...)}
		ok, _ := podeMesclarSpec(dir, 5, gh.run)
		assert.False(t, ok)
		assert.Empty(t, gh.chamadas)
	})
}

// A liberação do dono vale para um PR de feature, um HEAD e uma mescla (feat-126-06, TST-03).
func TestLiberacaoPorPRPresaAoHeadEUmaMescla(t *testing.T) {
	isolaSegredo(t)
	const branchFeature = "feat/126-06-nenhum-agente-mescla"
	verdes := []vcs.CheckPR{ck("a", "SUCCESS"), ck("b", "SUCCESS"), ck("c", "SUCCESS")}
	prFeature := func() vcs.DetalhesPR {
		return vcs.DetalhesPR{Numero: 5, HeadSHA: headDoPR, Branch: branchFeature, Base: "main", Estado: "OPEN",
			Checks: verdes, Arquivos: arquivosAdicionados("internal/pipeline/x.go", "sdd/releases/history.md")}
	}
	// pronto: principal com a spec da feature, parecer da entrega do HEAD e a liberação gravada.
	pronto := func(t *testing.T) string {
		dir := projetoDaMescla(t, "com-humano", "")
		naPrincipal(t, dir, "sdd/discovery/126-sessoes/features/feat-126-06-nenhum-agente.md")
		parecerGravado(t, dir, "126-sessoes", "entrega", "conforme", headDoPR, "entrega")
		require.NoError(t, GravaLiberacao(dir, 5, headDoPR, time.Now()))
		return dir
	}
	pedido := PedidoDeMescla{PR: 5, Metodo: "squash", HeadSHA: headDoPR}
	existe := func(dir string) bool {
		_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(ArquivoLiberacao)))
		return err == nil
	}

	t.Run("libera uma mescla e some", func(t *testing.T) {
		dir := pronto(t)
		gh := &ghDuble{t: t, pr: prFeature()}
		d := autorizaMescla(dir, pedido, gh.run)
		require.True(t, d.Pode, d.Motivo)
		assert.Equal(t, ViaLiberacao, d.Via)
		assert.False(t, existe(dir), "a liberação vale uma mescla")

		d = autorizaMescla(dir, pedido, gh.run)
		assert.False(t, d.Pode, "a segunda mescla não passa")
	})

	t.Run("outro PR não passa e a liberação fica", func(t *testing.T) {
		dir := pronto(t)
		pr := prFeature()
		pr.Numero = 6
		d := autorizaMescla(dir, PedidoDeMescla{PR: 6, Metodo: "squash", HeadSHA: headDoPR}, (&ghDuble{t: t, pr: pr}).run)
		assert.False(t, d.Pode)
		assert.True(t, existe(dir))
	})

	t.Run("outro HEAD não passa e a liberação cai", func(t *testing.T) {
		dir := pronto(t)
		pr := prFeature()
		pr.HeadSHA = outroHead
		parecerGravado(t, dir, "126-sessoes", "entrega", "conforme", outroHead, "entrega")
		d := autorizaMescla(dir, PedidoDeMescla{PR: 5, Metodo: "squash", HeadSHA: outroHead}, (&ghDuble{t: t, pr: pr}).run)
		assert.False(t, d.Pode)
		assert.False(t, existe(dir), "o HEAD mudou: a liberação perdeu o sentido")
	})

	t.Run("sem liberação, ou com método que não é squash, não passa", func(t *testing.T) {
		dir := pronto(t)
		require.NoError(t, apagaLiberacao(dir))
		assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode)

		dir = pronto(t)
		assert.False(t, autorizaMescla(dir, PedidoDeMescla{PR: 5, Metodo: "merge", HeadSHA: headDoPR}, (&ghDuble{t: t, pr: prFeature()}).run).Pode,
			"--merge de feature não é a exceção da spec")
		assert.True(t, existe(dir))
	})

	t.Run("método diferente de squash não gasta a liberação", func(t *testing.T) {
		for _, metodo := range []string{"", "rebase", "Squash", "squash --admin"} {
			dir := pronto(t)
			d := autorizaMescla(dir, PedidoDeMescla{PR: 5, Metodo: metodo, HeadSHA: headDoPR}, (&ghDuble{t: t, pr: prFeature()}).run)
			assert.False(t, d.Pode, metodo)
			assert.True(t, existe(dir), metodo)
		}
	})

	t.Run("PR que não é de feature fica com o dono", func(t *testing.T) {
		for nome, ajusta := range map[string]func(*vcs.DetalhesPR){
			"branch da iniciativa (spec ou PR final)": func(p *vcs.DetalhesPR) { p.Branch = "feat/126-sessoes" },
			"PR final de integração":                  func(p *vcs.DetalhesPR) { p.Branch = "feat/126-06-nenhum-integracao" },
			"fix":                                     func(p *vcs.DetalhesPR) { p.Branch = "fix/126-01-x" },
			"release":                                 func(p *vcs.DetalhesPR) { p.Branch = "release/5.3.7" },
			"hotfix":                                  func(p *vcs.DetalhesPR) { p.Branch = "hotfix/5.3.7" },
			"feature sem spec na principal":           func(p *vcs.DetalhesPR) { p.Branch = "feat/126-99-fantasma" },
			"feature de outra iniciativa":             func(p *vcs.DetalhesPR) { p.Branch = "feat/777-06-x" },
			"traz arquivo de spec":                    func(p *vcs.DetalhesPR) { p.Arquivos = arquivosAdicionados("sdd/discovery/126-sessoes/plan.md") },
			"traz arquivo de fix": func(p *vcs.DetalhesPR) {
				p.Arquivos = arquivosAdicionados("sdd/discovery/126-sessoes/fixes/fix-126-01-x.md")
			},
			"base fora da principal": func(p *vcs.DetalhesPR) { p.Base = "feat/126-sessoes" },
		} {
			dir := pronto(t)
			pr := prFeature()
			ajusta(&pr)
			d := autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: pr}).run)
			assert.False(t, d.Pode, nome)
			assert.True(t, existe(dir), nome+": a liberação não é gasta numa recusa")
		}
	})

	t.Run("exige 3 checks verdes", func(t *testing.T) {
		dir := projetoDaMescla(t, "com-humano", "")
		naPrincipal(t, dir, "sdd/discovery/126-sessoes/features/feat-126-06-nenhum-agente.md")
		require.NoError(t, GravaLiberacao(dir, 5, headDoPR, time.Now()))

		for nome, checks := range map[string][]vcs.CheckPR{
			"nenhum check":     nil,
			"dois verdes":      verdes[:2],
			"um vermelho":      {ck("a", "SUCCESS"), ck("b", "SUCCESS"), ck("c", "FAILURE")},
			"um pendente":      {ck("a", "SUCCESS"), ck("b", "SUCCESS"), ck("c", "IN_PROGRESS")},
			"um pulado":        {ck("a", "SUCCESS"), ck("b", "SUCCESS"), ck("c", "SKIPPED")},
			"um sem resultado": {ck("a", "SUCCESS"), ck("b", "SUCCESS"), ck("c", "")},
		} {
			pr := prFeature()
			pr.Checks = checks
			assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: pr}).run).Pode, nome)
			assert.True(t, existeLiberacao(dir), nome)
		}
		d := autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run)
		assert.True(t, d.Pode, d.Motivo)
	})

	t.Run("liberação ilegível não vale", func(t *testing.T) {
		caminho := func(dir string) string { return filepath.Join(dir, filepath.FromSlash(ArquivoLiberacao)) }
		for nome, conteudo := range map[string]string{
			"lixo":          "talvez",
			"campo extra":   `{"pr":5,"head_sha":"` + headDoPR + `","em":"x","admin":true}`,
			"PR zero":       `{"pr":0,"head_sha":"` + headDoPR + `","em":"x"}`,
			"HEAD ruim":     `{"pr":5,"head_sha":"xyz","em":"x"}`,
			"dois objetos":  `{"pr":5,"head_sha":"` + headDoPR + `","em":"x"}{}`,
			"vazio":         ``,
			"PR como texto": `{"pr":"5","head_sha":"` + headDoPR + `","em":"x"}`,
		} {
			dir := pronto(t)
			require.NoError(t, os.WriteFile(caminho(dir), []byte(conteudo), 0o600))
			assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode, nome)
		}
		dir := pronto(t)
		require.NoError(t, os.Remove(caminho(dir)))
		require.NoError(t, os.Symlink(filepath.Join(t.TempDir(), "alvo.json"), caminho(dir)))
		assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode, "link simbólico")
	})

	t.Run("liberação forjada não vale: o agente não tem o segredo", func(t *testing.T) {
		isolaSegredo(t)
		caminho := func(dir string) string { return filepath.Join(dir, filepath.FromSlash(ArquivoLiberacao)) }
		escreve := func(dir string, l LiberacaoDeMerge) {
			b, err := json.Marshal(l)
			require.NoError(t, err)
			require.NoError(t, os.MkdirAll(filepath.Dir(caminho(dir)), 0o700))
			require.NoError(t, os.WriteFile(caminho(dir), b, 0o600))
		}
		agora := time.Now().UTC().Format(time.RFC3339)
		forjas := map[string]LiberacaoDeMerge{
			"sem prova":              {PR: 5, HeadSHA: headDoPR, Em: agora},
			"prova inventada":        {PR: 5, HeadSHA: headDoPR, Em: agora, MAC: strings.Repeat("ab", 32)},
			"prova que não é hex":    {PR: 5, HeadSHA: headDoPR, Em: agora, MAC: "zzzz"},
			"prova de outro segredo": {PR: 5, HeadSHA: headDoPR, Em: agora, MAC: macDaLiberacao([]byte("outro-segredo-qualquer-0123456789"), 5, headDoPR, agora)},
		}
		for nome, l := range forjas {
			dir := pronto(t)
			escreve(dir, l)
			assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode, nome)
		}
		// Prova verdadeira de um PR e HEAD, reaproveitada com outro PR, outro HEAD ou outra hora.
		dir := pronto(t)
		boa, err := leLiberacao(dir)
		require.NoError(t, err)
		for nome, adulterada := range map[string]LiberacaoDeMerge{
			"outro PR":   {PR: 6, HeadSHA: boa.HeadSHA, Em: boa.Em, MAC: boa.MAC},
			"outro HEAD": {PR: boa.PR, HeadSHA: outroHead, Em: boa.Em, MAC: boa.MAC},
			"outra hora": {PR: boa.PR, HeadSHA: boa.HeadSHA, Em: "2030-01-01T00:00:00Z", MAC: boa.MAC},
		} {
			escreve(dir, adulterada)
			pr := prFeature()
			pr.Numero, pr.HeadSHA = adulterada.PR, adulterada.HeadSHA
			ped := PedidoDeMescla{PR: adulterada.PR, Metodo: "squash", HeadSHA: adulterada.HeadSHA}
			assert.False(t, autorizaMescla(dir, ped, (&ghDuble{t: t, pr: pr}).run).Pode, nome)
		}
		// Sem o segredo, ou com o segredo aberto demais ou trocado, nem a liberação boa vale.
		escreve(dir, boa)
		pasta, _ := pastaDoSegredo()
		seg := filepath.Join(pasta, "segredo")
		require.NoError(t, os.Chmod(seg, 0o644))
		if runtime.GOOS != "windows" {
			assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode, "segredo aberto demais")
		}
		require.NoError(t, os.Chmod(seg, 0o600))
		require.NoError(t, os.WriteFile(seg, []byte("curto\n"), 0o600))
		assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode, "segredo corrompido")
		require.NoError(t, os.Remove(seg))
		assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode, "sem segredo")
	})

	t.Run("o dono só libera com parecer do HEAD e checks verdes", func(t *testing.T) {
		dir := projetoDaMescla(t, "com-humano", "")
		naPrincipal(t, dir, "sdd/discovery/126-sessoes/features/feat-126-06-nenhum-agente.md")
		gh := &ghDuble{t: t, pr: prFeature()}
		for nome, grava := range map[string]func(){
			"sem parecer":           func() {},
			"parecer de outro HEAD": func() { parecerGravado(t, dir, "126-sessoes", "entrega", "conforme", outroHead, "entrega") },
			"parecer de violação":   func() { parecerGravado(t, dir, "126-sessoes", "entrega", "violacao", headDoPR, "entrega") },
			"parecer da spec":       func() { parecerGravado(t, dir, "126-sessoes", "entrega", "conforme", headDoPR, "spec") },
		} {
			grava()
			_, err := LiberarMerge(dir, 5, true, digita(fraseCerta), gh.run, time.Now())
			require.Error(t, err, nome)
			assert.False(t, existeLiberacao(dir), nome)
		}
		parecerGravado(t, dir, "126-sessoes", "entrega", "conforme", headDoPR, "entrega")
		gh.pr.Checks = verdes[:2]
		_, err := LiberarMerge(dir, 5, true, digita(fraseCerta), gh.run, time.Now())
		require.Error(t, err, "checks")
		assert.False(t, existeLiberacao(dir))
	})

	t.Run("a frase de confirmação é exigida e o dono vê o parecer", func(t *testing.T) {
		dir := projetoDaMescla(t, "com-humano", "")
		naPrincipal(t, dir, "sdd/discovery/126-sessoes/features/feat-126-06-nenhum-agente.md")
		parecerGravado(t, dir, "126-sessoes", "entrega", "conforme", headDoPR, "entrega")
		gh := &ghDuble{t: t, pr: prFeature()}
		for nome, resposta := range map[string]func(string) (string, error){
			"vazia":           digita(""),
			"outro PR":        digita("liberar PR 6 HEAD 0123456"),
			"outro HEAD":      digita("liberar PR 5 HEAD fedcba9"),
			"sem a frase":     digita("sim"),
			"erro de leitura": func(string) (string, error) { return "", errors.New("sem tty") },
		} {
			_, err := LiberarMerge(dir, 5, true, resposta, gh.run, time.Now())
			require.Error(t, err, nome)
			assert.False(t, existeLiberacao(dir), nome)
		}
		_, err := LiberarMerge(dir, 5, true, nil, gh.run, time.Now())
		require.ErrorIs(t, err, ErrLiberacaoSemTerminal, "sem função de confirmação")
		var mostrado string
		_, err = LiberarMerge(dir, 5, true, func(texto string) (string, error) { mostrado = texto; return fraseCerta, nil }, gh.run, time.Now())
		require.NoError(t, err)
		assert.Contains(t, mostrado, headDoPR)
		assert.Contains(t, mostrado, branchFeature)
		assert.Contains(t, mostrado, "parecer da entrega")
		assert.Contains(t, mostrado, fraseCerta)
	})

	t.Run("liberação vencida ou do futuro não vale", func(t *testing.T) {
		dir := pronto(t)
		velho := agoraDaLiberacao
		t.Cleanup(func() { agoraDaLiberacao = velho })
		agoraDaLiberacao = func() time.Time { return time.Now().Add(25 * time.Hour) }
		assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode, "25 h depois")
		assert.False(t, existe(dir), "a vencida é apagada")

		dir = pronto(t)
		agoraDaLiberacao = func() time.Time { return time.Now().Add(-1 * time.Hour) }
		assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode, "hora no futuro")

		dir = pronto(t)
		agoraDaLiberacao = func() time.Time { return time.Now().Add(23 * time.Hour) }
		assert.True(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode, "dentro das 24 h")
	})

	t.Run("segredo que é link simbólico não vale", func(t *testing.T) {
		pasta := isolaSegredo(t)
		dir := pronto(t)
		seg := filepath.Join(pasta, "segredo")
		alvo := filepath.Join(t.TempDir(), "real")
		conteudo, err := os.ReadFile(seg)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(alvo, conteudo, 0o600))
		require.NoError(t, os.Remove(seg))
		require.NoError(t, os.Symlink(alvo, seg))
		assert.False(t, autorizaMescla(dir, pedido, (&ghDuble{t: t, pr: prFeature()}).run).Pode)
	})

	t.Run("criar a liberação sem terminal é recusado", func(t *testing.T) {
		dir := projetoDaMescla(t, "com-humano", "")
		naPrincipal(t, dir, "sdd/discovery/126-sessoes/features/feat-126-06-nenhum-agente.md")
		parecerGravado(t, dir, "126-sessoes", "entrega", "conforme", headDoPR, "entrega")
		gh := &ghDuble{t: t, pr: prFeature()}
		_, err := LiberarMerge(dir, 5, false, digita(fraseCerta), gh.run, time.Now())
		require.ErrorIs(t, err, ErrLiberacaoSemTerminal)
		assert.False(t, existeLiberacao(dir), "sem terminal nada é gravado")
		assert.Empty(t, gh.chamadas, "recusa antes de consultar o GitHub")

		lib, err := LiberarMerge(dir, 5, true, digita(fraseCerta), gh.run, time.Now())
		require.NoError(t, err)
		assert.Equal(t, LiberacaoDeMerge{PR: 5, HeadSHA: headDoPR, Em: lib.Em, MAC: lib.MAC}, lib)
		assert.NotEmpty(t, lib.MAC)
		gravada, err := leLiberacao(dir)
		require.NoError(t, err)
		assert.Equal(t, 5, gravada.PR)
		assert.Equal(t, headDoPR, gravada.HeadSHA, "o HEAD vem do GitHub")

		// PR que não é de feature: nem com terminal.
		dir2 := projetoDaMescla(t, "com-humano", "")
		pr := prFeature()
		pr.Branch = "release/5.3.7"
		_, err = LiberarMerge(dir2, 5, true, digita(fraseCerta), (&ghDuble{t: t, pr: pr}).run, time.Now())
		require.Error(t, err)
		assert.False(t, existeLiberacao(dir2))
	})
}

// isolaSegredo aponta o segredo do dono para uma pasta temporária do teste.
func isolaSegredo(t *testing.T) string {
	t.Helper()
	pasta := filepath.Join(t.TempDir(), "forge-sdd")
	velha := pastaDoSegredo
	pastaDoSegredo = func() (string, error) { return pasta, nil }
	t.Cleanup(func() { pastaDoSegredo = velha })
	return pasta
}

const fraseCerta = "liberar PR 5 HEAD 0123456"

// digita simula o dono: devolve a frase, e guarda o texto mostrado.
func digita(frase string) func(string) (string, error) {
	return func(string) (string, error) { return frase + "\n", nil }
}

func existeLiberacao(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(ArquivoLiberacao)))
	return err == nil
}

var mesclaNoGoRe = regexp.MustCompile(`"pr",\s*"merge"|\.Mesclar\(|"gh",\s*"api"|"api",\s*"--paginate"|mergePullRequest|enablePullRequestAutoMerge`)

// Nenhum caminho do Forge mescla na principal fora das exceções: nem a spec com humano, nem o fix, o
// código, o release, o hotfix, o PR final ou o PR que o Reviewer liberou (TST-03, feat-126-06).
func TestEsteiraNuncaMesclaNaPrincipal(t *testing.T) {
	t.Run("só o adaptador do VCS monta mescla ou chama a API do GitHub", func(t *testing.T) {
		permitidos := map[string]bool{
			filepath.Join("..", "vcs", "github.go"): true, // o adaptador monta o `gh pr merge` e lê o PR
			filepath.Join("..", "vcs", "nenhum.go"): true, // o `nenhum` recusa
			filepath.Join("..", "vcs", "vcs.go"):    true, // a interface
		}
		// feat-126-08: integracao.go só está isento do padrão `.Mesclar(` (a junção na integração); os
		// demais (`"pr","merge"`, `gh api`, mergePullRequest, auto-merge) valem para ele como para todos.
		semMesclar := regexp.MustCompile(`"pr",\s*"merge"|"gh",\s*"api"|"api",\s*"--paginate"|mergePullRequest|enablePullRequestAutoMerge`)
		junção := filepath.Join("..", "pipeline", "integracao.go")
		var achados []string
		for _, raiz := range []string{"..", filepath.Join("..", "..", "cmd")} {
			require.NoError(t, filepath.Walk(raiz, func(p string, fi os.FileInfo, err error) error {
				if err != nil || fi.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
					return err
				}
				b, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				re := mesclaNoGoRe
				if p == junção {
					re = semMesclar
				}
				if re.Match(b) && !permitidos[p] {
					achados = append(achados, p)
				}
				return nil
			}))
		}
		assert.Empty(t, achados, "estes arquivos mesclam ou chamam a API do GitHub fora do adaptador")
	})

	t.Run("nenhum código de produção chama o adaptador para mesclar", func(t *testing.T) {
		var chamadores []string
		for _, raiz := range []string{"..", filepath.Join("..", "..", "cmd")} {
			require.NoError(t, filepath.Walk(raiz, func(p string, fi os.FileInfo, err error) error {
				if err != nil || fi.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || strings.Contains(p, filepath.Join("internal", "vcs")) || strings.Contains(p, filepath.Join("..", "vcs")) {
					return err
				}
				b, err := os.ReadFile(p)
				if err == nil && strings.Contains(string(b), ".Mesclar(") && p != filepath.Join("..", "pipeline", "integracao.go") {
					chamadores = append(chamadores, p)
				}
				return err
			}))
		}
		assert.Empty(t, chamadores, "a mescla de agente passa pelo gh, depois da consulta do guard")
	})

	t.Run("a única chamada ao adaptador é a junção, depois das guardas, e o método é o commit de merge", func(t *testing.T) {
		src, err := os.ReadFile("integracao.go")
		require.NoError(t, err)
		fset := token.NewFileSet()
		arq, err := parser.ParseFile(fset, "integracao.go", src, 0)
		require.NoError(t, err)
		var chamadas []*ast.CallExpr
		var juntar *ast.FuncDecl
		ast.Inspect(arq, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncDecl:
				if x.Name.Name == "Juntar" {
					juntar = x
				}
			case *ast.CallExpr:
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Mesclar" {
					chamadas = append(chamadas, x)
				}
			}
			return true
		})
		require.NotNil(t, juntar)
		require.Len(t, chamadas, 1, "um só ponto de mescla no arquivo")
		chamada := chamadas[0]
		require.True(t, chamada.Pos() > juntar.Pos() && chamada.End() < juntar.End(), "a chamada fica dentro de Juntar")
		// Método fixo: o argumento é um vcs.Mescla{... Metodo: vcs.MetodoMerge ...}.
		lit, ok := chamada.Args[1].(*ast.CompositeLit)
		require.True(t, ok)
		metodo := ""
		for _, e := range lit.Elts {
			kv := e.(*ast.KeyValueExpr)
			if kv.Key.(*ast.Ident).Name == "Metodo" {
				metodo = types.ExprString(kv.Value)
			}
		}
		assert.Equal(t, "vcs.MetodoMerge", metodo)
		// Guardas: cada `if` com retorno de erro que cita o elemento, antes da chamada, no corpo de Juntar.
		cond := func(i *ast.IfStmt) string { return types.ExprString(i.Cond) }
		achou := map[string]bool{}
		ast.Inspect(juntar.Body, func(n ast.Node) bool {
			i, ok := n.(*ast.IfStmt)
			if !ok || i.End() > chamada.Pos() {
				return true
			}
			retorna := false
			ast.Inspect(i.Body, func(m ast.Node) bool {
				if _, ok := m.(*ast.ReturnStmt); ok {
					retorna = true
				}
				return true
			})
			if !retorna {
				return true
			}
			c := cond(i)
			for _, g := range []string{"p.Metodo != vcs.MetodoMerge", "!destinoValido(integracao, d.Principal)", "det.Base != integracao", "det.HeadSHA != head"} {
				if strings.Contains(c, g) {
					achou[g] = true
				}
			}
			return true
		})
		for _, g := range []string{"p.Metodo != vcs.MetodoMerge", "!destinoValido(integracao, d.Principal)", "det.Base != integracao", "det.HeadSHA != head"} {
			assert.True(t, achou[g], "falta a guarda %q, com retorno, antes da chamada", g)
		}
		// A chamada não está dentro de um `if` que a torne condicional a algo além do ramo github.
		assert.NotContains(t, string(src), "Metodo: vcs.MetodoSquash")
	})

	t.Run("fora da exceção nenhuma mescla sai, qualquer que seja o PR", func(t *testing.T) {
		cenarios := map[string]func(t *testing.T) (string, vcs.DetalhesPR){
			"spec com humano": func(t *testing.T) (string, vcs.DetalhesPR) {
				dir := projetoDaMescla(t, "com-humano", avisoAceito)
				return dir, prDeSpec(specInicial...)
			},
			"fix": func(t *testing.T) (string, vcs.DetalhesPR) {
				dir := semHumanoPronto(t)
				pr := prDeSpec(arquivosAdicionados("sdd/discovery/200-nova/fixes/fix-200-01-x.md")...)
				pr.Branch = "fix/200-01-x"
				return dir, pr
			},
			"código": func(t *testing.T) (string, vcs.DetalhesPR) {
				dir := semHumanoPronto(t)
				return dir, prDeSpec(arquivosAdicionados("internal/x.go")...)
			},
			"release": func(t *testing.T) (string, vcs.DetalhesPR) {
				dir := semHumanoPronto(t)
				pr := prDeSpec(arquivosAdicionados("sdd/releases/history.md")...)
				pr.Branch = "release/5.3.7"
				return dir, pr
			},
			"hotfix": func(t *testing.T) (string, vcs.DetalhesPR) {
				dir := semHumanoPronto(t)
				pr := prDeSpec(arquivosAdicionados("internal/x.go")...)
				pr.Branch = "hotfix/5.3.7"
				return dir, pr
			},
			"PR final da iniciativa": func(t *testing.T) (string, vcs.DetalhesPR) {
				dir := semHumanoPronto(t)
				pr := prDeSpec(arquivosAdicionados("internal/x.go")...)
				pr.Branch = "feat/200-nova-integracao"
				return dir, pr
			},
			"PR que o Reviewer liberou, sem o dono": func(t *testing.T) (string, vcs.DetalhesPR) {
				dir := projetoDaMescla(t, "sem-humano", avisoAceito)
				naPrincipal(t, dir, "sdd/discovery/200-nova/features/feat-200-01-a.md")
				parecerGravado(t, dir, "200-nova", "entrega", "conforme", headDoPR, "entrega")
				pr := prDeSpec(arquivosAdicionados("internal/x.go")...)
				pr.Branch = "feat/200-01-a"
				pr.Checks = []vcs.CheckPR{ck("a", "SUCCESS"), ck("b", "SUCCESS"), ck("c", "SUCCESS")}
				return dir, pr
			},
		}
		for nome, monta := range cenarios {
			t.Run(nome, func(t *testing.T) {
				dir, pr := monta(t)
				gh := &ghDuble{t: t, pr: pr}
				for _, metodo := range []string{"merge", "squash"} {
					assert.False(t, autorizaMescla(dir, PedidoDeMescla{PR: 5, Metodo: metodo, HeadSHA: headDoPR}, gh.run).Pode, metodo)
				}
				assert.Empty(t, gh.mesclas())
			})
		}
	})
}

// O orquestrador e a Discovery não aprovam nem enfileiram: a rota deles termina no merge do dono, e o
// papel que as atende não traz comando de mesclar, marcar pronto ou enfileirar (ADR-0034 D-3).
func TestOrquestradorEDiscoveryNaoAprovamNemEnfileiram(t *testing.T) {
	proibidos := []string{"queue enqueue", "queue complete", "pr merge", "pr ready", "liberar-merge", "--admin", "--auto"}
	for _, r := range Rotas {
		if r.Papel != PapelOrquestrador && r.Intencao != "discovery" && r.Intencao != "conferencia-spec" {
			continue
		}
		for _, campo := range []string{r.Termina, r.Portao, r.Isolamento} {
			for _, p := range proibidos {
				assert.NotContains(t, campo, p, "rota %s", r.Intencao)
			}
		}
		if r.Intencao == "discovery" || r.Intencao == "conferencia-spec" {
			assert.Equal(t, TerminaMergeDono, r.Termina, "a spec termina no merge do dono: %s", r.Intencao)
		}
	}
	for _, papel := range []string{"pm-architect", "reviewer", "lider"} {
		b, err := os.ReadFile(filepath.Join("..", "..", ".claude", "agents", papel+".md"))
		require.NoError(t, err, papel)
		for _, p := range []string{"gh pr merge", "forge queue enqueue", "liberar-merge", "--admin"} {
			assert.NotContains(t, string(b), p, "o papel %s não pode mandar %q", papel, p)
		}
	}
}
