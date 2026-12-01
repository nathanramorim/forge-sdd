package queue

import (
	"strings"

	"github.com/forge-sdd/cli/internal/licoes"
)

// registrarLicoes grava, depois de o parecer estar publicado, a lição de cada achado repetido em
// outra feature (fix-106-41a). O parecer já valeu: a falha na lição vira aviso, não erro.
func registrarLicoes(dir, feature, arquivo string, v Verdict, res *Registro) {
	linhas, err := licoes.RegistrarRepeticoes(dir, feature, arquivo, v.Achados)
	res.Licoes = linhas
	if err != nil {
		res.Avisos = append(res.Avisos, err.Error())
	}
}

// featureDoRegistro é a feature carimbada (com --head) ou, sem ela, a task da fila.
func featureDoRegistro(v Verdict, taskID string) string {
	if f := strings.TrimSpace(v.Feature); f != "" {
		return f
	}
	return taskID
}
