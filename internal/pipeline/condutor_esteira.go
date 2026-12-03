package pipeline

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/vcs"
)

// A esteira fluida do condutor (feat-126-08, ADR-0035 D-1 a D-4 e D-7): com `Modo de revisão humana
// = no-fim` e `Início automático do Builder = local`, lidos da principal, e a Aprovação da spec na
// principal, as tasks andam sozinhas: despacho por onda, revisão, junção na integração e, no fim, a
// principal entra na integração e o PR final nasce em draft. Quem decide é o Go, sem modelo. A
// confiança vem da principal (origin/<base>), nunca da árvore de trabalho; nada aqui mescla na
// principal nem tira o PR final do draft (isso é do dono e da feat-126-10).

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
}

// SituacaoTask é a task como a fila a descreve. Só campos tipados: texto livre da spec, do parecer ou
// do título nunca entra aqui, e nada dito em texto dispara um passo.
type SituacaoTask struct {
	Estado    string // status da fila; vazio quando a task ainda não está nela
	PR        int
	Branch    string
	HeadSHA   string // head_sha do parecer conforme; vazio sem parecer conforme
	Tentativa int
}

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
}

// RelatorioEsteira diz o que a passada fez; só texto fixo ou saneado.
type RelatorioEsteira struct {
	Iniciativa string
	Fase       string
	Acoes      []string
	Parada     string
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
	if est.Fase == FasePRFinal && est.Parada == SemParada {
		if err := abrirPRFinal(dir, d, base, est, salvar, &rel); err != nil {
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
func construir(ctx context.Context, dir string, d DepsEsteira, deps DepsIntegracao, base BaseDaPrincipal, est *EstadoEsteira, salvar func() error, rel *RelatorioEsteira) error {
	ondas, err := d.Plano(dir, est.Iniciativa, base)
	if err != nil {
		return fmt.Errorf("ler o plano: %w", err)
	}
	teto, err := d.Teto(dir)
	if err != nil {
		return fmt.Errorf("ler o teto de tentativas: %w", err)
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
		for _, t := range onda {
			parou, err := passoDaTask(ctx, dir, d, deps, base, est, t, liberadas[t.ID], teto, salvar, rel)
			if err != nil {
				return err
			}
			if parou {
				return salvar()
			}
		}
		fechou := true
		for _, t := range onda {
			if est.Tasks[t.ID].Estado != estadoTaskIntegrada {
				fechou = false
			}
		}
		if !fechou {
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

// quadroDaEsteira traduz o estado da esteira para o quadro de ondas: integrada vale como mesclada.
func quadroDaEsteira(est *EstadoEsteira, ondas [][]Task) map[string]string {
	q := map[string]string{}
	for _, onda := range ondas {
		for _, t := range onda {
			switch est.Tasks[t.ID].Estado {
			case estadoTaskIntegrada:
				q[t.ID] = TaskMesclada
			case estadoTaskDespachada, estadoTaskJuntando:
				q[t.ID] = OndaEmAndamento
			default:
				q[t.ID] = TaskPendente
			}
		}
	}
	return q
}

// passoDaTask avança uma task. Devolve parou=true quando a esteira entrou em parada.
func passoDaTask(ctx context.Context, dir string, d DepsEsteira, deps DepsIntegracao, base BaseDaPrincipal, est *EstadoEsteira, t Task, liberada bool, teto int, salvar func() error, rel *RelatorioEsteira) (bool, error) {
	cur := est.Tasks[t.ID]
	if cur.Estado == estadoTaskIntegrada {
		return false, nil
	}
	sit, err := d.Situacao(dir, est.Iniciativa, t.ID)
	if err != nil {
		return false, fmt.Errorf("ler a task %s: %w", t.ID, err)
	}
	switch {
	case cur.Estado == estadoTaskJuntando:
		// Retomada: a junção começou e a esteira caiu. Juntar confere se o HEAD já está na integração
		// antes de mesclar, então repetir nunca mescla duas vezes.
		return false, juntarTask(dir, d, deps, est, t.ID, cur.HeadSHA, cur.PR, sit.Branch, salvar, rel)
	case sit.Estado == queue.StatusApproved && sit.HeadSHA != "":
		pr := sit.PR
		cur.Estado, cur.HeadSHA, cur.PR = estadoTaskJuntando, sit.HeadSHA, pr
		est.Tasks[t.ID] = cur
		if err := salvar(); err != nil {
			return false, err
		}
		return false, juntarTask(dir, d, deps, est, t.ID, sit.HeadSHA, pr, sit.Branch, salvar, rel)
	case sit.Estado == queue.StatusMerged:
		// A fila já diz mesclada, mas a esteira só confia no que ela mesma juntou e conferiu.
		return false, nil
	case sit.Estado == queue.StatusBlocked:
		est.Parada = ParadaInformacao
		rel.acao("%s bloqueada: falta informação do dono", t.ID)
		return true, nil
	case sit.Estado == queue.StatusChangesRequested && teto > 0 && sit.Tentativa >= teto:
		est.Parada = ParadaTentativas
		rel.acao("%s no teto de tentativas (%d)", t.ID, teto)
		return true, nil
	case sit.Estado != "" || cur.Estado == estadoTaskDespachada:
		return false, nil // em andamento: o Builder e o Reviewer cuidam
	}
	// Task ainda fora da fila: início automático.
	wip, werr := d.WIP(ctx, dir)
	ok, motivo := DecidirInicio(EntradaInicio{
		Modos: base.Modos, AprovadaNaPrincipal: base.Aprovada, DependenciasNaIntegracao: liberada,
		WIP: wip, WIPErro: werr, Tentativas: sit.Tentativa, Teto: teto, Parada: est.Parada,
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
		novo, err := d.VCS.CriarPRDraft(dir, vcs.NovoPR{
			Base: base.Nome, Branch: est.Integracao,
			Titulo: "feat(" + est.Iniciativa + "): esteira fluida, PR final",
			Corpo:  "PR final da iniciativa " + est.Iniciativa + ". Cada task entrou na integração com parecer conforme do HEAD. Em draft até a revisão do HEAD final; o merge é do dono.",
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
		s := SituacaoTask{Estado: it.Status, PR: it.PR, Tentativa: it.Attempts}
		if v := it.GovernanceVerdict; v != nil && v.Veredito == harness.VereditoConforme && v.Ponto != harness.PontoSpec && len(v.HeadSHA) >= 40 {
			s.HeadSHA = v.HeadSHA
		}
		return s, nil
	}
	return SituacaoTask{}, nil
}
