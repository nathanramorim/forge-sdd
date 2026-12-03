package pipeline

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// O condutor chama a esteira uma vez por passada, fora do dry-run e fora da parada (feat-126-08).
func TestPassadaChamaAEsteiraSoForaDoDryRunEDaParada(t *testing.T) {
	chamadas := 0
	gancho := func(context.Context, string) []string { chamadas++; return []string{"esteira x: ok"} }

	dir := workerProject(t)
	s := &subidas{}
	deps := depsDeTeste(s)
	deps.Esteira = gancho
	rel, err := Passada(context.Background(), dir, deps)
	require.NoError(t, err)
	assert.Equal(t, 1, chamadas)
	assert.Contains(t, rel.Avisos, "esteira x: ok")

	deps.DryRun = true
	_, err = Passada(context.Background(), dir, deps)
	require.NoError(t, err)
	assert.Equal(t, 1, chamadas, "o --dry-run não avança a esteira")

	deps.DryRun = false
	require.NoError(t, os.MkdirAll(filepath.Dir(StopFile(dir)), 0o755))
	require.NoError(t, os.WriteFile(StopFile(dir), []byte("stop\n"), 0o644))
	_, err = Passada(context.Background(), dir, deps)
	require.NoError(t, err)
	assert.Equal(t, 1, chamadas, "esteira parada (STOP) não avança")

	semGancho := depsDeTeste(s)
	_, err = Passada(context.Background(), workerProject(t), semGancho)
	require.NoError(t, err, "sem gancho a passada é a de antes")
}

func TestContratoDePRPorFeatureAceitaAIntegracaoSoNaDaIniciativa(t *testing.T) {
	integ, _ := BranchDeIntegracao(iniDemo)
	branch := "feat/126-08-esteira-fluida"
	casos := map[string]struct {
		c    ContratoDePRPorFeature
		erro bool
	}{
		"base na principal":                  {ContratoDePRPorFeature{Branch: branch, Base: "main", Principal: "main"}, false},
		"base na integração, em no-fim":      {ContratoDePRPorFeature{Branch: branch, Base: integ, Principal: "main", Integracao: integ}, false},
		"base na integração sem declarar":    {ContratoDePRPorFeature{Branch: branch, Base: integ, Principal: "main"}, true},
		"base em outra branch":               {ContratoDePRPorFeature{Branch: branch, Base: "feat/126-demo", Principal: "main", Integracao: integ}, true},
		"integração declarada é a principal": {ContratoDePRPorFeature{Branch: branch, Base: "main", Principal: "main", Integracao: "main"}, false},
		"integração que não é integração":    {ContratoDePRPorFeature{Branch: branch, Base: "develop", Principal: "main", Integracao: "develop"}, true},
	}
	for nome, c := range casos {
		err := c.c.Validar()
		if c.erro {
			require.ErrorIs(t, err, ErrBaseDaFeatureInvalida, nome)
		} else {
			require.NoError(t, err, nome)
		}
	}
}
