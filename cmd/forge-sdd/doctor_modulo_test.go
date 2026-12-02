package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// scriptModuloDoctor grava um marcador no projeto quando roda a capacidade doctor. Nenhum binário
// de terceiros roda e nada usa a rede (TST-04).
const scriptModuloDoctor = `#!/bin/sh
if [ "$1" = "doctor" ]; then
  : > "$FORGE_DIR/rodou"
  printf '{"checagens":[{"id":"disco","status":"ok","detalhe":"feito"}]}'
fi
exit 0
`

// moduloComDoctorNaPastaPadrao instala e autoriza o módulo na pasta que o doctor real resolve
// (os.UserConfigDir), apontada para um t.TempDir por variáveis de ambiente.
func moduloComDoctorNaPastaPadrao(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("o módulo falso é um script sh")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("AppData", filepath.Join(home, "AppData"))
	raiz, err := modulo.RaizPadrao()
	require.NoError(t, err)
	require.Contains(t, string(raiz), home, "a pasta do usuário do teste está isolada")

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	man := `{"contrato":{"min":1},"nome":"quadro","versao":"1.0.0","binario":"bin-quadro","capacidades":["doctor"]}`
	for n, d := range map[string]string{"modulo.json": man, "bin-quadro": scriptModuloDoctor} {
		require.NoError(t, tw.WriteHeader(&tar.Header{Name: n, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(d))}))
		_, err := tw.Write([]byte(d))
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	h := sha256.Sum256(buf.Bytes())
	pkg := filepath.Join(t.TempDir(), "m.tar.gz")
	require.NoError(t, os.WriteFile(pkg, buf.Bytes(), 0o600))
	_, err = modulo.Instalar(raiz, pkg, hex.EncodeToString(h[:]), false, modulo.Opcoes{})
	require.NoError(t, err)
	require.NoError(t, modulo.Aprovar(raiz, "quadro", "1.0.0", modulo.Pedido{
		RevisaoHumana: "com-humano", Terminal: true,
		Confirmar: func(modulo.Resumo) (bool, error) { return true, nil },
	}))
}

func TestDoctorExecutaModuloSoPelaLinhaDeComandoNaoPeloMCP(t *testing.T) {
	moduloComDoctorNaPastaPadrao(t)
	dir := repoComOrigem(t, constQuadro) // permitido na principal e na árvore
	marca := filepath.Join(dir, "rodou")

	// MCP: mostra o estado, nunca executa.
	data, err := mcpDiagnostico(dir)
	require.NoError(t, err)
	assert.Contains(t, string(data), "modulos:quadro@1.0.0", "o estado do módulo aparece")
	assert.NotContains(t, string(data), "modulo:quadro:disco")
	assert.NoFileExists(t, marca, "o forge_doctor pelo MCP não executa módulo")

	// Linha de comando: executa a capacidade doctor.
	out, _ := runRoot(t, "doctor", "--harness", "--dir", dir)
	t.Cleanup(func() {
		_ = doctorCmd.Flags().Set("harness", "false")
		_ = doctorCmd.Flags().Set("dir", ".")
	})
	assert.FileExists(t, marca, "o forge doctor executa a capacidade doctor do módulo")
	assert.Contains(t, out, "modulo:quadro:disco")
}
