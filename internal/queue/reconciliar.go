package queue

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/ferramentas"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Limites da reconciliação (feat-104-20b): uma listagem de até 300 PRs mesclados, no máximo 20
// consultas avulsas e 30 s no total. O prazo de 10 s por chamada é do executor injetado.
const (
	LimiteListaMesclados = 300
	LimiteConsultasPR    = 20
	PrazoReconciliacao   = 30 * time.Second
)

// OpcoesReconciliar configura Reconciliar. Adaptador é obrigatório (ARQ-02: a fila recebe o VCS
// por injeção). Iniciativa vazia vale todas as ativas. PrazoTotal 0 vale PrazoReconciliacao.
type OpcoesReconciliar struct {
	Iniciativa string
	DryRun     bool
	Adaptador  vcs.Adaptador
	PrazoTotal time.Duration
	Agora      func() time.Time
}

// Promocao é uma task que vai (ou iria, no dry-run) para merged.
type Promocao struct {
	Iniciativa string `json:"iniciativa"`
	TaskID     string `json:"task_id"`
	De         string `json:"de"`
	PR         int    `json:"pr"`
	MergedAt   string `json:"merged_at"`
}

// Relatorio é o resultado de Reconciliar. Pulada diz que a fila não foi tocada (sem gh, sem rede,
// prazo, VCS nenhum); o motivo está em Avisos.
type Relatorio struct {
	Promovidas []Promocao `json:"promovidas"`
	Avisos     []string   `json:"avisos"`
	Pulada     bool       `json:"pulada"`
	DryRun     bool       `json:"dry_run"`
}

// errPrazoTotal marca a reconciliação cortada pelo prazo total.
var errPrazoTotal = errors.New("prazo total da reconciliação estourado")

// candidata é uma task fora de merged numa iniciativa, com as branches de spec a excluir.
type candidata struct {
	ini          string
	item         QueueItem
	branchesSpec map[string]bool
}

// Reconciliar promove a merged as tasks cujo PR foi mesclado: a fila é cache, o PR é a verdade.
// Task com PR registrado: o PR decide. Task sem PR (legado): um único PR mesclado cuja branch tem
// o sufixo do task ID, fora da branch da spec. approved vira merged; outro status também, com o
// aviso de estado defasado (a barreira da feat-106-21 garante que o merge prova o parecer). Sem
// gh, sem rede, com o prazo estourado ou com VCS nenhum, a fila não é tocada e o motivo vai em
// Avisos, sem erro. Erro só para falha local (ler ou gravar a fila).
func Reconciliar(dir string, opts OpcoesReconciliar) (Relatorio, error) {
	rel := Relatorio{Promovidas: []Promocao{}, Avisos: []string{}, DryRun: opts.DryRun}
	if opts.Adaptador == nil {
		return rel, errors.New("reconciliação sem adaptador de VCS")
	}
	agora := opts.Agora
	if agora == nil {
		agora = time.Now
	}
	prazo := opts.PrazoTotal
	if prazo <= 0 {
		prazo = PrazoReconciliacao
	}
	cands, err := candidatas(dir, opts.Iniciativa)
	if err != nil {
		return rel, err
	}
	if len(cands) == 0 {
		return rel, nil
	}
	fim := time.Now().Add(prazo)

	mesclados, err := comPrazo(fim, func() ([]vcs.PRMesclado, error) {
		return opts.Adaptador.ListarPRsMesclados(dir, LimiteListaMesclados)
	})
	if err != nil {
		return pular(rel, err, prazo), nil
	}
	porNumero := map[int]vcs.PRMesclado{}
	for _, p := range mesclados {
		porNumero[p.Numero] = p
	}

	estados, avisos, err := consultarRegistrados(dir, opts.Adaptador, cands, porNumero, fim)
	if err != nil {
		return pular(rel, err, prazo), nil
	}
	rel.Avisos = append(rel.Avisos, avisos...)

	for _, c := range cands {
		pr, quando, aviso := casar(c, porNumero, estados, mesclados)
		if aviso != "" {
			rel.Avisos = append(rel.Avisos, aviso)
		}
		if pr == 0 {
			continue
		}
		if quando == "" {
			quando = agora().UTC().Format(time.RFC3339)
		}
		if !Concluida(c.item.Status) {
			rel.Avisos = append(rel.Avisos, fmt.Sprintf("%s: estado local defasado (%s → merged, PR #%d)", c.item.TaskID, c.item.Status, pr))
		}
		rel.Promovidas = append(rel.Promovidas, Promocao{Iniciativa: c.ini, TaskID: c.item.TaskID, De: c.item.Status, PR: pr, MergedAt: quando})
	}
	if opts.DryRun || len(rel.Promovidas) == 0 {
		return rel, nil
	}
	if err := gravarPromocoes(dir, rel.Promovidas); err != nil {
		return rel, err
	}
	return rel, nil
}

// candidatas lê as tasks fora de merged da iniciativa pedida ou de todas as ativas.
func candidatas(dir, iniciativa string) ([]candidata, error) {
	var inis []string
	if strings.TrimSpace(iniciativa) != "" {
		inis = []string{strings.TrimSpace(iniciativa)}
	} else {
		lista, err := layout.ListInitiatives(dir, false)
		if err != nil {
			return nil, err
		}
		for _, ini := range lista {
			inis = append(inis, ini.ID)
		}
		sort.Strings(inis)
	}
	var out []candidata
	for _, ini := range inis {
		q, err := LoadForInitiative(dir, ini)
		if err != nil {
			return nil, err
		}
		var spec map[string]bool
		for _, it := range q.Items {
			if Mesclada(it.Status) {
				continue
			}
			if spec == nil {
				spec = branchesDeSpec(dir, ini)
			}
			doItem := map[string]bool{}
			for b := range spec {
				doItem[b] = true
			}
			if b := branchDaSpec(lerSpec(dir, it.SpecPath)); b != "" {
				doItem[b] = true
			}
			out = append(out, candidata{ini: ini, item: it, branchesSpec: doItem})
		}
	}
	return out, nil
}

// consultarRegistrados consulta, uma a uma, os PRs registrados que não vieram na lista de
// mesclados, até LimiteConsultasPR. Prazo total ou falha de execução (gh ausente, sem rede)
// devolvem erro e a reconciliação inteira é pulada; um PR que o gh não acha só gera aviso.
func consultarRegistrados(dir string, ad vcs.Adaptador, cands []candidata, porNumero map[int]vcs.PRMesclado, fim time.Time) (map[int]vcs.EstadoPR, []string, error) {
	estados := map[int]vcs.EstadoPR{}
	var avisos []string
	consultas := 0
	for _, c := range cands {
		n := c.item.PR
		if n <= 0 {
			continue
		}
		if _, ok := porNumero[n]; ok {
			continue
		}
		if _, ok := estados[n]; ok {
			continue
		}
		if consultas >= LimiteConsultasPR {
			avisos = append(avisos, fmt.Sprintf("%s: PR #%d não consultado (limite de %d consultas); rode de novo", c.item.TaskID, n, LimiteConsultasPR))
			estados[n] = vcs.EstadoPR{}
			continue
		}
		consultas++
		e, err := comPrazo(fim, func() (vcs.EstadoPR, error) { return ad.EstadoDoPR(dir, n) })
		if err != nil {
			if falhaDeExecucao(err) {
				return nil, nil, err
			}
			avisos = append(avisos, fmt.Sprintf("%s: PR #%d não consultado: %s", c.item.TaskID, n, primeiraLinha(err.Error())))
			e = vcs.EstadoPR{}
		}
		estados[n] = e
	}
	return estados, avisos, nil
}

// casar decide o PR mesclado da task (0 quando nada muda) e o aviso, se houver.
func casar(c candidata, porNumero map[int]vcs.PRMesclado, estados map[int]vcs.EstadoPR, mesclados []vcs.PRMesclado) (pr int, quando, aviso string) {
	if n := c.item.PR; n > 0 {
		if p, ok := porNumero[n]; ok {
			return n, p.MergedAt, ""
		}
		if e := estados[n]; e.Estado == vcs.EstadoMesclado {
			return n, e.MergedAt, ""
		}
		return 0, "", ""
	}
	suf := sufixoDaTask(c.item.TaskID)
	if suf == "" {
		return 0, "", ""
	}
	var achados []vcs.PRMesclado
	for _, p := range mesclados {
		if c.branchesSpec[p.Branch] || !branchDaTask(p.Branch, suf) {
			continue
		}
		achados = append(achados, p)
	}
	switch len(achados) {
	case 0:
		if Concluida(c.item.Status) {
			return 0, "", fmt.Sprintf("%s: sem PR registrado e nenhum PR mesclado com a branch da task; nada muda", c.item.TaskID)
		}
		return 0, "", ""
	case 1:
		return achados[0].Numero, achados[0].MergedAt, ""
	}
	nums := make([]string, 0, len(achados))
	for _, p := range achados {
		nums = append(nums, fmt.Sprintf("#%d", p.Numero))
	}
	return 0, "", fmt.Sprintf("%s: sem PR registrado e mais de um PR mesclado casa com a branch (%s); nada muda, rode forge queue merged --pr <n>", c.item.TaskID, strings.Join(nums, ", "))
}

// gravarPromocoes grava, sob uma só trava, as promoções agrupadas por iniciativa e PR.
func gravarPromocoes(dir string, ps []Promocao) error {
	liberar, err := travarFila(dir)
	if err != nil {
		return err
	}
	defer liberar()
	type chave struct {
		ini      string
		pr       int
		mergedAt string
	}
	var ordem []chave
	grupos := map[chave][]string{}
	for _, p := range ps {
		k := chave{p.Iniciativa, p.PR, p.MergedAt}
		if _, ok := grupos[k]; !ok {
			ordem = append(ordem, k)
		}
		grupos[k] = append(grupos[k], p.TaskID)
	}
	for _, k := range ordem {
		if _, err := gravarMesclada(dir, k.ini, grupos[k], k.pr, k.mergedAt); err != nil {
			return err
		}
	}
	return nil
}

// comPrazo roda f e desiste quando fim passa; a chamada em curso termina pelo prazo do executor.
func comPrazo[T any](fim time.Time, f func() (T, error)) (T, error) {
	var zero T
	resto := time.Until(fim)
	if resto <= 0 {
		return zero, errPrazoTotal
	}
	type resultado struct {
		v   T
		err error
	}
	ch := make(chan resultado, 1)
	go func() {
		v, err := f()
		ch <- resultado{v, err}
	}()
	t := time.NewTimer(resto)
	defer t.Stop()
	select {
	case r := <-ch:
		return r.v, r.err
	case <-t.C:
		return zero, errPrazoTotal
	}
}

// pular marca o relatório como pulado com o motivo: nada da fila foi tocado.
func pular(rel Relatorio, err error, prazo time.Duration) Relatorio {
	rel.Pulada = true
	rel.Promovidas = []Promocao{}
	rel.Avisos = append(rel.Avisos, "reconciliação pulada: "+motivoDoPulo(err, prazo))
	return rel
}

// motivoDoPulo traduz a falha do gh num motivo curto (COD-03).
func motivoDoPulo(err error, prazo time.Duration) string {
	switch {
	case errors.Is(err, vcs.ErrSemPR):
		return "VCS nenhum, não há PR para consultar"
	case errors.Is(err, exec.ErrNotFound):
		return "gh ausente"
	case errors.Is(err, errPrazoTotal):
		return fmt.Sprintf("prazo total de %s estourado", prazo)
	case errors.Is(err, ferramentas.ErrPrazo):
		return "prazo de 10 s do gh estourado (sem rede?)"
	}
	return "gh falhou: " + primeiraLinha(err.Error())
}

// falhaDeExecucao diz se o erro é do ambiente (gh ausente, prazo, VCS nenhum) e não do PR.
func falhaDeExecucao(err error) bool {
	return errors.Is(err, vcs.ErrSemPR) || errors.Is(err, exec.ErrNotFound) ||
		errors.Is(err, errPrazoTotal) || errors.Is(err, ferramentas.ErrPrazo)
}

func primeiraLinha(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if r := []rune(s); len(r) > 160 {
		s = string(r[:159]) + "…"
	}
	return s
}

var sufixoDaTaskRe = regexp.MustCompile(`^(?:feat-|fix-)?([0-9]+-[0-9]+[a-z]?)(?:-|$)`)

// sufixoDaTask devolve o núcleo do task ID ("feat-104-19c" e "fix-104-19c-nome" → "104-19c").
func sufixoDaTask(taskID string) string {
	m := sufixoDaTaskRe.FindStringSubmatch(strings.ToLower(strings.TrimSpace(taskID)))
	if m == nil {
		return ""
	}
	return m[1]
}

// branchDaTask diz se a branch é da task: contém "/<sufixo>-" ou termina em "/<sufixo>".
func branchDaTask(branch, suf string) bool {
	b := strings.ToLower(branch)
	return strings.Contains(b, "/"+suf+"-") || strings.HasSuffix(b, "/"+suf)
}

var branchDaSpecRe = regexp.MustCompile("(?m)^\\*\\*Branch da spec:\\*\\*\\s*`([^`]+)`")

// branchDaSpec lê o cabeçalho **Branch da spec:** de uma spec; "" quando não há.
func branchDaSpec(conteudo string) string {
	m := branchDaSpecRe.FindStringSubmatch(conteudo)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(m[1])
}

// branchesDeSpec junta as branches de spec dos fixes da iniciativa: elas nunca casam com task.
func branchesDeSpec(dir, ini string) map[string]bool {
	out := map[string]bool{}
	base, err := layout.Initiative(dir, ini)
	if err != nil {
		return out
	}
	arquivos, _ := filepath.Glob(filepath.Join(base, "fixes", "*.md"))
	for _, a := range arquivos {
		data, err := os.ReadFile(a)
		if err != nil {
			continue
		}
		if b := branchDaSpec(string(data)); b != "" {
			out[b] = true
		}
	}
	return out
}

// lerSpec lê a spec da task (caminho relativo a dir); ilegível vale vazio.
func lerSpec(dir, specPath string) string {
	if strings.TrimSpace(specPath) == "" {
		return ""
	}
	p := specPath
	if !filepath.IsAbs(p) {
		p = filepath.Join(dir, p)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return string(data)
}
