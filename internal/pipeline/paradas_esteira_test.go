package pipeline

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// paradasMundo liga o aviso ao dono e devolve a lista do que foi avisado.
func (m *mundo) comAvisos(d *DepsEsteira) *[]notify.Parada {
	var avisados []notify.Parada
	d.Avisar = func(_ string, p notify.Parada) error {
		avisados = append(avisados, p)
		return nil
	}
	return &avisados
}

func (m *mundo) passadaCom(d DepsEsteira) (RelatorioEsteira, error) {
	m.t.Helper()
	return AvancarEsteira(context.Background(), m.dir, iniDemo, d)
}

// TestEsteiraParaEmTetoEscopoEInformacao: a quarta passada não roda, e cada pedido de informação vira
// parada com aviso ao dono, sem despachar nem juntar nada depois.
func TestEsteiraParaEmTetoEscopoEInformacao(t *testing.T) {
	t.Run("teto: três passadas sem conforme, contando job falho e checagem vermelha", func(t *testing.T) {
		casos := map[string]SituacaoTask{
			"três voltas do Reviewer":    {Estado: queue.StatusChangesRequested, Tentativa: 3},
			"job falho e checagem local": {Estado: queue.StatusChangesRequested, Tentativa: 1, JobsFalhos: 1, ChecagemVermelha: 1},
			"só job falho":               {Estado: queue.StatusQueued, JobsFalhos: 3},
			"só checagem local vermelha": {Estado: queue.StatusChangesRequested, ChecagemVermelha: 4},
		}
		for nome, sit := range casos {
			t.Run(nome, func(t *testing.T) {
				m := novoMundo(t)
				d := m.deps()
				avisos := m.comAvisos(&d)
				m.sit["feat-126-01"] = sit
				r, err := m.passadaCom(d)
				require.NoError(t, err)
				assert.Equal(t, ParadaTentativas, r.Parada, "a quarta passada não roda")
				assert.Empty(t, m.despachadas)
				require.Len(t, *avisos, 1)
				assert.Equal(t, notify.Parada{Motivo: ParadaTentativas, Iniciativa: iniDemo, Task: "feat-126-01"}, (*avisos)[0])
				// Parada aberta: outra passada só espera, não avisa de novo e não despacha.
				_, err = m.passadaCom(d)
				require.NoError(t, err)
				assert.Len(t, *avisos, 1)
				assert.Empty(t, m.despachadas)
				m.invariantes()
			})
		}
	})

	t.Run("abaixo do teto a esteira não para", func(t *testing.T) {
		m := novoMundo(t)
		d := m.deps()
		avisos := m.comAvisos(&d)
		m.sit["feat-126-01"] = SituacaoTask{Estado: queue.StatusChangesRequested, Tentativa: 1, JobsFalhos: 1}
		r, err := m.passadaCom(d)
		require.NoError(t, err)
		assert.Empty(t, r.Parada)
		assert.Empty(t, *avisos)
	})

	t.Run("informação: o dono é chamado e nada mais segue", func(t *testing.T) {
		casos := map[string]SituacaoTask{
			"precisa_do_dono":    {Estado: queue.StatusReviewPending, PrecisaDoDono: true},
			"Reviewer em duvida": {Estado: queue.StatusChangesRequested, Duvida: true},
			"conflito de merge":  {Estado: queue.StatusBuilding, ConflitoDeMerge: true},
			"task bloqueada":     {Estado: queue.StatusBlocked},
		}
		for nome, sit := range casos {
			t.Run(nome, func(t *testing.T) {
				m := novoMundo(t)
				d := m.deps()
				avisos := m.comAvisos(&d)
				m.sit["feat-126-01"] = sit
				r, err := m.passadaCom(d)
				require.NoError(t, err)
				assert.Equal(t, ParadaInformacao, r.Parada)
				require.Len(t, *avisos, 1)
				assert.Equal(t, ParadaInformacao, (*avisos)[0].Motivo)
				assert.Empty(t, m.despachadas)
				assert.Empty(t, m.vcs.mesclas)
			})
		}
	})

	t.Run("conflito de merge na junção vira parada, não erro", func(t *testing.T) {
		m := novoMundo(t)
		d := m.deps()
		d.VCS = vcsConflito{m.vcs}
		avisos := m.comAvisos(&d)
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		m.aprova("feat-126-01", 11, headTask1)
		r, err := m.passadaCom(d)
		require.NoError(t, err, "conflito é parada, não falha")
		assert.Equal(t, ParadaInformacao, r.Parada)
		require.Len(t, *avisos, 1)
		assert.Empty(t, m.marcadas, "a task não foi marcada integrada")
	})

	t.Run("outro erro de junção continua sendo erro", func(t *testing.T) {
		m := novoMundo(t)
		d := m.deps()
		d.MarcarIntegrada = func(string, string, string, int, time.Time) error { return errors.New("a fila caiu") }
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		m.aprova("feat-126-01", 11, headTask1)
		_, err = m.passadaCom(d)
		require.Error(t, err)
	})

	t.Run("a declaração do agente é dado: campo desconhecido é recusado", func(t *testing.T) {
		_, err := harness.DecodeResultadoBuild([]byte(`{"task_id":"t","branch":"b","commit":"c","arquivos_alterados":[],"criterio_atendido":true,"pode_mesclar":true}`))
		require.Error(t, err)
		_, err = harness.DecodeParecerSchema([]byte(`{"veredito":"conforme","achados":[],"resumo":"ok","merge":true}`))
		require.Error(t, err)
	})
}

type vcsConflito struct{ *vcsFalso }

func (vcsConflito) Mesclar(string, vcs.Mescla) error { return ErrConflitoDeJuncao }

// TestAmpliacaoDeEscopoVoltaAAprovacao: cada tipo de ampliação segura a task (nada é juntado) e chama o
// dono; o tipo declarado pelo agente também; só o merge do dono na principal libera.
func TestAmpliacaoDeEscopoVoltaAAprovacao(t *testing.T) {
	const spec = "sdd/discovery/" + iniDemo + "/features/feat-126-01-x.md"
	casos := []struct {
		nome, tipo string
		alterados  []string
	}{
		{"dependência nova", harness.AmpliacaoDependenciaNova, []string{"go.mod"}},
		{"critério alterado", harness.AmpliacaoCriterioAlterado, []string{"sdd/discovery/" + iniDemo + "/criteria.md"}},
		{"spec de outra feature", harness.AmpliacaoCriterioAlterado, []string{"sdd/discovery/" + iniDemo + "/features/feat-126-02-y.md"}},
		{"ADR não prevista", harness.AmpliacaoADRNaoPrevista, []string{"sdd/spec/adr/adr-0099-nova.md"}},
		{"Constituição", harness.AmpliacaoConstituicaoAlter, []string{"sdd/memory/constitution.md"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := novoMundo(t)
			d := m.deps()
			avisos := m.comAvisos(&d)
			alterados := c.alterados
			d.Ampliacao = func(_, _, _ string, _ SituacaoTask, base BaseDaPrincipal) ([]harness.Ampliacao, error) {
				prev := Previsao{}
				if len(base.Features) > 0 {
					prev = Previsao{Arquivos: alterados, DependenciasNovas: true} // o dono aprovou na principal
				}
				return DetectarAmpliacao(EntradaAmpliacao{Iniciativa: iniDemo, SpecDaTask: spec, Alterados: alterados, Previsao: prev}), nil
			}
			_, err := m.passadaCom(d)
			require.NoError(t, err)
			m.aprova("feat-126-01", 11, headTask1)
			r, err := m.passadaCom(d)
			require.NoError(t, err)
			assert.Equal(t, []string{"feat-126-01"}, r.Retidas)
			assert.Empty(t, m.vcs.mesclas, "ampliação não segue sem parar")
			assert.Empty(t, m.marcadas)
			require.Len(t, *avisos, 1)
			assert.Equal(t, notify.Parada{Motivo: ParadaEscopo, Iniciativa: iniDemo, Task: "feat-126-01", Tipo: c.tipo}, (*avisos)[0])
			est, err := LerEsteira(m.dir, iniDemo)
			require.NoError(t, err)
			assert.Equal(t, ParadaEscopo, est.Tasks["feat-126-01"].Retida)
			assert.Equal(t, c.tipo, est.Tasks["feat-126-01"].Tipo)
			assert.Empty(t, est.Parada, "a retenção é da task, não da iniciativa")

			// Sem nada novo na principal, a task continua retida e ninguém é avisado de novo.
			_, err = m.passadaCom(d)
			require.NoError(t, err)
			assert.Empty(t, m.vcs.mesclas)
			assert.Len(t, *avisos, 1)

			// O dono mescla a aprovação na principal: a task é liberada e junta.
			m.base.Features = append(m.base.Features, "feat-126-01-x.md")
			_, err = m.passadaCom(d)
			require.NoError(t, err)
			require.Len(t, m.vcs.mesclas, 1)
			assert.Equal(t, 11, m.vcs.mesclas[0].Numero)
			m.invariantes()
		})
	}

	t.Run("task fora do plano", func(t *testing.T) {
		m := novoMundo(t)
		d := m.deps()
		avisos := m.comAvisos(&d)
		d.Fila = func(string, string) ([]string, error) {
			return []string{"feat-126-01", "feat-126-09"}, nil
		}
		r, err := m.passadaCom(d)
		require.NoError(t, err)
		assert.Equal(t, []string{"feat-126-09"}, r.Retidas)
		assert.Equal(t, []string{"feat-126-01"}, m.despachadas, "o que está no plano segue")
		require.Len(t, *avisos, 1)
		assert.Equal(t, harness.AmpliacaoTaskForaDoPlano, (*avisos)[0].Tipo)
		est, err := LerEsteira(m.dir, iniDemo)
		require.NoError(t, err)
		assert.Equal(t, ParadaEscopo, est.Tasks["feat-126-09"].Retida)
		// Não duplica o aviso.
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		assert.Len(t, *avisos, 1)
	})

	t.Run("ampliação declarada pelo agente (comando novo)", func(t *testing.T) {
		m := novoMundo(t)
		d := m.deps()
		avisos := m.comAvisos(&d)
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		m.aprova("feat-126-01", 11, headTask1)
		sit := m.sit["feat-126-01"]
		sit.Ampliacao = &harness.Ampliacao{Tipo: harness.AmpliacaoComandoNovo, Evidencia: "forge novo"}
		m.sit["feat-126-01"] = sit
		r, err := m.passadaCom(d)
		require.NoError(t, err)
		assert.Equal(t, []string{"feat-126-01"}, r.Retidas)
		assert.Empty(t, m.vcs.mesclas)
		require.Len(t, *avisos, 1)
		// Depois do merge do dono a declaração já aprovada não prende de novo.
		m.base.Fixes = []string{"fix-126-07-x.md"}
		m.base.FixTasks = map[string][]string{"fix-126-07-x.md": {"feat-126-01"}}
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		require.Len(t, m.vcs.mesclas, 1)
		assert.Len(t, *avisos, 1)
	})

	t.Run("declaração com tipo desconhecido chama o dono e não junta", func(t *testing.T) {
		m := novoMundo(t)
		d := m.deps()
		_ = m.comAvisos(&d)
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		m.aprova("feat-126-01", 11, headTask1)
		sit := m.sit["feat-126-01"]
		sit.Ampliacao = &harness.Ampliacao{Tipo: "inventado", Evidencia: "x"}
		m.sit["feat-126-01"] = sit
		r, err := m.passadaCom(d)
		require.NoError(t, err)
		assert.Equal(t, ParadaInformacao, r.Parada)
		assert.Empty(t, m.vcs.mesclas)
	})

	t.Run("não conseguir conferir o escopo não é sem ampliação", func(t *testing.T) {
		m := novoMundo(t)
		d := m.deps()
		d.Ampliacao = func(_, _, _ string, _ SituacaoTask, _ BaseDaPrincipal) ([]harness.Ampliacao, error) {
			return nil, errors.New("sem rede")
		}
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		m.aprova("feat-126-01", 11, headTask1)
		_, err = m.passadaCom(d)
		require.Error(t, err)
		assert.Empty(t, m.vcs.mesclas)
	})

	t.Run("sem ampliação a task junta", func(t *testing.T) {
		m := novoMundo(t)
		d := m.deps()
		_ = m.comAvisos(&d)
		d.Ampliacao = func(_, _, _ string, _ SituacaoTask, _ BaseDaPrincipal) ([]harness.Ampliacao, error) {
			return DetectarAmpliacao(EntradaAmpliacao{SpecDaTask: "sdd/discovery/" + iniDemo + "/features/feat-126-01-x.md", Alterados: []string{"internal/pipeline/a.go", "sdd/discovery/" + iniDemo + "/features/feat-126-01-x.md"}}), nil
		}
		_, err := m.passadaCom(d)
		require.NoError(t, err)
		m.aprova("feat-126-01", 11, headTask1)
		_, err = m.passadaCom(d)
		require.NoError(t, err)
		assert.Len(t, m.vcs.mesclas, 1)
	})
}

// TestFixEsperaMergeSemPararIndependentes: correção de task integrada é fix; segura só a task e as
// dependentes até o merge do dono, e a independente segue.
func TestFixEsperaMergeSemPararIndependentes(t *testing.T) {
	m := novoMundo(t)
	m.ondas = [][]Task{
		{{ID: "feat-126-01"}},
		{{ID: "feat-126-02", DependsOn: []string{"feat-126-01"}}, {ID: "feat-126-03"}},
		{{ID: "feat-126-04", DependsOn: []string{"feat-126-02"}}, {ID: "feat-126-05", DependsOn: []string{"feat-126-03"}}},
	}
	d := m.deps()
	avisos := m.comAvisos(&d)

	_, err := m.passadaCom(d)
	require.NoError(t, err)
	m.aprova("feat-126-01", 11, headTask1)
	_, err = m.passadaCom(d)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat-126-01", "feat-126-02", "feat-126-03"}, m.despachadas)

	// O 01, já integrado, volta ao trabalho: é fix.
	m.sit["feat-126-01"] = SituacaoTask{Estado: queue.StatusChangesRequested, Tentativa: 1}
	m.aprova("feat-126-02", 12, headTask2)
	m.aprova("feat-126-03", 13, "3333333333333333333333333333333333333333")
	r, err := m.passadaCom(d)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat-126-01"}, r.Retidas)
	assert.Empty(t, r.Parada, "uma task independente não para")
	est, err := LerEsteira(m.dir, iniDemo)
	require.NoError(t, err)
	assert.Equal(t, RetidaPorFix, est.Tasks["feat-126-01"].Retida)
	assert.Equal(t, "integrada", est.Tasks["feat-126-01"].Estado)
	numeros := map[int]bool{}
	for _, me := range m.vcs.mesclas {
		numeros[me.Numero] = true
	}
	assert.True(t, numeros[13], "a independente do fix junta")
	assert.False(t, numeros[12], "a dependente do fix não segue antes do merge")
	assert.Equal(t, []string{"feat-126-01", "feat-126-03"}, m.marcadas)
	require.Len(t, *avisos, 1)
	assert.Equal(t, notify.Parada{Motivo: RetidaPorFix, Iniciativa: iniDemo, Task: "feat-126-01"}, (*avisos)[0])

	// A neta da independente já pode começar; a neta da dependente não.
	assert.Contains(t, m.despachadas, "feat-126-05")
	assert.NotContains(t, m.despachadas, "feat-126-04")

	// Sem merge do dono nada muda e ninguém é avisado de novo.
	_, err = m.passadaCom(d)
	require.NoError(t, err)
	assert.False(t, func() bool {
		for _, me := range m.vcs.mesclas {
			if me.Numero == 12 {
				return true
			}
		}
		return false
	}())
	assert.Len(t, *avisos, 1)

	// O dono mescla o fix na principal; a task volta a ser integrada e a dependente segue.
	m.base.Fixes = []string{"fix-126-01-corrige.md"}
	m.base.FixTasks = map[string][]string{"fix-126-01-corrige.md": {"feat-126-01"}}
	m.sit["feat-126-01"] = SituacaoTask{Estado: queue.StatusMerged}
	_, err = m.passadaCom(d)
	require.NoError(t, err)
	est, err = LerEsteira(m.dir, iniDemo)
	require.NoError(t, err)
	assert.Empty(t, est.Tasks["feat-126-01"].Retida)
	numeros = map[int]bool{}
	for _, me := range m.vcs.mesclas {
		numeros[me.Numero] = true
	}
	assert.True(t, numeros[12], "depois do merge do fix a dependente junta")
	assert.Contains(t, m.despachadas, "feat-126-04")
	m.invariantes()
}

// Retrabalho não é fix: a task ainda não integrada que volta com violação continua dentro do teto,
// sem retenção e sem aviso.
func TestRetrabalhoDentroDoTetoNaoPedeAprovacao(t *testing.T) {
	m := novoMundo(t)
	d := m.deps()
	avisos := m.comAvisos(&d)
	m.sit["feat-126-01"] = SituacaoTask{Estado: queue.StatusChangesRequested, Tentativa: 2}
	r, err := m.passadaCom(d)
	require.NoError(t, err)
	assert.Empty(t, r.Retidas)
	assert.Empty(t, r.Parada)
	assert.Empty(t, *avisos)
	assert.Equal(t, SemParada, retencaoDaCorrecao(false, false))
	assert.Equal(t, RetidaPorFix, retencaoDaCorrecao(true, false))
	assert.Equal(t, RetidaPorFix, retencaoDaCorrecao(true, true))
	assert.Equal(t, ParadaEscopo, retencaoDaCorrecao(false, true))
}
