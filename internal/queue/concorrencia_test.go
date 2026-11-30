package queue

// Concorrência entre processos reais (fix-106-40, emenda de 30/11/2026). Cada ajudante é este
// mesmo binário de teste reexecutado: ele avisa que está pronto, espera a largada (stdin fechado)
// e executa uma operação da fila. Assim os processos disputam os arquivos de verdade.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	envPedido     = "FORGE_TESTE_PEDIDO"
	marcaPronto   = "ajudante:pronto"
	marcaResposta = "ajudante:resposta "
)

// Repetições por cenário. Sem a trava, a menor taxa de falha medida em 30/11/2026 (darwin/arm64,
// 200 repetições) foi de 195 em 200; com 20 repetições, o código sem trava ainda passaria com
// chance menor que um em um milhão mesmo que a taxa caísse a 50% em outra máquina.
const (
	repsConformeEViolacao = 20
	repsSemHead           = 20
	repsNegativos         = 20
	repsOutrosEscritores  = 20
)

// pedido é a operação que um ajudante executa.
type pedido struct {
	Op      string `json:"op"`
	Dir     string `json:"dir"`
	Alvo    string `json:"alvo,omitempty"`
	Head    string `json:"head,omitempty"`
	Parecer []byte `json:"parecer,omitempty"`
}

var operacoesDoAjudante = map[string]func(pedido) error{
	"fora": func(p pedido) error {
		_, err := RegistrarForaDaFila(p.Dir, p.Alvo, p.Parecer, OpcoesRevisao{Head: &p.Head, Ponto: "entrega", Modo: "normal"})
		return err
	},
	"revisar": func(p pedido) error {
		op := OpcoesRevisao{Modo: "normal"}
		if p.Head != "" {
			op.Head = &p.Head
		}
		_, err := Revisar(p.Dir, p.Alvo, p.Parecer, op)
		return err
	},
	"next":     func(p pedido) error { _, err := Next(p.Dir); return err },
	"complete": func(p pedido) error { return Complete(p.Dir, p.Alvo) },
	"enqueue": func(p pedido) error {
		return Enqueue(p.Dir, "", "", p.Alvo, "t", "spec.md", nil)
	},
	"status": func(p pedido) error {
		_, err := SetTaskStatuses(p.Dir, iniTeste, []string{p.Alvo}, StatusReviewPending)
		return err
	},
	"bloquear": func(p pedido) error {
		_, err := BlockTasks(p.Dir, iniTeste, []string{p.Alvo}, "motivo")
		return err
	},
	"base":   func(p pedido) error { return SetBase(p.Dir, "main") },
	"origem": func(p pedido) error { return SetOrigem(p.Dir, iniTeste, OrigemTocaAi) },
	"item": func(p pedido) error {
		return AddItem(p.Dir, iniTeste, QueueItem{TaskID: p.Alvo, Status: StatusQueued})
	},
}

// TestAjudanteDeProcesso só age quando reexecutado por um teste de concorrência.
func TestAjudanteDeProcesso(t *testing.T) {
	bruto := os.Getenv(envPedido)
	if bruto == "" {
		return
	}
	var p pedido
	require.NoError(t, json.Unmarshal([]byte(bruto), &p))
	operacao := operacoesDoAjudante[p.Op]
	require.NotNil(t, operacao, p.Op)
	layout.SetOverride("")
	fmt.Println(marcaPronto)
	if p.Op != opSegurar {
		_, _ = io.Copy(io.Discard, os.Stdin)
	}
	resposta := ""
	if err := operacao(p); err != nil {
		resposta = err.Error()
	}
	b, err := json.Marshal(resposta)
	require.NoError(t, err)
	fmt.Println(marcaResposta + string(b))
}

// opSegurar é a única operação que lê o stdin por conta própria (ver trava_test.go).
const opSegurar = "segurar"

type ajudante struct {
	cmd     *exec.Cmd
	largada io.WriteCloser
	saida   *bufio.Scanner
}

func iniciarAjudante(t *testing.T, p pedido) *ajudante {
	t.Helper()
	b, err := json.Marshal(p)
	require.NoError(t, err)
	cmd := exec.Command(os.Args[0], "-test.run=^TestAjudanteDeProcesso$", "-test.v")
	cmd.Env = append(os.Environ(), envPedido+"="+string(b), layout.EnvInitiative+"=")
	largada, err := cmd.StdinPipe()
	require.NoError(t, err)
	saida, err := cmd.StdoutPipe()
	require.NoError(t, err)
	cmd.Stderr = os.Stderr
	require.NoError(t, cmd.Start())
	a := &ajudante{cmd: cmd, largada: largada, saida: bufio.NewScanner(saida)}
	a.saida.Buffer(make([]byte, 64<<10), 1<<20)
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	return a
}

// esperar lê a saída até a linha com o prefixo e devolve o resto dela.
func (a *ajudante) esperar(t *testing.T, prefixo string) string {
	t.Helper()
	for a.saida.Scan() {
		if resto, ok := strings.CutPrefix(a.saida.Text(), prefixo); ok {
			return resto
		}
	}
	t.Fatalf("o ajudante terminou sem escrever %q (%v)", prefixo, a.saida.Err())
	return ""
}

// emParalelo larga todos os pedidos ao mesmo tempo, cada um em um processo, e devolve o erro de
// cada um (vazio quando deu certo).
func emParalelo(t *testing.T, pedidos ...pedido) []string {
	t.Helper()
	ajudantes := make([]*ajudante, len(pedidos))
	for i, p := range pedidos {
		ajudantes[i] = iniciarAjudante(t, p)
	}
	for _, a := range ajudantes {
		a.esperar(t, marcaPronto)
	}
	for _, a := range ajudantes {
		require.NoError(t, a.largada.Close())
	}
	erros := make([]string, len(pedidos))
	for i, a := range ajudantes {
		require.NoError(t, json.Unmarshal([]byte(a.esperar(t, marcaResposta)), &erros[i]))
		for a.saida.Scan() { // esvazia a saída antes do Wait
		}
		require.NoError(t, a.cmd.Wait())
	}
	return erros
}

// conformesDoHEAD lista o que o guard aceitaria: conforme do head em */verdicts/*.json.
func conformesDoHEAD(t *testing.T, dir, head string) []string {
	t.Helper()
	arquivos, err := filepath.Glob(filepath.Join(dir, "sdd", "discovery", "*", "verdicts", "*.json"))
	require.NoError(t, err)
	var out []string
	for _, a := range arquivos {
		v := lerVeredito(t, a)
		if v.Veredito == VerdictConforme && v.HeadSHA == head {
			out = append(out, filepath.Base(a))
		}
	}
	return out
}

func TestConcorrenciaConformeEViolacaoDeixamGuardFechado(t *testing.T) {
	dir, _ := repoRegistro(t)
	falhas, primeira := 0, ""
	for r := 0; r < repsConformeEViolacao; r++ {
		head := novoCommit(t, dir)
		testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusReviewPending, "")))
		conforme := pedido{Op: "fora", Dir: dir, Alvo: "alvo-c", Head: head, Parecer: parecer("conforme", "c")}
		if r%2 == 1 { // metade das repetições disputa com a task da fila, com --head
			conforme = pedido{Op: "revisar", Dir: dir, Alvo: "90-01", Head: head, Parecer: parecer("conforme", "c")}
		}
		erros := emParalelo(t, conforme,
			pedido{Op: "fora", Dir: dir, Alvo: "alvo-v", Head: head, Parecer: parecer("violacao", "v")})
		aberto := conformesDoHEAD(t, dir, head)
		recusaEsperada := erros[0] == "" || strings.Contains(erros[0], "violacao")
		if len(aberto) > 0 || erros[1] != "" || !recusaEsperada {
			falhas++
			if primeira == "" {
				primeira = fmt.Sprintf("guard aceitaria %v; erros %q", aberto, erros)
			}
		}
	}
	assert.Zero(t, falhas, "%d de %d repetições falharam; primeira: %s", falhas, repsConformeEViolacao, primeira)
}

func TestConcorrenciaReviewsSemHeadNaoPerdemViolacao(t *testing.T) {
	isolar(t)
	ids := []string{"90-01", "90-02", "90-03", "90-04"}
	for _, fila := range []string{baseTeste + "/queue.json", "sdd/.queue/queue.json"} {
		dir := t.TempDir()
		if fila != "sdd/.queue/queue.json" {
			testutil.InitRepo(t, dir, "feat/"+iniTeste)
		}
		falhas, primeira := 0, ""
		for r := 0; r < repsSemHead; r++ {
			itens := []string{}
			for _, id := range ids {
				itens = append(itens, itemJSON(id, StatusReviewPending, ""))
			}
			testutil.WriteFile(t, dir, fila, filaJSON(itens...))
			pedidos := []pedido{}
			for _, id := range ids {
				pedidos = append(pedidos, pedido{Op: "revisar", Dir: dir, Alvo: id, Parecer: parecer("violacao", "v-"+id)})
			}
			erros := emParalelo(t, pedidos...)
			perdidas := []string{}
			for _, id := range ids {
				it := itemDaFila(t, dir, id)
				if it.GovernanceVerdict == nil || it.GovernanceVerdict.Veredito != VerdictViolacao {
					perdidas = append(perdidas, id)
				}
			}
			if len(perdidas) > 0 || strings.Join(erros, "") != "" {
				falhas++
				if primeira == "" {
					primeira = fmt.Sprintf("violações perdidas %v; erros %q", perdidas, erros)
				}
			}
		}
		assert.Zero(t, falhas, "%s: %d de %d repetições falharam; primeira: %s", fila, falhas, repsSemHead, primeira)
	}
}

func TestConcorrenciaNegativosSimultaneosNaoFalham(t *testing.T) {
	dir, _ := repoRegistro(t)
	falhas, primeira := 0, ""
	for r := 0; r < repsNegativos; r++ {
		head := novoCommit(t, dir)
		for _, n := range []string{"a", "b", "c"} {
			testutil.WriteFile(t, dir, fmt.Sprintf("sdd/discovery/91-outra/verdicts/%s-%d.json", n, r), registroGravado("conforme", head))
		}
		erros := emParalelo(t,
			pedido{Op: "fora", Dir: dir, Alvo: "alvo-v", Head: head, Parecer: parecer("violacao", "v")},
			pedido{Op: "fora", Dir: dir, Alvo: "alvo-d", Head: head, Parecer: parecer("duvida", "d")})
		aberto := conformesDoHEAD(t, dir, head)
		if len(aberto) > 0 || strings.Join(erros, "") != "" {
			falhas++
			if primeira == "" {
				primeira = fmt.Sprintf("guard aceitaria %v; erros %q", aberto, erros)
			}
		}
	}
	assert.Zero(t, falhas, "%d de %d repetições falharam; primeira: %s", falhas, repsNegativos, primeira)
}

func TestConcorrenciaOutrosEscritoresNaoApagamViolacao(t *testing.T) {
	dir, _ := repoRegistro(t)
	testutil.WriteFile(t, dir, "spec.md", validSpecContent)
	falhas, primeira := 0, ""
	for r := 0; r < repsOutrosEscritores; r++ {
		testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(
			itemJSON("90-01", StatusReviewPending, ""), itemJSON("90-02", StatusQueued, ""),
			itemJSON("90-03", StatusBuilding, ""), itemJSON("90-04", StatusBuilding, ""), itemJSON("90-05", StatusQueued, "")))
		erros := emParalelo(t,
			pedido{Op: "revisar", Dir: dir, Alvo: "90-01", Parecer: parecer("violacao", "v")},
			pedido{Op: "complete", Dir: dir, Alvo: "90-03"},
			pedido{Op: "enqueue", Dir: dir, Alvo: "90-06"},
			pedido{Op: "status", Dir: dir, Alvo: "90-04"},
			pedido{Op: "bloquear", Dir: dir, Alvo: "90-05"},
			pedido{Op: "base", Dir: dir},
			pedido{Op: "origem", Dir: dir},
			pedido{Op: "item", Dir: dir, Alvo: "90-07"},
			pedido{Op: "next", Dir: dir})
		q, err := Load(dir)
		require.NoError(t, err)
		estado := map[string]string{}
		for _, it := range q.Items {
			estado[it.TaskID] = it.Status
		}
		v := itemDaFila(t, dir, "90-01").GovernanceVerdict
		problemas := []string{}
		if v == nil || v.Veredito != VerdictViolacao {
			problemas = append(problemas, "violação apagada")
		}
		if estado["90-03"] != StatusReviewPending || estado["90-04"] != StatusReviewPending || estado["90-05"] == StatusQueued ||
			estado["90-06"] == "" || estado["90-07"] == "" || q.BaseBranch != "main" || q.Origem != OrigemTocaAi {
			problemas = append(problemas, fmt.Sprintf("escrita perdida: %v base=%q origem=%q", estado, q.BaseBranch, q.Origem))
		}
		// O next pode não achar task (se o bloqueio levou a única na fila); os demais não falham.
		if strings.Join(erros[:len(erros)-1], "") != "" {
			problemas = append(problemas, fmt.Sprintf("erros %q", erros))
		}
		if len(problemas) > 0 {
			falhas++
			if primeira == "" {
				primeira = strings.Join(problemas, "; ")
			}
		}
	}
	assert.Zero(t, falhas, "%d de %d repetições falharam; primeira: %s", falhas, repsOutrosEscritores, primeira)
}
