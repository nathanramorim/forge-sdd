package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func linhaTr(uuid, id, texto string, in, out int) string {
	return fmt.Sprintf(`{"uuid":%q,"message":{"id":%q,"model":"claude-teste","content":%q,"usage":{"input_tokens":%d,"output_tokens":%d,"cache_read_input_tokens":7,"cache_creation_input_tokens":3}}}`, uuid, id, texto, in, out)
}

// homeFalso isola o HOME em t.TempDir e devolve o caminho de uma transcrição válida (TST-04).
func homeFalso(t *testing.T, linhas ...string) (home, transcricao string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	transcricao = filepath.Join(home, ".claude", "projects", "p", "s.jsonl")
	require.NoError(t, os.MkdirAll(filepath.Dir(transcricao), 0o755))
	require.NoError(t, os.WriteFile(transcricao, []byte(strings.Join(linhas, "\n")+"\n"), 0o644))
	return home, transcricao
}

func TestSessionRecordTranscricaoGravaReal(t *testing.T) {
	_, tr := homeFalso(t, linhaTr("a1", "m1", "SEGREDO-123", 100, 50), linhaTr("a2", "m2", "SEGREDO-123", 10, 5))
	dir := specProject(t)
	stdout, stderr, err := runSessionRecord(t, "--dir", dir, "--feature", "sdd/discovery/999-teste/discovery.md", "--outcome", "approved", "--transcricao", tr)
	require.NoError(t, err)
	m, data := lerSessaoUnica(t, dir)
	assert.Equal(t, "real", m["medicao"])
	assert.EqualValues(t, 110, m["tokens_input"])
	assert.EqualValues(t, 55, m["tokens_output"])
	assert.EqualValues(t, 14, m["tokens_cache_read"])
	assert.Equal(t, "claude-teste", m["model"])
	for _, s := range []string{string(data), stdout, stderr} {
		assert.NotContains(t, s, "SEGREDO-123")
	}

	// segundo registro: sem mensagem nova, não soma de novo e estima com aviso
	_, stderr, err = runSessionRecord(t, "--dir", dir, "--feature", "sdd/discovery/999-teste/discovery.md", "--outcome", "approved", "--transcricao", tr, "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, stderr, "transcrição não lida")
}

func TestSessionRecordTranscricaoDryRunNaoGravaCursor(t *testing.T) {
	_, tr := homeFalso(t, linhaTr("a1", "m1", "x", 1, 1))
	dir := specProject(t)
	_, _, err := runSessionRecord(t, "--dir", dir, "--feature", "sdd/discovery/999-teste/discovery.md", "--outcome", "approved", "--transcricao", tr, "--dry-run")
	require.NoError(t, err)
	_, statErr := os.Stat(monitor.CaminhoCursor(dir))
	assert.True(t, os.IsNotExist(statErr))
}

func TestSessionRecordTranscricaoFlagManualVence(t *testing.T) {
	_, tr := homeFalso(t, linhaTr("a1", "m1", "x", 100, 50))
	dir := specProject(t)
	_, _, err := runSessionRecord(t, "--dir", dir, "--feature", "sdd/discovery/999-teste/discovery.md", "--outcome", "approved", "--transcricao", tr, "--tokens-input", "999")
	require.NoError(t, err)
	m, _ := lerSessaoUnica(t, dir)
	assert.EqualValues(t, 999, m["tokens_input"])
	assert.EqualValues(t, 50, m["tokens_output"])
}

func TestSessionRecordTranscricaoInvalidaEstimaESaiZero(t *testing.T) {
	_, tr := homeFalso(t, `{"quebrado":`, "lixo")
	dir := specProject(t)
	_, stderr, err := runSessionRecord(t, "--dir", dir, "--feature", "sdd/discovery/999-teste/discovery.md", "--outcome", "approved", "--transcricao", tr)
	require.NoError(t, err)
	assert.Contains(t, stderr, "transcrição não lida (")
	assert.Contains(t, stderr, "tokens estimados")
	m, _ := lerSessaoUnica(t, dir)
	assert.NotEqual(t, "real", m["medicao"])

	// arquivo ausente dentro do diretório permitido também estima
	dir2 := specProject(t)
	_, stderr, err = runSessionRecord(t, "--dir", dir2, "--feature", "sdd/discovery/999-teste/discovery.md", "--outcome", "approved", "--transcricao", filepath.Join(filepath.Dir(tr), "nao-existe.jsonl"))
	require.NoError(t, err)
	assert.Contains(t, stderr, "tokens estimados")
}

func TestSessionRecordTranscricaoForaDeClaudeProjectsRecusa(t *testing.T) {
	homeFalso(t, linhaTr("a1", "m1", "x", 1, 1))
	fora := filepath.Join(t.TempDir(), "s.jsonl")
	require.NoError(t, os.WriteFile(fora, []byte(linhaTr("a1", "m1", "x", 1, 1)+"\n"), 0o644))
	dir := specProject(t)
	_, _, err := runSessionRecord(t, "--dir", dir, "--feature", "sdd/discovery/999-teste/discovery.md", "--outcome", "approved", "--transcricao", fora)
	require.Error(t, err)
	files, _ := filepath.Glob(filepath.Join(dir, "sdd", ".metrics", "session-*.json"))
	assert.Empty(t, files)
}

func TestSessionRecordTranscricaoAutoSemPastaEstima(t *testing.T) {
	homeFalso(t)
	dir := specProject(t)
	_, stderr, err := runSessionRecord(t, "--dir", dir, "--feature", "sdd/discovery/999-teste/discovery.md", "--outcome", "approved", "--transcricao", "auto")
	require.NoError(t, err)
	assert.Contains(t, stderr, "transcrição não lida")
}

func TestSessionRecordTranscricaoAutoSomaSubagentes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := specProject(t)
	real, err := filepath.EvalSymlinks(dir)
	require.NoError(t, err)
	pasta := filepath.Join(home, ".claude", "projects", monitor.SlugProjetoClaude(real))
	require.NoError(t, os.MkdirAll(filepath.Join(pasta, "s1", "subagents"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(pasta, "s1.jsonl"), []byte(linhaTr("a1", "m1", "x", 10, 1)+"\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(pasta, "s1", "subagents", "agent-1.jsonl"), []byte(linhaTr("b1", "n1", "y", 5, 2)+"\n"), 0o644))

	_, stderr, err := runSessionRecord(t, "--dir", dir, "--feature", "sdd/discovery/999-teste/discovery.md", "--outcome", "approved", "--transcricao", "auto")
	require.NoError(t, err)
	assert.NotContains(t, stderr, "subagentes")
	m, _ := lerSessaoUnica(t, dir)
	assert.EqualValues(t, 15, m["tokens_input"])
	assert.Equal(t, "real", m["medicao"])
}
