package monitor

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/forge-sdd/cli/internal/layout"
)

// ProcessInfo contém os dados de telemetria de um processo ligado ao projeto.
type ProcessInfo struct {
	PID          int     `json:"pid"`
	ParentPID    int     `json:"parent_pid,omitempty"`
	Role         string  `json:"role"`
	State        string  `json:"state"`
	CPUPercent   float64 `json:"cpu_percent"`
	MemoryMB     float64 `json:"memory_mb"`
	TokensInput  int     `json:"tokens_input,omitempty"`
	TokensOutput int     `json:"tokens_output,omitempty"`
	TotalTokens  int     `json:"total_tokens,omitempty"`
	ElapsedTime  string  `json:"elapsed_time"`
	Command      string  `json:"command"`
}

// ProjectProcessReport contém a lista agregada de processos e consumo total do projeto.
type ProjectProcessReport struct {
	Project       string               `json:"project"`
	Session       string               `json:"session"`
	Processes     []ProcessInfo        `json:"processes"`
	TotalCPU      float64              `json:"total_cpu"`
	TotalMemory   float64              `json:"total_memory_mb"`
	TokensSummary *ProjectTokenMetrics `json:"tokens_summary,omitempty"`
}

// CommandRunner abstrai a execução de comandos do sistema operacional (mockável para testes).
type CommandRunner func(name string, args ...string) ([]byte, error)

// DefaultCommandRunner executa os comandos do SO diretamente.
func DefaultCommandRunner(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).Output()
}

type rawProc struct {
	PID     int
	PPID    int
	CPU     float64
	RSSKB   int64
	Elapsed string
	Command string
}

// InspectProjectProcesses inspeciona a sessão tmux e os processos do projeto.
func InspectProjectProcesses(dir string, runner CommandRunner) (*ProjectProcessReport, error) {
	report, _, err := inspecionar(dir, runner)
	return report, err
}

// inspecionar é o InspectProjectProcesses que devolve também o snapshot inteiro do ps, para quem
// precisa conferir um PID conhecido (o do registro do worker) sem depender do casamento por texto.
func inspecionar(dir string, runner CommandRunner) (*ProjectProcessReport, map[int]rawProc, error) {
	if runner == nil {
		runner = DefaultCommandRunner
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		absDir = dir
	}
	projectName := filepath.Base(absDir)
	sessionName := layout.TmuxSessionName(absDir)

	report := &ProjectProcessReport{
		Project:   projectName,
		Session:   sessionName,
		Processes: []ProcessInfo{},
	}

	// 1. Obter snapshot de todos os processos do sistema
	psOutput, err := runner("ps", "-eo", "pid,ppid,%cpu,rss,etime,command")
	if err != nil {
		return report, nil, fmt.Errorf("falha ao executar ps: %w", err)
	}

	rawMap := parsePSOutput(string(psOutput))

	// 2. Listar painéis do tmux com identificação da sessão
	paneTargets := make(map[int]string)    // PID -> Role
	otherSessionPIDs := make(map[int]bool) // PIDs de outras sessões tmux
	tmuxOut, err := runner("tmux", "list-panes", "-a", "-F", "#{session_name}|#{pane_pid}|#{pane_title}|#{window_name}")
	if err != nil {
		tmuxOut, err = runner("tmux", "list-panes", "-s", "-F", "#{pane_pid}|#{pane_title}|#{window_name}")
	}
	if err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(tmuxOut)), "\n") {
			parts := strings.Split(strings.TrimSpace(line), "|")
			if len(parts) >= 4 {
				sess := parts[0]
				pid, err := strconv.Atoi(parts[1])
				if err != nil {
					continue
				}
				role := parts[2]
				win := parts[3]
				if sess == sessionName {
					if strings.Contains(win, "ctl") {
						role = "forge-ctl (" + role + ")"
					}
					paneTargets[pid] = role
				} else {
					otherSessionPIDs[pid] = true
				}
			} else if len(parts) >= 3 {
				pid, err := strconv.Atoi(parts[0])
				if err != nil {
					continue
				}
				role := parts[1]
				win := parts[2]
				if strings.Contains(win, "ctl") {
					role = "forge-ctl (" + role + ")"
				}
				paneTargets[pid] = role
			}
		}
	}

	// 3. Mapear árvore de processos relacionados à sessão ou ao diretório
	visited := make(map[int]bool)
	var matchedPIDs []int

	for pid := range paneTargets {
		matchedPIDs = append(matchedPIDs, pid)
		visited[pid] = true
	}

	// Se não achou painéis tmux desta sessão:
	// NUNCA incluir o servidor/daemon do tmux (tmux new-session / tmux server) como raiz,
	// pois ele é o processo pai compartilhado de TODAS as sessões tmux da máquina!
	if len(matchedPIDs) == 0 {
		for pid, p := range rawMap {
			cmdLower := strings.ToLower(p.Command)
			if strings.HasPrefix(cmdLower, "tmux new-session") || strings.HasPrefix(cmdLower, "tmux server") || strings.HasPrefix(cmdLower, "tmux ") {
				continue
			}
			if otherSessionPIDs[pid] {
				continue
			}
			if comandoCitaDiretorio(p.Command, absDir) {
				matchedPIDs = append(matchedPIDs, pid)
				visited[pid] = true
			}
		}
	}

	// Coleta filhos recursivamente (bloqueando processos que pertençam a outras sessões tmux)
	var collectChildren func(parentPID int)
	collectChildren = func(parentPID int) {
		for pid, p := range rawMap {
			if p.PPID == parentPID && !visited[pid] && !otherSessionPIDs[pid] {
				visited[pid] = true
				matchedPIDs = append(matchedPIDs, pid)
				collectChildren(pid)
			}
		}
	}

	for _, rootPID := range append([]int(nil), matchedPIDs...) {
		collectChildren(rootPID)
	}

	// 4. Montar a lista de ProcessInfo e carregar telemetria de tokens
	tokenMetrics, _ := CalculateTokenMetrics(dir)
	report.TokensSummary = tokenMetrics

	for _, pid := range matchedPIDs {
		p, exists := rawMap[pid]
		if !exists {
			continue
		}

		memMB := float64(p.RSSKB) / 1024.0
		role := inferRole(p, paneTargets)
		state := inferState(p)

		info := ProcessInfo{
			PID:         p.PID,
			ParentPID:   p.PPID,
			Role:        role,
			State:       state,
			CPUPercent:  p.CPU,
			MemoryMB:    memMB,
			ElapsedTime: p.Elapsed,
			Command:     p.Command,
		}

		if tokenMetrics != nil {
			normRole := NormalizeRole(role)
			if rTok, ok := tokenMetrics.Roles[normRole]; ok {
				info.TokensInput = rTok.TokensInput
				info.TokensOutput = rTok.TokensOutput
				info.TotalTokens = rTok.TotalTokens
			}
		}

		report.Processes = append(report.Processes, info)
		report.TotalCPU += p.CPU
		report.TotalMemory += memMB
	}

	return report, rawMap, nil
}

// comandoCitaDiretorio diz se o comando cita dir como caminho inteiro. O ps achata o argv com
// espaços e sem aspas, então a regra é estrita:
//   - aberto por aspa: fecha com a mesma aspa ou continua com "/" (cd '/x/proj' && ...);
//   - sem aspa (depois do início, de espaço ou de "="): só o fim do comando, "/" ou ";" vêm
//     depois. Espaço, "(" e "&" não, porque /x/proj 2, /x/proj (1) e /x/proj&co são outros
//     projetos.
//
// Serve só para detectar e avisar (recusa do forge up, doctor): um falso positivo vira aviso, nunca
// sinal. Quem recebe SIGTERM no --reiniciar sai do registro do worker, não daqui.
func comandoCitaDiretorio(command, dir string) bool {
	dir = strings.TrimRight(dir, `/\`)
	if dir == "" {
		return false
	}
	for i := 0; i < len(command); {
		j := strings.Index(command[i:], dir)
		if j < 0 {
			return false
		}
		ini, fim := i+j, i+j+len(dir)
		i = ini + 1
		var antes, depois byte
		if ini > 0 {
			antes = command[ini-1]
		}
		if fim < len(command) {
			depois = command[fim]
		}
		switch {
		case antes == '\'' || antes == '"':
			if depois == antes || depois == '/' {
				return true
			}
		case ini == 0 || antes == ' ' || antes == '\t' || antes == '=':
			if fim == len(command) || depois == '/' || depois == ';' {
				return true
			}
		}
	}
	return false
}

func parsePSOutput(output string) map[int]rawProc {
	lines := strings.Split(output, "\n")
	res := make(map[int]rawProc)
	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		ppid, _ := strconv.Atoi(fields[1])
		cpuStr := strings.ReplaceAll(fields[2], ",", ".")
		cpu, _ := strconv.ParseFloat(cpuStr, 64)
		rss, _ := strconv.ParseInt(fields[3], 10, 64)
		elapsed := fields[4]
		cmd := strings.Join(fields[5:], " ")

		res[pid] = rawProc{
			PID:     pid,
			PPID:    ppid,
			CPU:     cpu,
			RSSKB:   rss,
			Elapsed: elapsed,
			Command: cmd,
		}
	}
	return res
}

func inferRole(p rawProc, paneTargets map[int]string) string {
	if r, ok := paneTargets[p.PID]; ok && r != "" {
		return r
	}
	cmdLower := strings.ToLower(p.Command)
	switch {
	case strings.Contains(cmdLower, "tmux new-session") || strings.Contains(cmdLower, "tmux attach"):
		return "tmux session (forge)"
	case strings.Contains(cmdLower, "worker --role builder") || strings.Contains(cmdLower, "forge-builder-ctl"):
		return "forge-builder-ctl (despachante)"
	case strings.Contains(cmdLower, "worker --role reviewer") || strings.Contains(cmdLower, "forge-reviewer-ctl"):
		return "forge-reviewer-ctl (despachante)"
	case strings.Contains(cmdLower, "go test"):
		return "└── subagente tests (go test)"
	case strings.Contains(cmdLower, "git"):
		return "└── git"
	case strings.Contains(cmdLower, "claude"):
		return "claude (agente)"
	case strings.Contains(cmdLower, "agy") || strings.Contains(cmdLower, "gemini"):
		return "gemini (agente)"
	case strings.Contains(cmdLower, "codex"):
		return "codex (agente)"
	default:
		if p.PPID != 1 && p.PPID != 0 {
			cmdBase := filepath.Base(strings.Fields(p.Command)[0])
			return fmt.Sprintf("└── subprocesso (%s)", cmdBase)
		}
		return "processo"
	}
}

func inferState(p rawProc) string {
	if p.CPU >= 1.0 {
		return "executando"
	}
	if p.CPU > 0.0 {
		return "ativo"
	}
	return "ocioso"
}

// FormatProcessTable renderiza a tabela de processos conforme o Protótipo 1.
func FormatProcessTable(r *ProjectProcessReport) string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "Processos Ativos — %s (Sessão tmux: %s)\n\n", r.Project, r.Session)

	fmt.Fprintf(&b, "%-6s %-30s %-11s %-7s %-11s %-15s %-13s %s\n",
		"PID", "PAPEL / COMPONENTE", "ESTADO", "CPU %", "MEM (RSS)", "TOKENS (IN/OUT)", "TEMPO ATIVO", "COMANDO")
	fmt.Fprintf(&b, "%s\n", strings.Repeat("─", 104))

	if len(r.Processes) == 0 {
		fmt.Fprintf(&b, "Nenhum processo ativo encontrado para este projeto.\n")
	} else {
		for _, p := range r.Processes {
			memStr := fmt.Sprintf("%.0f MB", p.MemoryMB)
			cpuStr := fmt.Sprintf("%.1f%%", p.CPUPercent)
			tokensStr := "-"
			if p.TotalTokens > 0 {
				tokensStr = fmt.Sprintf("%s / %s", FormatTokensShort(p.TokensInput), FormatTokensShort(p.TokensOutput))
			}
			cmdDisplay := p.Command
			if len(cmdDisplay) > 30 {
				cmdDisplay = cmdDisplay[:27] + "..."
			}
			fmt.Fprintf(&b, "%-6d %-30s %-11s %-7s %-11s %-15s %-13s %s\n",
				p.PID, p.Role, p.State, cpuStr, memStr, tokensStr, p.ElapsedTime, cmdDisplay)
		}
	}

	fmt.Fprintf(&b, "%s\n", strings.Repeat("─", 104))
	tokSummary := ""
	if r.TokensSummary != nil && r.TokensSummary.TotalTokens > 0 {
		tokSummary = fmt.Sprintf(" │ Tokens: %s (%s in / %s out)",
			FormatTokensShort(r.TokensSummary.TotalTokens),
			FormatTokensShort(r.TokensSummary.TotalInput),
			FormatTokensShort(r.TokensSummary.TotalOutput))
	}
	fmt.Fprintf(&b, "Total do Projeto: %d processos ativos │ CPU: %.1f%% │ Memória: %.0f MB%s\n\n",
		len(r.Processes), r.TotalCPU, r.TotalMemory, tokSummary)
	fmt.Fprintf(&b, "[Dica: Use 'forge ps --kill-zombies' para limpar processos orfãos ou presos]\n")

	return b.String()
}

// Signaler envia um sinal para o processo com determinado PID.
type Signaler func(pid int, sig syscall.Signal) error

// DefaultSignaler usa os.FindProcess e proc.Signal.
func DefaultSignaler(pid int, sig syscall.Signal) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return proc.Signal(sig)
}

// KillZombies encerra processos órfãos ou zumbis candidatos associados ao projeto
// (subprocessos com ParentPID == 1 que não sejam a própria sessão tmux).
func KillZombies(report *ProjectProcessReport) ([]ProcessInfo, error) {
	return KillZombiesWithSignaler(report, DefaultSignaler)
}

// KillZombiesWithSignaler permite mock do envio de sinais em testes.
func KillZombiesWithSignaler(report *ProjectProcessReport, signaler Signaler) ([]ProcessInfo, error) {
	if report == nil {
		return nil, nil
	}
	if signaler == nil {
		signaler = DefaultSignaler
	}
	var killed []ProcessInfo
	for _, p := range report.Processes {
		// Identifica processos candidatos a zumbi (ex: subprocessos com PPID 1 ou estado zumbi)
		if p.ParentPID == 1 && p.Role != "tmux session (forge)" {
			if err := signaler(p.PID, syscall.SIGTERM); err == nil {
				killed = append(killed, p)
			}
		}
	}
	return killed, nil
}

// ActiveWorkers conta os workers (despachantes de fila) vivos do projeto, a partir de
// WorkersAtivos.
func ActiveWorkers(dir string, runner CommandRunner) (int, error) {
	return ActiveWorkersPorPapel(dir, "", runner)
}

// ActiveWorkersPorPapel conta os workers vivos do projeto que consomem a fila do papel (builder ou
// reviewer); papel vazio conta todos. Mesmo critério de WorkersAtivos (DUP-01).
func ActiveWorkersPorPapel(dir, papel string, runner CommandRunner) (int, error) {
	ativos, err := WorkersAtivos(dir, runner)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, w := range ativos {
		if papel == "" || w.Papel == papel {
			n++
		}
	}
	return n, nil
}
