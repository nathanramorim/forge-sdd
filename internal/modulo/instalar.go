package modulo

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/vcs"
)

// maxPacote é variável só para os testes baixarem o limite (TST-03).
var maxPacote int64 = 256 << 20 // pacote .tar.gz baixado ou lido

const (
	maxExtraido = 512 << 20 // soma dos arquivos descompactados
	maxArquivos = 256
	prazoBaixar = 2 * time.Minute
)

var sha256Valido = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Erros que o chamador distingue.
var (
	ErrHashPacote     = errors.New("sha256 do pacote diferente do informado")
	ErrJaInstalado    = errors.New("módulo já instalado")
	ErrSemHumano      = errors.New("o modo de revisão humana sem-humano não autoriza módulo (SEG-02)")
	ErrSemTerminal    = errors.New("autorizar módulo exige terminal interativo, sem --yes (SEG-02)")
	ErrNegado         = errors.New("autorização negada")
	ErrPacoteInvalido = errors.New("pacote do módulo inválido")
)

// Opcoes injeta a borda externa (TST-04). Cliente nil usa um http.Client com prazo.
type Opcoes struct {
	Cliente *http.Client
	// PermitirLoopback libera 127.0.0.0/8 e ::1 no download. Só os testes o ligam (servidor
	// httptest); nenhuma flag nem variável de ambiente chega aqui (SEG-01).
	PermitirLoopback bool
}

// Plano é o que a instalação faz (ou faria, no --dry-run). Já validado inteiro.
type Plano struct {
	Manifesto     Manifesto
	Destino       string
	HashBinario   string
	HashManifesto string
	Arquivos      []string
}

type arquivoPacote struct {
	nome  string
	dados []byte
	modo  os.FileMode
}

// Instalar lê o pacote .tar.gz em `de` (arquivo local ou https público), confere o sha256 dele,
// valida o plano inteiro (nomes, tipos, manifesto, binário) e só então grava. Nada é executado e
// nada é autorizado: a versão entra no registro como não autorizada. Com dryRun nada é gravado.
func Instalar(r Raiz, de, sha256 string, dryRun bool, op Opcoes) (Plano, error) {
	var plano Plano
	if err := r.validar(); err != nil {
		return plano, err
	}
	sha256 = strings.ToLower(strings.TrimSpace(sha256))
	if !sha256Valido.MatchString(sha256) {
		return plano, fmt.Errorf("--sha256 deve ter 64 dígitos hexadecimais (SEG-01)")
	}
	dados, err := lerPacote(de, op)
	if err != nil {
		return plano, err
	}
	if hashHex(dados) != sha256 {
		return plano, ErrHashPacote
	}
	arqs, err := extrairEmMemoria(dados)
	if err != nil {
		return plano, err
	}
	plano, err = planejar(r, arqs)
	if err != nil {
		return plano, err
	}
	reg, err := r.ler()
	if err != nil {
		return plano, err
	}
	n, v := plano.Manifesto.Nome, plano.Manifesto.Versao
	if _, ok := reg.Modulos[n][v]; ok {
		return plano, fmt.Errorf("%w: %s %s", ErrJaInstalado, n, v)
	}
	if _, err := os.Lstat(plano.Destino); err == nil {
		return plano, fmt.Errorf("%w: %s existe em disco", ErrJaInstalado, plano.Destino)
	}
	if dryRun {
		return plano, nil
	}
	return plano, gravarPlano(r, plano, arqs, reg)
}

func lerPacote(de string, op Opcoes) ([]byte, error) {
	if de == "" {
		return nil, fmt.Errorf("--de é obrigatório")
	}
	if strings.Contains(de, "://") {
		return baixar(de, op)
	}
	return lerRegular(de, maxPacote)
}

func baixar(de string, op Opcoes) ([]byte, error) {
	u, err := url.Parse(de)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return nil, fmt.Errorf("--de aceita arquivo local ou https público sem credenciais (SEG-01)")
	}
	c := clienteComPrazo(op.Cliente)
	c.Transport = transporteSeguro(c.Transport, op.PermitirLoopback)
	c.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 5 {
			return fmt.Errorf("redirecionamento recusado para %s", req.URL.Redacted())
		}
		return nil
	}
	resp, err := c.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("baixar o pacote: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("baixar o pacote: resposta %d", resp.StatusCode)
	}
	return lerLimitado(resp.Body, maxPacote)
}

// clienteComPrazo copia o cliente injetado e garante prazo: sem Timeout, vale prazoBaixar.
func clienteComPrazo(cli *http.Client) http.Client {
	if cli == nil {
		cli = &http.Client{}
	}
	c := *cli
	if c.Timeout == 0 {
		c.Timeout = prazoBaixar
	}
	return c
}

func lerLimitado(r io.Reader, max int64) ([]byte, error) {
	dados, err := io.ReadAll(io.LimitReader(r, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(dados)) > max {
		return nil, fmt.Errorf("%w: maior que %d bytes", ErrPacoteInvalido, max)
	}
	return dados, nil
}

// nomeNoPacote valida o nome de uma entrada: relativo, sem "..", sem "." no meio, sem barra
// invertida, sem volume (SEG-01). Aceita um "./" inicial, comum em tar.
func nomeNoPacote(n string) (string, error) {
	limpo := strings.TrimPrefix(n, "./")
	limpo = strings.TrimSuffix(limpo, "/")
	if limpo == "" || strings.ContainsAny(limpo, "\\:\x00") || path.IsAbs(limpo) || filepath.IsAbs(limpo) {
		return "", fmt.Errorf("%w: caminho %q fora da pasta do módulo (SEG-01)", ErrPacoteInvalido, n)
	}
	for _, p := range strings.Split(limpo, "/") {
		if p == "" || p == "." || p == ".." {
			return "", fmt.Errorf("%w: caminho %q fora da pasta do módulo (SEG-01)", ErrPacoteInvalido, n)
		}
	}
	return limpo, nil
}

// extrairEmMemoria lê o tar.gz inteiro sem tocar o disco. Só arquivo regular e pasta passam;
// link simbólico, link físico, dispositivo e afins recusam o pacote todo.
func extrairEmMemoria(dados []byte) ([]arquivoPacote, error) {
	gz, err := gzipLeitor(dados)
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	var arqs []arquivoPacote
	vistos := map[string]bool{}
	var total int64
	entradas := 0
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrPacoteInvalido, err)
		}
		entradas++
		if entradas > maxArquivos {
			return nil, fmt.Errorf("%w: mais de %d entradas", ErrPacoteInvalido, maxArquivos)
		}
		nome, err := nomeNoPacote(h.Name)
		if err != nil {
			return nil, err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			continue
		case tar.TypeReg:
		default:
			return nil, fmt.Errorf("%w: %q não é arquivo regular (link e afins são recusados, SEG-01)", ErrPacoteInvalido, h.Name)
		}
		// A chave ignora a caixa: no macOS e no Windows "Modulo.json" e "modulo.json" são o
		// mesmo arquivo, e um deles poderia sobrescrever o outro depois de conferido.
		chave := strings.ToLower(nome)
		if vistos[chave] {
			return nil, fmt.Errorf("%w: %q repetido (nomes que só diferem na caixa colidem)", ErrPacoteInvalido, nome)
		}
		vistos[chave] = true
		total += h.Size
		if h.Size < 0 || total > maxExtraido {
			return nil, fmt.Errorf("%w: conteúdo maior que %d bytes", ErrPacoteInvalido, int64(maxExtraido))
		}
		conteudo, err := lerLimitado(tr, h.Size)
		if err != nil {
			return nil, err
		}
		modo := os.FileMode(0o644)
		arqs = append(arqs, arquivoPacote{nome: nome, dados: conteudo, modo: modo})
	}
	return arqs, nil
}

func gzipLeitor(dados []byte) (io.Reader, error) {
	gz, err := gzip.NewReader(bytes.NewReader(dados))
	if err != nil {
		return nil, fmt.Errorf("%w: não é .tar.gz: %v", ErrPacoteInvalido, err)
	}
	return gz, nil
}

// planejar valida o pacote inteiro antes de gravar qualquer byte (ADR-0025).
func planejar(r Raiz, arqs []arquivoPacote) (Plano, error) {
	var p Plano
	var manifesto, binario []byte
	idx := map[string]int{}
	for i, a := range arqs {
		idx[a.nome] = i
	}
	i, ok := idx[NomeManifesto]
	if !ok {
		return p, fmt.Errorf("%w: falta %s na raiz do pacote", ErrPacoteInvalido, NomeManifesto)
	}
	manifesto = arqs[i].dados
	m, err := ParseManifesto(manifesto)
	if err != nil {
		return p, err
	}
	j, ok := idx[m.Binario]
	if !ok {
		return p, fmt.Errorf("%w: binário %q do manifesto não está no pacote", ErrPacoteInvalido, m.Binario)
	}
	binario = arqs[j].dados
	if len(binario) == 0 {
		return p, fmt.Errorf("%w: binário vazio", ErrPacoteInvalido)
	}
	dest, err := r.pastaVersao(m.Nome, m.Versao)
	if err != nil {
		return p, err
	}
	if err := r.semLink(m.Nome, m.Versao); err != nil {
		return p, err
	}
	nomes := make([]string, 0, len(arqs))
	for _, a := range arqs {
		nomes = append(nomes, a.nome)
	}
	sort.Strings(nomes)
	return Plano{Manifesto: m, Destino: dest, HashBinario: hashHex(binario), HashManifesto: hashHex(manifesto), Arquivos: nomes}, nil
}

// gravarPlano grava numa pasta temporária da própria raiz, move para o destino e só então
// registra a confiança (não autorizada). Em falha, remove o que criou.
func gravarPlano(r Raiz, p Plano, arqs []arquivoPacote, reg registro) error {
	pai := filepath.Dir(p.Destino)
	if err := os.MkdirAll(pai, 0o700); err != nil {
		return err
	}
	if err := r.semLink(p.Manifesto.Nome, p.Manifesto.Versao); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(pai, ".tmp-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	for _, a := range arqs {
		modo := a.modo
		if a.nome == p.Manifesto.Binario {
			modo = 0o755
		}
		alvo := filepath.Join(tmp, filepath.FromSlash(a.nome))
		if err := atomico.GravarArquivo(alvo, a.dados, modo); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, p.Destino); err != nil {
		return fmt.Errorf("mover o módulo para %s: %w", p.Destino, err)
	}
	n, v := p.Manifesto.Nome, p.Manifesto.Versao
	if reg.Modulos[n] == nil {
		reg.Modulos[n] = map[string]Entrada{}
	}
	reg.Modulos[n][v] = Entrada{HashBinario: p.HashBinario, HashManifesto: p.HashManifesto}
	if err := r.gravar(reg); err != nil {
		_ = os.RemoveAll(p.Destino)
		return err
	}
	return nil
}

// Resumo é o que o dono vê antes de autorizar.
type Resumo struct {
	Nome, Versao  string
	HashBinario   string
	HashManifesto string
	Permissoes    []string
	RecebeGHToken bool // o manifesto declara GH_TOKEN: o módulo o recebe de verdade
}

// Pedido reúne as condições de uma autorização. Confirmar é o menu (injetado).
type Pedido struct {
	RevisaoHumana string // valor do campo "Modo de revisão humana" da Constituição
	Terminal      bool   // há terminal interativo
	Yes           bool   // --yes: nunca autoriza
	Confirmar     func(Resumo) (bool, error)
}

// Aprovar autoriza uma versão instalada, uma vez, depois de o dono vê-la no menu. Recusa sem
// alterar nada em sem-humano, sem terminal, com --yes, hash divergente ou resposta "não".
func Aprovar(r Raiz, nome, versao string, pd Pedido) error {
	if pd.RevisaoHumana == vcs.RevisaoSemHumano {
		return ErrSemHumano
	}
	if !pd.Terminal || pd.Yes || pd.Confirmar == nil {
		return ErrSemTerminal
	}
	inst, ent, reg, err := r.conferir(nome, versao)
	if err != nil {
		return err
	}
	if ent.Autorizado {
		return nil
	}
	ok, err := pd.Confirmar(Resumo{
		Nome: nome, Versao: versao, HashBinario: ent.HashBinario, HashManifesto: ent.HashManifesto,
		Permissoes: inst.Manifesto.Permissoes, RecebeGHToken: declaraToken(inst.Manifesto),
	})
	if err != nil {
		return err
	}
	if !ok {
		return ErrNegado
	}
	// Relê o registro logo antes de gravar: uma instalação feita enquanto o menu estava aberto
	// não pode ser sobrescrita, e a entrada tem de seguir igual à que o dono viu.
	reg, err = r.ler()
	if err != nil {
		return err
	}
	atual, ok := reg.Modulos[nome][versao]
	if !ok || atual.HashBinario != ent.HashBinario || atual.HashManifesto != ent.HashManifesto {
		return fmt.Errorf("%s %s mudou durante a autorização: %w", nome, versao, ErrHashDivergente)
	}
	atual.Autorizado = true
	atual.AutorizadoEm = agora()
	reg.Modulos[nome][versao] = atual
	return r.gravar(reg)
}

// Remover apaga a pasta da versão (ou de todas, com versao vazia) e tira do registro. Só remove
// o que está no registro: pasta que não é módulo registrado nunca é apagada. O registro é
// gravado primeiro, para que uma falha ao apagar deixe só pasta órfã, sem confiança.
func Remover(r Raiz, nome, versao string, dryRun bool) ([]string, error) {
	if err := r.validar(); err != nil {
		return nil, err
	}
	if !nomeValido.MatchString(nome) {
		return nil, fmt.Errorf("nome %q inválido (SEG-01)", nome)
	}
	reg, err := r.ler()
	if err != nil {
		return nil, err
	}
	versoes := reg.Modulos[nome]
	if len(versoes) == 0 {
		return nil, fmt.Errorf("%w: %s não é um módulo instalado", ErrNaoInstalado, nome)
	}
	var alvos []string
	if versao != "" {
		if _, err := r.pastaVersao(nome, versao); err != nil {
			return nil, err
		}
		if _, ok := versoes[versao]; !ok {
			return nil, fmt.Errorf("%w: %s %s", ErrNaoInstalado, nome, versao)
		}
		alvos = []string{versao}
	} else {
		for v := range versoes {
			alvos = append(alvos, v)
		}
		sort.Strings(alvos)
	}
	if err := r.semLink(nome, ""); err != nil {
		return nil, err
	}
	pastas := make([]string, 0, len(alvos))
	for _, v := range alvos {
		dir, err := r.pastaVersao(nome, v)
		if err != nil {
			return nil, err
		}
		if err := r.semLink(nome, v); err != nil {
			return nil, err
		}
		pastas = append(pastas, dir)
	}
	if dryRun {
		return pastas, nil
	}
	for _, v := range alvos {
		delete(versoes, v)
	}
	if len(versoes) == 0 {
		delete(reg.Modulos, nome)
	}
	if err := r.gravar(reg); err != nil {
		return nil, err
	}
	for _, dir := range pastas {
		if err := os.RemoveAll(dir); err != nil {
			return pastas, err
		}
	}
	if len(versoes) == 0 {
		_ = os.Remove(filepath.Join(string(r), nome)) // só some se vazia
	}
	return pastas, nil
}
