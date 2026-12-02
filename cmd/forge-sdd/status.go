package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/ferramentas"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Mostra o status da esteira e iniciativas",
	Long: `Sem flags, imprime o status da esteira em modo snapshot (processamento,
tokens consumidos, progresso DAG, commits recentes e painel ativo).

Com --live (ou -l), abre o painel vivo contínuo da esteira (living dashboard), atualizado
a cada 2 segundos em tempo real no terminal atual (usando Alternate Screen Buffer, sem sujar o histórico).

Com --tmux (ou -t), abre ou conecta diretamente ao painel vivo em uma janela/sessão dedicada do tmux.

Com --all-branches, inclui iniciativas de todas as branches locais e remotas.
Sem terminal (saída lida por agente), imprime só o status curto (até 1,5 KB); --full mostra tudo.
Com --all, o status curto inclui as iniciativas concluídas e de backlog (o padrão as esconde,
com a linha "Backlog (N): ..." e a sugestão de /archive para as entregues).
Com --compact, imprime a versão tríplice enxuta (< 200 tokens) para agentes.

Antes de mostrar (snapshot, curto, --full, --compact e a abertura do --live), reconcilia a fila
com os PRs mesclados no GitHub (prazo de 4 s, cache de 10 min em .forge/runtime): na raiz
principal grava só as promoções a merged; num worktree só simula e avisa. Sem gh, sem rede ou
com o prazo estourado, mostra a fila como está e avisa numa linha. Nunca arquiva.
--sem-reconciliar desliga a consulta.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		if dir == "" {
			dir = "."
		}
		interactive, _ := cmd.Flags().GetBool("interactive")
		if interactive {
			return RunInteractiveQueue(dir, cmd.OutOrStdout())
		}
		compact, _ := cmd.Flags().GetBool("compact")
		live, _ := cmd.Flags().GetBool("live")
		tmuxFlag, _ := cmd.Flags().GetBool("tmux")
		todas, _ := cmd.Flags().GetBool("all-branches")
		initiatives, _ := cmd.Flags().GetBool("initiatives")
		if semReconciliar, _ := cmd.Flags().GetBool("sem-reconciliar"); !semReconciliar && !tmuxFlag && !todas && !initiatives {
			avisosOut := cmd.OutOrStdout()
			if live {
				avisosOut = cmd.ErrOrStderr() // o painel vivo limpa a tela
			}
			reconciliarAntesDoStatus(avisosOut, dir)
		}
		if compact {
			out, err := pipeline.FormatLiveStatus(dir)
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), out)
			return err
		}

		if tmuxFlag {
			return pipeline.OpenLiveStatusInTmux(dir)
		}

		if live {
			once, _ := cmd.Flags().GetBool("once")
			if !isatty.IsTerminal(os.Stdout.Fd()) && !cmd.Flags().Changed("once") {
				once = true
			}
			return pipeline.RunLiveDashboard(cmd.Context(), dir, cmd.OutOrStdout(), once)
		}
		if todas || initiatives {
			items, err := layout.ListInitiatives(dir, todas)
			if err != nil {
				return err
			}
			return renderStatus(cmd.OutOrStdout(), items)
		}

		// Sem terminal (um agente lendo a saída) o padrão é o status curto; --full traz tudo.
		full, _ := cmd.Flags().GetBool("full")
		showAll, _ := cmd.Flags().GetBool("all")
		if !full && !isatty.IsTerminal(os.Stdout.Fd()) {
			short, err := pipeline.FormatShortStatusAll(dir, showAll)
			if err != nil {
				return err
			}
			_, err = fmt.Fprint(cmd.OutOrStdout(), short)
			return err
		}

		// forge status padrão: snapshot do painel executivo rico da esteira
		dashboard, err := pipeline.FormatRichDashboard(dir, nil, nil, nil)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprint(cmd.OutOrStdout(), dashboard); err != nil {
			return err
		}

		// Lista complementar de iniciativas em sdd/discovery
		items, err := layout.ListInitiatives(dir, false)
		if err == nil {
			if len(items) > 0 {
				fmt.Fprintln(cmd.OutOrStdout())
				fmt.Fprintln(cmd.OutOrStdout(), "─── 📁 INICIATIVAS (sdd/discovery) ──────────────────────────────────────────")
			}
			if err := renderStatus(cmd.OutOrStdout(), items); err != nil {
				return err
			}
			fmt.Fprint(cmd.OutOrStdout(), resumoDaClassificacao(dir, items))
		}
		return nil
	},
}

// statusReconcileRunner é o executor do gh no status: sem TTY, sem prompt e com o prazo de 4 s
// por chamada (feat-119-01b). Injetável nos testes (TST-04).
var statusReconcileRunner vcs.Runner = func(dir, name string, args ...string) (string, error) {
	out, err := ferramentas.RodarSemTerminalComPrazo(dir, ferramentas.AmbienteNaoInterativo, pipeline.PrazoStatusReconcilia, name, args...)
	if err != nil {
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args[:min(2, len(args))], " "), err, strings.TrimSpace(out))
	}
	return out, nil
}

// reconciliarAntesDoStatus reconcilia a fila com o GitHub (pipeline.ReconciliarParaStatus) e
// imprime os avisos saneados. Nunca falha o status: erro local também vira aviso.
func reconciliarAntesDoStatus(out io.Writer, dir string) {
	ad, err := vcs.DaConstituicao(dir, statusReconcileRunner)
	if err != nil {
		ad = nil
	}
	avisos, err := pipeline.ReconciliarParaStatus(dir, pipeline.OpcoesStatusReconcilia{
		Adaptador: ad, NaRaiz: pipeline.EhRaizPrincipal(dir),
	})
	if err != nil {
		avisos = append(avisos, "GitHub não consultado (falha ao ler a fila: "+err.Error()+"); lista pode estar defasada")
	}
	for _, a := range avisos {
		fmt.Fprintln(out, "aviso: "+saneado(a))
	}
}

func renderStatus(w io.Writer, items []layout.InitiativeInfo) error {
	if len(items) == 0 {
		_, err := fmt.Fprintln(w, "Nenhuma iniciativa encontrada em sdd/discovery.")
		return err
	}
	for _, it := range items {
		marker := " "
		if it.Current {
			marker = "*"
		}
		fmt.Fprintf(w, "%s %s\n", marker, it.ID)
		fmt.Fprintf(w, "    branch:  %s\n", it.Branch)
		fmt.Fprintf(w, "    status:  %s\n", orDash(it.Status))
		fmt.Fprintf(w, "    proximo: %s\n", orDash(it.Next))
		fmt.Fprintf(w, "    fila:    %s\n", formatTasks(it.Tasks))
	}
	return nil
}

// resumoDaClassificacao devolve a linha de backlog e a sugestão de /archive das iniciativas
// listadas (feat-119-01a); o status nunca arquiva sozinho.
func resumoDaClassificacao(dir string, items []layout.InitiativeInfo) string {
	ids := make([]string, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	r := pipeline.ClassificarTodas(dir, ids)
	return pipeline.LinhasDeBacklogEEntregues(r.Backlog, r.Concluidas)
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func formatTasks(tasks map[string]int) string {
	if len(tasks) == 0 {
		return "—"
	}
	keys := make([]string, 0, len(tasks))
	for k := range tasks {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, tasks[k]))
	}
	return strings.Join(parts, " ")
}

var nextIDCmd = &cobra.Command{
	Use:   "next-id",
	Short: "Calcula o próximo ID de discovery ou fix sem colidir com outras branches",
	Long: `Devolve o próximo identificador conforme "naming_convention" de sdd/.sddrc
(sequencial, hash ou workitem), considerando a árvore de trabalho e todas as
branches locais e remotas, para duas frentes paralelas não escolherem o mesmo número.
Somente leitura: não cria arquivos nem branches.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		if dir == "" {
			dir = "."
		}
		kind, _ := cmd.Flags().GetString("kind")
		if kind != "discovery" && kind != "fix" {
			return fmt.Errorf("--kind inválido %q: use discovery ou fix", kind)
		}
		workitem, _ := cmd.Flags().GetString("workitem")

		convention := "sequencial"
		rc, rcErr := config.ReadSddrc(dir)
		switch {
		case rcErr == nil:
			if rc.NamingConvention != "" {
				convention = rc.NamingConvention
			}
		case errors.Is(rcErr, os.ErrNotExist):
			// sem .sddrc: usa o padrão sequencial
		default:
			return rcErr // .sddrc inválido: não adivinhar a convenção
		}
		id, err := layout.NextID(dir, convention, workitem)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), id)
		return err
	},
}

func init() {
	statusCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	statusCmd.Flags().Bool("all-branches", false, "Inclui iniciativas de todas as branches locais e remotas, sem checkout")
	statusCmd.Flags().Bool("initiatives", false, "Lista somente as iniciativas de sdd/discovery")
	statusCmd.Flags().BoolP("live", "l", false, "Exibe o painel vivo contínuo da esteira (living dashboard) em tempo real")
	statusCmd.Flags().BoolP("tmux", "t", false, "Abre ou anexa o painel vivo diretamente em uma janela/sessão do tmux")
	statusCmd.Flags().Bool("once", false, "Executa uma única iteração do painel vivo e encerra")
	statusCmd.Flags().Bool("compact", false, "Exibe o status tríplice compacto (< 200 tokens) para prompts de IA")
	statusCmd.Flags().Bool("all", false, "Inclui as iniciativas com fila concluída, marcadas (o padrão as esconde)")
	statusCmd.Flags().Bool("full", false, "Mostra o painel completo mesmo sem terminal (sem terminal o padrão é o status curto)")
	statusCmd.Flags().Bool("sem-reconciliar", false, "Não consulta o GitHub antes de mostrar (a fila aparece como está gravada)")
	statusCmd.Flags().BoolP("interactive", "i", false, "Exibe a fila de tarefas interativa com drill-down de detalhes")
	nextIDCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	nextIDCmd.Flags().String("kind", "discovery", "Tipo de item: discovery ou fix (a numeração é única)")
	nextIDCmd.Flags().String("workitem", "", "ID do workitem (obrigatório quando naming_convention=workitem)")
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(nextIDCmd)
}
