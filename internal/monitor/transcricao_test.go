package monitor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func linhaMsg(uuid, id, model, texto string, in, out, cr, cc int) string {
	return fmt.Sprintf(`{"type":"assistant","uuid":%q,"timestamp":"2026-12-02T10:00:00Z","message":{"id":%q,"model":%q,"content":[{"type":"text","text":%q}],"usage":{"input_tokens":%d,"output_tokens":%d,"cache_read_input_tokens":%d,"cache_creation_input_tokens":%d}}}`, uuid, id, model, texto, in, out, cr, cc)
}

func escreve(t *testing.T, caminho string, linhas ...string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(caminho), 0o755))
	require.NoError(t, os.WriteFile(caminho, []byte(strings.Join(linhas, "\n")+"\n"), 0o644))
}

func TestTranscricaoSomaUsageEModelo(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s.jsonl")
	escreve(t, f,
		`{"type":"user","uuid":"u0","message":{"content":"oi"}}`,
		linhaMsg("a1", "m1", "claude-opus", "x", 10, 20, 100, 5),
		"lixo que não é json",
		linhaMsg("a2", "m2", "claude-opus", "y", 1, 2, 3, 4),
		linhaMsg("a3", "m3", "claude-haiku", "z", 1, 1, 1, 1),
	)
	u, ultimo, err := LerUsoDaTranscricao(f, "")
	require.NoError(t, err)
	assert.Equal(t, 12, u.TokensInput)
	assert.Equal(t, 23, u.TokensOutput)
	assert.Equal(t, 104, u.TokensCacheRead)
	assert.Equal(t, 10, u.TokensCacheCreation)
	assert.Equal(t, "claude-opus", u.Model)
	assert.Equal(t, MedicaoReal, u.Medicao)
	assert.Equal(t, "a3", ultimo)
}

func TestTranscricaoMensagemRepetidaContaUmaVez(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s.jsonl")
	escreve(t, f, linhaMsg("a1", "m1", "m", "x", 5, 1, 0, 0), linhaMsg("a2", "m1", "m", "x", 5, 9, 0, 0))
	u, _, err := LerUsoDaTranscricao(f, "")
	require.NoError(t, err)
	assert.Equal(t, 5, u.TokensInput)
	assert.Equal(t, 9, u.TokensOutput)
}

func TestTranscricaoCursorNaoContaDuasVezes(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s.jsonl")
	escreve(t, f, linhaMsg("a1", "m1", "m", "x", 10, 10, 0, 0))
	u1, c1, err := LerUsoDaTranscricao(f, "")
	require.NoError(t, err)
	assert.Equal(t, 10, u1.TokensInput)

	_, _, err = LerUsoDaTranscricao(f, c1)
	assert.ErrorIs(t, err, ErrSemMensagensNovas, "segundo registro sem mensagem nova não soma de novo")

	escreve(t, f, linhaMsg("a1", "m1", "m", "x", 10, 10, 0, 0), linhaMsg("a2", "m2", "m", "y", 3, 4, 0, 0))
	u2, c2, err := LerUsoDaTranscricao(f, c1)
	require.NoError(t, err)
	assert.Equal(t, 3, u2.TokensInput)
	assert.Equal(t, "a2", c2)
}

func TestTranscricaoCursorArquivo(t *testing.T) {
	dir := t.TempDir()
	assert.Empty(t, LerCursor(dir).Arquivos)
	require.NoError(t, GravarCursor(dir, CursorTranscricao{Arquivos: map[string]string{"/x": "u1"}}))
	assert.Equal(t, "u1", LerCursor(dir).Arquivos["/x"])
	require.NoError(t, os.WriteFile(CaminhoCursor(dir), []byte("{quebrado"), 0o644))
	assert.Empty(t, LerCursor(dir).Arquivos, "cursor corrompido vira vazio")
}

func TestTranscricaoNuncaGuardaTexto(t *testing.T) {
	f := filepath.Join(t.TempDir(), "s.jsonl")
	escreve(t, f, linhaMsg("a1", "m1", "m", "SEGREDO-123", 1, 1, 0, 0))
	u, ultimo, err := LerUsoDaTranscricao(f, "")
	require.NoError(t, err)
	assert.NotContains(t, fmt.Sprintf("%+v %s", u, ultimo), "SEGREDO-123")
}

func TestTranscricaoJSONHostilNaoQuebra(t *testing.T) {
	d := t.TempDir()
	casos := map[string][]string{
		"vazio":     {},
		"sem_usage": {`{"type":"user","uuid":"u","message":{"content":"x"}}`},
		"tipos":     {`{"uuid":5,"message":{"usage":"nada"}}`, `{"message":{"usage":{"input_tokens":"a"}}}`},
		"truncado":  {`{"uuid":"a","message":{"usage":{"input_tokens":`},
		"aninhado":  {strings.Repeat(`{"a":`, 5000) + "1" + strings.Repeat("}", 5000)},
		"nulo":      {`null`, `[]`, `{"message":null}`},
	}
	for nome, linhas := range casos {
		f := filepath.Join(d, nome+".jsonl")
		escreve(t, f, linhas...)
		assert.NotPanics(t, func() {
			_, _, err := LerUsoDaTranscricao(f, "")
			assert.Error(t, err, nome)
		}, nome)
	}
	_, _, err := LerUsoDaTranscricao(filepath.Join(d, "nao-existe.jsonl"), "")
	assert.Error(t, err)
}

func TestTranscricaoForaDeClaudeProjectsRecusa(t *testing.T) {
	home := t.TempDir()
	proj := filepath.Join(home, ".claude", "projects", "p")
	require.NoError(t, os.MkdirAll(proj, 0o755))
	dentro := filepath.Join(proj, "s.jsonl")
	escreve(t, dentro, linhaMsg("a", "m", "m", "x", 1, 1, 0, 0))

	got, err := ResolverTranscricao(home, dentro)
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(got, filepath.Join(".claude", "projects", "p", "s.jsonl")))

	fora := filepath.Join(t.TempDir(), "s.jsonl")
	escreve(t, fora, linhaMsg("a", "m", "m", "x", 1, 1, 0, 0))
	_, err = ResolverTranscricao(home, fora)
	assert.ErrorIs(t, err, ErrForaDeClaudeProjects)

	link := filepath.Join(proj, "link.jsonl")
	require.NoError(t, os.Symlink(fora, link))
	_, err = ResolverTranscricao(home, link)
	assert.ErrorIs(t, err, ErrForaDeClaudeProjects, "link simbólico que sai é recusado")

	_, err = ResolverTranscricao(home, filepath.Join(proj, "..", "..", "..", "etc", "passwd"))
	assert.ErrorIs(t, err, ErrForaDeClaudeProjects)

	_, err = ResolverTranscricao(home, filepath.Join(proj, "ausente.jsonl"))
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrForaDeClaudeProjects)
}

func TestTranscricaoLocalizaMaisRecente(t *testing.T) {
	home := t.TempDir()
	projeto := t.TempDir()
	real, _ := filepath.EvalSymlinks(projeto)
	dir := filepath.Join(home, ".claude", "projects", SlugProjetoClaude(real))
	velho, novo := filepath.Join(dir, "a.jsonl"), filepath.Join(dir, "b.jsonl")
	escreve(t, velho, "{}")
	escreve(t, novo, "{}")
	antigo := time.Now().Add(-time.Hour)
	require.NoError(t, os.Chtimes(velho, antigo, antigo))
	got, err := LocalizarTranscricao(home, projeto)
	require.NoError(t, err)
	assert.Equal(t, novo, got)

	_, err = LocalizarTranscricao(t.TempDir(), projeto)
	assert.Error(t, err)
}

func TestTranscricaoSubagentes(t *testing.T) {
	d := t.TempDir()
	main := filepath.Join(d, "sess.jsonl")
	escreve(t, main, "{}")
	_, ok := SubagentesDaTranscricao(main)
	assert.False(t, ok)
	escreve(t, filepath.Join(d, "sess", "subagents", "agent-1.jsonl"), "{}")
	l, ok := SubagentesDaTranscricao(main)
	assert.True(t, ok)
	assert.Len(t, l, 1)
}
