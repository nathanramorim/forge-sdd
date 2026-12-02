package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pacoteModuloTeste(t *testing.T) (caminho, sha string) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for nome, dado := range map[string]string{
		"modulo.json": `{"contrato":{"min":1},"nome":"quadro","versao":"1.0.0","binario":"quadro-bin","permissoes":["rede"]}`,
		"quadro-bin":  "#!/bin/sh\n",
	} {
		require.NoError(t, tw.WriteHeader(&tar.Header{Name: nome, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(dado))}))
		_, err := tw.Write([]byte(dado))
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	h := sha256.Sum256(buf.Bytes())
	caminho = filepath.Join(t.TempDir(), "m.tar.gz")
	require.NoError(t, os.WriteFile(caminho, buf.Bytes(), 0o644))
	return caminho, hex.EncodeToString(h[:])
}

// raizModuloTeste injeta a pasta do usuário e limpa as flags globais entre execuções.
func raizModuloTeste(t *testing.T) modulo.Raiz {
	t.Helper()
	raiz := modulo.Raiz(filepath.Join(t.TempDir(), "modulos"))
	old, oldC, oldI := moduloRaiz, moduloConfirmar, isInteractive
	moduloRaiz = func() (modulo.Raiz, error) { return raiz, nil }
	t.Cleanup(func() {
		moduloRaiz, moduloConfirmar, isInteractive = old, oldC, oldI
		_ = moduloInstalarCmd.Flags().Set("dry-run", "false")
		_ = moduloRemoverCmd.Flags().Set("dry-run", "false")
		_ = moduloAprovarCmd.Flags().Set("yes", "false")
	})
	return raiz
}

func TestModuloOcultoNaoApareceNoHelp(t *testing.T) {
	out, err := runRoot(t, "--help")
	require.NoError(t, err)
	assert.NotContains(t, out, "modulo")
	assert.True(t, moduloCmd.Hidden)
}

func TestModuloInstalarListarAprovarRemover(t *testing.T) {
	raiz := raizModuloTeste(t)
	pacote, sha := pacoteModuloTeste(t)

	out, err := runRoot(t, "modulo", "listar")
	require.NoError(t, err)
	assert.Contains(t, out, "nenhum módulo instalado")

	out, err = runRoot(t, "modulo", "instalar", "--de", pacote, "--sha256", sha, "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "nada gravado")
	_, errStat := os.Stat(string(raiz))
	assert.True(t, os.IsNotExist(errStat))

	_, err = runRoot(t, "modulo", "instalar", "--de", pacote, "--sha256", sha, "--dry-run=false")
	require.NoError(t, err)
	_, err = runRoot(t, "modulo", "instalar", "--de", pacote, "--sha256", sha, "--dry-run=false")
	require.ErrorIs(t, err, modulo.ErrJaInstalado)

	proj := projetoSemModulo(t)

	// sem terminal e com --yes: recusa
	isInteractive = func() bool { return false }
	_, err = runRoot(t, "modulo", "aprovar", "quadro", "1.0.0", "--dir", proj)
	require.ErrorIs(t, err, modulo.ErrSemTerminal)
	isInteractive = func() bool { return true }
	moduloConfirmar = func(modulo.Resumo) (bool, error) { return true, nil }
	_, err = runRoot(t, "modulo", "aprovar", "quadro", "1.0.0", "--dir", proj, "--yes")
	require.ErrorIs(t, err, modulo.ErrSemTerminal)
	_ = moduloAprovarCmd.Flags().Set("yes", "false")

	// sem-humano: recusa mesmo com terminal e menu "sim"
	constit := filepath.Join(proj, "sdd", "memory", "constitution.md")
	dados, err := os.ReadFile(constit)
	require.NoError(t, err)
	require.Contains(t, string(dados), "Modo de revisão humana")
	semHumano := bytes.ReplaceAll(dados, []byte("| Modo de revisão humana | com-humano |"), []byte("| Modo de revisão humana | sem-humano |"))
	require.NotEqual(t, dados, semHumano)
	require.NoError(t, os.WriteFile(constit, semHumano, 0o644))
	_, err = runRoot(t, "modulo", "aprovar", "quadro", "1.0.0", "--dir", proj)
	require.ErrorIs(t, err, modulo.ErrSemHumano)
	require.NoError(t, os.WriteFile(constit, dados, 0o644))

	_, err = modulo.Verificar(raiz, "quadro", "1.0.0")
	require.ErrorIs(t, err, modulo.ErrNaoAutorizado)

	out, err = runRoot(t, "modulo", "aprovar", "quadro", "1.0.0", "--dir", proj)
	require.NoError(t, err)
	assert.Contains(t, out, "autorizado")
	_, err = modulo.Verificar(raiz, "quadro", "1.0.0")
	require.NoError(t, err)

	out, err = runRoot(t, "modulo", "listar")
	require.NoError(t, err)
	assert.Contains(t, out, "quadro 1.0.0  autorizado")

	_, err = runRoot(t, "modulo", "remover", "nao-e-modulo")
	require.ErrorIs(t, err, modulo.ErrNaoInstalado)
	_, err = runRoot(t, "modulo", "remover", "quadro")
	require.NoError(t, err)
	out, err = runRoot(t, "modulo", "listar")
	require.NoError(t, err)
	assert.Contains(t, out, "nenhum módulo instalado")
}
