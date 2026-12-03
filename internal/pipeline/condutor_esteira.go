package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/vcs"
)

// A esteira fluida do condutor (feat-126-08, ADR-0035 D-1 a D-4 e D-7): com `Modo de revisão humana
// = no-fim` e `Início automático do Builder = local`, lidos da principal, e a Aprovação da spec na
// principal, as tasks andam sozinhas: despacho por onda, revisão, junção na integração e, no fim, a
// principal entra na integração e o PR final nasce em draft. Quem decide é o Go, sem modelo. A
// confiança vem da principal (origin/<base>), nunca da árvore de trabalho; nada aqui mescla na
// principal; o PR final só sai do draft com parecer conforme do HEAD (pr_final.go, feat-126-10).

// Erros que impedem a esteira de avançar. Em todos, nada é escrito.
var (
	ErrEsteiraSemModos     = errors.New("a esteira fluida exige Modo de revisão humana = no-fim e Início automático do Builder = local na Constituição da principal")
	ErrEsteiraSemAprovacao = errors.New("a iniciativa não tem a Aprovação da spec na principal: o dono mescla o PR da spec primeiro")
	ErrEsteiraSemPrincipal = errors.New("a principal não pôde ser lida")
)

// BaseDaPrincipal é tudo que a esteira lê da principal: o commit, os modos, a aprovação e as specs
// das features. É a única fonte de confiança; a árvore de trabalho só dá a ordem das ondas.
type BaseDaPrincipal struct {
	SHA      string
	Nome     string
	Modos    vcs.Modos
	Aprovada bool
	Features []string // nomes dos arquivos de sdd/discovery/<id>/features/ na principal
	Fixes    []string // nomes dos arquivos de sdd/discovery/<id>/fixes/ na principal
	// FixTasks diz que tasks cada fix da principal cita (IDs lidos do texto do fix).
	FixTasks map[string][]string
	// SpecSHA é o hash da spec de cada task na principal.
	SpecSHA map[string]string
}

// Nomes lista features e fixes da principal; o fix leva o prefixo `fixes/`.
func (b BaseDaPrincipal) Nomes() []string {
	out := append([]string(nil), b.Features...)
	for _, f := range b.Fixes {
		out = append(out, "fixes/"+f)
	}
	return out
}

// referenciaTask diz se o nome (de Nomes) é da task: a spec dela, ou um fix que cita o ID dela.
func (b BaseDaPrincipal) referenciaTask(nome, task string) bool {
	if fix, ok := strings.CutPrefix(nome, "fixes/"); ok {
		if strings.Contains(strings.ToLower(fix), task+"-") {
			return true
		}
		for _, t := range b.FixTasks[fix] {
			if t == task {
				return true
			}
		}
		return false
	}
	return strings.HasPrefix(strings.ToLower(nome), task+"-")
}

// liberadaPeloDono: a retenção só acaba com um nome novo na principal que seja da task (fix ou spec)
// ou com a spec dela alterada. Merge de fix de outra task não libera.
func liberadaPeloDono(task string, cur TaskDaEsteira, base BaseDaPrincipal) bool {
	vistos := map[string]bool{}
	for _, v := range cur.Vistos {
		vistos[v] = true
	}
	for _, n := range base.Nomes() {
		if !vistos[n] && base.referenciaTask(n, task) {
			return true
		}
	}
	return base.SpecSHA[task] != cur.Spec
}

// SituacaoTask é a task como a fila a descreve. Só campos tipados: texto livre da spec, do parecer ou
// do título nunca entra aqui, e nada dito em texto dispara um passo.
type SituacaoTask struct {
	Estado    string // status da fila; vazio quando a task ainda não está nela
	PR        int
	Branch    string
	HeadSHA   string // head_sha do parecer conforme; vazio sem parecer conforme
	Tentativa int
	// Campos tipados da feat-126-09. Nenhum vem de texto livre: a fila e os contratos validados os
	// entregam, e o Go decide a parada.
	JobsFalhos       int                // jobs do Builder que falharam sem entregar
	ChecagemVermelha int                // checagens locais vermelhas antes do PR
	Duvida           bool               // parecer do Reviewer em `duvida`
	PrecisaDoDono    bool               // precisa_do_dono no resultado ou no parecer
	ConflitoDeMerge  bool               // o PR da task conflita
	Ampliacao        *harness.Ampliacao // ampliacao declarada pelo Builder ou pelo Reviewer
}

// Passadas é o que conta para o teto: toda passada sem `conforme`, inclusive job falho e checagem
// local vermelha.
func (s SituacaoTask) Passadas() int { return s.Tentativa + s.JobsFalhos + s.ChecagemVermelha }

// DepsEsteira reúne o mundo que a esteira usa; tudo injetável (TST-04).
type DepsEsteira struct {
	Now       func() time.Time
	Principal func(dir, iniciativa string) (BaseDaPrincipal, error)
	// Plano devolve as ondas da iniciativa já limitadas às features que existem na principal.
	Plano     func(dir, iniciativa string, base BaseDaPrincipal) ([][]Task, error)
	Situacao  func(dir, iniciativa, task string) (SituacaoTask, error)
	Despachar func(dir, iniciativa, task string) error
	// MarcarIntegrada grava na fila que a task entrou na integração (reusa `queue merged`).
	MarcarIntegrada func(dir, iniciativa, task string, pr int, quando time.Time) error
	WIP             func(ctx context.Context, dir string) (ResultadoWIP, error)
	Teto            func(dir string) (int, error)
	Git             GitIntegracao
	VCS             vcs.Adaptador
	// Opcionais (feat-126-09); ausentes, a parte correspondente não roda.
	// Ampliacao detecta pelo Go a ampliação do diff da task, lendo a previsão da principal.
	Ampliacao func(dir, iniciativa, task string, sit SituacaoTask, base BaseDaPrincipal) ([]harness.Ampliacao, error)
	// Fila lista os IDs de task da fila da iniciativa, para achar task fora do plano.
	Fila func(dir, iniciativa string) ([]string, error)
	// Avisar entrega ao dono o motivo e o menu da parada. Falha de aviso não desfaz a parada.
	Avisar func(dir string, p notify.Parada) error
	// Opcionais (feat-126-10); ausentes, a parte correspondente não roda e o PR final fica em draft.
	// ParecerFinal lê o parecer de entrega gravado para o HEAD; PedirRevisao enfileira a revisão
	// dele; ChecagemLocal diz se a checagem local do HEAD está verde; AbrirFix abre o fix por
	// violação ou CI vermelho; AvisarPronto avisa o dono; Reconciliar roda depois do merge do dono.
	ParecerFinal  func(dir, head string) (*ParecerFinal, error)
	PedirRevisao  func(dir, iniciativa string, pr int, head string) error
	ChecagemLocal func(dir, iniciativa, head string) (bool, error)
	AbrirFix      func(dir, iniciativa string, f FixDoPRFinal) error
	AvisarPronto  func(dir string, n notify.Notification) error
	Reconciliar   func(dir, iniciativa string) error
}

// RelatorioEsteira diz o que a passada fez; só texto fixo ou saneado.
type RelatorioEsteira struct {
	Iniciativa string
	Fase       string
	Acoes      []string
	Parada     string
	Retidas    []string // tasks seguradas nesta passada (escopo ou fix); as independentes seguem
}

func (r *RelatorioEsteira) acao(f string, a ...any) {
	r.Acoes = append(r.Acoes, LimparTextoDelegacao(fmt.Sprintf(f, a...), 200))
}

// EntradaInicio é o que decide se uma task pode começar sozinha. Tudo tipado; nenhum texto.
type EntradaInicio struct {
	Modos                    vcs.Modos
	AprovadaNaPrincipal      bool
	DependenciasNaIntegracao bool
	WIP                      ResultadoWIP
	WIPErro                  error
	Tentativas               int
	Teto                     int
	Parada                   string
}

// DecidirInicio diz se a task começa. O início automático exige: os dois valores de modo, a spec
// aprovada na principal, sem parada aberta, dependências já na integração, WIP humano fora do
// limite (e legível) e tentativas abaixo do teto. Devolve o motivo da recusa.
func DecidirInicio(e EntradaInicio) (bool, string) {
	switch {
	case !e.Modos.EsteiraFluida():
		return false, "os dois valores de modo (no-fim e local) não estão na principal"
	case !e.AprovadaNaPrincipal:
		return false, "a spec não está aprovada na principal"
	case e.Parada != SemParada:
		return false, "a esteira está parada (" + e.Parada + ")"
	case !e.DependenciasNaIntegracao:
		return false, "uma dependência ainda não entrou na integração"
	case e.WIPErro != nil:
		return false, "o WIP humano não pôde ser lido"
	case e.WIP.NoLimite:
		return false, "o WIP humano está no limite"
	case e.Teto <= 0 || e.Tentativas >= e.Teto:
		return false, "o teto de tentativas foi atingido"
	}
	return true, ""
}

// AvancarEsteira faz uma passada sobre uma iniciativa. É idempotente: reexecutar depois de uma queda
// retoma do estado em disco e nunca junta a mesma task duas vezes.
func AvancarEsteira(ctx context.Context, dir, iniciativa string, d DepsEsteira) (RelatorioEsteira, error) {
	rel := RelatorioEsteira{Iniciativa: iniciativa}
	if err := ctx.Err(); err != nil {
		return rel, err
	}
	integracao, err := BranchDeIntegracao(iniciativa)
	if err != nil {
		return rel, err
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Principal == nil || d.Plano == nil || d.Situacao == nil || d.Despachar == nil || d.MarcarIntegrada == nil ||
		d.WIP == nil || d.Teto == nil || d.Git == nil || d.VCS == nil {
		return rel, errors.New("a esteira precisa de todas as dependências")
	}
	// 1. A confiança vem da principal. Sem os dois valores ou sem a aprovação, nada avança nem se grava.
	base, err := d.Principal(dir, iniciativa)
	if err != nil {
		return rel, fmt.Errorf("%w: %v", ErrEsteiraSemPrincipal, LimparTextoDelegacao(err.Error(), 160))
	}
	if !base.Modos.EsteiraFluida() {
		return rel, ErrEsteiraSemModos
	}
	if !base.Aprovada {
		return rel, ErrEsteiraSemAprovacao
	}
	if len(base.SHA) < 40 || !hexaSHA.MatchString(base.SHA) || base.Nome == "" {
		return rel, fmt.Errorf("%w: commit da principal inválido", ErrEsteiraSemPrincipal)
	}
	if base.Modos.VCS != "github" && base.Modos.VCS != "nenhum" {
		return rel, fmt.Errorf("o VCS %q não tem esteira fluida", LimparTextoDelegacao(base.Modos.VCS, 30))
	}

	// 2. Uma passada por vez por iniciativa.
	lock, err := adquirirLockDaEsteira(dir, iniciativa, d.Now())
	if err != nil {
		return rel, err
	}
	defer lock()

	// 3. Estado em disco (estrito). Corrompido não avança.
	est, err := LerEsteira(dir, iniciativa)
	if err != nil {
		return rel, err
	}
	deps := DepsIntegracao{VCS: d.VCS, Git: d.Git, Principal: base.Nome}
	salvar := func() error { return GravarEsteira(dir, est, d.Now()) }
	if est == nil {
		if err := criarIntegracao(d, integracao, base); err != nil {
			return rel, err
		}
		est = &EstadoEsteira{Iniciativa: iniciativa, Fase: FaseConstruindo, Aprovacao: base.SHA, Integracao: integracao, Tasks: map[string]TaskDaEsteira{}}
		if err := salvar(); err != nil {
			return rel, err
		}
		rel.acao("a integração %s nasceu da principal %s", integracao, curtoSHA(base.SHA))
	}
	rel.Fase, rel.Parada = est.Fase, est.Parada
	if est.Parada != SemParada {
		rel.acao("parada (%s): a esteira espera o dono", est.Parada)
		return rel, nil
	}

	if est.Fase == FaseConstruindo {
		if err := construir(ctx, dir, d, deps, base, est, salvar, &rel); err != nil {
			return rel, err
		}
	}
	if est.Fase == FaseIntegrando && est.Parada == SemParada {
		if err := integrarEFechar(dir, d, deps, base, est, salvar, &rel); err != nil {
			return rel, err
		}
	}
	jaAguardava := est.Fase == FaseAguardandoMerge
	if est.Fase == FasePRFinal && est.Parada == SemParada {
		if err := abrirPRFinal(dir, d, base, est, salvar, &rel); err != nil {
			return rel, err
		}
	}
	// O PR que acabou de abrir só é conduzido na passada seguinte: o GitHub ainda pode não mostrá-lo.
	if jaAguardava && est.Parada == SemParada {
		if err := conduzirPRFinal(dir, d, base, est, salvar, &rel); err != nil {
			return rel, err
		}
	}
	rel.Fase, rel.Parada = est.Fase, est.Parada
	return rel, nil
}

func criarIntegracao(d DepsEsteira, integracao string, base BaseDaPrincipal) error {
	if !destinoValido(integracao, base.Nome) {
		return fmt.Errorf("%w: %q", ErrJuncaoDestino, integracao)
	}
	if !d.Git.RefExiste("refs/heads/" + integracao) {
		if err := d.Git.CriarBranch(integracao, base.SHA); err != nil {
			return fmt.Errorf("criar a integração: %w", err)
		}
	}
	if d.VCS.Nome() != "nenhum" {
		if err := d.Git.Publicar(integracao); err != nil {
			return fmt.Errorf("publicar a integração: %w", err)
		}
	}
	return nil
}

// construir despacha as tasks da onda atual cujas dependências já estão na integração e junta as
// aprovadas. Avança de onda quando todas entram, e passa à fase `integrando` quando acabam as ondas.
// Task retida (escopo ou fix) segura só ela e as dependentes: as independentes seguem (feat-126-09).
func construir(ctx context.Context, dir string, d DepsEsteira, deps DepsIntegracao, base BaseDaPrincipal, est *EstadoEsteira, salvar func() error, rel *RelatorioEsteira) error {
	ondas, err := d.Plano(dir, est.Iniciativa, base)
	if err != nil {
		return fmt.Errorf("ler o plano: %w", err)
	}
	teto, err := d.Teto(dir)
	if err != nil {
		return fmt.Errorf("ler o teto de tentativas: %w", err)
	}
	if err := reterForaDoPlano(dir, d, base, est, ondas, salvar, rel); err != nil {
		return err
	}
	// Reabertura e liberação valem para task de onda já fechada: confere as integradas e as retidas.
	for _, onda := range ondas {
		for _, t := range onda {
			if c, ok := est.Tasks[t.ID]; ok && (c.Estado == estadoTaskIntegrada || c.Retida != SemParada) {
				parou, err := passoDaTask(ctx, dir, d, deps, base, est, t, false, false, teto, salvar, rel)
				if err != nil {
					return err
				}
				if parou {
					return salvar()
				}
			}
		}
	}
	for est.Onda < len(ondas) {
		if err := ctx.Err(); err != nil {
			return err
		}
		onda := ondas[est.Onda]
		for _, t := range onda {
			if _, ok := est.Tasks[t.ID]; !ok {
				est.Tasks[t.ID] = TaskDaEsteira{Estado: estadoTaskPendente}
			}
		}
		// "Mesclada" vale na integração (126-08): a onda e as dependências leem o quadro da esteira.
		resumo, _, err := ContinuarPorOnda(ondas, quadroDaEsteira(est, ondas))
		if err != nil {
			return fmt.Errorf("ler a onda: %w", err)
		}
		liberadas := map[string]bool{}
		for _, id := range resumo.PodeComecar {
			liberadas[id] = true
		}
		seg := seguradas(est, ondas)
		for _, t := range onda {
			lib := liberadas[t.ID] || (len(seg) > 0 && !seg[t.ID] && dependenciasIntegradas(est, t))
			parou, err := passoDaTask(ctx, dir, d, deps, base, est, t, lib, seg[t.ID], teto, salvar, rel)
			if err != nil {
				return err
			}
			if parou {
				return salvar()
			}
		}
		fechou := true
		for _, t := range onda {
			if c := est.Tasks[t.ID]; c.Estado != estadoTaskIntegrada || c.Retida != SemParada {
				fechou = false
			}
		}
		if !fechou {
			if len(seg) > 0 {
				if err := adiantarIndependentes(ctx, dir, d, deps, base, est, ondas, seg, teto, salvar, rel); err != nil {
					return err
				}
			}
			return salvar()
		}
		est.Onda++
		rel.acao("onda %d integrada", est.Onda)
		if err := salvar(); err != nil {
			return err
		}
	}
	est.Fase = FaseIntegrando
	return salvar()
}

// adiantarIndependentes deixa seguir, nas ondas seguintes, só a task que não depende (nem
// transitivamente) de task retida e cujas dependências já estão integradas.
func adiantarIndependentes(ctx context.Context, dir string, d DepsEsteira, deps DepsIntegracao, base BaseDaPrincipal, est *EstadoEsteira, ondas [][]Task, seg map[string]bool, teto int, salvar func() error, rel *RelatorioEsteira) error {
	for j := est.Onda + 1; j < len(ondas); j++ {
		for _, t := range ondas[j] {
			if seg[t.ID] || !dependenciasIntegradas(est, t) {
				continue
			}
			if _, ok := est.Tasks[t.ID]; !ok {
				est.Tasks[t.ID] = TaskDaEsteira{Estado: estadoTaskPendente}
			}
			parou, err := passoDaTask(ctx, dir, d, deps, base, est, t, true, false, teto, salvar, rel)
			if err != nil {
				return err
			}
			if parou {
				return nil
			}
		}
	}
	return nil
}

// dependenciasIntegradas diz se toda dependência da task entrou na integração e não está retida.
func dependenciasIntegradas(est *EstadoEsteira, t Task) bool {
	for _, dep := range t.DependsOn {
		c := est.Tasks[dep]
		if c.Estado != estadoTaskIntegrada || c.Retida != SemParada {
			return false
		}
	}
	return true
}

// seguradas devolve as tasks retidas mais todas as que dependem delas, direta ou transitivamente.
func seguradas(est *EstadoEsteira, ondas [][]Task) map[string]bool {
	seg := map[string]bool{}
	for id, t := range est.Tasks {
		if t.Retida != SemParada {
			seg[id] = true
		}
	}
	for mudou := len(seg) > 0; mudou; {
		mudou = false
		for _, onda := range ondas {
			for _, t := range onda {
				if seg[t.ID] {
					continue
				}
				for _, dep := range t.DependsOn {
					if seg[dep] {
						seg[t.ID] = true
						mudou = true
						break
					}
				}
			}
		}
	}
	return seg
}

// reterForaDoPlano segura a task que está na fila mas não no plano aprovado (ampliação de escopo).
func reterForaDoPlano(dir string, d DepsEsteira, base BaseDaPrincipal, est *EstadoEsteira, ondas [][]Task, salvar func() error, rel *RelatorioEsteira) error {
	if d.Fila == nil {
		return nil
	}
	fila, err := d.Fila(dir, est.Iniciativa)
	if err != nil {
		return fmt.Errorf("ler a fila: %w", err)
	}
	for _, id := range ForaDoPlano(fila, ondas) {
		cur, ok := est.Tasks[id]
		if !taskDaEsteiraRe.MatchString(id) || cur.Retida != SemParada {
			continue
		}
		if !ok {
			cur = TaskDaEsteira{Estado: estadoTaskPendente}
		}
		est.Tasks[id] = cur
		if err := reter(dir, d, base, est, id, ParadaEscopo, harness.AmpliacaoTaskForaDoPlano, salvar, rel); err != nil {
			return err
		}
	}
	return nil
}

// quadroDaEsteira traduz o estado da esteira para o quadro de ondas: integrada vale como mesclada,
// salvo a retida, que ainda não vale para quem depende dela.
func quadroDaEsteira(est *EstadoEsteira, ondas [][]Task) map[string]string {
	q := map[string]string{}
	for _, onda := range ondas {
		for _, t := range onda {
			c := est.Tasks[t.ID]
			switch {
			case c.Retida != SemParada:
				q[t.ID] = OndaEmAndamento
			case c.Estado == estadoTaskIntegrada:
				q[t.ID] = TaskMesclada
			case c.Estado == estadoTaskDespachada, c.Estado == estadoTaskJuntando:
				q[t.ID] = OndaEmAndamento
			default:
				q[t.ID] = TaskPendente
			}
		}
	}
	return q
}

// pararEsteira é a parada da iniciativa inteira (teto ou informação): grava o motivo, relata e avisa
// o dono uma vez. O estado fica no disco; a passada seguinte só espera.
func pararEsteira(dir string, d DepsEsteira, est *EstadoEsteira, motivo, task string, rel *RelatorioEsteira) {
	est.Parada = motivo
	avisarDono(dir, d, notify.Parada{Motivo: motivo, Iniciativa: est.Iniciativa, Task: task}, rel)
}

// reter segura uma task (e, por dependência, as que dependem dela) até o dono mesclar na principal.
func reter(dir string, d DepsEsteira, base BaseDaPrincipal, est *EstadoEsteira, id, retida, tipo string, salvar func() error, rel *RelatorioEsteira) error {
	cur := est.Tasks[id]
	cur.Retida, cur.Tipo, cur.Vistos, cur.Spec = retida, tipo, base.Nomes(), base.SpecSHA[id]
	if len(cur.Vistos) > maxVistosDaEsteira {
		cur.Vistos = cur.Vistos[:maxVistosDaEsteira]
	}
	est.Tasks[id] = cur
	rel.Retidas = append(rel.Retidas, id)
	if err := salvar(); err != nil {
		return err
	}
	rel.acao("%s retida (%s): espera o merge do dono, as independentes seguem", id, retida)
	avisarDono(dir, d, notify.Parada{Motivo: retida, Iniciativa: est.Iniciativa, Task: id, Tipo: tipo}, rel)
	return nil
}

func avisarDono(dir string, d DepsEsteira, p notify.Parada, rel *RelatorioEsteira) {
	if d.Avisar == nil {
		return
	}
	if err := d.Avisar(dir, p); err != nil {
		rel.acao("o aviso ao dono falhou: %s", LimparTextoDelegacao(err.Error(), 80))
	}
}

// retencaoDaCorrecao classifica a correção (ADR-0035 D-6): em task já integrada, ou que amplia o
// escopo, é fix e pede o merge do dono; sem isso é retrabalho, dentro do teto e sem nova aprovação.
func retencaoDaCorrecao(integrada, amplia bool) string {
	switch {
	case integrada:
		return RetidaPorFix
	case amplia:
		return ParadaEscopo
	}
	return SemParada
}

var estadosDeReabertura = map[string]bool{
	queue.StatusQueued: true, queue.StatusBuilding: true, queue.StatusReviewPending: true,
	queue.StatusChangesRequested: true, queue.StatusBlocked: true,
}

// passoDaTask avança uma task. Devolve parou=true quando a esteira entrou em parada.
func passoDaTask(ctx context.Context, dir string, d DepsEsteira, deps DepsIntegracao, base BaseDaPrincipal, est *EstadoEsteira, t Task, liberada, segurada bool, teto int, salvar func() error, rel *RelatorioEsteira) (bool, error) {
	cur := est.Tasks[t.ID]
	sit, err := d.Situacao(dir, est.Iniciativa, t.ID)
	if err != nil {
		return false, fmt.Errorf("ler a task %s: %w", t.ID, err)
	}
	// Retida: só o dono libera, e só com algo novo mesclado na principal.
	if cur.Retida != SemParada {
		if !liberadaPeloDono(t.ID, cur, base) {
			return false, nil
		}
		cur.Liberada = cur.Tipo
		if cur.Retida == RetidaPorFix {
			cur.Liberada = RetidaPorFix
		}
		cur.Retida, cur.Tipo, cur.Vistos, cur.Spec = SemParada, "", nil, ""
		est.Tasks[t.ID] = cur
		rel.acao("%s liberada: o dono mesclou na principal", t.ID)
		if err := salvar(); err != nil {
			return false, err
		}
	}
	if cur.Estado == estadoTaskIntegrada {
		switch {
		case sit.Estado == queue.StatusMerged && cur.Liberada == RetidaPorFix:
			cur.Liberada = SemParada
			est.Tasks[t.ID] = cur
			return false, salvar()
		case estadosDeReabertura[sit.Estado] && cur.Liberada != RetidaPorFix:
			// Task integrada que volta ao trabalho não tem retrabalho: é fix.
			return false, reter(dir, d, base, est, t.ID, retencaoDaCorrecao(true, false), "", salvar, rel)
		}
		return false, nil
	}
	if segurada {
		return false, nil // depende de task retida: espera o merge do dono
	}
	// Ampliação: declarada (dado conferido) ou detectada pelo Go na principal e no diff.
	amp := sit.Ampliacao
	if amp != nil && !harness.TipoDeAmpliacaoValido(amp.Tipo) {
		pararEsteira(dir, d, est, ParadaInformacao, t.ID, rel)
		rel.acao("%s declarou uma ampliação ilegível: o dono decide", t.ID)
		return true, nil
	}
	if amp != nil && amp.Tipo == cur.Liberada {
		amp = nil // já aprovada pelo dono
	}
	if amp == nil && d.Ampliacao != nil && sit.Estado != "" && sit.Estado != queue.StatusMerged && (sit.PR > 0 || sit.Branch != "") {
		achadas, err := d.Ampliacao(dir, est.Iniciativa, t.ID, sit, base)
		if err != nil {
			return false, fmt.Errorf("conferir o escopo de %s: %w", t.ID, err)
		}
		for i := range achadas {
			if achadas[i].Tipo != cur.Liberada {
				amp = &achadas[i]
				break
			}
		}
	}
	if amp != nil {
		return false, reter(dir, d, base, est, t.ID, retencaoDaCorrecao(false, true), amp.Tipo, salvar, rel)
	}
	passadas := sit.Passadas()
	switch {
	case sit.PrecisaDoDono || sit.Duvida || sit.ConflitoDeMerge:
		pararEsteira(dir, d, est, ParadaInformacao, t.ID, rel)
		rel.acao("%s precisa do dono: informação, dúvida ou conflito", t.ID)
		return true, nil
	case sit.Estado == queue.StatusBlocked:
		pararEsteira(dir, d, est, ParadaInformacao, t.ID, rel)
		rel.acao("%s bloqueada: falta informação do dono", t.ID)
		return true, nil
	case (sit.Estado == queue.StatusChangesRequested || sit.Estado == queue.StatusQueued) && teto > 0 && passadas >= teto:
		pararEsteira(dir, d, est, ParadaTentativas, t.ID, rel)
		rel.acao("%s no teto de passadas sem conforme (%d)", t.ID, teto)
		return true, nil
	case cur.Estado == estadoTaskJuntando:
		// Retomada: a junção começou e a esteira caiu. Juntar confere se o HEAD já está na integração
		// antes de mesclar, então repetir nunca mescla duas vezes.
		return juntarOuParar(dir, d, deps, est, t.ID, cur.HeadSHA, cur.PR, sit.Branch, salvar, rel)
	case sit.Estado == queue.StatusApproved && sit.HeadSHA != "":
		pr := sit.PR
		cur.Estado, cur.HeadSHA, cur.PR = estadoTaskJuntando, sit.HeadSHA, pr
		est.Tasks[t.ID] = cur
		if err := salvar(); err != nil {
			return false, err
		}
		return juntarOuParar(dir, d, deps, est, t.ID, sit.HeadSHA, pr, sit.Branch, salvar, rel)
	case sit.Estado == queue.StatusMerged:
		// A fila já diz mesclada, mas a esteira só confia no que ela mesma juntou e conferiu.
		return false, nil
	case sit.Estado != "" || cur.Estado == estadoTaskDespachada:
		return false, nil // em andamento: o Builder e o Reviewer cuidam
	}
	// Task ainda fora da fila: início automático.
	wip, werr := d.WIP(ctx, dir)
	ok, motivo := DecidirInicio(EntradaInicio{
		Modos: base.Modos, AprovadaNaPrincipal: base.Aprovada, DependenciasNaIntegracao: liberada,
		WIP: wip, WIPErro: werr, Tentativas: passadas, Teto: teto, Parada: est.Parada,
	})
	if !ok {
		rel.acao("%s não começa: %s", t.ID, motivo)
		return false, nil
	}
	if err := d.Despachar(dir, est.Iniciativa, t.ID); err != nil {
		return false, fmt.Errorf("despachar %s: %w", t.ID, err)
	}
	cur.Estado = estadoTaskDespachada
	est.Tasks[t.ID] = cur
	rel.acao("%s despachada", t.ID)
	return false, salvar()
}

// juntarOuParar junta a task; conflito de merge é parada por informação, não erro.
func juntarOuParar(dir string, d DepsEsteira, deps DepsIntegracao, est *EstadoEsteira, id, head string, pr int, branch string, salvar func() error, rel *RelatorioEsteira) (bool, error) {
	err := juntarTask(dir, d, deps, est, id, head, pr, branch, salvar, rel)
	if errors.Is(err, ErrConflitoDeJuncao) {
		pararEsteira(dir, d, est, ParadaInformacao, id, rel)
		rel.acao("%s conflita na integração: o dono resolve", id)
		return true, nil
	}
	return false, err
}

func juntarTask(dir string, d DepsEsteira, deps DepsIntegracao, est *EstadoEsteira, id, head string, pr int, branch string, salvar func() error, rel *RelatorioEsteira) error {
	res, err := Juntar(dir, PedidoJuncao{Iniciativa: est.Iniciativa, PR: pr, Branch: branch, Metodo: vcs.MetodoMerge, HeadParecer: head}, deps)
	if err != nil {
		return fmt.Errorf("juntar %s: %w", id, err)
	}
	if err := d.MarcarIntegrada(dir, est.Iniciativa, id, pr, d.Now()); err != nil {
		return fmt.Errorf("marcar %s na fila: %w", id, err)
	}
	cur := est.Tasks[id]
	cur.Estado = estadoTaskIntegrada
	est.Tasks[id] = cur
	if res.JaIntegrada {
		rel.acao("%s já estava na integração", id)
	} else {
		rel.acao("%s entrou na integração", id)
	}
	return salvar()
}

// integrarEFechar traz a principal para a integração por merge, confere que todo HEAD aprovado
// está nela e abre o PR final em draft. Nunca mescla na principal nem tira o PR do draft.
func integrarEFechar(dir string, d DepsEsteira, deps DepsIntegracao, base BaseDaPrincipal, est *EstadoEsteira, salvar func() error, rel *RelatorioEsteira) error {
	if err := d.Git.Buscar(); err != nil && d.VCS.Nome() != "nenhum" {
		return fmt.Errorf("buscar o remoto: %w", err)
	}
	if err := TrazerPrincipal(deps, est.Iniciativa, base.SHA); err != nil {
		return err
	}
	heads := map[string]string{}
	for id, t := range est.Tasks {
		if t.HeadSHA != "" {
			heads[id] = t.HeadSHA
		}
	}
	if err := ConferirAprovados(deps, est.Integracao, heads); err != nil {
		return err
	}
	rel.acao("a principal entrou na integração e %d commits aprovados estão nela", len(heads))
	est.Fase = FasePRFinal
	return salvar()
}

// abrirPRFinal abre (ou reencontra) o PR final em draft. A fase `pr_final` é retomável: falha
// transitória do gh deixa a fase no disco e a passada seguinte repete procurar e criar, sem duplicar.
func abrirPRFinal(dir string, d DepsEsteira, base BaseDaPrincipal, est *EstadoEsteira, salvar func() error, rel *RelatorioEsteira) error {
	if d.VCS.Nome() == "nenhum" {
		est.Fase = FaseAguardandoMerge
		rel.acao("VCS nenhum: a branch %s fica pronta para o merge local do dono", est.Integracao)
		return salvar()
	}
	pr, err := d.VCS.ProcurarPRAberto(dir, est.Integracao)
	if err != nil {
		return fmt.Errorf("procurar o PR final: %w", err)
	}
	if pr == nil {
		ondas, err := d.Plano(dir, est.Iniciativa, base)
		if err != nil {
			return fmt.Errorf("ler o plano para o corpo do PR final: %w", err)
		}
		corpo, err := CorpoDoPRFinal(est, ondas)
		if err != nil {
			return err
		}
		novo, err := d.VCS.CriarPRDraft(dir, vcs.NovoPR{
			Base: base.Nome, Branch: est.Integracao,
			Titulo: "feat(" + est.Iniciativa + "): esteira fluida, PR final",
			Corpo:  corpo,
		})
		if err != nil {
			return fmt.Errorf("abrir o PR final: %w", err)
		}
		pr = &novo
	}
	if pr.Base != "" && pr.Base != base.Nome {
		return fmt.Errorf("%w: o PR final tem base %q, não a principal", ErrJuncaoDestino, LimparTextoDelegacao(pr.Base, 40))
	}
	est.PRFinal = pr.Numero
	est.Fase = FaseAguardandoMerge
	rel.acao("PR final #%d aberto em draft", pr.Numero)
	return salvar()
}

func adquirirLockDaEsteira(dir, iniciativa string, now time.Time) (func(), error) {
	l, err := harness.AdquirirLock(dirDosLocksDaEsteira(dir), iniciativa, fmt.Sprintf("esteira-%d", os.Getpid()), 2*time.Minute, now)
	if err != nil {
		return nil, fmt.Errorf("a esteira de %s já está em passada: %w", iniciativa, err)
	}
	return func() { _ = l.Liberar() }, nil
}

// ---- várias iniciativas, na ordem do ID ----------------------------------------------------------

// idNumerico devolve o número do começo do ID da iniciativa (`126-...` → 126).
func idNumerico(ini string) int {
	n, _ := strconv.Atoi(strings.SplitN(ini, "-", 2)[0])
	return n
}

// OrdemDasIniciativas ordena os IDs pelo número e, em empate, pelo nome: 99 vem antes de 126.
func OrdemDasIniciativas(ids []string) []string {
	out := append([]string(nil), ids...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := idNumerico(out[i]), idNumerico(out[j])
		if a != b {
			return a < b
		}
		return out[i] < out[j]
	})
	return out
}

// AvancarTodas avança, na ordem do ID, as iniciativas com a aprovação na principal. Iniciativa sem os
// dois valores de modo ou sem aprovação fica de fora sem erro (é o caso normal); outro erro é
// relatado e não impede as demais. Devolve um aviso por problema.
func AvancarTodas(ctx context.Context, dir string, d DepsEsteira) ([]RelatorioEsteira, []string) {
	ids, err := iniciativasDoDisco(dir)
	if err != nil {
		return nil, []string{"esteira: " + LimparTextoDelegacao(err.Error(), 160)}
	}
	var rels []RelatorioEsteira
	var avisos []string
	for _, id := range OrdemDasIniciativas(ids) {
		if err := ctx.Err(); err != nil {
			break
		}
		r, err := AvancarEsteira(ctx, dir, id, d)
		switch {
		case err == nil:
			rels = append(rels, r)
		case errors.Is(err, ErrEsteiraSemModos), errors.Is(err, ErrEsteiraSemAprovacao):
		default:
			avisos = append(avisos, "esteira "+id+": "+LimparTextoDelegacao(err.Error(), 160))
		}
	}
	return rels, avisos
}

// ---- dependências reais ----------------------------------------------------------------------------

// LerBaseDaPrincipal lê da principal (com um `git fetch`) o commit, os modos, a aprovação da
// iniciativa e a lista de features. Nada vem da árvore de trabalho.
func LerBaseDaPrincipal(dir, iniciativa string) (BaseDaPrincipal, error) {
	if !layout.ValidInitiative(iniciativa) {
		return BaseDaPrincipal{}, errors.New("iniciativa inválida")
	}
	p, ok := gate.LePrincipal(dir, true)
	if !ok {
		return BaseDaPrincipal{}, errors.New("a branch principal não foi encontrada")
	}
	sha, ok := p.Commit()
	if !ok {
		return BaseDaPrincipal{}, errors.New("o commit da principal não foi lido")
	}
	txt, ok := p.Arquivo(caminhoConstituicao)
	if !ok {
		return BaseDaPrincipal{}, errors.New("a Constituição da principal não foi lida")
	}
	modos, err := vcs.LeModosDaBranchBase(txt)
	if err != nil {
		return BaseDaPrincipal{}, err
	}
	b := BaseDaPrincipal{SHA: sha, Nome: p.Nome(), Modos: modos}
	if status, ok := p.Arquivo("sdd/discovery/" + iniciativa + "/" + layout.StatusFileName); ok {
		b.Aprovada = gate.LeGate1DoStatus(status).Aprovado()
	}
	if feats, ok := p.Lista("sdd/discovery/" + iniciativa + "/features"); ok {
		b.Features = feats
	}
	pasta := "sdd/discovery/" + iniciativa
	b.SpecSHA = map[string]string{}
	for _, f := range b.Features {
		if m := taskFileRe.FindStringSubmatch(f); m != nil {
			if txt, ok := p.Arquivo(pasta + "/features/" + f); ok {
				soma := sha256.Sum256([]byte(txt))
				b.SpecSHA[m[1]] = hex.EncodeToString(soma[:])
			}
		}
	}
	if fixes, ok := p.Lista(pasta + "/fixes"); ok {
		b.Fixes = fixes
		b.FixTasks = map[string][]string{}
		for i, f := range fixes {
			if i >= maxFixesLidos {
				break
			}
			if txt, ok := p.Arquivo(pasta + "/fixes/" + f); ok {
				b.FixTasks[f] = tasksCitadas(txt)
			}
		}
	}
	return b, nil
}

// PlanoDaEsteira lê as ondas da árvore de trabalho e descarta as tasks cuja spec não está na
// principal: só o que o dono aprovou entra, mesmo que alguém acrescente um arquivo na árvore.
func PlanoDaEsteira(maxParalelo int) func(dir, iniciativa string, base BaseDaPrincipal) ([][]Task, error) {
	return func(dir, iniciativa string, base BaseDaPrincipal) ([][]Task, error) {
		pasta, err := layout.Initiative(dir, iniciativa)
		if err != nil {
			return nil, err
		}
		ondas, err := PlanWaves(filepath.Join(pasta, "features"), maxParalelo)
		if err != nil {
			return nil, err
		}
		naPrincipal := map[string]bool{}
		for _, f := range base.Features {
			if m := taskFileRe.FindStringSubmatch(f); m != nil {
				naPrincipal[m[1]] = true
			}
		}
		var out [][]Task
		for _, onda := range ondas {
			var ok []Task
			for _, t := range onda {
				if naPrincipal[t.ID] {
					ok = append(ok, t)
				}
			}
			if len(ok) > 0 {
				out = append(out, ok)
			}
		}
		return out, nil
	}
}

// SituacaoDaFila lê a task na fila da iniciativa. O head_sha só vale com parecer `conforme` da
// entrega; qualquer outro parecer o deixa vazio.
func SituacaoDaFila(dir, iniciativa, task string) (SituacaoTask, error) {
	q, err := queue.LoadForInitiative(dir, iniciativa)
	if err != nil {
		return SituacaoTask{}, err
	}
	for _, it := range q.Items {
		if normalizarIdTask(it.TaskID) != task {
			continue
		}
		s := SituacaoTask{Estado: it.Status, PR: it.PR, Tentativa: it.Attempts, PrecisaDoDono: it.PrecisaDoDono, Ampliacao: it.Ampliacao}
		if v := it.GovernanceVerdict; v != nil && v.Veredito == harness.VereditoConforme && v.Ponto != harness.PontoSpec && len(v.HeadSHA) >= 40 {
			s.HeadSHA = v.HeadSHA
		}
		if v := it.GovernanceVerdict; v != nil && it.Status != queue.StatusMerged {
			s.Duvida = v.Veredito == harness.VereditoDuvida && v.Ponto != harness.PontoSpec
			s.PrecisaDoDono = s.PrecisaDoDono || v.PrecisaDoDono
			if s.Ampliacao == nil {
				s.Ampliacao = v.Ampliacao
			}
		}
		return s, nil
	}
	return SituacaoTask{}, nil
}

// maxFixesLidos limita quantos fixes da principal têm o texto lido por passada.
const maxFixesLidos = 300

var reTaskCitada = regexp.MustCompile(`feat-[a-z0-9]+-[0-9]{2}[a-z]?\b`)

// tasksCitadas devolve, sem repetir, os IDs de task citados no texto.
func tasksCitadas(txt string) []string {
	vistos := map[string]bool{}
	var out []string
	for _, id := range reTaskCitada.FindAllString(strings.ToLower(txt), -1) {
		if !vistos[id] {
			vistos[id] = true
			out = append(out, id)
		}
	}
	return out
}
