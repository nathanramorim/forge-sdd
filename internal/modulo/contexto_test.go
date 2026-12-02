package modulo

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func iniciativaFalsa(t *testing.T, dir, id, fila string) string {
	t.Helper()
	base := filepath.Join(dir, "sdd", "discovery", id)
	require.NoError(t, os.MkdirAll(base, 0o755))
	if fila != "" {
		require.NoError(t, os.WriteFile(filepath.Join(base, "queue.json"), []byte(fila), 0o644))
	}
	require.NoError(t, os.WriteFile(filepath.Join(base, "status.md"), []byte("# status\n"), 0o644))
	return base
}

func fontesFalsas(chamadas *[]string) Fontes {
	return Fontes{
		Classificar: func(_, id string) (string, string) {
			*chamadas = append(*chamadas, id)
			return "ativa", "motivo livre do projeto"
		},
		Modo:         func(string) string { return "normal" },
		WIPHumano:    func(string) int { return 3 },
		MaxParalelas: func(string) int { return 3 },
	}
}

// arvore devolve caminho, modo, tamanho, mtime e conteúdo de tudo sob dir.
func arvore(t *testing.T, dir string) []string {
	t.Helper()
	var l []string
	require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		require.NoError(t, err)
		fi, err := os.Lstat(p)
		require.NoError(t, err)
		linha := fmt.Sprintf("%s|%v|%d|%d", p, fi.Mode(), fi.Size(), fi.ModTime().UnixNano())
		if fi.Mode().IsRegular() {
			b, _ := os.ReadFile(p)
			linha += "|" + string(b)
		}
		l = append(l, linha)
		return nil
	}))
	return l
}

func TestInstantaneoSomenteLeitura(t *testing.T) {
	dir := t.TempDir()
	iniciativaFalsa(t, dir, "109-modulos-externos", `{"items":[
		{"task_id":"feat-109-01","status":"merged","pr":10},
		{"task_id":"feat-109-05","status":"building","pr":0}]}`)
	iniciativaFalsa(t, dir, "110-estimar", "")
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "memory"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sdd", "memory", "constitution.md"), []byte("x"), 0o644))
	antes := arvore(t, dir)

	var chamadas []string
	foto, err := Contexto(dir, fontesFalsas(&chamadas))
	require.NoError(t, err)

	assert.Equal(t, antes, arvore(t, dir), "ler o instantâneo não grava, não toca e não cria nada")
	assert.Equal(t, 1, foto.Contrato)
	assert.Equal(t, 3, foto.WIPHumano)
	assert.Equal(t, 3, foto.MaxParallelTasks)
	require.Len(t, foto.Iniciativas, 2)
	assert.Equal(t, "109-modulos-externos", foto.Iniciativas[0].ID)
	assert.Equal(t, "ativa", foto.Iniciativas[0].Classe)
	assert.Equal(t, []FeatureCtx{{Feature: "feat-109-01", Estado: "merged", PR: 10}, {Feature: "feat-109-05", Estado: "building"}}, foto.Iniciativas[0].Features)
	assert.Empty(t, foto.Iniciativas[1].Features)
	assert.Equal(t, []string{"109-modulos-externos", "110-estimar"}, chamadas)
	data, _ := json.Marshal(foto)
	assert.NotContains(t, string(data), "motivo livre", "texto livre do projeto não sai")
	assert.NotContains(t, string(data), dir, "caminho do usuário não sai")
}

func TestInstantaneoTrataArquivoDoProjetoComoHostil(t *testing.T) {
	dir := t.TempDir()
	iniciativaFalsa(t, dir, "109-hostil", `{"items":[
		{"task_id":"feat-1‮evil","status":"merged"},
		{"task_id":"feat-2\nINJETADO","status":"merged"},
		{"task_id":"../../etc","status":"merged"},
		{"task_id":"feat-3","status":"\u001b[2Jpwn","pr":-5},
		{"task_id":"feat-4","status":"approved","pr":99999999999}]}`)
	var chamadas []string
	foto, err := Contexto(dir, fontesFalsas(&chamadas))
	require.NoError(t, err)
	require.Len(t, foto.Iniciativas, 1)
	assert.Equal(t, []FeatureCtx{{Feature: "feat-3", Estado: "desconhecido"}, {Feature: "feat-4", Estado: "approved"}}, foto.Iniciativas[0].Features)
	data, _ := json.Marshal(foto)
	for _, proibido := range []string{"\\u202e", "\\u001b", "INJETADO", "etc"} {
		assert.NotContains(t, string(data), proibido)
	}
}

func TestInstantaneoLimitaTamanho(t *testing.T) {
	dir := t.TempDir()
	grande := `{"items":[],"lixo":"` + strings.Repeat("x", maxArquivoContexto) + `"}`
	iniciativaFalsa(t, dir, "109-grande", grande)
	var itens []string
	for i := 0; i < maxFeaturesCtx+50; i++ {
		itens = append(itens, fmt.Sprintf(`{"task_id":"feat-%d","status":"queued"}`, i))
	}
	iniciativaFalsa(t, dir, "110-muitas", `{"items":[`+strings.Join(itens, ",")+`]}`)
	var chamadas []string
	foto, err := Contexto(dir, fontesFalsas(&chamadas))
	require.NoError(t, err)
	require.Len(t, foto.Iniciativas, 1, "fila maior que o limite é omitida")
	assert.Equal(t, "110-muitas", foto.Iniciativas[0].ID)
	assert.Len(t, foto.Iniciativas[0].Features, maxFeaturesCtx)
	assert.True(t, foto.Truncado)
	assert.NotContains(t, chamadas, "109-grande", "a regra única não lê fila que o instantâneo recusou")
}

func TestInstantaneoNaoSegueLinkSimbolico(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("link simbólico exige privilégio no Windows")
	}
	dir := t.TempDir()
	fora := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(fora, "queue.json"), []byte(`{"items":[{"task_id":"feat-fora","status":"merged"}]}`), 0o644))
	// Fila que é link para fora.
	base := iniciativaFalsa(t, dir, "109-link-fila", "")
	require.NoError(t, os.Symlink(filepath.Join(fora, "queue.json"), filepath.Join(base, "queue.json")))
	// Pasta de iniciativa que é link para fora.
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "discovery"), 0o755))
	foraIni := filepath.Join(fora, "ini")
	require.NoError(t, os.MkdirAll(foraIni, 0o755))
	require.NoError(t, os.Symlink(foraIni, filepath.Join(dir, "sdd", "discovery", "110-link-pasta")))
	// Uma boa, para provar que o resto continua.
	iniciativaFalsa(t, dir, "111-boa", `{"items":[{"task_id":"feat-111-01","status":"queued"}]}`)

	var chamadas []string
	foto, err := Contexto(dir, fontesFalsas(&chamadas))
	require.NoError(t, err)
	require.Len(t, foto.Iniciativas, 1)
	assert.Equal(t, "111-boa", foto.Iniciativas[0].ID)
	assert.Equal(t, []string{"111-boa"}, chamadas)
	data, _ := json.Marshal(foto)
	assert.NotContains(t, string(data), "feat-fora")
}

func TestInstantaneoNaoSegueLinkEmComponenteIntermediario(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("link simbólico exige privilégio no Windows")
	}
	// Árvore de fora com uma iniciativa que o instantâneo nunca deve mostrar.
	fora := t.TempDir()
	iniciativaFalsa(t, fora, "109-fora", `{"items":[{"task_id":"feat-fora","status":"merged"}]}`)

	// sdd é link para fora.
	dir := t.TempDir()
	require.NoError(t, os.Symlink(filepath.Join(fora, "sdd"), filepath.Join(dir, "sdd")))
	var chamadas []string
	foto, err := Contexto(dir, fontesFalsas(&chamadas))
	require.NoError(t, err)
	assert.Empty(t, foto.Iniciativas)
	assert.Empty(t, chamadas)

	// sdd/discovery é link para fora.
	dir = t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd"), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(fora, "sdd", "discovery"), filepath.Join(dir, "sdd", "discovery")))
	foto, err = Contexto(dir, fontesFalsas(&chamadas))
	require.NoError(t, err)
	assert.Empty(t, foto.Iniciativas)
	assert.Empty(t, chamadas)
}

func TestInstantaneoConfigComLinkNaoEConsultada(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("link simbólico exige privilégio no Windows")
	}
	dir := t.TempDir()
	fora := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(fora, "constitution.md"), []byte("x"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "memory"), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(fora, "constitution.md"), filepath.Join(dir, "sdd", "memory", "constitution.md")))
	var wip int
	f := Fontes{WIPHumano: func(string) int { wip++; return 7 }}
	foto, err := Contexto(dir, f)
	require.NoError(t, err)
	assert.Zero(t, wip, "a Constituição que é link não é lida")
	assert.Zero(t, foto.WIPHumano)
}

func TestInstantaneoValoresForaDaFaixaViramZero(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sdd", "memory"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sdd", "memory", "constitution.md"), []byte("x"), 0o644))
	f := Fontes{WIPHumano: func(string) int { return 1 << 40 }, Modo: func(string) string { return "‮evil" }}
	foto, err := Contexto(dir, f)
	require.NoError(t, err)
	assert.Zero(t, foto.WIPHumano)
	assert.Empty(t, foto.Modo)
}
