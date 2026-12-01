package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/forge-sdd/cli/internal/licoes"
	"github.com/spf13/cobra"
)

var lessonsCmd = &cobra.Command{
	Use:   "lessons",
	Short: "Gerenciamento dos artefatos de aprendizado em sdd/memory/licoes/<id>.md e sdd/memory/lessons.md",
}

var lessonsAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Registra uma lição aprendida a partir de um fix aprovado, de forma determinística",
	Long: `Acrescenta uma entrada "padrão → correção (referência)" a sdd/memory/licoes/<RULE>.md
(quando --rule é informada) e a sdd/memory/lessons.md, aparando entradas antigas para manter
o orçamento de tamanho (2 KB). Com --padrao <slug> (exige --rule), a entrada ganha a marca
[<RULE>/<slug>] e conta na mesma assinatura dos achados dos pareceres. O registro do parecer
(forge queue review, forge bus review) já grava sozinho a lição de um achado repetido.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		targetDir, _ := cmd.Flags().GetString("dir")
		if targetDir == "" {
			targetDir = "."
		}
		pattern, _ := cmd.Flags().GetString("pattern")
		fix, _ := cmd.Flags().GetString("fix")
		ref, _ := cmd.Flags().GetString("ref")
		rule, _ := cmd.Flags().GetString("rule")
		padrao, _ := cmd.Flags().GetString("padrao")

		if pattern == "" || fix == "" {
			return fmt.Errorf("--pattern e --fix são obrigatórios")
		}
		if padrao != "" && strings.TrimSpace(rule) == "" {
			return errors.New("--padrao exige --rule: a assinatura é <regra>/<padrao>")
		}

		var path string
		var err error
		if strings.TrimSpace(rule) != "" {
			path, err = licoes.Registrar(targetDir, rule, padrao, pattern, fix, ref)
		} else {
			path, err = licoes.AppendLesson(targetDir, pattern, fix, ref)
		}
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "✓ Lição registrada em %s\n", saneado(path))
		return nil
	},
}

var lessonsPadroesCmd = &cobra.Command{
	Use:   "padroes",
	Short: "Lista as assinaturas <regra>/<padrao> já vistas, com as features e se já há lição",
	Long: `Lê os pareceres em sdd/discovery/*/verdicts/ (e verdicts/historico/) e as marcas em
sdd/memory/licoes/*.md. O reviewer roda antes do parecer e reusa o slug quando a classe do
achado é a mesma; só cria slug novo quando a classe é nova.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		rule, _ := cmd.Flags().GetString("rule")
		asJSON, _ := cmd.Flags().GetBool("json")
		occ, err := licoes.Ocorrencias(dir)
		if err != nil {
			return err
		}
		lista := make([]licoes.Ocorrencia, 0, len(occ))
		for _, o := range occ {
			if rule == "" || o.Regra == strings.TrimSpace(rule) {
				lista = append(lista, o)
			}
		}
		sort.Slice(lista, func(i, j int) bool { return lista[i].Assinatura < lista[j].Assinatura })
		return imprimirPadroes(cmd.OutOrStdout(), lista, asJSON)
	},
}

func imprimirPadroes(out io.Writer, lista []licoes.Ocorrencia, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(lista)
	}
	if len(lista) == 0 {
		fmt.Fprintln(out, "nenhuma assinatura registrada ainda")
		return nil
	}
	for _, o := range lista {
		licao := "sem lição"
		if o.Licao {
			licao = "com lição"
		}
		fmt.Fprintf(out, "%s  features=%d  %s\n", saneado(o.Assinatura), len(o.Features), licao)
	}
	return nil
}

func init() {
	lessonsAddCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	lessonsAddCmd.Flags().String("rule", "", "ID da rule na Constituição (ex: COD-02, DUP-10)")
	lessonsAddCmd.Flags().String("pattern", "", "Padrão de erro identificado (obrigatório)")
	lessonsAddCmd.Flags().String("fix", "", "Correção aplicada (obrigatório)")
	lessonsAddCmd.Flags().String("ref", "", "Referência da feature/fix (ex: sdd/features/fix-50-....md)")
	lessonsAddCmd.Flags().String("padrao", "", "Slug da classe do achado (exige --rule); grava a marca [<rule>/<padrao>]")

	lessonsPadroesCmd.Flags().String("dir", ".", "Diretório alvo do projeto Forge-SDD")
	lessonsPadroesCmd.Flags().String("rule", "", "Filtra pelas assinaturas de uma rule (ex: FLX-03)")
	lessonsPadroesCmd.Flags().Bool("json", false, "Saída em JSON")

	lessonsCmd.AddCommand(lessonsAddCmd, lessonsPadroesCmd)
}
