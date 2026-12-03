package pipeline

import (
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRetencaoDeFixSoSaiComArtefatoDaPropriaTask: o merge de fix de OUTRA task, ou qualquer merge novo,
// não libera; só um fix novo que cite a task (ou a spec dela mudada na principal) libera.
func TestRetencaoDeFixSoSaiComArtefatoDaPropriaTask(t *testing.T) {
	prepara := func(t *testing.T) (*mundo, DepsEsteira) {
		m := novoMundo(t)
		m.base.SpecSHA = map[string]string{"feat-126-01": "aaa"}
		d := m.deps()
		_ = m.comAvisos(&d)
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		m.aprova("feat-126-01", 11, headTask1)
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		// A task integrada volta ao trabalho: fix.
		m.sit["feat-126-01"] = SituacaoTask{Estado: queue.StatusChangesRequested, Tentativa: 1}
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		est, err := LerEsteira(m.dir, iniDemo)
		require.NoError(t, err)
		require.Equal(t, RetidaPorFix, est.Tasks["feat-126-01"].Retida)
		return m, d
	}
	retida := func(t *testing.T, m *mundo) bool {
		est, err := LerEsteira(m.dir, iniDemo)
		require.NoError(t, err)
		return est.Tasks["feat-126-01"].Retida != SemParada
	}

	t.Run("fix de outra task não libera", func(t *testing.T) {
		m, d := prepara(t)
		m.base.Fixes = []string{"fix-126-02-outra.md"}
		m.base.FixTasks = map[string][]string{"fix-126-02-outra.md": {"feat-126-02"}}
		m.base.Features = append(m.base.Features, "feat-126-02-y.md", "feat-126-09-z.md")
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		assert.True(t, retida(t, m), "merge de outra task não é o fix desta")
	})
	t.Run("o fix da própria task libera, por citação ou pelo nome", func(t *testing.T) {
		for nome, preenche := range map[string]func(*mundo){
			"cita a task": func(m *mundo) {
				m.base.Fixes = []string{"fix-126-05-x.md"}
				m.base.FixTasks = map[string][]string{"fix-126-05-x.md": {"feat-126-01"}}
			},
			"nome com o id": func(m *mundo) { m.base.Fixes = []string{"fix-feat-126-01-x.md"} },
		} {
			t.Run(nome, func(t *testing.T) {
				m, d := prepara(t)
				preenche(m)
				_, err := m.passadaCom(d)
				require.NoError(t, err)
				assert.False(t, retida(t, m))
			})
		}
	})
	t.Run("fix que já existia antes da retenção não libera", func(t *testing.T) {
		m := novoMundo(t)
		m.base.Fixes = []string{"fix-126-05-x.md"}
		m.base.FixTasks = map[string][]string{"fix-126-05-x.md": {"feat-126-01"}}
		d := m.deps()
		_ = m.comAvisos(&d)
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		m.aprova("feat-126-01", 11, headTask1)
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		m.sit["feat-126-01"] = SituacaoTask{Estado: queue.StatusChangesRequested, Tentativa: 1}
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		assert.True(t, retida(t, m), "o fix velho já estava na principal quando a task foi retida")
		m.base.Fixes = append(m.base.Fixes, "fix-126-06-novo.md")
		m.base.FixTasks["fix-126-06-novo.md"] = []string{"feat-126-01"}
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		assert.False(t, retida(t, m))
	})
	t.Run("a spec da task mudada na principal libera", func(t *testing.T) {
		m, d := prepara(t)
		m.base.SpecSHA = map[string]string{"feat-126-01": "bbb"}
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		assert.False(t, retida(t, m))
	})
	t.Run("a parada vista antes não libera de novo", func(t *testing.T) {
		m, d := prepara(t)
		m.base.Fixes = []string{"fix-126-05-x.md"}
		m.base.FixTasks = map[string][]string{"fix-126-05-x.md": {"feat-126-01"}}
		_, err := m.passadaCom(d) // libera
		require.NoError(t, err)
		require.False(t, retida(t, m))
		// Task segue reaberta mas o fix liberado está em andamento: não retém de novo.
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		assert.False(t, retida(t, m))
	})
}

// A ampliação detectada que o dono já liberou não retém de novo em ciclo.
func TestAmpliacaoDetectadaLiberadaNaoRetemDeNovo(t *testing.T) {
	m := novoMundo(t)
	d := m.deps()
	avisos := m.comAvisos(&d)
	d.Ampliacao = func(_, _, _ string, _ SituacaoTask, _ BaseDaPrincipal) ([]harness.Ampliacao, error) {
		return []harness.Ampliacao{{Tipo: harness.AmpliacaoDependenciaNova, Evidencia: "go.mod"}}, nil
	}
	_, err := m.passadaCom(d)
	require.NoError(t, err)
	m.aprova("feat-126-01", 11, headTask1)
	_, err = m.passadaCom(d)
	require.NoError(t, err)
	require.Len(t, *avisos, 1)
	m.base.Features = append(m.base.Features, "feat-126-01-x.md") // o dono aprova
	_, err = m.passadaCom(d)
	require.NoError(t, err)
	assert.Len(t, *avisos, 1, "o detector ainda acusa o mesmo tipo, mas o dono já liberou")
	assert.Len(t, m.vcs.mesclas, 1)
}

// A declaração do Builder (forge queue complete) chega à esteira pela fila, sem depender do parecer.
func TestDeclaracaoDoBuilderChegaAEsteira(t *testing.T) {
	t.Setenv("FORGE_INICIATIVA", iniDemo)
	m := novoMundo(t)
	dir := projetoComFila(t, 3, queue.QueueItem{TaskID: "feat-126-01", Status: queue.StatusBuilding})
	d := comDepsDaFila(m, dir)
	avisos := m.comAvisos(&d)

	decl := queue.Declaracao{Ampliacao: &harness.Ampliacao{Tipo: harness.AmpliacaoComandoNovo, Evidencia: "forge novo"}}
	require.NoError(t, queue.CompleteDeclarando(dir, "feat-126-01", decl))
	s, err := SituacaoDaFila(dir, iniDemo, "feat-126-01")
	require.NoError(t, err)
	require.NotNil(t, s.Ampliacao)
	assert.Equal(t, harness.AmpliacaoComandoNovo, s.Ampliacao.Tipo)

	r, err := m.passadaCom(d)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat-126-01"}, r.Retidas, "comando_novo declarado só pelo Builder para a esteira")
	require.Len(t, *avisos, 1)
	assert.Equal(t, harness.AmpliacaoComandoNovo, (*avisos)[0].Tipo)

	// precisa_do_dono declarado pelo Builder para a iniciativa.
	m2 := novoMundo(t)
	dir2 := projetoComFila(t, 3, queue.QueueItem{TaskID: "feat-126-01", Status: queue.StatusBuilding})
	d2 := comDepsDaFila(m2, dir2)
	_ = m2.comAvisos(&d2)
	require.NoError(t, queue.CompleteDeclarando(dir2, "feat-126-01", queue.Declaracao{PrecisaDoDono: true}))
	r, err = m2.passadaCom(d2)
	require.NoError(t, err)
	assert.Equal(t, ParadaInformacao, r.Parada)

	// Declaração inválida é recusada e não grava nada; nova passada do Builder limpa a anterior.
	dir3 := projetoComFila(t, 3, queue.QueueItem{TaskID: "feat-126-01", Status: queue.StatusBuilding})
	require.Error(t, queue.CompleteDeclarando(dir3, "feat-126-01", queue.Declaracao{Ampliacao: &harness.Ampliacao{Tipo: "x", Evidencia: "e"}}))
	require.NoError(t, queue.CompleteDeclarando(dir3, "feat-126-01", decl))
	q, err := queue.LoadForInitiative(dir3, iniDemo)
	require.NoError(t, err)
	q.Items[0].Status = queue.StatusChangesRequested
	require.NoError(t, queue.Save(dir3, q))
	_, err = queue.Next(dir3)
	require.NoError(t, err)
	s, err = SituacaoDaFila(dir3, iniDemo, "feat-126-01")
	require.NoError(t, err)
	assert.Nil(t, s.Ampliacao)
	assert.False(t, s.PrecisaDoDono)
}

type vcsDetalhes3 struct {
	vcs.Adaptador
	det vcs.DetalhesPR
	err error
}

func (v vcsDetalhes3) DetalhesDoPR(string, int) (vcs.DetalhesPR, error) { return v.det, v.err }

func TestEnriquecerSituacaoUsaOQueOVCSEOBarramentoSabem(t *testing.T) {
	dir := workerProject(t)
	em := func(estado string) SituacaoTask { return SituacaoTask{Estado: estado, PR: 7} }

	t.Run("conflito e check vermelho do PR", func(t *testing.T) {
		ad := vcsDetalhes3{det: vcs.DetalhesPR{Conflitante: true, Checks: []vcs.CheckPR{{Nome: "a", Resultado: "SUCCESS"}, {Nome: "b", Resultado: "FAILURE"}}}}
		s, err := EnriquecerSituacao(dir, iniDemo, "feat-126-01", em(queue.StatusReviewPending), ad)
		require.NoError(t, err)
		assert.True(t, s.ConflitoDeMerge)
		assert.Equal(t, 1, s.ChecagemVermelha)
	})
	t.Run("PR verde e sem conflito", func(t *testing.T) {
		ad := vcsDetalhes3{det: vcs.DetalhesPR{Checks: []vcs.CheckPR{{Nome: "a", Resultado: "SUCCESS"}}}}
		s, err := EnriquecerSituacao(dir, iniDemo, "feat-126-01", em(queue.StatusChangesRequested), ad)
		require.NoError(t, err)
		assert.False(t, s.ConflitoDeMerge)
		assert.Zero(t, s.ChecagemVermelha)
	})
	t.Run("aprovada e mesclada não consultam o PR", func(t *testing.T) {
		ad := vcsDetalhes3{det: vcs.DetalhesPR{Conflitante: true}}
		for _, e := range []string{queue.StatusApproved, queue.StatusMerged, ""} {
			s, err := EnriquecerSituacao(dir, iniDemo, "feat-126-01", em(e), ad)
			require.NoError(t, err)
			assert.False(t, s.ConflitoDeMerge, e)
		}
	})
	t.Run("sem PR no VCS nenhum não é problema, mas não ler o PR é erro", func(t *testing.T) {
		s, err := EnriquecerSituacao(dir, iniDemo, "feat-126-01", em(queue.StatusBuilding), vcsDetalhes3{err: vcs.ErrSemPR})
		require.NoError(t, err)
		assert.False(t, s.ConflitoDeMerge)
		_, err = EnriquecerSituacao(dir, iniDemo, "feat-126-01", em(queue.StatusBuilding), vcsDetalhes3{err: assert.AnError})
		require.Error(t, err)
	})
	t.Run("jobs falhos do Builder", func(t *testing.T) {
		falha := func(id, ini string, tasks ...string) {
			j := bus.Job{
				SchemaVersion: bus.SchemaVersion, ID: id, Type: bus.TypeFeatureBuild, Priority: bus.PriorityNormal, Feature: "demo", Title: "T",
				Initiative: ini, TaskIDs: tasks, SpecPath: "sdd/discovery/" + ini + "/criteria.md",
				PR: bus.PR{Branch: "feat/" + ini, BaseBranch: "main"}, Attempt: 1, MaxReworkAttempts: 3,
			}
			now := time.Now()
			_, _, err := bus.Enqueue(dir, layout.RoleBuilder, j, now)
			require.NoError(t, err)
			e, err := bus.Claim(dir, layout.RoleBuilder, "forge-builder", bus.DefaultLeaseTTL, now)
			require.NoError(t, err)
			_, err = bus.Fail(dir, layout.RoleBuilder, e.Job.ID, "forge-builder", "falhou", now)
			require.NoError(t, err)
		}
		falha("job-a", iniDemo, "feat-126-01")
		falha("job-b", iniDemo, "feat-126-01", "feat-126-02")
		falha("job-c", iniDemo, "feat-126-02")
		falha("job-d", "99-outra", "feat-126-01")
		n, err := JobsFalhosDaTask(dir, iniDemo, "feat-126-01")
		require.NoError(t, err)
		assert.Equal(t, 2, n, "só os jobs falhos desta task nesta iniciativa")
		s, err := EnriquecerSituacao(dir, iniDemo, "feat-126-01", SituacaoTask{Estado: queue.StatusChangesRequested, Tentativa: 1}, vcsDetalhes3{err: vcs.ErrSemPR})
		require.NoError(t, err)
		assert.Equal(t, 2, s.JobsFalhos)
		assert.Equal(t, 3, s.Passadas(), "job falho conta no teto")
	})
}

// Task retida que o dono libera e que encontra uma parada na mesma passada: o laço de reabertura a respeita.
func TestLiberacaoQueEncontraParadaParaAEsteira(t *testing.T) {
	m := novoMundo(t)
	d := m.deps()
	avisos := m.comAvisos(&d)
	d.Fila = func(string, string) ([]string, error) { return []string{"feat-126-01", "feat-126-09"}, nil }
	_, err := m.passadaCom(d)
	require.NoError(t, err)
	// A task fora do plano entra no plano; a fila diz que ela está bloqueada.
	m.ondas[0] = append(m.ondas[0], Task{ID: "feat-126-09"})
	m.base.Features = append(m.base.Features, "feat-126-09-z.md")
	m.sit["feat-126-09"] = SituacaoTask{Estado: queue.StatusBlocked}
	r, err := m.passadaCom(d)
	require.NoError(t, err)
	assert.Equal(t, ParadaInformacao, r.Parada)
	require.Len(t, *avisos, 2, "um aviso de escopo e um só de informação")
	assert.Equal(t, ParadaInformacao, (*avisos)[1].Motivo)
}

// AmpliacaoReal confere o diff contra a spec da principal (leitura injetada), nunca contra a árvore.
func TestAmpliacaoRealLeAPrevisaoDaPrincipal(t *testing.T) {
	const spec = "sdd/discovery/" + iniDemo + "/features/feat-126-01-x.md"
	texto := "### Arquivos-alvo\n\n| `internal/a.go` | x |\n\n## Dependências novas\n\n`Nenhuma` (`SEG-07`).\n"
	var lidos []string
	ler := func(_, rel string) (string, bool) {
		lidos = append(lidos, rel)
		return texto, rel == spec
	}
	base := BaseDaPrincipal{Nome: "main", Features: []string{"feat-126-01-x.md"}}
	arquivos := func(c ...string) vcs.Adaptador {
		var as []vcs.ArquivoPR
		for _, x := range c {
			as = append(as, vcs.ArquivoPR{Caminho: x})
		}
		return vcsDetalhes3{det: vcs.DetalhesPR{Arquivos: as}}
	}
	run := func(ad vcs.Adaptador, sit SituacaoTask, b BaseDaPrincipal) ([]harness.Ampliacao, error) {
		return AmpliacaoReal(ad, GitReal{}, ler)("", iniDemo, "feat-126-01", sit, b)
	}

	got, err := run(arquivos("internal/a.go", spec), SituacaoTask{PR: 5}, base)
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Equal(t, []string{spec}, lidos[:1], "a spec lida é a da principal")

	got, err = run(arquivos("internal/a.go", "go.mod", "sdd/spec/adr/adr-0100-x.md"), SituacaoTask{PR: 5}, base)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{harness.AmpliacaoDependenciaNova, harness.AmpliacaoADRNaoPrevista}, tipos(got))

	_, err = run(arquivos("a"), SituacaoTask{PR: 5}, BaseDaPrincipal{Nome: "main"})
	require.Error(t, err, "sem a spec na principal não há como conferir")
	_, err = run(arquivos("a"), SituacaoTask{}, base)
	require.Error(t, err, "sem PR nem branch não há diff")
	_, err = run(vcsDetalhes3{err: assert.AnError}, SituacaoTask{PR: 5}, base)
	require.Error(t, err)
	_, err = run(arquivos("a"), SituacaoTask{Branch: "--upload-pack=x"}, base)
	require.Error(t, err, "branch insegura é recusada")
}

func TestDeteccaoEmLoteDeArquivosEPrevisao(t *testing.T) {
	alterados := []string{
		"sdd/discovery/126-demo/plan.md", "sdd/discovery/126-demo/discovery.md", "sdd/discovery/126-demo/fixes/fix-126-01-x.md",
		"go.work", "tools/setup.py", "uv.lock", "bun.lockb", "app/App.csproj",
	}
	got := DetectarAmpliacao(EntradaAmpliacao{SpecDaTask: specDemo, Alterados: alterados})
	assert.Len(t, got, len(alterados))
	for _, a := range got {
		assert.Contains(t, []string{harness.AmpliacaoCriterioAlterado, harness.AmpliacaoDependenciaNova}, a.Tipo)
	}

	assert.True(t, PrevisaoDaSpec("## Dependências novas\n\nNenhuma, exceto github.com/x/y.\n").DependenciasNovas)
	assert.True(t, PrevisaoDaSpec("## Dependências novas\n\n`Nenhuma`\n\nMas também a lib z.\n").DependenciasNovas)
	assert.False(t, PrevisaoDaSpec("## Dependências novas\n\n`Nenhuma` (`SEG-07`).\n").DependenciasNovas)
	assert.False(t, PrevisaoDaSpec("## Dependências novas\n\nNenhuma.\n").DependenciasNovas)
	assert.False(t, PrevisaoDaSpec("## Dependências novas\n\n**Nenhuma**\n").DependenciasNovas)
}
