package modulo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/notify"
)

// Limites da capacidade `doctor` do módulo. A saída é dado não confiável (SEG-01, ADR-0017):
// tem prazo, tamanho e quantidade máximos, e nunca é interpretada como comando.
const (
	PrazoDoctor        = 10 * time.Second
	PrazoTotalDoctor   = 30 * time.Second
	maxSaidaDoctor     = 64 << 10
	maxChecagensModulo = 20
	maxTextoDoctor     = 200
	maxIDModulo        = 40
	maxModulosDoctor   = 32
	hashCurto          = 12
	esperaFechar       = time.Second
	capacidadeDoctor   = "doctor"
)

// Status das checagens que o módulo devolve: nunca há "falha" (RN: módulo não muda o ExitFalha).
const (
	StatusOK    = "ok"
	StatusAviso = "aviso"
)

// Estado é o que o doctor sabe de uma versão de módulo. Os textos nunca trazem caminho do usuário.
type Estado struct {
	Nome       string
	Versao     string
	Contrato   Faixa  // só quando o manifesto foi lido sem recusa
	HashCurto  string // hash do binário registrado na autorização
	Autorizado bool
	Ativo      bool   // instalado, conferido, autorizado e com contrato compatível (RN-4)
	Problema   string // qual condição da RN-4 falhou; vazio quando Ativo
	Sugestao   string
	Doctor     string // problema ao rodar a capacidade `doctor`; vazio se não rodou ou foi bem

	manifesto Manifesto
}

// Checagem é uma checagem devolvida pelo módulo, já saneada, com o ID prefixado e o status
// limitado a "ok" ou "aviso": o módulo nunca produz falha nem imita uma checagem do core.
type Checagem struct {
	ID, Status, Detalhe string
}

// Diagnostico é o resultado de Diagnosticar. Vazio quando nenhum módulo é permitido (RN-1).
type Diagnostico struct {
	Estados   []Estado
	Checagens []Checagem
}

// DepsDoctor injeta as bordas de Diagnosticar (TST-04). Herda as leituras de Deps.
type DepsDoctor struct {
	Deps
	// Ambiente é o ambiente do usuário; só as chaves da lista de Executar passam. Nil usa os.Environ.
	Ambiente func() []string
	// Executar liga a capacidade `doctor` do módulo. O padrão é desligado: só o comando
	// `forge doctor` na linha de comando liga; o MCP e qualquer outro chamador só veem o estado.
	Executar bool
	// Prazo de cada módulo; zero usa PrazoDoctor.
	Prazo time.Duration
	// PrazoTotal vale para o conjunto de módulos; zero usa PrazoTotalDoctor.
	PrazoTotal time.Duration
}

// Diagnosticar explica, módulo a módulo, por que ele roda ou não, e coleta as checagens da
// capacidade `doctor` dos módulos ativos. Sem módulo permitido na Constituição da árvore não toca
// o disco do usuário nem cria processo (RN-1). Só lê: nada é instalado, autorizado ou corrigido.
func Diagnosticar(dir string, d DepsDoctor) Diagnostico {
	local := nomesPermitidos(d.ConstituicaoLocal, dir)
	if len(local) == 0 {
		return Diagnostico{}
	}
	base := nomesPermitidos(d.ConstituicaoBase, dir)
	nomes := append([]string(nil), local...)
	for _, n := range base {
		if !contem(nomes, n) {
			nomes = append(nomes, n)
		}
	}
	if len(nomes) > maxModulosDoctor {
		nomes = nomes[:maxModulosDoctor]
	}
	var diag Diagnostico
	var liberados []string
	invalidos := 0
	for _, n := range nomes {
		switch {
		case !nomeValido.MatchString(n):
			invalidos++
			diag.Estados = append(diag.Estados, Estado{Nome: fmt.Sprintf("nome-invalido-%d", invalidos), Problema: fmt.Sprintf("nome inválido na Constituição (%q)", limpar(n, 40)), Sugestao: "corrija o campo Módulos permitidos da Constituição"})
		case !contem(local, n) || !contem(base, n):
			diag.Estados = append(diag.Estados, Estado{Nome: n, Problema: "nome ausente de Módulos permitidos na Constituição da branch principal ou da árvore de trabalho", Sugestao: "o dono lista o módulo na Constituição e mescla na principal"})
		default:
			liberados = append(liberados, n)
		}
	}
	if len(liberados) == 0 {
		return diag
	}
	itens, r, err := lerRegistro(d.Deps)
	if err != nil {
		for _, n := range liberados {
			diag.Estados = append(diag.Estados, Estado{Nome: n, Problema: "pasta de módulos do usuário indisponível ou registro de confiança ilegível", Sugestao: "rode forge modulo listar"})
		}
		return diag
	}
	total := d.PrazoTotal
	if total <= 0 {
		total = PrazoTotalDoctor
	}
	limite := time.Now().Add(total)
	for _, n := range liberados {
		est := estadosDe(r, n, itens, d.Deps)
		if i := maisNova(est); d.Executar && i >= 0 && contem(est[i].manifesto.Capacidades, capacidadeDoctor) {
			a := Ativo{Nome: n, Versao: est[i].Versao, Manifesto: est[i].manifesto}
			cs, problema := rodarDoctor(dir, r, a, d, time.Until(limite))
			est[i].Doctor = problema
			diag.Checagens = append(diag.Checagens, cs...)
		}
		diag.Estados = append(diag.Estados, est...)
	}
	return diag
}

func lerRegistro(d Deps) ([]Item, Raiz, error) {
	resolver := d.Raiz
	if resolver == nil {
		resolver = RaizPadrao
	}
	r, err := resolver()
	if err != nil {
		return nil, "", err
	}
	listar := d.Listar
	if listar == nil {
		listar = Listar
	}
	itens, err := listar(r)
	return itens, r, err
}

// estadosDe devolve um estado por versão registrada do módulo, ou um só dizendo que não está
// instalado.
func estadosDe(r Raiz, nome string, itens []Item, d Deps) []Estado {
	verificar := d.Verificar
	if verificar == nil {
		verificar = Verificar
	}
	var out []Estado
	for _, it := range itens {
		if it.Nome != nome {
			continue
		}
		e := Estado{Nome: nome, Versao: limpar(it.Versao, 40), HashCurto: curto(it.HashBinario), Autorizado: it.Autorizado}
		inst, err := verificar(r, nome, it.Versao)
		if err == nil {
			e.Ativo = true
			e.Contrato = inst.Manifesto.Contrato
			e.manifesto = inst.Manifesto
		} else {
			e.Problema, e.Sugestao = explicar(err, nome, e.Versao)
		}
		out = append(out, e)
	}
	if len(out) == 0 {
		out = append(out, Estado{Nome: nome, Problema: "não instalado na pasta do usuário", Sugestao: "forge modulo instalar --de <pacote> --sha256 <hash>, depois forge modulo aprovar " + nome + " <versão>"})
	}
	return out
}

// maisNova devolve o índice da maior versão ativa, a mesma que Ativos escolheria, ou -1.
func maisNova(est []Estado) int {
	melhor := -1
	for i, e := range est {
		if e.Ativo && (melhor < 0 || config.CompareVersions(e.Versao, est[melhor].Versao) > 0) {
			melhor = i
		}
	}
	return melhor
}

func curto(h string) string {
	if len(h) > hashCurto {
		h = h[:hashCurto]
	}
	return limpar(h, hashCurto)
}

// explicar diz qual das condições da RN-4 falhou, sem repetir o texto do erro do sistema (que
// traria o caminho do usuário).
func explicar(err error, nome, versao string) (problema, sugestao string) {
	remover := "forge modulo remover " + nome + " " + versao + ", instale de novo e autorize"
	switch {
	case errors.Is(err, ErrNaoInstalado):
		return "versão não registrada na pasta do usuário", "forge modulo instalar --de <pacote> --sha256 <hash>"
	case errors.Is(err, ErrNaoAutorizado):
		return "instalado, mas não autorizado pelo dono", "forge modulo aprovar " + nome + " " + versao
	case errors.Is(err, ErrHashDivergente):
		return "manifesto ou binário diferente do que o dono autorizou (hash mudou)", remover
	case errors.Is(err, ErrContrato):
		return "contrato incompatível com este forge: " + limpar(err.Error(), maxTextoDoctor), "atualize o forge ou o módulo"
	case errors.Is(err, ErrManifesto):
		return "manifesto inválido", "reinstale o módulo: " + remover
	case errors.Is(err, ErrArquivoInseguro):
		return "manifesto ou binário não é um arquivo regular", remover
	case errors.Is(err, fs.ErrNotExist):
		return "manifesto ou binário ausente da pasta do usuário", remover
	}
	return "não foi possível conferir o módulo na pasta do usuário", "rode forge modulo listar"
}

// rodarDoctor executa a capacidade `doctor` do módulo ativo, com prazo, e devolve as checagens
// saneadas. Todo erro vira texto em problema; nada aqui trava nem derruba o doctor.
func rodarDoctor(dir string, r Raiz, a Ativo, d DepsDoctor, restante time.Duration) ([]Checagem, string) {
	prazo := d.Prazo
	if prazo <= 0 {
		prazo = PrazoDoctor
	}
	if restante <= 0 {
		return nil, "a capacidade doctor não rodou: o prazo total para os módulos acabou"
	}
	if restante < prazo {
		prazo = restante
	}
	amb := os.Environ
	if d.Ambiente != nil {
		amb = d.Ambiente
	}
	saida := &saidaLimitada{max: maxSaidaDoctor}
	expirou, segura := false, false
	e := Exec{
		Dir:       dir,
		Args:      []string{capacidadeDoctor},
		Ambiente:  amb(),
		Stdout:    saida,
		Sinais:    make(chan os.Signal), // sem captura: Ctrl+C continua encerrando o forge
		Verificar: d.Verificar,
		Rodar: func(c *exec.Cmd) error {
			err := comPrazo(c, prazo)
			expirou = errors.Is(err, errPrazo)
			if errors.Is(err, exec.ErrWaitDelay) { // saiu bem, mas um neto segurou a saída aberta
				segura, err = true, nil
			}
			return err
		},
	}
	codigo, err := Executar(r, a, e)
	switch {
	case expirou:
		return nil, fmt.Sprintf("a capacidade doctor passou do prazo de %s e foi encerrada", prazo)
	case errors.Is(err, ErrExecucao):
		return nil, "a capacidade doctor não pôde ser iniciada ou o módulo foi recusado na reconferência"
	case codigo != SaidaOK:
		return nil, fmt.Sprintf("a capacidade doctor terminou com código %d", codigo)
	case saida.estourou():
		return nil, fmt.Sprintf("a saída da capacidade doctor passou de %d bytes e foi descartada", maxSaidaDoctor)
	}
	cs, err := lerChecagens(a.Nome, saida.bytes())
	if err != nil {
		return nil, "a saída da capacidade doctor não é um JSON de checagens válido e foi descartada"
	}
	if segura {
		return cs, "o módulo deixou um processo segurando a saída; a saída recebida foi usada"
	}
	return cs, ""
}

var errPrazo = errors.New("prazo esgotado")

// comPrazo roda o processo e o mata se passar do prazo. WaitDelay impede que um neto que segura o
// pipe aberto prenda o forge depois da morte do módulo.
func comPrazo(c *exec.Cmd, prazo time.Duration) error {
	c.WaitDelay = esperaFechar
	if err := c.Start(); err != nil {
		return err
	}
	feito := make(chan error, 1)
	go func() { feito <- c.Wait() }()
	t := time.NewTimer(prazo)
	defer t.Stop()
	select {
	case err := <-feito:
		return err
	case <-t.C:
		_ = c.Process.Kill()
		<-feito
		return errPrazo
	}
}

// saidaLimitada guarda até max bytes e descarta o resto sem devolver erro, para o módulo não
// travar escrevendo num pipe cheio.
type saidaLimitada struct {
	mu    sync.Mutex
	buf   bytes.Buffer
	max   int
	cheio bool
}

func (s *saidaLimitada) Write(p []byte) (int, error) {
	n := len(p)
	s.mu.Lock()
	defer s.mu.Unlock()
	if folga := s.max - s.buf.Len(); len(p) > folga {
		s.cheio = true
		p = p[:folga]
	}
	s.buf.Write(p)
	return n, nil
}

func (s *saidaLimitada) estourou() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cheio
}

func (s *saidaLimitada) bytes() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]byte(nil), s.buf.Bytes()...)
}

// lerChecagens interpreta {"checagens":[{"id","status","detalhe","sugestao"}]}. O ID ganha o
// prefixo modulo:<nome>; status que não seja "ok" vira "aviso" (nunca falha); o detalhe é saneado.
// O campo sugestao, se vier, é lido e ignorado: a sugestão ao dono é sempre texto do core.
func lerChecagens(nome string, data []byte) ([]Checagem, error) {
	var bruto struct {
		Checagens []struct {
			ID      string `json:"id"`
			Status  string `json:"status"`
			Detalhe string `json:"detalhe"`
		} `json:"checagens"`
	}
	if err := json.Unmarshal(data, &bruto); err != nil {
		return nil, err
	}
	var out []Checagem
	vistos := map[string]bool{}
	for i, b := range bruto.Checagens {
		if i >= maxChecagensModulo {
			break
		}
		sufixo := idSeguro(b.ID, i+1)
		id := "modulo:" + nome + ":" + sufixo
		for n := 2; vistos[id]; n++ {
			id = fmt.Sprintf("modulo:%s:%s-%d", nome, sufixo, n)
		}
		vistos[id] = true
		status := StatusAviso
		if strings.EqualFold(strings.TrimSpace(b.Status), StatusOK) {
			status = StatusOK
		}
		out = append(out, Checagem{ID: id, Status: status, Detalhe: limpar(b.Detalhe, maxTextoDoctor)})
	}
	return out, nil
}

// idSeguro deixa só [A-Za-z0-9._-] e limita o tamanho; vazio vira "checagem-N".
func idSeguro(id string, n int) string {
	var b strings.Builder
	for _, r := range limpar(id, 4*maxIDModulo) {
		if b.Len() >= maxIDModulo {
			break
		}
		if r < 0x80 && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '_' || r == '-') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return fmt.Sprintf("checagem-%d", n)
	}
	return b.String()
}

// limpar sanea texto de terceiro: sem ANSI, controles C0/C1, bidi, formatação invisível nem
// U+2028/2029, numa linha só e com no máximo max bytes (SEG-01).
func limpar(s string, max int) string {
	if len(s) > 4*max {
		s = strings.ToValidUTF8(s[:4*max], "")
	}
	s = notify.Sanitize(s, len(s), false)
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == ' ' || r == ' ' {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > max {
		s = strings.ToValidUTF8(s[:max], "")
	}
	return s
}
