package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/forge-sdd/cli/internal/estimativa"
	"github.com/spf13/cobra"
)

const (
	definicaoToken   = estimativa.DefinicaoToken
	avisoEstimado    = "estimado pelo forge (bytes), não medido"
	formatoDataSaida = "2006-01-02"
)

// linhaEstimar é uma linha da régua: um papel numa origem de medição.
type linhaEstimar struct {
	Papel   string `json:"papel"`
	Medicao string `json:"medicao"`
	estimativa.Resultado
	Aviso string `json:"aviso,omitempty"`
}

type amostraEstimar struct {
	Inicio     string               `json:"inicio,omitempty"`
	Fim        string               `json:"fim,omitempty"`
	Usadas     int                  `json:"usadas"`
	Descartada estimativa.Descartes `json:"descartadas"`
}

type saidaEstimar struct {
	DefinicaoToken string         `json:"definicao_token"`
	Amostra        amostraEstimar `json:"amostra"`
	Linhas         []linhaEstimar `json:"linhas"`
}

var estimarCmd = &cobra.Command{
	Use:   "estimar [iniciativa]",
	Short: "Mostra a faixa de tokens por papel; com <iniciativa>, estima cada feature e grava estimativa.md",
	Long: `Lê sdd/.metrics/session-*.json e mostra, por papel (discovery, builder,
reviewer, fix), a mediana, a faixa e o n das sessões já registradas.

Rótulos por n: abaixo de 5 é "sem estimativa" (só o observado, sem mediana);
de 5 a 14 é "amostra pequena" (mediana e mín–máx); a partir de 15 mostra a
mediana e a faixa p25–p75. Medição real e estimada ficam em linhas separadas e
nunca são somadas. Sem argumento não cria nem altera arquivos.

Com <iniciativa> (<id>-<nome>), estima cada feature e fix pelo Tamanho da spec,
soma o total e grava sdd/discovery/<iniciativa>/estimativa.md (use --dry-run para
só imprimir). Um estimativa.md congelado só é regravado com --forcar.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		if dir == "" {
			dir = "."
		}
		asJSON, _ := cmd.Flags().GetBool("json")
		if len(args) == 1 {
			return executarEstimarIniciativa(cmd, dir, args[0], asJSON)
		}
		for _, f := range []string{"dry-run", "forcar", "congelar"} {
			if cmd.Flags().Changed(f) {
				return fmt.Errorf("--%s só vale com <iniciativa>", f)
			}
		}

		entradas, ilegiveis, err := readSessionFilesContando(dir)
		if err != nil {
			return err
		}
		registros := make([]estimativa.Registro, len(entradas))
		for i, e := range entradas {
			registros[i] = estimativa.Registro{Sessao: e.Metrics, Data: e.Timestamp}
		}
		conjunto := estimativa.Amostra(registros)
		conjunto.Descartes.Ilegiveis = ilegiveis
		saida := montarEstimar(conjunto)

		out := cmd.OutOrStdout()
		if asJSON {
			enc := json.NewEncoder(out)
			enc.SetIndent("", "  ")
			return enc.Encode(saida)
		}
		return escreverEstimar(out, saida)
	},
}

func montarEstimar(c estimativa.Conjunto) saidaEstimar {
	s := saidaEstimar{DefinicaoToken: definicaoToken}
	s.Amostra.Descartada = c.Descartes
	if !c.Inicio.IsZero() {
		s.Amostra.Inicio = c.Inicio.UTC().Format(formatoDataSaida)
		s.Amostra.Fim = c.Fim.UTC().Format(formatoDataSaida)
	}
	for _, papel := range estimativa.Papeis {
		achou := false
		for _, medicao := range []string{estimativa.MedicaoReal, estimativa.MedicaoEstimado} {
			pontos := c.Celulas[estimativa.Celula{Papel: papel, Medicao: medicao}]
			if len(pontos) == 0 {
				continue
			}
			achou = true
			s.Amostra.Usadas += len(pontos)
			l := linhaEstimar{Papel: papel, Medicao: medicao, Resultado: estimativa.Faixa(pontos)}
			if medicao == estimativa.MedicaoEstimado {
				l.Aviso = avisoEstimado
			}
			s.Linhas = append(s.Linhas, l)
		}
		if !achou {
			s.Linhas = append(s.Linhas, linhaEstimar{Papel: papel, Medicao: "-", Resultado: estimativa.Faixa(nil)})
		}
	}
	return s
}

func escreverEstimar(out io.Writer, s saidaEstimar) error {
	temCache := false
	for _, l := range s.Linhas {
		temCache = temCache || l.MedianaCache != nil
	}
	w := tabwriter.NewWriter(out, 0, 2, 2, ' ', 0)
	cab := "PAPEL\tMEDICAO\tN\tMEDIANA\tFAIXA"
	if temCache {
		cab += "\tCACHE(MEDIANA)"
	}
	fmt.Fprintln(w, cab+"\tMODELO MAIS USADO\tROTULO")
	for _, l := range s.Linhas {
		mediana, faixa := "-", "-"
		if l.Mediana != nil {
			mediana = formatarTokens(*l.Mediana)
			if l.P25 != nil && l.P75 != nil {
				faixa = formatarTokens(*l.P25) + "–" + formatarTokens(*l.P75)
			} else {
				faixa = formatarTokens(*l.Min) + "–" + formatarTokens(*l.Max)
			}
		}
		rotulo := l.Rotulo
		if len(l.Observados) > 0 {
			obs := make([]string, len(l.Observados))
			for i, v := range l.Observados {
				obs[i] = formatarTokens(v)
			}
			rotulo += " (observado: " + strings.Join(obs, ", ") + ")"
		}
		if l.Aviso != "" {
			rotulo += "; " + l.Aviso
		}
		modelo := l.Modelo
		if modelo == "" {
			modelo = "-"
		}
		linha := fmt.Sprintf("%s\t%s\t%d\t%s\t%s", l.Papel, l.Medicao, l.N, mediana, faixa)
		if temCache {
			cache := "-"
			if l.MedianaCache != nil {
				cache = formatarTokens(*l.MedianaCache)
			}
			linha += "\t" + cache
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", linha, modelo, rotulo)
	}
	if err := w.Flush(); err != nil {
		return err
	}

	fmt.Fprintf(out, "\nDefinição: %s.\n", s.DefinicaoToken)
	fmt.Fprintf(out, "Amostra: %s.\n", descreverPeriodo(s.Amostra))
	d := s.Amostra.Descartada
	fmt.Fprintf(out, "Sessões usadas: %d. Descartadas: %d (resumo do archive: %d; tokens zerados: %d; valores inválidos: %d; sem papel: %d; ilegíveis: %d).\n",
		s.Amostra.Usadas, d.Total(), d.Resumo, d.Zeradas, d.Invalidas, d.SemPapel, d.Ilegiveis)
	fmt.Fprintln(out, "Linhas real e estimado são separadas e nunca somadas.")
	fmt.Fprintln(out, "Percentis por interpolação linear, arredondados para inteiro.")
	return nil
}

func descreverPeriodo(a amostraEstimar) string {
	if a.Inicio == "" {
		return "datas indisponíveis (nenhuma sessão usada tem data no nome do arquivo)"
	}
	return "sessões de " + a.Inicio + " a " + a.Fim
}

func formatarTokens(v int64) string {
	return strconv.FormatInt(v, 10)
}

func init() {
	estimarCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	estimarCmd.Flags().Bool("json", false, "Saída em JSON")
	estimarCmd.Flags().Bool("dry-run", false, "Só imprime a estimativa da iniciativa; não grava estimativa.md")
	estimarCmd.Flags().Bool("forcar", false, "Regrava um estimativa.md já congelado")
	estimarCmd.Flags().Bool("congelar", false, "Carimba o estimativa.md como congelado (use depois do Gate 1)")
	rootCmd.AddCommand(estimarCmd)
}
