package gate

import (
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Fixture própria: a Constituição deste repositório não adota os IDs UXI.
const (
	uxiLinha        = "- **UXI-01:** A navegação preserva o contexto de origem ao voltar."
	uxiConstitution = ctxConstitution + uxiLinha + "\n- **UXI-02:** O texto da interface está no nível do público.\n"
)

func TestPrefixoUXINoContexto(t *testing.T) {
	dir := ctxProject(t)
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", uxiConstitution)
	testutil.WriteFile(t, dir, ".agents/rules/sdd-frontend-e-ux.md", "---\ndescription: ux\nregras: [UXI-01, UXI-02]\n---\ncorpo\n")
	testutil.WriteFile(t, dir, "spec.md", "# Spec\n\nCita `UXI-01` e `ARQ-01`.\n")

	pack, err := BuildContext(dir, "spec.md", []string{"UXI-02"}, "build")
	require.NoError(t, err)

	assert.Equal(t, []ContextID{
		{ID: "ARQ-01", Text: "Fronteiras entre cmd e internal."},
		{ID: "UXI-01", Text: "A navegação preserva o contexto de origem ao voltar."},
		{ID: "UXI-02", Text: "O texto da interface está no nível do público."},
	}, pack.IDs, "UXI vem da spec e dos IDs da fila, como os demais prefixos")
	assert.Contains(t, pack.Rules, ContextRule{Path: ".agents/rules/sdd-frontend-e-ux.md", Covers: []string{"UXI-01", "UXI-02"}})

	// `forge brief` monta a lista de IDs pela mesma leitura da Constituição.
	assert.Contains(t, briefIDs(uxiConstitution), "UXI-01 A navegação preserva o contexto de origem ao voltar")
}

func TestPrefixoUXIDesconhecidoRecusado(t *testing.T) {
	dir := ctxProject(t)
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", uxiConstitution)
	testutil.WriteFile(t, dir, "spec.md", "# Spec\n`UXI-01` e `UXI-99`.\n")

	_, err := BuildContext(dir, "spec.md", nil, "build")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "sem definição")
	assert.Contains(t, err.Error(), "UXI-99")
	assert.NotContains(t, err.Error(), "UXI-01", "ID definido não entra na lista de ausentes")

	// Constituição sem a seção: o ID citado é recusado, nunca ignorado em silêncio.
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", ctxConstitution)
	testutil.WriteFile(t, dir, "spec.md", "# Spec\n`UXI-01`.\n")
	_, err = BuildContext(dir, "spec.md", nil, "build")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "UXI-01")
}

func TestCheckP23CopiaLiteralUXI(t *testing.T) {
	dir := setupGateDir(t)
	testutil.WriteFile(t, dir, "sdd/memory/constitution.md", uxiConstitution)
	testutil.WriteFile(t, dir, ".agents/rules/sdd-arquitetura.md", "---\ndescription: ux\nregras: [UXI-01]\n---\nGuarde a origem na rota antes de abrir a tela filha.\n")

	p23 := func() CheckResult {
		t.Helper()
		results, err := RunChecks(dir, Options{})
		require.NoError(t, err)
		r, ok := findCheck(results, "P-23")
		require.True(t, ok)
		return r
	}

	conforme := p23()
	assert.True(t, conforme.Passed, conforme.Evidence)

	testutil.WriteFile(t, dir, ".agents/rules/sdd-arquitetura.md", "---\ndescription: ux\nregras: [UXI-01]\n---\n"+uxiLinha+"\n")
	copia := p23()
	assert.False(t, copia.Passed, copia.Evidence)
	assert.Contains(t, copia.Evidence, "cópia literal")
	assert.Contains(t, copia.Evidence, "UXI-01")
}
