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

// Faixas sempre recusadas além das que o netip já classifica (privado, loopback, link-local,
// multicast e não especificado).
var faixasBloqueadas = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),      // "esta rede"
	netip.MustParsePrefix("100.64.0.0/10"),  // espaço compartilhado de operadora (CGNAT)
	netip.MustParsePrefix("192.0.0.0/24"),   // atribuições do protocolo IETF
	netip.MustParsePrefix("198.18.0.0/15"),  // testes de desempenho
	netip.MustParsePrefix("240.0.0.0/4"),    // reservado, inclui 255.255.255.255
	netip.MustParsePrefix("::/96"),          // IPv4 compatível, inclui ::1 e ::
	netip.MustParsePrefix("64:ff9b:1::/48"), // NAT64 local
}

var (
	nat64       = netip.MustParsePrefix("64:ff9b::/96") // IPv4 nos últimos 4 bytes
	sextoQuatro = netip.MustParsePrefix("2002::/16")    // 6to4: IPv4 nos bytes 2 a 5
)

// destinoBloqueado diz se o IP é privado, loopback, link-local (inclui 169.254.x.x e fe80::/10),
// multicast, não especificado, reservado ou de operadora. IPv4 mapeado em IPv6, NAT64 e 6to4 são
// reduzidos ao IPv4 embutido, que é conferido de novo.
func destinoBloqueado(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() {
		return true
	}
	if ip.Is6() {
		b := ip.As16()
		switch {
		case nat64.Contains(ip):
			if destinoBloqueado(netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]})) {
				return true
			}
		case sextoQuatro.Contains(ip):
			if destinoBloqueado(netip.AddrFrom4([4]byte{b[2], b[3], b[4], b[5]})) {
				return true
			}
		}
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}
	for _, f := range faixasBloqueadas {
		if f.Contains(ip) {
			return true
		}
	}
	return false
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
	t.Dial = nil    //nolint:staticcheck // zera o discador legado do cliente injetado
	t.DialTLS = nil //nolint:staticcheck // zera o discador TLS legado do cliente injetado
	t.DialTLSContext = nil
	t.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return d.DialContext(ctx, network, addr)
	}
	return t
}
