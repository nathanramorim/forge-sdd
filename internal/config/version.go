package config

import (
	"strings"
	"sync/atomic"
)

var binaryVersion atomic.Value

// SetBinaryVersion registra a versão do binário (injetada por ldflags em main.version).
func SetBinaryVersion(v string) {
	binaryVersion.Store(v)
}

// BinaryVersion devolve a versão do binário; "dev" quando ninguém a registrou. É a única fonte
// de versão em telemetria, ACP e defaults (DUP-04).
func BinaryVersion() string {
	if v, _ := binaryVersion.Load().(string); v != "" {
		return v
	}
	return "dev"
}

// VersaoMenor diz se a < b, tratando um sufixo de pré-lançamento (-beta) como anterior à versão
// final; CompareVersions ignora o sufixo e não serve sozinha. Casa única da comparação de versão
// (doctor e monitor; DUP-01).
func VersaoMenor(a, b string) bool {
	if c := CompareVersions(a, b); c != 0 {
		return c < 0
	}
	preA := strings.Contains(a, "-")
	preB := strings.Contains(b, "-")
	if preA != preB {
		return preA
	}
	return preA && a < b
}

// VersaoComparavel é falso para versão vazia e para "dev" (binário de desenvolvimento), que
// nunca bloqueia nem é bloqueado.
func VersaoComparavel(v string) bool {
	v = strings.TrimSpace(v)
	return v != "" && v != "dev"
}
