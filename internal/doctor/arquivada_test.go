package doctor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDoctorArquivadaSemMover(t *testing.T) {
	dir := projeto(t, "5.0.0")
	d := deps("5.0.0")
	if c := achar(t, Diagnose(dir, d), "arquivada-sem-mover"); c.Status != StatusOK {
		t.Fatalf("sem progress-log deve ser ok: %+v", c)
	}
	escreve(t, dir, "sdd/memory/progress-log.md",
		"- 2026-11-23: Iniciativa 118-upgrade-completo-da-beta concluída e arquivada: 7 features.\n"+
			"- 2026-11-18: Iniciativa 88-modo-pipeline-avancado concluída e arquivada com sucesso.\n"+
			"- 2026-12-01: Iniciativa 99-wiki concluída e arquivada com sucesso.\n")
	escreve(t, dir, "sdd/discovery/118-upgrade-completo-da-beta/status.md", "# s\n")
	escreve(t, dir, "sdd/discovery/18-upgrade-completo-da-beta/status.md", "# s\n")
	escreve(t, dir, "sdd/archive/discovery/88-modo-pipeline-avancado/status.md", "# s\n")

	r := Diagnose(dir, d)
	c := achar(t, r, "arquivada-sem-mover")
	if c.Status != StatusAviso || r.Falhas != 0 {
		t.Fatalf("linha arquivada com a pasta em sdd/discovery deve avisar sem falhar: %+v", c)
	}
	if !strings.Contains(c.Detalhe, "118-upgrade-completo-da-beta") {
		t.Fatalf("o aviso deve citar a 118: %q", c.Detalhe)
	}
	for _, fora := range []string{"88-modo", "99-wiki", " 18-upgrade"} {
		if strings.Contains(c.Detalhe, fora) {
			t.Fatalf("o aviso não pode citar %q (movida, sem pasta ou outro ID): %q", fora, c.Detalhe)
		}
	}
	if !strings.Contains(c.Sugestao, "forge archive") {
		t.Fatalf("a sugestão deve orientar o forge archive: %q", c.Sugestao)
	}
	if err := ValidateRelatorio(r); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sdd/discovery/118-upgrade-completo-da-beta")); err != nil {
		t.Fatalf("o doctor não move nada: %v", err)
	}
}

func TestDoctorArquivadaSemMover_IgnoraIDForaDoFormato(t *testing.T) {
	dir := projeto(t, "5.0.0")
	escreve(t, dir, "sdd/memory/progress-log.md", "- 2026-11-23: Iniciativa ../memory concluída e arquivada.\n")
	if c := achar(t, Diagnose(dir, deps("5.0.0")), "arquivada-sem-mover"); c.Status != StatusOK {
		t.Fatalf("ID fora do formato <id>-<nome> não vira caminho nem aviso: %+v", c)
	}
}

func TestDoctorArquivadaDuplicada(t *testing.T) {
	dir := projeto(t, "5.0.0")
	d := deps("5.0.0")
	linha := "- 2026-11-19: Iniciativa 94-finalizar-fixes-pendentes concluída e arquivada com sucesso.\n"
	escreve(t, dir, "sdd/memory/progress-log.md", linha+"- 2026-11-23: Iniciativa 194-outra concluída e arquivada.\n")
	if c := achar(t, Diagnose(dir, d), "arquivada-duplicada"); c.Status != StatusOK {
		t.Fatalf("uma linha por ID deve ser ok (194 não é 94): %+v", c)
	}
	conteudo := linha + "- 2026-11-20: Iniciativa 94-finalizar-fixes-pendentes concluída e arquivada: 3 fixes.\n"
	escreve(t, dir, "sdd/memory/progress-log.md", conteudo)

	r := Diagnose(dir, d)
	c := achar(t, r, "arquivada-duplicada")
	if c.Status != StatusAviso || r.Falhas != 0 || !strings.Contains(c.Detalhe, "94-finalizar-fixes-pendentes (2)") {
		t.Fatalf("linha repetida deve avisar com o ID e a contagem: %+v", c)
	}
	data, err := os.ReadFile(filepath.Join(dir, "sdd/memory/progress-log.md"))
	if err != nil || string(data) != conteudo {
		t.Fatalf("o doctor não corrige o progress-log: %v %q", err, data)
	}
}
