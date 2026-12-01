package guia

import (
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/config"
)

// Link é o endereço do guia de atualização; cobre a seção "Em toda atualização", que o
// forge update não imprime.
const Link = "https://github.com/nathanramorim/forge-sdd/blob/main/docs/atualizar.md"

// Intervalo devolve, da mais antiga para a mais nova, as seções de versão V do guia com
// anterior < V <= nova (comparação X.Y.Z de config.CompareVersions, sem o sufixo), e se o link
// do guia deve ser mostrado. Intervalo vazio (mesma versão, downgrade, só troca de sufixo):
// nenhuma seção e link false. Versão desconhecida (anterior ou nova vazia, "dev" ou fora do
// formato X.Y.Z[-sufixo]; ou nova acima da maior seção do guia): link true, com as seções
// conhecidas do intervalo, se houver.
func Intervalo(texto, anterior, nova string) (secoes []Secao, link bool) {
	anterior, nova = normalizar(anterior), normalizar(nova)
	if !versaoRe.MatchString(anterior) || !versaoRe.MatchString(nova) {
		return nil, true
	}
	if config.CompareVersions(anterior, nova) >= 0 {
		return nil, false
	}
	maior := ""
	for _, s := range Secoes(texto) {
		if s.Versao == "" {
			continue
		}
		if maior == "" || config.CompareVersions(s.Versao, maior) > 0 {
			maior = s.Versao
		}
		if config.CompareVersions(anterior, s.Versao) < 0 && config.CompareVersions(s.Versao, nova) <= 0 {
			secoes = append(secoes, s)
		}
	}
	sort.SliceStable(secoes, func(i, j int) bool {
		return config.CompareVersions(secoes[i].Versao, secoes[j].Versao) < 0
	})
	acima := maior == "" || config.CompareVersions(nova, maior) > 0
	return secoes, len(secoes) > 0 || acima
}

func normalizar(v string) string {
	return strings.TrimPrefix(strings.TrimSpace(v), "v")
}
