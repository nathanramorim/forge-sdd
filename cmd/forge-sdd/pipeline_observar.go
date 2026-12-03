package main

import (
	"context"
	"fmt"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/pipeline"
	"github.com/spf13/cobra"
)

// observarContexto devolve o contexto do condutor, cancelado por Ctrl-C, SIGTERM ou SIGHUP.
// Variável para os testes injetarem um contexto que não depende de sinal real (TST-04).
var observarContexto = func(pai context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(pai, sinaisDeEncerramento(signal.Ignored)...)
}

// observarDeps monta as dependências reais do condutor e a função que as encerra; os testes a
// trocam por um executor falso, para nenhum teste subir processo real.
var observarDeps = func(dryRun bool) (pipeline.DepsCondutor, func(), error) {
	if dryRun {
		return pipeline.DepsCondutor{DryRun: true}, func() {}, nil
	}
	l, err := pipeline.NovoLancadorDeWorkers()
	if err != nil {
		return pipeline.DepsCondutor{}, nil, err
	}
	return pipeline.DepsCondutor{Subir: l.Subir, Esteira: pipeline.EsteiraReal}, l.Encerrar, nil
}

// observarGit é o git da checagem de partida (injetável).
var observarGit pipeline.PreflightGit = pipeline.PreflightGitReal

var pipelineObservarCmd = &cobra.Command{
	Use:   "observar [--intervalo 60s] [--dry-run]",
	Short: "Condutor em segundo plano: sobe um worker do papel quando há job elegível e nenhum worker vivo",
	Long: `Processo em Go, sem modelo, que faz a fila andar enquanto a sessão estiver aberta: a cada
intervalo (mínimo 30 s) confere, por papel, se há job de iniciativa ativa e nenhum worker vivo e,
se for o caso, sobe "forge worker --role <papel> --once". No máximo um worker por papel por projeto.

Não avança estado, não grava aprovação, não mescla e não marca PR pronto. Com VCS nenhum ou
Módulos permitidos = nenhum nunca chama gh nem az. Só uma instância por projeto (trava em
.forge/runtime/condutor/condutor-observar.lock, com o .guarda ao lado). Sem branch principal, ou sem remoto com VCS github, para e pergunta.
Encerra limpo com Ctrl-C, SIGTERM ou SIGHUP. --dry-run só mostra o que subiria: não sobe nem grava.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		intervalo, _ := cmd.Flags().GetDuration("intervalo")
		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if intervalo < pipeline.IntervaloMinimoCondutor {
			return exitCodeErr{code: 2, msg: fmt.Sprintf("--intervalo %s abaixo do mínimo de %s", intervalo, pipeline.IntervaloMinimoCondutor)}
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		cfg, found, err := config.LoadForgeConfig(abs)
		if err != nil {
			return err
		}
		if !found {
			return pipeline.ErrNotPipelineMode
		}
		cmd.SilenceUsage = true
		out := cmd.OutOrStdout()
		items := pipeline.ChecarPrincipalERemoto(abs, cfg.BaseBranch, observarGit)
		if pipeline.PreflightBlocked(items) {
			fmt.Fprint(out, pipeline.FormatPreflight(items))
			return exitCodeErr{code: 1, msg: "o condutor não inicia: " + primeiroBloqueio(items)}
		}
		deps, encerrar, err := observarDeps(dryRun)
		if err != nil {
			return err
		}
		ctx, cancel := observarContexto(cmd.Context())
		defer cancel()
		fmt.Fprintf(out, "[condutor] observando %s a cada %s%s (Ctrl-C encerra)\n", filepath.Base(abs), intervalo, mensagemDryRun(dryRun))
		return pipeline.Observar(ctx, abs, pipeline.OpcoesObservar{Intervalo: intervalo, Deps: deps, Out: out, Encerrar: encerrar})
	},
}

func mensagemDryRun(dryRun bool) string {
	if dryRun {
		return " (dry-run: nada sobe e nada é gravado)"
	}
	return ""
}

func primeiroBloqueio(items []pipeline.Item) string {
	for _, it := range items {
		if it.Level == pipeline.LevelBlock {
			return strings.TrimSpace(it.Message)
		}
	}
	return ""
}

func init() {
	pipelineObservarCmd.Flags().String("dir", ".", "Diretório do projeto Forge-SDD")
	pipelineObservarCmd.Flags().Duration("intervalo", pipeline.IntervaloPadraoCondutor, "Intervalo entre passadas (mínimo 30s)")
	pipelineObservarCmd.Flags().Bool("dry-run", false, "Só mostra o que subiria: não sobe processo e não grava nada")
	pipelineCmd.AddCommand(pipelineObservarCmd)
}
