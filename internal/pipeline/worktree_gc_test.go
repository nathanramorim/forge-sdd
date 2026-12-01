package pipeline

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWorktreeGC_ListDirAusente verifica que a ausência de .forge/runtime/worktrees retorna
// slice vazio sem erro.
func TestWorktreeGC_ListDirAusente(t *testing.T) {
	dir := t.TempDir()

	result, err := ListStaleWorktrees(dir)

	require.NoError(t, err)
	assert.Empty(t, result)
}

// TestWorktreeGC_SweepSemTargets verifica que SweepWorktrees com slice vazio não retorna erros.
func TestWorktreeGC_SweepSemTargets(t *testing.T) {
	dir := t.TempDir()

	errs := SweepWorktrees(dir, []StaleWorktree{})

	assert.Empty(t, errs)
}

// TestWorktreeGC_OrphanSafe verifica que worktrees sem job correspondente no barramento são
// classificados como seguros para remoção.
func TestWorktreeGC_OrphanSafe(t *testing.T) {
	dir := gitProject(t)
	jobID := "job-orphan-01"
	taskID := "task-01"
	addWorktree(t, dir, jobID+"/"+taskID)

	result, err := ListStaleWorktrees(dir)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.True(t, result[0].Safe, "worktree orphan deve ser marcado como seguro")
	assert.Equal(t, jobID, result[0].JobID)
	assert.Equal(t, taskID, result[0].TaskID)
}

// TestWorktreeGC_SweepNaoRemoveProt verifica que SweepWorktrees não toca worktrees com Safe=false.
func TestWorktreeGC_SweepNaoRemoveProt(t *testing.T) {
	dir := t.TempDir()
	targets := []StaleWorktree{
		{JobID: "job-01", TaskID: "task-01", Safe: false, Reason: "job em execução"},
	}

	errs := SweepWorktrees(dir, targets)

	assert.Empty(t, errs)
}

// TestWorktreeGC_JobEmExecucao verifica que Safe=false quando o job está em StateProcessing.
func TestWorktreeGC_JobEmExecucao(t *testing.T) {
	dir := gitProject(t)
	t0 := time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)

	jobID := "gc-job-01"
	taskID := "97-02"
	addWorktree(t, dir, jobID+"/"+taskID)

	// Cria e reivindica o job no barramento (coloca em processing).
	j := bus.Job{
		ID:                jobID,
		Type:              bus.TypeFeatureBuild,
		Priority:          bus.PriorityNormal,
		Feature:           "97-gc-test",
		Title:             "GC test job processing",
		SpecPath:          "sdd/discovery/97-gc-test/features/feat-97-02-gc.md",
		MaxReworkAttempts: 3,
		PR:                bus.PR{Branch: "feat/97-gc-test", BaseBranch: "main"},
	}
	_, _, err := bus.Enqueue(dir, layout.RoleBuilder, j, t0)
	require.NoError(t, err)
	_, err = bus.Claim(dir, layout.RoleBuilder, "test-worker", time.Hour, t0)
	require.NoError(t, err)

	result, err := ListStaleWorktrees(dir)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.False(t, result[0].Safe, "job em execução deve ser protegido")
	assert.Equal(t, layout.StateProcessing, result[0].JobState)
	assert.Equal(t, "job em execução", result[0].Reason)
}

// TestWorktreeGC_TaskAprovada verifica que Safe=true quando o job está em StateDone e a task
// tem StatusApproved na fila da iniciativa. Exercita também NormalizeTaskID via gcMatchesTask
// (item "feat-97-02-gc" casa com worktree "97-02").
func TestWorktreeGC_TaskAprovada(t *testing.T) {
	dir := gitProject(t)
	t0 := time.Date(2026, 11, 19, 10, 0, 0, 0, time.UTC)

	jobID := "gc-job-02"
	taskID := "97-02"
	initiative := "97-gc-test"
	addWorktree(t, dir, jobID+"/"+taskID)

	// Cria job no barramento, reivindica e conclui (coloca em done).
	j := bus.Job{
		ID:                jobID,
		Type:              bus.TypeFeatureBuild,
		Priority:          bus.PriorityNormal,
		Feature:           "97-gc-test",
		Title:             "GC test job done",
		SpecPath:          "sdd/discovery/97-gc-test/features/feat-97-02-gc.md",
		Initiative:        initiative,
		MaxReworkAttempts: 3,
		PR:                bus.PR{Branch: "feat/97-gc-test", BaseBranch: "main"},
	}
	_, _, err := bus.Enqueue(dir, layout.RoleBuilder, j, t0)
	require.NoError(t, err)
	_, err = bus.Claim(dir, layout.RoleBuilder, "test-worker", time.Hour, t0)
	require.NoError(t, err)
	_, err = bus.Complete(dir, layout.RoleBuilder, jobID, "test-worker", "done", t0)
	require.NoError(t, err)

	// Cria queue.json da iniciativa com a task aprovada.
	// item "feat-97-02-gc" casa com worktree taskID "97-02" via gcMatchesTask/NormalizeTaskID.
	queueData := queue.Queue{
		SpecStatus: "reviewed",
		Items: []queue.QueueItem{
			{
				TaskID:   "feat-97-02-gc",
				Title:    "GC test task",
				SpecPath: "sdd/discovery/97-gc-test/features/feat-97-02-gc.md",
				Status:   queue.StatusApproved,
			},
		},
	}
	queuePath, err := layout.InitiativeQueue(dir, initiative)
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(queuePath), 0o755))
	raw, err := json.Marshal(queueData)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(queuePath, raw, 0o644))

	result, err := ListStaleWorktrees(dir)

	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.True(t, result[0].Safe, "job concluído e task aprovada deve ser seguro")
	assert.Equal(t, queue.StatusApproved, result[0].TaskStatus)
}

// addWorktree cria um worktree real em .forge/runtime/worktrees/<rel>, em uma branch própria.
func addWorktree(t *testing.T, dir, rel string) string {
	t.Helper()
	path := filepath.Join(layout.Worktrees(dir), filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	testutil.Git(t, dir, "worktree", "add", "-q", "-b", "wt/"+rel, path, "HEAD")
	return path
}

// resolvido compara caminhos como o porcelain os devolve (no macOS, /var é link para /private/var).
func resolvido(t *testing.T, path string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(path)
	require.NoError(t, err)
	return real
}

func entradas(lista []StaleWorktree) []string {
	var out []string
	for _, w := range lista {
		out = append(out, w.Entrada())
	}
	return out
}

func TestListarWorktreesGitLePorcelain(t *testing.T) {
	dir := gitProject(t)
	comBranch := addWorktree(t, dir, "um")
	destacado := filepath.Join(t.TempDir(), "destacado com espaço")
	testutil.Git(t, dir, "worktree", "add", "-q", "--detach", destacado, "HEAD")
	testutil.Git(t, dir, "worktree", "lock", "--reason", "em uso", destacado)

	lista, err := ListarWorktreesGit(dir)

	require.NoError(t, err)
	assert.ElementsMatch(t, []WorktreeGit{
		{Path: resolvido(t, dir), Branch: "refs/heads/main"},
		{Path: resolvido(t, comBranch), Branch: "refs/heads/wt/um"},
		{Path: resolvido(t, destacado), Locked: true},
	}, lista)

	fora := t.TempDir()
	_, err = ListarWorktreesGit(fora)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "listar worktrees")
	// Sem a resposta do git nada é oferecido.
	require.NoError(t, os.MkdirAll(filepath.Join(layout.Worktrees(fora), "job", "task"), 0o755))
	oferecidos, err := ListStaleWorktrees(fora)
	require.Error(t, err)
	assert.Empty(t, oferecidos)
}

func TestListStaleWorktreesUmNivelEhUmaEntrada(t *testing.T) {
	dir := gitProject(t)
	path := addWorktree(t, dir, "f50d-painel")
	testutil.WriteFile(t, path, ".agents/regra.md", "x")
	testutil.WriteFile(t, path, "docs/guia.md", "x")
	testutil.Git(t, path, "add", "-A")
	testutil.Git(t, path, "commit", "-q", "-m", "conteudo")
	testutil.WriteFile(t, dir, ".forge/runtime/worktrees/lixo/docs/nota.md", "não apague")

	lista, err := ListStaleWorktrees(dir)

	require.NoError(t, err)
	require.Equal(t, []string{"f50d-painel"}, entradas(lista))
	assert.Equal(t, "f50d-painel", lista[0].JobID)
	assert.Empty(t, lista[0].TaskID)
	assert.Equal(t, resolvido(t, path), lista[0].Path)
	assert.True(t, lista[0].Safe)

	errs := SweepWorktrees(dir, lista)

	for _, e := range errs {
		assert.NotContains(t, e.Error(), "inválido para worktree")
		assert.NotContains(t, e.Error(), "is not a working tree")
	}
	require.Empty(t, errs)
	assert.NoDirExists(t, path)
	assert.NotContains(t, testutil.Git(t, dir, "worktree", "list"), "f50d-painel ")
	assert.FileExists(t, filepath.Join(layout.Worktrees(dir), "lixo", "docs", "nota.md"))
}

func TestListStaleWorktreesIgnoraPastaQueNaoEhWorktree(t *testing.T) {
	dir := gitProject(t)
	testutil.WriteFile(t, dir, ".forge/runtime/worktrees/lixo/docs/nota.md", "x")
	require.NoError(t, os.MkdirAll(filepath.Join(layout.Worktrees(dir), "vazia"), 0o755))
	fundo := addWorktree(t, dir, "a/b/c")
	sumido := addWorktree(t, dir, "sumido")
	require.NoError(t, os.RemoveAll(sumido))
	recriado := addWorktree(t, dir, "recriado")
	require.NoError(t, os.RemoveAll(recriado))
	testutil.WriteFile(t, recriado, "meu.txt", "pasta comum no lugar do worktree")
	testutil.Git(t, dir, "worktree", "add", "-q", "--detach", filepath.Join(t.TempDir(), "fora"), "HEAD")

	lista, err := ListStaleWorktrees(dir)

	require.NoError(t, err)
	assert.Empty(t, lista, "nem pasta comum, nem registro sem pasta, nem nível fundo, nem fora da raiz")
	assert.DirExists(t, fundo)
}

func TestListStaleWorktreesTravadoNuncaSeguro(t *testing.T) {
	dir := gitProject(t)
	um := addWorktree(t, dir, "um")
	dois := addWorktree(t, dir, "job/task")
	testutil.Git(t, dir, "worktree", "lock", um)
	testutil.Git(t, dir, "worktree", "lock", "--reason", "em uso", dois)

	lista, err := ListStaleWorktrees(dir)

	require.NoError(t, err)
	require.Equal(t, []string{"job/task", "um"}, entradas(lista))
	for _, w := range lista {
		assert.False(t, w.Safe, w.Entrada())
		assert.Equal(t, "worktree travado (git worktree lock)", w.Reason)
	}
	assert.Empty(t, SweepWorktrees(dir, lista))
	assert.DirExists(t, um)
	assert.DirExists(t, dois)

	// Travado entre a listagem e a remoção: o git recusa mesmo com --force.
	require.Error(t, RemoveWorktreePath(dir, dois, true))
	assert.DirExists(t, dois)
}

func TestListStaleWorktreesWorktreeAninhadoProtegeOPai(t *testing.T) {
	dir := gitProject(t)
	pai := addWorktree(t, dir, "pai")
	testutil.Git(t, dir, "worktree", "add", "-q", "--detach", filepath.Join(pai, "interno"), "HEAD")
	job := addWorktree(t, dir, "job/task")
	testutil.Git(t, dir, "worktree", "add", "-q", "--detach", filepath.Join(job, ".forge", "runtime", "worktrees", "neto"), "HEAD")

	lista, err := ListStaleWorktrees(dir)

	require.NoError(t, err)
	require.Equal(t, []string{"job/task", "pai"}, entradas(lista), "nenhuma subpasta vira entrada")
	for _, w := range lista {
		assert.False(t, w.Safe, w.Entrada())
		assert.Equal(t, "contém outro worktree registrado", w.Reason)
	}
}

func TestListStaleWorktreesDirRelativo(t *testing.T) {
	dir := gitProject(t)
	path := addWorktree(t, dir, "um")
	cwd, err := os.Getwd()
	require.NoError(t, err)
	rel, err := filepath.Rel(resolvido(t, cwd), resolvido(t, dir))
	require.NoError(t, err)

	lista, err := ListStaleWorktrees(rel)

	require.NoError(t, err)
	require.Equal(t, []string{"um"}, entradas(lista))
	require.Empty(t, SweepWorktrees(rel, lista))
	assert.NoDirExists(t, path)
}

func TestSweepRemoveWorktreeUmNivelPeloCaminho(t *testing.T) {
	dir := gitProject(t)
	alvo := addWorktree(t, dir, "Painel.v2")
	outro := addWorktree(t, dir, "outro")

	errs := SweepWorktrees(dir, []StaleWorktree{{JobID: "outro", Path: outro, Safe: true}})

	require.Empty(t, errs)
	assert.NoDirExists(t, outro)
	assert.DirExists(t, alvo)
	assert.DirExists(t, layout.Worktrees(dir))
	assert.Contains(t, testutil.Git(t, dir, "branch", "--list", "wt/outro"), "wt/outro", "um nível não apaga branch")

	// Nome que não passa por wtIDRe: a remoção por caminho funciona.
	require.NoError(t, RemoveWorktreePath(dir, alvo, false))
	assert.NoDirExists(t, alvo)
}

func TestSweepErroTrazAEntrada(t *testing.T) {
	dir := gitProject(t)
	testutil.WriteFile(t, dir, ".forge/runtime/worktrees/comum/x", "x")

	errs := SweepWorktrees(dir, []StaleWorktree{{JobID: "comum", Path: filepath.Join(layout.Worktrees(dir), "comum"), Safe: true}})

	require.Len(t, errs, 1)
	assert.Contains(t, errs[0].Error(), "remover comum: ")
	assert.Contains(t, errs[0].Error(), "não é um worktree registrado")
	assert.FileExists(t, filepath.Join(layout.Worktrees(dir), "comum", "x"))
}

func TestRemoveWorktreePathRecusaForaDaRaiz(t *testing.T) {
	dir := gitProject(t)
	interno := addWorktree(t, dir, "interno")
	fora := filepath.Join(t.TempDir(), "fora")
	testutil.Git(t, dir, "worktree", "add", "-q", "--detach", fora, "HEAD")
	link := filepath.Join(layout.Worktrees(dir), "atalho")
	require.NoError(t, os.Symlink(fora, link))
	testutil.WriteFile(t, dir, ".forge/runtime/worktrees/comum/x", "x")

	for _, alvo := range []string{
		fora, link, dir, layout.Worktrees(dir),
		filepath.Join(interno, "..", "..", "..", ".."),
		filepath.Join(layout.Worktrees(dir), "comum"),
		filepath.Join(layout.Worktrees(dir), "inexistente"),
	} {
		assert.Error(t, RemoveWorktreePath(dir, alvo, true), alvo)
	}

	assert.DirExists(t, fora)
	assert.DirExists(t, interno)
	assert.FileExists(t, filepath.Join(dir, "a.txt"))
	assert.FileExists(t, filepath.Join(layout.Worktrees(dir), "comum", "x"))
}

func TestSweepUmNivelSujoNaoRemoveSemForce(t *testing.T) {
	for nome, sujar := range map[string]func(t *testing.T, dir, path string){
		"não rastreado": func(t *testing.T, _, path string) { testutil.WriteFile(t, path, "novo.txt", "x") },
		"alterado":      func(t *testing.T, _, path string) { testutil.WriteFile(t, path, "a.txt", "mudou\n") },
		"não rastreado escondido pela configuração": func(t *testing.T, dir, path string) {
			testutil.Git(t, dir, "config", "status.showUntrackedFiles", "no")
			testutil.WriteFile(t, path, "novo.txt", "x")
		},
	} {
		t.Run(nome, func(t *testing.T) {
			dir := gitProject(t)
			path := addWorktree(t, dir, "f50d-painel")
			sujar(t, dir, path)
			lista, err := ListStaleWorktrees(dir)
			require.NoError(t, err)
			require.Len(t, lista, 1)

			errs := SweepWorktrees(dir, lista)

			require.Len(t, errs, 1)
			assert.Contains(t, errs[0].Error(), "remover f50d-painel: ")
			assert.DirExists(t, path)
			assert.Contains(t, testutil.Git(t, dir, "worktree", "list"), "f50d-painel")
		})
	}
}

func TestSelecionarWorktrees(t *testing.T) {
	lista := []StaleWorktree{
		{JobID: "um", Safe: true},
		{JobID: "job", TaskID: "task", Reason: "job em execução"},
	}

	alvos, recusas := SelecionarWorktrees(lista, []string{"um", "um", "job/task", "nada", ""})

	assert.Equal(t, []string{"um"}, entradas(alvos))
	require.Len(t, recusas, 3)
	assert.Contains(t, recusas[0].Error(), "job em execução")
	assert.Contains(t, recusas[1].Error(), "não está na lista")
}
