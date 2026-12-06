package pipeline

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
)

// Estado da esteira por iniciativa (feat-126-08, ADR-0035): `.forge/runtime/esteira/<iniciativa>.json`.
// Guarda a fase, a onda, o commit da principal em que a aprovação foi lida, a parada e, por task, o
// HEAD aprovado e se já entrou na integração. Serve para retomar do disco sem mesclar duas vezes. A
// leitura é estrita (SEG-01): campo desconhecido, valor fora do enum, tamanho acima do limite, link
// simbólico ou iniciativa trocada recusam o arquivo inteiro, e quem lê não avança com estado ruim.

// Fases da iniciativa na esteira (plan.md).
const (
	FaseConstruindo      = "construindo"
	FaseIntegrando       = "integrando"
	FasePRFinal          = "pr_final"
	FaseAguardandoMerge  = "aguardando_merge"
	schemaEsteira        = 1
	maxEstadoEsteira     = 64 << 10
	maxTasksDaEsteira    = 200
	maxOndaDaEsteira     = 999
	maxVistosDaEsteira   = 1000
	estadoTaskPendente   = "pendente"
	estadoTaskDespachada = "despachada"
	estadoTaskJuntando   = "juntando"
	estadoTaskIntegrada  = "integrada"
)

// Motivos de parada (ADR-0035 D-6); a feat-126-09 trata cada um.
const (
	ParadaTentativas = "tentativas"
	ParadaEscopo     = "escopo"
	ParadaInformacao = "informacao"
	// RetidaPorFix segura uma task integrada cuja correção pede o merge do dono (feat-126-09).
	RetidaPorFix = "fix"
	SemParada    = ""
)

// ErrEstadoEsteira: o arquivo de estado não é confiável; a esteira não avança.
var ErrEstadoEsteira = errors.New("o estado da esteira está ilegível ou corrompido")

// TaskDaEsteira é o que a esteira sabe de uma task.
type TaskDaEsteira struct {
	Estado  string `json:"estado"`
	PR      int    `json:"pr,omitempty"`
	HeadSHA string `json:"head_sha,omitempty"`
	// Retida segura só esta task e as dependentes (escopo ou fix) até o dono mesclar na principal;
	// Tipo é a ampliação (enum). Vistos é o conjunto de nomes de features e fixes da principal e Spec é
	// o hash da spec da task quando ela foi retida: só um fix novo que cite a task, ou a spec dela
	// mudada na principal, libera (merge de outra task não). Liberada guarda o que já foi aprovado.
	Retida   string   `json:"retida,omitempty"`
	Tipo     string   `json:"tipo,omitempty"`
	Vistos   []string `json:"vistos,omitempty"`
	Spec     string   `json:"spec,omitempty"`
	Liberada string   `json:"liberada,omitempty"`
}

// EstadoEsteira é o arquivo de estado de uma iniciativa.
type EstadoEsteira struct {
	Schema     int    `json:"schema"`
	Iniciativa string `json:"iniciativa"`
	Fase       string `json:"fase"`
	Onda       int    `json:"onda"`
	Aprovacao  string `json:"aprovacao"`
	Integracao string `json:"integracao"`
	Parada     string `json:"parada,omitempty"`
	PRFinal    int    `json:"pr_final,omitempty"`
	// Avisado é o último aviso ou fix do PR final, preso ao HEAD (`<motivo>:<head_sha>`): commit novo
	// no PR final reabre a decisão e o mesmo HEAD não repete o aviso.
	Avisado    string                   `json:"avisado,omitempty"`
	Atualizado string                   `json:"atualizado,omitempty"`
	Tasks      map[string]TaskDaEsteira `json:"tasks"`
}

var taskDaEsteiraRe = regexp.MustCompile(`^feat-[a-z0-9]+-[0-9]{2}[a-z]?$`)

func arquivoDaEsteira(dir, iniciativa string) (string, error) {
	if !layout.ValidInitiative(iniciativa) || len(iniciativa) > 100 {
		return "", fmt.Errorf("iniciativa %q inválida", LimparTextoDelegacao(iniciativa, 60))
	}
	return filepath.Join(layout.ForgeRuntime(dir), "esteira", iniciativa+".json"), nil
}

func dirDosLocksDaEsteira(dir string) string {
	return filepath.Join(layout.ForgeRuntime(dir), "esteira", "locks")
}

// LerEsteira lê o estado. Arquivo ausente devolve (nil, nil): a iniciativa ainda não entrou na
// esteira. Qualquer outra anomalia é ErrEstadoEsteira.
func LerEsteira(dir, iniciativa string) (*EstadoEsteira, error) {
	caminho, err := arquivoDaEsteira(dir, iniciativa)
	if err != nil {
		return nil, err
	}
	fi, err := os.Lstat(caminho)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEstadoEsteira, err)
	}
	if !fi.Mode().IsRegular() || fi.Size() > maxEstadoEsteira {
		return nil, fmt.Errorf("%w: não é um arquivo regular ou passa de %d bytes", ErrEstadoEsteira, maxEstadoEsteira)
	}
	f, err := os.Open(caminho)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEstadoEsteira, err)
	}
	defer f.Close()
	dados, err := io.ReadAll(io.LimitReader(f, maxEstadoEsteira+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEstadoEsteira, err)
	}
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.DisallowUnknownFields()
	var e EstadoEsteira
	if err := dec.Decode(&e); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEstadoEsteira, LimparTextoDelegacao(err.Error(), 160))
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%w: há conteúdo depois do objeto", ErrEstadoEsteira)
	}
	if err := e.validar(iniciativa); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrEstadoEsteira, err)
	}
	return &e, nil
}

func (e *EstadoEsteira) validar(iniciativa string) error {
	if e.Schema != schemaEsteira {
		return fmt.Errorf("schema %d desconhecido", e.Schema)
	}
	if e.Iniciativa != iniciativa {
		return errors.New("o estado é de outra iniciativa")
	}
	switch e.Fase {
	case FaseConstruindo, FaseIntegrando, FasePRFinal, FaseAguardandoMerge, FaseEncerrada:
	default:
		return fmt.Errorf("fase %q desconhecida", LimparTextoDelegacao(e.Fase, 30))
	}
	switch e.Parada {
	case SemParada, ParadaTentativas, ParadaEscopo, ParadaInformacao:
	default:
		return fmt.Errorf("parada %q desconhecida", LimparTextoDelegacao(e.Parada, 30))
	}
	if e.Avisado != "" && (!finalAvisadoRe.MatchString(e.Avisado) || e.PRFinal <= 0) {
		return errors.New("aviso do PR final inválido")
	}
	if e.Onda < 0 || e.Onda > maxOndaDaEsteira || e.PRFinal < 0 {
		return errors.New("onda ou PR final fora da faixa")
	}
	if !hexaSHA.MatchString(e.Aprovacao) || len(e.Aprovacao) < 40 {
		return errors.New("o commit da aprovação é inválido")
	}
	if want, err := BranchDeIntegracao(iniciativa); err != nil || e.Integracao != want {
		return errors.New("a branch de integração não é a da iniciativa")
	}
	if e.Atualizado != "" {
		if _, err := time.Parse(time.RFC3339, e.Atualizado); err != nil {
			return errors.New("data inválida")
		}
	}
	if e.Tasks == nil || len(e.Tasks) > maxTasksDaEsteira {
		return errors.New("lista de tasks ausente ou grande demais")
	}
	for id, t := range e.Tasks {
		if !taskDaEsteiraRe.MatchString(id) {
			return fmt.Errorf("task %q inválida", LimparTextoDelegacao(id, 30))
		}
		switch t.Estado {
		case estadoTaskPendente, estadoTaskDespachada:
		case estadoTaskJuntando, estadoTaskIntegrada:
			if len(t.HeadSHA) < 40 || !hexaSHA.MatchString(t.HeadSHA) {
				return fmt.Errorf("task %s sem o HEAD aprovado", id)
			}
		default:
			return fmt.Errorf("estado %q desconhecido para %s", LimparTextoDelegacao(t.Estado, 30), id)
		}
		if t.HeadSHA != "" && (len(t.HeadSHA) < 40 || !hexaSHA.MatchString(t.HeadSHA)) {
			return fmt.Errorf("HEAD de %s inválido", id)
		}
		if t.PR < 0 || len(t.Vistos) > maxVistosDaEsteira || len(t.Spec) > 64 {
			return fmt.Errorf("PR ou retenção de %s inválido", id)
		}
		switch t.Retida {
		case SemParada, ParadaEscopo, RetidaPorFix:
		default:
			return fmt.Errorf("retenção %q desconhecida para %s", LimparTextoDelegacao(t.Retida, 30), id)
		}
		if (t.Tipo != "" && !harness.TipoDeAmpliacaoValido(t.Tipo)) || (t.Liberada != "" && t.Liberada != RetidaPorFix && !harness.TipoDeAmpliacaoValido(t.Liberada)) {
			return fmt.Errorf("tipo de ampliação de %s desconhecido", id)
		}
	}
	return nil
}

// GravarEsteira grava o estado de forma atômica; recusa caminho que seja link simbólico.
func GravarEsteira(dir string, e *EstadoEsteira, agora time.Time) error {
	caminho, err := arquivoDaEsteira(dir, e.Iniciativa)
	if err != nil {
		return err
	}
	if fi, err := os.Lstat(caminho); err == nil && !fi.Mode().IsRegular() {
		return fmt.Errorf("%w: o caminho não é um arquivo regular", ErrEstadoEsteira)
	}
	e.Schema = schemaEsteira
	e.Atualizado = agora.UTC().Format(time.RFC3339)
	if e.Tasks == nil {
		e.Tasks = map[string]TaskDaEsteira{}
	}
	if err := e.validar(e.Iniciativa); err != nil {
		return fmt.Errorf("%w: %v", ErrEstadoEsteira, err)
	}
	dados, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	return atomico.GravarArquivo(caminho, append(dados, '\n'), 0o600)
}
