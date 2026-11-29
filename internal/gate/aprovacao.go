package gate

import (
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/forge-sdd/cli/internal/layout"
)

// Leitura da Aprovação da spec no status.md da iniciativa (feat-106-22b, ADR-0033): casa única,
// usada pelo portão (P-26) e pelo pipeline. A linha antiga `Gate 1: ...` continua sendo lida em
// iniciativas e projetos existentes. A escrita do marcador fica em internal/pipeline.

// Partes do gate1LinhaRe.
const (
	gate1Rotulo = `(?:Aprovação da spec|Gate 1):`
	gate1Valor  = `(aprovada|aprovado|ajustar|pendente)`
	gate1Data   = `(?:\d{2}/\d{2}/\d{4}|\d{4}-\d{2}-\d{2})`
	// gate1Sufixo abre o texto livre depois do valor: separador de frase, `pelo`/`pela`,
	// `por <quem>`, ou a data logo depois, com ou sem hífen ou meia-risca entre espaços.
	gate1Sufixo = `\s*(?:\(|—|:|,|\.|em\b)+|\s+pel[oa](?:\s|$)` +
		`|[ \t]+(?:por[ \t]+\S|(?:[-–][ \t]+)?` + gate1Data + `(?:[\s(—:,.]|\*\*|$))`
)

// gate1LinhaRe casa a linha do marcador, com ou sem negrito em volta do rótulo, pelo nome
// novo (Aprovação da spec) ou pelo antigo (Gate 1). `aprovada` e `aprovado` valem igual.
// Depois do valor só entram os sufixos acima: sem isso, "aprovado-sim-por-favor" passaria
// pela fronteira \b e viraria aprovação — exatamente o que o portão precisa impedir. O texto
// depois do sufixo é aceito, porque o marcador real carrega data e autor. A linha também vale
// com negrito em volta dela toda (`**Gate 1: aprovado**`). Os quatro valores aceitam as mesmas
// escritas: como vale a primeira linha reconhecida, um ajuste ignorado deixaria uma aprovação
// abaixo dele liberar o Builder. Espaço e CR no fim da linha (status.md gravado no Windows)
// não mudam o valor.
//
// Grupos: o valor está em um só dos dois (linha comum, linha toda em negrito).
var gate1LinhaRe = regexp.MustCompile(`(?im)^\s*(?:` +
	`(?:\*\*)?` + gate1Rotulo + `(?:\*\*)?\s*` + gate1Valor + `(?:(?:` + gate1Sufixo + `).*)?` +
	`|\*\*` + gate1Rotulo + `\s*` + gate1Valor + `\*\*(?:[\s(—:,.].*)?` +
	`)[ \t\r]*$`)

// EstadoDoGate1 diz em que ponto a Aprovação da spec está, lida do status.md.
type EstadoDoGate1 struct {
	// Marcador é o valor normalizado (`aprovado`, `ajustar`, `pendente`) ou vazio.
	Marcador string
	// Encontrado diz se a linha existe.
	Encontrado bool
	// ModoSemHumano diz se a resposta veio automática (modo sem humano).
	ModoSemHumano bool
}

// Aprovado diz se a Aprovação da spec libera o Builder.
func (e EstadoDoGate1) Aprovado() bool { return e.Encontrado && e.Marcador == "aprovado" }

// LeGate1DoStatus lê o marcador do texto do status.md. Entrada externa é dado não confiável;
// o regex só reconhece os três valores, então lixo não vira aprovação.
func LeGate1DoStatus(texto string) EstadoDoGate1 {
	m := gate1LinhaRe.FindStringSubmatch(texto)
	if m == nil {
		return EstadoDoGate1{}
	}
	modoSemHumano := regexp.MustCompile(`(?im)^\s*(?:\*\*)?Modo:(?:\*\*)?\s*sem-humano\b`).MatchString(texto)
	marcador := strings.ToLower(m[1] + m[2])
	if marcador == "aprovada" {
		marcador = "aprovado"
	}
	return EstadoDoGate1{Marcador: marcador, Encontrado: true, ModoSemHumano: modoSemHumano}
}

// maxStatusBytes limita a leitura do status.md (dado não confiável, SEG-02).
const maxStatusBytes = 64 << 10

// AprovacaoMarcada diz se o status.md da iniciativa traz a Aprovação da spec (linha nova ou o
// `Gate 1: aprovado` antigo), pela mesma leitura de LeGate1DoStatus. Link simbólico,
// arquivo ausente ou id inválido valem como "não aprovado".
func AprovacaoMarcada(dir, iniciativa string) bool {
	path, err := layout.InitiativeStatus(dir, iniciativa)
	if err != nil || !arquivoRegular(path) {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxStatusBytes))
	return err == nil && LeGate1DoStatus(string(data)).Aprovado()
}

// EhLinhaDaAprovacao diz se a linha é um marcador reconhecido da Aprovação da spec, para a
// gravação substituir exatamente o que a leitura reconhece.
func EhLinhaDaAprovacao(linha string) bool { return gate1LinhaRe.MatchString(linha) }

// arquivoRegular diz se o caminho é um arquivo comum; link simbólico não conta (SEG-02).
func arquivoRegular(path string) bool {
	fi, err := os.Lstat(path)
	return err == nil && fi.Mode().IsRegular()
}
