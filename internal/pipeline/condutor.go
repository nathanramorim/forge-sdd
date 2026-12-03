package pipeline

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/monitor"
)

// O condutor (feat-126-07, ADR-0034 D-1 e D-2) é um processo em Go, sem modelo, que faz a fila
// andar: quando há job elegível de um papel e nenhum worker vivo desse papel, sobe
// `forge worker --role <papel> --once`. Ele não avança estado, não grava aprovação, não mescla e
// não marca PR pronto; avançar é da ADR-0035 (feat-126-08).

// Limites do condutor.
const (
	// IntervaloMinimoCondutor é o menor intervalo entre passadas: evita laço apertado (CPU) e rajada
	// de processos.
	IntervaloMinimoCondutor = 30 * time.Second
	// IntervaloPadraoCondutor é o intervalo quando --intervalo não é dado.
	IntervaloPadraoCondutor = 60 * time.Second

	// gracaDeSubida é o tempo em que um worker recém-subido conta como presente, antes de o
	// registro dele aparecer em .forge/runtime/workers (dois jobs seguidos não sobem dois workers).
	gracaDeSubida = 30 * time.Second
	// limiteDeSubidas é quantas vezes o condutor sobe o worker de um papel dentro de janelaDeQueda;
	// passado disso ele para e avisa (o worker está caindo logo depois de subir).
	limiteDeSubidas = 3
	janelaDeQueda   = 10 * time.Minute
	// leaseMinimaDaTrava é a lease mínima da trava de instância única; a lease real é o maior entre
	// ela e três intervalos, renovada a cada passada.
	leaseMinimaDaTrava = 5 * time.Minute
	// validadeDoFiltro é o tempo em que a decisão sobre uma iniciativa é reaproveitada (cada
	// decisão pode ir à rede para atualizar a principal).
	validadeDoFiltro = time.Minute

	maxEstadoCondutor  = 8 << 10
	estadoCondutorNome = "condutor.json"
	chaveTravaCondutor = "condutor-observar"
	schemaCondutor     = 1
)

// PapeisDoCondutor é a lista fixa de papéis que o condutor sobe; nada vindo de arquivo, de job ou de
// spec entra no argv (SEG-01, SEG-03).
var PapeisDoCondutor = []string{layout.RoleBuilder, layout.RoleReviewer}

// Resultado de uma passada para um papel.
const (
	ResSubiu    = "subiu"     // worker subido
	ResPresente = "presente"  // já há worker vivo (ou job com lease vivo)
	ResRecente  = "recente"   // worker subido há pouco, ainda sem registro
	ResSemJob   = "sem-job"   // nada elegível
	ResParado   = "parado"    // esteira parada (arquivo STOP)
	ResSubiria  = "subiria"   // --dry-run: subiria, mas nada foi feito
	ResFalhou   = "falhou"    // não consegui subir o worker
	ResCaiu     = "caiu"      // o worker do papel caiu várias vezes: o condutor parou de subir
	ResSemVista = "sem-vista" // não consegui saber se há worker vivo: não sobe às cegas
)

// ErrCondutorAtivo é o erro de um segundo `forge pipeline observar` no mesmo projeto.
var ErrCondutorAtivo = errors.New("já há um condutor ativo neste projeto")

// Acao é o que a passada decidiu para um papel. Motivo é sempre texto fixo ou saneado.
type Acao struct {
	Papel     string
	Resultado string
	Motivo    string
}

// RelatorioCondutor é o resultado de uma passada.
type RelatorioCondutor struct {
	Acoes  []Acao
	Avisos []string
}

// DepsCondutor reúne o que a passada usa do mundo; tudo injetável (TST-04).
type DepsCondutor struct {
	Now func() time.Time
	// Subir sobe o worker --once do papel. Só é chamado com papel da lista fixa e fora do dry-run.
	Subir func(ctx context.Context, dir, papel string) error
	// Presentes lista os workers vivos; nil usa monitor.WorkersAtivos (o registro de workers).
	Presentes func(dir string) ([]monitor.WorkerAtivo, error)
	// Ativa diz se o job é de iniciativa ativa (RN-15); nil usa um filtro novo (IniciativaAtiva).
	Ativa func(dir string, j bus.Job) bool
	// DryRun só relata: não sobe processo, não grava nada e não vai à rede (sem git fetch).
	DryRun bool
	// Memoria guarda o estado entre passadas quando o arquivo de estado não pode ser lido ou
	// gravado, para o limite de subidas valer mesmo assim; nil não guarda.
	Memoria *EstadoCondutor
	// Renovar é chamado durante a passada (antes de cada papel e depois de cada leitura que pode ir
	// à rede) para a lease da trava não vencer numa passada longa; nil não faz nada.
	Renovar func()
	// Esteira avança a esteira fluida (feat-126-08) depois de decidir os workers; nil não faz nada. Só
	// roda fora do dry-run e devolve avisos saneados. Ela não mescla na principal nem sai do draft.
	Esteira func(ctx context.Context, dir string) []string
}

// Passada faz uma volta do condutor: para cada papel, vê se há job elegível sem worker vivo e, se
// sim, sobe um worker --once. Não muda estado de job, de task nem de fila.
func Passada(ctx context.Context, dir string, deps DepsCondutor) (RelatorioCondutor, error) {
	var rel RelatorioCondutor
	if err := ctx.Err(); err != nil {
		return rel, err
	}
	if deps.Now == nil {
		deps.Now = time.Now
	}
	if deps.Presentes == nil {
		deps.Presentes = func(d string) ([]monitor.WorkerAtivo, error) { return monitor.WorkersAtivos(d, nil) }
	}
	if deps.Ativa == nil {
		f := NovoFiltroDeIniciativa()
		f.SemRede = deps.DryRun
		deps.Ativa = f.Ativa
	}
	if !deps.DryRun && deps.Subir == nil {
		return rel, errors.New("o condutor precisa de um executor de workers")
	}
	cfg, found, err := config.LoadForgeConfig(dir)
	if err != nil {
		return rel, err
	}
	if !found {
		return rel, ErrNotPipelineMode
	}
	now := deps.Now()
	parada := HaltReason(dir, cfg, now)

	estado, err := LerEstadoCondutor(dir)
	if err != nil {
		rel.Avisos = append(rel.Avisos, "estado do condutor ignorado: "+higieniza(err.Error(), 160, false))
		estado = novoEstadoCondutor()
	}
	if deps.Memoria != nil {
		// A memória do laço vale sempre: estado ausente, apagado ou que não se grava não zera o
		// limite de subidas nem o recuo (vale o mais restritivo dos dois).
		estado = fundirEstados(estado, *deps.Memoria)
	}
	vivos, errVivos := deps.Presentes(dir)
	if errVivos != nil {
		rel.Avisos = append(rel.Avisos, "não consegui listar os workers vivos: "+higieniza(errVivos.Error(), 160, false))
	}

	for _, papel := range PapeisDoCondutor {
		if err := ctx.Err(); err != nil {
			return rel, err
		}
		acao := Acao{Papel: papel}
		if deps.Renovar != nil {
			deps.Renovar()
		}
		elegivel := parada == "" && temJobElegivel(dir, papel, now, deps.Ativa)
		if deps.Renovar != nil {
			deps.Renovar()
		}
		switch {
		case parada != "":
			acao.Resultado, acao.Motivo = ResParado, parada
		case !elegivel:
			acao.Resultado = ResSemJob
		case temLeaseVivo(dir, papel, now):
			acao.Resultado = ResPresente
		case errVivos != nil:
			acao.Resultado = ResSemVista
		case temWorkerVivo(vivos, papel):
			acao.Resultado = ResPresente
		case estado.subidaRecente(papel, now):
			acao.Resultado = ResRecente
		case estado.caiu(papel, now):
			acao.Resultado = ResCaiu
			acao.Motivo = fmt.Sprintf("o worker de %s subiu %d vezes em %s sem ficar de pé; olhe o log em .forge/runtime/logs e rode forge worker --role %s --once à mão", papel, limiteDeSubidas, janelaDeQueda, papel)
		case deps.DryRun:
			acao.Resultado = ResSubiria
		default:
			if err := deps.Subir(ctx, dir, papel); err != nil {
				acao.Resultado, acao.Motivo = ResFalhou, higieniza(err.Error(), 160, false)
			} else {
				acao.Resultado = ResSubiu
				estado.registraSubida(papel, now)
			}
		}
		rel.Acoes = append(rel.Acoes, acao)
	}
	if deps.Esteira != nil && !deps.DryRun && parada == "" {
		if deps.Renovar != nil {
			deps.Renovar()
		}
		rel.Avisos = append(rel.Avisos, deps.Esteira(ctx, dir)...)
		if deps.Renovar != nil {
			deps.Renovar()
		}
	}
	if deps.Memoria != nil && !deps.DryRun {
		*deps.Memoria = estado
	}
	if !deps.DryRun {
		estado.Atualizado = now.UTC().Format(time.RFC3339)
		estado.PID = os.Getpid()
		if err := GravarEstadoCondutor(dir, estado); err != nil {
			rel.Avisos = append(rel.Avisos, "estado do condutor não gravado: "+higieniza(err.Error(), 160, false))
		}
	}
	return rel, nil
}

// temJobElegivel: há job pending de iniciativa ativa, ou job em processing com lease vencido (o
// worker o devolve à fila ao iniciar).
func temJobElegivel(dir, papel string, now time.Time, ativa func(string, bus.Job) bool) bool {
	if pend, err := bus.List(dir, papel, layout.StatePending); err == nil {
		for _, e := range pend {
			if ativa(dir, e.Job) {
				return true
			}
		}
	}
	if proc, err := bus.List(dir, papel, layout.StateProcessing); err == nil {
		for _, e := range proc {
			if (e.Job.Lease == nil || !e.Job.Lease.ExpiresAt.After(now)) && ativa(dir, e.Job) {
				return true
			}
		}
	}
	return false
}

func temWorkerVivo(vivos []monitor.WorkerAtivo, papel string) bool {
	for _, w := range vivos {
		if w.Papel == papel {
			return true
		}
	}
	return false
}

// temLeaseVivo: job em processing com lease vivo conta como presença do papel.
func temLeaseVivo(dir, papel string, now time.Time) bool {
	proc, err := bus.List(dir, papel, layout.StateProcessing)
	if err != nil {
		return false
	}
	for _, e := range proc {
		if e.Job.Lease != nil && e.Job.Lease.ExpiresAt.After(now) {
			return true
		}
	}
	return false
}

// --- Iniciativa ativa (RN-15) ---

// FiltroDeIniciativa decide se um job é elegível: de iniciativa que existe em sdd/discovery e está
// aprovada na principal, sem exceção por data. Guarda por um minuto a decisão de cada iniciativa
// (não de cada job), porque ler a principal pode ir à rede.
type FiltroDeIniciativa struct {
	Now func() time.Time
	// SemRede lê a principal sem `git fetch` (o --dry-run é só leitura).
	SemRede bool
	// Renovar é chamado antes e depois de cada leitura da principal, que pode ir à rede.
	Renovar func()
	// Aprovada e AprovadaFix leem a aprovação só da principal; nil usa o gate (nunca a árvore).
	Aprovada    func(dir, iniciativa string) bool
	AprovadaFix func(dir, specRel string) bool

	mu    sync.Mutex
	cache map[string]decisaoDoFiltro
}

type decisaoDoFiltro struct {
	ativa bool
	ate   time.Time
}

// NovoFiltroDeIniciativa devolve o filtro real.
func NovoFiltroDeIniciativa() *FiltroDeIniciativa {
	return &FiltroDeIniciativa{Now: time.Now, cache: map[string]decisaoDoFiltro{}}
}

var specDeFixRe = regexp.MustCompile(`^sdd/discovery/[^/]+/fixes/[^/]+\.md$`)

// Ativa diz se o job pode ser executado sozinho. Só é elegível o job que:
//   - tem iniciativa, cuja pasta existe em sdd/discovery (não arquivada, não link simbólico);
//   - tem spec_path dentro da própria iniciativa (uma iniciativa aprovada não libera a spec de outra);
//   - e a iniciativa está aprovada na principal (a aprovação do próprio fix, no caso de fix).
//
// A exceção é o job de tipo spec_review: ele só confere a spec antes do merge do dono e nunca
// constrói, então basta a pasta e o spec_path coerentes. Nada vale por data nem por created_at
// (o job pode ter sido enfileirado por `forge bus enqueue`, sem portão). A principal vem de gate,
// nunca do forge.json da árvore de trabalho.
func (f *FiltroDeIniciativa) Ativa(dir string, j bus.Job) bool {
	if j.Initiative == "" || !layout.ValidInitiative(j.Initiative) {
		return false
	}
	spec := filepath.ToSlash(filepath.Clean(j.SpecPath))
	if filepath.IsAbs(j.SpecPath) || !strings.HasPrefix(spec, "sdd/discovery/"+j.Initiative+"/") {
		return false
	}
	pasta, err := layout.Initiative(dir, j.Initiative)
	if err != nil {
		return false
	}
	if info, err := os.Lstat(pasta); err != nil || !info.IsDir() {
		return false // arquivada, removida ou link simbólico
	}
	if j.Type == bus.TypeSpecReview {
		return true
	}
	fix := specDeFixRe.MatchString(spec)
	chave := dir + "\x00" + j.Initiative
	if fix {
		chave += "\x00" + spec
	}
	now := time.Now
	if f.Now != nil {
		now = f.Now
	}
	agora := now()
	f.mu.Lock()
	if f.cache == nil {
		f.cache = map[string]decisaoDoFiltro{}
	}
	if d, ok := f.cache[chave]; ok && agora.Before(d.ate) {
		f.mu.Unlock()
		return d.ativa
	}
	f.mu.Unlock()

	if f.Renovar != nil {
		f.Renovar()
	}
	ativa := f.aprovada(dir, j.Initiative, spec, fix)
	if f.Renovar != nil {
		f.Renovar()
	}
	f.mu.Lock()
	f.cache[chave] = decisaoDoFiltro{ativa: ativa, ate: agora.Add(validadeDoFiltro)}
	f.mu.Unlock()
	return ativa
}

func (f *FiltroDeIniciativa) aprovada(dir, iniciativa, spec string, fix bool) bool {
	if fix {
		leitura := f.AprovadaFix
		if leitura == nil {
			leitura = gate.AprovacaoDoFixNaPrincipal
			if f.SemRede {
				leitura = gate.AprovacaoDoFixNaPrincipalSemRede
			}
		}
		return leitura(dir, spec)
	}
	leitura := f.Aprovada
	if leitura == nil {
		leitura = gate.AprovacaoNaPrincipal
		if f.SemRede {
			leitura = gate.AprovacaoNaPrincipalSemRede
		}
	}
	return leitura(dir, iniciativa)
}

// --- Estado do condutor (.forge/runtime/condutor.json) ---

// PapelCondutor é o que o condutor lembra de cada papel.
type PapelCondutor struct {
	UltimaSubida string `json:"ultima_subida,omitempty"`
	Subidas      int    `json:"subidas"`
	// Janela guarda as subidas recentes (RFC3339, no máximo limiteDeSubidas) para o limite e o recuo.
	Janela []string `json:"janela,omitempty"`
}

// EstadoCondutor é o arquivo de estado: pequeno, sem texto livre.
type EstadoCondutor struct {
	Schema     int                      `json:"schema"`
	Atualizado string                   `json:"atualizado,omitempty"`
	PID        int                      `json:"pid,omitempty"`
	Papeis     map[string]PapelCondutor `json:"papeis"`
}

func novoEstadoCondutor() EstadoCondutor {
	return EstadoCondutor{Schema: schemaCondutor, Papeis: map[string]PapelCondutor{}}
}

func caminhoDoEstado(dir string) string {
	return filepath.Join(layout.ForgeRuntime(dir), estadoCondutorNome)
}

// subidasNaJanela devolve as subidas do papel dentro de janelaDeQueda, da mais antiga à mais nova.
func (e EstadoCondutor) subidasNaJanela(papel string, now time.Time) []time.Time {
	var res []time.Time
	for _, txt := range e.Papeis[papel].Janela {
		if t, err := time.Parse(time.RFC3339, txt); err == nil && t.Before(now.Add(time.Second)) && now.Sub(t) < janelaDeQueda {
			res = append(res, t)
		}
	}
	return res
}

// subidaRecente diz se o worker subido por último ainda está dentro do recuo: 30 s depois da
// primeira subida da janela, 60 s da segunda (o dobro a cada queda).
func (e EstadoCondutor) subidaRecente(papel string, now time.Time) bool {
	t, err := time.Parse(time.RFC3339, e.Papeis[papel].UltimaSubida)
	if err != nil {
		return false
	}
	recuo := gracaDeSubida
	if n := len(e.subidasNaJanela(papel, now)); n > 1 {
		recuo <<= uint(n - 1)
	}
	d := now.Sub(t)
	return d >= 0 && d < recuo
}

// caiu diz se o papel já subiu limiteDeSubidas vezes dentro de janelaDeQueda: o worker está
// morrendo logo depois de subir, e subir de novo só repete a falha.
func (e EstadoCondutor) caiu(papel string, now time.Time) bool {
	return len(e.subidasNaJanela(papel, now)) >= limiteDeSubidas
}

// fundirEstados junta o estado do arquivo com o da memória do laço, por papel: a união das subidas
// recentes, a subida mais nova e a maior contagem.
func fundirEstados(a, b EstadoCondutor) EstadoCondutor {
	res := novoEstadoCondutor()
	res.Atualizado, res.PID = a.Atualizado, a.PID
	for _, papel := range PapeisDoCondutor {
		pa, pb := a.Papeis[papel], b.Papeis[papel]
		p := pa
		if pb.Subidas > p.Subidas {
			p.Subidas = pb.Subidas
		}
		ta, ea := time.Parse(time.RFC3339, pa.UltimaSubida)
		tb, eb := time.Parse(time.RFC3339, pb.UltimaSubida)
		if eb == nil && (ea != nil || tb.After(ta)) {
			p.UltimaSubida = pb.UltimaSubida
		}
		vistas := map[string]bool{}
		var janela []string
		for _, txt := range append(append([]string{}, pa.Janela...), pb.Janela...) {
			if !vistas[txt] {
				vistas[txt] = true
				janela = append(janela, txt)
			}
		}
		sort.Strings(janela)
		if len(janela) > limiteDeSubidas {
			janela = janela[len(janela)-limiteDeSubidas:]
		}
		p.Janela = janela
		if p.Subidas > 0 || p.UltimaSubida != "" || len(janela) > 0 {
			res.Papeis[papel] = p
		}
	}
	return res
}

func (e *EstadoCondutor) registraSubida(papel string, now time.Time) {
	p := e.Papeis[papel]
	p.UltimaSubida = now.UTC().Format(time.RFC3339)
	if p.Subidas < 1<<30 {
		p.Subidas++
	}
	janela := []string{}
	for _, t := range e.subidasNaJanela(papel, now) {
		janela = append(janela, t.UTC().Format(time.RFC3339))
	}
	janela = append(janela, p.UltimaSubida)
	if len(janela) > limiteDeSubidas {
		janela = janela[len(janela)-limiteDeSubidas:]
	}
	p.Janela = janela
	e.Papeis[papel] = p
}

// LerEstadoCondutor lê o estado. Arquivo ausente devolve estado vazio sem erro; link simbólico,
// arquivo grande demais ou JSON corrompido devolvem erro (e estado vazio): quem chama ignora o
// estado e segue. Só os papéis da lista fixa sobrevivem, com datas e contagens validadas.
func LerEstadoCondutor(dir string) (EstadoCondutor, error) {
	vazio := novoEstadoCondutor()
	p := caminhoDoEstado(dir)
	info, err := os.Lstat(p)
	if errors.Is(err, os.ErrNotExist) {
		return vazio, nil
	}
	if err != nil {
		return vazio, err
	}
	if !info.Mode().IsRegular() {
		return vazio, errors.New("o estado do condutor não é um arquivo regular")
	}
	if info.Size() > maxEstadoCondutor {
		return vazio, errors.New("o estado do condutor passa do limite de tamanho")
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return vazio, err
	}
	var lido EstadoCondutor
	if err := json.Unmarshal(data, &lido); err != nil || lido.Schema != schemaCondutor {
		return vazio, errors.New("o estado do condutor está corrompido")
	}
	for _, papel := range PapeisDoCondutor {
		pc, ok := lido.Papeis[papel]
		if !ok {
			continue
		}
		if _, err := time.Parse(time.RFC3339, pc.UltimaSubida); err != nil {
			pc.UltimaSubida = ""
		}
		if pc.Subidas < 0 || pc.Subidas > 1<<30 {
			pc.Subidas = 0
		}
		var janela []string
		for _, txt := range pc.Janela {
			if _, err := time.Parse(time.RFC3339, txt); err == nil && len(janela) < limiteDeSubidas {
				janela = append(janela, txt)
			}
		}
		pc.Janela = janela
		vazio.Papeis[papel] = pc
	}
	return vazio, nil
}

// GravarEstadoCondutor grava o estado de forma atômica; recusa o caminho que for link simbólico.
func GravarEstadoCondutor(dir string, e EstadoCondutor) error {
	p := caminhoDoEstado(dir)
	if info, err := os.Lstat(p); err == nil && !info.Mode().IsRegular() {
		return errors.New("o estado do condutor não é um arquivo regular")
	}
	if e.Papeis == nil {
		e.Papeis = map[string]PapelCondutor{}
	}
	e.Schema = schemaCondutor
	data, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	return atomico.GravarArquivo(p, append(data, '\n'), 0o600)
}

// --- Instância única (lock com lease) ---

// TravaCondutor é a posse da instância única do condutor, sobre harness.AdquirirLock (guarda
// atômico e lease): trava órfã ou vencida é refeita por uma só aquisição, e um PID reciclado não a
// mantém viva, porque a lease vence se ninguém a renova.
type TravaCondutor struct {
	lock  *harness.Lock
	lease time.Duration
}

func dirDaTravaCondutor(dir string) string {
	return filepath.Join(layout.ForgeRuntime(dir), "condutor")
}

// AdquirirTravaCondutor obtém a trava. A lease é o maior entre cinco minutos e três intervalos, e
// Renovar a estende a cada passada. Com outro condutor vivo devolve ErrCondutorAtivo, dizendo o
// caminho da trava e como limpá-la.
func AdquirirTravaCondutor(dir string, intervalo time.Duration, now time.Time) (*TravaCondutor, error) {
	lease := leaseMinimaDaTrava
	if 3*intervalo > lease {
		lease = 3 * intervalo
	}
	l, err := harness.AdquirirLock(dirDaTravaCondutor(dir), chaveTravaCondutor, fmt.Sprintf("condutor-%d", os.Getpid()), lease, now)
	if err != nil {
		if errors.Is(err, harness.ErrLockOcupado) {
			caminho := filepath.Join(dirDaTravaCondutor(dir), chaveTravaCondutor+".lock")
			return nil, fmt.Errorf("%w: %s; se nenhum condutor roda neste projeto, apague %s (ou espere a lease vencer)", ErrCondutorAtivo, higieniza(err.Error(), 200, false), caminho)
		}
		return nil, err
	}
	return &TravaCondutor{lock: l, lease: lease}, nil
}

// Renovar estende a lease; erro significa que a posse foi perdida e o condutor deve parar.
func (t *TravaCondutor) Renovar(now time.Time) error {
	if t == nil {
		return nil
	}
	return t.lock.Renovar(now)
}

// Liberar apaga a trava, se ainda for desta aquisição.
func (t *TravaCondutor) Liberar() {
	if t != nil {
		_ = t.lock.Liberar()
	}
}

// --- Laço ---

// OpcoesObservar configura o laço do condutor.
type OpcoesObservar struct {
	Intervalo time.Duration
	Deps      DepsCondutor
	Out       io.Writer
	// Espera aguarda a duração e devolve false se o contexto acabar; nil usa um temporizador real.
	Espera func(ctx context.Context, d time.Duration) bool
	// Encerrar roda na saída, depois de parar o laço (para o lançador de workers esperar os filhos).
	Encerrar func()
}

// Observar roda passadas até o contexto acabar. Recusa intervalo abaixo do mínimo, e (fora do
// dry-run) um segundo condutor no mesmo projeto. Dorme entre as passadas, sem laço apertado.
func Observar(ctx context.Context, dir string, opts OpcoesObservar) error {
	if opts.Intervalo == 0 {
		opts.Intervalo = IntervaloPadraoCondutor
	}
	if opts.Intervalo < IntervaloMinimoCondutor {
		return fmt.Errorf("intervalo %s abaixo do mínimo de %s", opts.Intervalo, IntervaloMinimoCondutor)
	}
	if opts.Out == nil {
		opts.Out = io.Discard
	}
	if opts.Espera == nil {
		opts.Espera = realSleep
	}
	if opts.Encerrar != nil {
		defer opts.Encerrar()
	}
	agora := opts.Deps.Now
	if agora == nil {
		agora = time.Now
	}
	var trava *TravaCondutor
	if !opts.Deps.DryRun {
		var err error
		if trava, err = AdquirirTravaCondutor(dir, opts.Intervalo, agora()); err != nil {
			return err
		}
		defer trava.Liberar()
	}
	// A lease é renovada também durante a passada: uma passada longa (fetch lento, muitas
	// iniciativas) não pode matar o condutor sem outro dono.
	var perdida error
	renova := func() {
		if err := trava.Renovar(agora()); err != nil && perdida == nil {
			perdida = err
		}
	}
	opts.Deps.Renovar = renova
	if opts.Deps.Ativa == nil {
		f := NovoFiltroDeIniciativa() // um filtro só: o cache vale entre as passadas
		f.SemRede = opts.Deps.DryRun
		f.Renovar = renova
		opts.Deps.Ativa = f.Ativa
	}
	if opts.Deps.Memoria == nil {
		opts.Deps.Memoria = &EstadoCondutor{}
	}
	for {
		renova()
		if perdida != nil {
			return fmt.Errorf("a trava do condutor foi perdida: %w", perdida)
		}
		rel, err := Passada(ctx, dir, opts.Deps)
		if perdida != nil {
			return fmt.Errorf("a trava do condutor foi perdida: %w", perdida)
		}
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		imprimirPassada(opts.Out, rel)
		if !opts.Espera(ctx, opts.Intervalo) {
			return nil
		}
	}
}

func imprimirPassada(w io.Writer, rel RelatorioCondutor) {
	for _, a := range rel.Acoes {
		if a.Motivo != "" {
			fmt.Fprintf(w, "[condutor] %s: %s (%s)\n", a.Papel, a.Resultado, a.Motivo)
		} else {
			fmt.Fprintf(w, "[condutor] %s: %s\n", a.Papel, a.Resultado)
		}
	}
	for _, av := range rel.Avisos {
		fmt.Fprintf(w, "[condutor] aviso: %s\n", av)
	}
}

// --- Lançador real de workers ---

// LancadorDeWorkers sobe `forge worker --role <papel> --once` como processo filho, sem shell, com
// argv explícito e o binário deste processo (os.Executable, sem LookPath). Os filhos são
// encerrados (SIGINT) por Encerrar.
type LancadorDeWorkers struct {
	exe string
	ctx context.Context
	fim context.CancelFunc
	wg  sync.WaitGroup
}

// NovoLancadorDeWorkers resolve o caminho do binário uma vez; exige caminho absoluto.
func NovoLancadorDeWorkers() (*LancadorDeWorkers, error) {
	exe, err := os.Executable()
	if err != nil || !filepath.IsAbs(exe) {
		return nil, errors.New("não consegui resolver o caminho do binário do forge")
	}
	ctx, fim := context.WithCancel(context.Background())
	return &LancadorDeWorkers{exe: exe, ctx: ctx, fim: fim}, nil
}

// Subir inicia o worker do papel e o acompanha em segundo plano (sem processo zumbi).
func (l *LancadorDeWorkers) Subir(_ context.Context, dir, papel string) error {
	if papel != layout.RoleBuilder && papel != layout.RoleReviewer {
		return fmt.Errorf("papel %q fora da lista fixa do condutor", papel)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	// #nosec G204 -- exe vem de os.Executable, o papel da lista fixa e o diretório vai como valor de --dir=; sem shell (SEG-03).
	cmd := exec.CommandContext(l.ctx, l.exe, "worker", "--role", papel, "--once", "--dir="+abs)
	cmd.Dir = abs
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 30 * time.Second
	if err := cmd.Start(); err != nil {
		return err
	}
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		_ = cmd.Wait()
	}()
	return nil
}

// Encerrar pede aos workers filhos que saiam e espera por eles (no máximo WaitDelay cada).
func (l *LancadorDeWorkers) Encerrar() {
	l.fim()
	l.wg.Wait()
}
