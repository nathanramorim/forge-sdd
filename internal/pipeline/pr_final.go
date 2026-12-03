package pipeline

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/vcs"
)

// O PR final chega revisado (feat-126-10, ADR-0035 D-4, ADR-0023): o PR final nasce em draft e só
// sai dele com parecer `conforme` do HEAD que o GitHub informa e checagem local verde. Commit novo
// invalida o parecer. Violação ou CI vermelho viram fix; CI verde avisa o dono. Nada aqui mescla:
// o merge é do dono, e depois dele a esteira só reconcilia e encerra. A confiança vem da principal
// e do GitHub (HEAD e base do PR), nunca da árvore de trabalho.

// MaxTasksPorOnda é o limite de tasks por onda que o corpo do PR final aceita.
const MaxTasksPorOnda = 7

// FaseEncerrada é a fase depois do merge do PR final pelo dono.
const FaseEncerrada = "encerrada"

// ErrOndaGrande: uma onda passa do limite; o PR final não se revisa de uma vez.
var ErrOndaGrande = errors.New("uma onda passa de 7 tasks: divida a onda antes do PR final")

// ParecerFinal é o parecer gravado pelo Go para um HEAD.
type ParecerFinal struct {
	Veredito string
	HeadSHA  string
	Ponto    string
}

// FixDoPRFinal é o pedido de fix por violação ou CI vermelho no PR final.
type FixDoPRFinal struct {
	Motivo  string // "violacao" ou "ci"
	PR      int
	HeadSHA string
}

// Decisões sobre o PR final a cada passada.
const (
	DecisaoRevisar = "revisar" // sem parecer do HEAD atual: pede a revisão
	DecisaoPronto  = "pronto"  // conforme do HEAD e checagem local verde: sai do draft
	DecisaoFix     = "fix"
	DecisaoManter  = "manter" // segue em draft, com o motivo
)

// EntradaDoPRFinal é tudo tipado: nada vem de texto livre. HeadPR e Base vêm do GitHub.
type EntradaDoPRFinal struct {
	HeadPR        string
	Base          string
	Principal     string
	Parecer       *ParecerFinal
	ChecagemLocal bool
	CIVermelho    bool
}

// DecidirPRFinal diz o que fazer com o PR final. O parecer só vale se for de ponto `entrega` com o
// head_sha igual ao HEAD atual do PR.
func DecidirPRFinal(e EntradaDoPRFinal) (string, string) {
	if e.Base == "" || e.Base != e.Principal {
		return DecisaoManter, "a base do PR final não é a principal"
	}
	if len(e.HeadPR) < 40 || !hexaSHA.MatchString(e.HeadPR) {
		return DecisaoManter, "o HEAD do PR final é inválido"
	}
	if e.CIVermelho {
		return DecisaoFix, "ci"
	}
	p := e.Parecer
	if p == nil || p.HeadSHA != e.HeadPR || p.Ponto != harness.PontoEntrega {
		return DecisaoRevisar, "sem parecer do HEAD atual"
	}
	switch p.Veredito {
	case harness.VereditoViolacao:
		return DecisaoFix, "violacao"
	case harness.VereditoConforme:
		if !e.ChecagemLocal {
			return DecisaoManter, "a checagem local não está verde"
		}
		return DecisaoPronto, ""
	}
	return DecisaoManter, "o parecer do HEAD pede o dono"
}

var finalAvisadoRe = regexp.MustCompile(`^(pronto|fix):[0-9a-f]{40}$`)

// CorpoDoPRFinal monta o corpo do PR: uma linha por task, na ordem das ondas, com o parecer, o
// HEAD aprovado e o PR da task. Só entra task com HEAD aprovado no estado; onda com mais de
// MaxTasksPorOnda tasks é recusada.
func CorpoDoPRFinal(est *EstadoEsteira, ondas [][]Task) (string, error) {
	var b strings.Builder
	b.WriteString("PR final da iniciativa " + LimparTextoDelegacao(est.Iniciativa, 100) + ". Cada task entrou na integração com parecer conforme do HEAD. Em draft até a revisão do HEAD final; o merge é do dono.\n\n")
	b.WriteString("| Onda | Task | Parecer | HEAD | PR da task |\n|---|---|---|---|---|\n")
	listadas := map[string]bool{}
	for i, onda := range ondas {
		if len(onda) > MaxTasksPorOnda {
			return "", fmt.Errorf("%w (onda %d tem %d)", ErrOndaGrande, i, len(onda))
		}
		for _, t := range onda {
			if linha, ok := linhaDaTask(i, t.ID, est); ok {
				b.WriteString(linha)
				listadas[t.ID] = true
			}
		}
	}
	var resto []string
	for id := range est.Tasks {
		if !listadas[id] {
			resto = append(resto, id)
		}
	}
	sort.Strings(resto)
	for _, id := range resto {
		if linha, ok := linhaDaTask(-1, id, est); ok {
			b.WriteString(linha)
		}
	}
	return b.String(), nil
}

func linhaDaTask(onda int, id string, est *EstadoEsteira) (string, bool) {
	t, ok := est.Tasks[id]
	if !ok || t.HeadSHA == "" {
		return "", false
	}
	pr := "-"
	if t.PR > 0 {
		pr = fmt.Sprintf("#%d", t.PR)
	}
	o := "-"
	if onda >= 0 {
		o = fmt.Sprint(onda)
	}
	return fmt.Sprintf("| %s | %s | conforme | `%s` | %s |\n", o, LimparTextoDelegacao(id, 30), curtoSHA(t.HeadSHA), pr), true
}

// ParecerDoHEAD lê, dos registros que o Go grava em sdd/discovery/*/verdicts/, o parecer de entrega
// do HEAD pedido. Registro ilegível, de outro ponto ou de outro HEAD não vale; entre vários do
// mesmo HEAD, o mais restritivo vence (violação, depois dúvida, depois conformidade).
func ParecerDoHEAD(dir, head string) (*ParecerFinal, error) {
	if len(head) < 40 || !hexaSHA.MatchString(head) {
		return nil, errors.New("HEAD inválido")
	}
	arqs, err := filepath.Glob(filepath.Join(dir, "sdd", "discovery", "*", "verdicts", "*.json"))
	if err != nil {
		return nil, err
	}
	var achado *ParecerFinal
	for _, arq := range arqs {
		p, ok := lerParecerDoHEAD(arq, head)
		if ok && (achado == nil || rigor(p.Veredito) > rigor(achado.Veredito)) {
			achado = p
		}
	}
	return achado, nil
}

func rigor(v string) int {
	switch v {
	case harness.VereditoViolacao:
		return 2
	case harness.VereditoDuvida:
		return 1
	}
	return 0
}

func lerParecerDoHEAD(arq, head string) (*ParecerFinal, bool) {
	fi, err := os.Lstat(arq)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxBytesDeArquivoLido {
		return nil, false
	}
	dados, err := os.ReadFile(arq)
	if err != nil {
		return nil, false
	}
	campos, err := harness.LerObjeto(dados)
	if err != nil {
		return nil, false
	}
	p, err := harness.LerParecerMinimo(campos)
	if err != nil || p.HeadSHA != head {
		return nil, false
	}
	var ponto string
	if raw, ok := campos["ponto"]; !ok || json.Unmarshal(raw, &ponto) != nil || ponto != harness.PontoEntrega {
		return nil, false
	}
	return &ParecerFinal{Veredito: p.Veredito, HeadSHA: p.HeadSHA, Ponto: ponto}, true
}

// conduzirPRFinal avança o PR final depois de aberto: revisão do HEAD, saída do draft, aviso ao dono,
// fix e, depois do merge do dono, a reconciliação e o encerramento. Sem os ganchos de revisão a
// parte correspondente não roda e o PR continua em draft (falha fechada).
func conduzirPRFinal(dir string, d DepsEsteira, base BaseDaPrincipal, est *EstadoEsteira, salvar func() error, rel *RelatorioEsteira) error {
	if est.PRFinal <= 0 || d.VCS.Nome() == "nenhum" {
		return nil
	}
	det, err := d.VCS.DetalhesDoPR(dir, est.PRFinal)
	if err != nil {
		return fmt.Errorf("ler o PR final #%d: %w", est.PRFinal, err)
	}
	if det.Numero != est.PRFinal || det.Base != base.Nome {
		return fmt.Errorf("%w: o PR final #%d tem base %q, não a principal", ErrJuncaoDestino, est.PRFinal, LimparTextoDelegacao(det.Base, 40))
	}
	switch det.Estado {
	case vcs.EstadoMesclado:
		return encerrarPosMerge(dir, d, est, salvar, rel)
	case vcs.EstadoAberto:
	default:
		rel.acao("o PR final #%d foi fechado sem merge: o dono decide", est.PRFinal)
		return nil
	}
	if d.ParecerFinal == nil {
		rel.acao("PR final #%d segue em draft: a revisão do HEAD final não está ligada", est.PRFinal)
		return nil
	}
	parecer, err := d.ParecerFinal(dir, det.HeadSHA)
	if err != nil {
		return fmt.Errorf("ler o parecer do HEAD final: %w", err)
	}
	ci := estadoDosChecks(det.Checks)
	checagem := false
	if parecer != nil && parecer.Veredito == harness.VereditoConforme && d.ChecagemLocal != nil {
		if checagem, err = d.ChecagemLocal(dir, est.Iniciativa, det.HeadSHA); err != nil {
			return fmt.Errorf("checagem local do HEAD final: %w", err)
		}
	}
	decisao, motivo := DecidirPRFinal(EntradaDoPRFinal{HeadPR: det.HeadSHA, Base: det.Base, Principal: base.Nome, Parecer: parecer, ChecagemLocal: checagem, CIVermelho: ci == ciVermelha && !det.Rascunho})
	chave := func(m string) string { return m + ":" + det.HeadSHA } // um fix por HEAD, qualquer motivo
	switch decisao {
	case DecisaoRevisar:
		if d.PedirRevisao == nil {
			return nil
		}
		if err := d.PedirRevisao(dir, est.Iniciativa, est.PRFinal, det.HeadSHA); err != nil {
			return fmt.Errorf("pedir a revisão do HEAD final: %w", err)
		}
		rel.acao("revisão do HEAD final %s pedida", curtoSHA(det.HeadSHA))
	case DecisaoFix:
		if est.Avisado == chave("fix") {
			return nil
		}
		if d.AbrirFix == nil {
			rel.acao("o PR final tem %s no HEAD %s e o fix não pôde ser aberto: o dono decide", motivo, curtoSHA(det.HeadSHA))
			return nil
		}
		if err := d.AbrirFix(dir, est.Iniciativa, FixDoPRFinal{Motivo: motivo, PR: est.PRFinal, HeadSHA: det.HeadSHA}); err != nil {
			return fmt.Errorf("abrir o fix do PR final: %w", err)
		}
		est.Avisado = chave("fix")
		rel.acao("fix aberto para o PR final (%s)", motivo)
		return salvar()
	case DecisaoPronto:
		if det.Rascunho {
			// O HEAD pode ter andado desde a leitura: reconfere antes de sair do draft e desiste se mudou.
			de, err := d.VCS.DetalhesDoPR(dir, est.PRFinal)
			if err != nil {
				return fmt.Errorf("reconferir o PR final #%d: %w", est.PRFinal, err)
			}
			if de.HeadSHA != det.HeadSHA || de.Base != base.Nome || de.Estado != vcs.EstadoAberto {
				rel.acao("o HEAD do PR final mudou durante a checagem: segue em draft")
				return nil
			}
			if err := d.VCS.MarcarPronto(dir, est.PRFinal); err != nil {
				return fmt.Errorf("tirar o PR final do draft: %w", err)
			}
			rel.acao("PR final #%d saiu do draft com parecer conforme do HEAD %s", est.PRFinal, curtoSHA(det.HeadSHA))
			return nil
		}
		if ci == ciVerde && est.Avisado != chave("pronto") && d.AvisarPronto != nil {
			if err := d.AvisarPronto(dir, notify.NovoPRFinalPronto(est.Iniciativa, est.PRFinal, det.HeadSHA)); err != nil {
				return fmt.Errorf("avisar o dono: %w", err)
			}
			est.Avisado = chave("pronto")
			rel.acao("o dono foi avisado: PR final #%d pronto, CI verde", est.PRFinal)
			return salvar()
		}
	default:
		rel.acao("PR final #%d segue em draft: %s", est.PRFinal, motivo)
	}
	return nil
}

const (
	ciIndefinida = iota
	ciVerde
	ciVermelha
)

// estadoDosChecks: vermelha se algum check falhou; verde só se há checks e todos passaram.
func estadoDosChecks(checks []vcs.CheckPR) int {
	if len(checks) == 0 {
		return ciIndefinida
	}
	verde := true
	for _, c := range checks {
		r := strings.ToUpper(c.Resultado)
		if resultadosVermelhos[r] {
			return ciVermelha
		}
		if r != "SUCCESS" && r != "SKIPPED" && r != "NEUTRAL" {
			verde = false
		}
	}
	if verde {
		return ciVerde
	}
	return ciIndefinida
}

// encerrarPosMerge roda depois do merge do dono: reconcilia a fila com o PR mesclado e encerra a
// esteira da iniciativa. Se a reconciliação falhar, o estado não muda e a passada seguinte repete.
func encerrarPosMerge(dir string, d DepsEsteira, est *EstadoEsteira, salvar func() error, rel *RelatorioEsteira) error {
	if d.Reconciliar != nil {
		if err := d.Reconciliar(dir, est.Iniciativa); err != nil {
			return fmt.Errorf("reconciliar depois do merge do dono: %w", err)
		}
	}
	est.Fase = FaseEncerrada
	rel.acao("o dono mesclou o PR final #%d: fila reconciliada e esteira encerrada", est.PRFinal)
	return salvar()
}
