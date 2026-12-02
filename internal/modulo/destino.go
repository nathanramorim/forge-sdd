package modulo

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
)

// ErrDestinoBloqueado é a recusa de conectar num endereço interno (SSRF, SEG-01).
var ErrDestinoBloqueado = errors.New("destino de rede interno recusado (SSRF)")

// nat64 é o prefixo que embute um IPv4 nos últimos 4 bytes.
var nat64 = netip.MustParsePrefix("64:ff9b::/96")

// cgnat é o espaço compartilhado de operadora (100.64.0.0/10), que netip não trata como privado.
var cgnat = netip.MustParsePrefix("100.64.0.0/10")

// destinoBloqueado diz se o IP é privado, loopback, link-local (inclui 169.254.x.x e fe80::/10),
// multicast, não especificado ou compartilhado. IPv4 mapeado em IPv6 e NAT64 são reduzidos ao IPv4.
func destinoBloqueado(ip netip.Addr) bool {
	ip = ip.Unmap()
	if ip.Is6() && nat64.Contains(ip) {
		b := ip.As16()
		ip = netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]})
	}
	return !ip.IsValid() || ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() || ip.IsMulticast() ||
		ip.IsUnspecified() || cgnat.Contains(ip)
}

// controlarDestino roda no connect: recebe o endereço já resolvido que o sistema vai usar, então
// vale também contra DNS rebinding (o nome pode resolver para outro IP a cada consulta, mas a
// conexão só segue se o IP efetivo passa). permitirLoopback é só de teste.
func controlarDestino(permitirLoopback bool) func(network, address string, _ syscall.RawConn) error {
	return func(_, address string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err != nil {
			return fmt.Errorf("%w: %q", ErrDestinoBloqueado, address)
		}
		ip := ap.Addr().Unmap()
		if permitirLoopback && ip.IsLoopback() {
			return nil
		}
		if destinoBloqueado(ip) {
			return fmt.Errorf("%w: %s", ErrDestinoBloqueado, ip)
		}
		return nil
	}
}

// transporteSeguro copia o transporte do cliente injetado (para manter a configuração de TLS dos
// testes), tira proxy e discadores próprios (um proxy resolveria o destino fora da checagem) e
// instala o discador que confere o IP efetivo.
func transporteSeguro(base http.RoundTripper, permitirLoopback bool) http.RoundTripper {
	var t *http.Transport
	if bt, ok := base.(*http.Transport); ok && bt != nil {
		t = bt.Clone()
	} else {
		t = http.DefaultTransport.(*http.Transport).Clone()
	}
	d := &net.Dialer{Control: controlarDestino(permitirLoopback)}
	t.Proxy = nil
	t.Dial = nil //nolint:staticcheck // zera o discador legado do cliente injetado
	t.DialTLS = nil
	t.DialTLSContext = nil
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return d.DialContext(ctx, network, addr)
	}
	return t
}
