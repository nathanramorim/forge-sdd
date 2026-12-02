package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/vcs"
)

// WIP humano (feat-126-04, 107-12 e 126 RN-16): o orquestrador para de abrir trabalho novo quando há
// itens demais esperando o dono. O limite e o modo são lidos só da branch principal (ADR-0022); tudo
// que vem de arquivo, de VCS ou de texto de PR é dado não confiável e sai saneado e limitado
// (SEG-01). Falha de leitura nunca vira "zero pendências": quem não leu não libera trabalho novo.

const (
	// ModoNoFim é o valor do `Modo de revisão humana` da esteira fluida (ADR-0035). O leitor da
	// Constituição só o aceita depois da feat-126-12; aqui ele só decide o que conta.
	ModoNoFim = "no-fim"

	// PrazoWIPVCS é o prazo por chamada do gh na fonte de VCS; PrazoWIP é o prazo do comando todo.
	PrazoWIPVCS = 6 * time.Second
	PrazoWIP    = 20 * time.Second

	maxItensWIP       = 50
	maxTituloWIP      = 120
	maxRefWIP         = 120
	maxPRsWIP         = 200
	maxIniciativasWIP = 300
	maxAceiteWIP      = 100
	maxBytesFilaWIP   = 4 << 20
	maxBytesStatusWIP = 64 << 10
	maxBytesConstWIP  = 1 << 20
)

// Tipos de pendência humana.
const (
	TipoTaskEmRevisao = "task-em-revisao"
	TipoPRSpec        = "pr-spec"
	TipoPRFix         = "pr-fix"
	TipoParada        = "parada"
	TipoPRFinal       = "pr-final"
)

// Erros do WIP humano.
var (
	// ErrLimiteWIPInvalido: valor fora de "inteiro positivo ou desligado".
	ErrLimiteWIPInvalido = errors.New("limite de WIP humano inválido (use um inteiro positivo ou desligado)")
	// ErrFonteWIP: a fonte de pendências não pôde ser lida; não conta como zero.
	ErrFonteWIP = errors.New("não consegui ler as pendências do dono")
	// ErrWIPSemAviso: limite abaixo do padrão ou desligado sem o aviso de riscos aceito.
	ErrWIPSemAviso = errors.New("limite de WIP humano abaixo do padrão ou desligado exige o aviso de riscos aceito pelo dono")
	// ErrConfigWIP: a Constituição da principal não pôde ser lida ou tem valor inválido.
	ErrConfigWIP = errors.New("configuração do WIP humano ilegível na branch principal")
	// ErrNadaARegistrarWIP: o valor não exige aviso, então nada é gravado.
	ErrNadaARegistrarWIP = errors.New("o valor não exige aviso de riscos: nada a registrar")
	// ErrRegistroWIPSemHumano, ErrRegistroWIPSemTerminal e ErrRegistroWIPNegado recusam a gravação:
	// o dono decide o risco, em menu, e um agente não liga isso sozinho.
	ErrRegistroWIPSemHumano   = errors.New("registrar o aviso de riscos não é permitido no modo sem-humano")
	ErrRegistroWIPSemTerminal = errors.New("registrar o aviso de riscos exige o menu em terminal interativo, sem --yes")
	ErrRegistroWIPNegado      = errors.New("o dono não aceitou os riscos: nada foi gravado")
	// ErrRegistroWIPInvalido: iniciativa ou status.md fora do esperado.
	ErrRegistroWIPInvalido = errors.New("registro do WIP humano recusado")
)

var (
	limiteWIPRe = regexp.MustCompile(`^[1-9][0-9]{0,2}$`)
	linhaWIPRe  = regexp.MustCompile(`(?m)^\|\s*WIP humano\s*\|\s*([^|]*?)\s*\|\s*\r?$`)
	// aceiteWIPRe é a linha única do status.md: o modo efetivo e o aceite dos riscos.
	aceiteWIPRe  = regexp.MustCompile(`(?m)^WIP humano efetivo: (desligado|[1-9][0-9]{0,2}) \(riscos aceitos pelo dono em [0-9]{4}-[0-9]{2}-[0-9]{2}\)[ \t]*\r?$`)
	prefixoWIPRe = regexp.MustCompile(`(?m)^WIP humano efetivo:.*\r?\n?`)

	// lerDaPrincipal e nomeDaPrincipalWIP são as costuras dos testes: a leitura real é a da
	// aprovação (gate.ArquivoDaPrincipal), que nunca olha a árvore de trabalho.
	lerDaPrincipal     = func(dir, rel string) (string, bool) { return gate.ArquivoDaPrincipal(dir, rel, false) }
	nomeDaPrincipalWIP = gate.NomeDaPrincipal
)

// LimiteWIP é o limite de itens aguardando o humano.
type LimiteWIP struct {
	Valor     int
	Desligado bool
}

// ParseLimiteWIP aceita só um inteiro positivo (1 a 999, sem sinal nem zero à esquerda) ou
// `desligado`. Zero, negativo, texto livre e vazio são recusados (SEG-01); o leitor da Constituição
// do vcs cai no padrão com valor inválido, então esta é a conferência estrita.
func ParseLimiteWIP(s string) (LimiteWIP, error) {
	v := strings.TrimSpace(s)
	if v == "desligado" {
		return LimiteWIP{Desligado: true}, nil
	}
	if !limiteWIPRe.MatchString(v) {
		return LimiteWIP{}, fmt.Errorf("%w: %q", ErrLimiteWIPInvalido, LimparTextoDelegacao(s, 40))
	}
	n := 0
	for _, c := range v {
		n = n*10 + int(c-'0')
	}
	return LimiteWIP{Valor: n}, nil
}

func (l LimiteWIP) String() string {
	if l.Desligado {
		return "desligado"
	}
	return fmt.Sprintf("%d", l.Valor)
}

// ExigeAviso diz se o valor só vale depois do aviso de riscos aceito: abaixo do padrão 3 ou desligado.
func (l LimiteWIP) ExigeAviso() bool { return l.Desligado || l.Valor < vcs.WIPHumanoPadrao }

// PendenciaHumana é um item que espera o dono. Todos os campos são dado saneado, nunca instrução.
type PendenciaHumana struct {
	Tipo   string `json:"tipo"`
	Ref    string `json:"ref"`
	Titulo string `json:"titulo,omitempty"`
	// Desde é o instante em RFC 3339; vazio quando a fonte não o conhece.
	Desde string `json:"desde,omitempty"`
}

func (p PendenciaHumana) quando() (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, p.Desde)
	return t, err == nil
}

// FonteDePendencias lê o que espera o dono. O inteiro é o total (pode passar de len(itens), que é
// limitado); erro nunca é contado como zero.
type FonteDePendencias interface {
	Pendentes(ctx context.Context) (int, []PendenciaHumana, error)
}

// JuntarFontes soma várias fontes; o erro de qualquer uma é o erro do conjunto.
func JuntarFontes(fontes ...FonteDePendencias) FonteDePendencias { return fontesJuntas(fontes) }

type fontesJuntas []FonteDePendencias

func (fs fontesJuntas) Pendentes(ctx context.Context) (int, []PendenciaHumana, error) {
	total := 0
	var itens []PendenciaHumana
	for _, f := range fs {
		if err := ctx.Err(); err != nil {
			return 0, nil, fmt.Errorf("%w: %v", ErrFonteWIP, err)
		}
		n, its, err := f.Pendentes(ctx)
		if err != nil {
			return 0, nil, err
		}
		total += n
		itens = append(itens, its...)
	}
	return total, itens, nil
}

func ordenarPendencias(itens []PendenciaHumana) {
	sort.SliceStable(itens, func(i, j int) bool {
		a, b := itens[i], itens[j]
		ta, oka := a.quando()
		tb, okb := b.quando()
		switch {
		case oka && okb && !ta.Equal(tb):
			return ta.Before(tb)
		case oka != okb:
			return oka // quem tem data vem antes de quem não tem
		}
		if a.Tipo != b.Tipo {
			return a.Tipo < b.Tipo
		}
		return a.Ref < b.Ref
	})
}

func saneadoWIP(p PendenciaHumana) PendenciaHumana {
	p.Tipo = LimparTextoDelegacao(p.Tipo, 40)
	p.Ref = LimparTextoDelegacao(p.Ref, maxRefWIP)
	p.Titulo = LimparTextoDelegacao(p.Titulo, maxTituloWIP)
	if _, ok := p.quando(); !ok {
		p.Desde = ""
	}
	return p
}

// ---- fonte padrão por arquivo ------------------------------------------------------------------

// FonteArquivo conta o que está no disco do projeto: task `review_pending` (fora de `no-fim`) e
// parada aberta (delegação aberta que usou o teto de tentativas, estado da feat-126-02).
type FonteArquivo struct {
	Dir   string
	NoFim bool
}

// iniciativasDoDisco lista as iniciativas ativas (sdd/discovery/<id>). Link simbólico no lugar de
// uma iniciativa é erro: esconderia pendências.
func iniciativasDoDisco(dir string) ([]string, error) {
	base := layout.Discovery(dir)
	entradas, err := os.ReadDir(base)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: ler %s: %v", ErrFonteWIP, "sdd/discovery", err)
	}
	var ids []string
	for _, e := range entradas {
		if !layout.ValidInitiative(e.Name()) {
			continue
		}
		if e.Type()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: a iniciativa %q é um link simbólico", ErrFonteWIP, LimparTextoDelegacao(e.Name(), 80))
		}
		if e.IsDir() {
			ids = append(ids, e.Name())
		}
	}
	if len(ids) > maxIniciativasWIP {
		return nil, fmt.Errorf("%w: %d iniciativas (máximo %d)", ErrFonteWIP, len(ids), maxIniciativasWIP)
	}
	return ids, nil
}

// Pendentes implementa FonteDePendencias.
func (f FonteArquivo) Pendentes(ctx context.Context) (int, []PendenciaHumana, error) {
	ids, err := iniciativasDoDisco(f.Dir)
	if err != nil {
		return 0, nil, err
	}
	var itens []PendenciaHumana
	var teto int
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return 0, nil, fmt.Errorf("%w: %v", ErrFonteWIP, err)
		}
		if !f.NoFim {
			rev, err := f.emRevisao(id)
			if err != nil {
				return 0, nil, err
			}
			itens = append(itens, rev...)
		}
		if err := estadoDelegacoesLegivel(f.Dir, id); err != nil {
			return 0, nil, err
		}
		abertas, err := DelegacoesAbertas(f.Dir, id)
		if err != nil {
			return 0, nil, fmt.Errorf("%w: delegações de %s: %v", ErrFonteWIP, id, err)
		}
		if len(abertas) == 0 {
			continue
		}
		if teto == 0 {
			if err := forgeJSONLegivel(f.Dir); err != nil {
				return 0, nil, err
			}
			if teto, err = LimiteDeVoltas(f.Dir); err != nil || teto <= 0 {
				return 0, nil, fmt.Errorf("%w: teto de tentativas ilegível", ErrFonteWIP)
			}
		}
		for _, d := range abertas {
			if d.Tentativas >= teto {
				itens = append(itens, PendenciaHumana{Tipo: TipoParada, Ref: id + "/" + d.ID, Titulo: d.Resumo,
					Desde: d.Atualizada.UTC().Format(time.RFC3339)})
			}
		}
	}
	for i := range itens {
		itens[i] = saneadoWIP(itens[i])
	}
	return len(itens), itens, nil
}

func (f FonteArquivo) emRevisao(id string) ([]PendenciaHumana, error) {
	caminho, err := layout.InitiativeQueue(f.Dir, id)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrFonteWIP, err)
	}
	fi, err := os.Lstat(caminho)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: fila de %s: %v", ErrFonteWIP, id, err)
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxBytesFilaWIP {
		return nil, fmt.Errorf("%w: a fila de %s não é arquivo regular ou passa de %d bytes", ErrFonteWIP, id, maxBytesFilaWIP)
	}
	if err := exigirCampoWIP(caminho, "items", "a fila de "+id); err != nil {
		return nil, err
	}
	q, err := queue.LoadForInitiative(f.Dir, id)
	if err != nil {
		return nil, fmt.Errorf("%w: fila de %s: %v", ErrFonteWIP, id, err)
	}
	desde := fi.ModTime().UTC().Format(time.RFC3339)
	if t, err := time.Parse(time.RFC3339, q.UpdatedAt); err == nil {
		desde = t.UTC().Format(time.RFC3339)
	}
	var out []PendenciaHumana
	for _, it := range q.Items {
		if it.Status == queue.StatusReviewPending {
			out = append(out, PendenciaHumana{Tipo: TipoTaskEmRevisao, Ref: id + "/" + it.TaskID, Titulo: it.Title, Desde: desde})
		}
	}
	return out, nil
}

// ---- fonte de VCS ------------------------------------------------------------------------------

// FonteVCS conta os PRs abertos contra a principal que esperam o dono: o da spec
// (`feat/<iniciativa>`), o de fix (`fix/...`) e, em `no-fim`, o PR final (`...-integracao`). PR de
// task nunca conta aqui: a task em `review_pending` já é contada pela fonte de arquivo, e em
// `no-fim` o PR de task entra na integração (126 RN-16). Só o github é consultado, por argv, com
// prazo; com VCS `nenhum` nunca chama gh nem az.
type FonteVCS struct {
	Dir         string
	VCS         string // nome lido da Constituição da principal
	Principal   string // base dos PRs que contam (nunca o base_branch da árvore)
	NoFim       bool
	Iniciativas []string
	Run         vcs.Runner
}

// Pendentes implementa FonteDePendencias.
func (f FonteVCS) Pendentes(ctx context.Context) (int, []PendenciaHumana, error) {
	switch f.VCS {
	case "nenhum":
		return 0, nil, nil
	case "github":
	default:
		return 0, nil, fmt.Errorf("%w: o VCS %q não tem leitura de PRs", ErrFonteWIP, LimparTextoDelegacao(f.VCS, 40))
	}
	ad, err := vcs.Novo(f.VCS, f.Run)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %v", ErrFonteWIP, err)
	}
	lst, ok := ad.(vcs.ListadorDePRsAbertos)
	if !ok {
		return 0, nil, fmt.Errorf("%w: o adaptador não lê PRs abertos", ErrFonteWIP)
	}
	type resp struct {
		prs []vcs.PRAberto
		err error
	}
	ch := make(chan resp, 1)
	go func() {
		prs, err := lst.ListarPRsAbertos(f.Dir, maxPRsWIP)
		ch <- resp{prs, err}
	}()
	var r resp
	select {
	case r = <-ch:
	case <-ctx.Done():
		return 0, nil, fmt.Errorf("%w: a consulta ao GitHub passou do prazo", ErrFonteWIP)
	}
	if r.err != nil {
		return 0, nil, fmt.Errorf("%w: GitHub: %s", ErrFonteWIP, LimparTextoDelegacao(r.err.Error(), 200))
	}
	if len(r.prs) >= maxPRsWIP {
		return 0, nil, fmt.Errorf("%w: a lista de PRs abertos chegou ao máximo de %d e pode estar cortada", ErrFonteWIP, maxPRsWIP)
	}
	specs := map[string]bool{}
	for _, id := range f.Iniciativas {
		specs["feat/"+id] = true
	}
	var itens []PendenciaHumana
	for _, p := range r.prs {
		if p.Numero <= 0 {
			return 0, nil, fmt.Errorf("%w: PR com número inválido na saída do gh", ErrFonteWIP)
		}
		if f.Principal == "" || p.Base != f.Principal {
			continue
		}
		tipo := ""
		switch {
		case strings.HasPrefix(p.Branch, "fix/"):
			tipo = TipoPRFix
		case specs[p.Branch]:
			tipo = TipoPRSpec
		case f.NoFim && strings.HasPrefix(p.Branch, "feat/") && strings.HasSuffix(p.Branch, "-integracao"):
			tipo = TipoPRFinal
		}
		if tipo == "" {
			continue
		}
		desde := ""
		if t, err := time.Parse(time.RFC3339, p.CriadoEm); err == nil {
			desde = t.UTC().Format(time.RFC3339)
		}
		itens = append(itens, saneadoWIP(PendenciaHumana{Tipo: tipo, Ref: fmt.Sprintf("PR #%d", p.Numero), Titulo: p.Titulo, Desde: desde}))
	}
	return len(itens), itens, nil
}

// ---- verificação do limite ---------------------------------------------------------------------

// EntradaWIP reúne o que ChecarWIP precisa.
type EntradaWIP struct {
	Limite LimiteWIP
	// RiscosAceitos diz se o aviso de riscos foi aceito (linha lida da principal).
	RiscosAceitos bool
	Fonte         FonteDePendencias
}

// ResultadoWIP é o veredito do WIP humano. Itens vem do mais antigo ao mais novo, limitado.
type ResultadoWIP struct {
	Lida        bool              `json:"lida"`
	Limite      string            `json:"limite"`
	Pendentes   int               `json:"pendentes"`
	NoLimite    bool              `json:"no_limite"`
	Recomendada *PendenciaHumana  `json:"recomendada,omitempty"`
	Itens       []PendenciaHumana `json:"itens"`
	Mais        int               `json:"mais,omitempty"`
	Erro        string            `json:"erro,omitempty"`
}

// ChecarWIP conta o que espera o dono e diz se o limite foi atingido (>=). No limite, nenhuma
// delegação nova é liberada. Limite abaixo do padrão ou desligado sem aviso aceito é recusado, e
// fonte com erro (ou contagem inconsistente) também: nenhum dos dois vira "zero pendências".
func ChecarWIP(ctx context.Context, e EntradaWIP) (ResultadoWIP, error) {
	if e.Limite.ExigeAviso() && !e.RiscosAceitos {
		return ResultadoWIP{}, fmt.Errorf("%w (valor %s)", ErrWIPSemAviso, e.Limite)
	}
	if e.Fonte == nil {
		return ResultadoWIP{}, fmt.Errorf("%w: sem fonte de pendências", ErrFonteWIP)
	}
	n, itens, err := e.Fonte.Pendentes(ctx)
	if err != nil {
		if !errors.Is(err, ErrFonteWIP) {
			err = fmt.Errorf("%w: %v", ErrFonteWIP, err)
		}
		return ResultadoWIP{}, err
	}
	if n < 0 || n < len(itens) {
		return ResultadoWIP{}, fmt.Errorf("%w: contagem inconsistente (%d com %d itens)", ErrFonteWIP, n, len(itens))
	}
	itens = append([]PendenciaHumana(nil), itens...)
	for i := range itens {
		itens[i] = saneadoWIP(itens[i])
	}
	ordenarPendencias(itens)
	r := ResultadoWIP{Lida: true, Limite: e.Limite.String(), Pendentes: n, Itens: itens}
	if len(itens) > maxItensWIP {
		r.Itens = itens[:maxItensWIP]
	}
	r.Mais = n - len(r.Itens)
	r.NoLimite = !e.Limite.Desligado && n >= e.Limite.Valor
	if r.NoLimite && len(r.Itens) > 0 {
		primeira := r.Itens[0]
		r.Recomendada = &primeira
	}
	return r, nil
}

// ---- configuração lida da principal ------------------------------------------------------------

// ConfigWIP é o que o WIP humano lê da Constituição da branch principal.
type ConfigWIP struct {
	Limite        LimiteWIP
	VCS           string
	NoFim         bool
	RevisaoHumana string
	Principal     string
}

func limiteDaConstituicao(txt string) (LimiteWIP, error) {
	ms := linhaWIPRe.FindAllStringSubmatch(txt, -1)
	switch len(ms) {
	case 0:
		return LimiteWIP{Valor: vcs.WIPHumanoPadrao}, nil
	case 1:
		return ParseLimiteWIP(ms[0][1])
	}
	return LimiteWIP{}, fmt.Errorf("%w: o campo `WIP humano` aparece %d vezes", ErrLimiteWIPInvalido, len(ms))
}

// LerConfigWIP lê limite, VCS e modo da Constituição da branch principal, nunca da árvore de
// trabalho: o valor na branch da feature não sobrepõe (ADR-0022). O VCS também vem da principal,
// então quem edita a árvore não escolhe "nenhum" para não ser consultado. Sem a principal, com
// valor inválido ou duplicado, erro: nunca o padrão em silêncio.
func LerConfigWIP(dir string) (ConfigWIP, error) {
	txt, ok := lerDaPrincipal(dir, "sdd/memory/constitution.md")
	if !ok {
		return ConfigWIP{}, fmt.Errorf("%w: a Constituição da principal não foi lida", ErrConfigWIP)
	}
	m, err := vcs.LeModosDaBranchBase(txt)
	if err != nil {
		return ConfigWIP{}, fmt.Errorf("%w: %v", ErrConfigWIP, err)
	}
	lim, err := limiteDaConstituicao(txt)
	if err != nil {
		return ConfigWIP{}, fmt.Errorf("%w: %w", ErrConfigWIP, err)
	}
	nome, ok := nomeDaPrincipalWIP(dir)
	if !ok {
		return ConfigWIP{}, fmt.Errorf("%w: a branch principal não foi encontrada", ErrConfigWIP)
	}
	return ConfigWIP{Limite: lim, VCS: m.VCS, NoFim: m.RevisaoHumana == ModoNoFim, RevisaoHumana: m.RevisaoHumana, Principal: nome}, nil
}

// LimiteDaArvore lê o valor do campo na Constituição da árvore de trabalho, só para o registro do
// aviso (o dono altera o campo na própria branch e registra o aceite no mesmo PR).
func LimiteDaArvore(dir string) (LimiteWIP, error) {
	caminho := filepath.Join(dir, "sdd", "memory", "constitution.md")
	fi, err := os.Lstat(caminho)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxBytesConstWIP {
		return LimiteWIP{}, fmt.Errorf("%w: a Constituição da árvore não é um arquivo regular legível", ErrConfigWIP)
	}
	b, err := os.ReadFile(caminho)
	if err != nil {
		return LimiteWIP{}, fmt.Errorf("%w: %v", ErrConfigWIP, err)
	}
	return limiteDaConstituicao(string(b))
}

// FontePadrao monta as fontes de arquivo e de VCS da configuração lida da principal.
func FontePadrao(dir string, cfg ConfigWIP, run vcs.Runner) (FonteDePendencias, error) {
	ids, err := iniciativasDoDisco(dir)
	if err != nil {
		return nil, err
	}
	return JuntarFontes(
		FonteArquivo{Dir: dir, NoFim: cfg.NoFim},
		FonteVCS{Dir: dir, VCS: cfg.VCS, Principal: cfg.Principal, NoFim: cfg.NoFim, Iniciativas: ids, Run: run},
	), nil
}

// RiscosAceitosNaPrincipal diz se alguma linha `WIP humano efetivo: <valor> (riscos aceitos ...)`
// com o mesmo valor está num status.md lido da principal. Com iniciativa vazia olha todas (até
// maxAceiteWIP). O aceite só vale depois do merge do dono; o que está só na árvore não conta.
func RiscosAceitosNaPrincipal(dir, iniciativa string, l LimiteWIP) bool {
	ids := []string{iniciativa}
	if iniciativa == "" {
		todas, err := iniciativasDoDisco(dir)
		if err != nil {
			return false
		}
		ids = todas
	}
	if len(ids) > maxAceiteWIP {
		ids = ids[:maxAceiteWIP]
	}
	for _, id := range ids {
		if !layout.ValidInitiative(id) {
			continue
		}
		txt, ok := lerDaPrincipal(dir, "sdd/discovery/"+id+"/"+layout.StatusFileName)
		if !ok {
			continue
		}
		for _, m := range aceiteWIPRe.FindAllStringSubmatch(txt, -1) {
			if m[1] == l.String() {
				return true
			}
		}
	}
	return false
}

// ---- aviso e registro --------------------------------------------------------------------------

// RiscosDoWIPReduzido são os riscos ditos antes de reduzir ou desligar o limite. O texto é fixo: é
// ele que o dono precisa ler (mesmo padrão do modo sem-humano).
var RiscosDoWIPReduzido = []string{
	"a IA abre trabalho novo enquanto as entregas anteriores esperam leitura;",
	"erros chegam ao dono juntos, e o retrabalho cresce sem um teto humano;",
	"o custo do laço fica sem esse freio.",
}

// AvisoDoWIPReduzido devolve o texto apresentado ao dono; é a fonte única do aviso.
func AvisoDoWIPReduzido(l LimiteWIP) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Registrar o WIP humano em %s (abaixo do padrão %d ou desligado) tem estes riscos:\n", l, vcs.WIPHumanoPadrao)
	for i, r := range RiscosDoWIPReduzido {
		fmt.Fprintf(&b, "  %d. %s\n", i+1, r)
	}
	b.WriteString("Só aceite se aceitar os três. O aceite vira uma linha no status.md e só vale depois do merge.")
	return b.String()
}

// PedidoRegistroWIP descreve o registro do aviso de riscos. Confirmar é o menu (injetado).
type PedidoRegistroWIP struct {
	Iniciativa    string
	Limite        LimiteWIP
	AceitouRiscos bool // --aceitar-riscos
	Yes           bool // --yes: nunca registra
	Terminal      bool
	// RevisaoHumana é o modo da árvore e o da principal: qualquer um deles em sem-humano recusa.
	RevisaoHumana          string
	RevisaoHumanaPrincipal string
	Confirmar              func(titulo string) (bool, error)
	Agora                  time.Time
}

// caminhoDoStatusWIP devolve o status.md da iniciativa; nenhum componente abaixo de dir pode ser
// link simbólico e o alvo precisa ser arquivo regular pequeno (SEG-02).
func caminhoDoStatusWIP(dir, iniciativa string) (string, error) {
	if !layout.ValidInitiative(iniciativa) || len(iniciativa) > 100 {
		return "", fmt.Errorf("%w: iniciativa %q", ErrRegistroWIPInvalido, LimparTextoDelegacao(iniciativa, 60))
	}
	caminho := dir
	for _, parte := range []string{"sdd", "discovery", iniciativa, layout.StatusFileName} {
		caminho = filepath.Join(caminho, parte)
		fi, err := os.Lstat(caminho)
		if err != nil {
			return "", fmt.Errorf("%w: %v", ErrRegistroWIPInvalido, err)
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("%w: %s é link simbólico", ErrRegistroWIPInvalido, parte)
		}
	}
	fi, err := os.Lstat(caminho)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxBytesStatusWIP {
		return "", fmt.Errorf("%w: status.md não é arquivo regular ou passa de %d bytes", ErrRegistroWIPInvalido, maxBytesStatusWIP)
	}
	return caminho, nil
}

// RegistrarWIP grava no status.md da iniciativa a linha do modo efetivo, depois de o dono aceitar
// os riscos em menu. Recusa, sem gravar, quando falta --aceitar-riscos, no modo sem-humano, sem
// terminal, com --yes ou com resposta "não". A gravação é atômica e dentro do projeto.
func RegistrarWIP(dir string, p PedidoRegistroWIP) error {
	if !p.Limite.ExigeAviso() {
		return ErrNadaARegistrarWIP
	}
	if !p.AceitouRiscos {
		return fmt.Errorf("%w: use --aceitar-riscos e confirme no menu", ErrWIPSemAviso)
	}
	if p.RevisaoHumana == vcs.RevisaoSemHumano || p.RevisaoHumanaPrincipal == vcs.RevisaoSemHumano {
		return ErrRegistroWIPSemHumano
	}
	if !p.Terminal || p.Yes || p.Confirmar == nil {
		return ErrRegistroWIPSemTerminal
	}
	if _, err := caminhoDoStatusWIP(dir, p.Iniciativa); err != nil {
		return err
	}
	ok, err := p.Confirmar(AvisoDoWIPReduzido(p.Limite))
	if err != nil {
		return err
	}
	if !ok {
		return ErrRegistroWIPNegado
	}
	// Revalida logo antes de gravar: o menu ficou aberto e o arquivo pode ter mudado.
	caminho, err := caminhoDoStatusWIP(dir, p.Iniciativa)
	if err != nil {
		return err
	}
	atual, err := os.ReadFile(caminho)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrRegistroWIPInvalido, err)
	}
	agora := p.Agora
	if agora.IsZero() {
		agora = time.Now()
	}
	corpo := prefixoWIPRe.ReplaceAllString(string(atual), "")
	if corpo != "" && !strings.HasSuffix(corpo, "\n") {
		corpo += "\n"
	}
	corpo += fmt.Sprintf("WIP humano efetivo: %s (riscos aceitos pelo dono em %s)\n", p.Limite, agora.UTC().Format("2006-01-02"))
	return atomico.GravarArquivo(caminho, []byte(corpo), 0o644)
}

// exigirCampoWIP confere que o JSON em caminho é um objeto com o campo `campo` presente e não nulo.
// `null`, `{}` e campo nulo seriam lidos como "nada pendente" pelos decodificadores e liberariam
// trabalho novo: aqui viram erro de leitura.
func exigirCampoWIP(caminho, campo, nome string) error {
	b, err := os.ReadFile(caminho)
	if err != nil {
		return fmt.Errorf("%w: %s: %v", ErrFonteWIP, nome, err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil || m == nil {
		return fmt.Errorf("%w: %s não é um objeto JSON", ErrFonteWIP, nome)
	}
	raw, ok := m[campo]
	if !ok || strings.TrimSpace(string(raw)) == "null" {
		return fmt.Errorf("%w: %s sem o campo %q", ErrFonteWIP, nome, campo)
	}
	return nil
}

// estadoDelegacoesLegivel confere, se o estado de delegações da iniciativa existe, que ele traz a
// lista `delegacoes` (a leitura estrita do estado já recusa `null` e `{}` pelo schema).
func estadoDelegacoesLegivel(dir, id string) error {
	caminho, err := arquivoDelegacoes(dir, id)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFonteWIP, err)
	}
	if _, err := os.Lstat(caminho); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return exigirCampoWIP(caminho, "delegacoes", "o estado de delegações de "+id)
}

// forgeJSONLegivel recusa um forge.json existente que seja `null` ou vazio: o teto de tentativas
// viria do padrão em silêncio.
func forgeJSONLegivel(dir string) error {
	caminho := layout.ForgeConfigFile(dir)
	b, err := os.ReadFile(caminho)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w: forge.json: %v", ErrFonteWIP, err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil || m == nil {
		return fmt.Errorf("%w: forge.json não é um objeto JSON", ErrFonteWIP)
	}
	return nil
}
