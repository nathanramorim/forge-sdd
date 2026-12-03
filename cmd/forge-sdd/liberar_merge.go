package main

import (
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/forge-sdd/cli/internal/hook"
	"github.com/forge-sdd/cli/internal/pipeline"
)

var liberarMergeCmd = &cobra.Command{
	Use:   "liberar-merge <pr>",
	Short: "O dono libera a mescla de um PR de feature, para aquele PR e aquele HEAD, uma vez",
	Long: `Grava .forge/state/merge-liberado.json com o PR, o HEAD que o GitHub informa agora e a hora.
O Líder só mescla o PR de feature com essa liberação, a Conferência conforme do mesmo HEAD e 3
checks verdes; a liberação vale uma mescla e cai se o HEAD mudar. Recusa fora de um terminal
interativo: o dono roda "! forge liberar-merge <pr>" no prompt do agente.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pr, err := strconv.Atoi(args[0])
		if err != nil || pr <= 0 {
			return fmt.Errorf("número de PR inválido: %q", args[0])
		}
		lib, err := pipeline.LiberarMerge(hook.ProjectRoot(), pr, isInteractive(), nil, time.Now())
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "mescla liberada: PR #%d no HEAD %s (vale uma mescla, com --squash --match-head-commit)\n", lib.PR, lib.HeadSHA[:7])
		return nil
	},
}

func init() {
	rootCmd.AddCommand(liberarMergeCmd)
}
