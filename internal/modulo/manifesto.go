// Package modulo é a fronteira de segurança dos módulos externos (ADR-0038): lê o manifesto,
// instala um módulo a partir de um arquivo conferido por sha256, guarda a confiança por versão
// na pasta do usuário, remove e, só depois de conferir tudo de novo, executa (executar.go).
//
// Contrato estável para as features seguintes (109-04, 05):
//   - Manifesto, ContratoAtual e ParseManifesto descrevem o modulo.json;
//   - Raiz é a pasta <UserConfigDir>/forge-sdd/modulos, sempre injetada (TST-04);
//   - Verificar devolve o módulo pronto para executar: instalado, hashes conferidos de novo
//     no disco e autorizado para aquela versão;
//   - Ativos lista o que o forge pode oferecer e Executar roda um módulo ativo (ADR-0038 D-2, D-5, D-6).
package modulo

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// ContratoAtual é a versão do contrato que este forge fala (constante única, DUP-04).
const ContratoAtual = 1

// NomeManifesto é o arquivo do manifesto ao lado do binário.
const NomeManifesto = "modulo.json"

const (
	maxManifesto = 64 << 10
	maxTexto     = 200
	maxLista     = 64
)

var (
	versaoValida = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$`)

	nomeValido    = nomeSeguro{regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)}
	binarioValido = nomeSeguro{regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)}

	// reservadoWindows são os nomes de dispositivo do Windows: "con", "nul.txt" ou "COM1.exe"
	// abrem o dispositivo, não um arquivo, e o .goreleaser.yaml publica Windows.
	reservadoWindows = regexp.MustCompile(`^(con|prn|aux|nul|com[1-9]|lpt[1-9])$`)
)

// nomeSeguro é um padrão de nome que também recusa nome reservado do Windows e ponto final
// (o Windows apaga o ponto final, então "a." e "a" seriam o mesmo arquivo).
type nomeSeguro struct{ re *regexp.Regexp }

// MatchString diz se o nome é aceito pelo padrão e não é reservado no Windows.
func (n nomeSeguro) MatchString(s string) bool {
	if !n.re.MatchString(s) || strings.HasSuffix(s, ".") {
		return false
	}
	base, _, _ := strings.Cut(s, ".")
	return !reservadoWindows.MatchString(strings.ToLower(base))
}

// ErrManifesto é o erro-base de um manifesto inválido; ErrContrato, o de contrato fora da faixa.
var (
	ErrManifesto = errors.New("manifesto inválido")
	ErrContrato  = errors.New("contrato incompatível")
)

// Faixa é a faixa de contratos que o módulo aceita.
type Faixa struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// Manifesto é o modulo.json (contrato v1, só aditivo: campo desconhecido é ignorado).
type Manifesto struct {
	Contrato    Faixa    `json:"contrato"`
	Nome        string   `json:"nome"`
	Versao      string   `json:"versao"`
	Binario     string   `json:"binario"`
	Comandos    []string `json:"comandos,omitempty"`
	Eventos     []string `json:"eventos,omitempty"`
	Capacidades []string `json:"capacidades,omitempty"`
	Permissoes  []string `json:"permissoes,omitempty"`
}

// ParseManifesto lê e valida o manifesto sem executar nada (SEG-01).
func ParseManifesto(data []byte) (Manifesto, error) {
	var m Manifesto
	if len(data) > maxManifesto {
		return m, fmt.Errorf("%w: maior que %d bytes", ErrManifesto, maxManifesto)
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifesto{}, fmt.Errorf("%w: %v", ErrManifesto, err)
	}
	if err := m.Validar(); err != nil {
		return Manifesto{}, err
	}
	return m, nil
}

// Validar confere campos, nome do binário e a faixa do contrato. contrato.max ausente vale min.
func (m *Manifesto) Validar() error {
	if m.Contrato.Min < 1 {
		return fmt.Errorf("%w: contrato.min ausente ou menor que 1", ErrManifesto)
	}
	if m.Contrato.Max == 0 {
		m.Contrato.Max = m.Contrato.Min
	}
	if m.Contrato.Max < m.Contrato.Min {
		return fmt.Errorf("%w: contrato.max menor que contrato.min", ErrManifesto)
	}
	if !nomeValido.MatchString(m.Nome) {
		return fmt.Errorf("%w: nome %q inválido", ErrManifesto, m.Nome)
	}
	if !versaoValida.MatchString(m.Versao) {
		return fmt.Errorf("%w: versão %q inválida", ErrManifesto, m.Versao)
	}
	if !binarioValido.MatchString(m.Binario) || strings.EqualFold(m.Binario, NomeManifesto) {
		return fmt.Errorf("%w: binário %q deve ser só um nome de arquivo", ErrManifesto, m.Binario)
	}
	for _, lista := range [][]string{m.Comandos, m.Eventos, m.Capacidades, m.Permissoes} {
		if len(lista) > maxLista {
			return fmt.Errorf("%w: lista com mais de %d itens", ErrManifesto, maxLista)
		}
		for _, s := range lista {
			if err := textoSeguro(s); err != nil {
				return err
			}
		}
	}
	if ContratoAtual < m.Contrato.Min || ContratoAtual > m.Contrato.Max {
		n := m.Contrato.Min
		if ContratoAtual > m.Contrato.Max {
			n = m.Contrato.Max
		}
		return fmt.Errorf("%w: o módulo %s exige o contrato %d; este forge fala o contrato %d",
			ErrContrato, m.Nome, n, ContratoAtual)
	}
	return nil
}

// textoSeguro recusa texto longo ou com caractere de controle: ele é mostrado no menu de
// autorização e não pode redesenhar o terminal (SEG-08).
func textoSeguro(s string) error {
	if len(s) == 0 || len(s) > maxTexto {
		return fmt.Errorf("%w: item de lista vazio ou maior que %d bytes", ErrManifesto, maxTexto)
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return fmt.Errorf("%w: caractere de controle em item de lista", ErrManifesto)
		}
	}
	return nil
}
