package survey

import (
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func telasDoAssistente(t *testing.T, cfg *config.Config) (nomes []string, telas []string) {
	t.Helper()
	for _, p := range paginas(cfg, "") {
		require.NotNil(t, p.campo, "a página %s precisa de um campo", p.nome)
		nomes = append(nomes, p.nome)
		telas = append(telas, p.campo.View())
	}
	return nomes, telas
}

func TestAssistenteUmaPerguntaPorPagina(t *testing.T) {
	cfg := config.Defaults()
	nomes, telas := telasDoAssistente(t, &cfg)
	assert.Equal(t, []string{"boas-vindas", "nome", "linguagem", "assistente"}, nomes)

	perguntas := []string{"Bem-vindo ao forge", "nome do projeto", "linguagem principal", "assistente de IA"}
	for i, tela := range telas {
		assert.Contains(t, tela, perguntas[i], "página %s", nomes[i])
		for j, outra := range perguntas {
			if j != i {
				assert.NotContains(t, tela, outra, "a página %s só tem a própria pergunta", nomes[i])
			}
		}
	}
	assert.Contains(t, telas[0], "Shift+Tab volta", "a boas-vindas ensina a voltar")
	assert.Contains(t, telas[0], "resumo antes de gravar", "a boas-vindas promete o resumo")
}

func TestLogoSomeSemTTYENoColor(t *testing.T) {
	assert.Empty(t, Logo(Tela{Largura: 120, TTY: false}), "sem TTY a logo não sai")
	assert.Empty(t, Logo(Tela{Largura: 120, TTY: true, JSON: true}), "com --json a logo não sai")

	cheia := Logo(Tela{Largura: 60, TTY: true, SemCor: true})
	assert.Equal(t, logoCheia, cheia, "com 60 colunas a logo é cheia")
	assert.NotContains(t, cheia, "\x1b", "NO_COLOR tira a cor")
	for _, l := range strings.Split(cheia, "\n") {
		assert.LessOrEqual(t, len([]rune(l)), larguraMinimaLogo, "a logo cabe em 60 colunas")
	}

	assert.Equal(t, "forge", Logo(Tela{Largura: 59, TTY: true, SemCor: true}), "abaixo de 60 colunas sai só forge")
	assert.Equal(t, "forge", Logo(Tela{Largura: 0, TTY: true, SemCor: true}), "largura desconhecida sai só forge")

	colorida := Logo(Tela{Largura: 80, TTY: true})
	assert.Contains(t, colorida, "\x1b[", "sem NO_COLOR a logo tem cor")
	assert.Contains(t, colorida, "█")

	t.Setenv("NO_COLOR", "1")
	assert.True(t, telaAtual().SemCor, "telaAtual lê o NO_COLOR")
	assert.False(t, telaAtual().TTY, "nos testes a saída não é TTY")
	assert.Empty(t, Logo(telaAtual()), "sem TTY a logo nunca sai")
}

func TestStackSoComGuiaMaisOutra(t *testing.T) {
	var valores, rotulos []string
	for _, o := range opcoesLinguagem {
		valores = append(valores, o.Valor)
		rotulos = append(rotulos, o.Rotulo)
	}
	assert.Equal(t, []string{"node", "python", "dotnet", "go", "other"}, valores)
	assert.Equal(t, "Outra linguagem", rotulos[len(rotulos)-1])

	cfg := config.Defaults()
	nomes, telas := telasDoAssistente(t, &cfg)
	todas := strings.ToLower(strings.Join(telas, "\n"))
	assert.Contains(t, telas[indice(nomes, "linguagem")], "Outra linguagem")
	for _, fora := range []string{"rust", "mongo", "com guia"} {
		assert.NotContains(t, todas, fora, "%q não aparece no assistente", fora)
	}
}

func TestTelemetriaNomenclaturaIdiomaForaDoAssistente(t *testing.T) {
	base := config.Defaults()
	base.Telemetry = false
	base.Lang = "en"
	base.NamingConvention = "hash"
	base.DB = "postgres"
	cfg := base

	_, telas := telasDoAssistente(t, &cfg)
	todas := strings.ToLower(strings.Join(telas, "\n"))
	for _, fora := range []string{"telemetria", "nomenclatura", "idioma", "banco"} {
		assert.NotContains(t, todas, fora, "%q fica no padrão e nas flags, fora do assistente", fora)
	}
	assert.Equal(t, base.Telemetry, cfg.Telemetry)
	assert.Equal(t, base.Lang, cfg.Lang)
	assert.Equal(t, base.NamingConvention, cfg.NamingConvention)
	assert.Equal(t, base.DB, cfg.DB)
}

func TestResumoTextoSimples(t *testing.T) {
	r := Resumo{Projeto: "loja", Pasta: ".", Linguagem: "dotnet", Assistentes: []string{config.AgentClaude}, Criar: 10}
	texto := r.Texto()
	assert.Contains(t, texto, "Linguagem: .NET")
	assert.Contains(t, texto, "Assistente de IA: Claude (Anthropic)")
	assert.Contains(t, texto, "Vou criar 10 arquivo(s).")
	assert.Contains(t, texto, "Nada foi gravado ainda.")
	assert.NotContains(t, texto, "atualizar", "sem arquivo existente não fala em atualizar")

	r.Linguagem, r.Atualizar, r.Manter = "rust", 2, 3
	texto = r.Texto()
	assert.Contains(t, texto, "Linguagem: rust", "valor de --stack fora da lista aparece como veio")
	assert.Contains(t, texto, "Vou atualizar 2 arquivo(s) que já existem.")
	assert.Contains(t, texto, "Vou manter 3 arquivo(s) como estão.")
}

func indice(lista []string, alvo string) int {
	for i, v := range lista {
		if v == alvo {
			return i
		}
	}
	return -1
}
