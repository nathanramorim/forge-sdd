package pipeline

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/forge-sdd/cli/internal/config"
)

// planoLive monta o plano do tmux no modo live (janela principal e janela forge-ctl).
func planoLive(t *testing.T) (*TmuxPlan, [][]string) {
	t.Helper()
	env := lenv("linux", map[string]bool{"tmux": true}, nil)
	env.Dir = "/work/meu-app"
	cfg := config.DefaultForgeConfig()
	cfg.SessionMode = config.SessionModeLive
	plan, err := BuildTmuxPlan(env, cfg, false)
	require.NoError(t, err)
	return plan, semAmbiente(plan.Create)
}

// titulosDoPlano junta os títulos dados com select-pane -T, na ordem.
func titulosDoPlano(c [][]string) []string {
	var titles []string
	for _, step := range c {
		if step[1] == "select-pane" && len(step) > 5 && step[4] == "-T" {
			titles = append(titles, step[5])
		}
	}
	return titles
}

func TestTitulosDosPaineisSimples(t *testing.T) {
	_, live := planoLive(t)
	assert.Equal(t, []string{"Conversa", "Construção", "Revisão", "Controle da Construção", "Controle da Revisão"}, titulosDoPlano(live),
		"painéis e janela de controle com o título exibido")
	tudo := strings.Join(func() []string {
		var s []string
		for _, step := range live {
			s = append(s, strings.Join(step, " "))
		}
		return s
	}(), "\n")
	assert.Contains(t, tudo, `printf '\033]0;Controle da Construção\007'`, "o escape do despachante usa o título exibido")
	assert.Contains(t, tudo, `printf '\033]0;Conversa\007'`, "o escape do painel da Conversa usa o título exibido")
	assert.NotContains(t, tudo, "forge-builder-ctl", "o título técnico da janela de controle sumiu")
	assert.NotContains(t, tudo, "forge-reviewer-ctl", "o título técnico da janela de controle sumiu")

	assert.Equal(t, "Conversa", RotuloDoPapel(config.SessionRoleDiscovery))
	assert.Equal(t, "GitHub", RotuloDoPapel("github"))
	assert.Equal(t, "", RotuloDoPapel(""), "item do projeto segue sem rótulo")
	assert.Equal(t, "outra-sessao", TituloDoPainel("outra-sessao"), "sessão desconhecida volta como veio")
}

func TestNomesDeSessaoNaoMudam(t *testing.T) {
	// Identificadores usados por tmux attach, select-window e pelos workers (ADR-0026).
	assert.Equal(t, "forge-discovery", SessionDiscovery)
	assert.Equal(t, "forge-builder", SessionBuilder)
	assert.Equal(t, "forge-reviewer", SessionReviewer)

	plan, live := planoLive(t)
	name := TmuxSessionName("/work/meu-app")
	assert.Equal(t, name, plan.Session)
	assert.Equal(t, []string{"tmux", "attach-session", "-t", "=" + name}, plan.Attach)
	assert.Equal(t, []string{"tmux", "new-session", "-d", "-s", name, "-n", "forge:meu-app"}, live[0][:7], "janela principal com o mesmo nome")
	assert.Contains(t, live[0][9], "-n forge-discovery", "a CLI da Conversa segue com o nome da sessão")

	win := "=" + name + ":forge:meu-app"
	var janelas, workers []string
	for _, step := range live {
		if step[1] == "new-window" {
			janelas = append(janelas, step[4])
		}
		if last := step[len(step)-1]; strings.Contains(last, " worker --role ") {
			workers = append(workers, last)
		}
	}
	assert.Equal(t, []string{"forge-ctl"}, janelas, "a janela de controle segue forge-ctl")
	require.Len(t, workers, 2)
	assert.Contains(t, workers[0], fmt.Sprintf("worker --role builder --name forge-builder --cli claude --deliver %s", shQuote(win+".1")))
	assert.Contains(t, workers[1], fmt.Sprintf("worker --role reviewer --name forge-reviewer --cli claude --deliver %s", shQuote(win+".2")))

	// Negativo: nenhum título exibido pode virar o nome de uma sessão.
	for _, title := range titulosDoPlano(live) {
		assert.NotContains(t, []string{SessionDiscovery, SessionBuilder, SessionReviewer}, title)
	}
}

func TestBarraDoTmuxEmPortugues(t *testing.T) {
	_, live := planoLive(t)
	var barra string
	for _, step := range live {
		if step[1] == "set-option" && step[4] == "status-right" {
			barra = step[5]
		}
	}
	require.NotEmpty(t, barra)
	for _, want := range []string{"[q] Fila", "Trocar de painel", "Ampliar/voltar", "Ctrl+b q abre a fila", "Ctrl+b z amplia/volta"} {
		assert.Contains(t, barra, want)
	}
	for _, velho := range []string{"Detalhes", "Tela Cheia", "navega", "Tokens Totais", "Disc:", "Bld:", "Rev:"} {
		assert.NotContains(t, barra, velho, "a barra não mistura termos técnicos nem abreviações")
	}
}

func TestFormatPreflightEmFrases(t *testing.T) {
	out := FormatPreflight([]Item{
		{Session: config.SessionRoleBuilder, Agent: config.CLICodex, Level: LevelBlock, Message: `a CLI "codex" não está no PATH`, Action: "instale a CLI ou escolha outro agente"},
		{Session: "github", Level: LevelOK, Message: "gh autenticado"},
		{Level: LevelWarn, Message: "forge.json inválido: x"},
		{Level: LevelOK, Message: "remoto origin configurado."},
	})
	assert.Equal(t, `  ✗ Construção (codex): A CLI "codex" não está no PATH.
      → O que fazer: instale a CLI ou escolha outro agente
  ✓ GitHub: gh autenticado.
  ! forge.json inválido: x.
  ✓ Remoto origin configurado.
`, out)
	// Negativo: o nome interno do papel não aparece na saída.
	assert.NotContains(t, out, "builder/")
	assert.NotContains(t, out, "github:")
	assert.Equal(t, "", frase("  "), "mensagem vazia continua vazia")
}
