package nntp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"time"

	"github.com/piwi3910/gonzo/internal/netdns"
)

// ConnInfo says how a connection was made, for connection tests.
type ConnInfo struct {
	// Family is "IPv4", "IPv6" or "" when it is not known (through a proxy
	// that did not report the address it used).
	Family string
	// Remote is the address of the server when known.
	Remote string
	// Proxy is the proxy address without credentials, "" for a direct connection.
	Proxy string
}

// ParseProxy checks a SOCKS5 proxy address, socks5://[user:password@]host:port
// (socks5h is accepted and means the same: the name is resolved by the proxy).
// "" means no proxy and returns nil.
func ParseProxy(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("not a valid address")
	}
	if u.Scheme != "socks5" && u.Scheme != "socks5h" {
		return nil, errors.New("use a socks5:// address, for example socks5://proxy.lan:1080")
	}
	if u.Hostname() == "" {
		return nil, errors.New("the address has no host")
	}
	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("the address must be socks5://[user:password@]host:port without a path")
	}
	if p := u.Port(); p != "" {
		if n, err := strconv.Atoi(p); err != nil || n < 1 || n > 65535 {
			return nil, errors.New("the proxy port must be between 1 and 65535")
		}
	}
	return u, nil
}

// proxyLabel is the proxy address without credentials.
func proxyLabel(u *url.URL) string {
	return "socks5://" + net.JoinHostPort(u.Hostname(), portOr(u.Port(), "1080"))
}

func portOr(p, def string) string {
	if p == "" {
		return def
	}
	return p
}

// ProxyError is a failure to reach the server through the SOCKS5 proxy: the
// proxy was unreachable, refused our login or could not open the connection.
type ProxyError struct {
	Proxy string // the proxy address without credentials
	Err   error
}

func (e *ProxyError) Error() string { return "socks5 proxy " + e.Proxy + ": " + e.Err.Error() }
func (e *ProxyError) Unwrap() error { return e.Err }

// SOCKS5 reply codes (RFC 1928 section 6).
var socksReplies = map[byte]string{
	1: "general SOCKS server failure",
	2: "connection not allowed by ruleset",
	3: "network unreachable",
	4: "host unreachable",
	5: "connection refused",
	6: "TTL expired",
	7: "command not supported",
	8: "address type not supported",
}

// dialSOCKS5 connects to the proxy and asks it to open a connection to
// host:port (RFC 1928 CONNECT, with RFC 1929 user/password when the address
// carries credentials). host may be a name, which the proxy resolves, or an
// IP literal. It returns the tunnel and the address the proxy reports it
// bound to for the target connection (invalid when unspecified).
func dialSOCKS5(ctx context.Context, d *net.Dialer, proxy *url.URL, host string, port int) (net.Conn, netip.Addr, error) {
	paddr := net.JoinHostPort(proxy.Hostname(), portOr(proxy.Port(), "1080"))
	nc, err := netdns.Dial(d)(ctx, "tcp", paddr)
	if err != nil {
		return nil, netip.Addr{}, &ProxyError{Proxy: proxyLabel(proxy), Err: err}
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = nc.SetDeadline(dl)
	}
	stop := context.AfterFunc(ctx, func() { _ = nc.SetDeadline(time.Unix(1, 0)) })
	defer stop()
	bnd, err := socksHandshake(nc, proxy, host, port)
	if err != nil {
		_ = nc.Close()
		if cerr := ctx.Err(); cerr != nil {
			return nil, netip.Addr{}, cerr
		}
		return nil, netip.Addr{}, &ProxyError{Proxy: proxyLabel(proxy), Err: err}
	}
	_ = nc.SetDeadline(time.Time{})
	return nc, bnd, nil
}

func socksHandshake(nc net.Conn, proxy *url.URL, host string, port int) (netip.Addr, error) {
	user := proxy.User
	methods := []byte{0x00}
	if user != nil {
		methods = []byte{0x00, 0x02}
	}
	hello := append([]byte{5, byte(len(methods))}, methods...) //nolint:gosec // 1 or 2 methods
	if _, err := nc.Write(hello); err != nil {
		return netip.Addr{}, err
	}
	var sel [2]byte
	if _, err := io.ReadFull(nc, sel[:]); err != nil {
		return netip.Addr{}, err
	}
	if sel[0] != 5 {
		return netip.Addr{}, errors.New("the proxy does not speak SOCKS5")
	}
	switch sel[1] {
	case 0x00:
	case 0x02:
		if err := socksLogin(nc, user); err != nil {
			return netip.Addr{}, err
		}
	case 0xff:
		return netip.Addr{}, errors.New("the proxy accepts none of our login methods")
	default:
		return netip.Addr{}, fmt.Errorf("the proxy chose an unsupported login method %d", sel[1])
	}
	req := []byte{5, 1, 0}
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		if ip.Is4() {
			a := ip.As4()
			req = append(append(req, 1), a[:]...)
		} else {
			a := ip.As16()
			req = append(append(req, 4), a[:]...)
		}
	} else {
		if len(host) > 255 {
			return netip.Addr{}, errors.New("the host name is too long")
		}
		req = append(append(req, 3, byte(len(host))), host...) //nolint:gosec // checked <= 255
	}
	req = append(req, byte(port>>8), byte(port)) //nolint:gosec // port validated 1-65535
	if _, err := nc.Write(req); err != nil {
		return netip.Addr{}, err
	}
	return socksReply(nc, host)
}

// socksLogin is the RFC 1929 username/password exchange.
func socksLogin(nc net.Conn, user *url.Userinfo) error {
	if user == nil {
		return errors.New("the proxy asks for a username and password")
	}
	pw, _ := user.Password()
	name := user.Username()
	if len(name) > 255 || len(pw) > 255 {
		return errors.New("the proxy username or password is longer than 255 bytes")
	}
	msg := append([]byte{1, byte(len(name))}, name...) //nolint:gosec // checked <= 255
	msg = append(msg, byte(len(pw)))                   //nolint:gosec // checked <= 255
	msg = append(msg, pw...)
	if _, err := nc.Write(msg); err != nil {
		return err
	}
	var st [2]byte
	if _, err := io.ReadFull(nc, st[:]); err != nil {
		return err
	}
	if st[1] != 0 {
		return errors.New("the proxy rejected the username or password")
	}
	return nil
}

func socksReply(nc net.Conn, host string) (netip.Addr, error) {
	var hd [4]byte
	if _, err := io.ReadFull(nc, hd[:]); err != nil {
		return netip.Addr{}, err
	}
	if hd[0] != 5 {
		return netip.Addr{}, errors.New("the proxy does not speak SOCKS5")
	}
	if hd[1] != 0 {
		if m, ok := socksReplies[hd[1]]; ok {
			return netip.Addr{}, fmt.Errorf("the proxy could not connect to %s: %s", host, m)
		}
		return netip.Addr{}, fmt.Errorf("the proxy could not connect to %s (reply %d)", host, hd[1])
	}
	var bnd netip.Addr
	switch hd[3] {
	case 1:
		var a [4]byte
		if _, err := io.ReadFull(nc, a[:]); err != nil {
			return netip.Addr{}, err
		}
		bnd = netip.AddrFrom4(a)
	case 4:
		var a [16]byte
		if _, err := io.ReadFull(nc, a[:]); err != nil {
			return netip.Addr{}, err
		}
		bnd = netip.AddrFrom16(a)
	case 3:
		var l [1]byte
		if _, err := io.ReadFull(nc, l[:]); err != nil {
			return netip.Addr{}, err
		}
		if _, err := io.CopyN(io.Discard, nc, int64(l[0])); err != nil {
			return netip.Addr{}, err
		}
	default:
		return netip.Addr{}, errors.New("the proxy sent an unknown address type")
	}
	if _, err := io.CopyN(io.Discard, nc, 2); err != nil {
		return netip.Addr{}, err
	}
	if bnd.IsUnspecified() {
		bnd = netip.Addr{}
	}
	return bnd, nil
}

func familyOf(a netip.Addr) string {
	a = a.Unmap()
	switch {
	case !a.IsValid():
		return ""
	case a.Is4():
		return "IPv4"
	default:
		return "IPv6"
	}
}

// dialTransport opens the TCP connection to the server, directly or through
// the SOCKS5 proxy, honouring the address family.
func dialTransport(ctx context.Context, c Config) (net.Conn, ConnInfo, error) {
	d := &net.Dialer{Control: c.control()} // the socket Gonzo opens: the server's, or the proxy's
	port := strconv.Itoa(c.Port)
	network := "tcp"
	switch c.IPVersion {
	case 4:
		network = "tcp4"
	case 6:
		network = "tcp6"
	}
	proxy, err := ParseProxy(c.Proxy)
	if err != nil {
		return nil, ConnInfo{}, fmt.Errorf("nntp: proxy: %w", err)
	}
	if proxy == nil {
		nc, err := netdns.Dial(d)(ctx, network, net.JoinHostPort(c.Host, port))
		if err != nil {
			return nil, ConnInfo{}, err
		}
		info := ConnInfo{}
		if ta, ok := nc.RemoteAddr().(*net.TCPAddr); ok {
			if a, ok := netip.AddrFromSlice(ta.IP); ok {
				info.Family, info.Remote = familyOf(a), a.Unmap().String()
			}
		}
		return nc, info, nil
	}
	info := ConnInfo{Proxy: proxyLabel(proxy)}
	target := c.Host
	if c.IPVersion != 0 {
		// The proxy cannot be told which family to use, so resolve the name
		// here and hand it an address of the wanted family.
		ips, err := netdns.LookupNetIP(ctx, "ip"+strconv.Itoa(c.IPVersion), c.Host)
		if err != nil {
			return nil, info, err
		}
		if len(ips) == 0 {
			return nil, info, &net.DNSError{Err: "no address of this family", Name: c.Host, IsNotFound: true}
		}
		target = ips[0].Unmap().String()
		info.Family, info.Remote = familyOf(ips[0]), target
	}
	nc, bnd, err := dialSOCKS5(ctx, d, proxy, target, c.Port)
	if err != nil {
		return nil, info, err
	}
	if info.Family == "" {
		info.Family = familyOf(bnd)
	}
	return nc, info, nil
}
