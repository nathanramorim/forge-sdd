package modulo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/config"
)

const (
	nomeConfianca   = "confianca.json"
	schemaConfianca = 1
	maxConfianca    = 1 << 20
	maxBinario      = 512 << 20
)

// Erros que quem executa o módulo (109-05) distingue.
var (
	ErrNaoInstalado    = errors.New("módulo não instalado")
	ErrNaoAutorizado   = errors.New("módulo ainda não autorizado")
	ErrHashDivergente  = errors.New("hash diferente do registrado; remova, instale e autorize de novo")
	ErrArquivoInseguro = errors.New("arquivo do módulo não é regular")
)

// Raiz é a pasta modulos do usuário: <os.UserConfigDir>/forge-sdd/modulos. Sempre absoluta.
type Raiz string

// RaizPadrao resolve a pasta do usuário. Nunca olha PATH nem a pasta do projeto (RN-4).
func RaizPadrao() (Raiz, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("pasta de configuração do usuário: %w", err)
	}
	return Raiz(filepath.Join(base, "forge-sdd", "modulos")), nil
}

// Entrada é o que se confia de uma versão instalada.
type Entrada struct {
	HashBinario   string `json:"hash_binario"`
	HashManifesto string `json:"hash_manifesto"`
	Autorizado    bool   `json:"autorizado"`
	AutorizadoEm  string `json:"autorizado_em,omitempty"`
}

type registro struct {
	Schema  int                           `json:"schema"`
	Modulos map[string]map[string]Entrada `json:"modulos"`
}

func (r Raiz) arquivoConfianca() string { return filepath.Join(string(r), nomeConfianca) }

func (r Raiz) validar() error {
	if !filepath.IsAbs(string(r)) {
		return fmt.Errorf("pasta de módulos %q deve ser caminho absoluto (SEG-01)", string(r))
	}
	return nil
}

// ler devolve o registro; arquivo ausente é registro vazio. Arquivo ilegível é erro: confiança
// que não dá para ler nunca vira "tudo autorizado".
func (r Raiz) ler() (registro, error) {
	reg := registro{Schema: schemaConfianca, Modulos: map[string]map[string]Entrada{}}
	_, err := os.Lstat(r.arquivoConfianca())
	if errors.Is(err, os.ErrNotExist) {
		return reg, nil
	}
	data, err := lerRegular(r.arquivoConfianca(), maxConfianca)
	if err != nil {
		return reg, err
	}
	if err := json.Unmarshal(data, &reg); err != nil {
		return reg, fmt.Errorf("%s ilegível: %w", nomeConfianca, err)
	}
	if reg.Modulos == nil {
		reg.Modulos = map[string]map[string]Entrada{}
	}
	return reg, nil
}

func (r Raiz) gravar(reg registro) error {
	reg.Schema = schemaConfianca
	data, err := json.MarshalIndent(reg, "", "  ")
	if err != nil {
		return err
	}
	return atomico.GravarArquivo(r.arquivoConfianca(), append(data, '\n'), 0o600)
}

func hashHex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// Item é uma linha de Listar.
type Item struct {
	Nome, Versao string
	Entrada
}

// Listar devolve os módulos registrados, por nome e versão crescente. Pasta ausente é lista vazia.
func Listar(r Raiz) ([]Item, error) {
	if err := r.validar(); err != nil {
		return nil, err
	}
	reg, err := r.ler()
	if err != nil {
		return nil, err
	}
	var itens []Item
	for nome, versoes := range reg.Modulos {
		for v, e := range versoes {
			itens = append(itens, Item{Nome: nome, Versao: v, Entrada: e})
		}
	}
	sort.Slice(itens, func(i, j int) bool {
		if itens[i].Nome != itens[j].Nome {
			return itens[i].Nome < itens[j].Nome
		}
		if c := config.CompareVersions(itens[i].Versao, itens[j].Versao); c != 0 {
			return c < 0
		}
		return itens[i].Versao < itens[j].Versao
	})
	return itens, nil
}

// Instalado é um módulo conferido e autorizado, pronto para a 109-05 executar.
type Instalado struct {
	Manifesto Manifesto
	Dir       string // pasta da versão
	Binario   string // caminho absoluto do binário
}

// pastaVersao valida nome e versão e devolve a pasta da versão (SEG-01).
func (r Raiz) pastaVersao(nome, versao string) (string, error) {
	if err := r.validar(); err != nil {
		return "", err
	}
	if !nomeValido.MatchString(nome) {
		return "", fmt.Errorf("nome %q inválido (SEG-01)", nome)
	}
	if !versaoValida.MatchString(versao) {
		return "", fmt.Errorf("versão %q inválida (SEG-01)", versao)
	}
	return filepath.Join(string(r), nome, versao), nil
}

// semLink confere que a raiz e cada componente existente até a pasta da versão são pastas de
// verdade, não links (um link para fora faria a gravação ou a remoção sair da pasta do módulo).
func (r Raiz) semLink(nome, versao string) error {
	for _, p := range []string{string(r), filepath.Join(string(r), nome), filepath.Join(string(r), nome, versao)} {
		info, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("%s não é uma pasta ou é link simbólico (SEG-01)", p)
		}
	}
	return nil
}

// hashRegular calcula o sha256 do arquivo por stream, sem carregá-lo na memória (até 512 MiB por
// --help seria caro). Recusa o que não é arquivo regular ou passa de max.
func hashRegular(caminho string, max int64) (string, error) {
	info, err := os.Lstat(caminho)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s: %w", caminho, ErrArquivoInseguro)
	}
	if info.Size() > max {
		return "", fmt.Errorf("%s maior que o limite de %d bytes", caminho, max)
	}
	f, err := os.Open(caminho)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h, err := hashLeitor(f, max)
	if err != nil {
		return "", fmt.Errorf("%s: %w", caminho, err)
	}
	return h, nil
}

// hashLeitor calcula o sha256 de r e recusa o que passa de max: o arquivo pode crescer entre o
// Lstat e a leitura.
func hashLeitor(r io.Reader, max int64) (string, error) {
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(r, max+1))
	if err != nil {
		return "", err
	}
	if n > max {
		return "", fmt.Errorf("maior que o limite de %d bytes", max)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func lerRegular(caminho string, max int64) ([]byte, error) {
	info, err := os.Lstat(caminho)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", caminho, ErrArquivoInseguro)
	}
	if info.Size() > max {
		return nil, fmt.Errorf("%s maior que o limite de %d bytes", caminho, max)
	}
	return os.ReadFile(caminho)
}

// conferir relê manifesto e binário do disco e compara com o registro. Não exige autorização.
func (r Raiz) conferir(nome, versao string) (Instalado, Entrada, registro, error) {
	var zero Instalado
	dir, err := r.pastaVersao(nome, versao)
	if err != nil {
		return zero, Entrada{}, registro{}, err
	}
	reg, err := r.ler()
	if err != nil {
		return zero, Entrada{}, reg, err
	}
	ent, ok := reg.Modulos[nome][versao]
	if !ok {
		return zero, Entrada{}, reg, fmt.Errorf("%w: %s %s", ErrNaoInstalado, nome, versao)
	}
	if err := r.semLink(nome, versao); err != nil {
		return zero, ent, reg, err
	}
	dadosM, err := lerRegular(filepath.Join(dir, NomeManifesto), maxManifesto)
	if err != nil {
		return zero, ent, reg, err
	}
	if hashHex(dadosM) != ent.HashManifesto {
		return zero, ent, reg, fmt.Errorf("manifesto de %s %s: %w", nome, versao, ErrHashDivergente)
	}
	m, err := ParseManifesto(dadosM)
	if err != nil {
		return zero, ent, reg, err
	}
	if m.Nome != nome || m.Versao != versao {
		return zero, ent, reg, fmt.Errorf("%w: manifesto declara %s %s, não %s %s", ErrManifesto, m.Nome, m.Versao, nome, versao)
	}
	bin := filepath.Join(dir, m.Binario)
	hashB, err := hashRegular(bin, maxBinario)
	if err != nil {
		return zero, ent, reg, err
	}
	if hashB != ent.HashBinario {
		return zero, ent, reg, fmt.Errorf("binário de %s %s: %w", nome, versao, ErrHashDivergente)
	}
	return Instalado{Manifesto: m, Dir: dir, Binario: bin}, ent, reg, nil
}

// Verificar é o que a execução chama antes de rodar o módulo: instalado, hashes conferidos de
// novo no disco e autorizado para esta versão. Qualquer falha é recusa.
func Verificar(r Raiz, nome, versao string) (Instalado, error) {
	inst, ent, _, err := r.conferir(nome, versao)
	if err != nil {
		return Instalado{}, err
	}
	if !ent.Autorizado {
		return Instalado{}, fmt.Errorf("%w: %s %s", ErrNaoAutorizado, nome, versao)
	}
	return inst, nil
}

func agora() string { return time.Now().UTC().Format(time.RFC3339) }
