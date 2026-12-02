package queue

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func specDeFix(statusLinha string, extra ...string) string {
	s := "# fix\n\n**Origem:** conferência\n"
	if statusLinha != "" {
		s += "**Status:** " + statusLinha + "\n"
	}
	return s + strings.Join(extra, "\n") + "\n\n## Sintoma\n\ntexto\n"
}

func mescladas(ids ...string) []QueueItem {
	out := make([]QueueItem, 0, len(ids))
	for _, id := range ids {
		out = append(out, QueueItem{TaskID: id, Status: StatusMerged})
	}
	return out
}

type fixReal struct {
	id, conteudo string
	esperado     EstadoFix
}

// Tabela da conferência de 01/12/2026 (origin/main em 32e1ee9): linhas `**Status:**` reais das
// nove iniciativas com a fila toda merged.
var conferencia = []struct {
	ini    string
	fila   []QueueItem
	fixes  []fixReal
	libera bool
	motivo string
}{
	{ini: "80", fila: mescladas("feat-80-01-x"), libera: true, fixes: []fixReal{
		{"fix-80-01", specDeFix("`spec` (aguarda Gate 1)"), FixRascunho},
	}},
	{ini: "88", fila: mescladas("feat-88-01-x"), motivo: "fix fix-88-01 aprovado e não enfileirado; rode /split-features ou marque done", fixes: []fixReal{
		{"fix-88-01", specDeFix("`ready`"), FixAprovadoSemFila},
		{"fix-88-02", specDeFix("`ready`"), FixAprovadoSemFila},
		{"fix-88-03", specDeFix("`ready`"), FixAprovadoSemFila},
		{"fix-88-05", specDeFix("`done`"), FixEntregue},
	}},
	{ini: "97", fila: mescladas("feat-97-01-x"), libera: true, fixes: []fixReal{
		{"fix-97-01", specDeFix("`spec`"), FixRascunho},
		{"fix-97-02", specDeFix("`spec`"), FixRascunho},
	}},
	{ini: "101", fila: mescladas("feat-101-01-x", "fix-101-01-alinhar-readme-e-design-system"), libera: true, fixes: []fixReal{
		{"fix-101-01", specDeFix("ready"), FixEntregue},
	}},
	{ini: "104", motivo: "fix fix-104-13 em andamento (status: review)",
		fila: mescladas("feat-104-18a-x", "feat-104-19a-x", "feat-104-19b-x", "feat-104-19c-x", "feat-104-19d-x",
			"feat-104-20a-x", "feat-104-20b-x", "feat-104-20c-x", "feat-104-21a-x", "feat-104-21b-x", "feat-104-21c-x", "feat-104-21d-x"),
		fixes: []fixReal{
			{"fix-104-13", specDeFix("`review`"), FixEmAndamento},
			{"fix-104-14", specDeFix("`spec`"), FixRascunho},
			{"fix-104-16", specDeFix("ready (Gate 1 aprovado em 2026-11-21, escopo mínimo: instruções agora, código com a 106)"), FixAprovadoSemFila},
			{"fix-104-17", specDeFix("`spec` (Gate 1 aprovado em 2026-11-21)"), FixAprovadoSemFila},
			{"fix-104-18", specDeFix("`split-feito` (feature `feat-104-18a`)"), FixEntregue},
			{"fix-104-19", specDeFix("`aprovada` ([Seguir] do dono em 2026-12-01); split em feat-104-19a a 19d"), FixEntregue},
			{"fix-104-20", specDeFix("`aprovada` (split feito: feat-104-20a, 20b, 20c enfileiradas)"), FixEntregue},
			{"fix-104-21", specDeFix("`aprovada` (split feito: feat-104-21a, 21b, 21c, 21d enfileiradas)"), FixEntregue},
		}},
	{ini: "106", motivo: "fix fix-106-01 aprovado e não enfileirado", fila: mescladas("feat-106-41a-x", "feat-106-41b-x", "feat-106-41c-x", "feat-106-41d-x"), fixes: []fixReal{
		{"fix-106-01", specDeFix("`spec` (Gate 1 aprovado em 2026-11-21)"), FixAprovadoSemFila},
		{"fix-106-02", specDeFix("`spec` (Conferência 1 em 22/11/2026 devolveu ajustes; Gate 1 depende do `[Seguir]` do dono e da confirmação manual no Codex)"), FixRascunho},
		{"fix-106-03", specDeFix("`spec` (aguarda Gate 1)"), FixRascunho},
		{"fix-106-10", specDeFix("`spec` (decisão do dono: política \"local primeiro\")"), FixRascunho},
		{"fix-106-24d", specDeFix("`done`"), FixEntregue},
		{"fix-106-38", specDeFix("`spec` **aprovada em 29/11/2026** (aprovação delegada pelo dono, com G1 a G4).",
			"Aprovada é o que a leitura única disser: `Aprovação da spec: aprovada` (ou `aprovado`) e o legado `Gate 1: aprovado`."), FixAprovadoSemFila},
		{"fix-106-39", specDeFix("implementado, aguardando revisão (Gate 1 em 29/11/2026)"), FixEmAndamento},
		{"fix-106-40", specDeFix("", "**Aprovação da spec:** aprovada pelo dono em 30/11/2026, com G6, G7 e G8 como propostas"), FixAprovadoSemFila},
		{"fix-106-41", specDeFix("`split-feito` (features `feat-106-41a` a `feat-106-41d`)"), FixEntregue},
	}},
	{ini: "115", fila: mescladas("feat-115-05-terminal-no-menu"), libera: true, fixes: []fixReal{
		{"fix-115-01", specDeFix(""), FixRascunho},
		{"fix-115-02", specDeFix("aprovada (split em feat-115-05)"), FixEntregue},
	}},
	{ini: "118", motivo: "fix fix-118-04 em andamento (status: implementado)", fila: mescladas("feat-118-06d-x", "feat-118-06e-x", "feat-118-06f-x"), fixes: []fixReal{
		{"fix-118-01", specDeFix("`spec`"), FixRascunho},
		{"fix-118-04", specDeFix("`implementado`"), FixEmAndamento},
		{"fix-118-05", specDeFix("`spec` aprovada pelo dono em 30/11/2026"), FixAprovadoSemFila},
		{"fix-118-06", specDeFix("spec aprovada; split em feat-118-06d, 06e e 06f"), FixEntregue},
	}},
	{ini: "124", motivo: "fix fix-124-01 aprovado e não enfileirado", fila: mescladas("feat-124-01-x"), fixes: []fixReal{
		{"fix-124-01", specDeFix("`spec` aprovada pelo dono em 30/11/2026 (D1 a D3 = sim; D4 não se aplica); entra na 5.3.1-beta."), FixAprovadoSemFila},
	}},
}

func TestEstadoDoFix(t *testing.T) {
	for _, c := range conferencia {
		t.Run(c.ini, func(t *testing.T) {
			primeiro := ""
			for _, f := range c.fixes {
				estado, motivo := EstadoDoFix(f.id, f.conteudo, c.fila)
				assert.Equal(t, f.esperado, estado, "%s: %s", f.id, motivo)
				if estado.Segura() && primeiro == "" {
					primeiro = motivo
				}
			}
			if c.libera {
				assert.Empty(t, primeiro, "iniciativa %s deveria liberar", c.ini)
				return
			}
			assert.Contains(t, primeiro, c.motivo, "iniciativa %s segue presa com o motivo esperado", c.ini)
		})
	}
}

func TestEstadoDoFix_FilaDecide(t *testing.T) {
	aberta := []QueueItem{{TaskID: "fix-101-01-alinhar", Status: StatusQueued}}
	estado, motivo := EstadoDoFix("fix-101-01", specDeFix("`done`"), aberta)
	assert.Equal(t, FixPendenteNaFila, estado, "a fila decide mesmo com `done` na spec")
	assert.Contains(t, motivo, "fix-101-01-alinhar")
}

func TestEstadoDoFix_SplitComFeatureAusenteOuAberta(t *testing.T) {
	spec := specDeFix("`split-feito` (features `feat-106-41a` a `feat-106-41d`)")
	estado, motivo := EstadoDoFix("fix-106-41", spec, mescladas("feat-106-41a-x", "feat-106-41b-x", "feat-106-41d-x"))
	assert.Equal(t, FixPendenteNaFila, estado, "a faixa cita 41c, que está ausente")
	assert.Contains(t, motivo, "feat-106-41c ausente da fila")

	fila := append(mescladas("feat-106-41a-x", "feat-106-41b-x", "feat-106-41d-x"), QueueItem{TaskID: "feat-106-41c-x", Status: StatusBuilding})
	estado, motivo = EstadoDoFix("fix-106-41", spec, fila)
	assert.Equal(t, FixPendenteNaFila, estado)
	assert.Contains(t, motivo, "feat-106-41c ainda pendente (status: building)")

	estado, _ = EstadoDoFix("fix-1-01", specDeFix("`split-feito`"), nil)
	assert.Equal(t, FixPendenteNaFila, estado, "split sem feature citada não libera")
}

func TestEstadoDoFix_FaixaNumerica(t *testing.T) {
	assert.Equal(t, []string{"feat-7-01", "feat-7-02", "feat-7-03"}, featuresDoSplit("split em feat-7-01 a feat-7-03"))
}

func TestEstadoDoFix_IDVizinhoNaoCasa(t *testing.T) {
	fila := mescladas("fix-101-01-alinhar-readme-e-design-system")
	estado, _ := EstadoDoFix("fix-10-01", specDeFix("`ready`"), fila)
	assert.Equal(t, FixAprovadoSemFila, estado, "fix-10-01 não pode casar com fix-101-01-*")

	estado, _ = EstadoDoFix("fix-101-01", specDeFix("`ready`"), mescladas("feat-101-01-alinhar"))
	assert.Equal(t, FixAprovadoSemFila, estado, "o tipo também conta: feat-101-01 não é fix-101-01")

	estado, _ = EstadoDoFix("fix-104-21", specDeFix("`ready`"), mescladas("fix-104-21b-x"))
	assert.Equal(t, FixAprovadoSemFila, estado, "fix-104-21 não casa fix-104-21b")

	estado, _ = EstadoDoFix("fix-101-01", specDeFix("`ready`"), fila)
	assert.Equal(t, FixEntregue, estado, "o ID curto casa o ID longo da fila")
}

func TestEstadoDoFix_AprovacaoPendenteNaoAprova(t *testing.T) {
	estado, _ := EstadoDoFix("fix-1-01", specDeFix("`spec`", "Aprovação da spec: pendente"), nil)
	assert.Equal(t, FixRascunho, estado)
	estado, _ = EstadoDoFix("fix-1-01", specDeFix("`spec`", "Aprovação da spec: aprovada em 01/12/2026"), nil)
	assert.Equal(t, FixAprovadoSemFila, estado)
}
