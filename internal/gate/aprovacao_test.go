package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMarcadorAceitaPeloEPela(t *testing.T) {
	for _, rotulo := range []string{"Gate 1:", "**Gate 1:**", "Aprovação da spec:", "**Aprovação da spec:**"} {
		for _, valor := range []string{
			"aprovado pelo dono em 2026-11-23",
			"aprovada pela dona em 29/11/2026",
			"aprovada pelo dono",
			"Aprovado PELA equipe",
		} {
			for _, fim := range []string{"\n", "\r\n", ""} {
				status := "# Status\n\n" + rotulo + " " + valor + fim
				assert.True(t, LeGate1DoStatus(status).Aprovado(), "%q", status)
			}
		}
		for _, lixo := range []string{
			"aprovado-sim-por-favor",
			"aprovada-sim-por-favor",
			"aprovada-sim",
			"aprovadopelo dono",
			"aprovado pelo-menos-nao",
			"aprovado pelos fundos",
			"aprovado-pelo dono",
		} {
			status := rotulo + " " + lixo + "\n"
			assert.False(t, LeGate1DoStatus(status).Encontrado, "%q", status)
		}
	}
}

// Cópias das linhas dos status.md reais deste repositório. Ficam copiadas aqui porque o
// archive move as iniciativas e o teste não pode depender do caminho delas.
func TestMarcadorLeAsLinhasReaisDosStatus(t *testing.T) {
	for iniciativa, linha := range map[string]string{
		"89":  `**Gate 1:** aprovado`,
		"106": `**Gate 1:** aprovado (fix-106-38 e 106-39, 29/11/2026)`,
		"112": "**Gate 1:** aprovado (D-1 a D-5) e `feat-112-03` aprovada em 21/11/2026 — JSON no deploy + fallback em runtime, seção antes do rodapé, abas com as duas versões do topo, uma branch por iniciativa.",
		"118": "**Gate 1:** aprovado (22/11/2026, `[Seguir]` do dono, também do split)",
		"119": `**Gate 1:** aprovado pelo dono em 2026-11-23 (decisões na spec, seção "Decisões do gate")`,
		"120": "**Gate 1:** aprovado pelo dono em 2026-11-23 (DA-1..DA-4 em `discovery.md`, \"Decisões do Gate 1\")",
		"124": "**Gate 1:** aprovado (29/11/2026, G4 a G7 e plano; histórico em `discovery.md`)",
		"125": `Aprovação da spec: aprovada em 29/11/2026`,
	} {
		dir := t.TempDir()
		base := filepath.Join(dir, "sdd", "discovery", "106-x")
		require.NoError(t, os.MkdirAll(base, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(base, "status.md"),
			[]byte("# Status\n\n"+linha+"\n"), 0o644))
		assert.True(t, AprovacaoMarcada(dir, "106-x"), iniciativa)
	}
}

// Projetos no Windows gravam o status.md com CRLF; espaço no fim da linha é comum em markdown.
func TestMarcadorAceitaCRLFEEspacosNoFim(t *testing.T) {
	for _, rotulo := range []string{"Gate 1:", "**Gate 1:**", "Aprovação da spec:", "**Aprovação da spec:**"} {
		for _, fim := range []string{"\r\n", "  \n", "\t\n", "  \r\n"} {
			for _, depois := range []string{"", "**Branch:** x\r\n"} {
				status := "# Status\r\n\r\n" + rotulo + " aprovado" + fim + depois
				assert.True(t, LeGate1DoStatus(status).Aprovado(), "%q", status)
				assert.Equal(t, "pendente", LeGate1DoStatus(rotulo+" pendente"+fim+depois).Marcador, "%q%q", fim, depois)
			}
			for _, lixo := range []string{"aprovado-sim-por-favor", "aprovada-sim", "aprovado sim"} {
				status := rotulo + " " + lixo + fim
				assert.False(t, LeGate1DoStatus(status).Encontrado, "%q", status)
			}
		}
		for _, fim := range []string{"  ", "\r"} { // última linha, sem quebra
			assert.True(t, LeGate1DoStatus(rotulo+" aprovado"+fim).Aprovado(), "%q%q", rotulo, fim)
		}
	}
}

// Escritas comuns aceitas por decisão do dono (29/11/2026), cada uma com o lixo vizinho que
// continua recusado. `%s` é o valor: aprovada, aprovado, ajustar ou pendente.
func TestMarcadorAceitaEscritasComuns(t *testing.T) {
	rotulos := []string{"Gate 1:", "Aprovação da spec:"}
	formas := []struct {
		nome      string
		aceitas   []string // o que vem depois do rótulo
		recusadas []string
	}{
		{
			nome:      "por",
			aceitas:   []string{"%s por Fulano", "%s por Fulano em 29/11/2026"},
			recusadas: []string{"%spor Fulano", "%s por", "%s por-favor", "%s porque sim", "%s-por-favor"},
		},
		{
			nome: "data direta",
			aceitas: []string{"%s 29/11/2026", "%s 2026-11-29", "%s 29/11/2026 (nota)",
				"%s 2026-11-29, nota", "%s 2026-11-29."},
			recusadas: []string{"%s29/11/2026", "%s2026-11-29", "%s 29/11", "%s 29-11-2026", "%s 20261129",
				"%s 29/11/2026-sim", "%s 2026-11-29x", "%s 29/11/20261", "%s sim 29/11/2026"},
		},
		{
			nome: "hífen ou meia-risca",
			aceitas: []string{"%s - 29/11/2026", "%s - 2026-11-29", "%s – 29/11/2026",
				"%s – 2026-11-29 (nota)"},
			recusadas: []string{"%s-29/11/2026", "%s -29/11/2026", "%s- 29/11/2026", "%s–29/11/2026",
				"%s -- 29/11/2026", "%s -", "%s - sim", "%s – sim", "%s - 29/11/2026-sim"},
		},
	}
	for _, rotulo := range rotulos {
		for _, valor := range []string{"aprovada", "aprovado", "ajustar", "pendente"} {
			esperado := strings.Replace(valor, "aprovada", "aprovado", 1)
			for _, f := range formas {
				for _, prefixo := range []string{rotulo, "**" + rotulo + "**"} {
					for _, v := range f.aceitas {
						for _, fim := range []string{"\n", "  \r\n", ""} {
							status := "# Status\n\n" + prefixo + " " + fmt.Sprintf(v, valor) + fim
							assert.Equal(t, esperado, LeGate1DoStatus(status).Marcador, "%s: %q", f.nome, status)
						}
					}
					for _, v := range f.recusadas {
						status := prefixo + " " + fmt.Sprintf(v, valor) + "\n"
						assert.False(t, LeGate1DoStatus(status).Encontrado, "%s: %q", f.nome, status)
					}
				}
				// A mesma escrita dentro do negrito da linha inteira.
				for _, v := range f.aceitas {
					status := "**" + rotulo + " " + fmt.Sprintf(v, valor) + "**\r\n"
					assert.Equal(t, esperado, LeGate1DoStatus(status).Marcador, "%s: %q", f.nome, status)
				}
			}

			// Negrito em volta da linha inteira, com ou sem texto depois.
			base := "**" + rotulo + " " + valor + "**"
			for _, depois := range []string{"", "  ", "\r", " (29/11/2026)", " em 29/11/2026", " pelo dono",
				" texto livre", ".", ": nota", ", nota", " — nota", "(nota)"} {
				status := "# Status\n\n" + base + depois + "\n"
				assert.Equal(t, esperado, LeGate1DoStatus(status).Marcador, "%q", status)
			}
			for _, lixo := range []string{
				base + "-sim-por-favor",
				base + "sim",
				base + "-sim",
				"**" + rotulo + " " + valor + "-sim**",
				"**" + rotulo + " " + valor + "-sim-por-favor**",
				"**" + rotulo + " " + valor + "pelo**",
				"**" + rotulo + " " + valor + " pelo-menos**",
				rotulo + " " + valor + "**",
				"**" + rotulo + "** " + valor + "**",
				"texto " + base,
			} {
				assert.False(t, LeGate1DoStatus(lixo+"\n").Encontrado, "%q", lixo)
			}
		}
	}
}

// AprovacaoMarcada só lê status.md regular de iniciativa com id válido, e o marcador vale só como
// linha própria.
func TestLeituraDaAprovacaoDaSpecRecusa(t *testing.T) {
	const iniciativa = "106-x"
	com := func(status string) string {
		dir := t.TempDir()
		testutil.WriteFile(t, dir, "sdd/discovery/"+iniciativa+"/status.md", status)
		return dir
	}

	assert.True(t, AprovacaoMarcada(com("# Status\n\nAprovação da spec: aprovada\n"), iniciativa), "controle")

	ausente := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(ausente, "sdd", "discovery", iniciativa), 0o755))
	assert.False(t, AprovacaoMarcada(ausente, iniciativa), "status.md ausente")

	alvo := filepath.Join(t.TempDir(), "x.md")
	require.NoError(t, os.WriteFile(alvo, []byte("Aprovação da spec: aprovada\n"), 0o644))
	require.NoError(t, os.Symlink(alvo, filepath.Join(ausente, "sdd", "discovery", iniciativa, "status.md")))
	assert.False(t, AprovacaoMarcada(ausente, iniciativa), "status.md por link simbólico")

	// O arquivo existe no caminho pedido: só o id inválido explica a recusa.
	dir := com("Gate 1: aprovado\n")
	testutil.WriteFile(t, dir, "sdd/discovery/Iniciativa/status.md", "Gate 1: aprovado\n")
	testutil.WriteFile(t, dir, "sdd/status.md", "Gate 1: aprovado\n")
	for _, id := range []string{"Iniciativa", "..", "", "106-x/../106-x"} {
		assert.False(t, AprovacaoMarcada(dir, id), "id inválido %q", id)
	}

	for _, prosa := range []string{
		"ainda falta o Gate 1: aprovado pelo dono\n",
		"- Aprovação da spec: aprovada\n",
		"> Gate 1: aprovado\n",
		"A linha `Aprovação da spec: aprovada` libera o Builder.\n",
	} {
		assert.False(t, AprovacaoMarcada(com(prosa), iniciativa), "%q", prosa)
		assert.False(t, EhLinhaDaAprovacao(strings.TrimSuffix(prosa, "\n")), "%q", prosa)
	}
	assert.True(t, EhLinhaDaAprovacao("**Gate 1:** pendente"))

	// A leitura tem teto: marcador além de 64 KiB não é lido (SEG-02).
	longe := strings.Repeat("x\n", maxStatusBytes) + "Gate 1: aprovado\n"
	assert.False(t, AprovacaoMarcada(com(longe), iniciativa))
}
