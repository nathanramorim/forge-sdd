package pipeline

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func iniciativaClassificada(t *testing.T, dir, id, statusMD, fila string, fixes map[string]string) {
	t.Helper()
	base := filepath.Join(dir, "sdd", "discovery", id)
	require.NoError(t, os.MkdirAll(base, 0o755))
	testutil.WriteFile(t, base, "status.md", statusMD)
	if fila != "" {
		testutil.WriteFile(t, base, "queue.json", fila)
	}
	for nome, conteudo := range fixes {
		testutil.WriteFile(t, base, filepath.Join("fixes", nome), conteudo)
	}
}

func TestClassificarBacklogAtivaConcluida(t *testing.T) {
	dir := t.TempDir()
	iniciativaClassificada(t, dir, "107-backlog", "# Status\n", "", nil)
	iniciativaClassificada(t, dir, "108-vazia", "# Status\n", `{"items":[]}`, nil)
	iniciativaClassificada(t, dir, "109-marcada", "# Status\n\nEstado: concluida\n", "", nil)
	iniciativaClassificada(t, dir, "110-fix-pendente", "# Status\n", "", map[string]string{
		"fix-110-01-a.md": "# fix\n\n**Status:** `ready`\n"})
	iniciativaClassificada(t, dir, "111-fila-pronta", "# Status\n", `{"items":[{"task_id":"111-01","status":"merged"},{"task_id":"111-02","status":"completed"}]}`, nil)
	iniciativaClassificada(t, dir, "112-fila-aberta", "# Status\n", `{"items":[{"task_id":"112-01","status":"queued"}]}`, nil)
	iniciativaClassificada(t, dir, "113-pronta-com-rascunho", "# Status\n", `{"items":[{"task_id":"113-01","status":"merged"}]}`, map[string]string{
		"fix-113-01-a.md": "# fix\n\n**Status:** `spec` (aguarda Gate 1)\n"})
	iniciativaClassificada(t, dir, "114-marcada-negrito", "# Status\n\n- **Estado:** `concluída` em 01/12\n", "", nil)

	casos := map[string]string{
		"107-backlog":             ClasseBacklog,
		"108-vazia":               ClasseBacklog,
		"109-marcada":             ClasseConcluida,
		"110-fix-pendente":        ClasseAtiva,
		"111-fila-pronta":         ClasseConcluida,
		"112-fila-aberta":         ClasseAtiva,
		"113-pronta-com-rascunho": ClasseConcluida,
		"114-marcada-negrito":     ClasseConcluida,
	}
	for id, esperada := range casos {
		classe, motivo := ClassificarIniciativa(dir, id)
		assert.Equal(t, esperada, classe, "%s: %s", id, motivo)
	}
	_, motivo := ClassificarIniciativa(dir, "110-fix-pendente")
	assert.Contains(t, motivo, "fix fix-110-01 aprovado e não enfileirado")
}

func TestClassificar_EstadoNaoConcluidaNaoMarca(t *testing.T) {
	dir := t.TempDir()
	iniciativaClassificada(t, dir, "120-x", "# Status\n\nEstado: concluidas as specs, falta construir\n", "", nil)
	iniciativaClassificada(t, dir, "121-y", "# Status\n\nO Estado: concluida aparece no meio do texto\n", "", nil)
	for _, id := range []string{"120-x", "121-y"} {
		classe, _ := ClassificarIniciativa(dir, id)
		assert.Equal(t, ClasseBacklog, classe, id)
	}
}

func TestArchiveDivergenciaNaoArquiva(t *testing.T) {
	dir := t.TempDir()
	iniciativaClassificada(t, dir, "79-clareza", "# Status\n\nEstado: concluida\n", `{"items":[{"task_id":"79-01","status":"merged"},{"task_id":"79-02","status":"building"}]}`, nil)

	classe, motivo := ClassificarIniciativa(dir, "79-clareza")
	assert.Equal(t, ClasseAtiva, classe)
	assert.Contains(t, motivo, MotivoDivergencia)
	assert.NotContains(t, ListArchiveCandidates(dir), "79-clareza")
	avisos := AvisosDeDivergencia(dir)
	require.Len(t, avisos, 1)
	assert.Contains(t, avisos[0], "79-clareza não arquivada")

	res, err := AutoArchiveInitiative(dir, "79-clareza", now, onBranch("main"))
	require.NoError(t, err)
	assert.False(t, res.Archived)
	assert.DirExists(t, filepath.Join(dir, "sdd", "discovery", "79-clareza"), "a pasta não pode sair de sdd/discovery")
	assert.NoDirExists(t, filepath.Join(dir, "sdd", "archive", "discovery", "79-clareza"))
}

func TestArchiveAceitaSemFilaComEstadoConcluida(t *testing.T) {
	dir := t.TempDir()
	iniciativaClassificada(t, dir, "66-sem-fila", "# Status\n\nEstado: concluida\n", "", nil)
	iniciativaClassificada(t, dir, "67-backlog", "# Status\n", "", nil)
	assert.Equal(t, []string{"66-sem-fila"}, ListArchiveCandidates(dir), "backlog nunca é candidata")
}

func TestArchiveLevaFixRascunhoComAviso(t *testing.T) {
	dir := archiveFixture(t, "merged")
	fixes := filepath.Join(dir, "sdd", "discovery", "79-clareza", "fixes")
	testutil.WriteFile(t, fixes, "fix-79-01-rascunho.md", "# fix\n\n**Status:** `spec` (aguarda Gate 1)\n")
	testutil.WriteFile(t, fixes, "fix-79-02-feito.md", "# fix\n\n**Status:** `done`\n")

	assert.Equal(t, []string{"79-clareza"}, ListArchiveCandidates(dir), "rascunho não segura")
	res, err := AutoArchiveInitiative(dir, "79-clareza", now, onBranch("main"))

	require.NoError(t, err)
	require.True(t, res.Archived, res.Reason)
	assert.Equal(t, []string{"levou o fix fix-79-01 em rascunho; retome com /novo-fix se ainda valer"}, res.Avisos)
	assert.FileExists(t, filepath.Join(dir, "sdd", "archive", "discovery", "79-clareza", "fixes", "fix-79-01-rascunho.md"), "a pasta inteira vai junto")
}
