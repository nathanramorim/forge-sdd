package queue

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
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
	// LimiteListaArquivos é o teto da listagem de arquivos dos PRs, só no modo profundo (feat-119-01c).
	LimiteListaArquivos = 100
)

// OpcoesReconciliar configura Reconciliar. Adaptador é obrigatório (ARQ-02: a fila recebe o VCS
// por injeção). Iniciativa vazia vale todas as ativas. PrazoTotal 0 vale PrazoReconciliacao.
type OpcoesReconciliar struct {
	Iniciativa string
	DryRun     bool
	Verbose    bool // lista uma a uma as tasks concluídas sem PR candidato (senão, uma linha)
	Adaptador  vcs.Adaptador
	PrazoTotal time.Duration
	Agora      func() time.Time
	// Profundo lista também os arquivos dos PRs e casa pelo arquivo da spec (feat-119-01c).
	Profundo bool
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
	origemFix    bool   // a spec da task cita um fix em **Origem:** (feature nascida de um fix)
	branchDaFila string // campo branch do queue.json da iniciativa
	spec         string // caminho da spec relativo à raiz, com "/"
}

// Reconciliar promove a merged as tasks cujo PR foi mesclado: a fila é cache, o PR é a verdade.
// Task com PR registrado: o PR decide. Task sem PR (legado): um único PR mesclado que casa por uma
// das evidências de candidatosLegados (branch da task, título, branch da iniciativa ou, com
// Profundo, arquivo da spec), fora da branch da spec e de PR já registrado em outra task; task com
// mais de um PR candidato, ou PR disputado, é ambígua. approved vira merged; outro status também, com o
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
	cands, con, err := candidatas(dir, opts.Iniciativa)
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

	// arquivos guarda tudo o que a listagem profunda trouxe (para consulta); paraCasar só vale
	// quando a janela não veio cheia, senão um outro PR que toca a spec pode ter ficado de fora.
	var arquivos, paraCasar map[int][]string
	if opts.Profundo {
		var cheia bool
		var aviso string
		arquivos, cheia, aviso, err = listarArquivos(dir, opts.Adaptador, fim)
		if err != nil {
			return pular(rel, err, prazo), nil
		}
		if aviso != "" {
			rel.Avisos = append(rel.Avisos, aviso)
		}
		if !cheia {
			paraCasar = arquivos
		}
	}

	daIniciativa, avisosIni, err := prsDaIniciativa(dir, opts.Adaptador, cands, mesclados, con, arquivos, fim)
	if err != nil {
		return pular(rel, err, prazo), nil
	}
	rel.Avisos = append(rel.Avisos, avisosIni...)

	estados, avisos, err := consultarRegistrados(dir, opts.Adaptador, cands, porNumero, fim)
	if err != nil {
		return pular(rel, err, prazo), nil
	}
	rel.Avisos = append(rel.Avisos, avisos...)

	legados := candidatosLegados(cands, mesclados, con, paraCasar, daIniciativa)
	semCandidato := []string{}
	for i, c := range cands {
		pr, quando, aviso := casar(c, porNumero, estados, legados[i])
		switch {
		case aviso == avisoSemCandidato:
			semCandidato = append(semCandidato, c.item.TaskID)
		case aviso != "":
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
	rel.Avisos = append(rel.Avisos, resumoSemCandidato(semCandidato, opts.Verbose)...)
	if opts.DryRun || len(rel.Promovidas) == 0 {
		return rel, nil
	}
	if err := gravarPromocoes(dir, rel.Promovidas); err != nil {
		return rel, err
	}
	return rel, nil
}

// conhecidos é o que o casamento legado precisa saber além da task: os PRs já registrados em
// alguma task de cada iniciativa (nunca casam com outra task) e os números de todo fix conhecido
// (fila, specs em fixes/ e arquivo), que reservam a branch fix/<número> para o próprio fix.
type conhecidos struct {
	prs   map[string]map[int]bool
	fixes map[string]bool
}

// candidatas lê as tasks fora de merged da iniciativa pedida ou de todas as ativas, e o que o
// casamento legado precisa conhecer (conhecidos).
func candidatas(dir, iniciativa string) ([]candidata, conhecidos, error) {
	con := conhecidos{prs: map[string]map[int]bool{}, fixes: fixesConhecidos(dir)}
	var inis []string
	if strings.TrimSpace(iniciativa) != "" {
		inis = []string{strings.TrimSpace(iniciativa)}
	} else {
		lista, err := layout.ListInitiatives(dir, false)
		if err != nil {
			return nil, con, err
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
			return nil, con, err
		}
		con.prs[ini] = map[int]bool{}
		var spec map[string]bool
		branchDaFila := strings.TrimSpace(q.Branch)
		for _, it := range q.Items {
			if it.PR > 0 {
				con.prs[ini][it.PR] = true
			}
			if tipo, num := tipoENumeroDaTask(it); tipo == "fix" {
				con.fixes[num] = true
			}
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
			conteudo := lerSpec(dir, it.SpecPath)
			if b := branchDaSpec(conteudo); b != "" {
				doItem[b] = true
			}
			out = append(out, candidata{ini: ini, item: it, branchesSpec: doItem, origemFix: origemFixRe.MatchString(conteudo),
				branchDaFila: branchDaFila, spec: specDaRaiz(ini, it.SpecPath)})
		}
	}
	return out, con, nil
}

var (
	origemFixRe    = regexp.MustCompile(`(?m)^\*\*Origem:\*\*.*\bfix-[0-9]`)
	nomeDeFixRe    = regexp.MustCompile(`^fix-([0-9]+-[0-9]+[a-z]?)(?:-|\.md$|$)`)
	pastaDoArquivo = filepath.Join("sdd", "archive")
	pastaDiscovery = filepath.Join("sdd", "discovery")
)

// fixesConhecidos junta os números de fix com spec em sdd/discovery/*/fixes/ e de qualquer
// arquivo ou pasta fix-* do arquivo (sdd/archive). Ilegível vale vazio.
func fixesConhecidos(dir string) map[string]bool {
	out := map[string]bool{}
	anotar := func(nome string) {
		if m := nomeDeFixRe.FindStringSubmatch(strings.ToLower(nome)); m != nil {
			out[m[1]] = true
		}
	}
	specs, _ := filepath.Glob(filepath.Join(dir, pastaDiscovery, "*", "fixes", "fix-*.md"))
	for _, a := range specs {
		anotar(filepath.Base(a))
	}
	_ = filepath.WalkDir(filepath.Join(dir, pastaDoArquivo), func(_ string, d os.DirEntry, err error) error {
		if err == nil {
			anotar(d.Name())
		}
		return nil
	})
	return out
}

// evidencia diz por que um PR casa com uma task sem PR registrado (feat-119-01c).
type evidencia uint8

const (
	porBranch     evidencia = 1 << iota // branch da task (branchServe): PR disputado não decide
	porTitulo                           // prefixo do título com o tipo e o número da task: explícita
	porIniciativa                       // único PR da branch da iniciativa, com código: só legadas
	porArquivos                         // toca a spec e código (modo profundo): só legadas
)

// nomesDaEvidencia dá a ordem e o nome de cada evidência no aviso de ambiguidade.
var nomesDaEvidencia = []struct {
	ev   evidencia
	nome string
}{{porBranch, "pela branch"}, {porTitulo, "pelo título"}, {porIniciativa, "pela branch da iniciativa"}, {porArquivos, "pelos arquivos da spec"}}

// descricao nomeia as evidências no aviso de ambiguidade ("pela branch e pelo título").
func (e evidencia) descricao() string {
	var partes []string
	for _, x := range nomesDaEvidencia {
		if e&x.ev != 0 {
			partes = append(partes, x.nome)
		}
	}
	return strings.Join(partes, " e ")
}

// achado é um PR candidato de uma task com as evidências que o ligam a ela. disputado: só a
// branch da task o liga e, pela branch, ele casa também com outra task da iniciativa.
// outraIniciativa: o título ou os arquivos dele citam tasks de mais de uma iniciativa.
type achado struct {
	pr              vcs.PRMesclado
	ev              evidencia
	disputado       bool
	outraIniciativa bool
}

// legado são os PRs candidatos de uma task sem PR registrado, um achado por PR.
type legado struct {
	achados []achado
}

// candidatosLegados devolve, por índice de cands, os PRs mesclados que casam com cada task sem PR
// registrado, por qualquer evidência: branch da task (branchServe) e título (tituloServe), em
// qualquer status; branch da iniciativa (daIniciativa, já conferido por prsDaIniciativa) e, com
// arquivos (modo profundo, janela não cheia), o arquivo da spec (arquivosServem), só nos status
// legados (concluidaLegada). Branches de spec e PRs já registrados em alguma task ficam de fora.
func candidatosLegados(cands []candidata, mesclados []vcs.PRMesclado, con conhecidos, arquivos map[int][]string, daIniciativa map[string]int) []legado {
	out := make([]legado, len(cands))
	for i, c := range cands {
		if c.item.PR > 0 {
			continue
		}
		tipo, num := tipoENumeroDaTask(c.item)
		legada := concluidaLegada(c.item.Status)
		unicoDaIniciativa := daIniciativa[c.ini]
		for _, p := range mesclados {
			if c.branchesSpec[p.Branch] || con.registrado(p.Numero) {
				continue
			}
			var ev evidencia
			if tipo != "" && branchServe(p.Branch, tipo, num, c.origemFix, con.fixes) {
				ev |= porBranch
			}
			if tipo != "" && numeroDaIniciativa(c.ini, num) && tituloServe(p.Titulo, tipo, num) {
				ev |= porTitulo
			}
			if legada && unicoDaIniciativa != 0 && p.Numero == unicoDaIniciativa && branchDaIniciativaServe(p.Branch, c.branchDaFila) {
				ev |= porIniciativa
			}
			if legada && arquivosServem(arquivos[p.Numero], c.spec) {
				ev |= porArquivos
			}
			if ev != 0 {
				out[i].achados = append(out[i].achados, achado{pr: p, ev: ev})
			}
		}
	}
	marcarDisputas(cands, out)
	return out
}

// marcarDisputas aplica as regras do PR compartilhado. Pela branch da task (evidência única do
// achado), um PR que casa com mais de uma task da mesma iniciativa não decide nenhuma delas. Pelo
// título ou pelos arquivos, um PR pode servir a várias tasks da mesma iniciativa, mas não a
// tasks de iniciativas diferentes: o casamento fica sempre dentro da iniciativa.
func marcarDisputas(cands []candidata, out []legado) {
	type chave struct {
		ini string
		pr  int
	}
	pelaBranch := map[chave]int{}
	iniciativas := map[int]map[string]bool{}
	for i, c := range cands {
		for _, a := range out[i].achados {
			if a.ev&porBranch != 0 {
				pelaBranch[chave{c.ini, a.pr.Numero}]++
			}
			if a.ev&(porTitulo|porArquivos) != 0 {
				if iniciativas[a.pr.Numero] == nil {
					iniciativas[a.pr.Numero] = map[string]bool{}
				}
				iniciativas[a.pr.Numero][c.ini] = true
			}
		}
	}
	for i, c := range cands {
		for j := range out[i].achados {
			a := &out[i].achados[j]
			a.disputado = a.ev == porBranch && pelaBranch[chave{c.ini, a.pr.Numero}] > 1
			a.outraIniciativa = a.ev&(porTitulo|porArquivos) != 0 && len(iniciativas[a.pr.Numero]) > 1
		}
	}
}

// registrado diz se o PR já está registrado em alguma task de qualquer iniciativa lida.
func (c conhecidos) registrado(pr int) bool {
	for _, prs := range c.prs {
		if prs[pr] {
			return true
		}
	}
	return false
}

// prUnicoDaBranch devolve o número do único PR mesclado da branch; 0 quando a branch é vazia,
// quando não há PR dela ou quando há mais de um.
func prUnicoDaBranch(mesclados []vcs.PRMesclado, branch string) int {
	if branch == "" {
		return 0
	}
	unico := 0
	for _, p := range mesclados {
		if !branchDaIniciativaServe(p.Branch, branch) {
			continue
		}
		if unico != 0 {
			return 0
		}
		unico = p.Numero
	}
	return unico
}

// concluidaLegada diz se o status é um dos legados de concluída (completed, done). A fila não
// guarda o instante em que a task ficou concluída, então não dá para provar que um PR mesclado
// veio depois disso; as evidências fracas (branch da iniciativa, arquivos da spec) ficam só para
// esses status e nunca para uma approved, cujo PR costuma estar aberto. Não usa Concluida de
// propósito: ela inclui approved.
func concluidaLegada(status string) bool {
	return status == "completed" || status == "done"
}

// prsDaIniciativa decide, por iniciativa, o PR da branch do queue.json que pode servir às tasks
// legadas sem PR: só o único PR mesclado dessa branch, fora da branch de spec e de PR registrado,
// e só se ele tocar código fora de sdd/ (arquivos da listagem profunda ou uma consulta pontual,
// dentro do prazo). Listagem de PRs cheia não prova que o PR é único: nada vale, com aviso.
// Falha de execução devolve erro (a reconciliação é pulada); erro do PR só gera aviso.
func prsDaIniciativa(dir string, ad vcs.Adaptador, cands []candidata, mesclados []vcs.PRMesclado, con conhecidos, arquivos map[int][]string, fim time.Time) (map[string]int, []string, error) {
	out := map[string]int{}
	var ordem []string
	porIni := map[string]candidata{}
	for _, c := range cands {
		if c.item.PR > 0 || !concluidaLegada(c.item.Status) || c.branchDaFila == "" {
			continue
		}
		if _, ok := porIni[c.ini]; !ok {
			porIni[c.ini] = c
			ordem = append(ordem, c.ini)
		}
	}
	if len(ordem) == 0 {
		return out, nil, nil
	}
	if len(mesclados) >= LimiteListaMesclados {
		return out, []string{fmt.Sprintf("branch da iniciativa não conferida: a listagem veio cheia (%d PRs) e não prova que o PR é único; use forge queue merged --pr <n>", LimiteListaMesclados)}, nil
	}
	lister, ok := ad.(vcs.ListadorDeArquivos)
	if !ok {
		return out, []string{fmt.Sprintf("branch da iniciativa não conferida: o VCS %s não lê os arquivos do PR", ad.Nome())}, nil
	}
	var avisos []string
	for _, ini := range ordem {
		c := porIni[ini]
		n := prUnicoDaBranch(mesclados, c.branchDaFila)
		if n == 0 || c.branchesSpec[c.branchDaFila] || con.registrado(n) {
			continue
		}
		arqs, ok := arquivos[n]
		if !ok {
			var err error
			arqs, err = comPrazo(fim, func() ([]string, error) { return lister.ArquivosDoPR(dir, n) })
			if err != nil {
				if falhaDeExecucao(err) {
					return nil, nil, err
				}
				avisos = append(avisos, fmt.Sprintf("%s: arquivos do PR #%d da branch da iniciativa não lidos: %s", ini, n, primeiraLinha(err.Error())))
				continue
			}
		}
		if !tocaCodigo(arqs) {
			avisos = append(avisos, fmt.Sprintf("%s: o PR #%d da branch da iniciativa só toca sdd/; não prova entrega", ini, n))
			continue
		}
		out[ini] = n
	}
	return out, avisos, nil
}

// listarArquivos lê os arquivos dos últimos PRs mesclados (modo profundo), por número. cheia diz
// que a listagem veio no limite: outro PR que toca a spec pode ter ficado de fora, então os
// arquivos não casam (com aviso). VCS sem a listagem ou erro do PR só geram aviso; falha de
// execução (gh ausente, prazo) devolve erro e a reconciliação inteira é pulada.
func listarArquivos(dir string, ad vcs.Adaptador, fim time.Time) (out map[int][]string, cheia bool, aviso string, err error) {
	lister, ok := ad.(vcs.ListadorDeArquivos)
	if !ok {
		return nil, false, fmt.Sprintf("modo profundo indisponível no VCS %s; casamento só por branch e título", ad.Nome()), nil
	}
	prs, err := comPrazo(fim, func() ([]vcs.PRArquivos, error) { return lister.ListarArquivosDosPRs(dir, LimiteListaArquivos) })
	if err != nil {
		if falhaDeExecucao(err) {
			return nil, false, "", err
		}
		return nil, false, "modo profundo pulado: " + primeiraLinha(err.Error()), nil
	}
	out = make(map[int][]string, len(prs))
	for _, p := range prs {
		out[p.Numero] = p.Arquivos
	}
	if len(prs) >= LimiteListaArquivos {
		return out, true, fmt.Sprintf("modo profundo sem casamento por arquivo: a listagem veio cheia (%d PRs) e não prova que só um PR toca a spec", LimiteListaArquivos), nil
	}
	return out, false, "", nil
}

// tokenDoTituloRe separa o prefixo do título em palavras e números de task ("104-21b").
var tokenDoTituloRe = regexp.MustCompile(`[a-z]+|[0-9]+(?:-[0-9]+[a-z]*)?`)

// tituloServe diz se o prefixo convencional do título (do início até o primeiro ":") começa
// pelo tipo e traz o número exato da task: "feat(104-21b): …", "fix-119-01: …", "feat/84-03: …"
// e "feat(84-01, 84-02): …" (serve às duas). Cada número vale para o último tipo que o precede
// ("feat(77-05) e fix(77-06): …" não serve a feat-77-06). Fronteira nos dois lados:
// "feat(169-01)" não serve a 69-01 e "feat(104-21)" não serve a 104-21b. Citação depois do ":",
// título sem ":" e PR que reverte ("Revert …") nunca servem.
func tituloServe(titulo, tipo, num string) bool {
	t := strings.ToLower(strings.TrimSpace(titulo))
	tipo, num = strings.ToLower(tipo), strings.ToLower(num)
	fimDoPrefixo := strings.IndexByte(t, ':')
	if tipo == "" || num == "" || fimDoPrefixo <= 0 {
		return false
	}
	tokens := tokenDoTituloRe.FindAllStringIndex(t[:fimDoPrefixo], -1)
	if len(tokens) == 0 || tokens[0][0] != 0 {
		return false
	}
	atual := ""
	for i, tk := range tokens {
		palavra := t[tk[0]:tk[1]]
		switch {
		case palavra == "feat" || palavra == "fix":
			atual = palavra
		case i == 0:
			return false // o prefixo não começa pelo tipo (revert, docs, hotfix…)
		case atual == tipo && palavra == num:
			return true
		}
	}
	return false
}

// branchDaIniciativaServe diz se a branch do PR é a branch da iniciativa (campo branch do
// queue.json); branch vazia nunca serve.
func branchDaIniciativaServe(branchPR, branchDaFila string) bool {
	b := strings.TrimSpace(branchDaFila)
	return b != "" && strings.TrimSpace(branchPR) == b
}

// arquivosServem diz se o PR toca o arquivo da spec e ao menos um arquivo fora de sdd/: PR só
// de spec não prova entrega.
func arquivosServem(arquivos []string, spec string) bool {
	if spec == "" {
		return false
	}
	for _, a := range arquivos {
		if caminhoDoPR(a) == spec {
			return tocaCodigo(arquivos)
		}
	}
	return false
}

// tocaCodigo diz se algum arquivo do PR fica fora de sdd/ (PR só de spec ou discovery não prova
// entrega).
func tocaCodigo(arquivos []string) bool {
	for _, a := range arquivos {
		if c := caminhoDoPR(a); c != "." && !strings.HasPrefix(c, "sdd/") {
			return true
		}
	}
	return false
}

// caminhoDoPR normaliza o caminho que o gh devolve (relativo à raiz, com "/").
func caminhoDoPR(a string) string {
	return path.Clean(filepath.ToSlash(strings.TrimSpace(a)))
}

// numeroDaIniciativaRe lê o número no começo do ID da iniciativa ("119-encerramento" → "119").
var numeroDaIniciativaRe = regexp.MustCompile(`^([0-9]+)-`)

// numeroDaIniciativa diz se o número da task pertence à iniciativa: com ID numerado, o número da
// task começa pelo da iniciativa (119-01c em 119-...); ID sem número não restringe.
func numeroDaIniciativa(ini, num string) bool {
	m := numeroDaIniciativaRe.FindStringSubmatch(ini)
	return m == nil || strings.HasPrefix(num, m[1]+"-")
}

// specDaRaiz devolve o caminho da spec relativo à raiz do projeto, com "/": o spec_path já vem
// assim ("sdd/discovery/<ini>/features/..."); caminho curto ("features/...") é da pasta da
// iniciativa. Vazio ou absoluto vale "".
func specDaRaiz(ini, specPath string) string {
	p := strings.TrimSpace(filepath.ToSlash(specPath))
	if p == "" || path.IsAbs(p) {
		return ""
	}
	p = path.Clean(p)
	if !strings.HasPrefix(p, "sdd/") {
		p = path.Join("sdd/discovery", ini, p)
	}
	return p
}

// avisoSemCandidato marca a task concluída sem PR candidato; vira uma linha de resumo sem Verbose.
const avisoSemCandidato = "sem-candidato"

// resumoSemCandidato lista as tasks concluídas sem PR candidato (Verbose) ou as resume numa linha.
func resumoSemCandidato(ids []string, verbose bool) []string {
	if len(ids) == 0 {
		return nil
	}
	if !verbose {
		return []string{fmt.Sprintf("%d task(s) concluída(s) sem PR candidato; use --verbose para listar", len(ids))}
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id+": sem PR registrado e nenhum PR mesclado com a branch da task; nada muda")
	}
	return out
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

// casar decide o PR mesclado da task (0 quando nada muda) e o aviso, se houver. achados são os
// candidatos legados da task (candidatosLegados), com a disputa entre tasks marcada.
func casar(c candidata, porNumero map[int]vcs.PRMesclado, estados map[int]vcs.EstadoPR, l legado) (pr int, quando, aviso string) {
	if n := c.item.PR; n > 0 {
		if p, ok := porNumero[n]; ok {
			return n, p.MergedAt, ""
		}
		if e := estados[n]; e.Estado == vcs.EstadoMesclado {
			return n, e.MergedAt, ""
		}
		return 0, "", ""
	}
	achados := l.achados
	switch {
	case len(achados) == 0:
		if Concluida(c.item.Status) {
			return 0, "", avisoSemCandidato
		}
		return 0, "", ""
	case len(achados) == 1 && achados[0].outraIniciativa:
		return 0, "", fmt.Sprintf("%s: sem PR registrado e o PR #%d cita tasks de mais de uma iniciativa; nada muda, rode forge queue merged --pr <n>", c.item.TaskID, achados[0].pr.Numero)
	case len(achados) == 1 && achados[0].disputado:
		return 0, "", fmt.Sprintf("%s: sem PR registrado e o PR #%d casa com mais de uma task da iniciativa; nada muda, rode forge queue merged --pr <n>", c.item.TaskID, achados[0].pr.Numero)
	case len(achados) == 1:
		return achados[0].pr.Numero, achados[0].pr.MergedAt, ""
	}
	soBranch := true
	for _, a := range achados {
		soBranch = soBranch && a.ev == porBranch
	}
	nums := make([]string, 0, len(achados))
	for _, a := range achados {
		if soBranch {
			nums = append(nums, fmt.Sprintf("#%d", a.pr.Numero))
		} else {
			nums = append(nums, fmt.Sprintf("#%d %s", a.pr.Numero, a.ev.descricao()))
		}
	}
	if soBranch {
		return 0, "", fmt.Sprintf("%s: sem PR registrado e mais de um PR mesclado casa com a branch (%s); nada muda, rode forge queue merged --pr <n>", c.item.TaskID, strings.Join(nums, ", "))
	}
	return 0, "", fmt.Sprintf("%s: sem PR registrado e mais de um PR mesclado casa com a task (%s); nada muda, rode forge queue merged --pr <n>", c.item.TaskID, strings.Join(nums, ", "))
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

var (
	numeroDaTaskRe = regexp.MustCompile(`^(?:(feat|fix)-)?([0-9]+-[0-9]+[a-z]?)(?:-|$)`)
	tipoDaSpecRe   = regexp.MustCompile(`^(feat|fix)-`)
)

// tipoENumeroDaTask devolve o tipo (feat ou fix) e o número da task ("fix-104-19c-nome" →
// "fix", "104-19c"). Sem prefixo no ID, o tipo vem do nome do arquivo da spec; sem tipo nenhum,
// devolve "" e a task não casa por branch.
func tipoENumeroDaTask(it QueueItem) (tipo, num string) {
	m := numeroDaTaskRe.FindStringSubmatch(strings.ToLower(strings.TrimSpace(it.TaskID)))
	if m == nil {
		return "", ""
	}
	tipo = m[1]
	if tipo == "" {
		if t := tipoDaSpecRe.FindStringSubmatch(strings.ToLower(filepath.Base(filepath.ToSlash(it.SpecPath)))); t != nil {
			tipo = t[1]
		}
	}
	if tipo == "" {
		return "", ""
	}
	return tipo, m[2]
}

// branchServe diz se a branch serve à task: precisa ter o número e o tipo dela (fix/ com fix-,
// feat/ com feat-). A única exceção é a convenção das features nascidas de um fix (feat-104-19a
// em fix/104-19a-...): fix/<número> vale para feat-<número> quando a spec da feature cita um fix
// em **Origem:** e nenhum fix com esse número existe em lugar nenhum (fixes, a reserva).
func branchServe(branch, tipo, num string, origemFix bool, fixes map[string]bool) bool {
	if branchDaTask(branch, tipo, num) {
		return true
	}
	return tipo == "feat" && origemFix && !fixes[num] && branchDaTask(branch, "fix", num)
}

// branchDaTask diz se a branch é da task: começa em "<tipo>/<número>-" ou é "<tipo>/<número>",
// com um prefixo de dono opcional ("nome/fix/...").
func branchDaTask(branch, tipo, num string) bool {
	b, alvo := strings.ToLower(branch), tipo+"/"+num
	return b == alvo || strings.HasPrefix(b, alvo+"-") ||
		strings.HasSuffix(b, "/"+alvo) || strings.Contains(b, "/"+alvo+"-")
}

var branchDaSpecRe = regexp.MustCompile("(?m)^\\*\\*Branch(?: da spec)?:\\*\\*\\s*`?([^`\\s]+)`?")

// branchDaSpec lê o cabeçalho **Branch da spec:** ou **Branch:** de uma spec, com ou sem crases;
// "" quando não há.
func branchDaSpec(conteudo string) string {
	m := branchDaSpecRe.FindStringSubmatch(conteudo)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(m[1])
}

// branchesDeSpec junta as branches declaradas nas specs dos fixes da iniciativa (**Branch da
// spec:** ou **Branch:**): elas nunca casam com task.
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
