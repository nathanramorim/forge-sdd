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
	"sync"
	"time"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/gate"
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
	// janelaDeDespacho é a idade máxima de um job para valer como "despachado pelo dono" quando a
	// iniciativa dele não está aprovada na principal.
	janelaDeDespacho = 24 * time.Hour
	// validadeDoFiltro é o tempo em que a decisão sobre uma iniciativa é reaproveitada (cada
	// decisão pode ir à rede para atualizar a principal).
	validadeDoFiltro = time.Minute

	maxEstadoCondutor  = 8 << 10
	estadoCondutorNome = "condutor.json"
	travaCondutorNome  = "condutor.lock"
	schemaCondutor     = 1
)

// PapeisDoCondutor é a lista fixa de papéis que o condutor sobe; nada vindo de arquivo, de job ou de
// spec entra no argv (SEG-01, SEG-03).
var PapeisDoCondutor = []string{layout.RoleBuilder, layout.RoleReviewer}

// Resultado de uma passada para um papel.
const (
	ResSubiu    = "subiu"    // worker subido
	ResPresente = "presente" // já há worker vivo (ou job com lease vivo)
	ResRecente  = "recente"  // worker subido há pouco, ainda sem registro
	ResSemJob   = "sem-job"  // nada elegível
	ResParado   = "parado"   // esteira parada (arquivo STOP)
	ResSubiria  = "subiria"  // --dry-run: subiria, mas nada foi feito
	ResFalhou   = "falhou"   // não consegui subir o worker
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
	// DryRun só relata: não sobe processo e não grava nada.
	DryRun bool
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
		deps.Ativa = NovoFiltroDeIniciativa().Ativa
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
	vivos, err := deps.Presentes(dir)
	if err != nil {
		rel.Avisos = append(rel.Avisos, "não consegui listar os workers vivos: "+higieniza(err.Error(), 160, false))
	}

	for _, papel := range PapeisDoCondutor {
		if err := ctx.Err(); err != nil {
			return rel, err
		}
		acao := Acao{Papel: papel}
		switch {
		case parada != "":
			acao.Resultado, acao.Motivo = ResParado, parada
		case !temJobElegivel(dir, papel, now, deps.Ativa):
			acao.Resultado = ResSemJob
		case temWorkerVivo(vivos, papel) || temLeaseVivo(dir, papel, now):
			acao.Resultado = ResPresente
		case estado.subidaRecente(papel, now):
			acao.Resultado = ResRecente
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

// FiltroDeIniciativa decide se um job é de iniciativa ativa. Reaproveita por um minuto a decisão
// de cada iniciativa, porque ler a principal pode ir à rede.
type FiltroDeIniciativa struct {
	Now func() time.Time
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
	return &FiltroDeIniciativa{Now: time.Now, Aprovada: gate.AprovacaoNaPrincipal, AprovadaFix: gate.AprovacaoDoFixNaPrincipal, cache: map[string]decisaoDoFiltro{}}
}

var specDeFixRe = regexp.MustCompile(`^sdd/discovery/[^/]+/fixes/[^/]+\.md$`)

// Ativa diz se o job pode ser executado sozinho: a iniciativa tem pasta em sdd/discovery (não foi
// arquivada) e está aprovada na principal (a aprovação do fix, no caso de fix) ou o job foi
// despachado há menos de 24 h. Job sem iniciativa não tem o que julgar e vale ativo. A principal
// vem de gate, nunca do forge.json da árvore de trabalho.
func (f *FiltroDeIniciativa) Ativa(dir string, j bus.Job) bool {
	if j.Initiative == "" {
		return true
	}
	now := time.Now
	if f.Now != nil {
		now = f.Now
	}
	agora := now()
	chave := dir + "\x00" + j.Initiative + "\x00" + j.SpecPath
	f.mu.Lock()
	if f.cache == nil {
		f.cache = map[string]decisaoDoFiltro{}
	}
	if d, ok := f.cache[chave]; ok && agora.Before(d.ate) {
		f.mu.Unlock()
		return d.ativa
	}
	f.mu.Unlock()

	ativa := f.decide(dir, j, agora)
	f.mu.Lock()
	f.cache[chave] = decisaoDoFiltro{ativa: ativa, ate: agora.Add(validadeDoFiltro)}
	f.mu.Unlock()
	return ativa
}

func (f *FiltroDeIniciativa) decide(dir string, j bus.Job, agora time.Time) bool {
	pasta, err := layout.Initiative(dir, j.Initiative)
	if err != nil {
		return false
	}
	if info, err := os.Lstat(pasta); err != nil || !info.IsDir() {
		return false // arquivada, removida ou link simbólico
	}
	aprovada, aprovadaFix := f.Aprovada, f.AprovadaFix
	if aprovada == nil {
		aprovada = gate.AprovacaoNaPrincipal
	}
	if aprovadaFix == nil {
		aprovadaFix = gate.AprovacaoDoFixNaPrincipal
	}
	if specDeFixRe.MatchString(j.SpecPath) {
		if aprovadaFix(dir, j.SpecPath) {
			return true
		}
	} else if aprovada(dir, j.Initiative) {
		return true
	}
	return !j.CreatedAt.IsZero() && agora.Sub(j.CreatedAt) < janelaDeDespacho
}

// --- Estado do condutor (.forge/runtime/condutor.json) ---

// PapelCondutor é o que o condutor lembra de cada papel.
type PapelCondutor struct {
	UltimaSubida string `json:"ultima_subida,omitempty"`
	Subidas      int    `json:"subidas"`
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

func (e EstadoCondutor) subidaRecente(papel string, now time.Time) bool {
	t, err := time.Parse(time.RFC3339, e.Papeis[papel].UltimaSubida)
	if err != nil {
		return false
	}
	d := now.Sub(t)
	return d >= 0 && d < gracaDeSubida
}

func (e *EstadoCondutor) registraSubida(papel string, now time.Time) {
	p := e.Papeis[papel]
	p.UltimaSubida = now.UTC().Format(time.RFC3339)
	if p.Subidas < 1<<30 {
		p.Subidas++
	}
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

// --- Instância única (trava de arquivo) ---

// TravaCondutor guarda o arquivo .forge/runtime/condutor.lock enquanto o condutor vive.
type TravaCondutor struct{ path string }

// AdquirirTravaCondutor cria a trava com O_EXCL. Se ela existe e o PID gravado ainda vive, devolve
// ErrCondutorAtivo; se o PID morreu, a trava é velha e é refeita. vivo nil usa a checagem real.
func AdquirirTravaCondutor(dir string, vivo func(pid int) bool) (*TravaCondutor, error) {
	if vivo == nil {
		vivo = pidVivo
	}
	p := filepath.Join(layout.ForgeRuntime(dir), travaCondutorNome)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, err
	}
	for tentativa := 0; tentativa < 2; tentativa++ {
		f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			_, werr := fmt.Fprintf(f, "%d\n", os.Getpid())
			cerr := f.Close()
			if werr != nil || cerr != nil {
				_ = os.Remove(p)
				return nil, errors.Join(werr, cerr)
			}
			return &TravaCondutor{path: p}, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		info, lerr := os.Lstat(p)
		if lerr != nil {
			continue
		}
		if !info.Mode().IsRegular() {
			return nil, errors.New("a trava do condutor não é um arquivo regular")
		}
		var pid int
		if data, rerr := os.ReadFile(p); rerr == nil && len(data) < 32 {
			_, _ = fmt.Sscanf(string(data), "%d", &pid)
		}
		if pid > 0 && vivo(pid) {
			return nil, fmt.Errorf("%w (PID %d)", ErrCondutorAtivo, pid)
		}
		if rerr := os.Remove(p); rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
			return nil, rerr
		}
	}
	return nil, ErrCondutorAtivo
}

// Liberar apaga a trava, se ainda for deste processo.
func (t *TravaCondutor) Liberar() {
	if t == nil {
		return
	}
	var pid int
	if data, err := os.ReadFile(t.path); err == nil && len(data) < 32 {
		_, _ = fmt.Sscanf(string(data), "%d", &pid)
	}
	if pid == os.Getpid() {
		_ = os.Remove(t.path)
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
	// Vivo confere se o PID da trava vive; nil usa a checagem real.
	Vivo func(pid int) bool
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
	if !opts.Deps.DryRun {
		trava, err := AdquirirTravaCondutor(dir, opts.Vivo)
		if err != nil {
			return err
		}
		defer trava.Liberar()
	}
	if opts.Deps.Ativa == nil {
		opts.Deps.Ativa = NovoFiltroDeIniciativa().Ativa // um filtro só: o cache vale entre as passadas
	}
	for {
		rel, err := Passada(ctx, dir, opts.Deps)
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
