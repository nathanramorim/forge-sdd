package queue

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
)

// Leitura tolerante dos pareceres já gravados (fix-106-40): só veredito e head_sha. O que não
// pode ser lido é erro, nunca "sem violação".

// maxRegistroBytes limita a leitura de um registro (SEG-02).
const maxRegistroBytes = 8 << 20

// vigente é o parecer que vale para uma task, com o JSON como está gravado.
type vigente struct {
	parecer harness.ParecerMinimo
	bruto   json.RawMessage
}

// itemLido é uma task de queue.json ou de state/ na leitura tolerante.
type itemLido struct {
	taskID  string
	vigente *vigente // nil quando não há parecer
}

// chaveTask identifica a task em revisão, cuja violação sem SHA a própria revisão supera.
type chaveTask struct {
	fila   string
	indice int
	sid    string
}

func lerRegistro(path string) (map[string]json.RawMessage, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		return nil, errors.New("não é um arquivo regular")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxRegistroBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxRegistroBytes {
		return nil, fmt.Errorf("excede %d bytes", maxRegistroBytes)
	}
	return harness.LerObjeto(data)
}

func ilegivel(path string, err error) error {
	return fmt.Errorf("registro ilegível %s: %w", path, err)
}

// lerParecerGravado lê um arquivo de verdicts/ ou de histórico.
func lerParecerGravado(path string) (harness.ParecerMinimo, error) {
	campos, err := lerRegistro(path)
	if err != nil {
		return harness.ParecerMinimo{}, ilegivel(path, err)
	}
	p, err := harness.LerParecerMinimo(campos)
	if err != nil {
		return p, ilegivel(path, err)
	}
	return p, nil
}

// lerItem lê task_id e governance_verdict de uma task; null conta como ausente.
func lerItem(campos map[string]json.RawMessage) (itemLido, error) {
	var it itemLido
	_ = json.Unmarshal(campos["task_id"], &it.taskID) // sem id legível, o parecer continua valendo
	bruto, ok := campos["governance_verdict"]
	if !ok || string(bruto) == "null" {
		return it, nil
	}
	parecer, err := harness.LerObjeto(bruto)
	if err != nil {
		return it, fmt.Errorf("governance_verdict com tipo errado: %w", err)
	}
	p, err := harness.LerParecerMinimo(parecer)
	if err != nil {
		return it, err
	}
	it.vigente = &vigente{parecer: p, bruto: bruto}
	return it, nil
}

// lerItensDaFila lê as tasks de um queue.json, na ordem do arquivo. Fila ausente é vazia.
func lerItensDaFila(path string) ([]itemLido, error) {
	campos, err := lerRegistro(path)
	if err != nil {
		if _, lerr := os.Lstat(path); errors.Is(lerr, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, ilegivel(path, err)
	}
	var brutos []map[string]json.RawMessage
	if raw, ok := campos["items"]; ok {
		if err := json.Unmarshal(raw, &brutos); err != nil {
			return nil, ilegivel(path, errors.New("items com tipo errado"))
		}
	}
	itens := make([]itemLido, len(brutos))
	for i, b := range brutos {
		if itens[i], err = lerItem(b); err != nil {
			return nil, ilegivel(path, err)
		}
	}
	return itens, nil
}

func lerEstado(path string) (itemLido, error) {
	campos, err := lerRegistro(path)
	if err != nil {
		return itemLido{}, ilegivel(path, err)
	}
	it, err := lerItem(campos)
	if err != nil {
		return it, ilegivel(path, err)
	}
	return it, nil
}

// listarJSON lista os .json de pasta. Pasta ausente é vazia; qualquer outra falha é erro.
func listarJSON(pasta string) ([]string, error) {
	entradas, err := os.ReadDir(pasta)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, ilegivel(pasta, err)
	}
	var out []string
	for _, e := range entradas {
		if strings.EqualFold(filepath.Ext(e.Name()), ".json") {
			out = append(out, filepath.Join(pasta, e.Name()))
		}
	}
	return out, nil
}

// pastasDeIniciativa devolve toda pasta de sdd/discovery, também as fora do padrão de nome e as
// ligadas por link, porque o guard lê todas elas.
func pastasDeIniciativa(dir string) ([]string, error) {
	raiz := layout.Discovery(dir)
	entradas, err := os.ReadDir(raiz)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, ilegivel(raiz, err)
	}
	var out []string
	for _, e := range entradas {
		p := filepath.Join(raiz, e.Name())
		fi, err := os.Stat(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return out, ilegivel(p, err)
		}
		if fi.IsDir() {
			out = append(out, p)
		}
	}
	return out, nil
}

// vigenteDaTask devolve o parecer vigente da task de índice i da fila ativa: o de state/ e, sem
// parecer ali, o de queue.json.
func vigenteDaTask(dir, taskID string, i int) (*vigente, *chaveTask, error) {
	fila := QueueFilePath(dir)
	chave := &chaveTask{fila: fila, indice: i}
	itens, err := lerItensDaFila(fila)
	if err != nil {
		return nil, nil, err
	}
	var atual *vigente
	if i < len(itens) {
		atual = itens[i].vigente
	}
	id := initiativeOfQueuePath(dir, fila)
	if id == "" || !stateModeActive(dir, id) {
		return atual, chave, nil
	}
	sid, err := StateID(taskID)
	if err != nil {
		return atual, chave, nil
	}
	chave.sid = sid
	path, err := StatePath(dir, id, taskID)
	if err != nil {
		return nil, nil, err
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return atual, chave, nil
	}
	estado, err := lerEstado(path)
	if err != nil {
		return nil, nil, err
	}
	if estado.vigente != nil {
		atual = estado.vigente
	}
	return atual, chave, nil
}

// consultarViolacoes recusa um conforme de head quando há, em qualquer iniciativa ou na fila
// antiga, violacao desse commit, violacao vigente sem head_sha ou registro ilegível.
func consultarViolacoes(dir, head string, propria *chaveTask) error {
	iniciativas, err := pastasDeIniciativa(dir)
	if err != nil {
		return fmt.Errorf("conforme recusado: %w", err)
	}
	for _, ini := range iniciativas {
		vdir := filepath.Join(ini, pastaVereditos)
		for _, pasta := range []string{vdir, filepath.Join(vdir, pastaHistorico)} {
			if err := consultarPasta(pasta, head); err != nil {
				return fmt.Errorf("conforme recusado: %w", err)
			}
		}
		id := filepath.Base(ini)
		ativo := stateModeActive(dir, id)
		if err := consultarFila(id, filepath.Join(ini, layout.QueueFileName), filepath.Join(ini, StateDirName), ativo, head, propria); err != nil {
			return fmt.Errorf("conforme recusado: %w", err)
		}
	}
	if err := consultarFila("", layout.LegacyQueueFile(dir), "", false, head, propria); err != nil {
		return fmt.Errorf("conforme recusado: %w", err)
	}
	if err := consultarPasta(filepath.Join(layout.QueueDir(dir), pastaHistorico), head); err != nil {
		return fmt.Errorf("conforme recusado: %w", err)
	}
	return nil
}

func violacaoDoHEAD(arquivo, head string) error {
	return fmt.Errorf("há violacao registrada para o HEAD %s em %s; só um commit novo libera", curto(head), arquivo)
}

// consultarPasta olha registros que não são vigentes em fila: só a violacao de head barra.
func consultarPasta(pasta, head string) error {
	arquivos, err := listarJSON(pasta)
	if err != nil {
		return err
	}
	for _, arq := range arquivos {
		p, err := lerParecerGravado(arq)
		if err != nil {
			return err
		}
		if p.Veredito == VerdictViolacao && p.DoCommit(head) {
			return violacaoDoHEAD(arq, head)
		}
	}
	return nil
}

// consultarFila olha queue.json e state/ de uma fila. A violacao de head barra em qualquer um
// deles; sem head_sha, só a vigente barra (estadoAtivo diz se state/ se sobrepõe à fila).
func consultarFila(iniciativa, fila, pastaEstado string, estadoAtivo bool, head string, propria *chaveTask) error {
	itens, err := lerItensDaFila(fila)
	if err != nil {
		return err
	}
	estados := map[string]itemLido{}
	if pastaEstado != "" {
		arquivos, err := listarJSON(pastaEstado)
		if err != nil {
			return err
		}
		for _, arq := range arquivos {
			it, err := lerEstado(arq)
			if err != nil {
				return err
			}
			base := filepath.Base(arq)
			estados[base[:len(base)-len(filepath.Ext(base))]] = it
		}
	}
	daPropria := propria != nil && propria.fila == fila
	naFila := map[string]bool{}
	for i, it := range itens {
		sid, errSID := StateID(it.taskID)
		if errSID == nil {
			naFila[sid] = true
		}
		v := it.vigente
		if v == nil || v.parecer.Veredito != VerdictViolacao {
			continue
		}
		if v.parecer.DoCommit(head) {
			return violacaoDoHEAD(fila, head)
		}
		sobreposto := estadoAtivo && errSID == nil && estados[sid].vigente != nil
		if v.parecer.HeadSHA == "" && !sobreposto && !(daPropria && propria.indice == i) {
			return violacaoSemSHA(iniciativa, fila, it.taskID, true)
		}
	}
	sids := make([]string, 0, len(estados))
	for sid := range estados {
		sids = append(sids, sid)
	}
	sort.Strings(sids)
	for _, sid := range sids {
		v := estados[sid].vigente
		if v == nil || v.parecer.Veredito != VerdictViolacao {
			continue
		}
		arquivo := filepath.Join(pastaEstado, sid+".json")
		if v.parecer.DoCommit(head) {
			return violacaoDoHEAD(arquivo, head)
		}
		if v.parecer.HeadSHA == "" && !(daPropria && propria.sid != "" && propria.sid == sid) {
			return violacaoSemSHA(iniciativa, arquivo, sid, naFila[sid])
		}
	}
	return nil
}

func violacaoSemSHA(iniciativa, arquivo, taskID string, naFila bool) error {
	onde := "na fila antiga (sem iniciativa ativa)"
	if iniciativa != "" {
		onde = fmt.Sprintf("na iniciativa %s (--iniciativa %s)", iniciativa, iniciativa)
	}
	saida := fmt.Sprintf("revise a task %s %s depois do retrabalho: forge queue next, forge queue complete e forge queue review %s", taskID, onde, taskID)
	if !naFila {
		saida = fmt.Sprintf("a task %s saiu da fila %s: devolva-a com forge queue enqueue --task <spec> --task-id %s e passe por "+
			"forge queue next, forge queue complete e forge queue review (se o next não a pegar, registre antes uma nova violacao)", taskID, onde, taskID)
	}
	return fmt.Errorf("há violacao sem head_sha vigente em %s, que pode ser deste HEAD; só a revisão da própria task a supera: %s", arquivo, saida)
}

// recusarAlvoNaFila recusa o registro fora da fila de um alvo que casa com task da fila da
// iniciativa ou da fila antiga; fila ilegível também recusa.
func recusarAlvoNaFila(dir, iniciativa, alvo string) error {
	daIniciativa, err := layout.InitiativeQueue(dir, iniciativa)
	if err != nil {
		return err
	}
	for _, fila := range []string{daIniciativa, layout.LegacyQueueFile(dir)} {
		if _, err := os.Lstat(fila); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		data, err := os.ReadFile(fila)
		var q Queue
		if err == nil {
			err = json.Unmarshal(data, &q)
		}
		if err != nil {
			return fmt.Errorf("não dá para saber se o alvo está na fila: %w", ilegivel(fila, err))
		}
		for _, it := range q.Items {
			if matchesTask(it.TaskID, alvo) {
				return fmt.Errorf("o alvo %q casa com a task %q da fila %s: registre com forge queue review %s, sem --fora-da-fila", alvo, it.TaskID, fila, it.TaskID)
			}
		}
	}
	return nil
}
