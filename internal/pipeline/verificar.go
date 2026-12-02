package pipeline

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Pontos em que o orquestrador confere antes de devolver o menu ao dono.
const (
	PontoSpec    = "spec"
	PontoEntrega = "entrega"
)

// ErrUsoVerificar marca entrada inválida (saída 2): ponto, feature ou veredito malformado.
var ErrUsoVerificar = errors.New("uso inválido de verificar")

// ParamsVerificar são os parâmetros do conferidor. Run e Gate são injetáveis nos testes (TST-04);
// vazios, valem o executor real de git/gh e o portão real.
type ParamsVerificar struct {
	Ponto    string
	Feature  string
	Veredito string
	Run      vcs.Runner
	Gate     func(dir string, o gate.Options) ([]gate.CheckResult, error)
}

// Checagem é uma checagem com a evidência que a sustenta.
type Checagem struct {
	Nome      string `json:"nome"`
	Ok        bool   `json:"ok"`
	Evidencia string `json:"evidencia"`
}

// Relatorio é o resultado do conferidor: Ok só se todas as checagens passaram.
type Relatorio struct {
	Ponto     string     `json:"ponto"`
	Feature   string     `json:"feature,omitempty"`
	Ok        bool       `json:"ok"`
	Checagens []Checagem `json:"checagens"`
}

var (
	featureVerificarRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,80}$`)
	shaVerificarRe     = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
	ruleIDVerificarRe  = regexp.MustCompile(`\b[A-Z]{3}-\d{2}\b`)
	adrVerificarRe     = regexp.MustCompile(`\bADR-(\d{4})\b`)
	imagemVerificarRe  = regexp.MustCompile(`!\[[^\]]*\]\(([^)\s]+)\)`)
	ramoFeatureRe      = regexp.MustCompile(`^(?:feat|fix)/(\d+)-(\d+[a-z]?)-`)
	statusADRRe        = regexp.MustCompile(`(?i)\*\*Status:?\*?\*?:?\s*(.+)`)
	proximaSecaoRe     = regexp.MustCompile(`(?m)^## `)
	secoesObrigatorias = []string{"## Rules e IDs da Constituição Aplicáveis", "## Critérios de Aceitação Executáveis"}
)

const (
	maxStatusBytes   = 1024
	maxVereditoBytes = 1 << 20
)

// limpoVerificar tira controles e o bidi da evidência: texto lido de spec, PR ou veredito é dado
// não confiável e vai para a tela do dono (SEG-01).
func limpoVerificar(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || r == 0x200e || r == 0x200f || r == 0x061c || r == 0x2028 || r == 0x2029 || (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			continue
		}
		b.WriteRune(r)
	}
	out := []rune(b.String())
	if len(out) > 300 {
		out = out[:300]
	}
	return string(out)
}

type conferidor struct {
	dir string
	p   ParamsVerificar
	rel Relatorio
}

func (c *conferidor) add(nome string, ok bool, evid string) {
	c.rel.Checagens = append(c.rel.Checagens, Checagem{Nome: nome, Ok: ok, Evidencia: limpoVerificar(evid)})
	if !ok {
		c.rel.Ok = false
	}
}

func (c *conferidor) git(args ...string) (string, error) {
	out, err := c.p.Run(c.dir, "git", args...)
	return strings.TrimSpace(out), err
}

// Verificar roda as checagens determinísticas do ponto, sem LLM. Nenhuma checagem lê o relatório
// do subagente. Entrada inválida devolve erro que embrulha ErrUsoVerificar; pendência volta em
// Relatorio.Ok == false. Com VCS `nenhum` nunca chama gh nem az (SEG-03).
func Verificar(dir string, p ParamsVerificar) (Relatorio, error) {
	if p.Ponto != PontoSpec && p.Ponto != PontoEntrega {
		return Relatorio{}, fmt.Errorf("%w: --ponto %q inválido; use spec ou entrega", ErrUsoVerificar, limpoVerificar(p.Ponto))
	}
	if p.Feature != "" && !featureVerificarRe.MatchString(p.Feature) {
		return Relatorio{}, fmt.Errorf("%w: --feature inválida", ErrUsoVerificar)
	}
	if p.Ponto == PontoEntrega && p.Feature == "" {
		return Relatorio{}, fmt.Errorf("%w: o ponto entrega exige --feature", ErrUsoVerificar)
	}
	if p.Run == nil {
		p.Run = vcs.RunGitOrGh
	}
	if p.Gate == nil {
		p.Gate = gate.RunChecks
	}
	if dir == "" {
		dir = "."
	}
	c := &conferidor{dir: dir, p: p, rel: Relatorio{Ponto: p.Ponto, Feature: p.Feature, Ok: true}}

	var veredito *vereditoLido
	if p.Veredito != "" {
		v, err := lerVeredito(p.Veredito)
		if err != nil {
			return Relatorio{}, err
		}
		veredito = &v
	}

	feature := p.Feature
	if feature == "" {
		feature = c.featureDoRamo()
		if feature == "" {
			return Relatorio{}, fmt.Errorf("%w: informe --feature (a branch não indica a feature)", ErrUsoVerificar)
		}
		c.rel.Feature = feature
	}
	spec, err := localizarSpecVerificar(dir, feature)
	if err != nil {
		return Relatorio{}, err
	}
	c.checarSpec(spec)
	if p.Ponto == PontoEntrega {
		c.checarEntrega(feature, spec)
	}
	if veredito != nil {
		c.checarVeredito(*veredito, feature)
	}
	return c.rel, nil
}

func (c *conferidor) featureDoRamo() string {
	ramo, err := c.git("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return ""
	}
	if m := ramoFeatureRe.FindStringSubmatch(ramo); m != nil {
		return "feat-" + m[1] + "-" + m[2]
	}
	return ""
}

// localizarSpecVerificar localiza sdd/discovery/*/features/<feature>-*.md; a feature já passou pela regex.
func localizarSpecVerificar(dir, feature string) (string, error) {
	var achados []string
	for _, padrao := range []string{feature + "-*.md", feature + ".md"} {
		m, _ := filepath.Glob(filepath.Join(dir, "sdd", "discovery", "*", "features", padrao))
		achados = append(achados, m...)
	}
	sort.Strings(achados)
	if len(achados) == 0 {
		return "", fmt.Errorf("%w: nenhuma spec para a feature %q", ErrUsoVerificar, feature)
	}
	return achados[0], nil
}

func secaoVerificar(texto, titulo string) string {
	i := strings.Index(texto, titulo)
	if i < 0 {
		return ""
	}
	resto := texto[i+len(titulo):]
	if j := proximaSecaoRe.FindStringIndex(resto); j != nil {
		return resto[:j[0]]
	}
	return resto
}

func (c *conferidor) checarSpec(spec string) {
	rel, _ := filepath.Rel(c.dir, spec)
	rel = filepath.ToSlash(rel)
	conteudo, err := os.ReadFile(spec)
	if err != nil {
		c.add("spec legível", false, rel+": "+err.Error())
		return
	}
	texto := string(conteudo)

	var faltam []string
	for _, s := range secoesObrigatorias {
		if !strings.Contains(texto, s) {
			faltam = append(faltam, s)
		}
	}
	if len(faltam) > 0 {
		c.add("seções obrigatórias", false, rel+": ausentes: "+strings.Join(faltam, "; "))
	} else {
		c.add("seções obrigatórias", true, rel)
	}

	constit, err := os.ReadFile(filepath.Join(c.dir, "sdd", "memory", "constitution.md"))
	if err != nil {
		c.add("IDs de rule existentes", false, "constituição ilegível: "+err.Error())
	} else {
		existentes := map[string]bool{}
		for _, id := range ruleIDVerificarRe.FindAllString(string(constit), -1) {
			existentes[id] = true
		}
		var inexistentes []string
		for _, id := range uniq(ruleIDVerificarRe.FindAllString(secaoVerificar(texto, secoesObrigatorias[0]), -1)) {
			if !existentes[id] {
				inexistentes = append(inexistentes, id)
			}
		}
		if len(inexistentes) > 0 {
			c.add("IDs de rule existentes", false, "inexistentes na Constituição: "+strings.Join(inexistentes, ", "))
		} else {
			c.add("IDs de rule existentes", true, "todos existem na Constituição")
		}
	}

	var naoVigentes, ausentes []string
	for _, m := range adrVerificarRe.FindAllStringSubmatch(texto, -1) {
		num := m[1]
		st, achou := statusDaADR(c.dir, num)
		switch {
		case !achou:
			ausentes = append(ausentes, "ADR-"+num)
		case !adrVigente(st):
			naoVigentes = append(naoVigentes, "ADR-"+num+" ("+limpoVerificar(st)+")")
		}
	}
	naoVigentes, ausentes = uniq(naoVigentes), uniq(ausentes)
	switch {
	case len(naoVigentes) > 0:
		c.add("ADRs citadas vigentes", false, "não vigentes: "+strings.Join(naoVigentes, ", "))
	case len(ausentes) > 0:
		c.add("ADRs citadas vigentes", true, "sem arquivo nesta branch (podem nascer em outra feature da iniciativa): "+strings.Join(ausentes, ", "))
	default:
		c.add("ADRs citadas vigentes", true, "vigentes ou nenhuma citada")
	}

	iniciativaDir := filepath.Dir(filepath.Dir(spec))
	st := filepath.Join(iniciativaDir, "status.md")
	if info, err := os.Stat(st); err != nil {
		c.add("status.md até 1 KB", true, "n/a, sem status.md na iniciativa")
	} else if info.Size() > maxStatusBytes {
		c.add("status.md até 1 KB", false, fmt.Sprintf("%d bytes (limite %d)", info.Size(), maxStatusBytes))
	} else {
		c.add("status.md até 1 KB", true, fmt.Sprintf("%d bytes", info.Size()))
	}

	c.checarImagens(spec, texto, iniciativaDir)
}

func uniq(in []string) []string {
	visto := map[string]bool{}
	var out []string
	for _, s := range in {
		if !visto[s] {
			visto[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func statusDaADR(dir, num string) (string, bool) {
	achados, _ := filepath.Glob(filepath.Join(dir, "sdd", "spec", "adr", "adr-"+num+"-*.md"))
	if len(achados) == 0 {
		return "", false
	}
	sort.Strings(achados)
	b, err := os.ReadFile(achados[0])
	if err != nil {
		return "", false
	}
	m := statusADRRe.FindSubmatch(b)
	if m == nil {
		return "", true
	}
	return strings.ToLower(strings.TrimSpace(string(m[1]))), true
}

func adrVigente(status string) bool {
	s := strings.TrimLeft(status, "` ")
	return strings.HasPrefix(s, "aceito") || strings.HasPrefix(s, "aprovado")
}

// checarImagens confere que cada imagem referenciada na spec e nos documentos da iniciativa
// existe dentro do projeto; URL e caminho que escapa do projeto não são lidos.
func (c *conferidor) checarImagens(spec, texto, iniciativaDir string) {
	docs := map[string]string{spec: texto}
	for _, nome := range []string{"discovery.md", "criteria.md", "plan.md"} {
		if b, err := os.ReadFile(filepath.Join(iniciativaDir, nome)); err == nil {
			docs[filepath.Join(iniciativaDir, nome)] = string(b)
		}
	}
	raiz, err := filepath.Abs(c.dir)
	if err != nil {
		c.add("imagens dos diagramas", false, err.Error())
		return
	}
	var faltam []string
	total := 0
	for arq, conteudo := range docs {
		for _, m := range imagemVerificarRe.FindAllStringSubmatch(conteudo, -1) {
			alvo := m[1]
			if strings.Contains(alvo, "://") || strings.HasPrefix(alvo, "data:") {
				continue
			}
			total++
			caminho := filepath.Join(filepath.Dir(arq), filepath.FromSlash(alvo))
			abs, err := filepath.Abs(caminho)
			if err != nil {
				faltam = append(faltam, limpoVerificar(alvo))
				continue
			}
			if r, err := filepath.Rel(raiz, abs); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
				faltam = append(faltam, limpoVerificar(alvo)+" (fora do projeto)")
				continue
			}
			info, err := os.Lstat(abs)
			if err != nil || !info.Mode().IsRegular() {
				motivo := ""
				if err == nil && info.Mode()&os.ModeSymlink != 0 {
					motivo = " (fora do projeto ou link)"
				}
				faltam = append(faltam, limpoVerificar(alvo)+motivo)
				continue
			}
			// Diretório intermediário que é link e escapa da raiz também reprova.
			real, err1 := filepath.EvalSymlinks(abs)
			raizReal, err2 := filepath.EvalSymlinks(raiz)
			if err1 != nil || err2 != nil {
				faltam = append(faltam, limpoVerificar(alvo))
				continue
			}
			if r, err := filepath.Rel(raizReal, real); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
				faltam = append(faltam, limpoVerificar(alvo)+" (fora do projeto ou link)")
			}
		}
	}
	faltam = uniq(faltam)
	if len(faltam) > 0 {
		c.add("imagens dos diagramas", false, "ausentes: "+strings.Join(faltam, ", "))
		return
	}
	c.add("imagens dos diagramas", true, fmt.Sprintf("%d imagem(ns) conferida(s)", total))
}

// principal devolve o nome da branch principal e a ref de comparação (origin/<nome> se existir).
func (c *conferidor) principal() (nome, ref string) {
	if s, err := c.git("symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil && strings.HasPrefix(s, "origin/") {
		nome = strings.TrimPrefix(s, "origin/")
	}
	if nome == "" {
		for _, cand := range []string{"main", "master"} {
			if _, err := c.git("rev-parse", "--verify", "--quiet", cand); err == nil {
				nome = cand
				break
			}
		}
	}
	if nome == "" {
		nome = "main"
	}
	if _, err := c.git("rev-parse", "--verify", "--quiet", "origin/"+nome); err == nil {
		return nome, "origin/" + nome
	}
	return nome, nome
}

func (c *conferidor) checarEntrega(feature, spec string) {
	ramo, err := c.git("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || ramo == "" {
		c.add("branch da feature", false, "branch ilegível: git rev-parse falhou")
		ramo = ""
	}
	nome, ref := c.principal()
	if ramo != "" {
		if ramo == nome || ramo == "main" || ramo == "master" || ramo == "HEAD" {
			c.add("branch da feature", false, fmt.Sprintf("a branch %q é a principal ou está solta; entrega nunca sai dela (FLX-02)", ramo))
		} else {
			c.add("branch da feature", true, ramo)
		}
	}

	head, err := c.git("rev-parse", "HEAD")
	if err != nil || !shaVerificarRe.MatchString(strings.ToLower(head)) {
		c.add("commit da entrega", false, "HEAD ilegível")
	} else if n, err := c.git("rev-list", "--count", ref+"..HEAD"); err != nil || n == "" || n == "0" {
		c.add("commit da entrega", false, "nenhum commit à frente de "+ref)
	} else {
		c.add("commit da entrega", true, n+" commit(s) à frente de "+ref+", HEAD "+curtoSHAVerificar(head))
	}

	c.checarFila(feature)
	c.checarGate(ramo, ref, spec)
	c.checarPR(ramo)
}

func (c *conferidor) checarGate(ramo, ref, spec string) {
	relSpec, _ := filepath.Rel(c.dir, spec)
	res, err := c.p.Gate(c.dir, gate.Options{
		Branch:       ramo,
		SpecPath:     filepath.ToSlash(relSpec),
		Now:          time.Now().UTC(),
		Criteria:     true,
		CriteriaExec: true,
		Base:         ref,
	})
	if err != nil {
		c.add("forge gate (Camada A) e critérios", false, err.Error())
		return
	}
	var falhas []string
	for _, r := range res {
		if !r.Passed {
			falhas = append(falhas, r.ID+" ("+r.Rule+")")
		}
	}
	if len(falhas) > 0 {
		c.add("forge gate (Camada A) e critérios", false, "reprovados: "+strings.Join(falhas, ", "))
		return
	}
	c.add("forge gate (Camada A) e critérios", true, fmt.Sprintf("%d checagens aprovadas, critérios executados", len(res)))
}

func (c *conferidor) checarFila(feature string) {
	filas, _ := filepath.Glob(filepath.Join(c.dir, "sdd", "discovery", "*", "queue.json"))
	var abertas []string
	for _, f := range filas {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var q struct {
			Items []struct {
				TaskID string `json:"task_id"`
				Status string `json:"status"`
			} `json:"items"`
		}
		if json.Unmarshal(b, &q) != nil {
			continue
		}
		for _, it := range q.Items {
			if (it.TaskID == feature || strings.HasPrefix(it.TaskID, feature+"-")) && (it.Status == "queued" || it.Status == "building") {
				abertas = append(abertas, it.TaskID+"="+it.Status)
			}
		}
	}
	if len(abertas) > 0 {
		c.add("fila da feature", false, "task ainda aberta: "+strings.Join(uniq(abertas), ", "))
		return
	}
	c.add("fila da feature", true, "nenhuma task em queued ou building")
}

// checarPR lê o estado do PR pelo adaptador. Com VCS `nenhum` (ou adaptador indisponível) nem
// constrói o adaptador de gh: "n/a, sem VCS". A leitura do PR é informativa e não reprova.
func (c *conferidor) checarPR(ramo string) {
	nome, err := vcs.LeVCS(c.dir)
	if err != nil || nome == "nenhum" {
		c.add("PR da feature", true, "n/a, sem VCS")
		return
	}
	if nome != "github" {
		c.add("PR da feature", true, "n/a, adaptador de VCS indisponível")
		return
	}
	ad, err := vcs.Novo(nome, c.p.Run)
	if err != nil {
		c.add("PR da feature", true, "PR aberto não lido: "+err.Error())
		return
	}
	pr, err := ad.ProcurarPRAberto(c.dir, ramo)
	switch {
	case err != nil:
		c.add("PR da feature", true, "PR aberto não lido: "+err.Error())
	case pr == nil:
		c.add("PR da feature", true, "sem PR aberto para "+ramo+" (o adaptador só enxerga PR aberto)")
	default:
		c.add("PR da feature", true, fmt.Sprintf("PR #%d aberto contra %s", pr.Numero, pr.Base))
	}
}

type vereditoLido struct {
	HeadSHA  string `json:"head_sha"`
	Ponto    string `json:"ponto"`
	Veredito string `json:"veredito"`
	Feature  string `json:"feature"`
}

// lerVeredito lê o JSON do parecer como dado: só decodifica campos de texto, nada é executado.
func lerVeredito(caminho string) (vereditoLido, error) {
	for _, parte := range strings.Split(filepath.ToSlash(caminho), "/") {
		if parte == ".." {
			return vereditoLido{}, fmt.Errorf("%w: --veredito com '..' recusado", ErrUsoVerificar)
		}
	}
	info, err := os.Lstat(caminho)
	if err != nil || !info.Mode().IsRegular() {
		return vereditoLido{}, fmt.Errorf("%w: --veredito não é um arquivo legível", ErrUsoVerificar)
	}
	f, err := os.Open(caminho)
	if err != nil {
		return vereditoLido{}, fmt.Errorf("%w: --veredito ilegível", ErrUsoVerificar)
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxVereditoBytes+1))
	if err != nil || len(b) > maxVereditoBytes {
		return vereditoLido{}, fmt.Errorf("%w: --veredito ilegível ou grande demais", ErrUsoVerificar)
	}
	var v vereditoLido
	if err := json.Unmarshal(b, &v); err != nil {
		return vereditoLido{}, fmt.Errorf("%w: veredito malformado", ErrUsoVerificar)
	}
	v.HeadSHA = strings.ToLower(v.HeadSHA)
	if !shaVerificarRe.MatchString(v.HeadSHA) {
		return vereditoLido{}, fmt.Errorf("%w: veredito sem head_sha válido (hex de 7 a 64)", ErrUsoVerificar)
	}
	return v, nil
}

func curtoSHAVerificar(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func (c *conferidor) checarVeredito(v vereditoLido, feature string) {
	head, err := c.git("rev-parse", "HEAD")
	head = strings.ToLower(head)
	var pend []string
	switch {
	case err != nil || !shaVerificarRe.MatchString(head):
		pend = append(pend, "HEAD ilegível")
	case !strings.HasPrefix(head, v.HeadSHA):
		pend = append(pend, fmt.Sprintf("head_sha %s diferente do HEAD %s", v.HeadSHA, curtoSHAVerificar(head)))
	}
	if v.Ponto != c.p.Ponto {
		pend = append(pend, fmt.Sprintf("ponto %q diferente de %q", limpoVerificar(v.Ponto), c.p.Ponto))
	}
	if v.Veredito != "conforme" {
		pend = append(pend, fmt.Sprintf("veredito %q não é conforme", limpoVerificar(v.Veredito)))
	}
	if v.Feature != "" && v.Feature != feature {
		pend = append(pend, fmt.Sprintf("feature %q diferente de %q", limpoVerificar(v.Feature), feature))
	}
	if len(pend) > 0 {
		c.add("veredito preso ao head_sha", false, strings.Join(pend, "; "))
		return
	}
	c.add("veredito preso ao head_sha", true, "head_sha, ponto e veredito conferem")
}
