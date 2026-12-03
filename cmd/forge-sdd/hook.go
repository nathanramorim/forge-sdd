package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/forge-sdd/cli/internal/hook"
	"github.com/forge-sdd/cli/internal/pipeline"
)

var hookCmd = &cobra.Command{
	Use:    "hook",
	Short:  "Wrappers dos hooks do Claude Code (uso interno)",
	Hidden: true,
}

var hookPRGuardCmd = &cobra.Command{
	Use:    "pr-guard",
	Short:  "Roda scripts/pr_guard.py --hook; sem script ou sem uv, avisa e sai 0",
	Hidden: true,
	Args:   cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
		if code := hook.RunPRGuard(hook.ProjectRoot(), cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()); code != 0 {
			return exitCodeErr{code: code}
		}
		return nil
	},
}

var hookSpecMergeCmd = &cobra.Command{
	Use:    "spec-merge",
	Short:  "Responde ao pr_guard se o PR pode ser mesclado (exceção sem-humano ou liberação do dono)",
	Hidden: true,
	Args:   cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
		pr, _ := cmd.Flags().GetInt("pr")
		metodo, _ := cmd.Flags().GetString("metodo")
		head, _ := cmd.Flags().GetString("head")
		admin, _ := cmd.Flags().GetBool("admin")
		auto, _ := cmd.Flags().GetBool("auto")
		d := pipeline.AutorizaMescla(hook.ProjectRoot(), pipeline.PedidoDeMescla{
			PR: pr, Metodo: metodo, HeadSHA: head, Admin: admin, Auto: auto,
		})
		if !d.Pode {
			fmt.Fprintln(cmd.ErrOrStderr(), "mescla recusada: "+pipeline.LimparTextoDelegacao(d.Motivo, 300))
			return exitCodeErr{code: 1}
		}
		fmt.Fprintln(cmd.OutOrStdout(), string(d.Via))
		return nil
	},
}

func init() {
	hookSpecMergeCmd.Flags().Int("pr", 0, "número do PR")
	hookSpecMergeCmd.Flags().String("metodo", "", "merge ou squash")
	hookSpecMergeCmd.Flags().String("head", "", "valor de --match-head-commit")
	hookSpecMergeCmd.Flags().Bool("admin", false, "o comando tem --admin")
	hookSpecMergeCmd.Flags().Bool("auto", false, "o comando tem --auto")
	hookCmd.AddCommand(hookSpecMergeCmd)
	hookCmd.AddCommand(hookPRGuardCmd)
	rootCmd.AddCommand(hookCmd)
}
