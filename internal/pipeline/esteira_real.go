package pipeline

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/forge-sdd/cli/internal/config"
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
		Teto: LimiteDeVoltas,
		Git:  git,
		VCS:  ad,
	}, nil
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
