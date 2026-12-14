package pipeline

import (
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/workspace"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const specDemo = "sdd/discovery/126-demo/features/feat-126-09-x.md"

func tipos(as []harness.Ampliacao) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.Tipo)
	}
	return out
}

func TestDetectarAmpliacaoCadaTipoEOQueEPrevisto(t *testing.T) {
	casos := []struct {
		nome      string
		alterados []string
		previsao  Previsao
		quer      []string
	}{
		{"código previsto", []string{"internal/pipeline/a.go", "docs/x.md"}, Previsao{}, nil},
		{"diff vazio", nil, Previsao{}, nil},
		{"a própria spec é prevista", []string{specDemo}, Previsao{}, nil},
		{"manifesto sem previsão", []string{"go.mod", "go.sum"}, Previsao{}, []string{harness.AmpliacaoDependenciaNova, harness.AmpliacaoDependenciaNova}},
		{"manifesto aninhado", []string{"web/package.json"}, Previsao{}, []string{harness.AmpliacaoDependenciaNova}},
		{"requirements com sufixo", []string{"req/requirements-dev.txt"}, Previsao{}, []string{harness.AmpliacaoDependenciaNova}},
		{"manifesto com dependência declarada", []string{"go.mod"}, Previsao{DependenciasNovas: true}, nil},
		{"manifesto listado em arquivos-alvo não basta", []string{"go.mod"}, Previsao{Arquivos: []string{"go.mod"}}, []string{harness.AmpliacaoDependenciaNova}},
		{"spec de outra feature", []string{"sdd/discovery/126-demo/features/feat-126-10-y.md"}, Previsao{}, []string{harness.AmpliacaoCriterioAlterado}},
		{"spec de outra feature prevista", []string{"sdd/discovery/126-demo/features/feat-126-10-y.md"}, Previsao{Arquivos: []string{"sdd/discovery/126-demo/features/feat-126-10-y.md"}}, nil},
		{"criteria", []string{"sdd/discovery/126-demo/criteria.md"}, Previsao{}, []string{harness.AmpliacaoCriterioAlterado}},
		{"ADR", []string{"sdd/spec/adr/adr-0099-x.md"}, Previsao{}, []string{harness.AmpliacaoADRNaoPrevista}},
		{"ADR prevista", []string{"sdd/spec/adr/adr-0099-x.md"}, Previsao{Arquivos: []string{"sdd/spec/adr/adr-0099-x.md"}}, nil},
		{"Constituição", []string{"sdd/memory/constitution.md"}, Previsao{}, []string{harness.AmpliacaoConstituicaoAlter}},
		{"caixa e barra invertida não escondem", []string{"SDD\\Memory\\Constitution.md", "GO.MOD"}, Previsao{}, []string{harness.AmpliacaoConstituicaoAlter, harness.AmpliacaoDependenciaNova}},
		{"repetido conta uma vez", []string{"go.mod", "./go.mod"}, Previsao{}, []string{harness.AmpliacaoDependenciaNova}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got := DetectarAmpliacao(EntradaAmpliacao{Iniciativa: "126-demo", SpecDaTask: specDemo, Alterados: c.alterados, Previsao: c.previsao})
			assert.ElementsMatch(t, c.quer, tipos(got))
			for _, a := range got {
				assert.NoError(t, harness.ValidarAmpliacao("t", &a))
			}
		})
	}
}

func TestForaDoPlanoEPrevisaoDaSpec(t *testing.T) {
	ondas := [][]Task{{{ID: "feat-126-01"}}, {{ID: "feat-126-02"}}}
	assert.Equal(t, []string{"feat-126-09"}, ForaDoPlano([]string{"feat-126-02", "feat-126-09", "", "feat-126-01"}, ondas))
	assert.Empty(t, ForaDoPlano([]string{"feat-126-01"}, ondas))
	assert.Empty(t, ForaDoPlano(nil, ondas))

	spec := "# t\n\n### Arquivos-alvo\n\n| Arquivo | Mudança |\n|---|---|\n| `internal/a.go` | x |\n| `internal/b_test.go` (novo) | y |\n| texto sem caminho `palavra` | z |\n\n### Regras\n\n| `fora/da/secao.go` | w |\n\n## Dependências novas\n\n`Nenhuma` (`SEG-07`).\n"
	p := PrevisaoDaSpec(spec)
	assert.Equal(t, []string{"internal/a.go", "internal/b_test.go"}, p.Arquivos, "só caminhos entre crases na primeira célula e dentro da seção")
	assert.False(t, p.DependenciasNovas)

	p = PrevisaoDaSpec("## Dependências novas\n\ngithub.com/x/y v1.2.3 (SEG-07)\n")
	assert.True(t, p.DependenciasNovas)
	p = PrevisaoDaSpec("sem a seção nenhuma")
	assert.False(t, p.DependenciasNovas)
	assert.Empty(t, p.Arquivos)
}

func TestSituacaoDaFilaLeOsCamposTipadosDoParecer(t *testing.T) {
	amp := &harness.Ampliacao{Tipo: harness.AmpliacaoComandoNovo, Evidencia: "flag nova"}
	dir := projetoComFila(t, 3,
		queue.QueueItem{TaskID: "feat-126-01", Status: queue.StatusChangesRequested, GovernanceVerdict: &harness.Parecer{Veredito: harness.VereditoDuvida, Ponto: harness.PontoEntrega, PrecisaDoDono: true, Ampliacao: amp}},
		queue.QueueItem{TaskID: "feat-126-02", Status: queue.StatusChangesRequested, GovernanceVerdict: &harness.Parecer{Veredito: harness.VereditoDuvida, Ponto: harness.PontoSpec}},
		queue.QueueItem{TaskID: "feat-126-03", Status: queue.StatusMerged, GovernanceVerdict: &harness.Parecer{Veredito: harness.VereditoDuvida, Ponto: harness.PontoEntrega, PrecisaDoDono: true}},
	)
	s, err := SituacaoDaFila(dir, iniDemo, "feat-126-01")
	require.NoError(t, err)
	assert.True(t, s.Duvida)
	assert.True(t, s.PrecisaDoDono)
	assert.Equal(t, amp, s.Ampliacao)

	s, err = SituacaoDaFila(dir, iniDemo, "feat-126-02")
	require.NoError(t, err)
	assert.False(t, s.Duvida, "dúvida da spec não é da entrega")

	s, err = SituacaoDaFila(dir, iniDemo, "feat-126-03")
	require.NoError(t, err)
	assert.False(t, s.Duvida)
	assert.False(t, s.PrecisaDoDono, "task já mesclada não chama o dono")

	ids, err := FilaDaIniciativa(dir, iniDemo)
	require.NoError(t, err)
	assert.Equal(t, []string{"feat-126-01", "feat-126-02", "feat-126-03"}, ids)
}

func TestEstadoDaEsteiraRecusaRetencaoInvalida(t *testing.T) {
	m := novoMundo(t)
	_, err := m.passada()
	require.NoError(t, err)
	est, err := LerEsteira(m.dir, iniDemo)
	require.NoError(t, err)
	for nome, mut := range map[string]func(*TaskDaEsteira){
		"retenção":      func(x *TaskDaEsteira) { x.Retida = "tudo" },
		"tipo":          func(x *TaskDaEsteira) { x.Tipo = "inventado" },
		"liberada":      func(x *TaskDaEsteira) { x.Liberada = "inventado" },
		"vistos demais": func(x *TaskDaEsteira) { x.Vistos = make([]string, maxVistosDaEsteira+1) },
	} {
		t.Run(nome, func(t *testing.T) {
			e := *est
			e.Tasks = map[string]TaskDaEsteira{"feat-126-01": {Estado: estadoTaskPendente}}
			x := e.Tasks["feat-126-01"]
			mut(&x)
			e.Tasks["feat-126-01"] = x
			assert.Error(t, e.validar(iniDemo))
		})
	}
	e := *est
	e.Tasks = map[string]TaskDaEsteira{"feat-126-01": {Estado: estadoTaskPendente, Retida: RetidaPorFix, Liberada: RetidaPorFix, Tipo: harness.AmpliacaoComandoNovo, Vistos: []string{"a.md"}, Spec: "abc"}}
	assert.NoError(t, e.validar(iniDemo))
}

// A lista de manifestos é a de workspace.Manifestos() (feat-130-04, DUP-01): cada padrão, inclusive
// os por extensão (*.csproj e o novo *.sln), vira ampliação sem `Dependências novas`.
func TestAmpliacaoReconheceManifestoPorExtensao(t *testing.T) {
	var alterados []string
	for _, m := range workspace.Manifestos() {
		nome := strings.ReplaceAll(m.Padrao, "*", "App")
		alterados = append(alterados, "src/"+strings.ToUpper(nome[:1])+nome[1:])
	}
	assert.Contains(t, alterados, "src/App.csproj")
	assert.Contains(t, alterados, "src/App.sln")
	got := DetectarAmpliacao(EntradaAmpliacao{SpecDaTask: specDemo, Alterados: alterados})
	require.Len(t, got, len(alterados))
	for _, a := range got {
		assert.Equal(t, harness.AmpliacaoDependenciaNova, a.Tipo, a.Evidencia)
	}
	assert.Empty(t, DetectarAmpliacao(EntradaAmpliacao{SpecDaTask: specDemo, Alterados: alterados, Previsao: Previsao{DependenciasNovas: true}}))

	// negativo: fonte .NET, cópia de manifesto e arquivo dentro de pasta com nome de manifesto
	for _, p := range []string{"src/App.cs", "Loja.sln.bak", "src/App.csproj/leia.md", "requirements.in.txt"} {
		assert.False(t, EhManifestoDeDependencia(p), p)
	}
}
