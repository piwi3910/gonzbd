package outbound

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"syscall"

	"github.com/piwi3910/gonzo/internal/netdns"
)

// Guard is the address policy of an outbound HTTP client (GONZBD-224): a request may not reach a
// loopback, private or link-local address unless private targets are allowed. It is enforced where
// the connection is made, so it holds for every redirect and cannot be bypassed by a DNS answer
// that changes between a check and the connection. With an outbound proxy the dial goes to the proxy
// the admin chose, and the target is checked before the request instead.
type Guard struct {
	// Proxy is the outbound proxy of a request (see Proxy.Func); nil, or a nil URL, connects directly.
	Proxy func(*http.Request) (*url.URL, error)
	// AllowPrivate reports whether private targets may be reached (url_fetch_allow_private).
	AllowPrivate func(context.Context) bool
}

func (g Guard) allow(ctx context.Context) bool { return g.AllowPrivate != nil && g.AllowPrivate(ctx) }

// ViaProxy reports whether requests currently go through a proxy.
func (g Guard) ViaProxy() bool {
	if g.Proxy == nil {
		return false
	}
	u, err := g.Proxy(&http.Request{URL: &url.URL{Scheme: "http", Host: "target.invalid"}})
	return err == nil && u != nil
}

// ErrBlocked is what a refusal of a private address wraps.
var ErrBlocked = errors.New("connections to private, loopback and link-local addresses are blocked")

// Blocked is the refusal of a private address.
func Blocked(ip netip.Addr) error {
	return fmt.Errorf("%w (%s); enable url_fetch_allow_private to allow them", ErrBlocked, ip.Unmap())
}

// Control is a net.Dialer ControlContext: it refuses a connection to a private address.
func (g Guard) Control(ctx context.Context, _, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return err
	}
	if !g.ViaProxy() && Private(ip) && !g.allow(ctx) {
		return Blocked(ip)
	}
	return nil
}

// ProxyFor is an http.Transport.Proxy: the outbound proxy for a request whose target passes the
// address policy, nil without a proxy.
func (g Guard) ProxyFor(req *http.Request) (*url.URL, error) {
	if g.Proxy == nil {
		return nil, nil
	}
	pu, err := g.Proxy(req)
	if err != nil || pu == nil {
		return nil, err
	}
	if g.allow(req.Context()) {
		return pu, nil
	}
	host := req.URL.Hostname()
	var ips []netip.Addr
	if ip, err := netip.ParseAddr(host); err == nil {
		ips = []netip.Addr{ip}
	} else if found, err := netdns.LookupNetIP(req.Context(), "ip", host); err == nil {
		ips = found
	}
	for _, ip := range ips {
		if Private(ip) {
			return nil, Blocked(ip)
		}
	}
	return pu, nil
}
