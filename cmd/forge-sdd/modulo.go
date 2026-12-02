package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/vcs"
	"github.com/spf13/cobra"
)

// Pontos de injeção dos testes (TST-04): a pasta do usuário, o terminal e o menu.
var (
	moduloRaiz      = modulo.RaizPadrao
	moduloConfirmar = func(r modulo.Resumo) (bool, error) {
		v, err := huhPrompter{}.Select(tituloAutorizacao(r), []menuOption{
			{Label: "Não autorizar", Value: "nao"},
			{Label: "Autorizar esta versão", Value: "sim"},
		}, "nao")
		return v == "sim", err
	}
)

// tituloAutorizacao é o que o dono lê antes de autorizar. O GH_TOKEN declarado é entregue de
// verdade ao módulo, então o texto o diz sem rodeio (SEG-04).
func tituloAutorizacao(r modulo.Resumo) string {
	t := fmt.Sprintf("Autorizar o módulo %s %s?\nsha256 do binário: %s\nsha256 do manifesto: %s\npermissões declaradas (não impostas): %s",
		r.Nome, r.Versao, r.HashBinario, r.HashManifesto, listaOuNenhuma(r.Permissoes))
	if r.RecebeGHToken {
		t += "\nATENÇÃO: este módulo receberá o seu GH_TOKEN."
	}
	return t
}

func listaOuNenhuma(l []string) string {
	if len(l) == 0 {
		return "nenhuma"
	}
	return strings.Join(l, "; ")
}

var moduloCmd = &cobra.Command{
	Use:    "modulo",
	Short:  "Instala, autoriza e remove módulos externos (ADR-0038)",
	Hidden: true,
}

var moduloListarCmd = &cobra.Command{
	Use:   "listar",
	Short: "Lista os módulos instalados e se cada versão está autorizada",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		r, err := moduloRaiz()
		if err != nil {
			return err
		}
		itens, err := modulo.Listar(r)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if len(itens) == 0 {
			fmt.Fprintln(out, "nenhum módulo instalado")
			return nil
		}
		for _, it := range itens {
			estado := "não autorizado"
			if it.Autorizado {
				estado = "autorizado"
			}
			fmt.Fprintf(out, "%s %s  %s  sha256 %s\n", it.Nome, it.Versao, estado, it.HashBinario)
		}
		return nil
	},
}

var moduloInstalarCmd = &cobra.Command{
	Use:   "instalar --de <arquivo.tar.gz|https> --sha256 <hash>",
	Short: "Instala um módulo de um pacote conferido por sha256; não executa nem autoriza",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		de, _ := cmd.Flags().GetString("de")
		sha, _ := cmd.Flags().GetString("sha256")
		dry, _ := cmd.Flags().GetBool("dry-run")
		r, err := moduloRaiz()
		if err != nil {
			return err
		}
		plano, err := modulo.Instalar(r, de, sha, dry, modulo.Opcoes{})
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		verbo := "instalado"
		if dry {
			verbo = "seria instalado (--dry-run, nada gravado)"
		}
		fmt.Fprintf(out, "módulo %s %s %s em %s\n", plano.Manifesto.Nome, plano.Manifesto.Versao, verbo, plano.Destino)
		fmt.Fprintf(out, "sha256 do binário: %s\npermissões declaradas (não impostas): %s\n", plano.HashBinario, listaOuNenhuma(plano.Manifesto.Permissoes))
		if !dry {
			fmt.Fprintf(out, "ainda não autorizado: rode `forge modulo aprovar %s %s`\n", plano.Manifesto.Nome, plano.Manifesto.Versao)
		}
		return nil
	},
}

var moduloAprovarCmd = &cobra.Command{
	Use:   "aprovar <nome> <versão>",
	Short: "Autoriza uma versão instalada, por menu; só o dono, em terminal e fora do modo sem-humano",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		yes, _ := cmd.Flags().GetBool("yes")
		// Falha em fechar: Constituição ilegível ou modo inválido nunca vira autorização.
		modos, err := vcs.LeModos(dir)
		if err != nil {
			return err
		}
		r, err := moduloRaiz()
		if err != nil {
			return err
		}
		err = modulo.Aprovar(r, args[0], args[1], modulo.Pedido{
			RevisaoHumana: modos.RevisaoHumana,
			Terminal:      isInteractive(),
			Yes:           yes,
			Confirmar:     moduloConfirmar,
		})
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "módulo %s %s autorizado\n", args[0], args[1])
		return nil
	},
}

var moduloRemoverCmd = &cobra.Command{
	Use:   "remover <nome> [versão]",
	Short: "Remove um módulo instalado (uma versão ou todas) e o registro de confiança",
	Args:  cobra.RangeArgs(1, 2),
	RunE: func(cmd *cobra.Command, args []string) error {
		dry, _ := cmd.Flags().GetBool("dry-run")
		versao := ""
		if len(args) == 2 {
			versao = args[1]
		}
		r, err := moduloRaiz()
		if err != nil {
			return err
		}
		pastas, err := modulo.Remover(r, args[0], versao, dry)
		if err != nil {
			return err
		}
		verbo := "removida"
		if dry {
			verbo = "seria removida (--dry-run, nada apagado)"
		}
		for _, p := range pastas {
			fmt.Fprintf(cmd.OutOrStdout(), "pasta %s %s\n", p, verbo)
		}
		return nil
	},
}

// fontesDoContexto liga o instantâneo às leituras únicas do core (DUP-01).
func fontesDoContexto() modulo.Fontes {
	return modulo.Fontes{
		Classificar: pipeline.ClassificarIniciativa,
		Modo:        config.ModoDaSessao,
		WIPHumano: func(dir string) int {
			m, err := vcs.LeModos(dir)
			if err != nil {
				return 0
			}
			return m.WIPHumano
		},
		MaxParalelas: func(dir string) int {
			cfg, _, err := config.LoadForgeConfig(dir)
			if err != nil {
				return 0
			}
			return cfg.Builder.MaxParallelTasks
		},
	}
}

var moduloContextoCmd = &cobra.Command{
	Use:   "contexto --json",
	Short: "Foto de leitura do estado da esteira para um módulo; não grava nada",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		if asJSON, _ := cmd.Flags().GetBool("json"); !asJSON {
			return errors.New("use --json: o instantâneo só existe em JSON")
		}
		foto, err := modulo.Contexto(dir, fontesDoContexto())
		if err != nil {
			return err
		}
		data, err := json.Marshal(foto)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	},
}

func init() {
	moduloContextoCmd.Flags().String("dir", ".", "projeto de onde lê o estado")
	moduloContextoCmd.Flags().Bool("json", false, "entrega o instantâneo em JSON (obrigatório)")
	moduloInstalarCmd.Flags().String("de", "", "pacote .tar.gz: arquivo local ou https público")
	moduloInstalarCmd.Flags().String("sha256", "", "sha256 esperado do pacote (64 hexadecimais)")
	moduloInstalarCmd.Flags().Bool("dry-run", false, "valida tudo e não grava nada")
	moduloAprovarCmd.Flags().String("dir", ".", "projeto de onde lê o Modo de revisão humana")
	moduloAprovarCmd.Flags().Bool("yes", false, "não autoriza: autorizar é sempre por menu, pelo dono")
	moduloRemoverCmd.Flags().Bool("dry-run", false, "mostra o que seria removido e não apaga nada")
	moduloCmd.AddCommand(moduloListarCmd, moduloInstalarCmd, moduloAprovarCmd, moduloRemoverCmd, moduloContextoCmd)
	rootCmd.AddCommand(moduloCmd)
}
