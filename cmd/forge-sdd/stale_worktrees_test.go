package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/survey"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// comTTY finge um terminal interativo durante o teste.
func comTTY(t *testing.T) {
	t.Helper()
	anterior := isInteractive
	t.Cleanup(func() { isInteractive = anterior })
	isInteractive = func() bool { return true }
}

// multiSelectProibido falha o teste se a pergunta dos worktrees for feita.
func multiSelectProibido(t *testing.T) {
	t.Helper()
	anterior := staleMultiSelect
	t.Cleanup(func() { staleMultiSelect = anterior })
	staleMultiSelect = func(string, string, []survey.MultiSelectOption) ([]string, error) {
		t.Fatal("a pergunta dos worktrees não devia aparecer")
		return nil, nil
	}
}

// multiSelectContado responde com escolha e conta as chamadas.
func multiSelectContado(t *testing.T, escolha func([]survey.MultiSelectOption) []string) *int {
	t.Helper()
	anterior := staleMultiSelect
	t.Cleanup(func() { staleMultiSelect = anterior })
	n := 0
	staleMultiSelect = func(_ string, _ string, opts []survey.MultiSelectOption) ([]string, error) {
		n++
		return escolha(opts), nil
	}
	return &n
}

// pipelineComWorktrees cria um repositório temporário com forge.json e worktrees seguros.
func pipelineComWorktrees(t *testing.T, mut func(*config.ForgeConfig), rels ...string) string {
	t.Helper()
	dir := projetoComWorktrees(t, rels...)
	cfg := config.DefaultForgeConfig()
	if mut != nil {
		mut(&cfg)
	}
	data, err := json.Marshal(cfg)
	require.NoError(t, err)
	testutil.WriteFile(t, dir, ".forge/config/forge.json", string(data))
	return dir
}

func worktreeList(t *testing.T, dir string) string {
	t.Helper()
	return testutil.Git(t, dir, "worktree", "list", "--porcelain")
}

func TestWorkerNaoPerguntaWorktrees(t *testing.T) {
	dir := pipelineComWorktrees(t, nil, "ocioso")
	comTTY(t)
	multiSelectProibido(t)
	resetWorkerFlags()
	_, err := runRoot(t, "worker", "--dir", dir, "--role", "builder", "--once")
	require.NoError(t, err)
	assert.DirExists(t, filepath.Join(layout.Worktrees(dir), "ocioso"))
}

func TestInboxNaoPerguntaWorktrees(t *testing.T) {
	dir := pipelineComWorktrees(t, nil, "ocioso")
	comTTY(t)
	multiSelectProibido(t)
	resetInboxFlags()
	_, err := runRoot(t, "inbox", "--dir", dir)
	require.NoError(t, err)
	assert.DirExists(t, filepath.Join(layout.Worktrees(dir), "ocioso"))
}

func TestUpSemLimpezaNaoPergunta(t *testing.T) {
	dir := pipelineComWorktrees(t, nil, "ocioso")
	comTTY(t)
	multiSelectProibido(t)
	resetWorkerFlags()
	t.Cleanup(resetWorkerFlags)
	// --dry-run evita abrir janelas; o teste de dry-run cobre a outra condição.
	out, err := runRoot(t, "up", "--dir", dir, "--sem-limpeza", "--dry-run", "--terminal", "native")
	require.NoError(t, err)
	assert.Contains(t, out, "[DRY-RUN]")
	assert.NotContains(t, upCmd.Flags().FlagUsages(), "sem-limpeza", "a flag é oculta")
}

func TestUpDryRunNaoPerguntaNemRemove(t *testing.T) {
	dir := pipelineComWorktrees(t, nil, "ocioso")
	path := filepath.Join(layout.Worktrees(dir), "ocioso")
	antes := worktreeList(t, dir)
	require.Contains(t, antes, "ocioso")
	comTTY(t)
	multiSelectProibido(t)
	resetWorkerFlags()
	t.Cleanup(resetWorkerFlags)
	out, err := runRoot(t, "up", "--dir", dir, "--dry-run", "--terminal", "native")
	require.NoError(t, err)
	assert.Contains(t, out, "[DRY-RUN]")
	assert.DirExists(t, path)
	assert.Equal(t, antes, worktreeList(t, dir), "o worktree continua no git worktree list")
}

func TestCheckStaleWorktreesSemTTYNaoPergunta(t *testing.T) {
	dir := pipelineComWorktrees(t, nil, "ocioso")
	anterior := isInteractive
	t.Cleanup(func() { isInteractive = anterior })
	isInteractive = func() bool { return false }
	multiSelectProibido(t)
	var out bytes.Buffer
	assert.Empty(t, checkStaleWorktrees(dir, &out))
	assert.Empty(t, out.String())
}

func TestCheckStaleWorktreesRotuloUsaEntrada(t *testing.T) {
	dir := pipelineComWorktrees(t, nil, "f50d-painel", "job/task")
	comTTY(t)
	var labels, values []string
	multiSelectContado(t, func(opts []survey.MultiSelectOption) []string {
		for _, o := range opts {
			labels = append(labels, o.Label)
			values = append(values, o.Value)
		}
		return nil
	})
	var out bytes.Buffer
	assert.Empty(t, checkStaleWorktrees(dir, &out))
	assert.Equal(t, []string{"f50d-painel", "job/task"}, values)
	for _, l := range labels {
		assert.NotContains(t, l, "—", "sem travessão longo")
		assert.NotContains(t, l, "f50d-painel/", "um nível não ganha barra no fim")
	}
}

func TestCheckStaleWorktreesResumeFalhasEmUmaLinha(t *testing.T) {
	dir := pipelineComWorktrees(t, nil, "sujo-a", "sujo-b", "limpo")
	raiz := layout.Worktrees(dir)
	testutil.WriteFile(t, filepath.Join(raiz, "sujo-a"), "novo.txt", "x")
	testutil.WriteFile(t, filepath.Join(raiz, "sujo-b"), "novo.txt", "x")
	comTTY(t)
	chamadas := multiSelectContado(t, func(opts []survey.MultiSelectOption) []string {
		var todos []string
		for _, o := range opts {
			todos = append(todos, o.Value)
		}
		return todos
	})
	var out bytes.Buffer
	errs := checkStaleWorktrees(dir, &out)
	assert.Equal(t, 1, *chamadas)
	require.Len(t, errs, 2, "os dois worktrees com arquivo novo não saem")
	assert.Equal(t, "2 worktree(s) não removido(s); detalhe em forge pipeline worktree gc\n", out.String(), "uma linha só, sem o detalhe de cada erro")
	assert.NoDirExists(t, filepath.Join(raiz, "limpo"))
	assert.FileExists(t, filepath.Join(raiz, "sujo-a", "novo.txt"))
}

// menuComSalvo monta o menu com sessões salvas e um worktree ocioso.
func menuComSalvo(t *testing.T, escolha string) (string, *scripted, *runLog, *int) {
	t.Helper()
	dir := pipelineComWorktrees(t, func(c *config.ForgeConfig) {
		c.Sessions = map[string]string{config.SessionRoleBuilder: config.CLICodex}
	}, "ocioso")
	comTTY(t)
	n := multiSelectContado(t, func([]survey.MultiSelectOption) []string { return nil })
	p := &scripted{selects: map[string][]string{
		"Forge SDD":                   {valUp, "<esc>"},
		"Da última vez você escolheu": {escolha},
		"Agente da sessão":            {config.CLIClaude, config.CLIClaude, config.CLIClaude},
		"Permissões do Builder e do":  {config.PermissionProject},
	}, confirms: []bool{true}}
	env, rl, _ := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	return dir, p, rl, n
}

func TestMenuAbrirComSalvoPulaChooseAgents(t *testing.T) {
	dir, p, rl, _ := menuComSalvo(t, "abrir")
	asked := strings.Join(p.asked, "|")
	assert.NotContains(t, asked, "Agente da sessão")
	assert.NotContains(t, asked, "Permissões do Builder")
	assert.NotContains(t, asked, "Abrir agora?")
	assert.Contains(t, asked, "Da última vez você escolheu Conversa: claude · Construção: codex · Revisão: claude · permissões ")
	assert.NotContains(t, asked, "Abrir com o salvo", "a pergunta antiga, com nomes internos, sumiu")
	assert.NotContains(t, asked, "discovery claude", "o resumo não mostra o nome interno do papel")
	for title, opts := range p.opts {
		if strings.HasPrefix(title, "Da última vez você escolheu") {
			assert.Equal(t, []menuOption{{Label: "Abrir", Value: "abrir"}, {Label: "Mudar algo", Value: "reconfigurar"}}, opts)
		}
	}
	assert.Equal(t, [][]string{{"up", "--dir", dir, "--sem-limpeza"}}, rl.calls)
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.CLICodex, cfg.CLIFor(config.SessionRoleBuilder), "o salvo não muda")
}

func TestMenuAbrirComSalvoBloqueadoNaoAbre(t *testing.T) {
	dir := pipelineDir(t, func(c *config.ForgeConfig) {
		c.Sessions = map[string]string{config.SessionRoleBuilder: config.CLICodex}
	})
	penv := allFound()
	penv.LookPath = func(n string) (string, error) {
		if n == "codex" {
			return "", assert.AnError
		}
		return "/usr/bin/" + n, nil
	}
	p := &scripted{selects: map[string][]string{
		"Forge SDD":                   {valUp, "<esc>"},
		"Da última vez você escolheu": {"abrir"},
	}}
	env, rl, out := menuFor(t, dir, p, penv)
	require.NoError(t, runMenu(env))
	assert.Empty(t, rl.calls, "bloqueio não abre")
	assert.Contains(t, out.String(), "Há bloqueios")
}

func TestMenuReconfigurarPerguntaAgentesEPermissoes(t *testing.T) {
	dir, p, rl, _ := menuComSalvo(t, "reconfigurar")
	asked := strings.Join(p.asked, "|")
	assert.Equal(t, 3, countPrefix(p.asked, "Agente da sessão"))
	assert.Contains(t, asked, "Permissões do Builder")
	assert.Contains(t, asked, "Abrir agora?")
	assert.Equal(t, [][]string{{"up", "--dir", dir, "--sem-limpeza"}}, rl.calls)
	cfg, _, err := config.LoadForgeConfig(dir)
	require.NoError(t, err)
	assert.Equal(t, config.CLIClaude, cfg.CLIFor(config.SessionRoleBuilder), "grava a nova escolha")
}

func TestMenuSemSalvoVaiParaReconfigurar(t *testing.T) {
	dir := pipelineDir(t, nil)
	p := &scripted{selects: map[string][]string{
		"Forge SDD":                  {valUp, "<esc>"},
		"Agente da sessão":           {config.CLIClaude, config.CLIClaude, config.CLIClaude},
		"Permissões do Builder e do": {config.PermissionProject},
	}, confirms: []bool{true}}
	env, rl, _ := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	assert.Zero(t, countPrefix(p.asked, "Da última vez você escolheu"), "primeira vez não oferece o salvo")
	assert.Equal(t, 3, countPrefix(p.asked, "Agente da sessão"))
	assert.Equal(t, [][]string{{"up", "--dir", dir, "--sem-limpeza"}}, rl.calls)
}

func TestMenuPerguntaWorktreesUmaVezAntesDeAbrir(t *testing.T) {
	for _, escolha := range []string{"abrir", "reconfigurar"} {
		t.Run(escolha, func(t *testing.T) {
			dir, _, rl, n := menuComSalvo(t, escolha)
			assert.Equal(t, 1, *n, "a pergunta dos worktrees aparece uma vez")
			require.Len(t, rl.calls, 1)
			assert.Equal(t, []string{"up", "--dir", dir, "--sem-limpeza"}, rl.calls[0], "o up do menu não pergunta de novo")
		})
	}
}

func TestMenuDiagnosticoLimpaWorktrees(t *testing.T) {
	dir := pipelineDir(t, nil)
	p := &scripted{selects: map[string][]string{
		"Forge SDD":                     {valDiag, "<esc>"},
		"Diagnóstico de saúde e regras": {"gc", valBack},
	}}
	env, rl, _ := menuFor(t, dir, p, allFound())
	require.NoError(t, runMenu(env))
	assert.Equal(t, [][]string{{"pipeline", "worktree", "gc", "--dir", dir}}, rl.calls, "o mesmo gc da CLI")
}
