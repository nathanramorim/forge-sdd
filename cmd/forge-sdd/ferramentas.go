package main

import (
	"fmt"
	"io"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/ferramentas"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/forge-sdd/cli/internal/vcs"
)

// ferramentasDeps é o acesso ao sistema da checagem do gh e do tmux; os testes trocam tudo
// (TST-04: nenhum teste instala nada nem chama o gh de verdade).
type ferramentasDeps struct {
	install   ferramentas.InstallEnv
	confirmar func(pergunta string) (bool, error)
	rodar     func(argv []string) error
	runGh     ferramentas.Runner
	// execGh roda git e gh da checagem do GitHub, sem terminal.
	execGh ferramentas.Executor
}

func ferramentasReais() ferramentasDeps {
	return ferramentasDeps{
		install:   ferramentas.DefaultInstallEnv(),
		confirmar: func(p string) (bool, error) { return huhPrompter{}.Confirm(p, false) },
		rodar:     ferramentas.RodarNoTerminal,
		runGh:     ferramentas.RodarCalado,
		execGh:    ferramentas.RodarSemTerminal,
	}
}

// ferramentasEnv devolve as dependências da checagem; variável para os testes.
var ferramentasEnv = ferramentasReais

// usaGitHub diz se o VCS da Constituição de dir é o github (o único que usa o gh).
func usaGitHub(dir string) bool {
	nome, err := vcs.LeVCS(dir)
	return err == nil && nome == "github"
}

// conferirGh roda no fim do init e do update: com VCS github, confere o gh e o login. Faltando o gh,
// oferece instalar (só com terminal, sem --yes e sem --dry-run); tudo certo, não escreve nada.
func conferirGh(w io.Writer, dir string, interativo, dryRun bool) {
	if !usaGitHub(dir) {
		return
	}
	deps := ferramentasEnv()
	presente := ferramentas.Oferecer(ferramentas.GH, ferramentas.OfertaEnv{
		Install: deps.install, Interativo: interativo, DryRun: dryRun,
		Confirmar: deps.confirmar, Rodar: deps.rodar, Saida: w,
	})
	if presente && !ferramentas.Autenticado(deps.runGh) {
		fmt.Fprintln(w, "aviso: o gh está instalado, mas sem login; rode `gh auth login` para os PRs saírem pelo forge")
	}
}

// itensGitHub roda ferramentas.ChecarGitHub a partir do mesmo ambiente do preflight do forge up
// (pipeline.AmbienteGitHub) e converte com a mesma função, para o doctor e o forge up mostrarem o
// mesmo resultado (DUP-01). Só aqui há terminal para oferecer o gh auth setup-git.
func itensGitHub(dir string, deps ferramentasDeps, interativo bool) []pipeline.Item {
	amb := pipeline.AmbienteGitHub(dir)
	amb.Rodar = deps.execGh
	amb.LookPath = deps.install.LookPath
	amb.Interativo = interativo
	amb.Confirmar = deps.confirmar
	amb.RodarNoTerminal = deps.rodar
	return pipeline.ItensGitHub(ferramentas.ChecarGitHub(amb))
}

// reportFerramentas é a seção do doctor: gh, login, escopo workflow, credencial e push (com VCS
// github) e, com terminal tmux no forge.json, o tmux. As ofertas (instalar o gh, gh auth setup-git)
// só perguntam com terminal; o tmux só mostra o comando (ADR-0026 D-4).
func reportFerramentas(w io.Writer, dir string, interativo bool) {
	deps := ferramentasEnv()
	fmt.Fprintln(w, "\n🧰 Ferramentas do sistema:")
	if usaGitHub(dir) {
		presente := deps.install.Tem(ferramentas.GH.Nome) || ferramentas.Oferecer(ferramentas.GH, ferramentas.OfertaEnv{
			Install: deps.install, Interativo: interativo,
			Confirmar: deps.confirmar, Rodar: deps.rodar, Saida: w, Prefixo: "  ⚠️  ",
		})
		if presente {
			fmt.Fprint(w, pipeline.FormatPreflight(itensGitHub(dir, deps, interativo)))
		}
	} else {
		fmt.Fprintln(w, "  ℹ️  VCS diferente de github: o 'gh' não é conferido")
	}
	if cfg, found, err := config.LoadForgeConfig(dir); err == nil && found && cfg.Terminal == config.TerminalTmux {
		if deps.install.Tem(ferramentas.Tmux.Nome) {
			fmt.Fprintln(w, "  ✓ 'tmux' disponível (terminal: tmux no forge.json)")
		} else if argv, desc, ok := ferramentas.InstallPlan(deps.install, ferramentas.Tmux); ok {
			fmt.Fprintf(w, "  ⚠️  terminal: tmux no forge.json, mas o tmux não está no PATH; as sessões abrem em janelas do sistema. Para instalar (%s): %s\n", desc, ferramentas.InstallCommandLine(argv))
		} else {
			fmt.Fprintf(w, "  ⚠️  terminal: tmux no forge.json, mas o tmux não está no PATH; as sessões abrem em janelas do sistema (%s)\n", desc)
		}
	}
}
