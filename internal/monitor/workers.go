package monitor

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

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

// papelDoProcesso extrai builder ou reviewer do papel inferido pelo ps ("forge-builder-ctl ...").
func papelDoProcesso(role string) string {
	for _, p := range []string{layout.RoleBuilder, layout.RoleReviewer} {
		if strings.HasPrefix(role, "forge-"+p+"-ctl") {
			return p
		}
	}
	return ""
}

// WorkersAtivos cruza os despachantes vivos do projeto (InspectProjectProcesses) com os
// registros, pelo PID. Registro de PID que não está vivo é ignorado. É o critério único de
// "worker vivo" (DUP-01).
func WorkersAtivos(dir string, runner CommandRunner) ([]WorkerAtivo, error) {
	rep, err := InspectProjectProcesses(dir, runner)
	if err != nil {
		return nil, err
	}
	regs := lerRegistros(dir)
	var ativos []WorkerAtivo
	for _, p := range rep.Processes {
		if !strings.Contains(p.Role, "despachante") {
			continue
		}
		papel := papelDoProcesso(p.Role)
		w := WorkerAtivo{Papel: papel, PID: p.PID, Origem: OrigemAnterior}
		if papel != "" {
			w.Nome = "forge-" + papel
		}
		if fs := strings.Fields(p.Command); len(fs) > 0 && filepath.IsAbs(fs[0]) {
			w.Bin = fs[0]
		}
		if r, ok := regs[p.PID]; ok {
			w.Nome, w.Versao, w.Origem = r.Nome, r.Versao, OrigemRegistro
			if r.Bin != "" {
				w.Bin = r.Bin
			}
			if w.Papel == "" {
				w.Papel = r.Papel
			}
		} else if v, ok := versaoDoCaminho(w.Bin); ok {
			w.Versao, w.Origem = v, OrigemCaminho
		}
		ativos = append(ativos, w)
	}
	return ativos, nil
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
