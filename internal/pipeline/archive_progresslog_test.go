package pipeline

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArchiveLinhasDeArquivo_CasaPeloIDComFronteira(t *testing.T) {
	log := "# Progress\n" +
		"- 2026-11-18: Iniciativa 88-modo-pipeline-avancado concluída e arquivada com sucesso.\n" +
		"- 2026-11-23: Iniciativa 118-upgrade-completo-da-beta concluída e arquivada: 7 features, fix-118-01 (#280).\n" +
		"- 2026-11-24: Iniciativa `118-upgrade-completo-da-beta` concluída e arquivada com sucesso.\n" +
		"- 2026-11-25: Iniciativa 18-upgrade concluída, não arquivada.\n" +
		"texto solto: Iniciativa 77-x concluída e arquivada fora de item de lista.\n"

	got := LinhasDeArquivo(log)

	assert.Equal(t, map[string]int{"88-modo-pipeline-avancado": 1, "118-upgrade-completo-da-beta": 2}, got)
	assert.Zero(t, got["18-upgrade-completo-da-beta"], "a linha de 118-x não conta para 18-x")
	assert.Empty(t, LinhasDeArquivo(""))
}

func TestArchiveNaoGravaArquivadaSemMover(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignora a permissão de escrita")
	}
	dir := archiveFixture(t, queue.StatusApproved)
	destino := filepath.Join(dir, "sdd", "archive", "discovery")
	require.NoError(t, os.MkdirAll(destino, 0o755))
	require.NoError(t, os.Chmod(destino, 0o555))
	t.Cleanup(func() { _ = os.Chmod(destino, 0o755) })

	res, err := AutoArchiveInitiative(dir, "79-clareza", now, onBranch("feat/79-clareza"))

	require.Error(t, err, "move sem permissão deve falhar")
	assert.Nil(t, res)
	assert.DirExists(t, filepath.Join(dir, "sdd", "discovery", "79-clareza"), "a origem continua onde estava")
	data, rerr := os.ReadFile(filepath.Join(dir, "sdd", "memory", ProgressLogName))
	if rerr == nil {
		assert.NotContains(t, string(data), "arquivada", "sem move não há linha de arquivamento")
	} else {
		assert.True(t, os.IsNotExist(rerr), rerr)
	}
}

func TestArchiveNaoDuplicaLinha(t *testing.T) {
	git := onBranch("feat/79-clareza")
	logPath := func(dir string) string { return filepath.Join(dir, "sdd", "memory", ProgressLogName) }

	t.Run("linha em formato livre já presente não repete e o move acontece", func(t *testing.T) {
		dir := archiveFixture(t, queue.StatusApproved)
		testutil.WriteFile(t, dir, "sdd/memory/progress-log.md",
			"- 2026-11-23: Iniciativa 79-clareza concluída e arquivada: 7 features (#1 a #7).\n")

		res, err := AutoArchiveInitiative(dir, "79-clareza", now, git)

		require.NoError(t, err)
		require.True(t, res.Archived, res.Reason)
		assert.NoDirExists(t, filepath.Join(dir, "sdd", "discovery", "79-clareza"), "a pasta sai de sdd/discovery")
		assert.DirExists(t, filepath.Join(dir, "sdd", "archive", "discovery", "79-clareza"))
		data, err := os.ReadFile(logPath(dir))
		require.NoError(t, err)
		assert.Equal(t, 1, LinhasDeArquivo(string(data))["79-clareza"], "uma linha só para o ID")
	})

	t.Run("linha de 179-x não é tomada como a de 79-x", func(t *testing.T) {
		dir := archiveFixture(t, queue.StatusApproved)
		testutil.WriteFile(t, dir, "sdd/memory/progress-log.md",
			"- 2026-11-23: Iniciativa 179-clareza concluída e arquivada: 7 features.\n")

		res, err := AutoArchiveInitiative(dir, "79-clareza", now, git)

		require.NoError(t, err)
		require.True(t, res.Archived, res.Reason)
		data, err := os.ReadFile(logPath(dir))
		require.NoError(t, err)
		linhas := LinhasDeArquivo(string(data))
		assert.Equal(t, 1, linhas["79-clareza"], "a 79 ganha a própria linha")
		assert.Equal(t, 1, linhas["179-clareza"], "a linha da 179 fica como estava")
	})
}
