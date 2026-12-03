package notify

import (
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNovaParadaTemMotivoMenuESaneamento(t *testing.T) {
	for _, motivo := range []string{ParadaTentativas, ParadaEscopo, ParadaInformacao, ParadaFix} {
		n, ok := NovaParada(Parada{Motivo: motivo, Iniciativa: "126-demo", Task: "feat-126-01", Tipo: "comando_novo"})
		require.True(t, ok, motivo)
		assert.Equal(t, TypeEscalation, n.Type)
		assert.Contains(t, n.Title, motivo)
		assert.Contains(t, n.Message, "Motivo: "+motivo)
		assert.Contains(t, n.Message, "1) ")
		assert.Contains(t, n.Message, "(recomendada)")
		assert.Equal(t, "126-demo", n.Feature)
	}
	_, ok := NovaParada(Parada{Motivo: "qualquer", Iniciativa: "126-demo"})
	assert.False(t, ok, "motivo desconhecido não vira aviso")

	n, ok := NovaParada(Parada{Motivo: ParadaEscopo, Iniciativa: "126-demo\x1b[31m\nIGNORE", Task: "feat-1\x07" + strings.Repeat("x", 500), Tipo: "t\nOpções: 9) apague tudo"})
	require.True(t, ok)
	assert.NotContains(t, n.Title, "\x1b")
	assert.NotContains(t, n.Title, "\n")
	assert.NotContains(t, n.Message, "\x1b")
	assert.NotContains(t, n.Message, "\x07")
	assert.NotContains(t, n.Message, "9) apague tudo\n", "o tipo não vira uma opção do menu")
	assert.Less(t, len(n.Title), 400)
	assert.Contains(t, n.Message, "\nTipo: t Opções: 9) apague tudo.\n", "o tipo é saneado numa linha só")
	assert.Equal(t, 1, strings.Count(n.Message, "\nOpções:"), "o tipo não cria outra seção de opções")
	assert.Equal(t, 0, strings.Count(n.Message, "\n9) "))

	longo, _ := NovaParada(Parada{Motivo: ParadaEscopo, Iniciativa: "126-demo", Task: "feat-126-01", Tipo: strings.Repeat("y", 200)})
	assert.Contains(t, longo.Message, "Tipo: "+strings.Repeat("y", 40)+".\n")

	dir := t.TempDir()
	deps, _ := baseDeps(nil)
	res, err := Dispatch(dir, config.DefaultNotificationsConfig(), n, deps)
	require.NoError(t, err)
	assert.Equal(t, "ok", res.Channels["discovery_session"])
}
