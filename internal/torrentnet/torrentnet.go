// Package torrentnet decides where the torrent client may send traffic (GONZBD-230, GONZBD-ADR-19):
// directly, bound to a network interface (a VPN), or through a SOCKS5 proxy. It knows nothing of the
// torrent library. It answers one question, "is the configured path usable now, and what is its
// address?", and torrentdl turns the answer into sockets. When the answer is "down" the torrent
// client does not run: that is the kill switch.
package torrentnet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/nntp"
)

// Mode is how torrent traffic leaves the machine.
type Mode string

// The modes. Direct is the default and the behaviour before GONZBD-230: the default route, which
// exposes the address of this machine to peers and trackers.
const (
	Direct    Mode = "direct"
	Interface Mode = "interface"
	SOCKS5    Mode = "socks5"
)

// Valid reports whether m is one of the modes.
func (m Mode) Valid() bool { return m == Direct || m == Interface || m == SOCKS5 }

// Config is what the user chose.
type Config struct {
	Mode Mode
	// Interface is the name of the network interface of Mode Interface (for example a WireGuard or
	// OpenVPN device).
	Interface string
	// Proxy is the SOCKS5 address of Mode SOCKS5: socks5://[user:password@]host:port. It carries the
	// credentials, so it is a secret.
	Proxy string
}

// Route is where the client may reach the network from while the path is up.
type Route struct {
	Mode Mode
	// Iface is the interface of Mode Interface.
	Iface string
	// IPv4 and IPv6 are the addresses of that interface the sockets bind to; nil when it has none of
	// that family, which then is not used at all.
	IPv4, IPv6 net.IP
	// Proxy is the SOCKS5 proxy of Mode SOCKS5.
	Proxy *url.URL
}

// Key identifies the route: a different key means the client must be made again.
func (r Route) Key() string {
	k := string(r.Mode) + "|" + r.Iface + "|" + r.IPv4.String() + "|" + r.IPv6.String()
	if r.Proxy != nil {
		k += "|" + r.Proxy.String()
	}
	return k
}

// Label describes the route without any credential.
func (r Route) Label() string {
	switch r.Mode {
	case Interface:
		var a []string
		for _, ip := range []net.IP{r.IPv4, r.IPv6} {
			if ip != nil {
				a = append(a, ip.String())
			}
		}
		return "interface " + r.Iface + " (" + strings.Join(a, ", ") + ")"
	case SOCKS5:
		if r.Proxy == nil {
			return "SOCKS5 proxy"
		}
		return "SOCKS5 proxy " + net.JoinHostPort(r.Proxy.Hostname(), portOr(r.Proxy.Port(), "1080"))
	}
	return "default route"
}

func portOr(p, def string) string {
	if p == "" {
		return def
	}
	return p
}

// DownError says the configured path is not usable. Reason is for people and never holds a
// credential.
type DownError struct {
	// Mode is the configured mode the path is down in.
	Mode   Mode
	Reason string
	// Code says why in a word a client can translate (the Code constants), and Params holds what it
	// names (the interface); Reason is the English wording of the same.
	Code   string
	Params map[string]any
}

// Codes of a DownError (GONZBD-327).
const (
	CodeUnknownMode          = "unknown_mode"
	CodeNoInterface          = "no_interface"
	CodeInterfacesUnreadable = "interfaces_unreadable"
	CodeInterfaceDown        = "interface_down"
	CodeInterfaceNoAddress   = "interface_no_address"
	CodeInterfaceMissing     = "interface_missing"
	CodeNoProxy              = "no_proxy"
	CodeProxyInvalid         = "proxy_invalid"
	CodeProxyUnreachable     = "proxy_unreachable"
)

func (e *DownError) Error() string { return e.Reason }

// IsDown reports whether err says the path is down.
func IsDown(err error) bool {
	var d *DownError
	return errors.As(err, &d)
}

// Path answers whether the configured path is usable now.
type Path interface {
	// Resolve returns the route, or a *DownError when the path is down. It must be cheap enough to run
	// every few seconds and must not block for more than a few seconds.
	Resolve(ctx context.Context) (Route, error)
}

// Iface is one network interface as the lookup reports it.
type Iface struct {
	Name string
	Up   bool
	// Addrs are the addresses assigned to it.
	Addrs []net.IP
}

// SystemInterfaces lists the interfaces of this machine (the container's, when Gonzo runs in one).
func SystemInterfaces() ([]Iface, error) {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	out := make([]Iface, 0, len(ifs))
	for _, i := range ifs {
		it := Iface{Name: i.Name, Up: i.Flags&net.FlagUp != 0}
		addrs, err := i.Addrs()
		if err != nil {
			addrs = nil // an interface that vanished while we looked reports no address
		}
		for _, a := range addrs {
			switch v := a.(type) {
			case *net.IPNet:
				it.Addrs = append(it.Addrs, v.IP)
			case *net.IPAddr:
				it.Addrs = append(it.Addrs, v.IP)
			}
		}
		out = append(out, it)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out, nil
}

// Resolver is the Path of a Config. The zero value is not usable; set Config.
type Resolver struct {
	// Config returns the current configuration; it is read on every call.
	Config func() Config
	// Interfaces looks the interfaces up; nil is SystemInterfaces. Tests replace it.
	Interfaces func() ([]Iface, error)
	// Probe checks the SOCKS5 proxy; nil is ProbeSOCKS5. Tests replace it.
	Probe func(ctx context.Context, proxy *url.URL) error
	// ProbeEvery is how long a result of the probe is reused (default 5 seconds): the proxy is not asked
	// more often than that, however often Resolve is called.
	ProbeEvery time.Duration

	mu    sync.Mutex
	probe struct {
		key string
		at  time.Time
		err error
	}
}

// Resolve implements Path.
func (r *Resolver) Resolve(ctx context.Context) (Route, error) {
	c := r.Config()
	var rt Route
	var err error
	switch c.Mode {
	case "", Direct:
		return Route{Mode: Direct}, nil
	case Interface:
		rt, err = r.resolveInterface(c)
	case SOCKS5:
		rt, err = r.resolveProxy(ctx, c)
	default:
		err = &DownError{Code: CodeUnknownMode, Reason: fmt.Sprintf("unknown network mode %q", string(c.Mode))}
	}
	var de *DownError
	if errors.As(err, &de) {
		de.Mode = c.Mode
	}
	return rt, err
}

func (r *Resolver) resolveInterface(c Config) (Route, error) {
	name := strings.TrimSpace(c.Interface)
	if name == "" {
		return Route{}, &DownError{Code: CodeNoInterface, Reason: "no network interface is chosen"}
	}
	lookup := r.Interfaces
	if lookup == nil {
		lookup = SystemInterfaces
	}
	ifs, err := lookup()
	if err != nil {
		return Route{}, &DownError{Code: CodeInterfacesUnreadable, Reason: "the network interfaces cannot be listed: " + err.Error()}
	}
	for _, i := range ifs {
		if i.Name != name {
			continue
		}
		if !i.Up {
			return Route{}, &DownError{Code: CodeInterfaceDown, Params: map[string]any{"interface": name}, Reason: "interface " + name + " is down"}
		}
		rt := Route{Mode: Interface, Iface: name}
		for _, ip := range i.Addrs {
			switch {
			case !ip.IsGlobalUnicast() && !ip.IsLoopback():
				// link-local, multicast and unspecified addresses are not a place to send from
			case ip.To4() != nil:
				if rt.IPv4 == nil {
					rt.IPv4 = ip.To4()
				}
			case rt.IPv6 == nil:
				rt.IPv6 = ip
			}
		}
		if rt.IPv4 == nil && rt.IPv6 == nil {
			return Route{}, &DownError{Code: CodeInterfaceNoAddress, Params: map[string]any{"interface": name}, Reason: "interface " + name + " has no address"}
		}
		return rt, nil
	}
	return Route{}, &DownError{Code: CodeInterfaceMissing, Params: map[string]any{"interface": name}, Reason: "interface " + name + " does not exist"}
}

func (r *Resolver) resolveProxy(ctx context.Context, c Config) (Route, error) {
	if strings.TrimSpace(c.Proxy) == "" {
		return Route{}, &DownError{Code: CodeNoProxy, Reason: "no SOCKS5 proxy is set"}
	}
	u, err := nntp.ParseProxy(strings.TrimSpace(c.Proxy))
	if err != nil {
		return Route{}, &DownError{Code: CodeProxyInvalid, Reason: "the SOCKS5 proxy address is invalid: " + err.Error()}
	}
	every := r.ProbeEvery
	if every <= 0 {
		every = 5 * time.Second
	}
	probe := r.Probe
	if probe == nil {
		probe = ProbeSOCKS5
	}
	key := u.String()
	r.mu.Lock()
	if r.probe.key == key && !r.probe.at.IsZero() && time.Since(r.probe.at) < every {
		perr := r.probe.err
		r.mu.Unlock()
		return routeOrDown(u, perr)
	}
	r.mu.Unlock()
	perr := probe(ctx, u)
	r.mu.Lock()
	r.probe.key, r.probe.at, r.probe.err = key, time.Now(), perr
	r.mu.Unlock()
	return routeOrDown(u, perr)
}

func routeOrDown(u *url.URL, perr error) (Route, error) {
	rt := Route{Mode: SOCKS5, Proxy: u}
	if perr != nil {
		return Route{}, &DownError{Code: CodeProxyUnreachable, Reason: "the " + rt.Label() + " does not answer: " + perr.Error()}
	}
	return rt, nil
}
