package harness

import (
	"fmt"
	"strings"
)

// Tipos de ampliação de escopo (ADR-0035 D-6, feat-126-09). O Go detecta todos menos
// `comando_novo`, que depende do julgamento do Builder ou do Reviewer: eles o declaram.
const (
	AmpliacaoTaskForaDoPlano   = "task_fora_do_plano"
	AmpliacaoDependenciaNova   = "dependencia_nova"
	AmpliacaoCriterioAlterado  = "criterio_alterado"
	AmpliacaoADRNaoPrevista    = "adr_nao_prevista"
	AmpliacaoConstituicaoAlter = "constituicao_nao_prevista"
	AmpliacaoComandoNovo       = "comando_novo"

	maxEvidenciaDaAmpliacao = 300
)

// Ampliacao é a declaração de que a entrega amplia o escopo aprovado. É dado: o Go confere e decide
// (`FLX-08`); declarar não aprova nada.
type Ampliacao struct {
	Tipo      string `json:"tipo"`
	Evidencia string `json:"evidencia"`
}

// TipoDeAmpliacaoValido diz se o tipo está no enum fechado.
func TipoDeAmpliacaoValido(t string) bool {
	switch t {
	case AmpliacaoTaskForaDoPlano, AmpliacaoDependenciaNova, AmpliacaoCriterioAlterado,
		AmpliacaoADRNaoPrevista, AmpliacaoConstituicaoAlter, AmpliacaoComandoNovo:
		return true
	}
	return false
}

// ValidarAmpliacao recusa tipo fora do enum e evidência vazia ou grande demais. Nil é válido
// (nada declarado).
func ValidarAmpliacao(contrato string, a *Ampliacao) error {
	if a == nil {
		return nil
	}
	if !TipoDeAmpliacaoValido(a.Tipo) {
		return fmt.Errorf("contrato %s: ampliacao.tipo %q desconhecido", contrato, a.Tipo)
	}
	if strings.TrimSpace(a.Evidencia) == "" {
		return fmt.Errorf("contrato %s: ampliacao.evidencia vazia", contrato)
	}
	if len(a.Evidencia) > maxEvidenciaDaAmpliacao {
		return fmt.Errorf("contrato %s: ampliacao.evidencia passa de %d bytes", contrato, maxEvidenciaDaAmpliacao)
	}
	return nil
}
