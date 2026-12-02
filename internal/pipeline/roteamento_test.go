package pipeline

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func agentesFalsos(t *testing.T, nomes ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range nomes {
		require.NoError(t, os.WriteFile(filepath.Join(dir, n+".md"), []byte("# "+n), 0o644))
	}
	return dir
}

func TestRoteamentoCobreTodasAsIntencoes(t *testing.T) {
	dir := agentesFalsos(t, "pm-architect", "builder", "reviewer", "governance", "archivist", "migrator")
	esperadas := []string{"discovery", "conferencia-spec", "implementar", "conferencia-entrega", "corrigir", "arquivar", "migrar", "status"}
	assert.ElementsMatch(t, esperadas, Intencoes())
	for _, i := range esperadas {
		r, err := Rotear(i, dir)
		require.NoError(t, err, i)
		assert.Equal(t, i, r.Intencao)
		assert.NotEmpty(t, r.Papel, i)
		assert.Contains(t, []string{"novo", "retomar-em-ajuste", "sempre-novo"}, r.Modo, i)
		assert.Contains(t, []string{"worktree-da-spec", "worktree-da-feature", "somente-leitura", "nenhum"}, r.Isolamento, i)
		assert.Contains(t, []string{"verificar-spec", "verificar-entrega", "dry-run", "nenhum"}, r.Portao, i)
	}
	// Revisão: sempre executor novo e somente leitura. Status: o próprio orquestrador.
	for _, i := range []string{"conferencia-spec", "conferencia-entrega"} {
		r, _ := Rotear(i, dir)
		assert.Equal(t, "sempre-novo", r.Modo)
		assert.Equal(t, "somente-leitura", r.Isolamento)
	}
	st, err := Rotear("status", t.TempDir())
	require.NoError(t, err)
	assert.Equal(t, PapelOrquestrador, st.Papel)
}

func TestRoteamentoIntencaoDesconhecidaEPapelInexistenteFalham(t *testing.T) {
	dir := agentesFalsos(t, "pm-architect", "builder", "reviewer", "governance", "archivist", "migrator")
	for _, i := range []string{"", "mesclar", "Discovery", "discovery ", "implementar; rm -rf /", "../builder", "$(id)", "status\n"} {
		r, err := Rotear(i, dir)
		assert.ErrorIs(t, err, ErrIntencaoDesconhecida, "%q", i)
		assert.Equal(t, Rota{}, r, "%q", i)
	}
	// Papel ausente de .claude/agents é recusado.
	r, err := Rotear("implementar", agentesFalsos(t, "reviewer"))
	require.Error(t, err)
	assert.Equal(t, Rota{}, r)
	assert.Contains(t, err.Error(), "builder")
	_, err = Rotear("implementar", filepath.Join(dir, "nao-existe"))
	require.Error(t, err)
	// Todo papel da tabela, exceto o orquestrador, é nome simples.
	for _, rt := range Rotas {
		assert.Regexp(t, nomePapelRe, rt.Papel)
	}
}

func TestRoteamentoSplitPeloBuilderEDependenteEspera(t *testing.T) {
	dir := agentesFalsos(t, "builder")
	r, err := Rotear("implementar", dir)
	require.NoError(t, err)
	assert.Equal(t, "builder", r.Papel)
	assert.Equal(t, "worktree-da-feature", r.Isolamento)
	dep := Task{ID: "feat-02", DependsOn: []string{"feat-01"}}
	ok, err := PodeComecar(dep, map[string]string{"feat-01": OndaEmAndamento})
	assert.False(t, ok)
	assert.ErrorIs(t, err, ErrDependenteSemPredecessora)
	ok, err = PodeComecar(dep, map[string]string{"feat-01": TaskMesclada})
	assert.True(t, ok)
	assert.NoError(t, err)
}

func TestRoteamentoSpecSoVoltaPeloMergeDoDonoEArquivarDaPrincipal(t *testing.T) {
	dir := agentesFalsos(t, "pm-architect", "archivist", "reviewer")
	for _, i := range []string{"discovery", "conferencia-spec"} {
		r, err := Rotear(i, dir)
		require.NoError(t, err)
		assert.Equal(t, TerminaMergeDono, r.Termina, i)
		assert.Equal(t, "verificar-spec", r.Portao, i)
	}
	for _, r := range Rotas {
		campos := strings.ToLower(strings.Join([]string{r.Papel, r.Modo, r.Isolamento, r.Portao, r.Termina}, " "))
		assert.NotContains(t, campos, "seguir", r.Intencao)
		assert.NotContains(t, campos, "mescl", r.Intencao)
		if r.Intencao != "discovery" && r.Intencao != "conferencia-spec" {
			assert.NotEqual(t, TerminaMergeDono, r.Termina, r.Intencao)
		}
		// O único "merge" permitido é o do dono, na rota de spec.
		assert.NotContains(t, strings.Replace(campos, "merge-do-dono", "", 1), "merge", r.Intencao)
	}
	ar, err := Rotear("arquivar", dir)
	require.NoError(t, err)
	assert.Equal(t, "archivist", ar.Papel)
	assert.Equal(t, "arquivo-da-principal", ar.Termina)
}
