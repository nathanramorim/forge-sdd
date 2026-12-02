package main

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/skills"
	"github.com/spf13/cobra"
)

var archiveCmd = &cobra.Command{
	Use:   "archive",
	Short: "Arquiva iniciativas finalizadas e compacta artefatos de progresso",
	RunE: func(cmd *cobra.Command, args []string) error {
		out := cmd.OutOrStdout()
		dir, _ := cmd.Flags().GetString("dir")
		if dir == "" {
			dir = "."
		}
		initID, _ := cmd.Flags().GetString("initiative")
		asJSON, _ := cmd.Flags().GetBool("json")
		concluidas, _ := cmd.Flags().GetBool("concluidas")
		dry, _ := cmd.Flags().GetBool("dry-run")
		if dry && !concluidas {
			return fmt.Errorf("--dry-run vale só com --concluidas")
		}
		if concluidas {
			return archiveConcluidas(cmd, dir, dry)
		}

		if initID == "" {
			if id, _, ok := layout.ActiveInitiative(dir); ok {
				initID = id
			}
		}

		if initID == "" {
			return fmt.Errorf("iniciativa não identificada; informe via --initiative <id> ou execute na branch da iniciativa")
		}

		saidaPropostas := out
		if asJSON {
			saidaPropostas = cmd.ErrOrStderr() // o stdout fica só com o JSON
		}
		if err := propostasDoArchive(saidaPropostas, dir, false); err != nil {
			return err
		}

		res, err := pipeline.AutoArchiveInitiative(dir, initID, time.Now().UTC(), nil)
		if err != nil {
			return err
		}

		if asJSON {
			data, err := json.MarshalIndent(res, "", "  ")
			if err != nil {
				return err
			}
			fmt.Fprintln(out, string(data))
			return nil
		}

		if !res.Archived {
			fmt.Fprintf(out, "Iniciativa %s não arquivada: %s\n", initID, res.Reason)
			return nil
		}

		fmt.Fprintf(out, "✓ Iniciativa %s arquivada com sucesso em %s\n", res.Initiative, res.ArchiveDir)
		imprimirAvisos(out, res.Avisos)
		if len(res.MovedFiles) > 0 {
			fmt.Fprintf(out, "  Artefatos consolidados: %d arquivos\n", len(res.MovedFiles))
		}
		if res.TelemetryPath != "" {
			fmt.Fprintf(out, "  Telemetria gravada em %s\n", res.TelemetryPath)
		}
		return nil
	},
}

// archiveConcluidas lista (--dry-run) ou arquiva as iniciativas sem task pendente. Cada arquivamento
// segue as mesmas guardas: fora da branch da iniciativa, recusa com o motivo.
func archiveConcluidas(cmd *cobra.Command, dir string, dry bool) error {
	out := cmd.OutOrStdout()
	if err := propostasDoArchive(out, dir, dry); err != nil {
		return err
	}
	for _, aviso := range pipeline.AvisosDeDivergencia(dir) {
		fmt.Fprintf(out, "aviso: %s\n", aviso)
	}
	candidates := pipeline.ListArchiveCandidates(dir)
	if len(candidates) == 0 {
		fmt.Fprintln(out, "Nenhuma iniciativa concluída para arquivar.")
		return nil
	}
	for _, id := range candidates {
		if dry {
			fmt.Fprintf(out, "candidata: %s\n", id)
			for _, fix := range pipeline.FixesEmRascunho(dir, id) {
				fmt.Fprintf(out, "  levaria o fix %s em rascunho\n", fix)
			}
			continue
		}
		res, err := pipeline.AutoArchiveInitiative(dir, id, time.Now().UTC(), nil)
		if err != nil {
			return err
		}
		if res.Archived {
			fmt.Fprintf(out, "✓ %s arquivada em %s\n", id, res.ArchiveDir)
			imprimirAvisos(out, res.Avisos)
		} else {
			fmt.Fprintf(out, "- %s não arquivada: %s\n", id, res.Reason)
		}
	}
	return nil
}

func imprimirAvisos(out io.Writer, avisos []string) {
	for _, a := range avisos {
		fmt.Fprintf(out, "  aviso: %s\n", a)
	}
}

// propostasDoArchive é o segundo gatilho do fim de onda (feat-106-41b): roda antes de mover as
// iniciativas, enquanto os pareceres ainda estão em sdd/discovery/*/verdicts/. Só imprime quando
// há proposta; aprovar continua com o dono.
func propostasDoArchive(out io.Writer, dir string, dry bool) error {
	propostas, err := skills.ProporReincidencias(dir, dry)
	if len(propostas) > 0 {
		printPropostas(out, propostas, dry)
	}
	return err
}

func init() {
	archiveCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	archiveCmd.Flags().String("initiative", "", "ID da iniciativa para arquivar (ex: 81-tokens-por-janela-e-reset-suave)")
	archiveCmd.Flags().Bool("concluidas", false, "Trata todas as iniciativas concluídas (sem task pendente)")
	archiveCmd.Flags().Bool("dry-run", false, "Com --concluidas, lista as candidatas sem mover")
	archiveCmd.Flags().Bool("json", false, "Exibir resultado em formato JSON")
	rootCmd.AddCommand(archiveCmd)
}
