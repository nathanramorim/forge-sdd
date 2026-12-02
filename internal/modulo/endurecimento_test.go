package modulo

import (
	"net/netip"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFaixasReservadasBloqueadas(t *testing.T) {
	porFaixa := map[string][]string{
		"0.0.0.0/8":      {"0.0.0.0", "0.1.2.3"},
		"240.0.0.0/4":    {"240.0.0.1", "255.255.255.254", "255.255.255.255"},
		"198.18.0.0/15":  {"198.18.0.1", "198.19.255.254"},
		"192.0.0.0/24":   {"192.0.0.1", "192.0.0.170"},
		"::/96":          {"::2", "::7f00:1", "::a00:1"},
		"2002::/16 6to4": {"2002:7f00:1::1", "2002:0a00:0001::", "2002:a9fe:a9fe::1", "2002:c0a8:1::1"},
		"64:ff9b:1::/48": {"64:ff9b:1::1", "64:ff9b:1:0:0:0:808:808"},
	}
	for faixa, ips := range porFaixa {
		for _, s := range ips {
			assert.True(t, destinoBloqueado(netip.MustParseAddr(s)), faixa+" "+s)
		}
	}
	for _, s := range []string{"2002:0808:0808::1", "198.20.0.1", "192.0.1.1", "8.8.4.4", "223.255.255.254"} {
		assert.False(t, destinoBloqueado(netip.MustParseAddr(s)), s)
	}
}

func TestForgeEsperaOModuloEIgnoraCtrlC(t *testing.T) {
	r, a := falsoAutorizado(t)
	sinais := make(chan os.Signal, 4)
	e, _ := execFalso(t, nil, 0)
	e.Sinais = sinais
	consumidos := false
	e.Rodar = func(*exec.Cmd) error {
		sinais <- os.Interrupt
		sinais <- syscall.SIGTERM
		// Só volta quando o forge drenou os sinais (ignorou), como se o módulo ainda limpasse.
		for i := 0; i < 200 && len(sinais) > 0; i++ {
			time.Sleep(10 * time.Millisecond)
		}
		consumidos = len(sinais) == 0
		return nil
	}
	codigo, err := Executar(r, a, e)
	require.NoError(t, err)
	assert.Equal(t, 0, codigo)
	assert.True(t, consumidos, "os sinais são consumidos pelo forge enquanto o módulo roda")
}

func TestResumoAvisaQuandoRecebeGHToken(t *testing.T) {
	for permissoes, esperado := range map[string]bool{"env:GH_TOKEN": true, "GH_TOKEN": true, "rede": false} {
		r := novaRaiz(t)
		man := strings.Replace(manifestoOK, `"rede: api.github.com"`, `"`+permissoes+`"`, 1)
		p, sha := gravaPacote(t, pacote(t, reg("modulo.json", man), reg("quadro-bin", "x")))
		_, err := Instalar(r, p, sha, false, Opcoes{})
		require.NoError(t, err)
		var visto Resumo
		require.NoError(t, Aprovar(r, "quadro", "1.0.0", Pedido{RevisaoHumana: "com-humano", Terminal: true,
			Confirmar: func(rs Resumo) (bool, error) { visto = rs; return true, nil }}))
		assert.Equal(t, esperado, visto.RecebeGHToken, permissoes)
	}
}

func TestHashPorStreamRecusaLinkEGrande(t *testing.T) {
	d := t.TempDir()
	arq := d + "/a"
	require.NoError(t, os.WriteFile(arq, []byte("abc"), 0o644))
	h, err := hashRegular(arq, 10)
	require.NoError(t, err)
	assert.Equal(t, hashHex([]byte("abc")), h)
	_, err = hashRegular(arq, 2)
	require.Error(t, err)
	require.NoError(t, os.Symlink(arq, d+"/l"))
	_, err = hashRegular(d+"/l", 10)
	require.ErrorIs(t, err, ErrArquivoInseguro)
}

func TestArquivoQueCresceDuranteOHashRecusado(t *testing.T) {
	// O Lstat viu um arquivo pequeno, mas o leitor entrega mais bytes que o limite.
	_, err := hashLeitor(strings.NewReader(strings.Repeat("x", 11)), 10)
	require.Error(t, err)
	h, err := hashLeitor(strings.NewReader(strings.Repeat("x", 10)), 10)
	require.NoError(t, err)
	assert.Equal(t, hashHex([]byte(strings.Repeat("x", 10))), h)
}
