package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArchiveCmd_Execucao(t *testing.T) {
	dir := t.TempDir()
	initDir := filepath.Join(dir, "sdd", "discovery", "79-clareza")
	require.NoError(t, os.MkdirAll(initDir, 0o755))
	testutil.WriteFile(t, initDir, "criteria.md", "# Criteria\n")

	q := queue.Queue{
		FeatureID:  "79",
		SpecStatus: "reviewed",
		Items: []queue.QueueItem{
			{TaskID: "79-01", Status: queue.StatusApproved},
		},
	}
	qData, err := json.Marshal(q)
	require.NoError(t, err)
	testutil.WriteFile(t, initDir, "queue.json", string(qData))

	gitT(t, dir, "init", "-q", "-b", "feat/79-clareza")

	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-q", "-m", "base")

	out, err := runRoot(t, "archive", "--dir", dir, "--initiative", "79-clareza")
	require.NoError(t, err)
	assert.Contains(t, out, "arquivada com sucesso")

	// Verifica se a pasta em sdd/archive/discovery/79-clareza foi criada
	assert.FileExists(t, filepath.Join(dir, "sdd", "archive", "discovery", "79-clareza", "criteria.md"))
}

// pareceresReincidentes grava na iniciativa os pareceres de n features com a assinatura
// ARQ-01/dominio-em-cmd.
func pareceresReincidentes(t *testing.T, base string, n int) {
	t.Helper()
	for i := 1; i <= n; i++ {
		f := fmt.Sprintf("feat-79-0%d", i)
		testutil.WriteFile(t, base, "verdicts/"+f+".json", `{"veredito":"violacao","resumo":"r","feature":"`+f+
			`","achados":[{"regra":"ARQ-01","classificacao":"violacao","padrao":"dominio-em-cmd","correcao":"mover para internal"}]}`)
	}
}

// TestArchive_RodaPropostasDeReincidencia (feat-106-41b): o forge archive é o segundo gatilho do
// fim de onda e roda antes de mover a iniciativa; o dry-run lista sem gravar.
func TestArchive_RodaPropostasDeReincidencia(t *testing.T) {
	const slug = "reincidencia-arq-01-dominio-em-cmd"
	dir := t.TempDir()
	base := filepath.Join(dir, "sdd", "discovery", "79-pronta")
	require.NoError(t, os.MkdirAll(base, 0o755))
	testutil.WriteFile(t, base, "queue.json", `{"items":[{"task_id":"01","status":"approved"}]}`)
	pareceresReincidentes(t, base, 3)
	t.Cleanup(func() {
		_ = archiveCmd.Flags().Set("concluidas", "false")
		_ = archiveCmd.Flags().Set("dry-run", "false")
	})

	out, err := runRoot(t, "archive", "--dir", dir, "--concluidas", "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "skill a propor (dry-run): .agents/skills/"+slug+"/SKILL.md [ARQ-01/dominio-em-cmd]")
	assert.NoDirExists(t, filepath.Join(dir, ".agents", "skills", slug), "dry-run não grava")

	_ = archiveCmd.Flags().Set("dry-run", "false")
	out, err = runRoot(t, "archive", "--dir", dir, "--concluidas")
	require.NoError(t, err)
	assert.Contains(t, out, "forge skills approve "+slug)
	skill, err := os.ReadFile(filepath.Join(dir, ".agents", "skills", slug, "SKILL.md"))
	require.NoError(t, err)
	assert.Contains(t, string(skill), "status: proposed", "a proposta não se aprova sozinha")
	assert.NoDirExists(t, filepath.Join(dir, ".claude", "skills", slug))

	// negativo: com 2 features nada é proposto
	dir2 := t.TempDir()
	base2 := filepath.Join(dir2, "sdd", "discovery", "79-pronta")
	require.NoError(t, os.MkdirAll(base2, 0o755))
	testutil.WriteFile(t, base2, "queue.json", `{"items":[{"task_id":"01","status":"approved"}]}`)
	pareceresReincidentes(t, base2, 2)
	out, err = runRoot(t, "archive", "--dir", dir2, "--concluidas")
	require.NoError(t, err)
	assert.NotContains(t, out, "skill proposta")
	assert.NoDirExists(t, filepath.Join(dir2, ".agents", "skills", slug))
}

func TestSkillsPropose_ReincidenciasJSON(t *testing.T) {
	dir := t.TempDir()
	pareceresReincidentes(t, filepath.Join(dir, "sdd", "discovery", "79-pronta"), 3)
	t.Cleanup(func() {
		for _, f := range []string{"reincidencias", "dry-run", "json"} {
			_ = skillsProposeCmd.Flags().Set(f, "false")
		}
	})

	out, err := runRoot(t, "skills", "propose", "--dir", dir, "--reincidencias", "--dry-run", "--json")
	require.NoError(t, err)
	var propostas []map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &propostas), out)
	require.Len(t, propostas, 1)
	assert.Equal(t, "reincidencia-arq-01-dominio-em-cmd", propostas[0]["slug"])
	assert.Equal(t, false, propostas[0]["criada"])

	_, err = runRoot(t, "skills", "propose", "--dir", dir, "--reincidencias", "--name", "x")
	require.Error(t, err, "--reincidencias não aceita --name")
}

func TestArchiveCmd_Concluidas(t *testing.T) {
	dir := t.TempDir()
	for id, status := range map[string]string{"79-pronta": "approved", "80-andando": "building"} {
		base := filepath.Join(dir, "sdd", "discovery", id)
		require.NoError(t, os.MkdirAll(base, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(base, "queue.json"), []byte(`{"items":[{"task_id":"01","status":"`+status+`"}]}`), 0o644))
	}
	_ = archiveCmd.Flags().Set("concluidas", "false")
	_ = archiveCmd.Flags().Set("dry-run", "false")
	t.Cleanup(func() {
		_ = archiveCmd.Flags().Set("concluidas", "false")
		_ = archiveCmd.Flags().Set("dry-run", "false")
	})

	out, err := runRoot(t, "archive", "--dir", dir, "--concluidas", "--dry-run")

	require.NoError(t, err)
	assert.Contains(t, out, "79-pronta")
	assert.NotContains(t, out, "80-andando")
	assert.DirExists(t, filepath.Join(dir, "sdd", "discovery", "79-pronta"), "dry-run não move")
}

func TestArchiveCmd_ConcluidasAvisaDivergenciaERascunho(t *testing.T) {
	dir := t.TempDir()
	divergente := filepath.Join(dir, "sdd", "discovery", "79-divergente")
	require.NoError(t, os.MkdirAll(divergente, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(divergente, "status.md"), []byte("# Status\n\nEstado: concluida\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(divergente, "queue.json"), []byte(`{"items":[{"task_id":"79-01","status":"building"}]}`), 0o644))
	pronta := filepath.Join(dir, "sdd", "discovery", "80-pronta", "fixes")
	require.NoError(t, os.MkdirAll(pronta, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(pronta, "..", "queue.json"), []byte(`{"items":[{"task_id":"80-01","status":"merged"}]}`), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(pronta, "fix-80-01-renomear.md"), []byte("# fix\n\n**Status:** `spec`\n"), 0o644))
	_ = archiveCmd.Flags().Set("concluidas", "false")
	_ = archiveCmd.Flags().Set("dry-run", "false")
	t.Cleanup(func() {
		_ = archiveCmd.Flags().Set("concluidas", "false")
		_ = archiveCmd.Flags().Set("dry-run", "false")
	})

	out, err := runRoot(t, "archive", "--dir", dir, "--concluidas", "--dry-run")

	require.NoError(t, err)
	assert.Contains(t, out, "aviso: 79-divergente não arquivada: divergência")
	assert.NotContains(t, out, "candidata: 79-divergente")
	assert.Contains(t, out, "candidata: 80-pronta")
	assert.Contains(t, out, "levaria o fix fix-80-01 em rascunho")
}
