package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/forge-sdd/cli/internal/hook"
	"github.com/forge-sdd/cli/internal/pipeline"
)

// confirmarNoTerminal mostra o texto e lê a resposta do terminal de controle (/dev/tty; CONIN$ no Windows),
// nunca do stdin: o dono digita a frase de confirmação. É variável para os testes.
var confirmarNoTerminal = func(texto string) (string, error) {
	nome := "/dev/tty"
	if runtime.GOOS == "windows" {
		nome = "CONIN$"
	}
	f, err := os.Open(nome)
	if err != nil {
		return "", fmt.Errorf("sem terminal de controle: %w", err)
	}
	defer f.Close()
	fmt.Fprint(os.Stderr, texto)
	return bufio.NewReader(f).ReadString('\n')
}

var liberarMergeCmd = &cobra.Command{
	Use:   "liberar-merge <pr>",
	Short: "O dono libera a mescla de um PR de feature, para aquele PR e aquele HEAD, uma vez",
	Long: `Grava .forge/state/merge-liberado.json com o PR, o HEAD que o GitHub informa agora, a hora e uma prova
(HMAC-SHA256) feita com um segredo do dono que fica fora do projeto, na pasta de configuração do usuário
(forge-sdd/segredo, 0600, criado na primeira vez). O Líder só mescla o PR de feature com essa liberação
(--squash --match-head-commit) e 3 checks verdes; a liberação vale uma mescla e cai se o HEAD mudar. Antes de
gravar, confere a Conferência conforme da entrega para o HEAD e os 3 checks verdes, mostra o PR, o HEAD e o
resumo do parecer, e pede que o dono digite "liberar PR <n> HEAD <sha7>" no terminal de controle (/dev/tty). A
liberação vale 24 h.

Exige terminal interativo (TTY). Um terminal pseudo-interativo também satisfaz essa checagem, então a garantia
real é o segredo, e não o TTY. Se o "! forge liberar-merge <pr>" do prompt do agente rodar sem terminal e for
recusado, rode o comando num terminal seu, na raiz do projeto.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		pr, err := strconv.Atoi(args[0])
		if err != nil || pr <= 0 {
			return fmt.Errorf("número de PR inválido: %q", args[0])
		}
		lib, err := pipeline.LiberarMerge(hook.ProjectRoot(), pr, isInteractive(), confirmarNoTerminal, nil, time.Now())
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
