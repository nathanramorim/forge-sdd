package queue

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func comVersao(t *testing.T, v string) {
	t.Helper()
	anterior := versaoAtual()
	DefinirVersao(v)
	t.Cleanup(func() { DefinirVersao(anterior) })
}

// filaGravadaPor grava uma fila carimbada com pr e merged_at, como a versão nova deixa.
func filaGravadaPor(t *testing.T, path, versao string) []byte {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	q := Queue{FeatureID: testInitiative, SpecStatus: "reviewed", EscritoPor: versao, Items: []QueueItem{
		{TaskID: "01", Status: StatusMerged, PR: 42, MergedAt: "2026-12-01T10:00:00Z"},
		{TaskID: "02", Status: StatusQueued},
	}}
	data, err := json.MarshalIndent(q, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, data, 0o644))
	return data
}

func escritoPorEm(t *testing.T, path string) string {
	t.Helper()
	v, err := lerCarimbo(path)
	require.NoError(t, err)
	return v
}

func TestSave_MesmaVersaoOuAntigaGravaECarimba(t *testing.T) {
	comVersao(t, "5.3.5-beta")
	for nome, emDisco := range map[string]string{
		"mesma versão":     "5.3.5-beta",
		"versão anterior":  "5.3.4-beta",
		"sem carimbo":      "",
		"final mais velha": "5.3.4",
	} {
		t.Run(nome, func(t *testing.T) {
			dir := t.TempDir()
			path := QueueFilePath(dir)
			filaGravadaPor(t, path, emDisco)
			q, err := Load(dir)
			require.NoError(t, err)
			q.Items[1].Status = StatusBuilding
			require.NoError(t, Save(dir, q))
			assert.Equal(t, "5.3.5-beta", escritoPorEm(t, path))
			lida, err := Load(dir)
			require.NoError(t, err)
			assert.Equal(t, StatusBuilding, lida.Items[1].Status)
			assert.Equal(t, 42, lida.Items[0].PR, "o binário atual regrava a própria fila sem perder campos")
		})
	}
	t.Run("arquivo inexistente", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, Save(dir, &Queue{Items: []QueueItem{{TaskID: "01", Status: StatusQueued}}}))
		assert.Equal(t, "5.3.5-beta", escritoPorEm(t, QueueFilePath(dir)))
	})
}

func TestSave_BinarioDevNaoBloqueia(t *testing.T) {
	for _, propria := range []string{"dev", ""} {
		t.Run("versão "+propria, func(t *testing.T) {
			comVersao(t, propria)
			dir := t.TempDir()
			path := QueueFilePath(dir)
			filaGravadaPor(t, path, "5.3.6-beta")
			q, err := Load(dir)
			require.NoError(t, err)
			q.Items[1].Status = StatusBuilding
			require.NoError(t, Save(dir, q))
			assert.Equal(t, "5.3.6-beta", escritoPorEm(t, path), "o binário dev não apaga a marca de quem gravou")
		})
	}
}

func TestSave_RecusaFilaDeVersaoMaisNova(t *testing.T) {
	comVersao(t, "5.3.5-beta")
	for _, emDisco := range []string{"5.3.6-beta", "5.3.5", "5.4.0"} {
		t.Run(emDisco, func(t *testing.T) {
			dir := t.TempDir()
			path := QueueFilePath(dir)
			antes := filaGravadaPor(t, path, emDisco)
			err := Save(dir, &Queue{Items: []QueueItem{{TaskID: "01", Status: StatusQueued}}})
			require.Error(t, err)
			assert.True(t, errors.Is(err, ErrFilaDeVersaoMaisNova), "erro: %v", err)
			assert.Contains(t, err.Error(), "a fila foi gravada pela "+emDisco+" e este binário é a 5.3.5-beta")
			assert.Contains(t, err.Error(), path)
			depois, rerr := os.ReadFile(path)
			require.NoError(t, rerr)
			assert.Equal(t, antes, depois, "bytes idênticos depois da recusa")
		})
	}
}

func TestWriteFeatureState_RecusaEstadoDeVersaoMaisNova(t *testing.T) {
	comVersao(t, "5.3.5-beta")
	dir := t.TempDir()
	path, err := StatePath(dir, testInitiative, "01")
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	antes := []byte(`{"schema":1,"task_id":"01","status":"merged","attempt":1,"updated_at":"2026-12-01T10:00:00Z","pr":42,"merged_at":"2026-12-01T10:00:00Z","escrito_por":"5.3.6-beta"}`)
	require.NoError(t, os.WriteFile(path, antes, 0o644))

	err = WriteFeatureState(dir, testInitiative, FeatureState{TaskID: "01", Status: StatusApproved, Attempt: 1})
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrFilaDeVersaoMaisNova), "erro: %v", err)
	depois, rerr := os.ReadFile(path)
	require.NoError(t, rerr)
	assert.Equal(t, antes, depois)

	// Mesma versão grava e carimba; o leitor estrito aceita o campo.
	comVersao(t, "5.3.6-beta")
	require.NoError(t, WriteFeatureState(dir, testInitiative, FeatureState{TaskID: "01", Status: StatusMerged, Attempt: 1, PR: 42}))
	st, err := ReadFeatureState(dir, testInitiative, "01")
	require.NoError(t, err)
	assert.Equal(t, "5.3.6-beta", st.EscritoPor)
}

func TestSetTaskStatuses_RecusaFilaDeVersaoMaisNova(t *testing.T) {
	comVersao(t, "5.3.5-beta")
	t.Run("queue.json", func(t *testing.T) {
		dir := t.TempDir()
		base, err := layout.Initiative(dir, testInitiative)
		require.NoError(t, err)
		path := filepath.Join(base, layout.QueueFileName)
		antes := filaGravadaPor(t, path, "5.3.6-beta")

		n, err := SetTaskStatuses(dir, testInitiative, []string{"02"}, StatusBuilding)
		assert.True(t, errors.Is(err, ErrFilaDeVersaoMaisNova), "erro: %v", err)
		assert.Zero(t, n)
		depois, rerr := os.ReadFile(path)
		require.NoError(t, rerr)
		assert.Equal(t, antes, depois, "o status da task não muda")

		assert.True(t, errors.Is(SetOrigem(dir, testInitiative, "toca-ai"), ErrFilaDeVersaoMaisNova))
		assert.True(t, errors.Is(AddItem(dir, testInitiative, QueueItem{TaskID: "03", Status: StatusQueued}), ErrFilaDeVersaoMaisNova))
		depois, rerr = os.ReadFile(path)
		require.NoError(t, rerr)
		assert.Equal(t, antes, depois, "SetOrigem e AddItem também não gravam")
	})
	t.Run("state", func(t *testing.T) {
		dir := t.TempDir()
		writeInitiativeQueue(t, dir, QueueItem{TaskID: "01", Status: StatusQueued})
		path, err := StatePath(dir, testInitiative, "01")
		require.NoError(t, err)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		antes := []byte(`{"schema":1,"task_id":"01","status":"queued","attempt":0,"updated_at":"2026-12-01T10:00:00Z","escrito_por":"5.3.6-beta"}`)
		require.NoError(t, os.WriteFile(path, antes, 0o644))

		_, err = SetTaskStatuses(dir, testInitiative, []string{"01"}, StatusBuilding)
		assert.True(t, errors.Is(err, ErrFilaDeVersaoMaisNova), "erro: %v", err)
		depois, rerr := os.ReadFile(path)
		require.NoError(t, rerr)
		assert.Equal(t, antes, depois)
	})
}

func TestSetTaskStatuses_MesmaVersaoCarimba(t *testing.T) {
	comVersao(t, "5.3.5-beta")
	dir := t.TempDir()
	path := writeInitiativeQueue(t, dir, QueueItem{TaskID: "01", Status: StatusQueued})
	require.NoError(t, SetOrigem(dir, testInitiative, "toca-ai"))
	require.NoError(t, AddItem(dir, testInitiative, QueueItem{TaskID: "02", Status: StatusQueued}))
	n, err := SetTaskStatuses(dir, testInitiative, []string{"01"}, StatusBuilding)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	assert.Equal(t, "5.3.5-beta", escritoPorEm(t, path))
	assert.Equal(t, map[string]string{"01": StatusBuilding, "02": StatusQueued}, readStatuses(t, path))
}

func TestVersoesGravadas_MaiorPorIniciativa(t *testing.T) {
	dir := t.TempDir()
	base, err := layout.Initiative(dir, testInitiative)
	require.NoError(t, err)
	filaGravadaPor(t, filepath.Join(base, layout.QueueFileName), "5.3.5-beta")
	require.NoError(t, os.MkdirAll(filepath.Join(base, StateDirName), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(base, StateDirName, "01.json"), []byte(`{"escrito_por":"5.3.6-beta"}`), 0o644))
	outra, err := layout.Initiative(dir, "78-sem-carimbo")
	require.NoError(t, err)
	filaGravadaPor(t, filepath.Join(outra, layout.QueueFileName), "")

	got, err := VersoesGravadas(dir)
	require.NoError(t, err)
	assert.Equal(t, map[string]string{testInitiative: "5.3.6-beta"}, got)

	vazio, err := VersoesGravadas(t.TempDir())
	require.NoError(t, err)
	assert.Empty(t, vazio)
}
