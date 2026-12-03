package harness

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Valores aceitos em Parecer.Veredito e Retorno.Classificacao.
const (
	VereditoConforme = "conforme"
	VereditoViolacao = "violacao"
	VereditoDuvida   = "duvida"
)

// Parecer é a passagem Reviewer -> Go: o veredito semântico da Governança (Camada B).
type Parecer struct {
	Veredito       string          `json:"veredito"`
	Achados        []Retorno       `json:"achados"`
	CandidateSkill *CandidateSkill `json:"candidate_skill,omitempty"`
	Resumo         string          `json:"resumo"`
	// Ampliacao e PrecisaDoDono (feat-126-09): o Reviewer declara; o Go confere e para a esteira.
	Ampliacao     *Ampliacao `json:"ampliacao,omitempty"`
	PrecisaDoDono bool       `json:"precisa_do_dono,omitempty"`
	// Proveniência (106, task 1.1): quem grava é o Go, a partir do HEAD da branch, nunca o agente.
	HeadSHA string `json:"head_sha,omitempty"`
	Ponto   string `json:"ponto,omitempty"`
	Modo    string `json:"modo,omitempty"`
	Feature string `json:"feature,omitempty"`
}

// Pontos de revisão aceitos em Parecer.Ponto.
const (
	PontoSpec    = "spec"
	PontoEntrega = "entrega"
)

var reSHA = regexp.MustCompile(`^[0-9a-f]{7,64}$`)

// ComProveniencia devolve o parecer carimbado com o commit revisado, o ponto, o modo e a feature.
// Sem SHA válido ou com ponto fora do enum, recusa: veredito sem SHA não vale.
func (v Parecer) ComProveniencia(sha, ponto, modo, feature string) (Parecer, error) {
	v.HeadSHA, v.Ponto, v.Feature = strings.ToLower(strings.TrimSpace(sha)), ponto, feature
	if strings.TrimSpace(v.Modo) == "" {
		v.Modo = modo
	}
	if err := ValidarProveniencia(v); err != nil {
		return Parecer{}, err
	}
	return v, nil
}

// ValidarProveniencia exige head_sha hexadecimal e ponto spec ou entrega.
func ValidarProveniencia(v Parecer) error {
	if !reSHA.MatchString(v.HeadSHA) {
		return fmt.Errorf("contrato %s: veredito sem head_sha válido (recebido %q): recusado", ContratoParecer, v.HeadSHA)
	}
	if v.Ponto != PontoSpec && v.Ponto != PontoEntrega {
		return fmt.Errorf("contrato %s: ponto inválido %q: deve ser %q ou %q", ContratoParecer, v.Ponto, PontoSpec, PontoEntrega)
	}
	return nil
}

// Retorno é um achado individual do Parecer, devolvido ao Builder.
type Retorno struct {
	Verificacao    string `json:"verificacao"`
	Regra          string `json:"regra"`
	RegraDescricao string `json:"regra_descricao,omitempty"`
	Classificacao  string `json:"classificacao"`
	Severidade     string `json:"severidade"`
	Arquivo        string `json:"arquivo"`
	Linha          int    `json:"linha"`
	Evidencia      string `json:"evidencia"`
	Explicacao     string `json:"explicacao"`
	Correcao       string `json:"correcao"`
	// Padrao é a classe do achado (fix-106-41): com a regra, forma a assinatura "<regra>/<padrao>".
	// Opcional; achado sem padrao continua válido, mas não conta para repetição.
	Padrao string `json:"padrao,omitempty"`
}

var rePadrao = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+){0,5}$`)

// TamanhoMaxPadrao é o limite do slug do campo padrao.
const TamanhoMaxPadrao = 48

// ValidarPadrao aceita só o slug ^[a-z0-9]+(-[a-z0-9]+){0,5}$ com até 48 caracteres: sem "/",
// "..", maiúscula nem espaço, porque ele vai para a marca da lição (SEG-01).
func ValidarPadrao(p string) error {
	if len(p) > TamanhoMaxPadrao || !rePadrao.MatchString(p) {
		return fmt.Errorf("padrao inválido %q: use um slug de até %d caracteres entre a-z, 0-9 e hífen (ex.: pr-fora-do-template)", p, TamanhoMaxPadrao)
	}
	return nil
}

// CandidateSkill é uma proposta de auto-skill identificada durante a revisão.
type CandidateSkill struct {
	Name         string `json:"name"`
	Reason       string `json:"reason"`
	ProposedPath string `json:"proposed_path"`
}

// ValidateParecer valida as regras semânticas do Parecer.
func ValidateParecer(v Parecer) error {
	switch v.Veredito {
	case VereditoConforme, VereditoViolacao, VereditoDuvida:
	default:
		return fmt.Errorf("contrato %s: veredito inválido %q: deve ser %q, %q ou %q", ContratoParecer, v.Veredito, VereditoConforme, VereditoViolacao, VereditoDuvida)
	}
	if strings.TrimSpace(v.Resumo) == "" {
		return campoVazio(ContratoParecer, "resumo")
	}
	for idx, f := range v.Achados {
		if err := validateRetorno(idx, f); err != nil {
			return err
		}
	}
	if err := ValidarAmpliacao(ContratoParecer, v.Ampliacao); err != nil {
		return err
	}
	if v.CandidateSkill != nil {
		c := v.CandidateSkill
		if strings.TrimSpace(c.Name) == "" || strings.TrimSpace(c.Reason) == "" || strings.TrimSpace(c.ProposedPath) == "" {
			return fmt.Errorf("contrato %s: candidate_skill incompleta: 'name', 'reason' e 'proposed_path' são obrigatórios quando presente", ContratoParecer)
		}
	}
	return nil
}

func validateRetorno(idx int, f Retorno) error {
	switch f.Classificacao {
	case VereditoViolacao, VereditoDuvida:
	default:
		return fmt.Errorf("contrato %s: achado[%d]: classificacao inválida %q (esperado %q ou %q)", ContratoParecer, idx, f.Classificacao, VereditoViolacao, VereditoDuvida)
	}
	if f.Classificacao != VereditoViolacao {
		return nil
	}
	if strings.TrimSpace(f.Regra) == "" {
		return fmt.Errorf("contrato %s: achado[%d]: violação sem 'regra' preenchida", ContratoParecer, idx)
	}
	if strings.TrimSpace(f.Arquivo) == "" {
		return fmt.Errorf("contrato %s: achado[%d]: violação sem 'arquivo' preenchido", ContratoParecer, idx)
	}
	if f.Linha <= 0 {
		return fmt.Errorf("contrato %s: achado[%d]: violação exige 'linha' > 0 (recebido %d)", ContratoParecer, idx, f.Linha)
	}
	if strings.TrimSpace(f.Evidencia) == "" {
		return fmt.Errorf("contrato %s: achado[%d]: violação sem 'evidencia' explícita (violação sem evidência é inválida)", ContratoParecer, idx)
	}
	return nil
}

// ValidarGravacao soma ao contrato as regras de quem grava um parecer (pipeline e registro manual):
// dúvida e violação exigem achado, e conforme não traz violação. Fica fora de DecodeParecer para
// que registros antigos continuem lidos.
func ValidarGravacao(v Parecer) error {
	if err := ValidateParecer(v); err != nil {
		return err
	}
	violacoes := 0
	for idx, f := range v.Achados {
		if f.Padrao != "" {
			if err := ValidarPadrao(f.Padrao); err != nil {
				return fmt.Errorf("contrato %s: achado[%d]: %w", ContratoParecer, idx, err)
			}
			if strings.TrimSpace(f.Regra) == "" {
				return fmt.Errorf("contrato %s: achado[%d]: padrao exige 'regra' preenchida (a assinatura é <regra>/<padrao>)", ContratoParecer, idx)
			}
		}
		if f.Classificacao == VereditoViolacao {
			violacoes++
		}
	}
	switch v.Veredito {
	case VereditoConforme:
		if violacoes > 0 {
			return errors.New("veredito conforme não pode trazer achado classificado como violacao")
		}
	case VereditoViolacao:
		if violacoes == 0 {
			return errors.New("veredito violacao exige ao menos um achado classificado como violacao")
		}
	default:
		if len(v.Achados) == 0 {
			return fmt.Errorf("veredito %s exige ao menos um achado", v.Veredito)
		}
	}
	return nil
}

// ParecerMinimo é tudo o que a consulta de violações lê de um registro gravado.
type ParecerMinimo struct {
	Veredito string
	HeadSHA  string // em minúsculas e sem espaços; vazio quando ausente ou inválido
}

// DoCommit compara como o pr_guard: um dos SHAs é prefixo do outro, com 7 caracteres ou mais.
func (p ParecerMinimo) DoCommit(head string) bool {
	return p.HeadSHA != "" && head != "" && (strings.HasPrefix(head, p.HeadSHA) || strings.HasPrefix(p.HeadSHA, head))
}

// LerObjeto exige que data seja um único objeto JSON; as chaves são comparadas literalmente.
func LerObjeto(data []byte) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	var m map[string]json.RawMessage
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("não é um objeto JSON: %w", err)
	}
	if m == nil {
		return nil, errors.New("não é um objeto JSON: null")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("não é um único objeto JSON: há conteúdo extra")
	}
	return m, nil
}

// LerParecerMinimo lê só veredito e head_sha, ignorando o resto: registros antigos têm campos
// que DecodeParecer recusa. null conta como ausente; tipo errado é erro.
func LerParecerMinimo(campos map[string]json.RawMessage) (ParecerMinimo, error) {
	var p ParecerMinimo
	for nome, destino := range map[string]*string{"veredito": &p.Veredito, "head_sha": &p.HeadSHA} {
		if raw, ok := campos[nome]; ok {
			if err := json.Unmarshal(raw, destino); err != nil {
				return ParecerMinimo{}, fmt.Errorf("%s com tipo errado", nome)
			}
		}
	}
	if p.HeadSHA = strings.ToLower(strings.TrimSpace(p.HeadSHA)); !reSHA.MatchString(p.HeadSHA) {
		p.HeadSHA = ""
	}
	return p, nil
}

// DecodeParecerSchema lê o Parecer estritamente, sem as regras semânticas.
func DecodeParecerSchema(data []byte) (Parecer, error) {
	var v Parecer
	if err := decodeStrict(ContratoParecer, data, &v); err != nil {
		return Parecer{}, err
	}
	if v.Achados == nil {
		v.Achados = []Retorno{}
	}
	return v, nil
}

// DecodeParecer lê estritamente e valida o Parecer.
func DecodeParecer(data []byte) (Parecer, error) {
	v, err := DecodeParecerSchema(data)
	if err != nil {
		return Parecer{}, err
	}
	if err := ValidateParecer(v); err != nil {
		return Parecer{}, err
	}
	return v, nil
}
