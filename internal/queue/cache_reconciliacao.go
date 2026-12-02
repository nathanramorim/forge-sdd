package queue

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/atomico"
	"github.com/forge-sdd/cli/internal/layout"
)

// Validade do cache da reconciliação do forge status (feat-119-01b): 10 min depois de uma
// consulta feita, 2 min depois de uma consulta pulada (sem gh, sem rede, prazo, VCS nenhum).
const (
	ValidadeCacheReconciliacao = 10 * time.Minute
	ValidadeCachePulada        = 2 * time.Minute
	arquivoCacheReconciliacao  = "reconciliacao.json"
)

// CacheReconciliacao é o registro da última consulta ao GitHub feita pelo forge status: a digital
// das candidatas no momento, o instante (RFC 3339) e se a consulta foi pulada.
type CacheReconciliacao struct {
	Digital string `json:"digital"`
	Quando  string `json:"quando"`
	Pulada  bool   `json:"pulada"`
}

// CaminhoCacheReconciliacao é .forge/runtime/reconciliacao.json (fora do git).
func CaminhoCacheReconciliacao(dir string) string {
	return filepath.Join(layout.ForgeRuntime(dir), arquivoCacheReconciliacao)
}

// DigitalDasCandidatas devolve o SHA-256 das tasks candidatas à reconciliação (iniciativa, task,
// status e PR, ordenados) e quantas são. As candidatas são as mesmas de Reconciliar; iniciativa
// vazia vale todas as ativas.
func DigitalDasCandidatas(dir, iniciativa string) (string, int, error) {
	cands, _, err := candidatas(dir, iniciativa)
	if err != nil {
		return "", 0, err
	}
	linhas := make([]string, 0, len(cands))
	for _, c := range cands {
		linhas = append(linhas, fmt.Sprintf("%s\x1f%s\x1f%s\x1f%d", c.ini, c.item.TaskID, c.item.Status, c.item.PR))
	}
	sort.Strings(linhas)
	soma := sha256.Sum256([]byte(strings.Join(linhas, "\x1e")))
	return hex.EncodeToString(soma[:]), len(cands), nil
}

// LerCache lê o cache da reconciliação; ausente ou ilegível devolve false (vale consultar).
func LerCache(dir string) (CacheReconciliacao, bool) {
	var c CacheReconciliacao
	data, err := os.ReadFile(CaminhoCacheReconciliacao(dir))
	if err != nil {
		return c, false
	}
	if err := json.Unmarshal(data, &c); err != nil || c.Digital == "" {
		return CacheReconciliacao{}, false
	}
	return c, true
}

// GravarCache grava o cache da reconciliação de forma atômica.
func GravarCache(dir string, c CacheReconciliacao) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return atomico.GravarArquivo(CaminhoCacheReconciliacao(dir), append(data, '\n'), 0o644)
}

// CacheValido diz se o cache dispensa a consulta: mesma digital e consulta recente (10 min; 2 min
// se pulada). Instante ilegível ou no futuro invalida.
func CacheValido(c CacheReconciliacao, digital string, agora time.Time) bool {
	if c.Digital == "" || c.Digital != digital {
		return false
	}
	quando, err := time.Parse(time.RFC3339, c.Quando)
	if err != nil {
		return false
	}
	idade := agora.Sub(quando)
	validade := ValidadeCacheReconciliacao
	if c.Pulada {
		validade = ValidadeCachePulada
	}
	return idade >= 0 && idade < validade
}
