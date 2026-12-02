package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scriptModuloFalso grava o ambiente e os argumentos recebidos em arquivos do projeto e sai com o
// primeiro argumento, se for um dígito. Nenhum binário de terceiros roda (TST-04).
const scriptModuloFalso = `#!/bin/sh
env > "$FORGE_DIR/env.txt"
printf '%s\n' "$@" > "$FORGE_DIR/args.txt"
case "$1" in [0-9]) exit "$1";; esac
exit 0
`

const constituicaoCom = "| Módulos permitidos | %s |\n"

// moduloAutorizadoTeste instala e autoriza um módulo falso na pasta do usuário injetada.
func moduloAutorizadoTeste(t *testing.T, nome string, autorizar bool) modulo.Raiz {
	t.Helper()
	return moduloAutorizadoCom(t, nome, autorizar, `"comandos":["abrir"]`, scriptModuloFalso)
}

// moduloAutorizadoCom é moduloAutorizadoTeste com o trecho de manifesto e o script dados.
func moduloAutorizadoCom(t *testing.T, nome string, autorizar bool, trechoManifesto, script string) modulo.Raiz {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("o módulo falso é um script sh")
	}
	raiz := raizModuloTeste(t)
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	man := `{"contrato":{"min":1},"nome":"` + nome + `","versao":"1.0.0","binario":"bin-` + nome + `",` + trechoManifesto + `}`
	for n, d := range map[string]string{"modulo.json": man, "bin-" + nome: script} {
		require.NoError(t, tw.WriteHeader(&tar.Header{Name: n, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(d))}))
		_, err := tw.Write([]byte(d))
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	h := sha256.Sum256(buf.Bytes())
	pkg := filepath.Join(t.TempDir(), "m.tar.gz")
	require.NoError(t, os.WriteFile(pkg, buf.Bytes(), 0o644))
	_, err := modulo.Instalar(raiz, pkg, hex.EncodeToString(h[:]), false, modulo.Opcoes{})
	require.NoError(t, err)
	if autorizar {
		require.NoError(t, modulo.Aprovar(raiz, nome, "1.0.0", modulo.Pedido{
			RevisaoHumana: "com-humano", Terminal: true,
			Confirmar: func(modulo.Resumo) (bool, error) { return true, nil },
		}))
	}
	return raiz
}

// registrarTeste registra os módulos com as Constituições dadas e desfaz no fim do teste.
func registrarTeste(t *testing.T, dir, local, base string) {
	t.Helper()
	d := modulo.Deps{
		ConstituicaoLocal: func(string) (string, error) { return local, nil },
		ConstituicaoBase:  func(string) (string, error) { return base, nil },
	}
	t.Cleanup(registrarModulos(rootCmd, dir, d))
}

func TestHelpMostraModulosSoComModuloOk(t *testing.T) {
	proj := t.TempDir()
	sem := "| Módulos permitidos | nenhum |\n"
	com := strings.Replace(constituicaoCom, "%s", "quadro", 1)

	// Sem módulo permitido: nada de seção.
	moduloAutorizadoTeste(t, "quadro", true)
	registrarTeste(t, proj, sem, sem)
	out, err := runRoot(t, "--help")
	require.NoError(t, err)
	assert.NotContains(t, out, "Módulos")
	assert.NotContains(t, out, "quadro")
	semModulo := out

	// Permitido na base mas só na branch: não conta.
	t.Cleanup(registrarModulos(rootCmd, proj, modulo.Deps{
		ConstituicaoLocal: func(string) (string, error) { return com, nil },
		ConstituicaoBase:  func(string) (string, error) { return sem, nil },
	}))
	out, _ = runRoot(t, "--help")
	assert.Equal(t, semModulo, out)

	// Permitido, instalado mas não autorizado: nada de seção.
	moduloAutorizadoTeste(t, "quadro", false)
	registrarTeste(t, proj, com, com)
	out, _ = runRoot(t, "--help")
	assert.Equal(t, semModulo, out)

	// Permitido, instalado e autorizado: a seção aparece com o módulo.
	moduloAutorizadoTeste(t, "quadro", true)
	desfazer := registrarModulos(rootCmd, proj, modulo.Deps{
		ConstituicaoLocal: func(string) (string, error) { return com, nil },
		ConstituicaoBase:  func(string) (string, error) { return com, nil },
	})
	out, err = runRoot(t, "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "Módulos:")
	assert.Contains(t, out, "quadro")
	assert.Contains(t, out, "1.0.0")

	// Desfeito o registro, o help volta ao de antes.
	desfazer()
	out, _ = runRoot(t, "--help")
	assert.Equal(t, semModulo, out)
}

func TestComandoDoModuloRepassaArgumentos(t *testing.T) {
	proj := t.TempDir()
	moduloAutorizadoTeste(t, "quadro", true)
	t.Setenv("ANTHROPIC_API_KEY", "segredo")
	com := strings.Replace(constituicaoCom, "%s", "quadro", 1)
	registrarTeste(t, proj, com, com)

	_, err := runRoot(t, "quadro", "abrir", "--flag", "x y", "--help")
	require.NoError(t, err)
	args, err := os.ReadFile(filepath.Join(proj, "args.txt"))
	require.NoError(t, err)
	assert.Equal(t, "abrir\n--flag\nx y\n--help\n", string(args), "o forge não interpreta flags do módulo")
	env, err := os.ReadFile(filepath.Join(proj, "env.txt"))
	require.NoError(t, err)
	assert.NotContains(t, string(env), "segredo")
	assert.Contains(t, string(env), "FORGE_DIR="+proj)

	// O código de saída do módulo vira o do forge, sem ruído extra.
	_, err = runRoot(t, "quadro", "4")
	var ec exitCoder
	require.True(t, errors.As(err, &ec))
	assert.Equal(t, 4, ec.ExitCode())
	assert.Empty(t, err.Error())
}

func TestModuloNaoAtivoNaoViraComando(t *testing.T) {
	proj := t.TempDir()
	moduloAutorizadoTeste(t, "quadro", true)
	sem := "| Módulos permitidos | nenhum |\n"
	registrarTeste(t, proj, sem, sem)
	_, err := runRoot(t, "quadro", "abrir")
	require.Error(t, err)
	assert.NoFileExists(t, filepath.Join(proj, "args.txt"))
}

func TestModuloNaoSobrescreveComandoDoForge(t *testing.T) {
	proj := t.TempDir()
	moduloAutorizadoTeste(t, "doctor", true)
	com := strings.Replace(constituicaoCom, "%s", "doctor", 1)
	registrarTeste(t, proj, com, com)
	out, err := runRoot(t, "--help")
	require.NoError(t, err)
	assert.NotContains(t, out, "Módulos:")
	n := 0
	for _, c := range rootCmd.Commands() {
		if c.Name() == "doctor" {
			n++
		}
	}
	assert.Equal(t, 1, n, "o módulo não duplica nem substitui o doctor do forge")
}

func TestPrecisaCarregarModulosSoQuandoPreciso(t *testing.T) {
	assert.True(t, precisaCarregarModulos(rootCmd, nil))
	assert.True(t, precisaCarregarModulos(rootCmd, []string{"--help"}))
	assert.True(t, precisaCarregarModulos(rootCmd, []string{"quadro", "abrir"}))
	assert.False(t, precisaCarregarModulos(rootCmd, []string{"doctor"}))
	assert.False(t, precisaCarregarModulos(rootCmd, []string{"status", "--compact"}))
}
