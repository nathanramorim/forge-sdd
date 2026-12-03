package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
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
	shaPrincipal  = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	shaPrincipal2 = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	headTask1     = "1111111111111111111111111111111111111111"
	headTask2     = "2222222222222222222222222222222222222222"
)

var momento = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)

// mundo é o ambiente falso da esteira: principal, fila, git e VCS em memória (TST-04).
type mundo struct {
	t           *testing.T
	dir         string
	base        BaseDaPrincipal
	ondas       [][]Task
	sit         map[string]SituacaoTask
	despachadas []string
	marcadas    []string
	falhaMarcar bool
	wip         ResultadoWIP
	wipErro     error
	teto        int
	git         *gitFalso
	vcs         *vcsFalso
	chamadas    int
}

func baseDeEsteira() BaseDaPrincipal {
	return BaseDaPrincipal{
		SHA: shaPrincipal, Nome: "main", Aprovada: true,
		Modos: vcs.Modos{VCS: "github", RevisaoHumana: vcs.RevisaoNoFim, InicioAutomatico: vcs.InicioLocal, WIPHumano: 3},
	}
}

func novoMundo(t *testing.T) *mundo {
	t.Helper()
	g := novoGitFalso(shaPrincipal)
	v := &vcsFalso{t: t, git: g, porPR: map[int]vcs.DetalhesPR{}, abertos: map[string]*vcs.PR{}}
	return &mundo{
		t: t, dir: t.TempDir(), base: baseDeEsteira(), teto: 3, git: g, vcs: v,
		sit: map[string]SituacaoTask{},
		ondas: [][]Task{
			{{ID: "feat-126-01"}},
			{{ID: "feat-126-02", DependsOn: []string{"feat-126-01"}}},
		},
	}
}

func (m *mundo) deps() DepsEsteira {
	return DepsEsteira{
		Now:       func() time.Time { return momento },
		Principal: func(string, string) (BaseDaPrincipal, error) { m.chamadas++; return m.base, nil },
		Plano:     func(string, string, BaseDaPrincipal) ([][]Task, error) { return m.ondas, nil },
		Situacao:  func(_, _, id string) (SituacaoTask, error) { return m.sit[id], nil },
		Despachar: func(_, _, id string) error {
			m.despachadas = append(m.despachadas, id)
			m.sit[id] = SituacaoTask{Estado: "queued"}
			return nil
		},
		MarcarIntegrada: func(_, _, id string, _ int, _ time.Time) error {
			if m.falhaMarcar {
				return errors.New("a fila caiu")
			}
			m.marcadas = append(m.marcadas, id)
			return nil
		},
		WIP:  func(context.Context, string) (ResultadoWIP, error) { return m.wip, m.wipErro },
		Teto: func(string) (int, error) { return m.teto, nil },
		Git:  m.git,
		VCS:  m.vcs,
	}
}

func (m *mundo) passada() (RelatorioEsteira, error) {
	m.t.Helper()
	return AvancarEsteira(context.Background(), m.dir, iniDemo, m.deps())
}

// aprova faz o Reviewer ter dado `conforme` ao HEAD do PR da task, que tem a integração como base.
func (m *mundo) aprova(id string, pr int, head string) {
	integ, _ := BranchDeIntegracao(iniDemo)
	m.sit[id] = SituacaoTask{Estado: "approved", PR: pr, HeadSHA: head}
	m.vcs.porPR[pr] = vcs.DetalhesPR{HeadSHA: head, Base: integ, Branch: "feat/" + strings.TrimPrefix(id, "feat-"), Estado: vcs.EstadoAberto}
}

// invariantes vale em qualquer teste da esteira: nada mescla na principal, nem em método diferente de merge.
func (m *mundo) invariantes() {
	m.t.Helper()
	integ, _ := BranchDeIntegracao(iniDemo)
	for _, me := range m.vcs.mesclas {
		assert.Equal(m.t, vcs.MetodoMerge, me.Metodo, "só commit de merge")
		d, ok := m.vcs.porPR[me.Numero]
		require.True(m.t, ok, "mescla de PR desconhecido #%d", me.Numero)
		assert.Equal(m.t, integ, d.Base, "o destino de toda mescla é a integração, nunca a principal")
		assert.NotEqual(m.t, "main", d.Base)
	}
	for _, e := range m.git.escritas {
		destino := strings.SplitN(strings.TrimPrefix(e, "criar "), "<-", 2)[0]
		assert.Equal(m.t, integ, destino, "git só escreve na integração: %s", e)
	}
	for _, p := range m.git.publicados {
		assert.Equal(m.t, integ, p)
	}
	for _, c := range m.vcs.criados {
		assert.Equal(m.t, "main", c.Base, "o PR final tem a principal como base")
		assert.Equal(m.t, integ, c.Branch)
	}
}

// TestEsteiraFluidaDuasOndasAtePRFinal: duas ondas, sem nenhuma pergunta, até o PR final em draft; nenhuma
// chamada de mescla tem a principal como destino (executor e VCS falsos).
func TestEsteiraFluidaDuasOndasAtePRFinal(t *testing.T) {
	m := novoMundo(t)
	integ, _ := BranchDeIntegracao(iniDemo)

	r, err := m.passada()
	require.NoError(t, err)
	assert.Equal(t, FaseConstruindo, r.Fase)
	assert.Equal(t, []string{"feat-126-01"}, m.despachadas, "a onda 0 começa sozinha; a dependente espera")
	assert.Equal(t, []string{"criar " + integ}, m.git.escritas)
	assert.Equal(t, []string{integ}, m.git.publicados)

	m.aprova("feat-126-01", 11, headTask1)
	r, err = m.passada()
	require.NoError(t, err)
	require.Len(t, m.vcs.mesclas, 1)
	assert.Equal(t, vcs.Mescla{Numero: 11, Metodo: vcs.MetodoMerge, HeadSHA: headTask1}, m.vcs.mesclas[0])
	assert.Equal(t, []string{"feat-126-01"}, m.marcadas, "a fila marca mesclada na integração")
	assert.Equal(t, []string{"feat-126-01", "feat-126-02"}, m.despachadas, "fechou a onda 0, a onda 1 começa na mesma passada, sem [Continuar]")
	est, err := LerEsteira(m.dir, iniDemo)
	require.NoError(t, err)
	assert.Equal(t, 1, est.Onda)
	assert.Equal(t, shaPrincipal, est.Aprovacao, "o commit da principal em que a aprovação foi lida")

	// A principal anda entre as passadas: ela entra na integração por merge, no fim.
	m.base.SHA = shaPrincipal2
	m.git.refs["refs/heads/main"] = shaPrincipal2
	m.aprova("feat-126-02", 12, headTask2)
	r, err = m.passada()
	require.NoError(t, err)
	assert.Equal(t, FaseAguardandoMerge, r.Fase)
	require.Len(t, m.vcs.mesclas, 2)
	assert.Contains(t, m.git.escritas, integ+"<-"+shaPrincipal2, "a principal entra na integração (a integração é o destino)")
	require.Len(t, m.vcs.criados, 1)
	assert.Equal(t, "main", m.vcs.criados[0].Base)
	assert.Equal(t, integ, m.vcs.criados[0].Branch)
	est, err = LerEsteira(m.dir, iniDemo)
	require.NoError(t, err)
	assert.Equal(t, FaseAguardandoMerge, est.Fase)
	assert.Equal(t, 901, est.PRFinal)
	assert.Equal(t, headTask2, est.Tasks["feat-126-02"].HeadSHA)

	// Já entregue ao dono: outra passada não abre PR, não mescla, não despacha.
	feitos := len(m.despachadas)
	_, err = m.passada()
	require.NoError(t, err)
	assert.Len(t, m.vcs.criados, 1)
	assert.Len(t, m.vcs.mesclas, 2)
	assert.Len(t, m.despachadas, feitos)
	m.invariantes()
}

// TestEsteiraSemVCSDeixaABranchProntaParaOMergeLocal: com VCS nenhum não há PR e nada vai à rede.
func TestEsteiraSemVCSDeixaABranchProntaParaOMergeLocal(t *testing.T) {
	m := novoMundo(t)
	m.base.Modos.VCS = "nenhum"
	m.ondas = [][]Task{{{ID: "feat-126-01"}}}
	d := m.deps()
	d.VCS = vcsNenhumFalso{}
	_, err := AvancarEsteira(context.Background(), m.dir, iniDemo, d)
	require.NoError(t, err)
	m.sit["feat-126-01"] = SituacaoTask{Estado: "approved", HeadSHA: headTask1, Branch: "feat/126-01-a"}
	m.git.refs["refs/heads/feat/126-01-a"] = headTask1
	r, err := AvancarEsteira(context.Background(), m.dir, iniDemo, d)
	require.NoError(t, err)
	assert.Equal(t, FaseAguardandoMerge, r.Fase)
	assert.Empty(t, m.git.publicados, "sem remoto não há o que publicar")
	assert.Equal(t, []string{"criar feat/126-demo-integracao", "feat/126-demo-integracao<-" + headTask1}, m.git.escritas)
}

type vcsNenhumFalso struct{ vcs.Adaptador }

func (vcsNenhumFalso) Nome() string { return "nenhum" }

// ---- TestCondutorExigeAprovacaoEModos (a principal é lida de verdade) ---------------------------

func constituicaoNoFim(revisao, inicio string) string {
	return "## Ferramentas e Integrações\n| Campo | Valor |\n|---|---|\n| VCS / Work Item System | github |\n| Modo do atestado | local |\n" +
		"| Modo de revisão humana | " + revisao + " |\n| WIP humano | 3 |\n| Módulos permitidos | nenhum |\n" +
		"| Início automático do Builder | " + inicio + " |\n"
}

const statusAprovado = "# Status\n\nAprovação da spec: aprovada (vale com o merge deste PR pelo dono)\n"
const statusPendente = "# Status\n\nAprovação da spec: pendente\n"

// projetoDaEsteira publica na principal a Constituição e o status.md pedidos, e devolve o dir.
func projetoDaEsteira(t *testing.T, revisao, inicio, status string) string {
	t.Helper()
	dir := t.TempDir()
	testutil.ComitaNaPrincipal(t, dir, "sdd/memory/constitution.md", constituicaoNoFim(revisao, inicio), true)
	testutil.ComitaNaPrincipal(t, dir, "sdd/discovery/"+iniDemo+"/features/feat-126-01-a.md", "# a\n", true)
	if status != "" {
		testutil.ComitaNaPrincipal(t, dir, "sdd/discovery/"+iniDemo+"/status.md", status, true)
	}
	return dir
}

func depsComPrincipalReal(m *mundo) DepsEsteira {
	d := m.deps()
	d.Principal = LerBaseDaPrincipal
	return d
}

// TestCondutorExigeAprovacaoEModos: a esteira só avança com a aprovação e os dois valores de modo lidos da
// principal. Valores só na árvore de trabalho, um valor só ou aprovação só na árvore não liberam nada, e a
// recusa não escreve estado, não cria branch, não despacha e não chama o VCS (TST-03).
func TestCondutorExigeAprovacaoEModos(t *testing.T) {
	casos := []struct {
		nome            string
		revisao, inicio string
		status          string
		arvoreRevisao   string // o que a árvore de trabalho diz (não vale)
		arvoreInicio    string
		arvoreStatus    string
		quer            error
	}{
		{"principal com-humano, árvore no-fim", "com-humano", "desligado", statusAprovado, "no-fim", "local", statusAprovado, ErrEsteiraSemModos},
		{"só no-fim, sem local", "no-fim", "desligado", statusAprovado, "no-fim", "local", statusAprovado, ErrEsteiraSemModos},
		{"só local, sem no-fim", "com-humano", "local", statusAprovado, "no-fim", "local", statusAprovado, ErrEsteiraSemModos},
		{"sem-humano com local", "sem-humano", "local", statusAprovado, "no-fim", "local", statusAprovado, ErrEsteiraSemModos},
		{"sem aprovação na principal, só na árvore", "no-fim", "local", statusPendente, "no-fim", "local", statusAprovado, ErrEsteiraSemAprovacao},
		{"sem status.md na principal", "no-fim", "local", "", "no-fim", "local", statusAprovado, ErrEsteiraSemAprovacao},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			m := novoMundo(t)
			dir := projetoDaEsteira(t, c.revisao, c.inicio, c.status)
			// A árvore de trabalho diz o contrário: ela é escrita pelo agente e nunca vale.
			testutil.WriteFile(t, dir, "sdd/memory/constitution.md", constituicaoNoFim(c.arvoreRevisao, c.arvoreInicio))
			testutil.WriteFile(t, dir, "sdd/discovery/"+iniDemo+"/status.md", c.arvoreStatus)
			m.dir = dir
			_, err := AvancarEsteira(context.Background(), dir, iniDemo, depsComPrincipalReal(m))
			require.ErrorIs(t, err, c.quer)
			assert.Empty(t, m.despachadas)
			assert.Empty(t, m.git.escritas)
			assert.Empty(t, m.vcs.criados)
			assert.Empty(t, m.vcs.mesclas)
			_, serr := os.Stat(filepath.Join(dir, ".forge", "runtime", "esteira", iniDemo+".json"))
			assert.True(t, errors.Is(serr, os.ErrNotExist), "nenhum estado é gravado quando não avança")
		})
	}

	t.Run("com os dois valores e a aprovação na principal, avança", func(t *testing.T) {
		m := novoMundo(t)
		dir := projetoDaEsteira(t, "no-fim", "local", statusAprovado)
		m.dir = dir
		m.ondas = [][]Task{{{ID: "feat-126-01"}}}
		r, err := AvancarEsteira(context.Background(), dir, iniDemo, depsComPrincipalReal(m))
		require.NoError(t, err)
		assert.Equal(t, FaseConstruindo, r.Fase)
		assert.Equal(t, []string{"feat-126-01"}, m.despachadas)
		est, err := LerEsteira(dir, iniDemo)
		require.NoError(t, err)
		assert.Len(t, est.Aprovacao, 40, "guarda o commit real da principal")
	})
}

// TestCondutorLeAIntegracaoDaPrincipalNaOrdemDoID: o lote anda na ordem numérica do ID (99 antes de 126).
func TestOrdemDasIniciativasEhNumerica(t *testing.T) {
	assert.Equal(t, []string{"7-a", "99-z", "126-b", "126-c"}, OrdemDasIniciativas([]string{"126-c", "99-z", "126-b", "7-a"}))
}

func TestAvancarTodasPulaSemModosEContinuaNasOutras(t *testing.T) {
	m := novoMundo(t)
	dir := t.TempDir()
	for _, id := range []string{"99-velha", "126-demo"} {
		testutil.WriteFile(t, dir, "sdd/discovery/"+id+"/x.md", "x")
	}
	m.dir = dir
	var ordem []string
	d := m.deps()
	d.Principal = func(_, ini string) (BaseDaPrincipal, error) {
		ordem = append(ordem, ini)
		b := baseDeEsteira()
		if ini == "99-velha" {
			b.Modos.RevisaoHumana = vcs.RevisaoComHumano
		}
		return b, nil
	}
	rels, avisos := AvancarTodas(context.Background(), dir, d)
	assert.Equal(t, []string{"99-velha", "126-demo"}, ordem, "na ordem do ID")
	assert.Empty(t, avisos, "sem os dois valores é o caso normal, não um aviso")
	require.Len(t, rels, 1)
	assert.Equal(t, "126-demo", rels[0].Iniciativa)
}

// ---- TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido -----------------------------------------

func caminhoDoEstado126(m *mundo) string {
	return filepath.Join(m.dir, ".forge", "runtime", "esteira", iniDemo+".json")
}

// TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido: depois de uma queda no meio da junção, a passada seguinte
// retoma sem mesclar duas vezes; estado com campo desconhecido ou fora do enum não avança (TST-03).
func TestEsteiraRetomaDoDiscoERecusaEstadoCorrompido(t *testing.T) {
	t.Run("retoma depois de cair no meio da junção sem mesclar duas vezes", func(t *testing.T) {
		m := novoMundo(t)
		m.ondas = [][]Task{{{ID: "feat-126-01"}}}
		_, err := m.passada()
		require.NoError(t, err)
		m.aprova("feat-126-01", 11, headTask1)
		m.falhaMarcar = true
		_, err = m.passada()
		require.Error(t, err, "a fila caiu depois do merge")
		require.Len(t, m.vcs.mesclas, 1)
		est, err := LerEsteira(m.dir, iniDemo)
		require.NoError(t, err)
		assert.Equal(t, estadoTaskJuntando, est.Tasks["feat-126-01"].Estado, "o disco lembra que a junção começou")

		m.falhaMarcar = false
		novo := *m // outro processo, mesmo disco, mesmo remoto
		r, err := novo.passada()
		require.NoError(t, err)
		assert.Len(t, m.vcs.mesclas, 1, "a task não é mesclada duas vezes")
		assert.Equal(t, []string{"feat-126-01"}, novo.marcadas)
		assert.Equal(t, FaseAguardandoMerge, r.Fase)
		est, err = LerEsteira(m.dir, iniDemo)
		require.NoError(t, err)
		assert.Equal(t, estadoTaskIntegrada, est.Tasks["feat-126-01"].Estado)
		m.invariantes()
	})

	validoBase := func(m *mundo) map[string]any {
		integ, _ := BranchDeIntegracao(iniDemo)
		return map[string]any{
			"schema": 1, "iniciativa": iniDemo, "fase": "construindo", "onda": 0, "aprovacao": shaPrincipal,
			"integracao": integ, "tasks": map[string]any{"feat-126-01": map[string]any{"estado": "despachada"}},
		}
	}
	mexe := func(f func(map[string]any)) func(map[string]any) []byte {
		return func(e map[string]any) []byte {
			f(e)
			b, _ := json.Marshal(e)
			return b
		}
	}
	corrompidos := map[string]func(map[string]any) []byte{
		"campo desconhecido":         mexe(func(e map[string]any) { e["extra"] = 1 }),
		"campo desconhecido na task": mexe(func(e map[string]any) { e["tasks"].(map[string]any)["feat-126-01"].(map[string]any)["x"] = 1 }),
		"fase desconhecida":          mexe(func(e map[string]any) { e["fase"] = "entregue-sem-dono" }),
		"parada desconhecida":        mexe(func(e map[string]any) { e["parada"] = "tanto-faz" }),
		"schema desconhecido":        mexe(func(e map[string]any) { e["schema"] = 2 }),
		"iniciativa de outra":        mexe(func(e map[string]any) { e["iniciativa"] = "127-outra" }),
		"integração na principal":    mexe(func(e map[string]any) { e["integracao"] = "main" }),
		"integração de outra":        mexe(func(e map[string]any) { e["integracao"] = "feat/127-outra-integracao" }),
		"aprovação sem commit":       mexe(func(e map[string]any) { e["aprovacao"] = "latest" }),
		"onda negativa":              mexe(func(e map[string]any) { e["onda"] = -1 }),
		"task com id inválido":       mexe(func(e map[string]any) { e["tasks"] = map[string]any{"../x": map[string]any{"estado": "pendente"}} }),
		"task com estado inválido":   mexe(func(e map[string]any) { e["tasks"] = map[string]any{"feat-126-01": map[string]any{"estado": "feita"}} }),
		"junção sem HEAD": mexe(func(e map[string]any) {
			e["tasks"] = map[string]any{"feat-126-01": map[string]any{"estado": "juntando"}}
		}),
		"tasks nulo":     mexe(func(e map[string]any) { e["tasks"] = nil }),
		"JSON quebrado":  func(map[string]any) []byte { return []byte("{") },
		"conteúdo extra": func(e map[string]any) []byte { b, _ := json.Marshal(e); return append(b, []byte(`{"x":1}`)...) },
		"vazio":          func(map[string]any) []byte { return nil },
		"grande demais": func(map[string]any) []byte {
			return []byte(`{"schema":1,"x":"` + strings.Repeat("a", maxEstadoEsteira) + `"}`)
		},
	}
	for nome, monta := range corrompidos {
		t.Run("recusa: "+nome, func(t *testing.T) {
			m := novoMundo(t)
			caminho := caminhoDoEstado126(m)
			require.NoError(t, os.MkdirAll(filepath.Dir(caminho), 0o755))
			conteudo := monta(validoBase(m))
			require.NoError(t, os.WriteFile(caminho, conteudo, 0o600))
			_, err := m.passada()
			require.ErrorIs(t, err, ErrEstadoEsteira)
			assert.Empty(t, m.despachadas)
			assert.Empty(t, m.vcs.mesclas)
			assert.Empty(t, m.git.escritas)
			depois, _ := os.ReadFile(caminho)
			assert.Equal(t, string(conteudo), string(depois), "o estado ruim não é reescrito")
		})
	}

	t.Run("o estado válido é aceito", func(t *testing.T) {
		m := novoMundo(t)
		caminho := caminhoDoEstado126(m)
		require.NoError(t, os.MkdirAll(filepath.Dir(caminho), 0o755))
		b, _ := json.Marshal(validoBase(m))
		require.NoError(t, os.WriteFile(caminho, b, 0o600))
		_, err := m.passada()
		require.NoError(t, err)
	})

	t.Run("link simbólico no lugar do estado é recusado", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("link simbólico exige privilégio no Windows")
		}
		m := novoMundo(t)
		caminho := caminhoDoEstado126(m)
		require.NoError(t, os.MkdirAll(filepath.Dir(caminho), 0o755))
		alvo := filepath.Join(t.TempDir(), "alvo.json")
		b, _ := json.Marshal(validoBase(m))
		require.NoError(t, os.WriteFile(alvo, b, 0o600))
		require.NoError(t, os.Symlink(alvo, caminho))
		_, err := m.passada()
		require.ErrorIs(t, err, ErrEstadoEsteira)
		assert.Empty(t, m.despachadas)
	})
}

// ---- TestInicioAutomatico* --------------------------------------------------------------------

func TestDecidirInicioRecusaCadaCondicao(t *testing.T) {
	ok := EntradaInicio{
		Modos: baseDeEsteira().Modos, AprovadaNaPrincipal: true, DependenciasNaIntegracao: true,
		WIP: ResultadoWIP{Lida: true}, Tentativas: 0, Teto: 3,
	}
	pode, motivo := DecidirInicio(ok)
	require.True(t, pode, motivo)
	casos := map[string]func(*EntradaInicio){
		"sem no-fim":           func(e *EntradaInicio) { e.Modos.RevisaoHumana = vcs.RevisaoComHumano },
		"sem local":            func(e *EntradaInicio) { e.Modos.InicioAutomatico = vcs.InicioDesligado },
		"sem aprovação":        func(e *EntradaInicio) { e.AprovadaNaPrincipal = false },
		"parada aberta":        func(e *EntradaInicio) { e.Parada = ParadaEscopo },
		"dependência fora":     func(e *EntradaInicio) { e.DependenciasNaIntegracao = false },
		"WIP ilegível":         func(e *EntradaInicio) { e.WIPErro = errors.New("sem gh") },
		"WIP no limite":        func(e *EntradaInicio) { e.WIP.NoLimite = true },
		"teto atingido":        func(e *EntradaInicio) { e.Tentativas = 3 },
		"teto passado":         func(e *EntradaInicio) { e.Tentativas = 9 },
		"teto zero (ilegível)": func(e *EntradaInicio) { e.Teto = 0 },
	}
	for nome, muda := range casos {
		e := ok
		muda(&e)
		pode, motivo := DecidirInicio(e)
		assert.False(t, pode, nome)
		assert.NotEmpty(t, motivo, nome)
	}
}

// TestInicioAutomaticoExigeSpecNaPrincipalWIPETeto: cada condição do início automático barra a task também
// no condutor inteiro, sem despachar (TST-03).
func TestInicioAutomaticoExigeSpecNaPrincipalWIPETeto(t *testing.T) {
	casos := map[string]func(*mundo){
		"spec só na árvore de trabalho (principal sem a aprovação)": func(m *mundo) {
			// o Principal falso devolve Aprovada=false, e a árvore até tem a linha
			m.base.Aprovada = false
			testutil.WriteFile(t, m.dir, "sdd/discovery/"+iniDemo+"/status.md", statusAprovado)
		},
		"WIP humano no limite": func(m *mundo) { m.wip = ResultadoWIP{Lida: true, NoLimite: true, Pendentes: 3} },
		"WIP humano ilegível":  func(m *mundo) { m.wipErro = ErrFonteWIP },
	}
	for nome, prepara := range casos {
		t.Run(nome, func(t *testing.T) {
			m := novoMundo(t)
			prepara(m)
			_, err := m.passada()
			if !m.base.Aprovada {
				require.ErrorIs(t, err, ErrEsteiraSemAprovacao)
			} else {
				require.NoError(t, err)
			}
			assert.Empty(t, m.despachadas, "nenhuma task começa")
		})
	}

	t.Run("task no teto de tentativas não recomeça sozinha", func(t *testing.T) {
		m := novoMundo(t)
		m.teto = 2
		m.sit["feat-126-01"] = SituacaoTask{Estado: "changes_requested", Tentativa: 2}
		r, err := m.passada()
		require.NoError(t, err)
		assert.Equal(t, ParadaTentativas, r.Parada)
		assert.Empty(t, m.despachadas)
		est, err := LerEsteira(m.dir, iniDemo)
		require.NoError(t, err)
		assert.Equal(t, ParadaTentativas, est.Parada, "a parada fica no disco")
		// Parada aberta: a passada seguinte não despacha nem junta nada.
		m.aprova("feat-126-01", 11, headTask1)
		_, err = m.passada()
		require.NoError(t, err)
		assert.Empty(t, m.vcs.mesclas)
		assert.Empty(t, m.despachadas)
	})

	t.Run("a dependência fora da integração segura a task", func(t *testing.T) {
		m := novoMundo(t)
		_, err := m.passada()
		require.NoError(t, err)
		// a 01 ainda não foi integrada: a 02 nunca é despachada
		assert.Equal(t, []string{"feat-126-01"}, m.despachadas)
	})

	t.Run("o limite do WIP libera de novo quando cai", func(t *testing.T) {
		m := novoMundo(t)
		m.wip = ResultadoWIP{Lida: true, NoLimite: true}
		_, err := m.passada()
		require.NoError(t, err)
		assert.Empty(t, m.despachadas)
		m.wip = ResultadoWIP{Lida: true}
		_, err = m.passada()
		require.NoError(t, err)
		assert.Equal(t, []string{"feat-126-01"}, m.despachadas)
	})
}

// vcsDetalhes é o PR de task com a integração como base e o HEAD pedido.
func vcsDetalhes(head string) vcs.DetalhesPR {
	integ, _ := BranchDeIntegracao(iniDemo)
	return vcs.DetalhesPR{HeadSHA: head, Base: integ, Branch: "feat/126-01-a", Estado: vcs.EstadoAberto}
}

// ateOPRFinal leva a esteira de uma task só até a fase pr_final (a junção feita, o PR final por abrir).
func (m *mundo) ateOPRFinal() {
	m.t.Helper()
	m.ondas = [][]Task{{{ID: "feat-126-01"}}}
	_, err := m.passada()
	require.NoError(m.t, err)
	m.aprova("feat-126-01", 11, headTask1)
}

// TestPRFinalEhRetomavelDepoisDeFalhaDoGH: a fase pr_final fica no disco e a passada seguinte repete
// procurar e criar; duas falhas do gh e um sucesso criam exatamente um PR.
func TestPRFinalEhRetomavelDepoisDeFalhaDoGH(t *testing.T) {
	m := novoMundo(t)
	m.ateOPRFinal()
	m.vcs.falhaProcurar = 1
	m.vcs.falhaCriar = 1

	_, err := m.passada()
	require.Error(t, err, "procurar falhou")
	est, err := LerEsteira(m.dir, iniDemo)
	require.NoError(t, err)
	assert.Equal(t, FasePRFinal, est.Fase)
	assert.Zero(t, est.PRFinal)

	_, err = m.passada()
	require.Error(t, err, "criar falhou")
	assert.Empty(t, m.vcs.criados)

	r, err := m.passada()
	require.NoError(t, err)
	assert.Equal(t, FaseAguardandoMerge, r.Fase)
	assert.Len(t, m.vcs.criados, 1, "um só PR final")
	assert.Len(t, m.vcs.mesclas, 1, "a task não é mesclada de novo na retomada")
	est, err = LerEsteira(m.dir, iniDemo)
	require.NoError(t, err)
	assert.Equal(t, 901, est.PRFinal)

	// Reencontrar um PR final aberto não cria outro.
	_, err = m.passada()
	require.NoError(t, err)
	assert.Len(t, m.vcs.criados, 1)
}

// TestPRFinalExistenteComBaseDiferenteDaPrincipalEhRecusado: um PR aberto da integração com outra base
// não é reaproveitado nem corrigido; a esteira para com erro e o estado fica em pr_final.
func TestPRFinalExistenteComBaseDiferenteDaPrincipalEhRecusado(t *testing.T) {
	m := novoMundo(t)
	integ, _ := BranchDeIntegracao(iniDemo)
	m.vcs.abertos[integ] = &vcs.PR{Numero: 77, Base: "develop"}
	m.ateOPRFinal()
	_, err := m.passada()
	require.ErrorIs(t, err, ErrJuncaoDestino)
	assert.Empty(t, m.vcs.criados)
	est, err := LerEsteira(m.dir, iniDemo)
	require.NoError(t, err)
	assert.Equal(t, FasePRFinal, est.Fase)
	assert.Zero(t, est.PRFinal)

	m.vcs.abertos[integ] = &vcs.PR{Numero: 77, Base: "main"}
	_, err = m.passada()
	require.NoError(t, err)
	est, _ = LerEsteira(m.dir, iniDemo)
	assert.Equal(t, 77, est.PRFinal)
}
