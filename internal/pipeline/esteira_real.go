package pipeline

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/bus"
	"github.com/forge-sdd/cli/internal/config"
	"github.com/forge-sdd/cli/internal/harness"
	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/notify"
	"github.com/forge-sdd/cli/internal/queue"
	"github.com/forge-sdd/cli/internal/vcs"
)

// Dependências reais da esteira (feat-126-08). Cada uma lê da principal ou da fila; nenhuma confia na
// árvore de trabalho para decidir se algo avança.

// branchDaTaskLocal acha a branch local `feat/<n>-<nn>-*` de uma task (VCS `nenhum`, sem PR). Só vale
// com exatamente uma; zero ou mais de uma branch deixam a task sem junção.
func branchDaTaskLocal(g GitReal, task string) string {
	partes := strings.SplitN(strings.TrimPrefix(task, "feat-"), "-", 2)
	if len(partes) != 2 {
		return ""
	}
	saida, _, err := g.run(nil, "for-each-ref", "--format=%(refname:short)", "refs/heads/feat/"+partes[0]+"-"+partes[1]+"-*")
	if err != nil {
		return ""
	}
	var achadas []string
	for _, l := range strings.Fields(saida) {
		if !strings.HasSuffix(l, "-integracao") {
			achadas = append(achadas, l)
		}
	}
	if len(achadas) != 1 {
		return ""
	}
	return achadas[0]
}

// DepsReaisDaEsteira monta as dependências reais para o projeto em dir. O VCS vem da Constituição da
// principal.
func DepsReaisDaEsteira(dir string) (DepsEsteira, error) {
	cfg, err := LerConfigWIP(dir)
	if err != nil {
		return DepsEsteira{}, err
	}
	ad, err := vcs.Novo(cfg.VCS, nil)
	if err != nil {
		return DepsEsteira{}, err
	}
	fc, _, err := config.LoadForgeConfig(dir)
	if err != nil {
		return DepsEsteira{}, err
	}
	git := GitReal{Dir: dir, Principal: cfg.Principal}
	return DepsEsteira{
		Now:       time.Now,
		Principal: LerBaseDaPrincipal,
		Plano:     PlanoDaEsteira(fc.Builder.MaxParallelTasks),
		Situacao: func(d, ini, task string) (SituacaoTask, error) {
			s, err := SituacaoDaFila(d, ini, task)
			if err == nil {
				s, err = EnriquecerSituacao(d, ini, task, s, ad)
			}
			if err == nil && s.Estado != "" && s.PR == 0 && cfg.VCS == "nenhum" {
				s.Branch = branchDaTaskLocal(git, task)
			}
			return s, err
		},
		Despachar: func(d, ini, task string) error {
			_, _, err := SplitPeloBuilder(d, ini, []string{task})
			return err
		},
		MarcarIntegrada: func(d, ini, task string, pr int, quando time.Time) error {
			_, _, err := queue.MarcarMesclada(d, ini, []string{task}, pr, quando)
			return err
		},
		WIP: func(ctx context.Context, d string) (ResultadoWIP, error) {
			c, err := LerConfigWIP(d)
			if err != nil {
				return ResultadoWIP{}, err
			}
			fonte, err := FontePadrao(d, c, nil)
			if err != nil {
				return ResultadoWIP{}, err
			}
			return ChecarWIP(ctx, EntradaWIP{Limite: c.Limite, RiscosAceitos: RiscosAceitosNaPrincipal(d, "", c.Limite), Fonte: fonte})
		},
		Teto:      LimiteDeVoltas,
		Git:       git,
		VCS:       ad,
		Ampliacao: AmpliacaoReal(ad, git, lerDaPrincipal),
		Fila:      FilaDaIniciativa,
		// Revisão do HEAD final (feat-126-10). ChecagemLocal e AbrirFix ficam sem ligação real: sem elas o
		// PR final não sai do draft e o fix não é aberto, e o dono é quem decide.
		ParecerFinal: ParecerDoHEAD,
		PedirRevisao: PedirRevisaoDoPRFinal(cfg.Principal),
		AvisarPronto: func(d string, n notify.Notification) error {
			ncfg, err := config.LoadNotificationsConfig(d)
			if err != nil {
				return err
			}
			_, err = notify.Dispatch(d, ncfg, n, notify.Deps{})
			return err
		},
		Reconciliar: func(d, ini string) error {
			_, err := queue.Reconciliar(d, queue.OpcoesReconciliar{Iniciativa: ini, Adaptador: ad})
			return err
		},
		Avisar: func(d string, p notify.Parada) error {
			n, ok := notify.NovaParada(p)
			if !ok {
				return errors.New("motivo de parada desconhecido")
			}
			ncfg, err := config.LoadNotificationsConfig(d)
			if err != nil {
				return err
			}
			_, err = notify.Dispatch(d, ncfg, n, notify.Deps{})
			return err
		},
	}, nil
}

// FilaDaIniciativa lista os IDs de task da fila da iniciativa.
func FilaDaIniciativa(dir, iniciativa string) ([]string, error) {
	q, err := queue.LoadForInitiative(dir, iniciativa)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, it := range q.Items {
		ids = append(ids, normalizarIdTask(it.TaskID))
	}
	return ids, nil
}

// resultadosVermelhos são os resultados de check que contam como checagem vermelha.
var resultadosVermelhos = map[string]bool{
	"FAILURE": true, "ERROR": true, "TIMED_OUT": true, "CANCELLED": true, "ACTION_REQUIRED": true, "STARTUP_FAILURE": true,
}

// EnriquecerSituacao completa a situação com o que o barramento e o VCS já sabem: jobs do Builder que
// falharam para a task, checks vermelhos e conflito no PR dela. Task mesclada ou aprovada não é
// consultada (a junção confere o HEAD por conta própria). Não ler o PR é erro, nunca "sem problema".
func EnriquecerSituacao(dir, iniciativa, task string, s SituacaoTask, ad vcs.Adaptador) (SituacaoTask, error) {
	if s.Estado == "" || s.Estado == queue.StatusMerged {
		return s, nil
	}
	falhos, err := JobsFalhosDaTask(dir, iniciativa, task)
	if err != nil {
		return s, err
	}
	s.JobsFalhos = falhos
	if s.PR <= 0 || s.Estado == queue.StatusApproved {
		return s, nil
	}
	det, err := ad.DetalhesDoPR(dir, s.PR)
	switch {
	case errors.Is(err, vcs.ErrSemPR):
		return s, nil
	case err != nil:
		return s, fmt.Errorf("ler o PR #%d de %s: %w", s.PR, task, err)
	}
	s.ConflitoDeMerge = det.Conflitante
	for _, ck := range det.Checks {
		if resultadosVermelhos[strings.ToUpper(ck.Resultado)] {
			s.ChecagemVermelha = 1
			break
		}
	}
	return s, nil
}

// JobsFalhosDaTask conta os jobs do Builder em `failed` que são da task nesta iniciativa.
func JobsFalhosDaTask(dir, iniciativa, task string) (int, error) {
	entradas, err := bus.List(dir, layout.RoleBuilder, layout.StateFailed)
	if err != nil {
		return 0, fmt.Errorf("ler os jobs falhos: %w", err)
	}
	n := 0
	for _, e := range entradas {
		if e.Job.Initiative != "" && e.Job.Initiative != iniciativa {
			continue
		}
		for _, id := range e.Job.TaskIDs {
			if normalizarIdTask(id) == task {
				n++
				break
			}
		}
	}
	return n, nil
}

var reBranchSegura = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]{0,120}$`)

// AmpliacaoReal confere o diff da task contra a previsão da spec **na principal** (nunca a da
// árvore: a branch da task é quem está sob suspeita). Sem como ler o diff ou a spec, devolve erro e
// a esteira não avança: não ler não é "sem ampliação".
func AmpliacaoReal(ad vcs.Adaptador, git GitReal, lerPrincipal func(dir, relativo string) (string, bool)) func(dir, iniciativa, task string, sit SituacaoTask, base BaseDaPrincipal) ([]harness.Ampliacao, error) {
	return func(dir, iniciativa, task string, sit SituacaoTask, base BaseDaPrincipal) ([]harness.Ampliacao, error) {
		var alterados []string
		switch {
		case sit.PR > 0:
			det, err := ad.DetalhesDoPR(dir, sit.PR)
			if err != nil {
				return nil, fmt.Errorf("ler os arquivos do PR: %w", err)
			}
			for _, a := range det.Arquivos {
				alterados = append(alterados, a.Caminho)
			}
		case sit.Branch != "" && reBranchSegura.MatchString(sit.Branch):
			saida, _, err := git.run(nil, "diff", "--name-only", "--no-renames", "refs/remotes/origin/"+base.Nome+"..."+"refs/heads/"+sit.Branch, "--")
			if err != nil {
				return nil, fmt.Errorf("ler o diff da branch: %w", err)
			}
			alterados = strings.Fields(saida)
		default:
			return nil, errors.New("a task não tem PR nem branch para conferir")
		}
		pasta := "sdd/discovery/" + iniciativa + "/features/"
		var spec string
		for _, f := range base.Features {
			if m := taskFileRe.FindStringSubmatch(f); m != nil && m[1] == task {
				spec = pasta + f
			}
		}
		if spec == "" {
			return nil, errors.New("a spec da task não está na principal")
		}
		texto, ok := lerPrincipal(dir, spec)
		if !ok {
			return nil, errors.New("a spec da task não pôde ser lida na principal")
		}
		return DetectarAmpliacao(EntradaAmpliacao{Iniciativa: iniciativa, SpecDaTask: spec, Alterados: alterados, Previsao: PrevisaoDaSpec(texto)}), nil
	}
}

// EsteiraReal é o gancho do condutor: avança, na ordem do ID, as iniciativas com os dois valores de
// modo e a aprovação na principal. Devolve só avisos saneados; sem os valores, não faz nada.
func EsteiraReal(ctx context.Context, dir string) []string {
	// Sem os dois valores na principal (ou sem conseguir lê-la) não há esteira: nada a fazer e nada a avisar.
	txt, ok := lerDaPrincipal(dir, caminhoConstituicao)
	if !ok {
		return nil
	}
	if m, err := vcs.LeModosDaBranchBase(txt); err != nil || !m.EsteiraFluida() {
		return nil
	}
	d, err := DepsReaisDaEsteira(dir)
	if err != nil {
		return []string{"esteira: " + LimparTextoDelegacao(err.Error(), 160)}
	}
	rels, avisos := AvancarTodas(ctx, dir, d)
	for _, r := range rels {
		for _, a := range r.Acoes {
			avisos = append(avisos, fmt.Sprintf("esteira %s: %s", r.Iniciativa, a))
		}
	}
	return avisos
}

// PedirRevisaoDoPRFinal enfileira o job de revisão do HEAD final do PR final. O id leva o HEAD: o
// mesmo HEAD não gera job duplicado (Enqueue é idempotente) e commit novo gera um job novo.
func PedirRevisaoDoPRFinal(principal string) func(dir, iniciativa string, pr int, head string) error {
	return func(dir, iniciativa string, pr int, head string) error {
		integ, err := BranchDeIntegracao(iniciativa)
		if err != nil {
			return err
		}
		fc, _, err := config.LoadForgeConfig(dir)
		if err != nil {
			return err
		}
		job := goalJob(fc, principal, iniciativa, "sdd/discovery/"+iniciativa+"/plan.md", nil, "pr-final-"+iniciativa+"-"+curtoSHA(head), time.Now())
		job.Type = bus.TypePRReview
		job.Title = "PR final de " + iniciativa
		job.PR = bus.PR{Number: &pr, Branch: integ, BaseBranch: principal}
		_, _, err = bus.Enqueue(dir, layout.RoleReviewer, job, time.Now())
		return err
	}
}
