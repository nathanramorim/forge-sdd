package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEstimarModeloHostilNaoChegaAoTerminal(t *testing.T) {
	hostis := map[string]string{
		"ansi e osc": "\x1b[2J\x1b]0;x\x07m",
		"c1":         "\u009b31mm",
		"bidi":       "\u202em\u2066\u2069\u200e\u200f\u061c",
		"separador":  "m\u2028\u2029",
	}
	for nome, modelo := range hostis {
		dir := t.TempDir()
		gravarSessoes(t, dir, 5, sessionMetrics{
			Feature: "sdd/features/feat-1-a.md", AgentPath: []string{"builder"},
			Medicao: "real", Outcome: "approved", Model: modelo,
		}, time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC))

		texto := rodarEstimar(t, dir)
		jsonOut := rodarEstimar(t, dir, "--json")
		for _, saida := range []string{texto, jsonOut} {
			for _, r := range saida {
				if r == '\n' || r == '\t' {
					continue
				}
				assert.False(t, r < 0x20 || (r >= 0x7f && r <= 0x9f), "%s: controle %U na saída", nome, r)
				assert.NotContains(t, string(r), "\u202e", nome)
			}
			assert.NotContains(t, saida, "\u2028", nome)
			assert.NotContains(t, saida, "\u200e", nome)
			assert.NotContains(t, saida, "\u061c", nome)
		}
	}
}

func TestEstimarModeloLongoELimitado(t *testing.T) {
	dir := t.TempDir()
	gravarSessoes(t, dir, 5, sessionMetrics{
		Feature: "sdd/features/feat-1-a.md", AgentPath: []string{"builder"},
		Medicao: "real", Outcome: "approved", Model: repetir("x", 5000),
	}, time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC))
	out := rodarEstimar(t, dir)
	assert.NotContains(t, out, repetir("x", 65))
}

func repetir(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}

func TestEstimarIlegiveisNoTextoENoJSON(t *testing.T) {
	dir := t.TempDir()
	metricas := layout.Metrics(dir)
	require.NoError(t, os.MkdirAll(metricas, 0o755))
	for nome, c := range map[string]string{
		"session-2026-11-01T100000Z.json": `{"feature": `,
		"session-2026-11-02T100000Z.json": `[]`,
		"session-2026-11-03T100000Z.json": ``,
	} {
		require.NoError(t, os.WriteFile(filepath.Join(metricas, nome), []byte(c), 0o600))
	}
	assert.Contains(t, rodarEstimar(t, dir), "ilegíveis: 3")

	var s struct {
		Amostra struct {
			Descartadas map[string]int `json:"descartadas"`
		} `json:"amostra"`
	}
	require.NoError(t, json.Unmarshal([]byte(rodarEstimar(t, dir, "--json")), &s))
	assert.Equal(t, 3, s.Amostra.Descartadas["ilegiveis"])
}

func TestEstimarRodapeDizOMetodoDoPercentil(t *testing.T) {
	assert.Contains(t, rodarEstimar(t, t.TempDir()), "Percentis por interpolação linear, arredondados para inteiro.")
}
