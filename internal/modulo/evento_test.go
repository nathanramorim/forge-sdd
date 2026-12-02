package modulo

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// controleFalso diz ao módulo falso (o binário de teste reexecutado com o argumento `evento`) o
// que fazer: onde gravar o que recebeu e se dorme ou falha. Vem do FORGE_MODULO_CONFIG.
type controleFalso struct {
	Modo  string `json:"modo"`
	Saida string `json:"saida"`
}

// moduloFalsoDeEvento é o módulo falso recebendo um evento: grava o stdin e o ambiente.
func moduloFalsoDeEvento() {
	var c controleFalso
	data, _ := os.ReadFile(os.Getenv("FORGE_MODULO_CONFIG"))
	_ = json.Unmarshal(data, &c)
	entrada, _ := io.ReadAll(os.Stdin)
	_ = os.WriteFile(c.Saida, entrada, 0o600)
	_ = os.WriteFile(c.Saida+".env", []byte(strings.Join(os.Environ(), "\n")), 0o600)
	switch c.Modo {
	case "dorme":
		time.Sleep(60 * time.Second)
	case "erro":
		os.Exit(SaidaFalhaExterna)
	}
	os.Exit(0)
}

func manifestoComEventos(eventos ...string) string {
	e, _ := json.Marshal(eventos)
	return `{"contrato":{"min":1,"max":1},"nome":"quadro","versao":"1.0.0","binario":"quadro-bin","eventos":` + string(e) + `}`
}

// emissorFalso monta um Emissor sobre o módulo falso e devolve o arquivo onde ele grava o stdin.
func emissorFalso(t *testing.T, modo string, eventos ...string) (*Emissor, string) {
	t.Helper()
	r, a := falsoComManifesto(t, manifestoComEventos(eventos...))
	saida := filepath.Join(t.TempDir(), "recebido.json")
	ctl, err := json.Marshal(controleFalso{Modo: modo, Saida: saida})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(string(r), "quadro", nomeConfigModulo), ctl, 0o600))
	return &Emissor{
		Dir: t.TempDir(), Raiz: r, Ativos: []Ativo{a},
		Ambiente: []string{"PATH=" + os.Getenv("PATH"), "ANTHROPIC_API_KEY=segredo-do-dono", "GH_TOKEN=tok"},
		Prazo:    3 * time.Second,
	}, saida
}

func lerEnvelope(t *testing.T, caminho string) Envelope {
	t.Helper()
	data, err := os.ReadFile(caminho)
	require.NoError(t, err)
	var e Envelope
	require.NoError(t, json.Unmarshal(data, &e))
	return e
}

func sim() *bool { v := true; return &v }

func TestEnvelopeDoEventoV1(t *testing.T) {
	agora := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	casos := map[string]Dados{
		EventoEstadoMudou:     {Iniciativa: "109-modulos-externos", Feature: "feat-109-05", De: "building", Para: "review_pending"},
		EventoVereditoGravado: {Feature: "feat-109-05", Ponto: "entrega", Conforme: sim(), HeadSHA: "abc1234"},
		EventoPRAberto:        {Feature: "feat-109-05", PR: 12},
		EventoPRMesclado:      {Feature: "feat-109-05", PR: 12},
		EventoSpecAprovada:    {Iniciativa: "109-modulos-externos"},
		EventoIniciativaArq:   {Iniciativa: "109-modulos-externos"},
	}
	for nome, d := range casos {
		env, err := MontarEnvelope(nome, d, agora)
		require.NoError(t, err, nome)
		data, err := json.Marshal(env)
		require.NoError(t, err)
		var cru map[string]any
		require.NoError(t, json.Unmarshal(data, &cru))
		assert.EqualValues(t, 1, cru["contrato"])
		assert.Equal(t, nome, cru["evento"])
		assert.Regexp(t, `^[0-9a-f]{32}$`, cru["id"])
		assert.Equal(t, "2026-12-02T10:00:00Z", cru["em"])
		assert.ElementsMatch(t, []string{"contrato", "evento", "id", "em", "dados"}, chaves(cru))
	}
}

func chaves(m map[string]any) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

func TestEventoForaDaListaNaoEEmitido(t *testing.T) {
	e, saida := emissorFalso(t, "", "pr.pronto", EventoPRAberto)
	var rodou atomic.Int32
	e.Rodar = func(*exec.Cmd, time.Duration) error { rodou.Add(1); return nil }
	for _, nome := range []string{"pr.pronto", "", "FEATURE.ESTADO_MUDOU", "x\ny", EventoPRAberto + " "} {
		e.Emitir(nome, Dados{Feature: "feat-1", PR: 1})
	}
	assert.Zero(t, rodou.Load(), "evento fora da lista fechada não cria processo")
	assert.NoFileExists(t, saida)
	assert.False(t, EventoValido("pr.pronto"))
	assert.True(t, EventoValido(EventoPRAberto))
}

func TestEventosSaemDoFeatureEstadoMudou(t *testing.T) {
	e, saida := emissorFalso(t, "", EventoEstadoMudou)
	e.Emitir(EventoEstadoMudou, Dados{Iniciativa: "109-modulos-externos", Feature: "feat-109-05", De: "approved", Para: "merged"})
	env := lerEnvelope(t, saida)
	assert.Equal(t, EventoEstadoMudou, env.Evento)
	assert.Equal(t, "merged", env.Dados.Para)
	assert.Equal(t, "approved", env.Dados.De)
	assert.Equal(t, "feat-109-05", env.Dados.Feature)
}

func TestModuloSoRecebeEventoQueDeclara(t *testing.T) {
	e, saida := emissorFalso(t, "", EventoPRAberto)
	e.Emitir(EventoEstadoMudou, Dados{Feature: "feat-1", De: "queued", Para: "building"})
	assert.NoFileExists(t, saida, "o manifesto não declara este evento")
	e.Emitir(EventoPRAberto, Dados{Feature: "feat-1", PR: 3})
	assert.FileExists(t, saida)
}

func TestEventoPRMescladoNaReconciliacao(t *testing.T) {
	e, saida := emissorFalso(t, "", EventoPRMesclado)
	e.Emitir(EventoPRMesclado, Dados{Iniciativa: "109-modulos-externos", Feature: "feat-109-03", PR: 395})
	env := lerEnvelope(t, saida)
	assert.Equal(t, EventoPRMesclado, env.Evento)
	assert.Equal(t, 395, env.Dados.PR)
}

func TestPayloadNaoTemCaminhoDeArquivo(t *testing.T) {
	e, saida := emissorFalso(t, "", EventoEstadoMudou)
	e.Emitir(EventoEstadoMudou, Dados{Iniciativa: "109-modulos-externos", Feature: "feat-109-05", De: "queued", Para: "building"})
	data, err := os.ReadFile(saida)
	require.NoError(t, err)
	txt := string(data)
	assert.NotContains(t, txt, e.Dir, "caminho do projeto não vai no envelope")
	assert.NotContains(t, txt, "queue.json")
	assert.NotContains(t, txt, string(filepath.Separator))
	assert.NotContains(t, txt, "/")
	assert.NotContains(t, txt, "segredo-do-dono")
	assert.NotContains(t, txt, "tok")
}

func TestValoresHostisNaoChegamAoModulo(t *testing.T) {
	hostis := []string{
		"feat-1\nOutra: linha", "feat\x1b[2J", "feat‮evil", "feat x", "feat x", "feat\u0085x",
		"../../etc/passwd", "/abs/caminho", "feat 1", "-flag", "", strings.Repeat("a", 65), "feat\x00",
	}
	for _, h := range hostis {
		opcional := h != ""
		_, err := MontarEnvelope(EventoPRAberto, Dados{Feature: h, PR: 1}, time.Now())
		assert.Error(t, err, "feature %q", h)
		_, err = MontarEnvelope(EventoSpecAprovada, Dados{Iniciativa: h}, time.Now())
		assert.Error(t, err, "iniciativa %q", h)
		_, err = MontarEnvelope(EventoEstadoMudou, Dados{Feature: "f-1", De: h, Para: "merged"}, time.Now())
		assert.Error(t, err, "estado %q", h)
		_, err = MontarEnvelope(EventoVereditoGravado, Dados{Feature: "f-1", Conforme: sim(), HeadSHA: h}, time.Now())
		assert.Equal(t, opcional, err != nil, "head_sha %q", h)
		_, err = MontarEnvelope(EventoVereditoGravado, Dados{Feature: "f-1", Conforme: sim(), Ponto: h}, time.Now())
		assert.Equal(t, opcional, err != nil, "ponto %q", h)
	}
	_, err := MontarEnvelope(EventoPRAberto, Dados{Feature: "f-1", PR: -1}, time.Now())
	assert.Error(t, err)
	_, err = MontarEnvelope(EventoPRAberto, Dados{Feature: "f-1", PR: maxPR + 1}, time.Now())
	assert.Error(t, err)
}

func TestCampoForaDoEventoERecusado(t *testing.T) {
	_, err := MontarEnvelope(EventoSpecAprovada, Dados{Iniciativa: "109-modulos-externos", Feature: "feat-1"}, time.Now())
	assert.ErrorIs(t, err, ErrEvento, "spec.aprovada não aceita feature")
	_, err = MontarEnvelope(EventoPRAberto, Dados{Feature: "feat-1"}, time.Now())
	assert.ErrorIs(t, err, ErrEvento, "pr.aberto exige o número")
	_, err = MontarEnvelope(EventoVereditoGravado, Dados{Feature: "feat-1"}, time.Now())
	assert.ErrorIs(t, err, ErrEvento, "veredito exige conforme")
}

func TestModuloLentoNaoBloqueiaAFila(t *testing.T) {
	e, saida := emissorFalso(t, "dorme", EventoEstadoMudou)
	e.Prazo = 3 * time.Second
	fila := filepath.Join(t.TempDir(), "queue.json")
	require.NoError(t, os.WriteFile(fila, []byte(`{"items":[]}`), 0o600))
	antes, err := os.ReadFile(fila)
	require.NoError(t, err)

	ini := time.Now()
	e.Emitir(EventoEstadoMudou, Dados{Feature: "feat-1", De: "building", Para: "review_pending"})
	assert.Less(t, time.Since(ini), 12*time.Second, "um módulo que dorme 60 s não segura o comando")
	assert.FileExists(t, saida, "o módulo chegou a rodar")

	depois, err := os.ReadFile(fila)
	require.NoError(t, err)
	assert.Equal(t, antes, depois)
}

func TestModuloComErroNaoMudaCodigoDeSaida(t *testing.T) {
	e, saida := emissorFalso(t, "erro", EventoEstadoMudou)
	assert.NotPanics(t, func() {
		e.Emitir(EventoEstadoMudou, Dados{Feature: "feat-1", De: "building", Para: "review_pending"})
	})
	assert.FileExists(t, saida, "o módulo rodou e falhou com 5")
	// Emitir não devolve valor nem erro: não há como o erro do módulo chegar ao comando.
	var _ func(string, Dados) = e.Emitir
}

func TestModuloNaoPodeEscreverEstadoDoCore(t *testing.T) {
	e, _ := emissorFalso(t, "", EventoEstadoMudou)
	estado := filepath.Join(e.Dir, "queue.json")
	require.NoError(t, os.WriteFile(estado, []byte(`{"items":[{"task_id":"feat-1","status":"building"}]}`), 0o600))
	antes, err := os.ReadFile(estado)
	require.NoError(t, err)
	e.Emitir(EventoEstadoMudou, Dados{Feature: "feat-1", De: "building", Para: "review_pending"})
	depois, err := os.ReadFile(estado)
	require.NoError(t, err)
	assert.Equal(t, antes, depois, "a resposta do módulo não vira estado do core")
	// O ambiente que o módulo recebe não traz o caminho da fila nem credencial não declarada.
	env, err := os.ReadFile(estadoSaida(t, e) + ".env")
	require.NoError(t, err)
	assert.NotContains(t, string(env), "ANTHROPIC_API_KEY")
	assert.NotContains(t, string(env), "GH_TOKEN")
	assert.NotContains(t, string(env), "queue.json")
}

// estadoSaida devolve o arquivo de saída configurado no módulo falso do emissor.
func estadoSaida(t *testing.T, e *Emissor) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(string(e.Raiz), "quadro", nomeConfigModulo))
	require.NoError(t, err)
	var c controleFalso
	require.NoError(t, json.Unmarshal(data, &c))
	return c.Saida
}

func TestEmissaoAmbienteSoPorLista(t *testing.T) {
	e, saida := emissorFalso(t, "", EventoPRAberto)
	e.Emitir(EventoPRAberto, Dados{Feature: "feat-1", PR: 2})
	env, err := os.ReadFile(saida + ".env")
	require.NoError(t, err)
	assert.NotContains(t, string(env), "ANTHROPIC_API_KEY")
	assert.NotContains(t, string(env), "GH_TOKEN", "o manifesto não declara o token")
	assert.Contains(t, string(env), "FORGE_CONTRATO=1")
}

func TestEmissaoConfereDeNovoAntesDoExec(t *testing.T) {
	e, saida := emissorFalso(t, "", EventoPRAberto)
	var rodou atomic.Int32
	e.Rodar = func(*exec.Cmd, time.Duration) error { rodou.Add(1); return nil }
	// Troca o binário depois de autorizado: o hash não confere mais.
	bin := filepath.Join(string(e.Raiz), "quadro", "1.0.0", "quadro-bin")
	require.NoError(t, os.Chmod(bin, 0o700))
	f, err := os.OpenFile(bin, os.O_APPEND|os.O_WRONLY, 0)
	require.NoError(t, err)
	_, err = f.WriteString("adulterado")
	require.NoError(t, err)
	require.NoError(t, f.Close())

	e.Emitir(EventoPRAberto, Dados{Feature: "feat-1", PR: 2})
	assert.Zero(t, rodou.Load(), "binário alterado não executa")
	assert.NoFileExists(t, saida)
}

func TestEmissaoUsaOCaminhoExatoDoBinarioSemShell(t *testing.T) {
	e, _ := emissorFalso(t, "", EventoPRAberto)
	var visto *exec.Cmd
	e.Rodar = func(c *exec.Cmd, _ time.Duration) error { visto = c; return nil }
	e.Emitir(EventoPRAberto, Dados{Feature: "feat-1", PR: 2})
	require.NotNil(t, visto)
	assert.True(t, filepath.IsAbs(visto.Path))
	assert.Equal(t, filepath.Join(string(e.Raiz), "quadro", "1.0.0", "quadro-bin"), visto.Path)
	assert.Equal(t, []string{visto.Path, "evento"}, visto.Args)
	assert.NotContains(t, visto.Path, "sh -c")
}

func TestSemModuloAtivoNaoCustaNada(t *testing.T) {
	var usos contagem
	r := novaRaiz(t)
	for _, local := range []string{"", "| Módulos permitidos | nenhum |\n", "outra coisa"} {
		d := depsComTexto(local, constituicaoComQuadro, &usos, r)
		var env int
		em := NovoEmissor(t.TempDir(), d, func() []string { env++; return nil })
		assert.Nil(t, em)
		assert.Zero(t, env, "nem o ambiente é lido")
		em.Emitir(EventoPRAberto, Dados{Feature: "f-1", PR: 1}) // nil-seguro
		assert.False(t, em.Ligado())
	}
	assert.Zero(t, usos.raiz, "a pasta do usuário não foi resolvida")
	assert.Zero(t, usos.listar)
	assert.Zero(t, usos.base)
	_, err := os.Stat(string(r))
	assert.True(t, os.IsNotExist(err))
}

func TestPrincipalDecideOsModulosDoEmissor(t *testing.T) {
	var usos contagem
	r, _ := falsoComManifesto(t, manifestoComEventos(EventoPRAberto))
	// A árvore de trabalho lista o módulo, a principal não: nenhum emissor.
	d := depsComTexto(constituicaoComQuadro, "| Módulos permitidos | nenhum |\n", &usos, r)
	assert.Nil(t, NovoEmissor(t.TempDir(), d, func() []string { return nil }))
	// As duas listam: ligado.
	d = depsComTexto(constituicaoComQuadro, constituicaoComQuadro, &usos, r)
	em := NovoEmissor(t.TempDir(), d, func() []string { return nil })
	require.NotNil(t, em)
	assert.True(t, em.Ligado())
}

func emitirDezEventos(e *Emissor) {
	for i := 1; i <= 10; i++ {
		e.Emitir(EventoPRAberto, Dados{Feature: "feat-1", PR: i})
	}
}

func contador(e *Emissor, n *atomic.Int32) {
	e.Rodar = func(c *exec.Cmd, p time.Duration) error { n.Add(1); return rodarComPrazo(c, p) }
}

func TestDisjuntorDesligaOModuloPenduradoNoRestoDoComando(t *testing.T) {
	e, _ := emissorFalso(t, "dorme", EventoPRAberto)
	e.Prazo = 1 * time.Second
	e.Orcamento = 3 * time.Second
	var chamadas atomic.Int32
	contador(e, &chamadas)
	ini := time.Now()
	emitirDezEventos(e)
	assert.Less(t, time.Since(ini), 5*time.Second, "dez eventos não somam dez prazos")
	assert.EqualValues(t, 1, chamadas.Load(), "depois do primeiro estouro nada mais chega ao módulo")
}

func TestDisjuntorDesligaNoPrimeiroErro(t *testing.T) {
	e, _ := emissorFalso(t, "erro", EventoPRAberto)
	var chamadas atomic.Int32
	contador(e, &chamadas)
	emitirDezEventos(e)
	assert.EqualValues(t, 1, chamadas.Load())
}

func TestOrcamentoTotalLimitaAsEsperasSomadas(t *testing.T) {
	e, _ := emissorFalso(t, "", EventoPRAberto)
	e.Orcamento = time.Second
	var chamadas atomic.Int32
	e.Rodar = func(*exec.Cmd, time.Duration) error { chamadas.Add(1); time.Sleep(400 * time.Millisecond); return nil }
	ini := time.Now()
	emitirDezEventos(e)
	assert.Less(t, time.Since(ini), 3*time.Second)
	assert.LessOrEqual(t, chamadas.Load(), int32(3), "o orçamento de 1 s acaba depois de poucos eventos")
}

func TestPrazoDoEventoNuncaPassaDoQueSobraDoOrcamento(t *testing.T) {
	e, _ := emissorFalso(t, "", EventoPRAberto)
	e.Prazo, e.Orcamento = 10*time.Second, time.Second
	var visto time.Duration
	e.Rodar = func(_ *exec.Cmd, p time.Duration) error { visto = p; return nil }
	e.Emitir(EventoPRAberto, Dados{Feature: "feat-1", PR: 1})
	assert.LessOrEqual(t, visto, time.Second)
	assert.Positive(t, visto)
}

func TestModuloSaudavelRecebeTodosOsEventos(t *testing.T) {
	e, _ := emissorFalso(t, "", EventoPRAberto)
	e.Orcamento = time.Minute
	var chamadas atomic.Int32
	contador(e, &chamadas)
	emitirDezEventos(e)
	assert.EqualValues(t, 10, chamadas.Load())
}

func TestSHAValido(t *testing.T) {
	assert.True(t, SHAValido("abc1234"))
	assert.False(t, SHAValido("ABC1234"))
	assert.False(t, SHAValido("abc12"))
}
