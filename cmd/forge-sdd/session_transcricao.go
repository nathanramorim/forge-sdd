package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/forge-sdd/cli/internal/monitor"
	"github.com/forge-sdd/cli/internal/notify"
)

// usoDaTranscricao lê os contadores da transcrição do Claude Code (e dos subagentes da sessão).
// Só um caminho fora de ~/.claude/projects devolve erro (SEG-02). Qualquer outra falha avisa no
// stderr e devolve commit nil: o chamador estima por bytes e sai com código 0 (a telemetria
// nunca bloqueia). O commit grava o cursor e só deve ser chamado depois de gravar a sessão.
func usoDaTranscricao(dir, valor string, errw io.Writer) (monitor.JobUsage, func() error, error) {
	falha := func(motivo string) (monitor.JobUsage, func() error, error) {
		fmt.Fprintf(errw, "transcrição não lida (%s); tokens estimados\n", notify.Sanitize(motivo, 120, false))
		return monitor.JobUsage{}, nil, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return falha("diretório home indisponível")
	}
	caminho := valor
	if valor == "auto" {
		if caminho, err = monitor.LocalizarTranscricao(home, dir); err != nil {
			return falha(err.Error())
		}
	}
	caminho, err = monitor.ResolverTranscricao(home, caminho)
	if errors.Is(err, monitor.ErrForaDeClaudeProjects) {
		return monitor.JobUsage{}, nil, fmt.Errorf("--transcricao recusado: %w", err)
	}
	if err != nil {
		return falha(err.Error())
	}

	cursor := monitor.LerCursor(dir)
	uso, ultimo, err := monitor.LerUsoDaTranscricao(caminho, cursor.Arquivos[caminho])
	if err != nil {
		return falha(err.Error())
	}
	novo := map[string]string{caminho: ultimo}

	subs, existe := monitor.SubagentesDaTranscricao(caminho)
	if !existe && !cursor.SubagentesAvisados[caminho] {
		fmt.Fprintln(errw, "aviso: pasta de subagentes da sessão não encontrada; só a sessão principal foi somada")
		cursor.SubagentesAvisados[caminho] = true
	}
	for _, s := range subs {
		real, rerr := monitor.ResolverTranscricao(home, s)
		if rerr != nil {
			continue
		}
		su, sUltimo, serr := monitor.LerUsoDaTranscricao(real, cursor.Arquivos[real])
		if serr != nil {
			continue
		}
		uso.TokensInput += su.TokensInput
		uso.TokensOutput += su.TokensOutput
		uso.TokensCacheRead += su.TokensCacheRead
		uso.TokensCacheCreation += su.TokensCacheCreation
		uso.Turns += su.Turns
		if uso.Model == "" {
			uso.Model = su.Model
		}
		novo[real] = sUltimo
	}

	commit := func() error {
		for k, v := range novo {
			cursor.Arquivos[k] = v
		}
		return monitor.GravarCursor(dir, cursor)
	}
	return uso, commit, nil
}
