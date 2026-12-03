package harness

import (
	"strings"
	"testing"
)

func TestAmpliacaoNoResultadoEnoParecer(t *testing.T) {
	ok := `{"task_id":"t","branch":"b","commit":"c","arquivos_alterados":[],"criterio_atendido":true,"ampliacao":{"tipo":"comando_novo","evidencia":"flag nova"},"precisa_do_dono":true}`
	r, err := DecodeResultadoBuild([]byte(ok))
	if err != nil || r.Ampliacao == nil || !r.PrecisaDoDono || r.Ampliacao.Tipo != AmpliacaoComandoNovo {
		t.Fatalf("resultado válido recusado: %v %+v", err, r)
	}
	ruins := map[string]string{
		"tipo desconhecido": `{"task_id":"t","branch":"b","commit":"c","ampliacao":{"tipo":"x","evidencia":"e"}}`,
		"sem evidência":     `{"task_id":"t","branch":"b","commit":"c","ampliacao":{"tipo":"comando_novo","evidencia":"  "}}`,
		"evidência grande":  `{"task_id":"t","branch":"b","commit":"c","ampliacao":{"tipo":"comando_novo","evidencia":"` + strings.Repeat("a", 301) + `"}}`,
		"campo extra":       `{"task_id":"t","branch":"b","commit":"c","ampliacao":{"tipo":"comando_novo","evidencia":"e","aprovada":true}}`,
		"raiz com extra":    `{"task_id":"t","branch":"b","commit":"c","aprovada":true}`,
	}
	for nome, js := range ruins {
		if _, err := DecodeResultadoBuild([]byte(js)); err == nil {
			t.Errorf("%s: o resultado deveria ser recusado", nome)
		}
	}
	p := `{"veredito":"duvida","achados":[{"classificacao":"duvida"}],"resumo":"r","ampliacao":{"tipo":"adr_nao_prevista","evidencia":"e"},"precisa_do_dono":true}`
	v, err := DecodeParecer([]byte(p))
	if err != nil || v.Ampliacao == nil || !v.PrecisaDoDono {
		t.Fatalf("parecer válido recusado: %v", err)
	}
	if _, err := DecodeParecer([]byte(strings.Replace(p, "adr_nao_prevista", "outro", 1))); err == nil {
		t.Error("parecer com tipo desconhecido deveria ser recusado")
	}
	if err := ValidarAmpliacao("t", nil); err != nil {
		t.Errorf("nada declarado é válido: %v", err)
	}
}
