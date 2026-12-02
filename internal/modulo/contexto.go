package modulo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/layout"
)

// Limites do instantâneo (SEG-01): o que ele lê é dado não confiável e o que entrega a um
// processo de terceiros tem teto.
const (
	maxArquivoContexto  = 1 << 20
	maxIniciativasCtx   = 200
	maxFeaturesCtx      = 500
	maxInstantaneoBytes = 256 << 10
)

// Fontes são as leituras do core que o instantâneo reaproveita em vez de duplicar (DUP-01). Todas
// são injetadas (ARQ-02, TST-04); campo nil vale "indisponível" e o campo sai zerado.
type Fontes struct {
	// Classificar é a regra única de iniciativa ativa, backlog ou entregue. Só é chamada depois de
	// conferir que a pasta da iniciativa e os arquivos que a regra lê não são link simbólico.
	Classificar  func(dir, id string) (classe, motivo string)
	Modo         func(dir string) string
	WIPHumano    func(dir string) int
	MaxParalelas func(dir string) int
}

// FeatureCtx é o estado de uma feature no instantâneo.
type FeatureCtx struct {
	Feature string `json:"feature"`
	Estado  string `json:"estado"`
	PR      int    `json:"pr,omitempty"`
}

// IniciativaCtx é uma iniciativa no instantâneo.
type IniciativaCtx struct {
	ID       string       `json:"id"`
	Classe   string       `json:"classe"`
	Features []FeatureCtx `json:"features"`
}

// Instantaneo é o que `forge modulo contexto --json` entrega (contrato v1, só aditivo).
type Instantaneo struct {
	Contrato         int             `json:"contrato"`
	Modo             string          `json:"modo,omitempty"`
	WIPHumano        int             `json:"wip_humano"`
	MaxParallelTasks int             `json:"max_parallel_tasks,omitempty"`
	Iniciativas      []IniciativaCtx `json:"iniciativas"`
	Truncado         bool            `json:"truncado,omitempty"`
}

type itemFilaCtx struct {
	TaskID string `json:"task_id"`
	Status string `json:"status"`
	PR     int    `json:"pr"`
}

type filaCtx struct {
	Items []itemFilaCtx `json:"items"`
}

// Contexto monta a foto de leitura do estado. Só lê: não grava nada, não segue link simbólico,
// limita o tamanho de tudo e entrega só campos de formato fechado, sem texto livre do projeto.
// Uma iniciativa ou fila ilegível, grande demais ou hostil é omitida; o resto continua.
func Contexto(dir string, f Fontes) (Instantaneo, error) {
	out := Instantaneo{Contrato: ContratoAtual, Iniciativas: []IniciativaCtx{}}
	cfg := configSemLink(dir)
	if f.Modo != nil && cfg {
		out.Modo = textoModo(f.Modo(dir))
	}
	if f.WIPHumano != nil && regularSemLink(dir, "sdd", "memory", "constitution.md") {
		out.WIPHumano = limitar(f.WIPHumano(dir), 0, 1000)
	}
	if f.MaxParalelas != nil && cfg {
		out.MaxParallelTasks = limitar(f.MaxParalelas(dir), 0, 64)
	}
	nomes, err := iniciativasSemLink(dir)
	if err != nil {
		return out, err
	}
	for _, id := range nomes {
		if len(out.Iniciativas) >= maxIniciativasCtx {
			out.Truncado = true
			break
		}
		ini, ok := iniciativaCtx(dir, id, f, &out.Truncado)
		if ok {
			out.Iniciativas = append(out.Iniciativas, ini)
		}
	}
	if b, err := json.Marshal(out); err != nil || len(b) > maxInstantaneoBytes {
		return Instantaneo{}, errors.New("instantâneo maior que o limite")
	}
	return out, nil
}

func iniciativaCtx(dir, id string, f Fontes, truncado *bool) (IniciativaCtx, bool) {
	base := []string{"sdd", "discovery", id}
	fila := append(append([]string{}, base...), layout.QueueFileName)
	status := append(append([]string{}, base...), layout.StatusFileName)
	fixes := append(append([]string{}, base...), layout.FixesDirName)
	for _, p := range [][]string{fila, status, fixes} {
		if !semLinkSeExistir(dir, p...) {
			return IniciativaCtx{}, false
		}
	}
	ini := IniciativaCtx{ID: id, Features: []FeatureCtx{}}
	if existe, _, _ := componentesSemLink(dir, fila...); existe {
		data, ok := lerRegularLimitado(dir, fila...)
		if !ok {
			return IniciativaCtx{}, false
		}
		var q filaCtx
		if json.Unmarshal(data, &q) != nil {
			return IniciativaCtx{}, false
		}
		for _, it := range q.Items {
			if len(ini.Features) >= maxFeaturesCtx {
				*truncado = true
				break
			}
			if !featureEventoRe.MatchString(it.TaskID) {
				continue
			}
			ini.Features = append(ini.Features, FeatureCtx{Feature: it.TaskID, Estado: estadoCtx(it.Status), PR: prCtx(it.PR)})
		}
	}
	if f.Classificar != nil {
		ini.Classe, _ = f.Classificar(dir, id)
	}
	switch ini.Classe {
	case "ativa", "backlog", "concluida":
	default:
		ini.Classe = ""
	}
	return ini, true
}

// configSemLink diz se o arquivo de configuração do forge, se existir, é regular e sem link.
func configSemLink(dir string) bool {
	rel, err := filepath.Rel(dir, layout.ForgeConfigFile(dir))
	if err != nil {
		return false
	}
	return semLinkSeExistir(dir, strings.Split(filepath.ToSlash(rel), "/")...)
}

func estadoCtx(s string) string {
	if estadosValidos[s] {
		return s
	}
	return "desconhecido"
}

func textoModo(s string) string {
	if s == "normal" || s == "advanced" {
		return s
	}
	return ""
}

func prCtx(n int) int {
	if n < 1 || n > maxPR {
		return 0
	}
	return n
}

func limitar(n, lo, hi int) int {
	if n < lo || n > hi {
		return lo
	}
	return n
}

// iniciativasSemLink lista as pastas de iniciativa de nome válido, sem seguir link simbólico.
func iniciativasSemLink(dir string) ([]string, error) {
	if !dirSemLink(dir, "sdd", "discovery") {
		return nil, nil
	}
	entradas, err := os.ReadDir(filepath.Join(dir, "sdd", "discovery"))
	if err != nil {
		return nil, fmt.Errorf("ler as iniciativas: %w", err)
	}
	var nomes []string
	for _, e := range entradas {
		if e.Type()&os.ModeSymlink != 0 || !e.IsDir() || len(e.Name()) > 80 || !layout.ValidInitiative(e.Name()) {
			continue
		}
		nomes = append(nomes, e.Name())
	}
	sort.Strings(nomes)
	return nomes, nil
}

// componentesSemLink confere que cada componente existente do caminho não é link simbólico.
// Devolve existe=false quando o caminho não existe.
func componentesSemLink(dir string, partes ...string) (existe, ok bool, modo os.FileMode) {
	atual := dir
	for _, p := range partes {
		atual = filepath.Join(atual, p)
		fi, err := os.Lstat(atual)
		if errors.Is(err, os.ErrNotExist) {
			return false, true, 0
		}
		if err != nil || fi.Mode()&os.ModeSymlink != 0 {
			return false, false, 0
		}
		modo = fi.Mode()
	}
	return true, true, modo
}

func dirSemLink(dir string, partes ...string) bool {
	existe, ok, modo := componentesSemLink(dir, partes...)
	return existe && ok && modo.IsDir()
}

func regularSemLink(dir string, partes ...string) bool {
	existe, ok, modo := componentesSemLink(dir, partes...)
	return existe && ok && modo.IsRegular()
}

// semLinkSeExistir é verdadeiro se o caminho não existe ou existe sem link simbólico no caminho.
func semLinkSeExistir(dir string, partes ...string) bool {
	_, ok, _ := componentesSemLink(dir, partes...)
	return ok
}

// lerRegularLimitado lê um arquivo regular, sem link simbólico, de no máximo maxArquivoContexto.
func lerRegularLimitado(dir string, partes ...string) ([]byte, bool) {
	if !regularSemLink(dir, partes...) {
		return nil, false
	}
	f, err := os.Open(filepath.Join(append([]string{dir}, partes...)...))
	if err != nil {
		return nil, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxArquivoContexto+1))
	if err != nil || len(data) > maxArquivoContexto {
		return nil, false
	}
	return data, true
}
