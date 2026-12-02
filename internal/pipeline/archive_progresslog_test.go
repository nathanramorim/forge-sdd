package pipeline

import (
	"os"
	"path/filepath"
	"strings"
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

// TestArchiveNaoGravaArquivadaQuandoMoveNaoConfirma troca o move por um que devolve nil sem mover de
// verdade. Cada caso derruba uma metade da confirmação (origem ausente, destino presente).
func TestArchiveNaoGravaArquivadaQuandoMoveNaoConfirma(t *testing.T) {
	casos := []struct {
		nome  string
		falso func(src, dst string) error
		// origem: onde o conteúdo da iniciativa deve estar depois da chamada
		origem func(src string) string
	}{
		{
			nome:   "move devolve nil e deixa a origem",
			falso:  func(_, dst string) error { return os.MkdirAll(dst, 0o755) },
			origem: func(src string) string { return src },
		},
		{
			nome:   "move devolve nil e não cria o destino",
			falso:  func(string, string) error { return nil },
			origem: func(src string) string { return src },
		},
		{
			// isola a metade do destino: a origem sai do lugar, mas o destino não aparece
			nome:   "move tira a origem e não cria o destino",
			falso:  func(src, _ string) error { return os.Rename(src, src+".fora") },
			origem: func(src string) string { return src + ".fora" },
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dir := archiveFixture(t, queue.StatusApproved)
			src := filepath.Join(dir, "sdd", "discovery", "79-clareza")
			anterior := moveDirFn
			t.Cleanup(func() { moveDirFn = anterior })
			moveDirFn = c.falso

			res, err := AutoArchiveInitiative(dir, "79-clareza", now, onBranch("feat/79-clareza"))

			require.Error(t, err, "move não confirmado deve falhar")
			assert.Contains(t, err.Error(), "não confirmado")
			assert.Nil(t, res)
			_, rerr := os.ReadFile(filepath.Join(dir, "sdd", "memory", ProgressLogName))
			assert.True(t, os.IsNotExist(rerr), "sem move confirmado o progress-log não ganha a linha")
			assert.FileExists(t, filepath.Join(c.origem(src), "status.md"), "o conteúdo da iniciativa continua onde o move deixou")
		})
	}
}

func TestArchiveNaoDuplicaLinha(t *testing.T) {
	git := onBranch("feat/79-clareza")
	logPath := func(dir string) string { return filepath.Join(dir, "sdd", "memory", ProgressLogName) }

	t.Run("linha com o ID entre crases já presente não repete", func(t *testing.T) {
		dir := archiveFixture(t, queue.StatusApproved)
		testutil.WriteFile(t, dir, "sdd/memory/progress-log.md",
			"- 2026-11-23: Iniciativa `79-clareza` concluída e arquivada: 7 features.\n")

		res, err := AutoArchiveInitiative(dir, "79-clareza", now, git)

		require.NoError(t, err)
		require.True(t, res.Archived, res.Reason)
		assert.NoDirExists(t, filepath.Join(dir, "sdd", "discovery", "79-clareza"))
		data, err := os.ReadFile(logPath(dir))
		require.NoError(t, err)
		assert.Equal(t, 1, LinhasDeArquivo(string(data))["79-clareza"], "uma linha só para o ID")
		assert.Equal(t, 1, strings.Count(string(data), "concluída e arquivada"), "o archive não acrescenta outra linha")
	})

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
