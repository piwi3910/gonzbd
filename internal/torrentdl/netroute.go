package torrentdl

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/anacrolix/dht/v2"
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/dialer"
	"golang.org/x/net/proxy"

	"github.com/piwi3910/gonzbd/internal/torrentnet"
)

type dialFunc = func(ctx context.Context, network, addr string) (net.Conn, error)

func itoa(n int) string { return strconv.Itoa(n) }

func isAddrInUse(err error) bool { return errors.Is(err, syscall.EADDRINUSE) }

// route sets what each route lets the library open (GONZBD-230).
//
// Direct: the library's defaults, as before: every address, the system dialer, the outbound proxy for
// HTTP trackers. UPnP and NAT-PMP only when switched on.
//
// Interface: every socket is bound to an address of the interface. The listeners (TCP, and uTP with
// the DHT on it) listen on it; outgoing peer connections are dialed from it, over TCP by dialers of
// our own (the library's TCP dialer does not bind to the listening address) and over uTP by the
// listeners; HTTP trackers are dialed from it, and UDP trackers use a socket bound to it. A family the
// interface has no address for is not used at all. No port mapping: the library would send it out of
// the default route.
//
// SOCKS5: nothing listens. Peer connections go through the proxy, and so do the requests to HTTP
// trackers. The DHT, uTP and UDP trackers are off: SOCKS5 CONNECT carries TCP only, and nothing can
// come in through it.
func (d *Downloader) route(cfg *torrent.ClientConfig, rt torrentnet.Route) {
	switch rt.Mode {
	case torrentnet.Interface:
		d.routeInterface(cfg, rt)
	case torrentnet.SOCKS5:
		d.routeSOCKS5(cfg, rt)
	default:
		if h := d.o.Network.ListenHost; h != nil {
			cfg.ListenHost = h
		}
		cfg.NoDefaultPortForwarding = !d.mapping(rt)
		cfg.TrackerDialContext = d.dialer(nil)
		cfg.HTTPDialContext = cfg.TrackerDialContext
	}
}

// ipFor is the bound address for a network name of the library ("tcp4", "udp6", "udp", ...).
func ipFor(rt torrentnet.Route, network string) net.IP {
	switch {
	case strings.HasSuffix(network, "4"):
		return rt.IPv4
	case strings.HasSuffix(network, "6"):
		return rt.IPv6
	}
	if rt.IPv4 != nil {
		return rt.IPv4
	}
	return rt.IPv6
}

func localAddr(network string, ip net.IP) net.Addr {
	if strings.HasPrefix(network, "udp") {
		return &net.UDPAddr{IP: ip}
	}
	return &net.TCPAddr{IP: ip}
}

// dialer returns the dial function of the tracker connections: under the address policy, and from the
// interface's address when rt is set. Names are looked up from that address, too.
func (d *Downloader) dialer(rt *torrentnet.Route) dialFunc {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		nd := &net.Dialer{Timeout: 20 * time.Second, ControlContext: d.o.Network.Control}
		if rt != nil {
			ip := ipFor(*rt, "tcp")
			if ip == nil {
				return nil, errors.New("the interface has no address")
			}
			nd.LocalAddr = localAddr(network, ip)
			nd.Resolver = boundResolver(*rt)
		}
		return nd.DialContext(ctx, network, addr)
	}
}

// boundResolver looks names up with queries sent from the interface's address.
func boundResolver(rt torrentnet.Route) *net.Resolver {
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
		nd := &net.Dialer{Timeout: 5 * time.Second}
		if ip := ipFor(rt, network); ip != nil {
			nd.LocalAddr = localAddr(network, ip)
		}
		return nd.DialContext(ctx, network, addr)
	}}
}

func (d *Downloader) routeInterface(cfg *torrent.ClientConfig, rt torrentnet.Route) {
	cfg.NoDefaultPortForwarding = true
	cfg.DisableIPv4 = rt.IPv4 == nil
	cfg.DisableIPv6 = rt.IPv6 == nil
	cfg.ListenHost = func(network string) string {
		if ip := ipFor(rt, network); ip != nil {
			return ip.String()
		}
		return "" // that family is disabled above; the library is never told "every address"
	}
	cfg.DialForPeerConns = false // the library's own dialers are not bound; d.after adds bound ones
	cfg.TrackerListenPacket = func(network, _ string) (net.PacketConn, error) {
		ip := ipFor(rt, network)
		if ip == nil {
			return nil, errors.New("the interface has no address for " + network)
		}
		return net.ListenPacket(network, net.JoinHostPort(ip.String(), "0"))
	}
	cfg.TrackerDialContext = d.dialer(&rt)
	cfg.HTTPDialContext = cfg.TrackerDialContext
	res := boundResolver(rt)
	cfg.DhtStartingNodes = func(string) dht.StartingNodesGetter {
		return func() ([]dht.Addr, error) {
			var out []dht.Addr
			for _, hp := range dht.DefaultGlobalBootstrapHostPorts {
				host, port, err := net.SplitHostPort(hp)
				if err != nil {
					continue
				}
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				ips, err := res.LookupHost(ctx, host)
				cancel()
				if err != nil {
					continue
				}
				for _, ip := range ips {
					if ua, err := net.ResolveUDPAddr("udp", net.JoinHostPort(ip, port)); err == nil {
						out = append(out, dht.NewAddr(ua))
					}
				}
			}
			if len(out) == 0 {
				return nil, errors.New("nothing resolved")
			}
			return out, nil
		}
	}
}

func (d *Downloader) routeSOCKS5(cfg *torrent.ClientConfig, rt torrentnet.Route) {
	cfg.NoDHT, cfg.DisableUTP, cfg.DisableTCP = true, true, true // no socket at all
	cfg.AcceptPeerConnections, cfg.DialForPeerConns = false, false
	cfg.NoDefaultPortForwarding = true
	cfg.LocalServiceDiscovery = nil
	cfg.ListenPort = 0
	cfg.TrackerListenPacket = func(string, string) (net.PacketConn, error) {
		return nil, errors.New("UDP trackers cannot go through a SOCKS5 proxy")
	}
	proxyURL := rt.Proxy
	cfg.HTTPProxy = func(*http.Request) (*url.URL, error) { return proxyURL, nil }
	// The only connection the client makes itself is the one to the proxy, which the user named.
	nd := &net.Dialer{Timeout: 20 * time.Second}
	cfg.TrackerDialContext = nd.DialContext
	cfg.HTTPDialContext = nd.DialContext
}

// after adds the dialers that belong to the route, once the client exists.
func (d *Downloader) after(cl *torrent.Client, rt torrentnet.Route) error {
	switch rt.Mode {
	case torrentnet.Interface:
		for _, ip := range []net.IP{rt.IPv4, rt.IPv6} {
			if ip == nil {
				continue
			}
			network := "tcp4"
			if ip.To4() == nil {
				network = "tcp6"
			}
			cl.AddDialer(dialer.WithNetwork{Network: network, Dialer: &net.Dialer{
				LocalAddr: &net.TCPAddr{IP: ip}, KeepAlive: -1, FallbackDelay: -1, Timeout: 20 * time.Second,
			}})
		}
		for _, l := range cl.Listeners() { // uTP sockets dial from the address they listen on
			if dl, ok := l.(torrent.Dialer); ok && strings.HasPrefix(dl.DialerNetwork(), "udp") {
				cl.AddDialer(dl)
			}
		}
	case torrentnet.SOCKS5:
		if rt.Proxy == nil {
			return fail("no SOCKS5 proxy is set")
		}
		var auth *proxy.Auth
		if rt.Proxy.User != nil {
			pass, _ := rt.Proxy.User.Password()
			auth = &proxy.Auth{User: rt.Proxy.User.Username(), Password: pass}
		}
		cl.AddDialer(dialer.NewSocks5(net.JoinHostPort(rt.Proxy.Hostname(), portOr(rt.Proxy.Port(), "1080")), auth))
	}
	return nil
}

func portOr(p, def string) string {
	if p == "" {
		return def
	}
	return p
}
