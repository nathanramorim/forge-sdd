package modulo

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"sync"
	"sync/atomic"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
)

// Nomes dos eventos v1 (lista fechada, ADR-0038). O contrato é só aditivo: novo evento entra na
// lista; nenhum nome sai nem muda. `pr.pronto` fica de fora: o `gh pr ready` é do dono e não
// passa por comando Go.
const (
	EventoEstadoMudou     = "feature.estado_mudou"
	EventoVereditoGravado = "veredito.gravado"
	EventoPRAberto        = "pr.aberto"
	EventoPRMesclado      = "pr.mesclado"
	EventoSpecAprovada    = "spec.aprovada"
	EventoIniciativaArq   = "iniciativa.arquivada"
)

// PrazoEmissao é o tempo máximo que o comando do forge espera um módulo receber um evento. É curto
// de propósito: o evento é melhor esforço e nunca pode atrasar a fila (RN-3, RN-8).
const PrazoEmissao = 2 * time.Second

// OrcamentoEmissao é o tempo total que um comando do forge gasta esperando módulos, somados todos
// os eventos dele. Estourado, o emissor se desliga até o fim do processo (disjuntor).
const OrcamentoEmissao = 3 * time.Second

// ErrEvento é o erro-base de um evento recusado antes de qualquer processo.
var ErrEvento = errors.New("evento recusado")

// Dados é o payload do envelope: só os campos desta lista fechada, todos validados na saída
// (SEG-01, SEG-05). Nunca carrega caminho, texto livre, spec, transcrição, credencial ou ambiente.
type Dados struct {
	Iniciativa string `json:"iniciativa,omitempty"`
	Feature    string `json:"feature,omitempty"`
	De         string `json:"de,omitempty"`
	Para       string `json:"para,omitempty"`
	Ponto      string `json:"ponto,omitempty"`
	Conforme   *bool  `json:"conforme,omitempty"`
	HeadSHA    string `json:"head_sha,omitempty"`
	PR         int    `json:"pr,omitempty"`
}

// Envelope é o contrato v1 de um evento (entregue ao módulo em JSON, no stdin).
type Envelope struct {
	Contrato int    `json:"contrato"`
	Evento   string `json:"evento"`
	ID       string `json:"id"`
	Em       string `json:"em"`
	Dados    Dados  `json:"dados"`
}

// campo identifica um campo de Dados; cada evento aceita um conjunto fechado deles.
type campo uint8

const (
	cIniciativa campo = 1 << iota
	cFeature
	cDe
	cPara
	cPonto
	cConforme
	cHead
	cPR
)

// regraEvento diz quais campos o evento aceita e quais são obrigatórios.
type regraEvento struct{ permitidos, obrigatorios campo }

var regras = map[string]regraEvento{
	EventoEstadoMudou:     {cIniciativa | cFeature | cDe | cPara, cFeature | cDe | cPara},
	EventoVereditoGravado: {cIniciativa | cFeature | cPonto | cConforme | cHead, cFeature | cConforme},
	EventoPRAberto:        {cIniciativa | cFeature | cPR, cFeature | cPR},
	EventoPRMesclado:      {cIniciativa | cFeature | cPR, cFeature | cPR},
	EventoSpecAprovada:    {cIniciativa, cIniciativa},
	EventoIniciativaArq:   {cIniciativa, cIniciativa},
}

// estadosValidos são os estados de feature que a esteira conhece (internal/queue, mais os legados).
var estadosValidos = map[string]bool{
	"queued": true, "building": true, "running": true, "review_pending": true, "approved": true,
	"changes_requested": true, "blocked": true, "merged": true, "completed": true, "done": true,
}

var (
	featureEventoRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	headEventoRe    = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
)

const maxPR = 1 << 30

// EventoValido diz se o nome está na lista fechada.
func EventoValido(nome string) bool {
	_, ok := regras[nome]
	return ok
}

// SHAValido diz se s é um SHA de commit aceito no envelope (7 a 64 hexadecimais minúsculos).
func SHAValido(s string) bool { return headEventoRe.MatchString(s) }

// presentes devolve o conjunto de campos preenchidos.
func (d Dados) presentes() campo {
	var c campo
	set := func(ok bool, f campo) {
		if ok {
			c |= f
		}
	}
	set(d.Iniciativa != "", cIniciativa)
	set(d.Feature != "", cFeature)
	set(d.De != "", cDe)
	set(d.Para != "", cPara)
	set(d.Ponto != "", cPonto)
	set(d.Conforme != nil, cConforme)
	set(d.HeadSHA != "", cHead)
	set(d.PR != 0, cPR)
	return c
}

// validar confere o evento e o payload: nome da lista, só campos permitidos, valores no formato
// fechado de cada campo e os obrigatórios presentes. Qualquer falha recusa o evento inteiro.
func validar(nome string, d Dados) error {
	r, ok := regras[nome]
	if !ok {
		return fmt.Errorf("%w: evento fora da lista fechada", ErrEvento)
	}
	if d.presentes()&^r.permitidos != 0 {
		return fmt.Errorf("%w: campo fora da lista deste evento", ErrEvento)
	}
	if r.obrigatorios&^d.presentes() != 0 {
		return fmt.Errorf("%w: campo obrigatório ausente", ErrEvento)
	}
	if d.Iniciativa != "" && (len(d.Iniciativa) > 80 || !layout.ValidInitiative(d.Iniciativa)) {
		return fmt.Errorf("%w: iniciativa inválida", ErrEvento)
	}
	if d.Feature != "" && !featureEventoRe.MatchString(d.Feature) {
		return fmt.Errorf("%w: feature inválida", ErrEvento)
	}
	for _, e := range []string{d.De, d.Para} {
		if e != "" && !estadosValidos[e] {
			return fmt.Errorf("%w: estado inválido", ErrEvento)
		}
	}
	if d.Ponto != "" && d.Ponto != "spec" && d.Ponto != "entrega" {
		return fmt.Errorf("%w: ponto inválido", ErrEvento)
	}
	if d.HeadSHA != "" && !headEventoRe.MatchString(d.HeadSHA) {
		return fmt.Errorf("%w: head_sha inválido", ErrEvento)
	}
	if d.PR < 0 || d.PR > maxPR {
		return fmt.Errorf("%w: número de PR inválido", ErrEvento)
	}
	return nil
}

// MontarEnvelope valida e monta o envelope v1. Não toca disco nem processo.
func MontarEnvelope(nome string, d Dados, agora time.Time) (Envelope, error) {
	if err := validar(nome, d); err != nil {
		return Envelope{}, err
	}
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return Envelope{}, fmt.Errorf("%w: id: %v", ErrEvento, err)
	}
	return Envelope{Contrato: ContratoAtual, Evento: nome, ID: hex.EncodeToString(b[:]), Em: agora.UTC().Format(time.RFC3339), Dados: d}, nil
}

// Emissor entrega eventos aos módulos ativos que os declaram. O valor nil é um emissor sem módulo:
// todos os métodos são seguros e não fazem nada (RN-1: zero disco do usuário, zero processo).
type Emissor struct {
	Dir      string
	Raiz     Raiz
	Ativos   []Ativo
	Ambiente []string
	// Prazo vale PrazoEmissao quando zero.
	Prazo time.Duration
	// Orcamento vale OrcamentoEmissao quando zero: teto da soma das esperas de todos os eventos.
	Orcamento time.Duration
	// Agora, Verificar e Rodar são os pontos de injeção dos testes (TST-04).
	Agora     func() time.Time
	Verificar func(Raiz, string, string) (Instalado, error)
	Rodar     func(*exec.Cmd, time.Duration) error

	mu       sync.Mutex
	gasto    time.Duration
	desligou bool // disjuntor: erro, prazo ou orçamento estourado desliga o resto do comando
}

func (e *Emissor) desligado() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.desligou
}

// restante devolve quanto do orçamento ainda há; sem nada, desliga o emissor.
func (e *Emissor) restante() time.Duration {
	e.mu.Lock()
	defer e.mu.Unlock()
	total := e.Orcamento
	if total <= 0 {
		total = OrcamentoEmissao
	}
	if e.desligou || e.gasto >= total {
		e.desligou = true
		return 0
	}
	return total - e.gasto
}

func (e *Emissor) registrar(gasto time.Duration, falhou bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.gasto += gasto
	if falhou {
		e.desligou = true
	}
}

// NovoEmissor resolve os módulos ativos de dir (Ativos: a principal decide, nunca a árvore de
// trabalho). Devolve nil quando não há módulo ativo.
func NovoEmissor(dir string, d Deps, ambiente func() []string) *Emissor {
	ativos := Ativos(dir, d)
	if len(ativos) == 0 {
		return nil
	}
	resolver := d.Raiz
	if resolver == nil {
		resolver = RaizPadrao
	}
	r, err := resolver()
	if err != nil {
		return nil
	}
	return &Emissor{Dir: dir, Raiz: r, Ativos: ativos, Ambiente: ambiente(), Verificar: d.Verificar}
}

// Ligado diz se há algum módulo para avisar.
func (e *Emissor) Ligado() bool { return e != nil && len(e.Ativos) > 0 }

// Emitir avisa os módulos que declaram o evento. Melhor esforço, no máximo uma vez, com prazo
// curto: erro, recusa, lentidão ou pânico são ignorados em silêncio e nunca mudam o comando do
// forge. Há um orçamento total por comando e um disjuntor: depois do primeiro erro, prazo estourado
// ou orçamento gasto, nada mais é emitido por este emissor. Cada módulo é conferido de novo e executado por Executar (ADR-0038 D-6).
func (e *Emissor) Emitir(nome string, d Dados) {
	if !e.Ligado() || e.desligado() {
		return
	}
	defer func() { _ = recover() }()
	agora := time.Now
	if e.Agora != nil {
		agora = e.Agora
	}
	env, err := MontarEnvelope(nome, d, agora())
	if err != nil {
		return
	}
	corpo, err := json.Marshal(env)
	if err != nil {
		return
	}
	prazo := e.Prazo
	if prazo <= 0 {
		prazo = PrazoEmissao
	}
	resto := e.restante()
	if resto <= 0 {
		return
	}
	prazo = min(prazo, resto)
	inicio := time.Now()
	var falhou atomic.Bool
	defer func() { e.registrar(time.Since(inicio), falhou.Load()) }()
	rodar := e.Rodar
	if rodar == nil {
		rodar = rodarComPrazo
	}
	var wg sync.WaitGroup
	for _, a := range e.Ativos {
		if !contem(a.Manifesto.Eventos, nome) {
			continue
		}
		wg.Add(1)
		go func(a Ativo) {
			defer wg.Done()
			defer func() { _ = recover() }()
			codigo, err := Executar(e.Raiz, a, Exec{
				Dir:       e.Dir,
				Args:      []string{"evento"},
				Ambiente:  e.Ambiente,
				Stdin:     bytes.NewReader(corpo),
				Verificar: e.Verificar,
				Rodar:     func(c *exec.Cmd) error { return rodar(c, prazo) },
			})
			if err != nil || codigo != SaidaOK {
				falhou.Store(true)
			}
		}(a)
	}
	wg.Wait()
}

// rodarComPrazo inicia o processo, espera até o prazo e o mata se passar dele. Saída e erro do
// módulo vão para o descarte: a resposta do v1 não muda nada no core (sem canal de volta, RN-7).
func rodarComPrazo(c *exec.Cmd, prazo time.Duration) error {
	c.Stdout, c.Stderr = nil, nil
	c.WaitDelay = 200 * time.Millisecond
	if err := c.Start(); err != nil {
		return err
	}
	feito := make(chan error, 1)
	go func() { feito <- c.Wait() }()
	t := time.NewTimer(prazo)
	defer t.Stop()
	select {
	case err := <-feito:
		return err
	case <-t.C:
		_ = c.Process.Kill()
		select {
		case <-feito:
		case <-time.After(time.Second):
		}
		return errors.New("prazo da emissão estourado")
	}
}
