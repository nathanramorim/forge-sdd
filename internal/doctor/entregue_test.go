package doctor

import (
	"strings"
	"testing"
)

func TestDoctorIniciativaEntregueNaoArquivada(t *testing.T) {
	dir := projeto(t, "5.0.0")
	d := deps("5.0.0")
	if c := achar(t, Diagnose(dir, d), "iniciativa-entregue-nao-arquivada"); c.Status != StatusOK {
		t.Fatalf("sem iniciativa entregue deve ser ok: %+v", c)
	}
	escreve(t, dir, "sdd/discovery/80-pronta/queue.json", `{"items":[{"task_id":"80-01","status":"completed"}]}`)
	escreve(t, dir, "sdd/discovery/81-aberta/queue.json", `{"items":[{"task_id":"81-01","status":"queued"}]}`)
	escreve(t, dir, "sdd/discovery/82-backlog/status.md", "# Status\n")
	r := Diagnose(dir, d)
	c := achar(t, r, "iniciativa-entregue-nao-arquivada")
	if c.Status != StatusAviso || !strings.Contains(c.Detalhe, "80-pronta") || r.Falhas != 0 {
		t.Fatalf("iniciativa entregue deve avisar sem falhar: %+v", c)
	}
	if strings.Contains(c.Detalhe, "81-aberta") || strings.Contains(c.Detalhe, "82-backlog") {
		t.Fatalf("aberta e backlog não são entregues: %+v", c)
	}
	if !strings.Contains(c.Sugestao, "/archive") {
		t.Fatalf("a sugestão deve citar /archive: %q", c.Sugestao)
	}
	if err := ValidateRelatorio(r); err != nil {
		t.Fatal(err)
	}
}

func TestDoctorFixRascunhoEmIniciativaEntregue(t *testing.T) {
	dir := projeto(t, "5.0.0")
	d := deps("5.0.0")
	escreve(t, dir, "sdd/discovery/80-pronta/queue.json", `{"items":[{"task_id":"80-01","status":"merged"}]}`)
	escreve(t, dir, "sdd/discovery/80-pronta/fixes/fix-80-01-renomear.md", "# fix\n\n**Status:** `spec` (aguarda Gate 1)\n")
	escreve(t, dir, "sdd/discovery/81-aberta/queue.json", `{"items":[{"task_id":"81-01","status":"queued"}]}`)
	escreve(t, dir, "sdd/discovery/81-aberta/fixes/fix-81-01-x.md", "# fix\n\n**Status:** `spec`\n")
	r := Diagnose(dir, d)
	c := achar(t, r, "fix-rascunho-em-iniciativa-entregue")
	if c.Status != StatusAviso || !strings.Contains(c.Detalhe, "fix-80-01") || r.Falhas != 0 {
		t.Fatalf("rascunho em iniciativa entregue deve avisar: %+v", c)
	}
	if strings.Contains(c.Detalhe, "fix-81-01") {
		t.Fatalf("rascunho em iniciativa aberta não entra no aviso: %+v", c)
	}
	if err := ValidateRelatorio(r); err != nil {
		t.Fatal(err)
	}
}
