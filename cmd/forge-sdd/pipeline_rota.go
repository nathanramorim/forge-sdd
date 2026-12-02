package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/spf13/cobra"
)

var pipelineRotaCmd = &cobra.Command{
	Use:   "rota --intencao <x>",
	Short: "Mostra o papel, o modo, o isolamento e o portão da intenção (tabela de roteamento do orquestrador)",
	Long: `Consulta a tabela de roteamento do orquestrador do chat. A intenção precisa ser uma das da
tabela (discovery, conferencia-spec, implementar, conferencia-entrega, corrigir, arquivar, migrar,
status); qualquer outra sai com erro. O comando só lê: não abre sessão nem executa nada.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		intencao, _ := cmd.Flags().GetString("intencao")
		asJSON, _ := cmd.Flags().GetBool("json")
		r, err := pipeline.Rotear(intencao, filepath.Join(dir, ".claude", "agents"))
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if asJSON {
			enc := json.NewEncoder(out)
			enc.SetIndent("", "  ")
			return enc.Encode(r)
		}
		fmt.Fprintf(out, "intencao:   %s\npapel:      %s\nmodo:       %s\nisolamento: %s\nportao:     %s\ntermina:    %s\n",
			r.Intencao, r.Papel, r.Modo, r.Isolamento, r.Portao, r.Termina)
		return nil
	},
}

func init() {
	pipelineRotaCmd.Flags().String("dir", ".", "Diretório do projeto Forge-SDD")
	pipelineRotaCmd.Flags().String("intencao", "", "Intenção do dono (uma da tabela de roteamento)")
	pipelineRotaCmd.Flags().Bool("json", false, "Saída em JSON")
	pipelineCmd.AddCommand(pipelineRotaCmd)
}
