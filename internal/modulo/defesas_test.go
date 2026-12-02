package modulo

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func servidor(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func TestRedirecionamentoParaHTTPRecusado(t *testing.T) {
	dados := pacoteOK(t)
	srv := servidor(t, func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "http://exemplo.invalid/m.tar.gz", http.StatusFound)
	})
	r := novaRaiz(t)
	_, err := Instalar(r, srv.URL+"/m.tar.gz", hashHex(dados), false, Opcoes{Cliente: srv.Client(), PermitirLoopback: true})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "redirecionamento recusado")
	assert.Empty(t, fotografia(t, r))
}

func TestMaisDeCincoRedirecionamentosRecusado(t *testing.T) {
	dados := pacoteOK(t)
	salto := func(limite int) http.HandlerFunc {
		return func(w http.ResponseWriter, req *http.Request) {
			var n int
			_, _ = fmt.Sscanf(req.URL.Path, "/salto/%d", &n)
			if n >= limite {
				_, _ = w.Write(dados)
				return
			}
			http.Redirect(w, req, fmt.Sprintf("/salto/%d", n+1), http.StatusFound)
		}
	}
	longo := servidor(t, salto(8))
	r := novaRaiz(t)
	_, err := Instalar(r, longo.URL+"/salto/0", hashHex(dados), false, Opcoes{Cliente: longo.Client(), PermitirLoopback: true})
	require.Error(t, err)
	assert.Empty(t, fotografia(t, r))

	curto := servidor(t, salto(3))
	_, err = Instalar(novaRaiz(t), curto.URL+"/salto/0", hashHex(dados), false, Opcoes{Cliente: curto.Client(), PermitirLoopback: true})
	require.NoError(t, err)
}

func TestDownloadComRespostaDiferenteDe200Recusado(t *testing.T) {
	srv := servidor(t, func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "nada", http.StatusNotFound) })
	r := novaRaiz(t)
	_, err := Instalar(r, srv.URL+"/m", strings.Repeat("a", 64), false, Opcoes{Cliente: srv.Client(), PermitirLoopback: true})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "resposta 404")
	assert.Empty(t, fotografia(t, r))
}

func TestDownloadMaiorQueOLimiteRecusado(t *testing.T) {
	dados := pacoteOK(t)
	old := maxPacote
	maxPacote = int64(len(dados)) - 1
	t.Cleanup(func() { maxPacote = old })
	srv := servidor(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(dados) })
	r := novaRaiz(t)
	_, err := Instalar(r, srv.URL+"/m", hashHex(dados), false, Opcoes{Cliente: srv.Client(), PermitirLoopback: true})
	require.ErrorIs(t, err, ErrPacoteInvalido)
	assert.Empty(t, fotografia(t, r))
	// arquivo local também respeita o limite
	p, sha := gravaPacote(t, dados)
	_, err = Instalar(r, p, sha, false, Opcoes{})
	require.Error(t, err)
	assert.Empty(t, fotografia(t, r))
}

func TestPacoteComArquivosDemaisRecusado(t *testing.T) {
	es := []entrada{reg("modulo.json", manifestoOK), reg("quadro-bin", "x")}
	for i := 0; i < maxArquivos; i++ {
		es = append(es, reg(fmt.Sprintf("extra-%d", i), "x"))
	}
	r := novaRaiz(t)
	p, sha := gravaPacote(t, pacote(t, es...))
	_, err := Instalar(r, p, sha, false, Opcoes{})
	require.ErrorIs(t, err, ErrPacoteInvalido)
	assert.Empty(t, fotografia(t, r))
}

func TestPacoteComPastasDemaisRecusado(t *testing.T) {
	es := []entrada{reg("modulo.json", manifestoOK), reg("quadro-bin", "x")}
	for i := 0; i <= maxArquivos; i++ {
		es = append(es, entrada{nome: fmt.Sprintf("d%d/", i), tipo: tar.TypeDir})
	}
	r := novaRaiz(t)
	p, sha := gravaPacote(t, pacote(t, es...))
	_, err := Instalar(r, p, sha, false, Opcoes{})
	require.ErrorIs(t, err, ErrPacoteInvalido)
	assert.Empty(t, fotografia(t, r))
}

func TestPacoteQueExcedeOTamanhoExtraidoRecusado(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	// o cabeçalho declara mais que maxExtraido; o corpo nem precisa existir
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "quadro-bin", Typeflag: tar.TypeReg, Mode: 0o644, Size: maxExtraido + 1}))
	require.NoError(t, gz.Close())
	r := novaRaiz(t)
	p, sha := gravaPacote(t, buf.Bytes())
	_, err := Instalar(r, p, sha, false, Opcoes{})
	require.ErrorIs(t, err, ErrPacoteInvalido)
	assert.Contains(t, err.Error(), "conteúdo maior")
	assert.Empty(t, fotografia(t, r))
}

func TestConfiancaComJSONInvalidoNuncaAutoriza(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	require.NoError(t, Aprovar(r, "quadro", "1.0.0", humano(true)))
	require.NoError(t, os.WriteFile(r.arquivoConfianca(), []byte("{ não é json"), 0o600))
	antes := fotografia(t, r)

	_, err := Verificar(r, "quadro", "1.0.0")
	require.Error(t, err)
	err = Aprovar(r, "quadro", "1.0.0", humano(true))
	require.Error(t, err)
	novo := strings.Replace(manifestoOK, `"1.0.0"`, `"2.0.0"`, 1)
	p, sha := gravaPacote(t, pacote(t, reg("modulo.json", novo), reg("quadro-bin", "y")))
	_, err = Instalar(r, p, sha, false, Opcoes{})
	require.Error(t, err)
	_, err = Listar(r)
	require.Error(t, err)
	_, err = Remover(r, "quadro", "", false)
	require.Error(t, err)

	conf, _ := os.ReadFile(r.arquivoConfianca())
	assert.Equal(t, "{ não é json", string(conf))
	assert.Equal(t, antes, fotografia(t, r))
}

func TestClienteSemTimeoutRecebePrazo(t *testing.T) {
	c := clienteComPrazo(&http.Client{})
	assert.Equal(t, prazoBaixar, c.Timeout)
	c = clienteComPrazo(nil)
	assert.Equal(t, prazoBaixar, c.Timeout)
	c = clienteComPrazo(&http.Client{Timeout: time.Second})
	assert.Equal(t, time.Second, c.Timeout)
}

func TestAprovarNaoSobrescreveInstalacaoConcorrente(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	novo := strings.Replace(manifestoOK, `"1.0.0"`, `"1.1.0"`, 1)
	p, sha := gravaPacote(t, pacote(t, reg("modulo.json", novo), reg("quadro-bin", "outro")))
	pd := humano(true)
	pd.Confirmar = func(Resumo) (bool, error) {
		_, err := Instalar(r, p, sha, false, Opcoes{}) // outro processo instala com o menu aberto
		require.NoError(t, err)
		return true, nil
	}
	require.NoError(t, Aprovar(r, "quadro", "1.0.0", pd))
	itens, err := Listar(r)
	require.NoError(t, err)
	require.Len(t, itens, 2)
	assert.True(t, itens[0].Autorizado)
	assert.False(t, itens[1].Autorizado)
}

func TestAprovarRecusaSeEntradaMudouDuranteOMenu(t *testing.T) {
	r := novaRaiz(t)
	instalado(t, r)
	pd := humano(true)
	pd.Confirmar = func(Resumo) (bool, error) {
		_, err := Remover(r, "quadro", "1.0.0", false)
		require.NoError(t, err)
		return true, nil
	}
	require.ErrorIs(t, Aprovar(r, "quadro", "1.0.0", pd), ErrHashDivergente)
	itens, _ := Listar(r)
	assert.Empty(t, itens)
}
