package pipeline

import (
	"context"
	"errors"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/testutil"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	headFinal  = "cccccccccccccccccccccccccccccccccccccccc"
	headFinal2 = "dddddddddddddddddddddddddddddddddddddddd"
)

// vcsFinal acrescenta ao VCS falso o que só o PR final usa: sair do draft.
type vcsFinal struct {
	*vcsFalso
	prontos  []int
	leituras int
	// mudaNaSegunda faz o HEAD do PR final andar a partir da segunda leitura.
	mudaNaSegunda string
}

func (v *vcsFinal) DetalhesDoPR(dir string, n int) (vcs.DetalhesPR, error) {
	d, err := v.vcsFalso.DetalhesDoPR(dir, n)
	if n == 901 {
		v.leituras++
		if v.leituras > 1 && v.mudaNaSegunda != "" {
			d.HeadSHA = v.mudaNaSegunda
		}
	}
	return d, err
}

func (v *vcsFinal) MarcarPronto(_ string, n int) error { v.prontos = append(v.prontos, n); return nil }

// finalMundo leva a esteira até o PR final aberto (#901) e entrega os ganchos da revisão, todos falsos.
type finalMundo struct {
	*mundo
	vf        *vcsFinal
	parecer   *ParecerFinal
	checagem  bool
	revisoes  []string
	fixes     []FixDoPRFinal
	avisos    []notify.Notification
	reconcils int
	falhaRec  bool
}

func novoFinal(t *testing.T) *finalMundo {
	t.Helper()
	m := novoMundo(t)
	m.ateOPRFinal()
	f := &finalMundo{mundo: m, vf: &vcsFinal{vcsFalso: m.vcs}}
	_, err := f.passada()
	require.NoError(t, err)
	est, err := LerEsteira(m.dir, iniDemo)
	require.NoError(t, err)
	require.Equal(t, 901, est.PRFinal)
	f.pr(headFinal, true, nil)
	return f
}

// pr define o que o GitHub diz do PR final.
func (f *finalMundo) pr(head string, rascunho bool, checks []vcs.CheckPR) {
	f.vcs.porPR[901] = vcs.DetalhesPR{HeadSHA: head, Base: "main", Branch: "feat/126-demo-integracao", Estado: vcs.EstadoAberto, Rascunho: rascunho, Checks: checks}
}

func (f *finalMundo) depsFinal() DepsEsteira {
	d := f.deps()
	d.VCS = f.vf
	// Devolve o parecer mesmo de outro HEAD: quem recusa o antigo é a decisão, não o gancho.
	d.ParecerFinal = func(string, string) (*ParecerFinal, error) { return f.parecer, nil }
	d.PedirRevisao = func(_, _ string, _ int, head string) error { f.revisoes = append(f.revisoes, head); return nil }
	d.ChecagemLocal = func(_, _, _ string) (bool, error) { return f.checagem, nil }
	d.AbrirFix = func(_, _ string, x FixDoPRFinal) error { f.fixes = append(f.fixes, x); return nil }
	d.AvisarPronto = func(_ string, n notify.Notification) error { f.avisos = append(f.avisos, n); return nil }
	d.Reconciliar = func(string, string) error {
		f.reconcils++
		if f.falhaRec {
			return errors.New("gh fora do ar")
		}
		return nil
	}
	return d
}

func (f *finalMundo) rodar() (RelatorioEsteira, error) {
	f.t.Helper()
	return AvancarEsteira(context.Background(), f.dir, iniDemo, f.depsFinal())
}

func parecerConforme(head string) *ParecerFinal {
	return &ParecerFinal{Veredito: harness.VereditoConforme, HeadSHA: head, Ponto: harness.PontoEntrega}
}

// TestPRFinalExigeRevisaoDoHEAD: o PR final só sai do draft com parecer conforme de entrega do HEAD
// atual e checagem local verde. Parecer antigo, violação, dúvida, outro ponto, sem parecer, base
// errada: nenhum tira do draft, e nenhum caminho mescla o PR final.
func TestPRFinalExigeRevisaoDoHEAD(t *testing.T) {
	casos := []struct {
		nome     string
		parecer  *ParecerFinal
		checagem bool
	}{
		{"sem parecer", nil, true},
		{"parecer de HEAD antigo", parecerConforme(headFinal2), true},
		{"violação do HEAD", &ParecerFinal{Veredito: harness.VereditoViolacao, HeadSHA: headFinal, Ponto: harness.PontoEntrega}, true},
		{"dúvida do HEAD", &ParecerFinal{Veredito: harness.VereditoDuvida, HeadSHA: headFinal, Ponto: harness.PontoEntrega}, true},
		{"parecer da spec", &ParecerFinal{Veredito: harness.VereditoConforme, HeadSHA: headFinal, Ponto: harness.PontoSpec}, true},
		{"conforme sem checagem local verde", parecerConforme(headFinal), false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := novoFinal(t)
			f.parecer, f.checagem = c.parecer, c.checagem
			_, err := f.rodar()
			require.NoError(t, err)
			assert.Empty(t, f.vf.prontos, "não sai do draft")
			assert.Len(t, f.vcs.mesclas, 1, "só a task entrou na integração; o PR final nunca é mesclado")
			f.invariantes()
		})
	}

	t.Run("sem parecer pede a revisão do HEAD atual", func(t *testing.T) {
		f := novoFinal(t)
		_, err := f.rodar()
		require.NoError(t, err)
		assert.Equal(t, []string{headFinal}, f.revisoes)
	})
	t.Run("violação abre o fix uma vez por HEAD", func(t *testing.T) {
		f := novoFinal(t)
		f.parecer = &ParecerFinal{Veredito: harness.VereditoViolacao, HeadSHA: headFinal, Ponto: harness.PontoEntrega}
		for range 3 {
			_, err := f.rodar()
			require.NoError(t, err)
		}
		assert.Equal(t, []FixDoPRFinal{{Motivo: "violacao", PR: 901, HeadSHA: headFinal}}, f.fixes)
	})
	t.Run("a base diferente da principal é recusada", func(t *testing.T) {
		f := novoFinal(t)
		d := f.vcs.porPR[901]
		d.Base = "develop"
		f.vcs.porPR[901] = d
		f.parecer, f.checagem = parecerConforme(headFinal), true
		_, err := f.rodar()
		require.ErrorIs(t, err, ErrJuncaoDestino)
		assert.Empty(t, f.vf.prontos)
	})
	t.Run("conforme do HEAD com checagem verde sai do draft e nada mescla", func(t *testing.T) {
		f := novoFinal(t)
		f.parecer, f.checagem = parecerConforme(headFinal), true
		_, err := f.rodar()
		require.NoError(t, err)
		assert.Equal(t, []int{901}, f.vf.prontos)
		assert.Len(t, f.vcs.mesclas, 1)
		f.invariantes()
	})
	t.Run("commit novo invalida o parecer", func(t *testing.T) {
		f := novoFinal(t)
		f.parecer, f.checagem = parecerConforme(headFinal), true
		f.pr(headFinal2, true, nil) // o HEAD andou depois do parecer
		_, err := f.rodar()
		require.NoError(t, err)
		assert.Empty(t, f.vf.prontos)
		assert.Equal(t, []string{headFinal2}, f.revisoes)
	})
	t.Run("HEAD que muda antes do gh pr ready desiste", func(t *testing.T) {
		f := novoFinal(t)
		f.parecer, f.checagem = parecerConforme(headFinal), true
		f.vf.leituras, f.vf.mudaNaSegunda = 0, headFinal2
		_, err := f.rodar()
		require.NoError(t, err)
		assert.Empty(t, f.vf.prontos)
	})
	t.Run("sem os ganchos de revisão segue em draft", func(t *testing.T) {
		f := novoFinal(t)
		d := f.depsFinal()
		d.ParecerFinal = nil
		_, err := AvancarEsteira(context.Background(), f.dir, iniDemo, d)
		require.NoError(t, err)
		assert.Empty(t, f.vf.prontos)
	})
}

func TestDecidirPRFinalRecusaCadaCondicao(t *testing.T) {
	ok := EntradaDoPRFinal{HeadPR: headFinal, Base: "main", Principal: "main", Parecer: parecerConforme(headFinal), ChecagemLocal: true}
	dec, _ := DecidirPRFinal(ok)
	assert.Equal(t, DecisaoPronto, dec)

	mut := func(f func(*EntradaDoPRFinal)) string {
		e := ok
		cp := *ok.Parecer
		e.Parecer = &cp
		f(&e)
		d, _ := DecidirPRFinal(e)
		return d
	}
	assert.Equal(t, DecisaoManter, mut(func(e *EntradaDoPRFinal) { e.Base = "develop" }))
	assert.Equal(t, DecisaoManter, mut(func(e *EntradaDoPRFinal) { e.Base = ""; e.Principal = "" }))
	assert.Equal(t, DecisaoManter, mut(func(e *EntradaDoPRFinal) { e.HeadPR = "abc" }))
	assert.Equal(t, DecisaoFix, mut(func(e *EntradaDoPRFinal) { e.CIVermelho = true }))
	assert.Equal(t, DecisaoRevisar, mut(func(e *EntradaDoPRFinal) { e.Parecer = nil }))
	assert.Equal(t, DecisaoRevisar, mut(func(e *EntradaDoPRFinal) { e.Parecer = parecerConforme(headFinal2) }))
	assert.Equal(t, DecisaoRevisar, mut(func(e *EntradaDoPRFinal) { e.Parecer.Ponto = harness.PontoSpec }))
	assert.Equal(t, DecisaoManter, mut(func(e *EntradaDoPRFinal) { e.ChecagemLocal = false }))
	assert.Equal(t, DecisaoFix, mut(func(e *EntradaDoPRFinal) {
		e.Parecer = &ParecerFinal{Veredito: harness.VereditoViolacao, HeadSHA: headFinal, Ponto: harness.PontoEntrega}
	}))
	assert.Equal(t, DecisaoManter, mut(func(e *EntradaDoPRFinal) {
		e.Parecer = &ParecerFinal{Veredito: harness.VereditoDuvida, HeadSHA: headFinal, Ponto: harness.PontoEntrega}
	}))
}

var ciVerdeChecks = []vcs.CheckPR{{Nome: "build", Resultado: "SUCCESS"}, {Nome: "lint", Resultado: "SKIPPED"}}

// TestPRFinalCIVerdeAvisaOUmaVezPorHEAD: pronto e CI verde avisa o dono uma vez por HEAD; CI vermelho
// abre fix uma vez por HEAD; commit novo reabre a decisão.
func TestPRFinalCIVerdeAvisaOUmaVezPorHEAD(t *testing.T) {
	f := novoFinal(t)
	f.parecer, f.checagem = parecerConforme(headFinal), true
	f.pr(headFinal, false, nil) // já fora do draft, CI ainda sem checks
	_, err := f.rodar()
	require.NoError(t, err)
	assert.Empty(t, f.avisos, "sem CI verde não avisa")

	f.pr(headFinal, false, []vcs.CheckPR{{Nome: "build", Resultado: "SUCCESS"}, {Nome: "lint", Resultado: "IN_PROGRESS"}})
	_, err = f.rodar()
	require.NoError(t, err)
	assert.Empty(t, f.avisos, "check em andamento não é verde")

	f.pr(headFinal, false, ciVerdeChecks)
	for range 3 {
		_, err = f.rodar()
		require.NoError(t, err)
	}
	require.Len(t, f.avisos, 1)
	assert.Contains(t, f.avisos[0].Message, "O merge é seu")
	est, err := LerEsteira(f.dir, iniDemo)
	require.NoError(t, err)
	assert.Equal(t, "pronto:"+headFinal, est.Avisado)
	assert.Empty(t, f.vf.prontos, "já estava fora do draft")

	// CI vermelho no HEAD novo, com parecer conforme dele.
	f.parecer = parecerConforme(headFinal2)
	f.pr(headFinal2, false, []vcs.CheckPR{{Nome: "build", Resultado: "FAILURE"}})
	for range 2 {
		_, err = f.rodar()
		require.NoError(t, err)
	}
	assert.Equal(t, []FixDoPRFinal{{Motivo: "ci", PR: 901, HeadSHA: headFinal2}}, f.fixes)
	assert.Len(t, f.avisos, 1, "CI vermelho não avisa que está pronto")
}

// TestPRFinalUmFixPorHEADQualquerMotivo: violação e CI vermelho no mesmo HEAD abrem um fix só.
func TestPRFinalUmFixPorHEADQualquerMotivo(t *testing.T) {
	f := novoFinal(t)
	f.parecer = &ParecerFinal{Veredito: harness.VereditoViolacao, HeadSHA: headFinal, Ponto: harness.PontoEntrega}
	_, err := f.rodar() // em draft: violação
	require.NoError(t, err)
	f.pr(headFinal, false, []vcs.CheckPR{{Nome: "build", Resultado: "FAILURE"}}) // depois, CI vermelho
	_, err = f.rodar()
	require.NoError(t, err)
	require.Len(t, f.fixes, 1)
	assert.Equal(t, "violacao", f.fixes[0].Motivo)
}

// TestPRFinalCIVermelhoEmDraftNaoViraFix: o CI só corre fora do draft; check velho em draft não abre fix.
func TestPRFinalCIVermelhoEmDraftNaoViraFix(t *testing.T) {
	f := novoFinal(t)
	f.pr(headFinal, true, []vcs.CheckPR{{Nome: "build", Resultado: "FAILURE"}})
	_, err := f.rodar()
	require.NoError(t, err)
	assert.Empty(t, f.fixes)
}

// TestPRFinalMescladoPeloDonoReconciliaEEncerra: depois do merge do dono a esteira reconcilia e
// encerra; falha na reconciliação não encerra; a base errada não encerra; encerrada não faz mais nada.
func TestPRFinalMescladoPeloDonoReconciliaEEncerra(t *testing.T) {
	mescla := func(f *finalMundo, base string) {
		f.vcs.porPR[901] = vcs.DetalhesPR{HeadSHA: headFinal, Base: base, Estado: vcs.EstadoMesclado}
	}
	f := novoFinal(t)
	mescla(f, "main")
	f.falhaRec = true
	_, err := f.rodar()
	require.Error(t, err)
	est, _ := LerEsteira(f.dir, iniDemo)
	assert.Equal(t, FaseAguardandoMerge, est.Fase, "a reconciliação falhou: não encerra")

	f.falhaRec = false
	r, err := f.rodar()
	require.NoError(t, err)
	assert.Equal(t, FaseEncerrada, r.Fase)
	est, _ = LerEsteira(f.dir, iniDemo)
	assert.Equal(t, FaseEncerrada, est.Fase)
	n := f.reconcils

	_, err = f.rodar()
	require.NoError(t, err)
	assert.Equal(t, n, f.reconcils, "encerrada não reconcilia de novo")
	assert.Empty(t, f.vf.prontos)

	g := novoFinal(t)
	mescla(g, "develop")
	_, err = g.rodar()
	require.ErrorIs(t, err, ErrJuncaoDestino)
	assert.Zero(t, g.reconcils)
	est, _ = LerEsteira(g.dir, iniDemo)
	assert.Equal(t, FaseAguardandoMerge, est.Fase)
}

func TestAvisadoDoEstadoEhValidadoNaLeitura(t *testing.T) {
	f := novoFinal(t)
	est, err := LerEsteira(f.dir, iniDemo)
	require.NoError(t, err)
	for _, ruim := range []string{"pronto:abc", "outro:" + headFinal, "ci:" + headFinal, "violacao:" + headFinal, "pronto:" + strings.ToUpper(headFinal), "x\n"} {
		est.Avisado = ruim
		require.Error(t, est.validar(iniDemo), ruim)
	}
	est.Avisado = "fix:" + headFinal
	require.NoError(t, est.validar(iniDemo))
	est.PRFinal = 0
	require.Error(t, est.validar(iniDemo), "aviso sem PR final")
}

// TestCorpoDoPRFinalListaTasksEPoeLimiteDeOnda: uma linha por task com parecer, HEAD e PR; onda com
// mais de 7 tasks é recusada e o PR final não é criado.
func TestCorpoDoPRFinalListaTasksEPoeLimiteDeOnda(t *testing.T) {
	m := novoMundo(t)
	m.ateOPRFinal()
	_, err := m.passada()
	require.NoError(t, err)
	require.Len(t, m.vcs.criados, 1)
	corpo := m.vcs.criados[0].Corpo
	assert.Contains(t, corpo, "| 0 | feat-126-01 | conforme | `1111111` | #11 |")
	assert.Contains(t, corpo, "o merge é do dono")

	est := &EstadoEsteira{Iniciativa: iniDemo, Tasks: map[string]TaskDaEsteira{}}
	var onda []Task
	for i := 1; i <= MaxTasksPorOnda; i++ {
		id := "feat-126-0" + string(rune('0'+i))
		est.Tasks[id] = TaskDaEsteira{Estado: estadoTaskIntegrada, HeadSHA: headTask1}
		onda = append(onda, Task{ID: id})
	}
	c, err := CorpoDoPRFinal(est, [][]Task{onda})
	require.NoError(t, err)
	assert.Equal(t, MaxTasksPorOnda, strings.Count(c, "| conforme |"))
	est.Tasks["feat-126-08"] = TaskDaEsteira{Estado: estadoTaskIntegrada, HeadSHA: headTask2, PR: 8}
	_, err = CorpoDoPRFinal(est, [][]Task{append(onda, Task{ID: "feat-126-08"})})
	require.ErrorIs(t, err, ErrOndaGrande)

	// Task sem HEAD aprovado não aparece como conforme; task fora do plano entra no fim.
	est.Tasks["feat-126-09"] = TaskDaEsteira{Estado: estadoTaskPendente}
	c, err = CorpoDoPRFinal(est, [][]Task{onda})
	require.NoError(t, err)
	assert.NotContains(t, c, "feat-126-09")
	assert.Contains(t, c, "| - | feat-126-08 | conforme | `2222222` | #8 |")

	// A onda grande impede o PR final de nascer.
	g := novoMundo(t)
	var grande []Task
	for i := 0; i <= MaxTasksPorOnda; i++ {
		grande = append(grande, Task{ID: "feat-126-0" + string(rune('1'+i))})
	}
	g.ondas = [][]Task{grande}
	var rel RelatorioEsteira
	e2 := &EstadoEsteira{Iniciativa: iniDemo, Fase: FasePRFinal, Integracao: "feat/126-demo-integracao", Tasks: map[string]TaskDaEsteira{}}
	err = abrirPRFinal(g.dir, g.deps(), g.base, e2, func() error { return nil }, &rel)
	require.ErrorIs(t, err, ErrOndaGrande)
	assert.Empty(t, g.vcs.criados)
}

func gravarParecer(t *testing.T, dir, job, ponto, veredito, head string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery", iniDemo, "verdicts"), 0o755))
	corpo := `{"veredito":"` + veredito + `","head_sha":"` + head + `","ponto":"` + ponto + `","resumo":"r","achados":[]}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sdd", "discovery", iniDemo, "verdicts", job+".json"), []byte(corpo), 0o644))
}

// TestParecerDoHEADLeSoOQueValeEPrefereOMaisRestritivo.
func TestParecerDoHEADLeSoOQueValeEPrefereOMaisRestritivo(t *testing.T) {
	dir := t.TempDir()
	p, err := ParecerDoHEAD(dir, headFinal)
	require.NoError(t, err)
	assert.Nil(t, p, "sem registro não há parecer")

	gravarParecer(t, dir, "a", harness.PontoEntrega, harness.VereditoConforme, headFinal)
	gravarParecer(t, dir, "b", harness.PontoEntrega, harness.VereditoConforme, headFinal2)
	gravarParecer(t, dir, "c", harness.PontoSpec, harness.VereditoViolacao, headFinal)
	p, err = ParecerDoHEAD(dir, headFinal)
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, harness.VereditoConforme, p.Veredito, "outro HEAD e outro ponto não contam")

	gravarParecer(t, dir, "d", harness.PontoEntrega, harness.VereditoDuvida, headFinal)
	p, _ = ParecerDoHEAD(dir, headFinal)
	assert.Equal(t, harness.VereditoDuvida, p.Veredito)
	gravarParecer(t, dir, "e", harness.PontoEntrega, harness.VereditoViolacao, headFinal)
	p, _ = ParecerDoHEAD(dir, headFinal)
	assert.Equal(t, harness.VereditoViolacao, p.Veredito, "o mais restritivo vence")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "sdd", "discovery", iniDemo, "verdicts", "x.json"), []byte("{lixo"), 0o644))
	_, err = ParecerDoHEAD(dir, headFinal)
	require.NoError(t, err, "registro ilegível é ignorado")
	_, err = ParecerDoHEAD(dir, "../x")
	require.Error(t, err)
}

func TestNovoPRFinalProntoSaneiaETextoFixo(t *testing.T) {
	n := notify.NovoPRFinalPronto("126-demo\x1b[31m\nX", 901, headFinal)
	assert.Equal(t, notify.TypeInfo, n.Type)
	assert.NotContains(t, n.Title+n.Message, "\x1b")
	assert.Contains(t, n.Message, "#901")
	assert.Contains(t, n.Message, "ccccccc")
	assert.NotContains(t, n.Message, headFinal)
}

func TestEstadoDosChecks(t *testing.T) {
	assert.Equal(t, ciIndefinida, estadoDosChecks(nil))
	assert.Equal(t, ciVerde, estadoDosChecks(ciVerdeChecks))
	assert.Equal(t, ciVermelha, estadoDosChecks([]vcs.CheckPR{{Resultado: "success"}, {Resultado: "timed_out"}}))
	assert.Equal(t, ciIndefinida, estadoDosChecks([]vcs.CheckPR{{Resultado: "PENDING"}}))
}

// vcsComPR é um VCS com o PR final aberto e URL, o que ProcurarPRAberto devolve no GitHub.
func vcsComPR(t *testing.T) *vcsFalso {
	integ, _ := BranchDeIntegracao(iniDemo)
	return &vcsFalso{t: t, abertos: map[string]*vcs.PR{integ: {Numero: 901, URL: "https://github.com/acme/app/pull/901", Base: "main"}}}
}

// TestRevisaoDoPRFinalDePontaAPonta: o job real, aplicado pelo ApplyVerdict, grava o parecer preso ao
// HEAD do job (não ao checkout do revisor) e o ParecerDoHEAD o lê, sem nenhum fake de parecer.
func TestRevisaoDoPRFinalDePontaAPonta(t *testing.T) {
	dir := workerProject(t)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery", iniDemo), 0o755))
	ad := vcsComPR(t)
	require.NoError(t, PedirRevisaoDoPRFinal("main", ad)(dir, iniDemo, 901, headFinal))
	require.NoError(t, PedirRevisaoDoPRFinal("main", ad)(dir, iniDemo, 901, headFinal), "idempotente por HEAD")
	_, err := bus.Claim(dir, "reviewer", "forge-reviewer", time.Hour, now)
	require.NoError(t, err)

	deps, _ := notifyDeps(nil)
	id := "pr-final-" + iniDemo + "-" + curtoSHA(headFinal)
	res, err := ApplyVerdict(dir, id, "forge-reviewer", queue.Verdict{Veredito: "conforme", Resumo: "Tudo conforme."}, deps, now)
	require.NoError(t, err)
	assert.Equal(t, ActionApproved, res.Action)
	assert.NotContains(t, res.Notification.Title, "pronto", "o aviso do conforme é de revisado, não de pronto")

	// lerHEAD (o checkout do revisor) devolve shaDeTeste: o parecer não pode ficar preso a ele.
	p, err := ParecerDoHEAD(dir, headFinal)
	require.NoError(t, err)
	require.NotNil(t, p, "o parecer foi gravado e preso ao HEAD do job")
	assert.Equal(t, harness.VereditoConforme, p.Veredito)
	outro, err := ParecerDoHEAD(dir, shaDeTeste)
	require.NoError(t, err)
	assert.Nil(t, outro)
	pend, _ := bus.List(dir, "reviewer", "pending")
	assert.Empty(t, pend)
}

func TestPedirRevisaoRecusaPRSemURLOuDeOutroNumero(t *testing.T) {
	dir := workerProject(t)
	ad := vcsComPR(t)
	integ, _ := BranchDeIntegracao(iniDemo)
	require.Error(t, PedirRevisaoDoPRFinal("main", ad)(dir, iniDemo, 77, headFinal), "número diferente")
	ad.abertos[integ].URL = ""
	require.Error(t, PedirRevisaoDoPRFinal("main", ad)(dir, iniDemo, 901, headFinal), "sem URL")
	delete(ad.abertos, integ)
	require.Error(t, PedirRevisaoDoPRFinal("main", ad)(dir, iniDemo, 901, headFinal), "sem PR aberto")
}

func TestAbrirFixRealEnfileiraReworkDeterministico(t *testing.T) {
	dir := workerProject(t)
	abrir := AbrirFixReal("main", vcsComPR(t))
	f := FixDoPRFinal{Motivo: "ci", PR: 901, HeadSHA: headFinal}
	require.NoError(t, abrir(dir, iniDemo, f))
	require.NoError(t, abrir(dir, iniDemo, f))
	jobs, err := bus.List(dir, "builder", "pending")
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	j := jobs[0].Job
	assert.Equal(t, "ci-"+headFinal, j.ID)
	assert.Equal(t, bus.TypePRRework, j.Type)
	assert.Equal(t, bus.PriorityHigh, j.Priority)
	assert.Equal(t, 901, *j.PR.Number)
	assert.Equal(t, headFinal, j.HeadSHA)
	require.Len(t, j.ReworkFeedback, 1)
	assert.Contains(t, j.ReworkFeedback[0].Description, "ci")
	require.Error(t, abrir(dir, iniDemo, FixDoPRFinal{Motivo: "qualquer", PR: 901, HeadSHA: headFinal}))
}

// TestChecagemLocalRealVerdeSoComSaidaZeroEFalhaFechada usa um repositório real para a worktree e um
// executor do gate falso.
func TestChecagemLocalRealVerdeSoComSaidaZeroEFalhaFechada(t *testing.T) {
	dir, head, g := repoDeIntegracao(t)
	// origin é o próprio repositório: o fetch do SHA funciona e a worktree nasce no HEAD pedido.
	testutil.Git(t, dir, "remote", "add", "origin", dir)
	var vistas []string
	rodar := func(codigo int, erro error) ExecutarGate {
		return func(wt, exe string, args []string) (int, error) {
			_, e := os.Stat(filepath.Join(wt, "a.txt"))
			require.NoError(t, e, "o gate roda na worktree do HEAD pedido")
			vistas = append(vistas, wt)
			assert.Equal(t, "gate", args[0])
			assert.Contains(t, args, "bloqueio")
			return codigo, erro
		}
	}
	exe := func() (string, error) { return "forge-sdd", nil }
	ok, err := ChecagemLocalReal(g, "main", exe, rodar(0, nil))(dir, iniDemo, head)
	require.NoError(t, err)
	assert.True(t, ok)
	ok, err = ChecagemLocalReal(g, "main", exe, rodar(1, nil))(dir, iniDemo, head)
	require.NoError(t, err)
	assert.False(t, ok, "saída diferente de 0 não é verde")
	ok, err = ChecagemLocalReal(g, "main", exe, rodar(-1, errors.New("não rodou")))(dir, iniDemo, head)
	require.Error(t, err)
	assert.False(t, ok, "falha de execução é não verde")
	ok, err = ChecagemLocalReal(g, "main", exe, rodar(0, nil))(dir, iniDemo, "zz")
	require.Error(t, err)
	assert.False(t, ok)
	assert.Len(t, vistas, 3)
	for _, wt := range vistas {
		_, e := os.Stat(wt)
		assert.True(t, os.IsNotExist(e), "a worktree é removida")
	}
}

// TestDepsReaisDaEsteiraLigaOsGanchosDoPRFinal: sem estes ganchos o PR final nunca sairia do draft.
func TestDepsReaisDaEsteiraLigaOsGanchosDoPRFinal(t *testing.T) {
	dir := projetoDaEsteira(t, "no-fim", "local", statusAprovado)
	d, err := DepsReaisDaEsteira(dir)
	require.NoError(t, err)
	assert.NotNil(t, d.ParecerFinal)
	assert.NotNil(t, d.PedirRevisao)
	assert.NotNil(t, d.ChecagemLocal, "a checagem local real está ligada")
	assert.NotNil(t, d.AbrirFix, "o fix real está ligado")
	assert.NotNil(t, d.AvisarPronto)
	assert.NotNil(t, d.Reconciliar)
}
