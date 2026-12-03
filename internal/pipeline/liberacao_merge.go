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
	"strconv"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Liberação por PR (feat-126-06, decisão do dono de 02/12/2026): o dono pode liberar a mescla de um
// PR de feature, para aquele PR e aquele HEAD, e o Líder mescla. A liberação vale uma mescla.

// ArquivoLiberacao é onde `forge liberar-merge` grava a liberação, relativo à raiz do projeto.
const ArquivoLiberacao = ".forge/state/merge-liberado.json"

// minimoDeChecksVerdes é o número de checks do PR que precisam ter passado.
const minimoDeChecksVerdes = 3

// maxBytesDeArquivoLido limita a leitura da liberação e dos pareceres (SEG-02).
const maxBytesDeArquivoLido = 1 << 20

var branchDeFeatureRe = regexp.MustCompile(`^feat/([0-9]+)-([0-9]+[a-z]?)-[a-z0-9][a-z0-9-]*$`)

// LiberacaoDeMerge é a liberação gravada pelo dono: o PR, o HEAD e quando.
type LiberacaoDeMerge struct {
	PR      int    `json:"pr"`
	HeadSHA string `json:"head_sha"`
	Em      string `json:"em"`
	// MAC é o HMAC-SHA256 de PR, HEAD e hora com o segredo do dono (fora da árvore do projeto).
	MAC string `json:"mac"`
}

// GravaLiberacao grava a liberação de forma atômica, só do dono (0600). Quem chama garante o terminal.
func GravaLiberacao(dir string, pr int, head string, em time.Time) error {
	head = strings.ToLower(strings.TrimSpace(head))
	if pr <= 0 || !hexaSHA.MatchString(head) {
		return fmt.Errorf("liberação recusada: PR %d ou HEAD %q inválido", pr, head)
	}
	seg, err := segredoOuCria()
	if err != nil {
		return err
	}
	lib := LiberacaoDeMerge{PR: pr, HeadSHA: head, Em: em.UTC().Format(time.RFC3339)}
	lib.MAC = macDaLiberacao(seg, lib.PR, lib.HeadSHA, lib.Em)
	dados, err := json.Marshal(lib)
	if err != nil {
		return err
	}
	caminho := filepath.Join(dir, filepath.FromSlash(ArquivoLiberacao))
	if err := os.MkdirAll(filepath.Dir(caminho), 0o700); err != nil {
		return fmt.Errorf("criar a pasta da liberação: %w", err)
	}
	tmp := caminho + ".tmp"
	if err := os.WriteFile(tmp, append(dados, '\n'), 0o600); err != nil {
		return fmt.Errorf("gravar a liberação: %w", err)
	}
	if err := os.Rename(tmp, caminho); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("gravar a liberação: %w", err)
	}
	return nil
}

// ErrLiberacaoSemTerminal: só uma pessoa, num terminal interativo, libera uma mescla.
var ErrLiberacaoSemTerminal = errors.New("liberar a mescla exige terminal interativo: o dono roda `! forge liberar-merge <pr>` no prompt")

// LiberarMerge grava a liberação do dono para o PR e o HEAD que o GitHub informa agora. Recusa sem
// terminal interativo, para que um agente não a rode sozinho, e recusa o PR que não é de feature.
//
// Antes de gravar, mostra o PR, o HEAD, os checks e o resumo do parecer e exige que o dono digite a frase
// `liberar PR <n> HEAD <sha7>`, lida de /dev/tty por `confirmar`. O parecer da entrega é lido da árvore
// de trabalho (o veredito do Reviewer não vive no GitHub); por isso o resumo vai na tela, para o dono o
// conferir. Um pseudo-terminal controlado por um agente ainda poderia digitar a frase: a barreira contra
// isso é o guard recusar qualquer comando que cite `liberar-merge`, e a garantia forte é a conta separada.
func LiberarMerge(dir string, pr int, terminal bool, confirmar func(texto string) (string, error), run vcs.Runner, agora time.Time) (LiberacaoDeMerge, error) {
	if !terminal || confirmar == nil {
		return LiberacaoDeMerge{}, ErrLiberacaoSemTerminal
	}
	c, motivo := carregaMescla(dir, pr, run)
	if motivo != "" {
		return LiberacaoDeMerge{}, errors.New("liberação recusada: " + motivo)
	}
	if c.baseIntegracao {
		return LiberacaoDeMerge{}, errors.New("liberação recusada: o PR tem a integração como base; a junção da esteira não pede liberação")
	}
	if ok, motivo := c.ehPRDeFeature(); !ok {
		return LiberacaoDeMerge{}, errors.New("liberação recusada: " + motivo)
	}
	// O parecer é conferido aqui, na hora do dono, e a prova do HMAC o prende ao HEAD.
	resumo, ok := resumoDoParecerConforme(dir, harness.PontoEntrega, c.pr.HeadSHA)
	if !ok {
		return LiberacaoDeMerge{}, errors.New("liberação recusada: não há Conferência conforme da entrega para o HEAD atual do PR")
	}
	if ok, motivo := checksVerdes(c.pr.Checks); !ok {
		return LiberacaoDeMerge{}, errors.New("liberação recusada: " + motivo)
	}
	frase := fmt.Sprintf("liberar PR %d HEAD %s", pr, c.pr.HeadSHA[:7])
	texto := fmt.Sprintf("PR #%d, branch %q, HEAD %s\nparecer da entrega (da árvore de trabalho): %q\n%d checks verdes\nPara liberar a mescla deste PR neste HEAD, digite: %s\n> ",
		pr, LimparTextoDelegacao(c.pr.Branch, 120), c.pr.HeadSHA, resumo, len(c.pr.Checks), frase)
	resposta, err := confirmar(texto)
	if err != nil {
		return LiberacaoDeMerge{}, fmt.Errorf("liberação recusada: a confirmação não foi lida: %w", err)
	}
	if strings.TrimSpace(resposta) != frase {
		return LiberacaoDeMerge{}, errors.New("liberação recusada: a frase de confirmação não confere")
	}
	if err := GravaLiberacao(dir, pr, c.pr.HeadSHA, agora); err != nil {
		return LiberacaoDeMerge{}, err
	}
	return leLiberacao(dir)
}

// leLiberacao lê a liberação com decodificação estrita (SEG-01); arquivo ausente, link simbólico,
// campo desconhecido ou conteúdo extra são erro.
func leLiberacao(dir string) (LiberacaoDeMerge, error) {
	caminho := filepath.Join(dir, filepath.FromSlash(ArquivoLiberacao))
	fi, err := os.Lstat(caminho)
	if err != nil {
		return LiberacaoDeMerge{}, err
	}
	if !fi.Mode().IsRegular() {
		return LiberacaoDeMerge{}, errors.New("a liberação não é um arquivo regular")
	}
	f, err := os.Open(caminho)
	if err != nil {
		return LiberacaoDeMerge{}, err
	}
	defer f.Close()
	dados, err := io.ReadAll(io.LimitReader(f, maxBytesDeArquivoLido))
	if err != nil {
		return LiberacaoDeMerge{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.DisallowUnknownFields()
	var l LiberacaoDeMerge
	if err := dec.Decode(&l); err != nil {
		return LiberacaoDeMerge{}, fmt.Errorf("liberação ilegível: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return LiberacaoDeMerge{}, errors.New("liberação ilegível: há conteúdo extra")
	}
	l.HeadSHA = strings.ToLower(strings.TrimSpace(l.HeadSHA))
	if l.PR <= 0 || !hexaSHA.MatchString(l.HeadSHA) || l.MAC == "" {
		return LiberacaoDeMerge{}, errors.New("liberação ilegível: PR, HEAD ou prova inválido")
	}
	return l, nil
}

func apagaLiberacao(dir string) error {
	err := os.Remove(filepath.Join(dir, filepath.FromSlash(ArquivoLiberacao)))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// validadeDaLiberacao é quanto tempo uma liberação não usada vale.
const validadeDaLiberacao = 24 * time.Hour

// agoraDaLiberacao é a costura do relógio nos testes.
var agoraDaLiberacao = time.Now

func liberacaoNoPrazo(em string) bool {
	t, err := time.Parse(time.RFC3339, em)
	if err != nil {
		return false
	}
	d := agoraDaLiberacao().Sub(t)
	return d >= -5*time.Minute && d <= validadeDaLiberacao
}

// liberadoPorPR confere a liberação do dono contra o PR e o HEAD que o GitHub informa. Uma liberação
// do mesmo PR com outro HEAD é apagada: o HEAD mudou e ela perdeu o sentido.
func (c contextoDaMescla) liberadoPorPR() (bool, string) {
	lib, err := leLiberacao(c.dir)
	if err != nil {
		return false, "o dono não liberou a mescla deste PR (forge liberar-merge " + fmt.Sprint(c.pr.Numero) + "): " + err.Error()
	}
	seg, err := leSegredo()
	if err != nil {
		return false, "o segredo do dono não pôde ser lido: " + err.Error()
	}
	if !macConfere(seg, lib) {
		return false, "a liberação não tem a prova do dono (forjada ou de outro segredo)"
	}
	if !liberacaoNoPrazo(lib.Em) {
		_ = apagaLiberacao(c.dir)
		return false, "a liberação venceu (vale 24 h) ou tem hora inválida; o dono libera de novo"
	}
	if lib.PR != c.pr.Numero {
		return false, fmt.Sprintf("a liberação é do PR #%d, não do PR #%d", lib.PR, c.pr.Numero)
	}
	if lib.HeadSHA != c.pr.HeadSHA {
		_ = apagaLiberacao(c.dir)
		return false, "o HEAD do PR mudou depois da liberação; o dono libera de novo"
	}
	if ok, motivo := c.ehPRDeFeature(); !ok {
		return false, motivo
	}
	if ok, motivo := checksVerdes(c.pr.Checks); !ok {
		return false, motivo
	}
	return true, "PR de feature liberado pelo dono para este HEAD, com Conferência e checks verdes"
}

func checksVerdes(checks []vcs.CheckPR) (bool, string) {
	if len(checks) < minimoDeChecksVerdes {
		return false, fmt.Sprintf("o PR tem %d checks; a liberação exige %d verdes", len(checks), minimoDeChecksVerdes)
	}
	for _, ck := range checks {
		if ck.Resultado != "SUCCESS" {
			return false, fmt.Sprintf("o check %q não está verde (%s)", ck.Nome, ck.Resultado)
		}
	}
	return true, ""
}

// ehPRDeFeature diz se o PR é de uma feature do split: a branch é `feat/<ini>-<n>-<nome>`, a spec da
// feature existe na principal e o diff não é de spec, fix, release nem PR final. Spec, fix, release,
// hotfix e PR final ficam sempre com o dono.
func (c contextoDaMescla) ehPRDeFeature() (bool, string) {
	branch := c.pr.Branch
	m := branchDeFeatureRe.FindStringSubmatch(branch)
	if m == nil || strings.HasSuffix(branch, "-integracao") {
		return false, fmt.Sprintf("a branch %q não é a de uma feature (feat/<iniciativa>-<n>-<nome>): o dono mescla", branch)
	}
	iniciativas, ok := c.principal.Lista("sdd/discovery")
	if !ok {
		return false, "a principal não pôde ser lida para achar a feature"
	}
	prefixoFeature := fmt.Sprintf("feat-%s-%s-", m[1], m[2])
	achou := false
	for _, ini := range iniciativas {
		if !strings.HasPrefix(ini, m[1]+"-") {
			continue
		}
		if branch == "feat/"+ini {
			return false, "a branch é a da iniciativa (spec ou PR final): o dono mescla"
		}
		specs, ok := c.principal.Lista("sdd/discovery/" + ini + "/features")
		if !ok {
			return false, "a principal não pôde ser lida para achar a feature"
		}
		for _, f := range specs {
			if strings.HasPrefix(f, prefixoFeature) && strings.HasSuffix(f, ".md") {
				achou = true
			}
		}
	}
	if !achou {
		return false, fmt.Sprintf("a spec da feature %s%s não está na principal: só feature aprovada entra", m[1], m[2])
	}
	for _, a := range c.pr.Arquivos {
		if g := arquivoDaIniciativaRe.FindStringSubmatch(a.Caminho); g != nil {
			if strings.HasPrefix(g[2], "fixes/") {
				return false, a.Caminho + " é de fix: o dono mescla"
			}
			for _, nome := range arquivosDaSpecInicial {
				if g[2] == nome {
					return false, a.Caminho + " é de spec: o dono mescla"
				}
			}
		}
	}
	return true, ""
}

// resumoDoParecerConforme diz se algum parecer gravado em sdd/discovery/*/verdicts/ é `conforme`, do
// ponto pedido, com head_sha igual ao HEAD que o GitHub informa, e devolve o resumo dele para o dono ler
// na frase de confirmação: o parecer vem da árvore de trabalho, então é o dono quem o confere. Registro
// ilegível não vale.
func resumoDoParecerConforme(dir, ponto, head string) (string, bool) {
	arqs, err := filepath.Glob(filepath.Join(dir, "sdd", "discovery", "*", "verdicts", "*.json"))
	if err != nil {
		return "", false
	}
	for _, arq := range arqs {
		if resumo, ok := parecerGravadoConforme(arq, ponto, head); ok {
			return resumo, true
		}
	}
	return "", false
}

func parecerGravadoConforme(arq, ponto, head string) (string, bool) {
	fi, err := os.Lstat(arq)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxBytesDeArquivoLido {
		return "", false
	}
	dados, err := os.ReadFile(arq)
	if err != nil {
		return "", false
	}
	campos, err := harness.LerObjeto(dados)
	if err != nil {
		return "", false
	}
	p, err := harness.LerParecerMinimo(campos)
	if err != nil || p.Veredito != harness.VereditoConforme || p.HeadSHA == "" || p.HeadSHA != head {
		return "", false
	}
	var pontoGravado string
	if raw, ok := campos["ponto"]; ok && json.Unmarshal(raw, &pontoGravado) != nil {
		return "", false
	}
	var resumo string
	_ = json.Unmarshal(campos["resumo"], &resumo) // sem resumo legível o parecer continua valendo
	return LimparTextoDelegacao(resumo, 200), pontoGravado == ponto
}

// AutorizaMescla é a resposta que `forge hook spec-merge` dá ao pr_guard: pode ou não mesclar o PR do
// pedido. Recusa `--admin` e `--auto`, exige método e `--match-head-commit` iguais ao que a exceção
// manda, e só autoriza pela exceção da spec (`--merge`) ou pela liberação do dono (`--squash`). A
// liberação é apagada ao autorizar: vale uma mescla.
func AutorizaMescla(dir string, ped PedidoDeMescla) DecisaoDeMescla {
	return autorizaMescla(dir, ped, nil)
}

func autorizaMescla(dir string, ped PedidoDeMescla, run vcs.Runner) DecisaoDeMescla {
	if ped.Admin || ped.Auto {
		return recusa("a mescla com --admin ou --auto é recusada: ela fura a proteção da principal")
	}
	ped.HeadSHA = strings.ToLower(strings.TrimSpace(ped.HeadSHA))
	if !hexaSHA.MatchString(ped.HeadSHA) {
		return recusa("a mescla exige --match-head-commit com o HEAD revisado")
	}
	if ped.Metodo != vcs.MetodoMerge && ped.Metodo != vcs.MetodoSquash {
		return recusa("a mescla exige o método explícito: --merge (spec sem-humano) ou --squash (feature liberada)")
	}
	c, motivo := carregaMescla(dir, ped.PR, run)
	if motivo != "" {
		return recusa("%s", motivo)
	}
	if ped.HeadSHA != c.pr.HeadSHA {
		return recusa("--match-head-commit %s não é o HEAD atual do PR (%s)", ped.HeadSHA, c.pr.HeadSHA)
	}
	if c.baseIntegracao {
		if ok, motivo := c.integracaoDaIniciativa(ped.Metodo); !ok {
			return recusa("%s", motivo)
		}
		return DecisaoDeMescla{Pode: true, Via: ViaIntegracao}
	}
	switch ped.Metodo {
	case vcs.MetodoMerge:
		if ok, motivo := c.specSemHumano(); !ok {
			return recusa("%s", motivo)
		}
		return DecisaoDeMescla{Pode: true, Via: ViaSpecSemHumano}
	case vcs.MetodoSquash:
		if ok, motivo := c.liberadoPorPR(); !ok {
			return recusa("%s", motivo)
		}
		if err := apagaLiberacao(dir); err != nil {
			return recusa("a liberação não pôde ser consumida: %v", err)
		}
		return DecisaoDeMescla{Pode: true, Via: ViaLiberacao}
	}
	return recusa("método %q não é uma exceção", ped.Metodo)
}

// integracaoDaIniciativa é a casa da regra da junção (ADR-0035 D-2 e D-5): o PR tem como base a
// integração da própria iniciativa e entra por commit de merge, com o modo `no-fim` + `local` e a
// aprovação da iniciativa lidos da principal, PR de feature da mesma iniciativa e Conferência
// `conforme` da entrega para o HEAD que o GitHub informa. Qualquer outra coisa fica com o dono.
func (c contextoDaMescla) integracaoDaIniciativa(metodo string) (bool, string) {
	if metodo != vcs.MetodoMerge {
		return false, "a junção na integração é por commit de merge (--merge); squash e rebase são recusados"
	}
	if !c.modos.EsteiraFluida() {
		return false, "a principal não tem Modo de revisão humana = no-fim e Início automático do Builder = local"
	}
	ini, ok := IniciativaDaIntegracao(c.pr.Base)
	if !ok {
		return false, "a base do PR não é a integração de uma iniciativa"
	}
	status, ok := c.principal.Arquivo("sdd/discovery/" + ini + "/" + layout.StatusFileName)
	if !ok || !gate.LeGate1DoStatus(status).Aprovado() {
		return false, "a iniciativa " + ini + " não tem a Aprovação da spec na principal"
	}
	if ok, motivo := c.ehPRDeFeature(); !ok {
		return false, motivo
	}
	m := branchDeFeatureRe.FindStringSubmatch(c.pr.Branch)
	if m == nil || m[1] != strconv.Itoa(idNumerico(ini)) {
		return false, "a branch " + LimparTextoDelegacao(c.pr.Branch, 60) + " não é de uma feature da iniciativa " + ini
	}
	for _, a := range c.pr.Arquivos {
		if caminhoReservadoAoDono(a.Caminho) {
			return false, a.Caminho + " é guarda ou regra do projeto: o dono libera esse PR"
		}
	}
	if !parecerNoPR(c.pr, harness.PontoEntrega) {
		return false, "não há Conferência conforme da entrega, no próprio PR, para o HEAD atual (commit depois do parecer?)"
	}
	return true, "junção na integração da iniciativa, com Conferência do HEAD"
}

// caminhoReservadoAoDono diz se o arquivo é do próprio sistema de proteção (guard, Constituição, rules,
// configuração do agente): a junção automática nunca o leva, mesmo com parecer do HEAD.
func caminhoReservadoAoDono(caminho string) bool {
	c := strings.ToLower(strings.TrimPrefix(filepath.ToSlash(filepath.Clean(caminho)), "./"))
	switch {
	case c == "scripts/pr_guard.py", c == "internal/scaffold/templates/scripts/pr_guard.py.tmpl",
		c == "sdd/memory/constitution.md", strings.HasPrefix(c, ".agents/rules/"),
		strings.HasPrefix(c, ".claude/settings"), strings.Contains(c, "/.claude/settings"):
		return true
	}
	return strings.Contains(c, "..")
}
