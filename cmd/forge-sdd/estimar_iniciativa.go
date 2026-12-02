package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/forge-sdd/cli/internal/estimativa"
	"github.com/spf13/cobra"
)

// executarEstimarIniciativa estima as specs da iniciativa e grava estimativa.md (R4), salvo --dry-run.
func executarEstimarIniciativa(cmd *cobra.Command, dir, iniciativa string, asJSON bool) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	forcar, _ := cmd.Flags().GetBool("forcar")
	congelar, _ := cmd.Flags().GetBool("congelar")

	specs, err := estimativa.LerSpecs(dir, iniciativa)
	if err != nil {
		return err
	}
	entradas, ilegiveis, err := readSessionFilesContando(dir)
	if err != nil {
		return err
	}
	registros := make([]estimativa.Registro, len(entradas))
	for i, e := range entradas {
		registros[i] = estimativa.Registro{Sessao: e.Metrics, Data: e.Timestamp}
	}
	h := estimativa.ConstruirHistorico(registros, estimativa.TamanhosDoProjeto(dir))
	h.Conjunto.Descartes.Ilegiveis = ilegiveis
	e := estimativa.EstimarIniciativa(iniciativa, specs, h, time.Now())
	e.Congelada = congelar
	regua := estimativa.Rotulo(calibrar(dir, entradas))

	out := cmd.OutOrStdout()
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		if err := enc.Encode(e); err != nil {
			return err
		}
	} else if err := escreverEstimarIniciativa(out, e, regua); err != nil {
		return err
	}
	if dryRun {
		fmt.Fprintln(cmd.ErrOrStderr(), "--dry-run: nada foi gravado.")
		return nil
	}
	if err := estimativa.Gravar(dir, e, forcar); err != nil {
		return err
	}
	caminho, _ := estimativa.Caminho(dir, iniciativa)
	fmt.Fprintf(cmd.ErrOrStderr(), "Gravado em %s.\n", caminho)
	return nil
}

func escreverEstimarIniciativa(out io.Writer, e estimativa.Estimativa, regua string) error {
	fmt.Fprintf(out, "Estimativa da iniciativa %s (%s)\n\n", e.Iniciativa, e.Data)
	w := tabwriter.NewWriter(out, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "SPEC\tTAMANHO\tMEDICAO\tN\tMEDIANA\tFAIXA\tROTULO")
	for _, f := range e.Features {
		mediana, faixa := "-", "-"
		if f.Mediana != nil {
			mediana = formatarTokens(*f.Mediana)
			faixa = formatarTokens(*f.Baixo) + "–" + formatarTokens(*f.Alto) + " (" + f.Faixa + ")"
		}
		rotulo := f.Rotulo
		if f.Origem != estimativa.OrigemNenhuma {
			rotulo += "; " + f.Origem
		}
		if f.Nota != "" {
			rotulo += "; " + f.Nota
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%s\t%s\n", f.Nome, traco(f.Tamanho), traco(f.Medicao), f.N, mediana, faixa, rotulo)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintln(out)
	for _, t := range e.Totais {
		fmt.Fprintf(out, "Total (%s): mediana %d, faixa %d–%d, de %d feature(s) (%s).\n", t.Medicao, t.Mediana, t.Baixo, t.Alto, t.Features, e.FraseSoma)
	}
	if len(e.Totais) == 0 {
		fmt.Fprintln(out, "Total: nenhuma feature com estimativa.")
	}
	if len(e.Totais) > 1 {
		fmt.Fprintln(out, "Real e estimado ficam em totais separados e nunca são somados.")
	}
	if e.SemEstimativa > 0 {
		fmt.Fprintf(out, "Fora da soma: %d feature(s) sem estimativa (%d com spec ilegível).\n", e.SemEstimativa, e.Ilegiveis)
	}
	d := e.Amostra.Descartadas
	fmt.Fprintf(out, "\nDefinição: %s.\n", e.DefinicaoToken)
	fmt.Fprintf(out, "Método: %s.\n", e.Metodo)
	fmt.Fprintf(out, "Sessões usadas: %d. Descartadas: %d (resumo do archive: %d; tokens zerados: %d; valores inválidos: %d; sem papel: %d; ilegíveis: %d).\n",
		e.Amostra.Usadas, d.Total(), d.Resumo, d.Zeradas, d.Invalidas, d.SemPapel, d.Ilegiveis)
	fmt.Fprintf(out, "Features com sessões fora da célula por tamanho: %d.\n", e.Amostra.ForaDaCelula)
	fmt.Fprintf(out, "Régua: %s.\n", regua)
	return nil
}

func traco(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}
