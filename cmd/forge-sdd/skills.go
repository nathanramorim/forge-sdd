package main

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/forge-sdd/cli/internal/skills"
	"github.com/spf13/cobra"
)

var skillsCmd = &cobra.Command{
	Use:   "skills",
	Short: "Motor de Auto-Skills locais (DUP-05 Regra de Três / GOV-03 Fim de Onda)",
	Long: `Gerencia o ciclo de vida de skills locais reutilizáveis em .agents/skills/<slug>/SKILL.md
(DUP-10), mantendo o índice em sdd/skills/index.md e sincronizando skills aprovadas
para os adaptadores dos agentes (.claude/skills/ e .gemini/skills/).`,
}

var skillsProposeCmd = &cobra.Command{
	Use:   "propose",
	Short: "Propõe uma nova skill padronizada (status: proposed) em .agents/skills/<slug>/SKILL.md",
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir, _ := cmd.Flags().GetString("dir")
		if targetDir == "" {
			targetDir = "."
		}
		slug, _ := cmd.Flags().GetString("name")
		description, _ := cmd.Flags().GetString("description")
		steps, _ := cmd.Flags().GetString("steps")
		reincidencias, _ := cmd.Flags().GetBool("reincidencias")
		dry, _ := cmd.Flags().GetBool("dry-run")
		asJSON, _ := cmd.Flags().GetBool("json")

		if reincidencias {
			if slug != "" || description != "" || steps != "" {
				return fmt.Errorf("--reincidencias não aceita --name, --description nem --steps: o Go monta a skill a partir dos pareceres")
			}
			return proporReincidencias(cmd.OutOrStdout(), targetDir, dry, asJSON)
		}
		if dry || asJSON {
			return fmt.Errorf("--dry-run e --json valem só com --reincidencias")
		}
		if slug == "" || description == "" || steps == "" {
			return fmt.Errorf("--name, --description e --steps são obrigatórios")
		}

		path, err := skills.Propose(targetDir, slug, description, steps)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Skill %q proposta em %s (registrada em sdd/skills/index.md como proposed)\n", slug, path)
		return nil
	},
}

var skillsApproveCmd = &cobra.Command{
	Use:   "approve <slug>",
	Short: "Aprova uma skill proposta e sincroniza automaticamente para os agentes configurados",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir, _ := cmd.Flags().GetString("dir")
		if targetDir == "" {
			targetDir = "."
		}
		var slug string
		if len(args) > 0 {
			slug = args[0]
		} else {
			slug, _ = cmd.Flags().GetString("name")
		}
		if slug == "" {
			return fmt.Errorf("informe o <slug> da skill a aprovar")
		}

		synced, err := skills.Approve(targetDir, slug, nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Skill %q aprovada e sincronizada (%d adaptador(es) atualizado(s))\n", slug, len(synced))
		for _, p := range synced {
			fmt.Printf("  - %s\n", p)
		}
		return nil
	},
}

var skillsSyncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sincroniza skills aprovadas (.agents/skills/) para os diretórios dos agentes (.claude/skills/ e .gemini/skills/)",
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir, _ := cmd.Flags().GetString("dir")
		if targetDir == "" {
			targetDir = "."
		}

		synced, err := skills.Sync(targetDir, nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Sincronização concluída: %d adaptador(es) atualizado(s)\n", len(synced))
		for _, p := range synced {
			fmt.Printf("  - %s\n", p)
		}
		return nil
	},
}

var skillsListCmd = &cobra.Command{
	Use:   "list",
	Short: "Lista skills propostas e aprovadas registradas em .agents/skills/",
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir, _ := cmd.Flags().GetString("dir")
		if targetDir == "" {
			targetDir = "."
		}

		items, err := skills.List(targetDir)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			fmt.Println("Nenhuma skill encontrada em .agents/skills/.")
			return nil
		}
		for _, item := range items {
			fmt.Printf("- %s [%s]: %s (%s)\n", item.Name, item.Status, item.Description, item.Path)
		}
		return nil
	},
}

// proporReincidencias traduz `skills propose --reincidencias` (feat-106-41b): a proposta nasce
// proposed e o dono aprova com forge skills approve.
func proporReincidencias(out io.Writer, dir string, dry, asJSON bool) error {
	propostas, err := skills.ProporReincidencias(dir, dry)
	if asJSON {
		if propostas == nil {
			propostas = []skills.Proposta{}
		}
		data, jerr := json.MarshalIndent(propostas, "", "  ")
		if jerr != nil {
			return jerr
		}
		fmt.Fprintln(out, string(data))
		return err
	}
	printPropostas(out, propostas, dry)
	return err
}

// printPropostas lista as propostas de reincidência com o comando de aprovação do dono.
func printPropostas(out io.Writer, propostas []skills.Proposta, dry bool) {
	if len(propostas) == 0 {
		fmt.Fprintln(out, "Nenhuma assinatura em 3 ou mais features sem skill proposta.")
		return
	}
	for _, p := range propostas {
		verbo := "skill proposta"
		if dry {
			verbo = "skill a propor (dry-run)"
		}
		fmt.Fprintf(out, "%s: %s [%s] em %d features; o dono aprova com forge skills approve %s\n",
			verbo, p.Caminho, p.Assinatura, len(p.Features), p.Slug)
	}
}

func init() {
	skillsProposeCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	skillsProposeCmd.Flags().String("name", "", "Slug em kebab-case da skill (obrigatório)")
	skillsProposeCmd.Flags().String("description", "", "Descrição curta de quando usar a skill (obrigatório)")
	skillsProposeCmd.Flags().String("steps", "", "Conteúdo/passos padronizados em Markdown (obrigatório)")
	skillsProposeCmd.Flags().Bool("reincidencias", false, "Propõe uma skill para cada assinatura <regra>/<padrao> vista em 3 ou mais features (DUP-05)")
	skillsProposeCmd.Flags().Bool("dry-run", false, "Com --reincidencias, lista sem gravar")
	skillsProposeCmd.Flags().Bool("json", false, "Com --reincidencias, saída em JSON")

	skillsApproveCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	skillsApproveCmd.Flags().String("name", "", "Slug da skill a aprovar (alternativa ao argumento posicional)")

	skillsSyncCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	skillsListCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")

	skillsCmd.AddCommand(skillsProposeCmd)
	skillsCmd.AddCommand(skillsApproveCmd)
	skillsCmd.AddCommand(skillsSyncCmd)
	skillsCmd.AddCommand(skillsListCmd)
}
