package main

import (
	"sort"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/forge-sdd/cli/internal/queue"
)

// emissorDoProjeto resolve o emissor de eventos de dir. Sem módulo permitido e ativo devolve nil:
// nada é montado, nada toca a pasta do usuário e nenhum processo nasce (RN-1). A principal decide
// quais módulos valem (depsModulos); a árvore de trabalho só restringe. Injetável nos testes.
var emissorDoProjeto = func(dir string) *modulo.Emissor {
	d := depsModulos()
	d.Raiz = moduloRaiz
	return modulo.NovoEmissor(dir, d, moduloAmbiente)
}

// fotoEstados guarda o estado de cada task antes do comando, para o evento dizer de onde veio.
type fotoEstados map[string]string

// fotografarFila lê os estados da fila (iniciativa vazia vale a ativa). Sem emissor ligado não lê
// nada. Falha de leitura vira foto vazia: o evento é melhor esforço.
func fotografarFila(em *modulo.Emissor, dir, ini string) (fotoEstados, string) {
	if !em.Ligado() {
		return nil, ""
	}
	if ini == "" {
		ini, _, _ = layout.ResolveInitiative(dir)
	}
	return lerEstados(dir, ini), ini
}

func lerEstados(dir, ini string) fotoEstados {
	var q *queue.Queue
	var err error
	if ini == "" {
		q, err = queue.Load(dir)
	} else {
		q, err = queue.LoadForInitiative(dir, ini)
	}
	foto := fotoEstados{}
	if err != nil {
		return foto
	}
	for _, it := range q.Items {
		foto[it.TaskID] = it.Status
	}
	return foto
}

// emitirMudancas avisa cada task cujo estado mudou desde a foto (feature.estado_mudou). Roda
// depois da gravação, nunca antes (ADR-0015/0016). Devolve os IDs que mudaram.
func emitirMudancas(em *modulo.Emissor, dir, ini string, antes fotoEstados) []string {
	if !em.Ligado() || antes == nil {
		return nil
	}
	var mudaram []string
	depois := lerEstados(dir, ini)
	for _, id := range idsOrdenados(depois) {
		de, existia := antes[id]
		if !existia || de == depois[id] {
			continue
		}
		em.Emitir(modulo.EventoEstadoMudou, modulo.Dados{Iniciativa: ini, Feature: id, De: de, Para: depois[id]})
		mudaram = append(mudaram, id)
	}
	return mudaram
}

func idsOrdenados(m fotoEstados) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// emitirPromovidas avisa as promoções reais da reconciliação (nunca a simulação).
func emitirPromovidas(em *modulo.Emissor, rel queue.Relatorio) {
	if !em.Ligado() || rel.DryRun || rel.Pulada {
		return
	}
	for _, p := range rel.Promovidas {
		em.Emitir(modulo.EventoEstadoMudou, modulo.Dados{Iniciativa: p.Iniciativa, Feature: p.TaskID, De: p.De, Para: queue.StatusMerged})
		if p.PR > 0 {
			em.Emitir(modulo.EventoPRMesclado, modulo.Dados{Iniciativa: p.Iniciativa, Feature: p.TaskID, PR: p.PR})
		}
	}
}

// emitirVeredito avisa o parecer gravado (veredito.gravado) e a mudança de estado que ele causou.
// Só leva ponto e SHA de formato válido; o texto do parecer nunca sai do core.
func emitirVeredito(em *modulo.Emissor, dir, ini string, antes fotoEstados, taskID string, res *queue.Registro) {
	if !em.Ligado() {
		return
	}
	feature := taskID
	if res.Item != nil {
		feature = res.Item.TaskID
	}
	conforme := res.Parecer.Veredito == queue.VerdictConforme
	d := modulo.Dados{Iniciativa: ini, Feature: feature, Conforme: &conforme}
	if res.Parecer.Ponto == "spec" || res.Parecer.Ponto == "entrega" {
		d.Ponto = res.Parecer.Ponto
	}
	if modulo.SHAValido(res.Parecer.HeadSHA) {
		d.HeadSHA = res.Parecer.HeadSHA
	}
	em.Emitir(modulo.EventoVereditoGravado, d)
	emitirMudancas(em, dir, ini, antes)
}

// emitirPRAberto avisa o PR aberto de cada task do job e a mudança de estado que ele causou.
func emitirPRAberto(em *modulo.Emissor, dir, ini string, tasks []string, pr int, antes fotoEstados) {
	if !em.Ligado() || pr <= 0 {
		return
	}
	for _, t := range tasks {
		em.Emitir(modulo.EventoPRAberto, modulo.Dados{Iniciativa: ini, Feature: t, PR: pr})
	}
	emitirMudancas(em, dir, ini, antes)
}

// emitirVereditoSeGravou só emite quando o registro terminou sem erro: Revisar pode devolver o
// registro junto com um erro (por exemplo, falha ao retirar conformes), e então nada é avisado.
func emitirVereditoSeGravou(em *modulo.Emissor, dir, ini string, antes fotoEstados, taskID string, res *queue.Registro, err error) {
	if err != nil || res == nil {
		return
	}
	emitirVeredito(em, dir, ini, antes, taskID, res)
}
