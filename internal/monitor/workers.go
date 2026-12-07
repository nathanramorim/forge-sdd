package monitor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
)

// Origem da versão de um worker vivo (fix-104-21).
const (
	OrigemRegistro = "registro" // versão exata, lida de .forge/runtime/workers/<nome>.json
	OrigemCaminho  = "caminho"  // sem registro; versão deduzida do caminho do cache do npm
	OrigemAnterior = "anterior" // sem registro e sem versão no caminho: anterior à 5.3.5
)

const (
	schemaRegistro   = 1
	maxRegistro      = 4 << 10
	workersDirName   = "workers"
	extensaoRegistro = ".json"
)

var (
	versaoValida  = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+-]{0,39}$`)
	caminhoWorker = regexp.MustCompile(`^/(?:[^/\s]+/)*forge-sdd/(\d+\.\d+\.\d+(?:-[0-9A-Za-z.]+)?)/forge-sdd$`)
	pastaVersao   = regexp.MustCompile(`^\d+\.\d+\.\d+(?:-[0-9A-Za-z.]+)?$`)
)

// RegistroWorker é o que o worker grava sobre si ao iniciar, para que os outros comandos saibam
// a versão exata dele.
type RegistroWorker struct {
	Schema     int    `json:"schema"`
	Nome       string `json:"nome"`
	Papel      string `json:"papel"`
	PID        int    `json:"pid"`
	Versao     string `json:"versao"`
	Bin        string `json:"bin"`
	IniciadoEm string `json:"iniciado_em"`
}

// WorkerAtivo é um worker (despachante de fila) vivo do projeto, com a versão e de onde ela veio.
type WorkerAtivo struct {
	Nome, Papel, Versao, Bin string
	PID                      int
	Origem                   string
	Comando                  string // comando do ps, saneado e curto, para o usuário fechar à mão
}

// dirRegistros é .forge/runtime/workers (fora do git).
func dirRegistros(dir string) string {
	return filepath.Join(layout.ForgeRuntime(dir), workersDirName)
}

// caminhoRegistro recusa nome inválido antes de montar o caminho (SEG-01).
func caminhoRegistro(dir, nome string) (string, error) {
	if !bus.ValidWorker(nome) || nome == "." || nome == ".." {
		return "", fmt.Errorf("nome do worker %q inválido", nome)
	}
	return filepath.Join(dirRegistros(dir), nome+extensaoRegistro), nil
}

// GravarRegistro grava o registro do worker de forma atômica. Nome, versão, PID e binário são
// validados antes de tocar o disco; schema vazio vira 1.
func GravarRegistro(dir string, r RegistroWorker) error {
	p, err := caminhoRegistro(dir, r.Nome)
	if err != nil {
		return err
	}
	if !versaoValida.MatchString(r.Versao) {
		return fmt.Errorf("versão %q inválida no registro do worker", r.Versao)
	}
	if r.PID <= 0 {
		return fmt.Errorf("pid %d inválido no registro do worker", r.PID)
	}
	if r.Bin != "" && !filepath.IsAbs(r.Bin) {
		return fmt.Errorf("binário %q do worker deve ser caminho absoluto", r.Bin)
	}
	if r.Schema == 0 {
		r.Schema = schemaRegistro
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return atomico.GravarArquivo(p, append(data, '\n'), 0o644)
}

// ApagarRegistro remove o registro do worker só se o PID gravado for o deste processo: com dois
// workers de mesmo nome, quem sai primeiro não apaga o registro do outro. Registro ausente,
// ilegível ou de outro PID não é erro e fica como está.
func ApagarRegistro(dir, nome string) error {
	p, err := caminhoRegistro(dir, nome)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var r RegistroWorker
	if json.Unmarshal(data, &r) != nil || r.PID != os.Getpid() {
		return nil
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// lerRegistros devolve os registros válidos por PID. Pasta ausente, arquivo ilegível ou campo
// inválido é ignorado: quem não tem registro cai no caminho ou em "anterior".
func lerRegistros(dir string) map[int]RegistroWorker {
	res := map[int]RegistroWorker{}
	ents, err := os.ReadDir(dirRegistros(dir))
	if err != nil {
		return res
	}
	for _, e := range ents {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), extensaoRegistro) {
			continue
		}
		info, err := e.Info()
		if err != nil || info.Size() > maxRegistro {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dirRegistros(dir), e.Name()))
		if err != nil {
			continue
		}
		var r RegistroWorker
		if json.Unmarshal(data, &r) != nil || r.Schema != schemaRegistro || r.PID <= 0 ||
			!bus.ValidWorker(r.Nome) || !versaoValida.MatchString(r.Versao) {
			continue
		}
		if !filepath.IsAbs(r.Bin) {
			r.Bin = ""
		}
		if r.Papel != layout.RoleBuilder && r.Papel != layout.RoleReviewer {
			r.Papel = ""
		}
		res[r.PID] = r
	}
	return res
}

// interpretadores cujo processo só embrulha o worker (o shell do painel, o launcher do npm): o
// worker de verdade é o filho, que também está na lista, e contá-los duplicaria o worker.
var interpretadores = map[string]bool{
	"sh": true, "bash": true, "zsh": true, "dash": true, "fish": true, "ksh": true,
	"node": true, "env": true, "login": true,
}

// nomeDoBinarioAtual é o nome deste executável (sem caminho e sem .exe): quem renomeou o binário
// também tem os workers reconhecidos.
var nomeDoBinarioAtual = func() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(filepath.Base(exe), ".exe")
}()

// ehBinarioForge diz se o executável (sem caminho) é o do forge: forge, forge-sdd ou o nome deste
// binário. claude "rode forge worker --role builder" não é worker.
func ehBinarioForge(bin string) bool {
	nome := strings.TrimSuffix(filepath.Base(bin), ".exe")
	return nome == "forge" || nome == "forge-sdd" || (nomeDoBinarioAtual != "" && nome == nomeDoBinarioAtual)
}

// workerDoComando reconhece o worker pelo comando, não pelo papel que o ps inferiu: o PID do
// painel do forge up no tmux recebe o título do painel ("forge-ctl (Controle da Construção)") como
// papel, e o shell faz exec no worker. O formato é <bin do forge> [args sem "-"] worker ...
// --role builder|reviewer; devolve o papel e o caminho do binário (que pode ter espaços).
func workerDoComando(command string) (papel, bin string, ok bool) {
	fs := strings.Fields(command)
	k := -1
	for i, f := range fs {
		if f == "worker" {
			k = i
			break
		}
	}
	if k < 1 || interpretadores[filepath.Base(fs[0])] {
		return "", "", false
	}
	for _, f := range fs[1:k] {
		if strings.HasPrefix(f, "-") {
			return "", "", false // bash -c "... worker ...": o worker é o filho
		}
	}
	for i := k + 1; i < len(fs); i++ {
		v := ""
		switch {
		case fs[i] == "--role" && i+1 < len(fs):
			v = fs[i+1]
		case strings.HasPrefix(fs[i], "--role="):
			v = strings.TrimPrefix(fs[i], "--role=")
		default:
			continue
		}
		bin := strings.Join(fs[:k], " ")
		if (v == layout.RoleBuilder || v == layout.RoleReviewer) && ehBinarioForge(bin) {
			return v, bin, true
		}
		return "", "", false
	}
	return "", "", false
}

// WorkersAtivos lista os workers vivos do projeto. Vêm de duas fontes, sem repetir PID:
//   - o registro (.forge/runtime/workers, dentro do próprio projeto): o PID está vivo no ps e o
//     comando dele ainda é de worker forge. Não depende do casamento por texto. É a única origem
//     que o forge up --reiniciar sinaliza;
//   - a detecção por texto ou pelo painel tmux da sessão do projeto (InspectProjectProcesses):
//     worker sem registro, com a versão deduzida do caminho ou "anterior". Só serve para avisar.
//
// Registro de PID morto, cujo PID virou outro programa ou outro worker (início ou binário
// diferentes do registrado, ver mesmoProcesso), é velho e ignorado. É o critério único de "worker
// vivo" (DUP-01).
func WorkersAtivos(dir string, runner CommandRunner) ([]WorkerAtivo, error) {
	rep, snapshot, err := inspecionar(dir, runner)
	if err != nil {
		return nil, err
	}
	regs := lerRegistros(dir)
	porPID := map[int]WorkerAtivo{}
	for pid, r := range regs {
		p, vivo := snapshot[pid]
		if !vivo {
			continue
		}
		w, ok := workerAtivoDe(pid, p.Command)
		if !ok || !mesmoProcesso(r, p, w.Bin) {
			continue // registro velho: o PID foi reaproveitado
		}
		w.Nome, w.Versao, w.Origem = r.Nome, r.Versao, OrigemRegistro
		if r.Bin != "" {
			w.Bin = r.Bin
		}
		porPID[pid] = w
	}
	for _, p := range rep.Processes {
		if _, ja := porPID[p.PID]; ja {
			continue
		}
		w, ok := workerAtivoDe(p.PID, p.Command)
		if !ok {
			continue
		}
		if v, ok := versaoDoCaminho(w.Bin); ok {
			w.Versao, w.Origem = v, OrigemCaminho
		}
		porPID[p.PID] = w
	}
	ativos := make([]WorkerAtivo, 0, len(porPID))
	for _, w := range porPID {
		ativos = append(ativos, w)
	}
	sort.Slice(ativos, func(i, j int) bool { return ativos[i].PID < ativos[j].PID })
	return ativos, nil
}

// toleranciaInicio é a diferença aceita entre o início do processo (agora menos o etime do ps) e o
// iniciado_em do registro: o worker grava o registro logo depois de carregar a configuração, e os
// dois relógios são truncados ao segundo.
const toleranciaInicio = 10 * time.Second

// agora é o relógio da conferência de identidade; variável para os testes.
var agora = time.Now

// mesmoProcesso confere que o processo vivo é o mesmo que gravou o registro, e não um PID
// reaproveitado: o início bate com iniciado_em (com toleranciaInicio) e, quando os dois são
// absolutos, o binário do comando é o do registro (comparado também sem symlinks). Sem início
// legível de algum dos lados, a identidade não se prova e o registro é tratado como velho.
func mesmoProcesso(r RegistroWorker, p rawProc, binDoComando string) bool {
	iniciado, err := time.Parse(time.RFC3339, r.IniciadoEm)
	if err != nil {
		return false
	}
	decorrido, ok := parseEtime(p.Elapsed)
	if !ok {
		return false
	}
	diff := agora().Add(-decorrido).Sub(iniciado)
	if diff < -toleranciaInicio || diff > toleranciaInicio {
		return false
	}
	if filepath.IsAbs(r.Bin) && filepath.IsAbs(binDoComando) && !mesmoArquivo(r.Bin, binDoComando) {
		return false
	}
	return true
}

// mesmoArquivo compara dois caminhos absolutos, direto ou sem symlinks (no Linux o
// os.Executable resolve o link e o ps mostra o caminho chamado).
func mesmoArquivo(a, b string) bool {
	if a == b {
		return true
	}
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

// parseEtime lê o etime do ps: [[dd-]hh:]mm:ss.
func parseEtime(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)
	dias := 0
	if i := strings.IndexByte(s, '-'); i >= 0 {
		d, err := strconv.Atoi(s[:i])
		if err != nil || d < 0 {
			return 0, false
		}
		dias, s = d, s[i+1:]
	}
	partes := strings.Split(s, ":")
	if len(partes) < 2 || len(partes) > 3 {
		return 0, false
	}
	total := 0
	for _, pt := range partes {
		n, err := strconv.Atoi(pt)
		if err != nil || n < 0 {
			return 0, false
		}
		total = total*60 + n
	}
	return time.Duration(dias)*24*time.Hour + time.Duration(total)*time.Second, true
}

// maxComando limita o comando guardado no WorkerAtivo (o que o usuário vê para fechar à mão).
const maxComando = 120

// workerAtivoDe monta o WorkerAtivo de um processo cujo comando é de worker forge; origem
// "anterior" até alguém provar outra.
func workerAtivoDe(pid int, command string) (WorkerAtivo, bool) {
	papel, bin, ok := workerDoComando(command)
	if !ok {
		return WorkerAtivo{}, false
	}
	w := WorkerAtivo{Papel: papel, Nome: "forge-" + papel, PID: pid, Origem: OrigemAnterior, Comando: comandoCurto(command)}
	if filepath.IsAbs(bin) {
		w.Bin = bin
	}
	return w, true
}

// comandoCurto tira caracteres de controle (o comando vem do ps e vai para o terminal) e limita o
// tamanho.
func comandoCurto(command string) string {
	limpo := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			return -1
		}
		return r
	}, command)
	if r := []rune(limpo); len(r) > maxComando {
		return string(r[:maxComando-1]) + "…"
	}
	return limpo
}

// WorkersDeOutraVersao devolve os workers de versão diferente da informada e os de origem
// "anterior". Versão não comparável (vazia ou dev), de qualquer lado, não conta como diferente.
func WorkersDeOutraVersao(ativos []WorkerAtivo, versao string) []WorkerAtivo {
	var res []WorkerAtivo
	for _, w := range ativos {
		switch {
		case w.Origem == OrigemAnterior:
			res = append(res, w)
		case !config.VersaoComparavel(versao) || !config.VersaoComparavel(w.Versao):
		case config.VersaoMenor(w.Versao, versao) || config.VersaoMenor(versao, w.Versao):
			res = append(res, w)
		}
	}
	return res
}

// versaoDoCaminho extrai a versão do caminho do cache do wrapper npm
// (<cache>/forge-sdd/<versão>/forge-sdd). Nada é executado (SEG-01).
func versaoDoCaminho(exe string) (string, bool) {
	m := caminhoWorker.FindStringSubmatch(exe)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// VersoesAntigasNoCache conta as pastas de versão anteriores a versao ao lado do binário exe no
// cache do npm (<cache>/forge-sdd/<versão>/forge-sdd). Só lê nomes de pasta, nada é executado
// nem apagado; exe fora do cache ou falha de leitura devolve 0 (fix-104-21, item 7).
func VersoesAntigasNoCache(exe, versao string) int {
	if _, ok := versaoDoCaminho(exe); !ok || !config.VersaoComparavel(versao) {
		return 0
	}
	ents, err := os.ReadDir(filepath.Dir(filepath.Dir(exe)))
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range ents {
		if e.IsDir() && pastaVersao.MatchString(e.Name()) && config.VersaoMenor(e.Name(), versao) {
			n++
		}
	}
	return n
}
