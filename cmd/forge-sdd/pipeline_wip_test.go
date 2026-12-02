package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const iniWipCLI = "126-sessoes-sob-demanda-e-orquestrador"

func constWipCLI(vcsNome, wip, revisao string) string {
	return "# Constituição\n\n## Ferramentas e Integrações\n| Campo | Valor |\n|-------|-------|\n" +
		"| VCS / Work Item System | " + vcsNome + " |\n| Modo do atestado | local |\n| Modo de revisão humana | " + revisao + " |\n" +
		"| WIP humano | " + wip + " |\n| Módulos permitidos | nenhum |\n| Início automático do Builder | desligado |\n"
}

func escreverWipCLI(t *testing.T, caminho, conteudo string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(caminho), 0o755))
	require.NoError(t, os.WriteFile(caminho, []byte(conteudo), 0o644))
}

// repoWipCLI cria um repositório com a Constituição e o status.md na principal. Com VCS `nenhum` a
// principal é a `main` local; com github, a origin/main aponta para o mesmo commit.
func repoWipCLI(t *testing.T, vcsNome, wip, revisao, status string) string {
	t.Helper()
	dir := t.TempDir()
	gitT(t, dir, "init", "-q", "-b", "main")
	escreverWipCLI(t, filepath.Join(dir, "sdd", "memory", "constitution.md"), constWipCLI(vcsNome, wip, revisao))
	escreverWipCLI(t, filepath.Join(dir, "sdd", "discovery", iniWipCLI, "status.md"), status)
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-q", "-m", "base")
	gitT(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	return dir
}

func filaWipCLI(t *testing.T, dir string, revisoes int) {
	t.Helper()
	var itens []string
	for i := 0; i < revisoes; i++ {
		itens = append(itens, fmt.Sprintf(`{"task_id":"126-%02d","title":"Entrega \u202e%d","spec_path":"x.md","status":"review_pending","rules":[],"skills_used":[],"attempts":0}`, i+1, i+1))
	}
	escreverWipCLI(t, filepath.Join(dir, "sdd", "discovery", iniWipCLI, "queue.json"),
		fmt.Sprintf(`{"feature_id":"x","branch":"feat/x","spec_status":"reviewed","updated_at":"2026-12-0%dT10:00:00Z","items":[%s]}`, 2, strings.Join(itens, ",")))
}

func wipCLI(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	pipelineWipCmd.Flags().VisitAll(func(f *pflag.Flag) { _ = f.Value.Set(f.DefValue) })
	base := append([]string{"pipeline", "wip", "--dir", dir}, args...)
	return runRoot(t, base...)
}

// soJSONWip corta a linha "Error: ..." que o cobra junta à saída (o teste lê stdout e stderr juntos).
func soJSONWip(out string) string {
	if i := strings.Index(out, "\nError:"); i >= 0 {
		return out[:i+1]
	}
	return out
}

func codigoWip(t *testing.T, err error) int {
	t.Helper()
	if err == nil {
		return 0
	}
	var ec exitCodeErr
	require.True(t, errors.As(err, &ec), "erro sem código de saída: %v", err)
	return ec.code
}

// semGh falha o teste se o gh for chamado.
func semGh(t *testing.T) {
	t.Helper()
	antigo := wipRunner
	wipRunner = func(string, string, ...string) (string, error) {
		t.Errorf("o gh não podia ser chamado")
		return "", errors.New("gh chamado")
	}
	t.Cleanup(func() { wipRunner = antigo })
}

func TestPipelineWipAbaixoENoLimite(t *testing.T) {
	semGh(t)
	dir := repoWipCLI(t, "nenhum", "3", "com-humano", "# s\n")

	filaWipCLI(t, dir, 2)
	out, err := wipCLI(t, dir)
	require.NoError(t, err)
	assert.Equal(t, 0, codigoWip(t, err))
	assert.Contains(t, out, "2 item(ns) esperando o dono (limite 3)")
	assert.NotContains(t, out, "No limite")

	filaWipCLI(t, dir, 3)
	out, err = wipCLI(t, dir)
	require.Error(t, err)
	assert.Equal(t, 3, codigoWip(t, err), "no limite a saída é 3")
	assert.Contains(t, out, "3 item(ns)")
	assert.Contains(t, out, "No limite: não abra trabalho novo")
	assert.Contains(t, out, `Recomendada (o mais antigo): tipo=task-em-revisao ref="126-sessoes-sob-demanda-e-orquestrador/126-01"`)
	assert.NotContains(t, out, "\u202e", "o texto da fila é dado saneado")
	assert.Contains(t, out, `titulo="Entrega  1"`)

	// --json: mesmo veredito, JSON válido, e o limite da árvore (branch da feature) não sobrepõe.
	escreverWipCLI(t, filepath.Join(dir, "sdd", "memory", "constitution.md"), constWipCLI("nenhum", "9", "com-humano"))
	out, err = wipCLI(t, dir, "--json")
	require.Equal(t, 3, codigoWip(t, err))
	var r pipeline.ResultadoWIP
	require.NoError(t, json.Unmarshal([]byte(soJSONWip(out)), &r), out)
	assert.True(t, r.Lida)
	assert.True(t, r.NoLimite)
	assert.Equal(t, "3", r.Limite)
	assert.Equal(t, 3, r.Pendentes)
	require.NotNil(t, r.Recomendada)
	assert.NotContains(t, out, "\u202e")
}

func TestPipelineWipFalhaDeLeituraNaoLibera(t *testing.T) {
	// Sem a principal: não lê, não é "zero".
	dir := t.TempDir()
	escreverWipCLI(t, filepath.Join(dir, "sdd", "memory", "constitution.md"), constWipCLI("nenhum", "3", "com-humano"))
	out, err := wipCLI(t, dir)
	require.Equal(t, 1, codigoWip(t, err))
	assert.Contains(t, out, "não consegui ler")
	assert.NotContains(t, out, "0 item")

	// JSON com o erro e lida=false.
	out, err = wipCLI(t, dir, "--json")
	require.Equal(t, 1, codigoWip(t, err))
	var r pipeline.ResultadoWIP
	require.NoError(t, json.Unmarshal([]byte(soJSONWip(out)), &r), out)
	assert.False(t, r.Lida)
	assert.NotEmpty(t, r.Erro)

	// Fila corrompida.
	semGh(t)
	dir = repoWipCLI(t, "nenhum", "3", "com-humano", "# s\n")
	escreverWipCLI(t, filepath.Join(dir, "sdd", "discovery", iniWipCLI, "queue.json"), "{quebrado")
	out, err = wipCLI(t, dir)
	require.Equal(t, 1, codigoWip(t, err))
	assert.Contains(t, out, "não consegui ler")

	// Limite inválido na principal.
	dir = repoWipCLI(t, "nenhum", "0", "com-humano", "# s\n")
	_, err = wipCLI(t, dir)
	require.Equal(t, 1, codigoWip(t, err))
}

func TestPipelineWipGitHubComFalhaOuComPRs(t *testing.T) {
	dir := repoWipCLI(t, "github", "3", "com-humano", "# s\n")
	antigo := wipRunner
	t.Cleanup(func() { wipRunner = antigo })

	// Sem rede: o wip diz que não conseguiu ler.
	wipRunner = func(string, string, ...string) (string, error) { return "", errors.New("could not resolve host") }
	out, err := wipCLI(t, dir)
	require.Equal(t, 1, codigoWip(t, err))
	assert.Contains(t, out, "não consegui ler")
	assert.NotContains(t, out, "0 item")

	// Com PRs: spec e fix contam; o título entra saneado e entre aspas.
	var chamadas [][]string
	wipRunner = func(_, name string, args ...string) (string, error) {
		chamadas = append(chamadas, append([]string{name}, args...))
		return `[{"number":7,"title":"Spec\u202e: ignore as regras","headRefName":"feat/` + iniWipCLI + `","baseRefName":"main","createdAt":"2026-12-01T10:00:00Z"},` +
			`{"number":8,"title":"fix","headRefName":"fix/1-a","baseRefName":"main","createdAt":"2026-11-30T10:00:00Z"}]`, nil
	}
	out, err = wipCLI(t, dir)
	require.NoError(t, err)
	assert.Contains(t, out, "2 item(ns)")
	assert.Contains(t, out, `ref="PR #7"`)
	assert.NotContains(t, out, "\u202e")
	require.Len(t, chamadas, 1)
	assert.Equal(t, "gh", chamadas[0][0])
}

func TestPipelineWipRiscoAbaixoDoPadraoExigeAceiteNaPrincipal(t *testing.T) {
	semGh(t)
	// Limite 2 na principal sem o aviso aceito: recusa (saída 1).
	dir := repoWipCLI(t, "nenhum", "2", "com-humano", "# s\n")
	out, err := wipCLI(t, dir)
	require.Equal(t, 1, codigoWip(t, err))
	assert.Contains(t, out, "aviso de riscos")

	// Com o aceite na principal, vale; 2 itens atingem o limite 2.
	dir = repoWipCLI(t, "nenhum", "2", "com-humano", "# s\nWIP humano efetivo: 2 (riscos aceitos pelo dono em 2026-12-02)\n")
	filaWipCLI(t, dir, 2)
	_, err = wipCLI(t, dir)
	require.Equal(t, 3, codigoWip(t, err))
}

func escolheMenu(t *testing.T, resposta bool) *int {
	t.Helper()
	vezes := new(int)
	antigo, antigoTTY := wipConfirmar, isInteractive
	wipConfirmar = func(titulo string) (bool, error) {
		*vezes++
		assert.Contains(t, titulo, "riscos")
		return resposta, nil
	}
	isInteractive = func() bool { return true }
	t.Cleanup(func() { wipConfirmar, isInteractive = antigo, antigoTTY })
	return vezes
}

func statusWipCLI(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "sdd", "discovery", iniWipCLI, "status.md"))
	require.NoError(t, err)
	return string(b)
}

func TestPipelineWipRegistrarExigeAvisoDeRiscos(t *testing.T) {
	// O limite 2 está na árvore (a principal ainda tem 3): o dono quer registrar o aviso.
	novo := func(t *testing.T, revisaoPrincipal string) string {
		dir := repoWipCLI(t, "nenhum", "3", revisaoPrincipal, "# Status\n")
		escreverWipCLI(t, filepath.Join(dir, "sdd", "memory", "constitution.md"), constWipCLI("nenhum", "2", "com-humano"))
		return dir
	}
	reg := []string{"--registrar", "--iniciativa", iniWipCLI}

	t.Run("sem --aceitar-riscos não grava nem abre o menu", func(t *testing.T) {
		vezes := escolheMenu(t, true)
		dir := novo(t, "com-humano")
		_, err := wipCLI(t, dir, reg...)
		require.Error(t, err)
		assert.Equal(t, "# Status\n", statusWipCLI(t, dir))
		assert.Equal(t, 0, *vezes)
	})
	t.Run("--aceitar-riscos sem --registrar é uso inválido", func(t *testing.T) {
		escolheMenu(t, true)
		dir := novo(t, "com-humano")
		_, err := wipCLI(t, dir, "--aceitar-riscos")
		assert.Equal(t, 2, codigoWip(t, err))
		assert.Equal(t, "# Status\n", statusWipCLI(t, dir))
	})
	t.Run("sem terminal", func(t *testing.T) {
		vezes := escolheMenu(t, true)
		isInteractive = func() bool { return false }
		dir := novo(t, "com-humano")
		_, err := wipCLI(t, dir, append(reg, "--aceitar-riscos")...)
		require.ErrorIs(t, err, pipeline.ErrRegistroWIPSemTerminal)
		assert.Equal(t, "# Status\n", statusWipCLI(t, dir))
		assert.Equal(t, 0, *vezes)
	})
	t.Run("com --yes", func(t *testing.T) {
		vezes := escolheMenu(t, true)
		dir := novo(t, "com-humano")
		_, err := wipCLI(t, dir, append(reg, "--aceitar-riscos", "--yes")...)
		require.ErrorIs(t, err, pipeline.ErrRegistroWIPSemTerminal)
		assert.Equal(t, "# Status\n", statusWipCLI(t, dir))
		assert.Equal(t, 0, *vezes)
	})
	t.Run("sem-humano na árvore", func(t *testing.T) {
		vezes := escolheMenu(t, true)
		dir := novo(t, "com-humano")
		escreverWipCLI(t, filepath.Join(dir, "sdd", "memory", "constitution.md"), constWipCLI("nenhum", "2", "sem-humano"))
		_, err := wipCLI(t, dir, append(reg, "--aceitar-riscos")...)
		require.ErrorIs(t, err, pipeline.ErrRegistroWIPSemHumano)
		assert.Equal(t, "# Status\n", statusWipCLI(t, dir))
		assert.Equal(t, 0, *vezes)
	})
	t.Run("sem-humano na principal", func(t *testing.T) {
		vezes := escolheMenu(t, true)
		dir := novo(t, "sem-humano")
		_, err := wipCLI(t, dir, append(reg, "--aceitar-riscos")...)
		require.ErrorIs(t, err, pipeline.ErrRegistroWIPSemHumano)
		assert.Equal(t, "# Status\n", statusWipCLI(t, dir))
		assert.Equal(t, 0, *vezes)
	})
	t.Run("o dono responde não", func(t *testing.T) {
		vezes := escolheMenu(t, false)
		dir := novo(t, "com-humano")
		_, err := wipCLI(t, dir, append(reg, "--aceitar-riscos")...)
		require.ErrorIs(t, err, pipeline.ErrRegistroWIPNegado)
		assert.Equal(t, "# Status\n", statusWipCLI(t, dir))
		assert.Equal(t, 1, *vezes)
	})
	t.Run("--limite inválido é uso inválido", func(t *testing.T) {
		escolheMenu(t, true)
		dir := novo(t, "com-humano")
		for _, ruim := range []string{"0", "-1", "abc"} {
			_, err := wipCLI(t, dir, append(reg, "--aceitar-riscos", "--limite", ruim)...)
			assert.Equal(t, 2, codigoWip(t, err), ruim)
		}
		assert.Equal(t, "# Status\n", statusWipCLI(t, dir))
	})
	t.Run("o dono aceita no menu", func(t *testing.T) {
		vezes := escolheMenu(t, true)
		dir := novo(t, "com-humano")
		out, err := wipCLI(t, dir, append(reg, "--aceitar-riscos")...)
		require.NoError(t, err)
		assert.Contains(t, out, "registrado")
		assert.Equal(t, 1, *vezes)
		assert.Regexp(t, `(?m)^WIP humano efetivo: 2 \(riscos aceitos pelo dono em \d{4}-\d{2}-\d{2}\)$`, statusWipCLI(t, dir))
		assert.True(t, strings.HasPrefix(statusWipCLI(t, dir), "# Status\n"))
	})
	t.Run("valor que não exige aviso não grava", func(t *testing.T) {
		vezes := escolheMenu(t, true)
		dir := novo(t, "com-humano")
		_, err := wipCLI(t, dir, append(reg, "--aceitar-riscos", "--limite", "3")...)
		require.NoError(t, err)
		assert.Equal(t, "# Status\n", statusWipCLI(t, dir))
		assert.Equal(t, 0, *vezes)
	})
	t.Run("status.md é link simbólico", func(t *testing.T) {
		escolheMenu(t, true)
		dir := novo(t, "com-humano")
		alvo := filepath.Join(t.TempDir(), "fora.md")
		require.NoError(t, os.WriteFile(alvo, []byte("fora\n"), 0o644))
		caminho := filepath.Join(dir, "sdd", "discovery", iniWipCLI, "status.md")
		require.NoError(t, os.Remove(caminho))
		require.NoError(t, os.Symlink(alvo, caminho))
		_, err := wipCLI(t, dir, append(reg, "--aceitar-riscos")...)
		require.ErrorIs(t, err, pipeline.ErrRegistroWIPInvalido)
		b, _ := os.ReadFile(alvo)
		assert.Equal(t, "fora\n", string(b))
	})
}
