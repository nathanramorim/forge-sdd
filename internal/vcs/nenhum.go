package vcs

import "fmt"

// nenhum: sem PR. A branch fica pronta; o merge é local (RN-25).
type nenhum struct{ run Runner }

func (n *nenhum) Nome() string { return "nenhum" }

func (n *nenhum) CriarPRDraft(_ string, p NovoPR) (PR, error) {
	return PR{}, fmt.Errorf("%w: a branch %q fica pronta; o merge é local", ErrSemPR, p.Branch)
}

func (n *nenhum) ProcurarPRAberto(string, string) (*PR, error) { return nil, nil }

func (n *nenhum) CorrigirBase(string, int, string) error { return ErrSemPR }

func (n *nenhum) MarcarPronto(string, int) error { return ErrSemPR }

func (n *nenhum) CriarIssue(string, NovaIssue) (Issue, error) { return Issue{}, ErrSemPR }

func (n *nenhum) ProcurarIssueAberta(string, string) (*Issue, error) { return nil, ErrSemPR }

func (n *nenhum) ListarPRsMesclados(string, int) ([]PRMesclado, error) { return nil, ErrSemPR }

func (n *nenhum) EstadoDoPR(string, int) (EstadoPR, error) { return EstadoPR{}, ErrSemPR }

// Mesclar nunca mescla: sem PR o merge local é do dono (feat-126-06).
func (n *nenhum) Mesclar(string, Mescla) error {
	return fmt.Errorf("%w: o merge local é do dono, nenhum agente mescla na principal", ErrSemPR)
}

func (n *nenhum) DetalhesDoPR(string, int) (DetalhesPR, error) { return DetalhesPR{}, ErrSemPR }
