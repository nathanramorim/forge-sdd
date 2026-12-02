package monitor

import (
	"path/filepath"
	"strings"
)

// ClassificarSessao infere o tipo de item (discovery/fix/feature/outro) a partir
// do caminho relativo gravado em SessionMetrics.Feature, sem exigir um campo
// novo no schema nem migração das métricas já gravadas (feat-55-01; movida de
// cmd/ para cá na feat-110-02, ARQ-01).
func ClassificarSessao(feature string) string {
	feature = filepath.ToSlash(feature)
	switch {
	case strings.Contains(feature, "sdd/discovery/"):
		return "discovery"
	case strings.Contains(feature, "sdd/features/") && strings.HasPrefix(filepath.Base(feature), "fix-"):
		return "fix"
	case strings.Contains(feature, "sdd/features/"):
		return "feature"
	default:
		return "outro"
	}
}
