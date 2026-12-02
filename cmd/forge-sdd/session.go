package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/spf13/cobra"
)

// sessionMetrics espelha sdd/.metrics/schema.json via internal/monitor.
type sessionMetrics = monitor.SessionMetrics

var validOutcomes = map[string]bool{"approved": true, "rejected": true, "blocked": true}

var sessionCmd = &cobra.Command{
	Use:   "session",
	Short: "Gerenciamento determinístico de telemetria de sessão",
}

var sessionRecordCmd = &cobra.Command{
	Use:   "record",
	Short: "Grava sdd/.metrics/session-<ISO8601>.json de forma determinística (não depende de instrução LLM)",
	Long: `Grava um arquivo de telemetria de sessão respeitando sdd/.metrics/schema.json.

Pensado para ser chamado por QUALQUER comando que encerra uma sessão
(/proxima-feature, /revisar, /novo-fix) — não apenas o último passo de um
prompt longo. Se sdd/.sddrc tiver telemetry.enabled=false, não grava nada
e retorna sucesso (silencioso, por design).

--sessao spec (só /discovery, /nova-feature e /novo-fix) acrescenta o bloco "spec"
com números da spec indicada em --feature; --dry-run imprime o JSON sem gravar.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir, _ := cmd.Flags().GetString("dir")
		if targetDir == "" {
			targetDir = "."
		}

		outcome, _ := cmd.Flags().GetString("outcome")
		if !validOutcomes[outcome] {
			return fmt.Errorf("--outcome inválido: %q (use approved, rejected ou blocked)", outcome)
		}

		rc, err := config.ReadSddrc(targetDir)
		if err != nil {
			return err
		}
		if !rc.Telemetry.Enabled {
			fmt.Println("Telemetria desabilitada em sdd/.sddrc (telemetry.enabled=false) — nada gravado.")
			return nil
		}

		feature, _ := cmd.Flags().GetString("feature")
		phase, _ := cmd.Flags().GetString("phase")
		agentPathCsv, _ := cmd.Flags().GetString("agent-path")
		tokensInput, _ := cmd.Flags().GetInt("tokens-input")
		tokensOutput, _ := cmd.Flags().GetInt("tokens-output")
		turns, _ := cmd.Flags().GetInt("turns")
		duration, _ := cmd.Flags().GetInt("duration-seconds")
		criterio, _ := cmd.Flags().GetBool("criterio-atendido")
		model, _ := cmd.Flags().GetString("model")
		reworkLines, _ := cmd.Flags().GetInt("rework-lines")
		context7Calls, _ := cmd.Flags().GetInt("context7-calls")
		gitCalls, _ := cmd.Flags().GetInt("git-calls")
		cacheRead, _ := cmd.Flags().GetInt("tokens-cache-read")
		cacheCreation, _ := cmd.Flags().GetInt("tokens-cache-creation")
		costTabela, _ := cmd.Flags().GetFloat64("cost-usd-tabela")
		medicao, _ := cmd.Flags().GetString("medicao")
		filesTouchedCsv, _ := cmd.Flags().GetString("files-touched")
		ft := splitCsv(filesTouchedCsv)

		if feature == "" {
			return fmt.Errorf("--feature é obrigatório")
		}

		var commitCursor func() error
		leuReal := false
		if transcricao, _ := cmd.Flags().GetString("transcricao"); transcricao != "" {
			dry, _ := cmd.Flags().GetBool("dry-run")
			uso, commit, terr := usoDaTranscricao(targetDir, transcricao, cmd.ErrOrStderr())
			if terr != nil {
				return terr
			}
			if commit != nil {
				leuReal = true
				if !cmd.Flags().Changed("tokens-input") {
					tokensInput = uso.TokensInput
				}
				if !cmd.Flags().Changed("tokens-output") {
					tokensOutput = uso.TokensOutput
				}
				if !cmd.Flags().Changed("tokens-cache-read") {
					cacheRead = uso.TokensCacheRead
				}
				if !cmd.Flags().Changed("tokens-cache-creation") {
					cacheCreation = uso.TokensCacheCreation
				}
				if !cmd.Flags().Changed("model") {
					model = uso.Model
				}
				if medicao == "" {
					medicao = monitor.MedicaoReal
				}
				if !dry {
					commitCursor = commit
				}
			}
		}

		if !leuReal && (!cmd.Flags().Changed("tokens-input") || !cmd.Flags().Changed("tokens-output")) {
			est := monitor.EstimateSessionUsage(targetDir, feature, ft)
			if !cmd.Flags().Changed("tokens-input") {
				tokensInput = est.TokensInput
			}
			if !cmd.Flags().Changed("tokens-output") {
				tokensOutput = est.TokensOutput
			}
			if medicao == "" {
				medicao = est.Medicao
			}
		}

		metrics := sessionMetrics{
			Schema:              "forge-sdd/metrics/1.0",
			Feature:             feature,
			Phase:               phase,
			AgentPath:           splitCsv(agentPathCsv),
			TokensInput:         tokensInput,
			TokensOutput:        tokensOutput,
			Turns:               turns,
			DurationSeconds:     duration,
			CriterioAtendido:    criterio,
			Model:               model,
			ReworkLines:         reworkLines,
			Context7Calls:       context7Calls,
			GitCalls:            gitCalls,
			FilesTouched:        ft,
			Outcome:             outcome,
			SddVersion:          config.BinaryVersion(),
			TokensCacheRead:     cacheRead,
			TokensCacheCreation: cacheCreation,
			CostUSDTabela:       costTabela,
			Medicao:             medicao,
		}

		sessao, _ := cmd.Flags().GetString("sessao")
		switch sessao {
		case "":
		case "spec":
			// Melhor esforço: falha na coleta grava o arquivo sem o bloco e avisa.
			if sm, serr := monitor.CollectSpecMetrics(targetDir, feature); serr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "aviso: bloco spec não gravado: %s\n", notify.Sanitize(serr.Error(), 200, false))
			} else {
				metrics.Spec = sm
			}
		default:
			fmt.Fprintf(cmd.ErrOrStderr(), "aviso: --sessao %q desconhecido; use spec\n", notify.Sanitize(sessao, 40, false))
		}

		if dry, _ := cmd.Flags().GetBool("dry-run"); dry {
			data, derr := monitor.MarshalSessionMetrics(metrics)
			if derr != nil {
				return derr
			}
			fmt.Fprint(cmd.OutOrStdout(), string(data))
			return nil
		}

		path, err := WriteSessionMetrics(targetDir, metrics, time.Now().UTC())
		if err != nil {
			return err
		}
		if commitCursor != nil {
			if cerr := commitCursor(); cerr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "aviso: cursor da transcrição não gravado: %s\n", notify.Sanitize(cerr.Error(), 200, false))
			}
		}
		fmt.Fprintf(cmd.OutOrStdout(), "✓ Telemetria gravada em %s\n", path)
		return nil
	},
}

// WriteSessionMetrics grava o arquivo de telemetria em sdd/.metrics/session-<ISO8601>.json.
// Extraída como função exportada (não apenas RunE) para ser testável e reaproveitável.
// O nome do arquivo tem resolução de segundo; se duas gravações caírem no mesmo
// segundo, um sufixo numérico (-2, -3, ...) é anexado para nunca sobrescrever
// silenciosamente uma telemetria já gravada.
func WriteSessionMetrics(targetDir string, metrics sessionMetrics, at time.Time) (string, error) {
	return monitor.RecordSessionMetrics(targetDir, metrics, at)
}

// SessionMetricsSummary agrega os arquivos sdd/.metrics/session-*.json para
// fechar o gap "grava mas nunca lê" (feat-01-02).
type SessionMetricsSummary struct {
	Total     int
	Approved  int
	Rejected  int
	Blocked   int
	ByFeature map[string]int
}

// sessionFileEntry é um session-*.json já lido e com o timestamp extraído do
// próprio nome do arquivo (sem depender de um campo de data no schema).
type sessionFileEntry struct {
	Metrics   sessionMetrics
	Timestamp time.Time
}

var sessionFilenameRe = regexp.MustCompile(`^session-(\d{4}-\d{2}-\d{2}T\d{6}Z)(?:-\d+)?\.json$`)

// readSessionFiles lê todos os session-*.json em sdd/.metrics (ignorando
// schema.json e arquivos inválidos). Base compartilhada por
// AggregateSessionMetrics e pelo comando `report` (feat-55-02) — evita
// duplicar o parsing de arquivo.
func readSessionFiles(targetDir string) ([]sessionFileEntry, error) {
	result, _, err := readSessionFilesContando(targetDir)
	return result, err
}

// readSessionFilesContando é o readSessionFiles que também devolve quantos
// session-*.json não puderam ser lidos ou decodificados (feat-110-02).
func readSessionFilesContando(targetDir string) ([]sessionFileEntry, int, error) {
	ilegiveis := 0
	metricsDir := layout.Metrics(targetDir)

	entries, err := os.ReadDir(metricsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, 0, nil
		}
		return nil, 0, fmt.Errorf("falha ao ler %s: %w", metricsDir, err)
	}

	var result []sessionFileEntry
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, "session-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		data, err := lerSessaoLimitada(filepath.Join(metricsDir, name))
		if err != nil {
			ilegiveis++
			continue
		}
		var m sessionMetrics
		if err := json.Unmarshal(data, &m); err != nil {
			ilegiveis++
			continue
		}
		var ts time.Time
		if match := sessionFilenameRe.FindStringSubmatch(name); match != nil {
			if parsed, err := time.Parse("2006-01-02T150405Z", match[1]); err == nil {
				ts = parsed
			}
		}
		result = append(result, sessionFileEntry{Metrics: m, Timestamp: ts})
	}
	return result, ilegiveis, nil
}

// maxBytesSessao limita o session-*.json lido: o conteúdo de sdd/.metrics é dado não confiável (SEG-01).
const maxBytesSessao = 1 << 20

// lerSessaoLimitada lê um session-*.json comum: recusa link simbólico e arquivo acima do limite.
func lerSessaoLimitada(caminho string) ([]byte, error) {
	info, err := os.Lstat(caminho)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxBytesSessao {
		return nil, fmt.Errorf("%s não é um arquivo comum de até %d bytes", filepath.Base(caminho), maxBytesSessao)
	}
	f, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	dados, err := io.ReadAll(io.LimitReader(f, maxBytesSessao+1))
	if err != nil {
		return nil, err
	}
	if len(dados) > maxBytesSessao {
		return nil, fmt.Errorf("%s maior que %d bytes", filepath.Base(caminho), maxBytesSessao)
	}
	return dados, nil
}

// AggregateSessionMetrics lê todos os session-*.json em sdd/.metrics e
// retorna um resumo agregado.
func AggregateSessionMetrics(targetDir string) (SessionMetricsSummary, error) {
	summary := SessionMetricsSummary{ByFeature: map[string]int{}}
	records, err := readSessionFiles(targetDir)
	if err != nil {
		return summary, err
	}

	for _, r := range records {
		m := r.Metrics
		summary.Total++
		switch m.Outcome {
		case "approved":
			summary.Approved++
		case "rejected":
			summary.Rejected++
		case "blocked":
			summary.Blocked++
		}
		if m.Feature != "" {
			summary.ByFeature[m.Feature]++
		}
	}
	return summary, nil
}

func splitCsv(csv string) []string {
	if csv == "" {
		return nil
	}
	parts := strings.Split(csv, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func init() {
	sessionRecordCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	sessionRecordCmd.Flags().String("feature", "", "Caminho relativo da feature/task (obrigatório)")
	sessionRecordCmd.Flags().String("phase", "", "Identificador de fase/feature (ex: 01-01, 50)")
	sessionRecordCmd.Flags().String("agent-path", "", "Papéis acionados na sessão, separados por vírgula (ex: orquestrador,builder)")
	sessionRecordCmd.Flags().Int("tokens-input", 0, "Estimativa de tokens de entrada")
	sessionRecordCmd.Flags().Int("tokens-output", 0, "Estimativa de tokens de saída")
	sessionRecordCmd.Flags().Int("turns", 0, "Número de turnos da sessão")
	sessionRecordCmd.Flags().Int("duration-seconds", 0, "Duração estimada da sessão em segundos")
	sessionRecordCmd.Flags().Bool("criterio-atendido", false, "Se o critério de aceitação da feature foi atendido")
	sessionRecordCmd.Flags().String("model", "", "Modelo usado na sessão")
	sessionRecordCmd.Flags().Int("rework-lines", 0, "Linhas retrabalhadas na sessão")
	sessionRecordCmd.Flags().Int("context7-calls", 0, "Número de chamadas ao MCP context7")
	sessionRecordCmd.Flags().Int("git-calls", 0, "Número de chamadas ao git ou ao gh")
	sessionRecordCmd.Flags().String("files-touched", "", "Arquivos tocados na sessão, separados por vírgula")
	sessionRecordCmd.Flags().Int("tokens-cache-read", 0, "Tokens lidos do cache (medição real)")
	sessionRecordCmd.Flags().Int("tokens-cache-creation", 0, "Tokens gravados no cache (medição real)")
	sessionRecordCmd.Flags().Float64("cost-usd-tabela", 0, "Custo em dólares a preço de tabela (não é a fatura)")
	sessionRecordCmd.Flags().String("medicao", "", "Origem dos tokens: real ou estimado")
	sessionRecordCmd.Flags().String("sessao", "", "Tipo de sessão: spec grava o bloco spec (só /discovery, /nova-feature e /novo-fix)")
	sessionRecordCmd.Flags().String("transcricao", "", "Lê os contadores de tokens da transcrição do Claude Code: caminho sob ~/.claude/projects ou auto")
	sessionRecordCmd.Flags().Bool("dry-run", false, "Imprime o registro em JSON sem gravar nada")
	sessionRecordCmd.Flags().String("outcome", "", "Resultado da sessão: approved, rejected ou blocked (obrigatório)")

	sessionCmd.AddCommand(sessionRecordCmd)
}
