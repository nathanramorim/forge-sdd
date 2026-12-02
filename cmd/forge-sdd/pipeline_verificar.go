package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/spf13/cobra"
)

var pipelineVerificarCmd = &cobra.Command{
	Use:   "verificar --ponto spec|entrega [--feature <sid>] [--veredito <arquivo>]",
	Short: "Confere sem LLM o que o orquestrador vai entregar ao dono (spec ou entrega)",
	Long: `Conferidor único e determinístico, sem LLM: roda antes de todo menu de entrega.
No ponto spec confere seções, IDs de rule, ADRs citadas, status.md até 1 KB e imagens dos diagramas.
No ponto entrega (exige --feature) confere também o forge gate com os critérios executados, o
commit, a branch que não é a principal, a fila da feature e o PR pelo adaptador de VCS (com VCS
nenhum não chama gh nem az). Com --veredito confere head_sha, ponto e veredito conforme. Nada lê o
relatório do subagente. Saída 0 conforme, 1 pendência, 2 uso inválido.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		ponto, _ := cmd.Flags().GetString("ponto")
		feature, _ := cmd.Flags().GetString("feature")
		veredito, _ := cmd.Flags().GetString("veredito")
		asJSON, _ := cmd.Flags().GetBool("json")
		cmd.SilenceUsage = true
		rel, err := pipeline.Verificar(dir, pipeline.ParamsVerificar{Ponto: ponto, Feature: feature, Veredito: veredito})
		if err != nil {
			if errors.Is(err, pipeline.ErrUsoVerificar) {
				return exitCodeErr{code: 2, msg: err.Error()}
			}
			return err
		}
		out := cmd.OutOrStdout()
		if asJSON {
			enc := json.NewEncoder(out)
			enc.SetIndent("", "  ")
			if err := enc.Encode(rel); err != nil {
				return err
			}
		} else {
			for _, c := range rel.Checagens {
				marca := "ok  "
				if !c.Ok {
					marca = "FALHA"
				}
				fmt.Fprintf(out, "%s %s: %s\n", marca, c.Nome, c.Evidencia)
			}
		}
		if !rel.Ok {
			return exitCodeErr{code: 1}
		}
		return nil
	},
}

func init() {
	pipelineVerificarCmd.Flags().String("dir", ".", "Diretório do projeto Forge-SDD")
	pipelineVerificarCmd.Flags().String("ponto", "", "Ponto da conferência: spec ou entrega")
	pipelineVerificarCmd.Flags().String("feature", "", "Id da feature (obrigatório no ponto entrega)")
	pipelineVerificarCmd.Flags().String("veredito", "", "Arquivo JSON do parecer a conferir com o HEAD")
	pipelineVerificarCmd.Flags().Bool("json", false, "Saída em JSON")
	pipelineCmd.AddCommand(pipelineVerificarCmd)
}
