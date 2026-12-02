package main

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func codigoDeSaida(err error) int {
	var ec exitCoder
	if errors.As(err, &ec) {
		return ec.ExitCode()
	}
	if err != nil {
		return 1
	}
	return 0
}

func TestPipelineVerificarSaidaDeUsoInvalidoEh2(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"pipeline", "verificar", "--dir", dir},
		{"pipeline", "verificar", "--dir", dir, "--ponto", "tudo"},
		{"pipeline", "verificar", "--dir", dir, "--ponto", "entrega"},
		{"pipeline", "verificar", "--dir", dir, "--ponto", "spec", "--feature", "feat-1-1"},
	} {
		_, err := runRoot(t, args...)
		require.Error(t, err, "%v", args)
		assert.Equal(t, 2, codigoDeSaida(err), "%v", args)
	}
}
