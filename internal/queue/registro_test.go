package queue

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/forge-sdd/cli/internal/layout"
	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	iniTeste    = "90-registro"
	baseTeste   = "sdd/discovery/" + iniTeste
	outroSHA    = "1111111111111111111111111111111111111111"
	achadoTeste = `{"verificacao":"S-01","regra":"ARQ-01","classificacao":"violacao","severidade":"alta","arquivo":"a.go","linha":3,"evidencia":"x","explicacao":"e","correcao":"c"}`
)

// parecer monta um parecer válido pelo contrato estrito; extra é anexado ao objeto (ex.: `"ponto":"x"`).
func parecer(veredito, resumo string, extra ...string) []byte {
	achados := ""
	switch veredito {
	case VerdictViolacao:
		achados = achadoTeste
	case VerdictDuvida:
		achados = `{"classificacao":"duvida"}`
	}
	campos := append([]string{`"veredito":"` + veredito + `"`, `"resumo":"` + resumo + `"`, `"achados":[` + achados + `]`}, extra...)
	return []byte("{" + strings.Join(campos, ",") + "}")
}

// registroGravado é um registro como o guard lê: só veredito e head_sha importam.
func registroGravado(veredito, sha string) string {
	if sha == "" {
		return `{"veredito":"` + veredito + `","resumo":"r","achados":[]}`
	}
	return `{"veredito":"` + veredito + `","resumo":"r","achados":[],"head_sha":"` + sha + `"}`
}

func filaJSON(itens ...string) string {
	return `{"spec_status":"reviewed","items":[` + strings.Join(itens, ",") + `]}`
}

func itemJSON(id, status, parecerGravado string) string {
	v := ""
	if parecerGravado != "" {
		v = `,"governance_verdict":` + parecerGravado
	}
	return `{"task_id":"` + id + `","title":"t","spec_path":"x.md","status":"` + status + `","rules":[],"skills_used":[],"attempts":1` + v + `}`
}

func isolar(t *testing.T) {
	t.Helper()
	t.Setenv(layout.EnvInitiative, "")
	layout.SetOverride("")
	t.Cleanup(func() { layout.SetOverride("") })
}

// repoRegistro cria um repositório na branch da iniciativa, com um arquivo rastreado.
func repoRegistro(t *testing.T) (dir, head string) {
	t.Helper()
	isolar(t)
	dir = t.TempDir()
	testutil.InitRepo(t, dir, "feat/"+iniTeste)
	testutil.WriteFile(t, dir, "codigo.txt", "v1\n")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste), 0o755))
	testutil.Git(t, dir, "add", "codigo.txt")
	testutil.Git(t, dir, "commit", "-q", "-m", "base")
	return dir, headDe(t, dir)
}

func headDe(t *testing.T, dir string) string {
	t.Helper()
	return strings.TrimSpace(testutil.Git(t, dir, "rev-parse", "HEAD"))
}

func novoCommit(t *testing.T, dir string) string {
	t.Helper()
	testutil.Git(t, dir, "commit", "-q", "--allow-empty", "-m", "outro")
	return headDe(t, dir)
}

func opcoes(head, ponto string) OpcoesRevisao {
	return OpcoesRevisao{Head: &head, Ponto: ponto, Modo: "normal"}
}

// jsons lista os .json diretos de uma pasta relativa a dir (nomes).
func jsons(t *testing.T, dir, rel string) []string {
	t.Helper()
	achados, err := filepath.Glob(filepath.Join(dir, rel, "*.json"))
	require.NoError(t, err)
	out := []string{}
	for _, a := range achados {
		out = append(out, filepath.Base(a))
	}
	return out
}

func lerVeredito(t *testing.T, path string) Verdict {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	var v Verdict
	require.NoError(t, json.Unmarshal(b, &v))
	return v
}

// fotografia devolve o sha de cada arquivo de sdd/, para provar que nada mudou.
func fotografia(t *testing.T, dir string) map[string]string {
	t.Helper()
	return testutil.SnapshotSHA(t, filepath.Join(dir, "sdd"))
}

func itemDaFila(t *testing.T, dir, id string) QueueItem {
	t.Helper()
	q, err := Load(dir)
	require.NoError(t, err)
	for _, it := range q.Items {
		if it.TaskID == id {
			return it
		}
	}
	t.Fatalf("task %s ausente", id)
	return QueueItem{}
}

func TestRegistroForaDaFilaGravaParecerDoHEAD(t *testing.T) {
	dir, head := repoRegistro(t)

	res, err := RegistrarForaDaFila(dir, "fix-90-01", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.NoError(t, err)

	nome := "fora-da-fila-spec-fix-90-01-" + head[:12] + ".json"
	assert.Equal(t, []string{nome}, jsons(t, dir, baseTeste+"/verdicts"))
	assert.Equal(t, filepath.Join(dir, baseTeste, "verdicts", nome), res.Arquivo)
	v := lerVeredito(t, res.Arquivo)
	assert.Equal(t, head, v.HeadSHA)
	assert.Equal(t, "spec", v.Ponto)
	assert.Equal(t, "normal", v.Modo)
	assert.Equal(t, "fix-90-01", v.Feature)
	assert.Equal(t, "conforme", v.Veredito)

	// A iniciativa também pode vir por --iniciativa, fora da branch dela.
	testutil.Git(t, dir, "checkout", "-q", "-b", "chore/avulsa")
	layout.SetOverride(iniTeste)
	_, err = RegistrarForaDaFila(dir, "avulsa", parecer("conforme", "ok"), opcoes(head, "entrega"))
	require.NoError(t, err)
	assert.Len(t, jsons(t, dir, baseTeste+"/verdicts"), 2)
}

func TestReviewNaFilaComHeadGravaVerdicts(t *testing.T) {
	for _, modoEstado := range []bool{false, true} {
		dir, head := repoRegistro(t)
		testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("feat-90-01", StatusReviewPending, "")))
		if modoEstado {
			require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste, "state"), 0o755))
		}

		// --ponto é opcional (padrão entrega); ponto, modo e feature do JSON são descartados.
		res, err := Revisar(dir, "feat-90-01", parecer("conforme", "ok", `"ponto":"spec"`, `"modo":"x"`, `"feature":"y"`, `"head_sha":"`+head+`"`), opcoes(head, ""))
		require.NoError(t, err)

		it := itemDaFila(t, dir, "feat-90-01")
		assert.Equal(t, StatusApproved, it.Status)
		require.NotNil(t, it.GovernanceVerdict)
		assert.Equal(t, head, it.GovernanceVerdict.HeadSHA)
		assert.Equal(t, "entrega", it.GovernanceVerdict.Ponto)
		assert.Equal(t, "normal", it.GovernanceVerdict.Modo)
		assert.Equal(t, "feat-90-01", it.GovernanceVerdict.Feature)
		assert.Equal(t, []string{"fila-entrega-feat-90-01-" + head[:12] + ".json"}, jsons(t, dir, baseTeste+"/verdicts"))
		assert.Equal(t, *it.GovernanceVerdict, lerVeredito(t, res.Arquivo))
		if modoEstado {
			assert.Equal(t, []string{"90-01.json"}, jsons(t, dir, baseTeste+"/state"))
		}
		require.NotNil(t, res.Item)
		assert.Equal(t, StatusApproved, res.Item.Status)
	}
}

func TestReviewSemFlagsNovasMantemFluxo(t *testing.T) {
	dir, _ := repoRegistro(t)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("feat-90-01", StatusReviewPending, "")))
	testutil.WriteFile(t, dir, "codigo.txt", "mudança sem commit não impede o fluxo sem --head\n")

	// Sem achado e com árvore suja: o fluxo sem --head não ganha as recusas novas.
	for veredito, status := range map[string]string{VerdictViolacao: StatusChangesRequested, VerdictDuvida: StatusReviewPending, VerdictConforme: StatusApproved} {
		testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("feat-90-01", StatusReviewPending, "")))
		item, err := Review(dir, "feat-90-01", []byte(`{"veredito":"`+veredito+`","resumo":"r","achados":[]}`))
		require.NoError(t, err, veredito)
		assert.Equal(t, status, item.Status, veredito)
		assert.Empty(t, item.GovernanceVerdict.HeadSHA)
		assert.Empty(t, jsons(t, dir, baseTeste+"/verdicts"), "sem --head nada vai para verdicts/")
	}
}

func TestRegistroRecusaHeadDivergenteOuArvoreSuja(t *testing.T) {
	dir, antigo := repoRegistro(t)
	head := novoCommit(t, dir)
	antes := fotografia(t, dir)

	for nome, h := range map[string]string{"ausente": "", "abreviado": head[:12], "antigo": antigo, "outro": outroSHA, "revisao": "HEAD"} {
		_, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(h, "spec"))
		require.Error(t, err, nome)
		assert.Contains(t, err.Error(), "--head", nome)
	}
	_, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), OpcoesRevisao{Ponto: "spec"})
	require.ErrorContains(t, err, "--head")
	// head_sha do JSON diferente do HEAD: parecer reaproveitado.
	for _, h := range []string{antigo, head[:12]} {
		_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok", `"head_sha":"`+h+`"`), opcoes(head, "spec"))
		require.ErrorContains(t, err, "head_sha")
	}

	for nome, sujar := range map[string]func(){
		"modificado": func() { testutil.WriteFile(t, dir, "codigo.txt", "v2\n") },
		"no índice": func() {
			testutil.WriteFile(t, dir, "novo.txt", "n\n")
			testutil.Git(t, dir, "add", "novo.txt")
		},
		"apagado":                 func() { require.NoError(t, os.Remove(filepath.Join(dir, "codigo.txt"))) },
		"renomeado para o estado": func() { testutil.Git(t, dir, "mv", "codigo.txt", baseTeste+"/queue.json") },
	} {
		sujar()
		_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
		require.ErrorContains(t, err, "sem commit", nome)
		testutil.Git(t, dir, "reset", "-q", "--hard")
		require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste), 0o755))
	}
	assert.Equal(t, antes, fotografia(t, dir), "nenhuma recusa grava")

	// Estado do próprio Forge sem commit não suja a árvore.
	for _, rel := range []string{baseTeste + "/queue.json", baseTeste + "/state/90-09.json", "sdd/.queue/queue.json", "sdd/.metrics/s.json"} {
		conteudo := `{"items":[]}`
		if strings.Contains(rel, "/state/") {
			conteudo = `{}`
		}
		testutil.WriteFile(t, dir, rel, conteudo)
		testutil.Git(t, dir, "add", rel)
	}
	testutil.Git(t, dir, "commit", "-q", "-m", "estado")
	head = headDe(t, dir)
	for _, rel := range []string{baseTeste + "/queue.json", baseTeste + "/state/90-09.json", "sdd/.queue/queue.json", "sdd/.metrics/s.json"} {
		testutil.WriteFile(t, dir, rel, "{} \n")
	}
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.NoError(t, err)

	// Fora de um repositório git não há HEAD: recusa.
	solto := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(solto, baseTeste), 0o755))
	layout.SetOverride(iniTeste)
	_, err = RegistrarForaDaFila(solto, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.ErrorContains(t, err, "HEAD")
	assert.NoDirExists(t, filepath.Join(solto, baseTeste, "verdicts"))
}

func TestRegistroRecusaParecerForaDoContrato(t *testing.T) {
	dir, head := repoRegistro(t)
	antes := fotografia(t, dir)
	casos := map[string][]byte{
		"não é JSON":             []byte("{nao"),
		"campo extra":            parecer("conforme", "ok", `"task_id":"x"`),
		"veredito fora do enum":  parecer("aprovado", "ok"),
		"sem resumo":             []byte(`{"veredito":"conforme","achados":[]}`),
		"conforme com violacao":  []byte(`{"veredito":"conforme","resumo":"r","achados":[` + achadoTeste + `]}`),
		"violacao sem achado":    []byte(`{"veredito":"violacao","resumo":"r","achados":[]}`),
		"violacao só com duvida": []byte(`{"veredito":"violacao","resumo":"r","achados":[{"classificacao":"duvida"}]}`),
		"duvida sem achado":      []byte(`{"veredito":"duvida","resumo":"r"}`),
		"conteúdo extra":         append(parecer("conforme", "ok"), []byte(` {"veredito":"violacao"}`)...),
	}
	for nome, raw := range casos {
		_, err := RegistrarForaDaFila(dir, "alvo", raw, opcoes(head, "spec"))
		require.Error(t, err, nome)
	}
	for _, ponto := range []string{"", "pr", "Spec", "spec/../x"} {
		_, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, ponto))
		require.ErrorContains(t, err, "ponto", ponto)
	}
	assert.Equal(t, antes, fotografia(t, dir))
}

func TestRegistroRecusaAlvoIniciativaOuLink(t *testing.T) {
	dir, head := repoRegistro(t)
	antes := fotografia(t, dir)
	for _, alvo := range []string{"", ".", "-x", "a..b", "../x", "a/b", `a\b`, "A", "a b", "a\nb", "a\x1b[31m", strings.Repeat("a", 81)} {
		_, err := RegistrarForaDaFila(dir, alvo, parecer("conforme", "ok"), opcoes(head, "spec"))
		require.ErrorContains(t, err, "alvo", "%q", alvo)
	}
	assert.Equal(t, antes, fotografia(t, dir))
	_, err := RegistrarForaDaFila(dir, strings.Repeat("a", 80), parecer("conforme", "ok"), opcoes(head, "spec"))
	require.NoError(t, err)

	// Iniciativa inexistente: nunca cria a pasta dela.
	layout.SetOverride("99-nao-existe")
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.Error(t, err)
	assert.NoDirExists(t, filepath.Join(dir, "sdd", "discovery", "99-nao-existe"))
	layout.SetOverride("")
	testutil.Git(t, dir, "checkout", "-q", "-b", "feat/98-sem-pasta")
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.ErrorContains(t, err, "--iniciativa")
	assert.NoDirExists(t, filepath.Join(dir, "sdd", "discovery", "98-sem-pasta"))

	// Link simbólico em qualquer ponto do destino.
	nome := "fora-da-fila-spec-alvo-"
	casos := map[string]func(dir, head, fora string) string{
		"iniciativa": func(dir, _, fora string) string {
			require.NoError(t, os.Remove(filepath.Join(dir, baseTeste)))
			return filepath.Join(dir, baseTeste)
		},
		"verdicts": func(dir, _, _ string) string { return filepath.Join(dir, baseTeste, "verdicts") },
		"historico": func(dir, _, _ string) string {
			require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste, "verdicts"), 0o755))
			return filepath.Join(dir, baseTeste, "verdicts", "historico")
		},
		"arquivo": func(dir, head, _ string) string {
			require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste, "verdicts"), 0o755))
			return filepath.Join(dir, baseTeste, "verdicts", nome+head[:12]+".json")
		},
	}
	for caso, preparar := range casos {
		dir, head := repoRegistro(t)
		fora := t.TempDir()
		link := preparar(dir, head, fora)
		alvoLink := fora
		if caso == "arquivo" {
			alvoLink = filepath.Join(fora, "x.json")
			require.NoError(t, os.WriteFile(alvoLink, []byte(registroGravado("duvida", outroSHA)), 0o644))
		}
		require.NoError(t, os.Symlink(alvoLink, link))
		antesFora := testutil.SnapshotSHA(t, fora)
		_, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
		require.ErrorContains(t, err, "link simbólico", caso)
		assert.Equal(t, antesFora, testutil.SnapshotSHA(t, fora), caso)
	}
}

func TestRegistroRecusaAlvoQueEstaNaFila(t *testing.T) {
	dir, head := repoRegistro(t)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("feat-90-01-nome", StatusQueued, "")))
	testutil.WriteFile(t, dir, "sdd/.queue/queue.json", filaJSON(itemJSON("antiga-07", StatusQueued, "")))
	antes := fotografia(t, dir)

	for _, alvo := range []string{"feat-90-01-nome", "feat-90-01", "90-01", "antiga-07", "feat-antiga-07", "antiga"} {
		_, err := RegistrarForaDaFila(dir, alvo, parecer("conforme", "ok"), opcoes(head, "entrega"))
		require.ErrorContains(t, err, "fila", alvo)
		assert.Contains(t, err.Error(), "sem --fora-da-fila", alvo)
	}
	assert.Equal(t, antes, fotografia(t, dir))
	// "90-0" não casa com "90-01": o prefixo exige o separador.
	_, err := RegistrarForaDaFila(dir, "90-0", parecer("conforme", "ok"), opcoes(head, "entrega"))
	require.NoError(t, err)

	for _, rel := range []string{baseTeste + "/queue.json", "sdd/.queue/queue.json"} {
		for _, ruim := range []string{"{nao", "[]", `{"items":{}}`, `{"items":[{"task_id":7}]}`} {
			dir, head := repoRegistro(t)
			testutil.WriteFile(t, dir, rel, ruim)
			_, err := RegistrarForaDaFila(dir, "alvo", parecer("violacao", "v"), opcoes(head, "spec"))
			require.Error(t, err, "%s %s", rel, ruim)
			assert.NoDirExists(t, filepath.Join(dir, baseTeste, "verdicts"))
		}
	}
}

func TestReviewNaFilaComHeadRecusa(t *testing.T) {
	type caso struct {
		preparar func(t *testing.T, dir, head string)
		head     func(head string) string
		raw      func(head string) []byte
		ponto    string
		contem   string
	}
	conforme := func(string) []byte { return parecer("conforme", "ok") }
	igual := func(h string) string { return h }
	casos := map[string]caso{
		"head abreviado":   {head: func(h string) string { return h[:10] }, raw: conforme, contem: "--head"},
		"head vazio":       {head: func(string) string { return "" }, raw: conforme, contem: "--head"},
		"head de outro":    {head: func(string) string { return outroSHA }, raw: conforme, contem: "--head"},
		"head_sha do JSON": {head: igual, raw: func(string) []byte { return parecer("conforme", "ok", `"head_sha":"`+outroSHA+`"`) }, contem: "head_sha"},
		"árvore suja": {head: igual, raw: conforme, contem: "sem commit",
			preparar: func(t *testing.T, dir, _ string) { testutil.WriteFile(t, dir, "codigo.txt", "v2\n") }},
		"contrato": {head: igual, raw: func(string) []byte { return []byte(`{"veredito":"violacao","resumo":"r"}`) }, contem: "achado"},
		"ponto":    {head: igual, raw: conforme, ponto: "pr", contem: "ponto"},
		"verdicts é link": {head: igual, raw: conforme, contem: "link simbólico",
			preparar: func(t *testing.T, dir, _ string) {
				require.NoError(t, os.Symlink(t.TempDir(), filepath.Join(dir, baseTeste, "verdicts")))
			}},
		"arquivo de destino é link": {head: igual, raw: conforme, contem: "link simbólico",
			preparar: func(t *testing.T, dir, head string) {
				testutil.WriteFile(t, dir, "fora.json", registroGravado("duvida", ""))
				require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste, "verdicts"), 0o755))
				require.NoError(t, os.Symlink(filepath.Join(dir, "fora.json"),
					filepath.Join(dir, baseTeste, "verdicts", "fila-entrega-feat-90-01-"+head[:12]+".json")))
			}},
		"queue.json é link": {head: igual, raw: conforme, contem: "link simbólico",
			preparar: func(t *testing.T, dir, _ string) {
				q := filepath.Join(dir, baseTeste, "queue.json")
				require.NoError(t, os.Rename(q, filepath.Join(dir, "fila-real.json")))
				require.NoError(t, os.Symlink(filepath.Join(dir, "fila-real.json"), q))
			}},
		"violação do HEAD": {head: igual, raw: conforme, contem: "violacao",
			preparar: func(t *testing.T, dir, head string) {
				testutil.WriteFile(t, dir, baseTeste+"/verdicts/v.json", registroGravado("violacao", head))
			}},
		"task fora da fila": {head: igual, raw: conforme, contem: "--fora-da-fila",
			preparar: func(t *testing.T, dir, _ string) {
				testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON())
			}},
	}
	for nome, c := range casos {
		t.Run(nome, func(t *testing.T) {
			dir, head := repoRegistro(t)
			// Há um parecer vigente: nenhuma recusa pode copiá-lo para o histórico.
			testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("feat-90-01", StatusReviewPending, registroGravado("duvida", ""))))
			if c.preparar != nil {
				c.preparar(t, dir, head)
			}
			antes := fotografiaSemLinks(t, dir)
			_, err := Revisar(dir, "feat-90-01", c.raw(head), opcoes(c.head(head), c.ponto))
			require.ErrorContains(t, err, c.contem)
			assert.Equal(t, antes, fotografiaSemLinks(t, dir))
		})
	}
}

// fotografiaSemLinks lista cada entrada de sdd/ com o conteúdo; links entram pelo destino.
func fotografiaSemLinks(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	require.NoError(t, filepath.WalkDir(filepath.Join(dir, "sdd"), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		switch {
		case d.IsDir() && d.Name() == layout.RuntimeDirName:
			return filepath.SkipDir // estado de execução (a trava mora aqui), fora do git
		case d.Type()&os.ModeSymlink != 0:
			dest, err := os.Readlink(p)
			out[p] = "link " + dest
			return err
		case d.IsDir():
			out[p] = "pasta"
		default:
			b, err := os.ReadFile(p)
			out[p] = string(b)
			return err
		}
		return nil
	}))
	return out
}

func TestRegistroRecusaConformeComViolacaoDeOutroAlvo(t *testing.T) {
	onde := map[string]func(head string) map[string]string{
		"verdicts de outra iniciativa": func(h string) map[string]string {
			return map[string]string{"sdd/discovery/91-outra/verdicts/v.json": registroGravado("violacao", h)}
		},
		"historico, prefixo de 7 e maiúsculas": func(h string) map[string]string {
			return map[string]string{"sdd/discovery/91-outra/verdicts/historico/v.json": registroGravado("violacao", "  "+strings.ToUpper(h[:7])+" ")}
		},
		"sha mais longo que o HEAD": func(h string) map[string]string {
			return map[string]string{baseTeste + "/verdicts/v.json": registroGravado("violacao", h+"abc")}
		},
		"pasta fora do padrão de iniciativa": func(h string) map[string]string {
			return map[string]string{"sdd/discovery/Qualquer_Pasta/verdicts/.oculto.json": registroGravado("violacao", h)}
		},
		"queue.json com o HEAD": func(h string) map[string]string {
			return map[string]string{"sdd/discovery/91-outra/queue.json": filaJSON(itemJSON("91-01", StatusChangesRequested, registroGravado("violacao", h)))}
		},
		"queue.json sem sha": func(string) map[string]string {
			return map[string]string{"sdd/discovery/91-outra/queue.json": filaJSON(itemJSON("91-01", StatusChangesRequested, registroGravado("violacao", "")))}
		},
		"queue.json com sha inválido": func(string) map[string]string {
			return map[string]string{baseTeste + "/queue.json": filaJSON(itemJSON("90-77", StatusChangesRequested, registroGravado("violacao", "abc")))}
		},
		"state sem sha": func(string) map[string]string {
			return map[string]string{
				"sdd/discovery/91-outra/queue.json":       filaJSON(itemJSON("feat-91-01", StatusQueued, "")),
				"sdd/discovery/91-outra/state/91-01.json": `{"schema":1,"task_id":"91-01","status":"changes_requested","governance_verdict":` + registroGravado("violacao", "") + `}`,
			}
		},
		"state com o HEAD não vigente do queue": func(h string) map[string]string {
			return map[string]string{
				"sdd/discovery/91-outra/queue.json":       filaJSON(itemJSON("91-01", StatusQueued, registroGravado("violacao", h))),
				"sdd/discovery/91-outra/state/91-01.json": `{"governance_verdict":` + registroGravado("conforme", h) + `}`,
			}
		},
		"state sem parecer deixa o do queue vigente": func(string) map[string]string {
			return map[string]string{
				"sdd/discovery/91-outra/queue.json":       filaJSON(itemJSON("91-01", StatusQueued, registroGravado("violacao", ""))),
				"sdd/discovery/91-outra/state/91-01.json": `{"status":"building"}`,
			}
		},
		"state de task que saiu da fila": func(string) map[string]string {
			return map[string]string{
				"sdd/discovery/91-outra/queue.json":       filaJSON(),
				"sdd/discovery/91-outra/state/91-09.json": `{"governance_verdict":` + registroGravado("violacao", "") + `}`,
			}
		},
		"fila antiga": func(string) map[string]string {
			return map[string]string{"sdd/.queue/queue.json": filaJSON(itemJSON("velha", StatusChangesRequested, registroGravado("violacao", "")))}
		},
		"histórico da fila antiga": func(h string) map[string]string {
			return map[string]string{"sdd/.queue/historico/v.json": registroGravado("violacao", h)}
		},
	}
	for nome, arquivos := range onde {
		t.Run(nome, func(t *testing.T) {
			for _, naFila := range []bool{false, true} {
				dir, head := repoRegistro(t)
				testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-02", StatusReviewPending, "")))
				for rel, c := range arquivos(head) {
					if naFila && rel == baseTeste+"/queue.json" {
						c = strings.Replace(c, `"items":[`, `"items":[`+itemJSON("90-02", StatusReviewPending, "")+",", 1)
					}
					testutil.WriteFile(t, dir, rel, c)
				}
				antes := fotografia(t, dir)
				var err error
				if naFila {
					_, err = Revisar(dir, "90-02", parecer("conforme", "ok"), opcoes(head, ""))
				} else {
					_, err = RegistrarForaDaFila(dir, "outro-alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
				}
				require.ErrorContains(t, err, "violacao", "naFila=%v", naFila)
				assert.Equal(t, antes, fotografia(t, dir), "naFila=%v", naFila)

				// A violação nunca impede registrar outra violação.
				_, err = RegistrarForaDaFila(dir, "outro-alvo", parecer("violacao", "v"), opcoes(head, "spec"))
				require.NoError(t, err)
			}
		})
	}

	// Task que saiu da fila: a mensagem ensina a saída, e ela funciona (re-enfileirar e revisar).
	dir, head := repoRegistro(t)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON())
	testutil.WriteFile(t, dir, baseTeste+"/state/90-09.json", `{"schema":1,"task_id":"90-09","status":"changes_requested","attempt":1,"governance_verdict":`+registroGravado("violacao", "")+`}`)
	_, err := RegistrarForaDaFila(dir, "outro", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.ErrorContains(t, err, "queue enqueue")
	assert.Contains(t, err.Error(), "90-09")
	_, err = Revisar(dir, "90-09", parecer("conforme", "ok"), opcoes(head, ""))
	require.ErrorContains(t, err, "não encontrada na fila")
	spec := writeSpecFile(t, dir, "spec.md", validSpecContent)
	require.NoError(t, Enqueue(dir, "", "", "90-09", "t", spec, nil))
	_, err = Next(dir)
	require.NoError(t, err)
	require.NoError(t, Complete(dir, "90-09"))
	_, err = Revisar(dir, "90-09", parecer("conforme", "ok"), opcoes(head, ""))
	require.NoError(t, err)
}

func TestReviewNaoTrocaViolacaoSemHeadSemRetrabalho(t *testing.T) {
	for _, modoEstado := range []bool{false, true} {
		for _, status := range []string{StatusQueued, StatusBuilding, StatusChangesRequested, StatusApproved, StatusBlocked} {
			dir, head := repoRegistro(t)
			testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", status, registroGravado("violacao", ""))))
			if modoEstado {
				require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste, "state"), 0o755))
			}
			antes := fotografia(t, dir)
			for _, veredito := range []string{"conforme", "duvida"} {
				_, err := Review(dir, "90-01", parecer(veredito, "ok"))
				require.ErrorContains(t, err, "queue complete", "%s %s", status, veredito)
				_, err = Revisar(dir, "90-01", parecer(veredito, "ok"), opcoes(head, ""))
				require.ErrorContains(t, err, "queue complete", "%s %s", status, veredito)
			}
			assert.Equal(t, antes, fotografia(t, dir))
		}

		// Depois do retrabalho (review_pending), a própria task supera; a anterior vai ao histórico.
		for _, comHead := range []bool{false, true} {
			dir, head := repoRegistro(t)
			testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusChangesRequested, registroGravado("violacao", ""))))
			if modoEstado {
				require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste, "state"), 0o755))
			}
			_, err := Next(dir)
			require.NoError(t, err)
			require.NoError(t, Complete(dir, "90-01"))
			if comHead {
				_, err = Revisar(dir, "90-01", parecer("conforme", "ok"), opcoes(head, ""))
			} else {
				_, err = Review(dir, "90-01", parecer("conforme", "ok"))
			}
			require.NoError(t, err)
			assert.Equal(t, StatusApproved, itemDaFila(t, dir, "90-01").Status)
			hist := jsons(t, dir, baseTeste+"/verdicts/historico")
			require.Len(t, hist, 1)
			assert.Equal(t, "violacao", lerVeredito(t, filepath.Join(dir, baseTeste, "verdicts", "historico", hist[0])).Veredito)
			// A superada não barra mais, nem para outro alvo.
			_, err = RegistrarForaDaFila(dir, "outro", parecer("conforme", "ok"), opcoes(head, "spec"))
			require.NoError(t, err)
		}
	}

	// Superar a própria não libera a violação sem SHA de outra task.
	dir, head := repoRegistro(t)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(
		itemJSON("90-01", StatusReviewPending, registroGravado("violacao", "")),
		itemJSON("90-02", StatusChangesRequested, registroGravado("violacao", ""))))
	_, err := Revisar(dir, "90-01", parecer("conforme", "ok"), opcoes(head, ""))
	require.ErrorContains(t, err, "90-02")
}

func TestRegistroPreservaHistoricoDoHEAD(t *testing.T) {
	dir, head := repoRegistro(t)
	vdir := baseTeste + "/verdicts"
	_, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "c1"), opcoes(head, "spec"))
	require.NoError(t, err)
	conforme := jsons(t, dir, vdir)
	require.Len(t, conforme, 1)

	_, err = RegistrarForaDaFila(dir, "alvo", parecer("duvida", "d"), opcoes(head, "spec"))
	require.NoError(t, err)
	assert.Equal(t, conforme, jsons(t, dir, vdir+"/historico"))
	assert.Len(t, jsons(t, dir, vdir), 1, "só a dúvida fica em verdicts/")

	_, err = RegistrarForaDaFila(dir, "alvo", parecer("violacao", "v1"), opcoes(head, "spec"))
	require.NoError(t, err)
	_, err = RegistrarForaDaFila(dir, "outro", parecer("violacao", "v2"), opcoes(head, "entrega"))
	require.NoError(t, err)
	res, err := RegistrarForaDaFila(dir, "alvo", parecer("violacao", "v3"), opcoes(head, "spec"))
	require.NoError(t, err)
	assert.Len(t, jsons(t, dir, vdir), 4, "dúvida e três violações diferentes ficam")
	assert.Equal(t, "v3", lerVeredito(t, res.Arquivo).Resumo)

	// Repetir conteúdo idêntico não cria outro arquivo.
	rep, err := RegistrarForaDaFila(dir, "alvo", parecer("violacao", "v3"), opcoes(head, "spec"))
	require.NoError(t, err)
	assert.Equal(t, res.Arquivo, rep.Arquivo)
	assert.Len(t, jsons(t, dir, vdir), 4)

	// Cada violação, sozinha, barra o conforme.
	for _, nome := range jsons(t, dir, vdir) {
		if lerVeredito(t, filepath.Join(dir, vdir, nome)).Veredito != "violacao" {
			continue
		}
		_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "c2"), opcoes(head, "spec"))
		require.ErrorContains(t, err, "violacao")
		require.NoError(t, os.Rename(filepath.Join(dir, vdir, nome), filepath.Join(dir, nome)))
	}
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "c2"), opcoes(head, "spec"))
	require.NoError(t, err)

	// Mover não sobrescreve um histórico de mesmo nome.
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("duvida", "d2"), opcoes(head, "spec"))
	require.NoError(t, err)
	hist := jsons(t, dir, vdir+"/historico")
	assert.Len(t, hist, 2)
	resumos := []string{}
	for _, n := range hist {
		resumos = append(resumos, lerVeredito(t, filepath.Join(dir, vdir, "historico", n)).Resumo)
	}
	assert.ElementsMatch(t, []string{"c1", "c2"}, resumos)

	// Na fila: o vigente substituído é antes copiado para o histórico.
	dir, head = repoRegistro(t)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusReviewPending, `{"veredito":"duvida","resumo":"antes","achados":[],"campo_antigo":7}`)))
	_, err = Revisar(dir, "90-01", parecer("conforme", "depois"), opcoes(head, ""))
	require.NoError(t, err)
	hist = jsons(t, dir, vdir+"/historico")
	require.Len(t, hist, 1)
	assert.Contains(t, testutil.ReadFile(t, dir, vdir+"/historico/"+hist[0]), `"campo_antigo": 7`)
}

func TestReviewSemHeadDescartaHeadSHADoJSON(t *testing.T) {
	dir, _ := repoRegistro(t)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusReviewPending, "")))

	res, err := Revisar(dir, "90-01", parecer("violacao", "v", `"HEAD_SHA":"`+outroSHA+`"`), OpcoesRevisao{})
	require.NoError(t, err)
	assert.Empty(t, res.Item.GovernanceVerdict.HeadSHA)
	assert.Empty(t, itemDaFila(t, dir, "90-01").GovernanceVerdict.HeadSHA)
	assert.Contains(t, strings.Join(res.Avisos, "\n"), "head_sha")

	// Um SHA de outro commit não troca a violação sem SHA por uma que não barra.
	res, err = Revisar(dir, "90-01", parecer("violacao", "v2", `"head_sha":"`+outroSHA+`"`), OpcoesRevisao{})
	require.NoError(t, err)
	assert.Empty(t, res.Item.GovernanceVerdict.HeadSHA)
	assert.Empty(t, itemDaFila(t, dir, "90-01").GovernanceVerdict.HeadSHA)
}

func TestReviewNovaViolacaoForaDeRevisaoMantemBarreira(t *testing.T) {
	for _, modoEstado := range []bool{false, true} {
		dir, head := repoRegistro(t)
		testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusChangesRequested, registroGravado("violacao", ""))))
		if modoEstado {
			require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste, "state"), 0o755))
		}

		res, err := Revisar(dir, "90-01", parecer("violacao", "nova"), opcoes(head, ""))
		require.NoError(t, err)
		it := itemDaFila(t, dir, "90-01")
		assert.Equal(t, "nova", it.GovernanceVerdict.Resumo)
		assert.Empty(t, it.GovernanceVerdict.HeadSHA, "o vigente fica sem head_sha")
		assert.Equal(t, head, lerVeredito(t, res.Arquivo).HeadSHA, "a cópia de verdicts/ leva o SHA")
		assert.Len(t, jsons(t, dir, baseTeste+"/verdicts/historico"), 1)

		// Em commit novo a barreira continua.
		novo := novoCommit(t, dir)
		_, err = RegistrarForaDaFila(dir, "outro", parecer("conforme", "ok"), opcoes(novo, "spec"))
		require.ErrorContains(t, err, "90-01")

		// Em review_pending a violação nova com --head guarda o SHA.
		_, err = Next(dir)
		require.NoError(t, err)
		require.NoError(t, Complete(dir, "90-01"))
		_, err = Revisar(dir, "90-01", parecer("violacao", "terceira"), opcoes(novo, ""))
		require.NoError(t, err)
		assert.Equal(t, novo, itemDaFila(t, dir, "90-01").GovernanceVerdict.HeadSHA)
	}
}

func TestNegativoRetiraConformeDoHEADEmTodasIniciativas(t *testing.T) {
	for _, veredito := range []string{"violacao", "duvida"} {
		for _, modo := range []string{"sem-head", "com-head", "fora-da-fila", "fila-antiga"} {
			dir, head := repoRegistro(t)
			testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusReviewPending, "")))
			retira := map[string]string{
				baseTeste + "/verdicts/job-1.json":               head,
				"sdd/discovery/91-outra/verdicts/a.json":         strings.ToUpper(head[:7]),
				"sdd/discovery/Qualquer_Pasta/verdicts/.o.json":  head + "\\n",
				"sdd/discovery/92-extra/verdicts/com-extra.json": head,
			}
			for rel, sha := range retira {
				c := registroGravado("conforme", sha)
				if strings.Contains(rel, "com-extra") {
					c = strings.Replace(c, "{", `{"task_id":"x",`, 1)
				}
				testutil.WriteFile(t, dir, rel, c)
			}
			fica := []string{"sdd/discovery/91-outra/verdicts/outro-commit.json", "sdd/discovery/91-outra/verdicts/sem-sha.json", "sdd/discovery/91-outra/verdicts/neg.json"}
			testutil.WriteFile(t, dir, fica[0], registroGravado("conforme", outroSHA))
			testutil.WriteFile(t, dir, fica[1], registroGravado("conforme", ""))
			testutil.WriteFile(t, dir, fica[2], registroGravado("duvida", head))
			// Já há um histórico com o mesmo nome: a movida não o sobrescreve.
			testutil.WriteFile(t, dir, "sdd/discovery/91-outra/verdicts/historico/a.json", "{}")

			var res *Registro
			var err error
			switch modo {
			case "sem-head":
				res, err = Revisar(dir, "90-01", parecer(veredito, "n"), OpcoesRevisao{})
			case "com-head":
				res, err = Revisar(dir, "90-01", parecer(veredito, "n"), opcoes(head, ""))
			case "fora-da-fila":
				res, err = RegistrarForaDaFila(dir, "alvo", parecer(veredito, "n"), opcoes(head, "spec"))
			default:
				testutil.Git(t, dir, "checkout", "-q", "-b", "chore/solta")
				testutil.WriteFile(t, dir, "sdd/.queue/queue.json", filaJSON(itemJSON("velha", StatusReviewPending, "")))
				res, err = Revisar(dir, "velha", parecer(veredito, "n"), OpcoesRevisao{})
			}
			require.NoError(t, err, "%s %s", veredito, modo)
			assert.Len(t, res.Retirados, len(retira), "%s %s", veredito, modo)
			for rel := range retira {
				assert.NoFileExists(t, filepath.Join(dir, rel), "%s %s", veredito, modo)
				assert.NotEmpty(t, jsons(t, dir, filepath.Dir(rel)+"/historico"), rel)
			}
			assert.Equal(t, "{}", testutil.ReadFile(t, dir, "sdd/discovery/91-outra/verdicts/historico/a.json"))
			assert.Len(t, jsons(t, dir, "sdd/discovery/91-outra/verdicts/historico"), 2)
			for _, rel := range fica {
				assert.FileExists(t, filepath.Join(dir, rel))
			}
		}
	}
}

func TestNegativoFalhaSemHeadLegivelOuSemMover(t *testing.T) {
	preparar := func(t *testing.T) (string, string) {
		dir, head := repoRegistro(t)
		testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusReviewPending, "")))
		testutil.WriteFile(t, dir, "sdd/discovery/91-outra/verdicts/c.json", registroGravado("conforme", head))
		return dir, head
	}

	// Registro ilegível: erro, mas o negativo e o que já foi movido ficam.
	for nome, ruim := range map[string]string{"json": "{nao", "tipo": `{"veredito":1}`, "dois objetos": `{} {}`, "lista": `[]`} {
		dir, _ := preparar(t)
		testutil.WriteFile(t, dir, "sdd/discovery/92-ruim/verdicts/r.json", ruim)
		res, err := Revisar(dir, "90-01", parecer("violacao", "n"), OpcoesRevisao{})
		require.ErrorContains(t, err, "guard ainda pode aceitar", nome)
		assert.Contains(t, err.Error(), "r.json", nome)
		require.NotNil(t, res, nome)
		assert.Equal(t, "violacao", itemDaFila(t, dir, "90-01").GovernanceVerdict.Veredito)
		assert.NoFileExists(t, filepath.Join(dir, "sdd/discovery/91-outra/verdicts/c.json"), nome)
	}

	// HEAD ilegível (fora de um repositório) com conforme a retirar.
	dir, _ := preparar(t)
	require.NoError(t, os.RemoveAll(filepath.Join(dir, ".git")))
	layout.SetOverride(iniTeste)
	_, err := Revisar(dir, "90-01", parecer("duvida", "n"), OpcoesRevisao{})
	require.ErrorContains(t, err, "guard ainda pode aceitar")
	assert.Contains(t, err.Error(), "c.json")
	assert.Equal(t, "duvida", itemDaFila(t, dir, "90-01").GovernanceVerdict.Veredito)

	// Não dá para mover (historico é um arquivo): erro; repetir o mesmo comando completa.
	dir, head := preparar(t)
	hist := filepath.Join(dir, "sdd/discovery/91-outra/verdicts/historico")
	require.NoError(t, os.WriteFile(hist, []byte("x"), 0o644))
	res, err := RegistrarForaDaFila(dir, "alvo", parecer("violacao", "n"), opcoes(head, "spec"))
	require.ErrorContains(t, err, "c.json")
	require.NotNil(t, res)
	assert.FileExists(t, res.Arquivo)
	require.NoError(t, os.Remove(hist))
	rep, err := RegistrarForaDaFila(dir, "alvo", parecer("violacao", "n"), opcoes(head, "spec"))
	require.NoError(t, err, "negativo idêntico ainda executa a movida")
	assert.Equal(t, res.Arquivo, rep.Arquivo)
	assert.Len(t, rep.Retirados, 1)
	assert.Len(t, jsons(t, dir, baseTeste+"/verdicts"), 1)

	// Links no caminho da movida: nada é movido através deles.
	for nome, trocar := range map[string]func(dir, head string){
		"historico link": func(dir, _ string) {
			require.NoError(t, os.Symlink(t.TempDir(), filepath.Join(dir, "sdd/discovery/91-outra/verdicts/historico")))
		},
		"conforme link": func(dir, head string) {
			p := filepath.Join(dir, "sdd/discovery/91-outra/verdicts/c.json")
			require.NoError(t, os.Rename(p, filepath.Join(dir, "real.json")))
			require.NoError(t, os.Symlink(filepath.Join(dir, "real.json"), p))
		},
		"iniciativa link": func(dir, _ string) {
			real := filepath.Join(t.TempDir(), "i")
			require.NoError(t, os.Rename(filepath.Join(dir, "sdd/discovery/91-outra"), real))
			require.NoError(t, os.Symlink(real, filepath.Join(dir, "sdd/discovery/91-outra")))
		},
	} {
		dir, head := preparar(t)
		trocar(dir, head)
		_, err := RegistrarForaDaFila(dir, "alvo", parecer("violacao", "n"), opcoes(head, "spec"))
		require.ErrorContains(t, err, "guard ainda pode aceitar", nome)
		assert.FileExists(t, filepath.Join(dir, "sdd/discovery/91-outra/verdicts/c.json"), nome)
	}

	// Sem suporte a hard link, a movida falha sem apagar a origem.
	dir, _ = preparar(t)
	semHardLink(t)
	_, err = Revisar(dir, "90-01", parecer("violacao", "n"), OpcoesRevisao{})
	require.ErrorContains(t, err, "c.json")
	assert.FileExists(t, filepath.Join(dir, "sdd/discovery/91-outra/verdicts/c.json"))
}

func TestNegativoSemConformeFuncionaForaDeGit(t *testing.T) {
	isolar(t)
	dir := t.TempDir()
	testutil.WriteFile(t, dir, "sdd/.queue/queue.json", filaJSON(itemJSON("velha", StatusReviewPending, "")))
	testutil.WriteFile(t, dir, "sdd/discovery/91-outra/verdicts/sem-sha.json", registroGravado("conforme", ""))
	testutil.WriteFile(t, dir, "sdd/discovery/91-outra/verdicts/n.json", registroGravado("violacao", outroSHA))
	for _, veredito := range []string{"duvida", "violacao"} {
		res, err := Revisar(dir, "velha", parecer(veredito, "n"), OpcoesRevisao{})
		require.NoError(t, err, veredito)
		assert.Empty(t, res.Retirados)
	}
}

func TestReviewFilaAntigaSemHeadGuardaHistorico(t *testing.T) {
	isolar(t)
	dir := t.TempDir()
	testutil.WriteFile(t, dir, "sdd/.queue/queue.json", filaJSON(itemJSON("velha", StatusReviewPending, "")))
	for _, veredito := range []string{"duvida", "violacao"} {
		_, err := Review(dir, "velha", parecer(veredito, veredito))
		require.NoError(t, err)
	}
	hist := jsons(t, dir, "sdd/.queue/historico")
	require.Len(t, hist, 1)
	assert.Equal(t, "duvida", lerVeredito(t, filepath.Join(dir, "sdd/.queue/historico", hist[0])).Veredito)
	// Violação sem SHA vigente fora de review_pending: conforme recusado.
	_, err := Review(dir, "velha", parecer("conforme", "ok"))
	require.ErrorContains(t, err, "queue complete")

	// Se a cópia falha, o vigente não é substituído.
	for nome, quebrar := range map[string]func(h string){
		"historico é arquivo": func(h string) { require.NoError(t, os.WriteFile(h, []byte("x"), 0o644)) },
		"historico é link":    func(h string) { require.NoError(t, os.Symlink(t.TempDir(), h)) },
	} {
		dir := t.TempDir()
		testutil.WriteFile(t, dir, "sdd/.queue/queue.json", filaJSON(itemJSON("velha", StatusReviewPending, registroGravado("duvida", ""))))
		quebrar(filepath.Join(dir, "sdd/.queue/historico"))
		antes := testutil.ReadFile(t, dir, "sdd/.queue/queue.json")
		_, err := Review(dir, "velha", parecer("conforme", "ok"))
		require.Error(t, err, nome)
		assert.Equal(t, antes, testutil.ReadFile(t, dir, "sdd/.queue/queue.json"), nome)
	}
}

func TestReviewFilaAntigaComHeadRecusa(t *testing.T) {
	dir, head := repoRegistro(t)
	testutil.Git(t, dir, "checkout", "-q", "-b", "chore/solta")
	testutil.WriteFile(t, dir, "sdd/.queue/queue.json", filaJSON(itemJSON("velha", StatusReviewPending, registroGravado("duvida", ""))))
	antes := fotografia(t, dir)
	for _, veredito := range []string{"conforme", "violacao"} {
		_, err := Revisar(dir, "velha", parecer(veredito, "ok"), opcoes(head, ""))
		require.ErrorContains(t, err, "--iniciativa", veredito)
		_, err = RegistrarForaDaFila(dir, "alvo", parecer(veredito, "ok"), opcoes(head, "spec"))
		require.ErrorContains(t, err, "--iniciativa", veredito)
	}
	assert.Equal(t, antes, fotografia(t, dir))
}

func TestRegistroDescartaPontoModoEFeatureDoJSON(t *testing.T) {
	dir, head := repoRegistro(t)
	raw := parecer("conforme", "ok", `"ponto":"entrega"`, `"modo":"inventado"`, `"feature":"outra"`, `"head_sha":"`+strings.ToUpper(head)+`"`)
	op := opcoes(head, "spec")
	op.Modo = "advanced"
	res, err := RegistrarForaDaFila(dir, "alvo", raw, op)
	require.NoError(t, err)
	v := lerVeredito(t, res.Arquivo)
	assert.Equal(t, []string{"spec", "advanced", "alvo", head}, []string{v.Ponto, v.Modo, v.Feature, v.HeadSHA})
}

func TestRegistroNaoSobrescreveArquivo(t *testing.T) {
	dir, head := repoRegistro(t)
	nome := "fora-da-fila-spec-alvo-" + head[:12]
	ocupado := registroGravado("duvida", "2222222")
	testutil.WriteFile(t, dir, baseTeste+"/verdicts/"+nome+".json", registroGravado("duvida", outroSHA))
	testutil.WriteFile(t, dir, baseTeste+"/verdicts/"+nome+"-1.json", ocupado)

	res, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.NoError(t, err)
	assert.Equal(t, nome+"-2.json", filepath.Base(res.Arquivo))
	assert.Equal(t, ocupado, testutil.ReadFile(t, dir, baseTeste+"/verdicts/"+nome+"-1.json"))
	assert.Equal(t, registroGravado("duvida", outroSHA), testutil.ReadFile(t, dir, baseTeste+"/verdicts/"+nome+".json"))
	temporarios, err := filepath.Glob(filepath.Join(dir, baseTeste, "verdicts", ".tmp-*"))
	require.NoError(t, err)
	assert.Empty(t, temporarios)

	// A publicação é exclusiva mesmo se o destino surgir depois da conferência.
	destino := filepath.Join(dir, "corrida")
	require.NoError(t, os.Mkdir(destino, 0o755))
	original := linkArquivo
	t.Cleanup(func() { linkArquivo = original })
	primeira := true
	linkArquivo = func(de, para string) error {
		if primeira {
			primeira = false
			require.NoError(t, os.WriteFile(para, []byte("do outro"), 0o644))
		}
		return original(de, para)
	}
	caminho, err := publicarExclusivo(destino, "x", []byte("meu"))
	require.NoError(t, err)
	assert.Equal(t, "x-1.json", filepath.Base(caminho))
	assert.Equal(t, "do outro", testutil.ReadFile(t, destino, "x.json"))
}

func TestRegistroAceitaConformeAposDuvidaOuOutroCommit(t *testing.T) {
	dir, antigo := repoRegistro(t)
	_, err := RegistrarForaDaFila(dir, "alvo", parecer("violacao", "v"), opcoes(antigo, "spec"))
	require.NoError(t, err)
	head := novoCommit(t, dir)
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("duvida", "d"), opcoes(head, "spec"))
	require.NoError(t, err)
	// Violações sem SHA em verdicts/ e nos históricos não barram.
	testutil.WriteFile(t, dir, baseTeste+"/verdicts/velha.json", registroGravado("violacao", ""))
	testutil.WriteFile(t, dir, baseTeste+"/verdicts/historico/velha.json", registroGravado("violacao", "abc"))
	testutil.WriteFile(t, dir, "sdd/.queue/historico/velha.json", registroGravado("violacao", ""))

	res, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "c"), opcoes(head, "spec"))
	require.NoError(t, err)
	assert.FileExists(t, res.Arquivo)
}

// semHardLink simula um sistema de arquivos sem suporte a hard link.
func semHardLink(t *testing.T) {
	t.Helper()
	original := linkArquivo
	t.Cleanup(func() { linkArquivo = original })
	linkArquivo = func(string, string) error { return errors.New("operação não suportada") }
}

func somenteLeitura(t *testing.T, p string) {
	t.Helper()
	if os.Geteuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("permissão de pasta não impede a escrita neste ambiente")
	}
	require.NoError(t, os.Chmod(p, 0o555))
	t.Cleanup(func() { _ = os.Chmod(p, 0o755) })
}

func TestRegistroFalhaDeEscritaNaoAprova(t *testing.T) {
	preparar := func(t *testing.T, modoEstado bool) (string, string) {
		dir, head := repoRegistro(t)
		testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusReviewPending, registroGravado("duvida", ""))))
		require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste, "verdicts", "historico"), 0o755))
		if modoEstado {
			require.NoError(t, os.MkdirAll(filepath.Join(dir, baseTeste, "state"), 0o755))
		}
		return dir, head
	}
	quebras := map[string]struct {
		pasta      string
		modoEstado bool
	}{
		"historico":  {pasta: "verdicts/historico"},
		"verdicts":   {pasta: "verdicts"},
		"queue.json": {pasta: ""},
		"state":      {pasta: "state", modoEstado: true},
	}
	for nome, q := range quebras {
		t.Run(nome, func(t *testing.T) {
			dir, head := preparar(t, q.modoEstado)
			somenteLeitura(t, filepath.Join(dir, baseTeste, q.pasta))
			res, err := Revisar(dir, "90-01", parecer("conforme", "ok"), opcoes(head, ""))
			require.Error(t, err)
			assert.Nil(t, res)
			assert.Empty(t, jsons(t, dir, baseTeste+"/verdicts"), "não sobra conforme novo")
			assert.Equal(t, StatusReviewPending, itemDaFila(t, dir, "90-01").Status)
		})
	}

	// Negativo com falha ao gravar a fila: a cópia de verdicts/ fica e a movida acontece.
	dir, head := preparar(t, false)
	testutil.WriteFile(t, dir, "sdd/discovery/91-outra/verdicts/c.json", registroGravado("conforme", head))
	somenteLeitura(t, filepath.Join(dir, baseTeste))
	_, err := Revisar(dir, "90-01", parecer("violacao", "n"), opcoes(head, ""))
	require.Error(t, err)
	assert.Len(t, jsons(t, dir, baseTeste+"/verdicts"), 1)
	assert.NoFileExists(t, filepath.Join(dir, "sdd/discovery/91-outra/verdicts/c.json"))

	// Negativo que não pôde ser gravado: o erro avisa o que o guard ainda aceita.
	dir, head = preparar(t, false)
	testutil.WriteFile(t, dir, "sdd/discovery/91-outra/verdicts/c.json", registroGravado("conforme", head))
	somenteLeitura(t, filepath.Join(dir, baseTeste, "verdicts"))
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("violacao", "n"), opcoes(head, "spec"))
	require.ErrorContains(t, err, "guard ainda pode aceitar")
	assert.FileExists(t, filepath.Join(dir, "sdd/discovery/91-outra/verdicts/c.json"))

	// Sem hard link é erro de escrita, sem conforme nem temporário.
	dir, head = preparar(t, false)
	semHardLink(t)
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.Error(t, err)
	entradas, err := os.ReadDir(filepath.Join(dir, baseTeste, "verdicts"))
	require.NoError(t, err)
	assert.Len(t, entradas, 1, "só a pasta historico")
}

func TestRegistroForaDaFilaNaoTocaFilaNemVCS(t *testing.T) {
	dir, head := repoRegistro(t)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusQueued, "")))
	testutil.WriteFile(t, dir, baseTeste+"/status.md", "# s\n")
	original := prRunCmd
	t.Cleanup(func() { prRunCmd = original })
	prRunCmd = func(string, string, ...string) (string, error) {
		t.Fatal("o registro fora da fila não chama git push nem gh")
		return "", nil
	}
	antes := testutil.SnapshotSHA(t, dir)

	res, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "entrega"))
	require.NoError(t, err)
	assert.Nil(t, res.Item)

	depois := testutil.SnapshotSHA(t, dir)
	rel, err := filepath.Rel(dir, res.Arquivo)
	require.NoError(t, err)
	delete(depois, filepath.ToSlash(rel))
	for k := range depois {
		if strings.HasPrefix(k, ".git/") {
			delete(depois, k)
		}
	}
	for k := range antes {
		if strings.HasPrefix(k, ".git/") {
			delete(antes, k)
		}
	}
	assert.Equal(t, antes, depois, "só o arquivo do parecer é novo")
	assert.Equal(t, head, headDe(t, dir))
}

// fix-104-20: parecer sobre task merged é gravado, mas o status segue merged.
func TestRegistrarParecer_NaoRegrideMerged(t *testing.T) {
	for _, comHead := range []bool{false, true} {
		for _, veredito := range []string{VerdictConforme, VerdictViolacao, VerdictDuvida} {
			dir, head := repoRegistro(t)
			testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON(itemJSON("90-01", StatusMerged, "")))
			var err error
			if comHead {
				_, err = Revisar(dir, "90-01", parecer(veredito, "ok"), opcoes(head, ""))
			} else {
				_, err = Review(dir, "90-01", parecer(veredito, "ok"))
			}
			require.NoError(t, err, "%s head=%v", veredito, comHead)
			it := itemDaFila(t, dir, "90-01")
			assert.Equal(t, StatusMerged, it.Status, "%s head=%v", veredito, comHead)
			require.NotNil(t, it.GovernanceVerdict, "o parecer continua gravado")
			assert.Equal(t, veredito, it.GovernanceVerdict.Veredito)
		}
	}
}

// A task fora da fila nunca deixa o dono sem saída: Revisar e Complete apontam para
// `forge queue review --fora-da-fila --ponto spec|entrega` (feat-126-03).
func TestReviewForaDaFilaOrienta(t *testing.T) {
	dir, head := repoRegistro(t)
	testutil.WriteFile(t, dir, baseTeste+"/queue.json", filaJSON())

	_, errRevisar := Revisar(dir, "feat-90-spec", parecer("conforme", "ok"), opcoes(head, ""))
	require.Error(t, errRevisar)
	errComplete := Complete(dir, "feat-90-spec")
	require.Error(t, errComplete)
	for nome, err := range map[string]error{"Revisar": errRevisar, "Complete": errComplete} {
		for _, trecho := range []string{"não encontrada na fila", "--fora-da-fila", "--ponto spec|entrega"} {
			assert.Contains(t, err.Error(), trecho, nome)
		}
	}
}
