package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/forge-sdd/cli/internal/gate"
	"github.com/forge-sdd/cli/internal/modulo"
	"github.com/forge-sdd/cli/internal/notify"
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

// lerConstituicaoBase lê a Constituição da branch principal pela leitura única do gate (DUP-01):
// a base vem do forge.json da própria principal, nunca da árvore de trabalho, e não há fallback
// para branch local. Sem atualizar a origem: o --help não faz rede. Sem leitura, sem módulo.
func lerConstituicaoBase(dir string) (string, error) {
	txt, ok := gate.ArquivoDaPrincipal(dir, "sdd/memory/constitution.md", false)
	if !ok {
		return "", errors.New("Constituição da branch principal ilegível")
	}
	return txt, nil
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

// reservados são nomes que o cobra cria depois do registro (ou usa internamente) e o comando
// oculto do próprio forge; nenhum módulo pode tomá-los.
var reservados = map[string]bool{"help": true, "completion": true, "__complete": true, "__completeNoDesc": true, "modulo": true}

func existe(root *cobra.Command, nome string) bool {
	if reservados[nome] {
		return true
	}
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
