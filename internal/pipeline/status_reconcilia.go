package pipeline

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/vcs"
)

// PrazoStatusReconcilia é o prazo total da consulta ao GitHub feita pelo forge status; o executor
// do gh usa o mesmo prazo por chamada (feat-119-01b).
const PrazoStatusReconcilia = 4 * time.Second

// maxAvisosDoStatus limita os avisos do reconciliador mostrados no status; o resto vira uma linha.
const maxAvisosDoStatus = 5

// OpcoesStatusReconcilia configura ReconciliarParaStatus. Adaptador nil vale VCS ilegível
// (consulta pulada). NaRaiz false (worktree) roda em DryRun: nada é gravado na fila.
type OpcoesStatusReconcilia struct {
	Adaptador vcs.Adaptador
	Prazo     time.Duration
	Agora     func() time.Time
	NaRaiz    bool
}

// ReconciliarParaStatus roda queue.Reconciliar antes de o status ler a fila (decisão 1 do dono,
// 01/12): sem candidatas ou com o cache válido não consulta o gh; consulta pulada (sem gh, sem
// rede, prazo, VCS nenhum) não grava nada e devolve a linha "GitHub não consultado"; em worktree
// só simula e avisa. Grava só promoções a merged, na raiz principal, e nunca arquiva. Os avisos
// voltam saneados (SEG-01). Erro só para falha local (ler a fila).
func ReconciliarParaStatus(dir string, o OpcoesStatusReconcilia) ([]string, error) {
	agora := o.Agora
	if agora == nil {
		agora = time.Now
	}
	prazo := o.Prazo
	if prazo <= 0 {
		prazo = PrazoStatusReconcilia
	}
	digital, n, err := queue.DigitalDasCandidatas(dir, "")
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, nil
	}
	if c, ok := queue.LerCache(dir); ok && queue.CacheValido(c, digital, agora()) {
		if c.Pulada {
			return []string{linhaNaoConsultado(fmt.Sprintf("consulta recente falhou; nova tentativa em até %s", queue.ValidadeCachePulada))}, nil
		}
		return nil, nil
	}
	if o.Adaptador == nil {
		avisos := []string{linhaNaoConsultado("VCS da Constituição ilegível")}
		return comAvisoDoCache(avisos, gravarCacheDoStatus(dir, digital, agora(), true)), nil
	}
	rel, err := queue.Reconciliar(dir, queue.OpcoesReconciliar{
		DryRun: !o.NaRaiz, Adaptador: o.Adaptador, PrazoTotal: prazo, Agora: agora,
	})
	if err != nil {
		return nil, err
	}
	avisos := avisosDoStatus(rel, o.NaRaiz)
	switch {
	case rel.Pulada:
		return comAvisoDoCache(avisos, gravarCacheDoStatus(dir, digital, agora(), true)), nil
	case !o.NaRaiz && len(rel.Promovidas) > 0:
		// Em worktree o cache não guarda a simulação: o aviso volta até a raiz gravar.
		return avisos, nil
	case len(rel.Promovidas) > 0:
		if digital, _, err = queue.DigitalDasCandidatas(dir, ""); err != nil {
			return avisos, nil
		}
	}
	return comAvisoDoCache(avisos, gravarCacheDoStatus(dir, digital, agora(), false)), nil
}

// avisosDoStatus monta as linhas do status a partir do relatório: o motivo do pulo, as promoções
// gravadas (raiz) ou simuladas (worktree) e até maxAvisosDoStatus avisos do reconciliador.
func avisosDoStatus(rel queue.Relatorio, naRaiz bool) []string {
	var out []string
	motivo, iPulo := queue.MotivoDoPulo(rel)
	if rel.Pulada {
		out = append(out, linhaNaoConsultado(motivo))
	}
	if n := len(rel.Promovidas); n > 0 {
		if naRaiz {
			out = append(out, fmt.Sprintf("%d task(s) entregue(s) gravada(s) como merged pelo GitHub; a fila fica sem commit até o próximo PR", n))
		} else {
			out = append(out, fmt.Sprintf("%d task(s) entregue(s) não gravadas; rode forge status na raiz principal", n))
		}
	}
	var extras []string
	for i, a := range rel.Avisos {
		if i != iPulo {
			extras = append(extras, sanearAviso(a))
		}
	}
	if len(extras) > maxAvisosDoStatus {
		resto := len(extras) - maxAvisosDoStatus
		extras = append(extras[:maxAvisosDoStatus], fmt.Sprintf("mais %d aviso(s) da reconciliação; rode forge queue reconcile --dry-run para ver", resto))
	}
	return append(out, extras...)
}

// linhaNaoConsultado é a linha da degradação (item 8 da fix-119-01).
func linhaNaoConsultado(motivo string) string {
	return fmt.Sprintf("GitHub não consultado (%s); lista pode estar defasada", sanearAviso(motivo))
}

// sanearAviso tira ANSI e caracteres de controle do texto vindo do gh (SEG-01).
func sanearAviso(s string) string { return notify.Sanitize(s, 1<<10, false) }

func gravarCacheDoStatus(dir, digital string, quando time.Time, pulada bool) error {
	return queue.GravarCache(dir, queue.CacheReconciliacao{Digital: digital, Quando: quando.UTC().Format(time.RFC3339), Pulada: pulada})
}

// comAvisoDoCache acrescenta o aviso de cache não gravado (o status segue; só consulta de novo).
func comAvisoDoCache(avisos []string, err error) []string {
	if err != nil {
		avisos = append(avisos, "cache da reconciliação não gravado: "+sanearAviso(err.Error()))
	}
	return avisos
}

// RenovarCacheReconciliacao grava o cache depois de um forge queue reconcile completo (sem
// --iniciativa nem --dry-run), que sempre consulta: o próximo status aproveita a consulta.
func RenovarCacheReconciliacao(dir string, rel queue.Relatorio, agora time.Time) error {
	digital, n, err := queue.DigitalDasCandidatas(dir, "")
	if err != nil || n == 0 {
		return err
	}
	return gravarCacheDoStatus(dir, digital, agora, rel.Pulada)
}

// EhRaizPrincipal diz se dir está na raiz principal do repositório (onde .git é pasta) e não num
// worktree (onde .git é arquivo "gitdir: ..."). Sem repositório vale não: o status só simula.
func EhRaizPrincipal(dir string) bool {
	atual, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	for {
		if info, err := os.Lstat(filepath.Join(atual, ".git")); err == nil {
			return info.IsDir()
		}
		pai := filepath.Dir(atual)
		if pai == atual {
			return false
		}
		atual = pai
	}
}
