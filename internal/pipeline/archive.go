package pipeline

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/queue"
)

// ArchiveResult resume o resultado do auto-archive de uma iniciativa (CA-04).
type ArchiveResult struct {
	Archived      bool     `json:"archived"`
	Initiative    string   `json:"initiative"`
	Reason        string   `json:"reason,omitempty"`
	SourceDir     string   `json:"source_dir,omitempty"`
	ArchiveDir    string   `json:"archive_dir,omitempty"`
	MovedFiles    []string `json:"moved_files,omitempty"`
	TelemetryPath string   `json:"telemetry_path,omitempty"`
	Avisos        []string `json:"avisos,omitempty"`
}

// archiveGit é o git do archive automático; nil usa o git real (os testes trocam).
var archiveGit queue.GitFunc

// CheckAndAutoArchive roda quando um job é aprovado. Sem pendência na iniciativa: com `origem: toca-ai`
// na fila (gravada pelo motor do /toca-ai) arquiva sozinho, com as mesmas guardas do `forge archive`;
// nas demais, só avisa "pronta para arquivar" no inbox (ADR-0014 D-4).
func CheckAndAutoArchive(dir string, job bus.Job, now time.Time, ncfg config.NotificationsConfig, deps notify.Deps) (*ArchiveResult, error) {
	initID := job.Initiative
	if initID == "" {
		initID = job.Feature
	}
	if initID == "" {
		return &ArchiveResult{Archived: false, Reason: "sem identificação de iniciativa no job"}, nil
	}
	initDir, found := resolveInitiativeDir(dir, initID)
	if !found {
		return &ArchiveResult{Archived: false, Reason: "diretório da iniciativa não encontrado"}, nil
	}
	name := filepath.Base(initDir)
	if reason := pendingReason(dir, name); reason != "" {
		return &ArchiveResult{Initiative: name, Reason: reason}, nil
	}
	if q, _ := queue.LoadInitiative(dir, name); q != nil && q.Origem == queue.OrigemTocaAi {
		return AutoArchiveInitiative(dir, name, now, archiveGit)
	}
	n := notify.Notification{
		Type: notify.TypeInfo, Title: "Iniciativa pronta para arquivar: " + name,
		Message: "Todas as tasks foram aprovadas. Na branch da iniciativa, rode: forge archive --initiative " + name,
		Feature: job.Feature, JobID: job.ID, ID: notificationID(job.ID, "arquivar"),
	}
	if _, err := notify.Dispatch(dir, ncfg, n, deps); err != nil {
		return nil, err
	}
	return &ArchiveResult{Initiative: name, Reason: "pronta para arquivar (aviso enviado)"}, nil
}

// pendingReason devolve por que a iniciativa não pode ser arquivada; vazio quando não há pendência.
// Pendente é task da fila fora de concluída (queue.Concluida) e fix de fixes/ que segura a
// iniciativa (queue.EstadoDoFix); fix em rascunho não segura e vai junto para o arquivo.
func pendingReason(dir, name string) string {
	// Load da fila respeita o estado por feature (state/<sid>.json) quando a pasta existe.
	q, err := queue.LoadForInitiative(dir, name)
	if err != nil {
		return fmt.Sprintf("não consegui ler a fila da iniciativa: %v", err)
	}
	for _, it := range q.Items {
		if !queue.Concluida(it.Status) {
			return fmt.Sprintf("tarefa %s ainda pendente (status: %s)", it.TaskID, it.Status)
		}
	}
	return fixQueSegura(dir, name, q.Items)
}

// AutoArchiveInitiative move sdd/discovery/<id> para sdd/archive/discovery/<id> (a origem deixa de
// existir), registra uma linha no progress-log e grava uma telemetria com os totais reais. É
// idempotente. Só vale na branch da iniciativa e sem task ou fix pendente; senão recusa com o motivo.
// git é injetável nos testes; nil usa o git real.
func AutoArchiveInitiative(dir, initiativeID string, now time.Time, git queue.GitFunc) (*ArchiveResult, error) {
	initDir, found := resolveInitiativeDir(dir, initiativeID)
	if !found {
		if archived := archivedDir(dir, initiativeID); archived != "" {
			return &ArchiveResult{Initiative: filepath.Base(archived), ArchiveDir: archived, Reason: "já arquivada"}, nil
		}
		return &ArchiveResult{Archived: false, Reason: "diretório da iniciativa não encontrado"}, nil
	}
	name := filepath.Base(initDir)

	if reason := pendingReason(dir, name); reason != "" {
		return &ArchiveResult{Initiative: name, Reason: reason}, nil
	}
	if git == nil {
		git = queue.RunGit
	}
	if reason := branchGuard(dir, name, git); reason != "" {
		return &ArchiveResult{Initiative: name, Reason: reason}, nil
	}

	archiveTarget := filepath.Join(layout.Archive(dir), layout.DiscoveryDirName, name)
	if err := os.MkdirAll(filepath.Dir(archiveTarget), 0o755); err != nil {
		return nil, fmt.Errorf("falha ao criar pasta de arquivo %s: %w", filepath.Dir(archiveTarget), err)
	}
	var movedFiles []string
	if entries, err := os.ReadDir(initDir); err == nil {
		for _, e := range entries {
			movedFiles = append(movedFiles, e.Name())
		}
	}
	// Os totais saem antes do move: a telemetria da iniciativa continua em sdd/.metrics.
	totals := initiativeTotals(dir, name)
	avisos := avisosDeRascunho(dir, name)
	if err := moveDirFn(initDir, archiveTarget); err != nil {
		return nil, fmt.Errorf("falha ao mover %s para %s: %w", initDir, archiveTarget, err)
	}
	// A linha "arquivada" só nasce com o move confirmado: origem ausente e destino presente (ADR-0018).
	if _, err := os.Stat(initDir); !os.IsNotExist(err) || archivedDir(dir, name) == "" {
		return nil, fmt.Errorf("move de %s não confirmado: a origem ainda existe ou o destino %s está ausente", initDir, archiveTarget)
	}

	memDir := layout.Memory(dir)
	if err := os.MkdirAll(memDir, 0o755); err != nil {
		return nil, fmt.Errorf("falha ao criar %s: %w", memDir, err)
	}
	progressLog := filepath.Join(memDir, ProgressLogName)
	entryLine := fmt.Sprintf("- %s: Iniciativa %s concluída e arquivada com sucesso.\n", now.Format("2006-01-02"), name)
	has, err := logHasArchive(progressLog, name)
	if err != nil {
		return nil, err
	}
	if !has {
		if err := appendToFile(progressLog, entryLine); err != nil {
			return nil, fmt.Errorf("falha ao registrar o arquivamento em %s: %w", progressLog, err)
		}
	}

	metric := monitor.SessionMetrics{
		Schema:              "forge-sdd/metrics/1.0",
		Feature:             filepath.ToSlash(filepath.Join("sdd", "archive", "discovery", name, "status.md")),
		Phase:               name,
		AgentPath:           []string{"archive"},
		Outcome:             "approved",
		CriterioAtendido:    true,
		TokensInput:         totals.Real.TokensInput,
		TokensOutput:        totals.Real.TokensOutput,
		TokensCacheRead:     totals.Real.TokensCacheRead,
		TokensCacheCreation: totals.Real.TokensCacheCreation,
		Turns:               totals.Real.Turns,
		CostUSDTabela:       totals.Real.CostUSDTabela,
		Medicao:             monitor.MedicaoResumo,
		SddVersion:          config.BinaryVersion(),
	}
	tPath, err := monitor.RecordSessionMetrics(dir, metric, now)
	if err != nil {
		return nil, fmt.Errorf("falha ao gravar telemetria do auto-archive: %w", err)
	}

	return &ArchiveResult{
		Archived:      true,
		Initiative:    name,
		SourceDir:     initDir,
		ArchiveDir:    archiveTarget,
		MovedFiles:    movedFiles,
		TelemetryPath: tPath,
		Avisos:        avisos,
	}, nil
}

// branchGuard exige estar na branch principal (base_branch do forge.json, padrão main), onde a spec e
// os estados por feature já foram mesclados, ou, em iniciativa antiga, na branch da própria iniciativa;
// vazio quando está. A fila de outra branch nunca é lida (Decisão xvi).
func branchGuard(dir, name string, git queue.GitFunc) string {
	branch, err := git(dir, "rev-parse", "--abbrev-ref", "HEAD")
	branch = strings.TrimSpace(branch)
	if err != nil || branch == "" {
		return "não consegui saber a branch atual; rode na branch principal"
	}
	base := config.DefaultForgeConfig().BaseBranch
	if cfg, found, cerr := config.LoadForgeConfig(dir); cerr == nil && found && cfg.BaseBranch != "" {
		base = cfg.BaseBranch
	}
	if branch == base {
		return ""
	}
	if id, ok := layout.FromBranch(branch); ok && id == name {
		return ""
	}
	return fmt.Sprintf("a branch atual (%s) não é a principal (%s) nem a da iniciativa (%s); troque de branch antes de arquivar", branch, base, layout.InitiativeBranch(name))
}

func archivedDir(dir, id string) string {
	p := filepath.Join(layout.Archive(dir), layout.DiscoveryDirName, strings.TrimSpace(id))
	if info, err := os.Stat(p); err == nil && info.IsDir() {
		return p
	}
	return ""
}

// initiativeTotals soma o uso das sessões da iniciativa gravadas em sdd/.metrics.
func initiativeTotals(dir, name string) monitor.UsageTotals {
	return monitor.SumUsage(monitor.ReadSessions(dir, name))
}

// ProgressLogName é o arquivo de sdd/memory onde o archive registra as iniciativas arquivadas.
const ProgressLogName = "progress-log.md"

// archiveLineRe casa a linha de arquivamento de um item do progress-log: "Iniciativa <id> concluída e
// arquivada" com qualquer texto depois. O ID vai de "Iniciativa " até o espaço, então 118-x nunca
// conta como 18-x.
var archiveLineRe = regexp.MustCompile("^\\s*[-*]\\s.*?\\bIniciativa `?([^\\s`]+)`? concluída e arquivada")

// LinhasDeArquivo conta, por ID de iniciativa, as linhas "concluída e arquivada" do conteúdo do
// progress-log. É a única regra de duplicata, usada pelo archive e pelo doctor (DUP-01).
func LinhasDeArquivo(progressLog string) map[string]int {
	out := map[string]int{}
	for _, line := range strings.Split(progressLog, "\n") {
		if m := archiveLineRe.FindStringSubmatch(line); m != nil {
			out[m[1]]++
		}
	}
	return out
}

func logHasArchive(path, name string) (bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("falha ao ler %s: %w", path, err)
	}
	return LinhasDeArquivo(string(data))[name] > 0, nil
}

// moveDirFn é o move do archive; os testes trocam para simular um move que não se confirma.
var moveDirFn = moveDir

// moveDir move src para dst. Se dst já existe (cópia antiga), sobrepõe e remove src.
func moveDir(src, dst string) error {
	if _, err := os.Stat(dst); os.IsNotExist(err) {
		return os.Rename(src, dst)
	}
	if err := copyRecursive(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

// ListArchiveCandidates devolve as iniciativas de sdd/discovery classificadas como concluídas
// (ClassificarIniciativa), sem mover nada (forge archive --concluidas --dry-run).
func ListArchiveCandidates(dir string) []string {
	entries, err := os.ReadDir(layout.Discovery(dir))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() || !layout.ValidInitiative(e.Name()) {
			continue
		}
		if classe, _ := ClassificarIniciativa(dir, e.Name()); classe != ClasseConcluida {
			continue
		}
		out = append(out, e.Name())
	}
	return out
}

// AvisosDeDivergencia lista as iniciativas com `Estado: concluida` no status.md e item aberto na
// fila: o archive avisa e não as arquiva (feat-119-01a).
func AvisosDeDivergencia(dir string) []string {
	entries, err := os.ReadDir(layout.Discovery(dir))
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() || !layout.ValidInitiative(e.Name()) {
			continue
		}
		if _, motivo := ClassificarIniciativa(dir, e.Name()); strings.HasPrefix(motivo, MotivoDivergencia) {
			out = append(out, fmt.Sprintf("%s não arquivada: %s", e.Name(), motivo))
		}
	}
	return out
}

// avisosDeRascunho avisa cada fix em rascunho levado junto com a pasta (decisão 3 do dono, 01/12).
func avisosDeRascunho(dir, name string) []string {
	var out []string
	for _, id := range FixesEmRascunho(dir, name) {
		out = append(out, fmt.Sprintf("levou o fix %s em rascunho; retome com /novo-fix se ainda valer", id))
	}
	return out
}

func resolveInitiativeDir(dir, id string) (string, bool) {
	id = strings.TrimSpace(id)
	discDir := layout.Discovery(dir)

	// Tentativa 1: caminho direto em sdd/discovery/<id>
	direct := filepath.Join(discDir, id)
	if info, err := os.Stat(direct); err == nil && info.IsDir() {
		return direct, true
	}

	// Tentativa 2: correspondência por prefixo ou substring na pasta de discovery
	entries, err := os.ReadDir(discDir)
	if err != nil {
		return "", false
	}

	cleanID := strings.TrimPrefix(id, "feat-")
	cleanID = strings.TrimPrefix(cleanID, "fix-")

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if name == id || strings.HasPrefix(name, id) || strings.HasPrefix(name, cleanID) {
			return filepath.Join(discDir, name), true
		}
	}

	return "", false
}

func copyRecursive(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		if err := os.MkdirAll(dst, 0o755); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyRecursive(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func appendToFile(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(line)
	return err
}
