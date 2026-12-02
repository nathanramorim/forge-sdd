package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/spf13/cobra"
)

// Pontos de injeção dos testes (TST-04): o ambiente do usuário e a E/S do módulo.
var (
	moduloAmbiente = os.Environ
	moduloStdin    = func() *os.File { return os.Stdin }
	moduloStdout   = func() *os.File { return os.Stdout }
	moduloStderr   = func() *os.File { return os.Stderr }
)

const secaoModulosMarca = "\n\nMódulos:\n"

// depsModulos são as leituras reais da Constituição. A local é só um filtro barato (uma leitura
// de arquivo do projeto, sem processo); quem libera é a da branch base (ADR-0022).
func depsModulos() modulo.Deps {
	return modulo.Deps{ConstituicaoLocal: lerConstituicaoLocal, ConstituicaoBase: lerConstituicaoBase}
}

func lerConstituicaoLocal(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "sdd", "memory", "constitution.md"))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

// lerConstituicaoBase lê a Constituição da branch base com `git show`, preferindo o remoto. Sem
// base legível devolve erro, e sem leitura não há módulo (falha em fechar).
func lerConstituicaoBase(dir string) (string, error) {
	base := config.DefaultForgeConfig().BaseBranch
	if cfg, found, err := config.LoadForgeConfig(dir); err == nil && found && cfg.BaseBranch != "" {
		base = cfg.BaseBranch
	}
	if err := queue.ValidBranchName(base); err != nil {
		return "", err
	}
	var ultimo error
	for _, ref := range []string{"origin/" + base, base} {
		out, err := layout.Git(dir, "show", ref+":sdd/memory/constitution.md")
		if err == nil {
			return out, nil
		}
		ultimo = err
	}
	return "", ultimo
}

// precisaCarregarModulos evita verificar hashes quando o comando pedido já é um comando do forge:
// só o --help, a ausência de comando e um nome desconhecido (que pode ser um módulo) pagam.
func precisaCarregarModulos(root *cobra.Command, args []string) bool {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") || args[0] == "help" {
		return true
	}
	c, _, err := root.Find(args)
	return err != nil || c == root
}

// registrarModulos acrescenta um comando por módulo ativo e a seção "Módulos" do --help. Sem
// módulo ativo não muda nada. Devolve a função que desfaz o registro (usada pelos testes).
func registrarModulos(root *cobra.Command, dir string, d modulo.Deps) func() {
	if d.Raiz == nil {
		d.Raiz = moduloRaiz
	}
	ativos := modulo.Ativos(dir, d)
	var criados []*cobra.Command
	var linhas []string
	for _, a := range ativos {
		if existe(root, a.Nome) {
			continue
		}
		c := comandoDoModulo(dir, a)
		root.AddCommand(c)
		criados = append(criados, c)
		linhas = append(linhas, linhaDoModulo(a))
	}
	if len(criados) == 0 {
		return func() {}
	}
	longoOriginal := root.Long
	root.Long = longoOriginal + secaoModulosMarca + strings.Join(linhas, "\n")
	return func() {
		root.RemoveCommand(criados...)
		root.Long = longoOriginal
	}
}

func existe(root *cobra.Command, nome string) bool {
	for _, c := range root.Commands() {
		if c.Name() == nome || c.HasAlias(nome) {
			return true
		}
	}
	return false
}

func linhaDoModulo(a modulo.Ativo) string {
	l := fmt.Sprintf("  %-12s %s", a.Nome, a.Versao)
	if len(a.Manifesto.Comandos) > 0 {
		l += "  (" + notify.Sanitize(strings.Join(a.Manifesto.Comandos, ", "), 80, false) + ")"
	}
	return l
}

// comandoDoModulo repassa tudo que vem depois do nome ao módulo, sem interpretar flag
// (DisableFlagParsing), com o terminal herdado e sem prazo. O comando é oculto no help padrão:
// quem o lista é a seção "Módulos".
func comandoDoModulo(dir string, a modulo.Ativo) *cobra.Command {
	return &cobra.Command{
		Use:                a.Nome,
		Short:              "Módulo externo " + a.Nome + " " + a.Versao,
		Hidden:             true,
		DisableFlagParsing: true,
		SilenceUsage:       true,
		RunE: func(cmd *cobra.Command, args []string) error {
			// O main imprime o erro; o cobra não repete nem mostra o uso (a saída é do módulo).
			cmd.SilenceUsage, cmd.SilenceErrors = true, true
			r, err := moduloRaiz()
			if err != nil {
				return err
			}
			codigo, err := modulo.Executar(r, a, modulo.Exec{
				Dir:      dir,
				Args:     args,
				Ambiente: moduloAmbiente(),
				Stdin:    moduloStdin(),
				Stdout:   moduloStdout(),
				Stderr:   moduloStderr(),
			})
			if err != nil {
				return err
			}
			if codigo != 0 {
				return exitCodeErr{code: codigo}
			}
			return nil
		},
	}
}
