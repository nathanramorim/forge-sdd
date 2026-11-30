package queue

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/forge-sdd/cli/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A fixture é cópia de um registro real da 97: tem task_id, pr e campos null.
func TestConsultaToleraRegistroAntigoReal(t *testing.T) {
	antigo, err := os.ReadFile(filepath.Join("testdata", "parecer-antigo-97.json"))
	require.NoError(t, err)
	require.Contains(t, string(antigo), `"task_id"`)

	dir, head := repoRegistro(t)
	for _, rel := range []string{"sdd/discovery/97-antiga/verdicts/v.json", "sdd/discovery/97-antiga/verdicts/historico/v.json", "sdd/.queue/historico/v.json"} {
		testutil.WriteFile(t, dir, rel, string(antigo))
	}
	testutil.WriteFile(t, dir, "sdd/discovery/97-antiga/queue.json", `{"extra":1,"items":[null,{"task_id":null,"governance_verdict":null},{"outro":true}]}`)
	testutil.WriteFile(t, dir, "sdd/discovery/98-nula/queue.json", `{"items":null}`)
	// Veredito fora do enum e null não são violacao: a consulta só barra o que a tabela manda.
	testutil.WriteFile(t, dir, "sdd/discovery/98-nula/verdicts/enum.json", `{"veredito":"reprovado","head_sha":"`+head+`"}`)
	testutil.WriteFile(t, dir, "sdd/discovery/98-nula/verdicts/nulos.json", `{"veredito":null,"head_sha":null,"items":7}`)

	res, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.NoError(t, err)
	assert.FileExists(t, res.Arquivo)

	// O negativo também lê o registro antigo sem erro.
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("duvida", "d"), opcoes(head, "spec"))
	require.NoError(t, err)
}

func TestConsultaRecusaIlegivelOuViolacaoDoHEAD(t *testing.T) {
	casos := map[string]map[string]string{}
	verdict := "sdd/discovery/97-antiga/verdicts/r.json"
	for nome, c := range map[string]string{
		"vazio": "", "json quebrado": "{", "lista": "[]", "null": "null", "texto": `"x"`, "dois objetos": "{}{}", "lixo depois": "{}}",
		"veredito número": `{"veredito":1}`, "veredito lista": `{"veredito":["violacao"]}`, "head_sha número": `{"veredito":"conforme","head_sha":123}`,
	} {
		casos[nome] = map[string]string{verdict: c}
	}
	for nome, c := range map[string]string{
		"items objeto": `{"items":{}}`, "item texto": `{"items":["x"]}`, "governance_verdict texto": `{"items":[{"governance_verdict":"violacao"}]}`,
		"veredito na fila": `{"items":[{"governance_verdict":{"veredito":true}}]}`, "head_sha na fila": `{"items":[{"governance_verdict":{"head_sha":[]}}]}`,
		"fila quebrada": "{nao",
	} {
		casos[nome] = map[string]string{"sdd/discovery/97-antiga/queue.json": c}
	}
	casos["estado quebrado"] = map[string]string{"sdd/discovery/97-antiga/state/1.json": "{"}
	casos["estado com tipo errado"] = map[string]string{"sdd/discovery/97-antiga/state/1.json": `{"governance_verdict":[]}`}
	casos["histórico quebrado"] = map[string]string{"sdd/discovery/97-antiga/verdicts/historico/r.json": "{"}
	casos["fila antiga quebrada"] = map[string]string{"sdd/.queue/queue.json": `{"items":3}`}
	casos["verdicts não é pasta"] = map[string]string{"sdd/discovery/97-antiga/verdicts": "x"}
	casos["grande demais"] = map[string]string{verdict: `{"x":"` + string(make([]byte, maxRegistroBytes)) + `"}`}

	for nome, arquivos := range casos {
		t.Run(nome, func(t *testing.T) {
			dir, head := repoRegistro(t)
			var rel string
			for r, c := range arquivos {
				rel = r
				testutil.WriteFile(t, dir, r, c)
			}
			_, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
			require.ErrorContains(t, err, filepath.Base(rel))
			assert.NoDirExists(t, filepath.Join(dir, baseTeste, "verdicts"))
		})
	}

	// Violação do HEAD com campo extra recusa; link quebrado também (ilegível).
	dir, head := repoRegistro(t)
	testutil.WriteFile(t, dir, "sdd/discovery/97-antiga/verdicts/extra.json", `{"task_id":"x","pr":1,"veredito":"violacao","head_sha":"`+head+`"}`)
	_, err := RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.ErrorContains(t, err, "extra.json")

	dir, head = repoRegistro(t)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd/discovery/97-antiga/verdicts"), 0o755))
	require.NoError(t, os.Symlink("/nao/existe", filepath.Join(dir, "sdd/discovery/97-antiga/verdicts/quebrado.json")))
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.ErrorContains(t, err, "quebrado.json")

	// Um link legível para uma violação do HEAD também barra.
	dir, head = repoRegistro(t)
	testutil.WriteFile(t, dir, "fora/v.json", registroGravado("violacao", head))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd/discovery/97-antiga/verdicts"), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(dir, "fora/v.json"), filepath.Join(dir, "sdd/discovery/97-antiga/verdicts/link.json")))
	_, err = RegistrarForaDaFila(dir, "alvo", parecer("conforme", "ok"), opcoes(head, "spec"))
	require.ErrorContains(t, err, "violacao")
}
