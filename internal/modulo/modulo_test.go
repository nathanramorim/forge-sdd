package modulo

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const manifestoOK = `{"contrato":{"min":1,"max":1},"nome":"quadro","versao":"1.0.0","binario":"quadro-bin","comandos":["quadro"],"permissoes":["rede: api.github.com"]}`

type entrada struct {
	nome string
	tipo byte
	dado string
	alvo string
}

func reg(nome, dado string) entrada { return entrada{nome: nome, tipo: tar.TypeReg, dado: dado} }

func pacote(t *testing.T, es ...entrada) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, e := range es {
		h := &tar.Header{Name: e.nome, Typeflag: e.tipo, Mode: 0o644, Size: int64(len(e.dado)), Linkname: e.alvo}
		if e.tipo != tar.TypeReg {
			h.Size = 0
		}
		require.NoError(t, tw.WriteHeader(h))
		if e.tipo == tar.TypeReg {
			_, err := tw.Write([]byte(e.dado))
			require.NoError(t, err)
		}
	}
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	return buf.Bytes()
}

func pacoteOK(t *testing.T) []byte {
	return pacote(t, reg("modulo.json", manifestoOK), reg("quadro-bin", "#!/bin/sh\nexit 0\n"))
}

func gravaPacote(t *testing.T, dados []byte) (caminho, sha string) {
	t.Helper()
	caminho = filepath.Join(t.TempDir(), "p.tar.gz")
	require.NoError(t, os.WriteFile(caminho, dados, 0o644))
	return caminho, hashHex(dados)
}

func novaRaiz(t *testing.T) Raiz { return Raiz(filepath.Join(t.TempDir(), "modulos")) }

// fotografia lista tudo que existe sob a raiz, para provar que nada foi gravado.
func fotografia(t *testing.T, r Raiz) []string {
	t.Helper()
	var out []string
	_ = filepath.Walk(string(r), func(p string, info os.FileInfo, err error) error {
		if err == nil {
			out = append(out, p)
		}
		return nil
	})
	return out
}

func instalado(t *testing.T, r Raiz) {
	t.Helper()
	p, sha := gravaPacote(t, pacoteOK(t))
	_, err := Instalar(r, p, sha, false, Opcoes{})
	require.NoError(t, err)
}

func humano(ok bool) Pedido {
	return Pedido{RevisaoHumana: "com-humano", Terminal: true, Confirmar: func(Resumo) (bool, error) { return ok, nil }}
}

func TestManifestoValidoAceito(t *testing.T) {
	m, err := ParseManifesto([]byte(manifestoOK))
	require.NoError(t, err)
	assert.Equal(t, "quadro", m.Nome)
	assert.Equal(t, 1, m.Contrato.Max)
	assert.Equal(t, []string{"rede: api.github.com"}, m.Permissoes)
}

func TestContratoForaDaFaixaRecusaComMensagem(t *testing.T) {
	_, err := ParseManifesto([]byte(`{"contrato":{"min":2,"max":3},"nome":"quadro","versao":"1.0.0","binario":"b"}`))
	require.ErrorIs(t, err, ErrContrato)
	assert.Contains(t, err.Error(), "o módulo quadro exige o contrato 2; este forge fala o contrato 1")
}

func TestCampoDesconhecidoNoManifestoEIgnorado(t *testing.T) {
	m, err := ParseManifesto([]byte(`{"contrato":{"min":1},"nome":"quadro","versao":"1.0.0","binario":"b","novo":{"x":1}}`))
	require.NoError(t, err)
	assert.Equal(t, 1, m.Contrato.Max)
}

func TestManifestoSemContratoRecusado(t *testing.T) {
	for _, js := range []string{
		`{"nome":"quadro","versao":"1.0.0","binario":"b"}`,
		`{"contrato":{"min":0},"nome":"quadro","versao":"1.0.0","binario":"b"}`,
		`{"contrato":{"min":3,"max":2},"nome":"quadro","versao":"1.0.0","binario":"b"}`,
		`{"contrato":{"min":1},"nome":"../x","versao":"1.0.0","binario":"b"}`,
		`{"contrato":{"min":1},"nome":"quadro","versao":"1.0","binario":"b"}`,
		`{"contrato":{"min":1},"nome":"quadro","versao":"1.0.0","binario":"../b"}`,
		`{"contrato":{"min":1},"nome":"quadro","versao":"1.0.0","binario":"b","permissoes":["a\u001b[2Jb"]}`,
		`nao e json`,
	} {
		_, err := ParseManifesto([]byte(js))
		assert.Error(t, err, js)
	}

	// pacote com manifesto sem contrato: nada é gravado
	r := novaRaiz(t)
	p, sha := gravaPacote(t, pacote(t, reg("modulo.json", `{"nome":"quadro","versao":"1.0.0","binario":"quadro-bin"}`), reg("quadro-bin", "x")))
	_, err := Instalar(r, p, sha, false, Opcoes{})
	require.ErrorIs(t, err, ErrManifesto)
	assert.Empty(t, fotografia(t, r))
}

func TestInstalarGravaNaoAutorizado(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	itens, err := Listar(r)
	require.NoError(t, err)
	require.Len(t, itens, 1)
	assert.False(t, itens[0].Autorizado)
	info, err := os.Stat(filepath.Join(string(r), "quadro", "1.0.0", "quadro-bin"))
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&0o100, "binário instalado deve ser executável pelo dono")
	_, err = Verificar(r, "quadro", "1.0.0")
	assert.ErrorIs(t, err, ErrNaoAutorizado)
}

func TestAutorizacaoPorVersao(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	require.NoError(t, Aprovar(r, "quadro", "1.0.0", humano(true)))
	inst, err := Verificar(r, "quadro", "1.0.0")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(string(r), "quadro", "1.0.0", "quadro-bin"), inst.Binario)

	// versão nova entra sem autorização, mesmo com a anterior autorizada
	novo := strings.Replace(manifestoOK, `"1.0.0"`, `"1.1.0"`, 1)
	p, sha := gravaPacote(t, pacote(t, reg("modulo.json", novo), reg("quadro-bin", "outro")))
	_, err = Instalar(r, p, sha, false, Opcoes{})
	require.NoError(t, err)
	_, err = Verificar(r, "quadro", "1.1.0")
	assert.ErrorIs(t, err, ErrNaoAutorizado)
	_, err = Verificar(r, "quadro", "1.0.0")
	assert.NoError(t, err)
}

func TestNegarNaoAutoriza(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	require.ErrorIs(t, Aprovar(r, "quadro", "1.0.0", humano(false)), ErrNegado)
	_, err := Verificar(r, "quadro", "1.0.0")
	assert.ErrorIs(t, err, ErrNaoAutorizado)
}

func TestModoSemHumanoNaoAutorizaModulo(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	antes := fotografia(t, r)
	conf, _ := os.ReadFile(r.arquivoConfianca())
	pd := humano(true)
	pd.RevisaoHumana = "sem-humano"
	require.ErrorIs(t, Aprovar(r, "quadro", "1.0.0", pd), ErrSemHumano)
	depois, _ := os.ReadFile(r.arquivoConfianca())
	assert.Equal(t, conf, depois)
	assert.Equal(t, antes, fotografia(t, r))
}

func TestSemTerminalNaoAutoriza(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	conf, _ := os.ReadFile(r.arquivoConfianca())
	for _, pd := range []Pedido{
		{RevisaoHumana: "com-humano", Terminal: false, Confirmar: func(Resumo) (bool, error) { return true, nil }},
		{RevisaoHumana: "com-humano", Terminal: true, Yes: true, Confirmar: func(Resumo) (bool, error) { return true, nil }},
		{RevisaoHumana: "com-humano", Terminal: true},
	} {
		require.ErrorIs(t, Aprovar(r, "quadro", "1.0.0", pd), ErrSemTerminal)
	}
	depois, _ := os.ReadFile(r.arquivoConfianca())
	assert.Equal(t, conf, depois)
}

func TestSha256DivergenteRecusaSemGravar(t *testing.T) {
	r := novaRaiz(t)
	p, _ := gravaPacote(t, pacoteOK(t))
	_, err := Instalar(r, p, strings.Repeat("0", 64), false, Opcoes{})
	require.ErrorIs(t, err, ErrHashPacote)
	_, err = Instalar(r, p, "curto", false, Opcoes{})
	require.Error(t, err)
	assert.Empty(t, fotografia(t, r))
}

func TestHashDoBinarioMudadoDepoisDeAutorizarRecusa(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	require.NoError(t, Aprovar(r, "quadro", "1.0.0", humano(true)))
	bin := filepath.Join(string(r), "quadro", "1.0.0", "quadro-bin")
	require.NoError(t, os.WriteFile(bin, []byte("trocado"), 0o755))
	_, err := Verificar(r, "quadro", "1.0.0")
	require.ErrorIs(t, err, ErrHashDivergente)
	// manifesto trocado também
	instalado2 := filepath.Join(string(r), "quadro", "1.0.0", "modulo.json")
	require.NoError(t, os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755))
	require.NoError(t, os.WriteFile(instalado2, []byte(manifestoOK+" "), 0o644))
	_, err = Verificar(r, "quadro", "1.0.0")
	assert.ErrorIs(t, err, ErrHashDivergente)
	// binário trocado por link simbólico
	require.NoError(t, os.WriteFile(instalado2, []byte(manifestoOK), 0o644))
	require.NoError(t, os.Remove(bin))
	require.NoError(t, os.Symlink("/bin/sh", bin))
	_, err = Verificar(r, "quadro", "1.0.0")
	assert.ErrorIs(t, err, ErrArquivoInseguro)
}

func TestCaminhoForaDoUsuarioRecusado(t *testing.T) {
	for _, nome := range []string{"../fora", "a/../../fora", "/etc/passwd", "a/./b", `..\fora`, "C:x"} {
		r := novaRaiz(t)
		p, sha := gravaPacote(t, pacote(t, reg("modulo.json", manifestoOK), reg("quadro-bin", "x"), reg(nome, "x")))
		_, err := Instalar(r, p, sha, false, Opcoes{})
		require.ErrorIs(t, err, ErrPacoteInvalido, nome)
		assert.Empty(t, fotografia(t, r), nome)
	}
	// nome do módulo e versão do manifesto tentando sair da pasta
	for _, js := range []string{
		`{"contrato":{"min":1},"nome":"..","versao":"1.0.0","binario":"b"}`,
		`{"contrato":{"min":1},"nome":"quadro","versao":"../../1.0.0","binario":"b"}`,
	} {
		r := novaRaiz(t)
		p, sha := gravaPacote(t, pacote(t, reg("modulo.json", js), reg("b", "x")))
		_, err := Instalar(r, p, sha, false, Opcoes{})
		require.Error(t, err)
		assert.Empty(t, fotografia(t, r))
	}
	// raiz relativa é recusada
	_, err := Instalar(Raiz("relativa"), "x", strings.Repeat("a", 64), false, Opcoes{})
	assert.Error(t, err)
}

func TestLinkSimbolicoParaForaRecusado(t *testing.T) {
	// link dentro do pacote
	for _, tipo := range []byte{tar.TypeSymlink, tar.TypeLink} {
		r := novaRaiz(t)
		p, sha := gravaPacote(t, pacote(t,
			reg("modulo.json", manifestoOK), reg("quadro-bin", "x"),
			entrada{nome: "atalho", tipo: tipo, alvo: "/etc/passwd"}))
		_, err := Instalar(r, p, sha, false, Opcoes{})
		require.ErrorIs(t, err, ErrPacoteInvalido)
		assert.Empty(t, fotografia(t, r))
	}
	// pasta do módulo já é link para fora
	r := novaRaiz(t)
	fora := t.TempDir()
	require.NoError(t, os.MkdirAll(string(r), 0o755))
	require.NoError(t, os.Symlink(fora, filepath.Join(string(r), "quadro")))
	p, sha := gravaPacote(t, pacoteOK(t))
	_, err := Instalar(r, p, sha, false, Opcoes{})
	require.Error(t, err)
	entradas, _ := os.ReadDir(fora)
	assert.Empty(t, entradas, "nada pode ser gravado fora da pasta do módulo")
	_, err = Remover(r, "quadro", "", false)
	require.Error(t, err)
}

func TestModuloJaInstaladoRecusado(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	require.NoError(t, Aprovar(r, "quadro", "1.0.0", humano(true)))
	conf, _ := os.ReadFile(r.arquivoConfianca())
	antes := fotografia(t, r)
	// mesmo nome e versão, binário diferente
	p, sha := gravaPacote(t, pacote(t, reg("modulo.json", manifestoOK), reg("quadro-bin", "outro")))
	_, err := Instalar(r, p, sha, false, Opcoes{})
	require.ErrorIs(t, err, ErrJaInstalado)
	depois, _ := os.ReadFile(r.arquivoConfianca())
	assert.Equal(t, conf, depois)
	assert.Equal(t, antes, fotografia(t, r))
}

func TestPacoteIncompletoRecusado(t *testing.T) {
	for nome, dados := range map[string][]byte{
		"sem manifesto":    pacote(t, reg("quadro-bin", "x")),
		"sem binário":      pacote(t, reg("modulo.json", manifestoOK)),
		"binário vazio":    pacote(t, reg("modulo.json", manifestoOK), reg("quadro-bin", "")),
		"arquivo repetido": pacote(t, reg("modulo.json", manifestoOK), reg("quadro-bin", "x"), reg("quadro-bin", "y")),
		"não é tar.gz":     []byte("texto"),
	} {
		r := novaRaiz(t)
		p, sha := gravaPacote(t, dados)
		_, err := Instalar(r, p, sha, false, Opcoes{})
		require.Error(t, err, nome)
		assert.Empty(t, fotografia(t, r), nome)
	}
}

func TestDryRunNaoGravaNada(t *testing.T) {
	r := novaRaiz(t)
	p, sha := gravaPacote(t, pacoteOK(t))
	plano, err := Instalar(r, p, sha, true, Opcoes{})
	require.NoError(t, err)
	assert.Equal(t, "quadro", plano.Manifesto.Nome)
	assert.Equal(t, []string{"modulo.json", "quadro-bin"}, plano.Arquivos)
	assert.Empty(t, fotografia(t, r))

	instalado(t, r)
	antes := fotografia(t, r)
	pastas, err := Remover(r, "quadro", "", true)
	require.NoError(t, err)
	assert.Len(t, pastas, 1)
	assert.Equal(t, antes, fotografia(t, r))
}

func TestRemoverApagaPastaERegistro(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	_, err := Remover(r, "quadro", "1.0.0", false)
	require.NoError(t, err)
	itens, err := Listar(r)
	require.NoError(t, err)
	assert.Empty(t, itens)
	_, err = os.Lstat(filepath.Join(string(r), "quadro"))
	assert.True(t, errors.Is(err, os.ErrNotExist))
	_, err = Verificar(r, "quadro", "1.0.0")
	assert.ErrorIs(t, err, ErrNaoInstalado)
}

func TestRemoverAlgoQueNaoEModuloRecusado(t *testing.T) {
	r := novaRaiz(t)
	// pasta qualquer dentro da raiz, sem registro
	intruso := filepath.Join(string(r), "intruso", "1.0.0")
	require.NoError(t, os.MkdirAll(intruso, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(intruso, "a"), []byte("a"), 0o644))
	for _, nome := range []string{"intruso", "..", "../x", "nao-existe", ""} {
		_, err := Remover(r, nome, "", false)
		require.Error(t, err, nome)
	}
	_, err := os.Stat(filepath.Join(intruso, "a"))
	assert.NoError(t, err)

	instalado(t, r)
	_, err = Remover(r, "quadro", "9.9.9", false)
	require.ErrorIs(t, err, ErrNaoInstalado)
	_, err = Remover(r, "quadro", "../..", false)
	require.Error(t, err)
	itens, _ := Listar(r)
	assert.Len(t, itens, 1)
}

func TestInstalarDeHTTPSPublico(t *testing.T) {
	dados := pacoteOK(t)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		assert.Empty(t, req.Header.Get("Authorization"))
		_, _ = w.Write(dados)
	}))
	defer srv.Close()
	r := novaRaiz(t)
	_, err := Instalar(r, srv.URL+"/m.tar.gz", hashHex(dados), false, Opcoes{Cliente: srv.Client(), PermitirLoopback: true})
	require.NoError(t, err)

	// hash errado pela rede: nada gravado
	r2 := novaRaiz(t)
	_, err = Instalar(r2, srv.URL+"/m.tar.gz", strings.Repeat("1", 64), false, Opcoes{Cliente: srv.Client(), PermitirLoopback: true})
	require.ErrorIs(t, err, ErrHashPacote)
	assert.Empty(t, fotografia(t, r2))
}

func TestInstalarRecusaOrigemNaoHTTPS(t *testing.T) {
	r := novaRaiz(t)
	sha := strings.Repeat("a", 64)
	for _, de := range []string{"http://exemplo.invalid/m.tar.gz", "ftp://x/m", "https://user:senha@exemplo.invalid/m", "file:///etc/passwd"} {
		_, err := Instalar(r, de, sha, false, Opcoes{})
		require.Error(t, err, de)
	}
	assert.Empty(t, fotografia(t, r))
}
