package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Linha de base byte a byte da feat-109-01 (RN-1 da 109): o que o forge imprime e os códigos de
// saída sem nenhum módulo instalado. Os goldens ficam em testdata/sem-modulo e só mudam com
// -update, depois de revisar a diferença: mudar um golden sem módulo é mudar o comportamento
// que a 109 promete não mudar.

var atualizarGoldens = flag.Bool("update", false, "regenera os goldens de testdata/sem-modulo")

const dirGoldensSemModulo = "testdata/sem-modulo"

// execucaoSemModulo é o que o usuário veria no terminal: stdout, stderr e o código de saída que o
// main() devolveria ao sistema.
type execucaoSemModulo struct {
	stdout string
	stderr string
	codigo int
}

// projetoSemModulo cria, em t.TempDir(), um projeto com o `forge init` e um commit, sem módulo
// nenhum (campo "Módulos permitidos" no padrão "nenhum").
func projetoSemModulo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	gitT(t, dir, "init", "-q", "-b", "main")
	_, err := runRoot(t, "init", dir, "--yes", "--name", "fixture", "--stack", "go", "--agent", "claude")
	require.NoError(t, err)
	gitT(t, dir, "add", "-A")
	gitT(t, dir, "commit", "-q", "-m", "base")
	return dir
}

// rodarSemModulo executa o root como o main() faz: stdout e stderr do processo e do cobra são
// capturados por inteiro e o código de saída segue a regra do main() (exitCoder, senão 1).
func rodarSemModulo(t *testing.T, args ...string) execucaoSemModulo {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	rOut, wOut, err := os.Pipe()
	require.NoError(t, err)
	rErr, wErr, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout, os.Stderr = wOut, wErr
	var bufOut, bufErr bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _, _ = io.Copy(&bufOut, rOut) }()
	go func() { defer wg.Done(); _, _ = io.Copy(&bufErr, rErr) }()

	cobraOut, errExec := runRoot(t, args...)

	require.NoError(t, wOut.Close())
	require.NoError(t, wErr.Close())
	wg.Wait()
	os.Stdout, os.Stderr = oldOut, oldErr

	res := execucaoSemModulo{stdout: bufOut.String(), stderr: bufErr.String()}
	// O cobra escreve ajuda e erro no mesmo escritor; o main() os mandaria ao terminal, então
	// entram juntos, depois do que o processo imprimiu direto.
	res.stdout += cobraOut
	if errExec != nil {
		var ec exitCoder
		if errors.As(errExec, &ec) {
			res.codigo = ec.ExitCode()
			if errExec.Error() != "" {
				res.stderr += errExec.Error() + "\n"
			}
		} else {
			res.codigo = 1
			res.stderr += errExec.Error() + "\n"
		}
	}
	return res
}

var sha7SemModulo = regexp.MustCompile(`• [0-9a-f]{7} `)

// normalizarSemModulo troca o que muda de máquina para máquina (pasta temporária, versão e o
// identificador do commit da fixture, que depende do instante em que ela foi criada).
func normalizarSemModulo(s, dir string) string {
	s = strings.ReplaceAll(s, dir, "<DIR>")
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		s = strings.ReplaceAll(s, real, "<DIR>")
	}
	s = sha7SemModulo.ReplaceAllString(s, "• <COMMIT> ")
	return strings.ReplaceAll(s, config.BinaryVersion(), "<VERSAO>")
}

func formatarSemModulo(e execucaoSemModulo, dir string) string {
	return fmt.Sprintf("== stdout ==\n%s== stderr ==\n%s== codigo ==\n%d\n",
		normalizarSemModulo(e.stdout, dir), normalizarSemModulo(e.stderr, dir), e.codigo)
}

// divergenciaGolden devolve erro se o texto difere do golden base/nome.
func divergenciaGolden(base, nome, obtido string) error {
	esperado, err := os.ReadFile(filepath.Join(base, nome))
	if err != nil {
		return fmt.Errorf("golden %s ausente; rode com -update e revise: %w", nome, err)
	}
	if string(esperado) != obtido {
		return fmt.Errorf("golden %s divergiu; sem módulo o forge deve ficar byte a byte igual:\n--- esperado\n%s\n--- obtido\n%s", nome, esperado, obtido)
	}
	return nil
}

// compararGolden confere o texto com testdata/sem-modulo/<nome>; com -update, regrava.
func compararGolden(t *testing.T, nome, obtido string) {
	t.Helper()
	if *atualizarGoldens {
		require.NoError(t, os.MkdirAll(dirGoldensSemModulo, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dirGoldensSemModulo, nome), []byte(obtido), 0o644))
		return
	}
	require.NoError(t, divergenciaGolden(dirGoldensSemModulo, nome, obtido))
}

func TestSemModuloHelpIdentico(t *testing.T) {
	dir := projetoSemModulo(t)
	e := rodarSemModulo(t, "--help")
	assert.Equal(t, 0, e.codigo)
	assert.NotContains(t, e.stdout, "Módulos")
	compararGolden(t, "help.golden", formatarSemModulo(e, dir))
}

func TestSemModuloDoctorIdentico(t *testing.T) {
	dir := projetoSemModulo(t)
	e := rodarSemModulo(t, "doctor", "--harness", "--json", dir)
	assert.NotContains(t, e.stdout, "modulos")
	compararGolden(t, "doctor-harness-json.golden", formatarSemModulo(e, dir))
}

func TestSemModuloStatusIdentico(t *testing.T) {
	dir := projetoSemModulo(t)
	e := rodarSemModulo(t, "status", "--compact", "--sem-reconciliar", "--dir", dir)
	assert.Equal(t, 0, e.codigo)
	compararGolden(t, "status-compact.golden", formatarSemModulo(e, dir))
}

func TestSemModuloComandoDesconhecidoIdentico(t *testing.T) {
	dir := projetoSemModulo(t)
	e := rodarSemModulo(t, "project", "listar")
	assert.Equal(t, 1, e.codigo)
	assert.Contains(t, e.stdout+e.stderr, `unknown command "project"`)
	compararGolden(t, "comando-desconhecido.golden", formatarSemModulo(e, dir))
}

func TestSemModuloCodigosDeSaidaIdenticos(t *testing.T) {
	dir := projetoSemModulo(t)
	vazio := t.TempDir()
	casos := []struct {
		nome   string
		args   []string
		codigo int
	}{
		{"help", []string{"--help"}, 0},
		{"version", []string{"version"}, 0},
		{"status-compact", []string{"status", "--compact", "--sem-reconciliar", "--dir", dir}, 0},
		{"doctor-harness-saudavel", []string{"doctor", "--harness", "--json", dir}, 0},
		{"doctor-harness-falha", []string{"doctor", "--harness", "--json", vazio}, 3},
		{"comando-desconhecido", []string{"project"}, 1},
		{"flag-desconhecida", []string{"status", "--nao-existe"}, 1},
	}
	var linhas strings.Builder
	for _, c := range casos {
		e := rodarSemModulo(t, c.args...)
		assert.Equal(t, c.codigo, e.codigo, c.nome)
		fmt.Fprintf(&linhas, "%s: %d\n", c.nome, e.codigo)
	}
	compararGolden(t, "codigos-de-saida.golden", linhas.String())
}

// TestGoldenDivergenteReprova (TST-03): um byte trocado num golden, em cópia temporária, faz a
// comparação reprovar; sem isso os testes acima passariam mesmo com a comparação frouxa.
func TestGoldenDivergenteReprova(t *testing.T) {
	original, err := os.ReadFile(filepath.Join(dirGoldensSemModulo, "codigos-de-saida.golden"))
	require.NoError(t, err)
	require.NotEmpty(t, original)
	require.NoError(t, divergenciaGolden(dirGoldensSemModulo, "codigos-de-saida.golden", string(original)),
		"o golden íntegro devia passar")

	copia := t.TempDir()
	adulterado := append([]byte(nil), original...)
	adulterado[0] ^= 0x01
	require.NoError(t, os.WriteFile(filepath.Join(copia, "g.golden"), adulterado, 0o644))

	assert.Error(t, divergenciaGolden(copia, "g.golden", string(original)),
		"um golden com um byte trocado devia reprovar a comparação")
	assert.Error(t, divergenciaGolden(copia, "inexistente.golden", string(original)),
		"golden ausente devia reprovar")
}
