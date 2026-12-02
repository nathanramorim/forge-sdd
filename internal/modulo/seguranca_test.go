package modulo

import (
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDestinoInternoBloqueado(t *testing.T) {
	bloqueados := []string{
		"127.0.0.1", "127.8.9.10", "::1", "10.0.0.1", "172.16.5.4", "192.168.1.1",
		"169.254.169.254", "169.254.0.1", "fc00::1", "fd12:3456::1", "fe80::1", "fe80::abcd",
		"::ffff:127.0.0.1", "::ffff:10.0.0.1", "::ffff:169.254.169.254", "::ffff:192.168.0.1",
		"0.0.0.0", "::", "224.0.0.1", "ff02::1", "100.64.0.1", "64:ff9b::7f00:1", "64:ff9b::a9fe:a9fe",
	}
	for _, s := range bloqueados {
		assert.True(t, destinoBloqueado(netip.MustParseAddr(s)), s)
	}
	for _, s := range []string{"140.82.112.3", "8.8.8.8", "2606:4700:4700::1111", "::ffff:8.8.8.8"} {
		assert.False(t, destinoBloqueado(netip.MustParseAddr(s)), s)
	}
}

func TestControleDoDialRecusaEnderecoEfetivo(t *testing.T) {
	// O controle vê o IP já resolvido: um nome público que resolve para endereço interno (DNS
	// rebinding) chega aqui como o IP interno e é recusado, sem depender do nome do host.
	ctl := controlarDestino(false)
	for _, addr := range []string{"127.0.0.1:443", "[::1]:443", "169.254.169.254:80", "10.1.2.3:443", "[fe80::1]:443", "[fc00::1]:443", "[::ffff:10.0.0.1]:443"} {
		err := ctl("tcp", addr, nil)
		require.ErrorIs(t, err, ErrDestinoBloqueado, addr)
	}
	require.ErrorIs(t, ctl("tcp", "sem-porta", nil), ErrDestinoBloqueado)
	require.NoError(t, ctl("tcp", "140.82.112.3:443", nil))
	// Loopback só entra pela injeção de teste, e só loopback.
	liberado := controlarDestino(true)
	require.NoError(t, liberado("tcp", "127.0.0.1:1", nil))
	require.NoError(t, liberado("tcp", "[::1]:1", nil))
	require.ErrorIs(t, liberado("tcp", "169.254.169.254:80", nil), ErrDestinoBloqueado)
	require.ErrorIs(t, liberado("tcp", "10.0.0.1:80", nil), ErrDestinoBloqueado)
}

func TestInstalarRecusaServidorLocalSemInjecao(t *testing.T) {
	chamado := false
	srv := servidor(t, func(w http.ResponseWriter, _ *http.Request) { chamado = true })
	r := novaRaiz(t)
	_, err := Instalar(r, srv.URL+"/m.tar.gz", strings.Repeat("a", 64), false, Opcoes{Cliente: srv.Client()})
	require.ErrorIs(t, err, ErrDestinoBloqueado)
	assert.False(t, chamado, "nenhuma requisição chega ao servidor interno")
	assert.NoDirExists(t, string(r))
}

func TestInstalarRecusaNomeQueResolveParaLoopback(t *testing.T) {
	// "localhost" é um nome, não um literal: a recusa vem do IP efetivo no Dial.
	srv := servidor(t, func(http.ResponseWriter, *http.Request) {})
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	_, err = Instalar(novaRaiz(t), "https://localhost:"+u.Port()+"/m", strings.Repeat("a", 64), false, Opcoes{Cliente: srv.Client()})
	require.ErrorIs(t, err, ErrDestinoBloqueado)
}

func TestInstalarRecusaLiteraisInternos(t *testing.T) {
	for _, alvo := range []string{"169.254.169.254", "[::1]", "[fc00::1]", "[fe80::1]", "[::ffff:10.0.0.1]", "10.0.0.1", "192.168.0.10"} {
		_, err := Instalar(novaRaiz(t), "https://"+alvo+":9/m", strings.Repeat("a", 64), false, Opcoes{})
		require.ErrorIs(t, err, ErrDestinoBloqueado, alvo)
	}
}

func TestRedirecionamentoParaDestinoInternoRecusado(t *testing.T) {
	// Servidor "externo" (loopback liberado só para o teste) que redireciona para um IP interno.
	srv := servidor(t, func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "https://169.254.169.254/latest/meta-data", http.StatusFound)
	})
	_, err := Instalar(novaRaiz(t), srv.URL+"/m", strings.Repeat("a", 64), false, Opcoes{Cliente: srv.Client(), PermitirLoopback: true})
	require.ErrorIs(t, err, ErrDestinoBloqueado)
}

func TestNomesReservadosDoWindowsRecusados(t *testing.T) {
	reservados := []string{"con", "nul", "aux", "prn", "com1", "com9", "lpt1", "lpt9", "CON", "Nul", "COM1", "LPT9"}
	for _, n := range reservados {
		assert.False(t, binarioValido.MatchString(n), n)
		assert.False(t, binarioValido.MatchString(n+".exe"), n+".exe")
		assert.False(t, binarioValido.MatchString(n+".tar.gz"), n+".tar.gz")
		if n == strings.ToLower(n) {
			assert.False(t, nomeValido.MatchString(n), n)
		}
	}
	assert.False(t, binarioValido.MatchString("quadro."), "ponto final some no Windows")
	for _, n := range []string{"console", "com10", "lpt0", "com", "auxiliar", "nulo"} {
		assert.True(t, binarioValido.MatchString(n), n)
		assert.True(t, nomeValido.MatchString(n), n)
	}

	for _, nome := range []string{"con", "nul", "aux", "prn", "com1", "lpt1"} {
		_, err := ParseManifesto([]byte(`{"contrato":{"min":1},"nome":"` + nome + `","versao":"1.0.0","binario":"b"}`))
		require.ErrorIs(t, err, ErrManifesto, nome)
	}
	for _, bin := range []string{"con", "NUL.exe", "aux.txt", "COM3", "lpt2.bin"} {
		_, err := ParseManifesto([]byte(`{"contrato":{"min":1},"nome":"quadro","versao":"1.0.0","binario":"` + bin + `"}`))
		require.ErrorIs(t, err, ErrManifesto, bin)
	}
}

func TestBinarioComNomeDoManifestoNaCaixaDiferenteRecusado(t *testing.T) {
	for _, bin := range []string{"MODULO.JSON", "Modulo.json", "modulo.JSON"} {
		_, err := ParseManifesto([]byte(`{"contrato":{"min":1},"nome":"quadro","versao":"1.0.0","binario":"` + bin + `"}`))
		require.ErrorIs(t, err, ErrManifesto, bin)
	}
}

func TestPacoteComNomesQueSoDiferemNaCaixaRecusado(t *testing.T) {
	r := novaRaiz(t)
	dados := pacote(t, reg("modulo.json", manifestoOK), reg("quadro-bin", "x"), reg("Quadro-Bin", "y"))
	p, sha := gravaPacote(t, dados)
	_, err := Instalar(r, p, sha, false, Opcoes{})
	require.ErrorIs(t, err, ErrPacoteInvalido)
	assert.NoDirExists(t, string(r))

	dados = pacote(t, reg("modulo.json", manifestoOK), reg("MODULO.JSON", "{}"), reg("quadro-bin", "x"))
	p, sha = gravaPacote(t, dados)
	_, err = Instalar(novaRaiz(t), p, sha, false, Opcoes{})
	require.ErrorIs(t, err, ErrPacoteInvalido)
}
