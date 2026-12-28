package torrentdl

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// portService is a fake of the outside service: it counts its requests and, for the port it is asked
// about, connects back to the listener (or not) and answers the way the real one does.
type portService struct {
	*httptest.Server
	hits    atomic.Int64
	connect atomic.Bool
	answer  atomic.Value // func(w, port): replaces the answer
	closed  int          // a port nobody listens on
}

func newPortService(t *testing.T) *portService {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	ps := &portService{closed: closed}
	ps.connect.Store(true)
	ps.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ps.hits.Add(1)
		port, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/port/"))
		if err != nil {
			http.Error(w, "bad port", http.StatusBadRequest)
			return
		}
		if f, ok := ps.answer.Load().(func(http.ResponseWriter, int)); ok && f != nil {
			f(w, port)
			return
		}
		target := port
		if !ps.connect.Load() {
			target = ps.closed
		}
		c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(target)), 2*time.Second) //nolint:gosec // the fake service connects to the test listener
		if err == nil {
			_ = c.Close()
		}
		_, _ = fmt.Fprintf(w, `{"ip":"203.0.113.7","port":%d,"reachable":%t}`, port, err == nil)
	}))
	t.Cleanup(ps.Close)
	return ps
}

func (ps *portService) url() string { return ps.URL + "/port/{port}" }

// TestTorrentExternalPortCheck: the test from the internet asks the service only while the client holds
// the port on a route that has a listener and a path that is up, through the dial path of the torrent
// route; it reads open or closed from the service's JSON and says "not tested" with the reason for
// anything else, with no request sent when the test cannot mean anything.
func TestTorrentExternalPortCheck(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	path := newFakePath(torrentnet.Route{Mode: torrentnet.Direct})
	d := e.downloader(func(o *Options) {
		o.Path = path
		o.PollInterval = time.Hour // the test moves the route itself; no watcher may end the client
	})
	ps := newPortService(t)
	want := func(what string, c ExternalPortCheck, result, reason string, hits int64) {
		t.Helper()
		if c.Result != result || c.Reason != reason || ps.hits.Load() != hits {
			t.Fatalf("%s: %+v, service hit %d times (want %s/%s, %d)", what, c, ps.hits.Load(), result, reason, hits)
		}
	}

	// No torrent runs, so nothing holds the port: nothing is sent.
	want("no client", d.ExternalCheck(ctx, ps.url()), PortNotTested, ReasonNotRunning, 0)

	s, err := d.acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer d.release(s)
	port := s.cl.LocalPort()

	c := d.ExternalCheck(ctx, ps.url())
	want("connects back", c, PortOpen, "", 1)
	if c.Port != port || c.Address != "203.0.113.7" || c.Host != PortCheckHost(ps.url()) {
		t.Errorf("open: %+v (port %d)", c, port)
	}
	ps.connect.Store(false)
	want("does not connect back", d.ExternalCheck(ctx, ps.url()), PortClosed, "", 2)
	ps.connect.Store(true)

	// An answer that is not exactly the expected one is never read as open or closed.
	bad := map[string]func(http.ResponseWriter, int){
		"not json": func(w http.ResponseWriter, _ int) { _, _ = w.Write([]byte("<html>open</html>")) },
		"no flag":  func(w http.ResponseWriter, p int) { _, _ = fmt.Fprintf(w, `{"ip":"203.0.113.7","port":%d}`, p) },
		"string flag": func(w http.ResponseWriter, p int) {
			_, _ = fmt.Fprintf(w, `{"ip":"203.0.113.7","port":%d,"reachable":"yes"}`, p)
		},
		"other port": func(w http.ResponseWriter, p int) {
			_, _ = fmt.Fprintf(w, `{"ip":"203.0.113.7","port":%d,"reachable":true}`, p+1)
		},
		"no address": func(w http.ResponseWriter, p int) { _, _ = fmt.Fprintf(w, `{"ip":"","port":%d,"reachable":true}`, p) },
		"two values": func(w http.ResponseWriter, p int) {
			_, _ = fmt.Fprintf(w, `{"ip":"203.0.113.7","port":%d,"reachable":true}{}`, p)
		},
		"server error": func(w http.ResponseWriter, _ int) { http.Error(w, "busy", http.StatusServiceUnavailable) },
		"redirect": func(w http.ResponseWriter, _ int) {
			w.Header().Set("Location", "http://127.0.0.1:1/")
			w.WriteHeader(http.StatusFound)
		},
	}
	hits := ps.hits.Load()
	for name, f := range bad {
		ps.answer.Store(f)
		hits++
		want(name, d.ExternalCheck(ctx, ps.url()), PortNotTested, ReasonBadAnswer, hits)
	}
	ps.answer.Store((func(http.ResponseWriter, int))(nil))

	// A service address that cannot be used, and a service that is not there.
	for _, u := range []string{"", "ftp://x/{port}", "https://example.org/check", "https:///{port}", "https://u:p@example.org/{port}"} {
		if c := d.ExternalCheck(ctx, u); c.Result != PortNotTested || c.Reason != ReasonBadURL {
			t.Errorf("address %q: %+v", u, c)
		}
	}
	dead := httptest.NewServer(http.NotFoundHandler())
	deadURL := dead.URL + "/port/{port}"
	dead.Close()
	if c := d.ExternalCheck(ctx, deadURL); c.Reason != ReasonUnreached {
		t.Errorf("a service that is gone: %+v", c)
	}

	// The request leaves by the dial path of the route: from an address of the interface. This one
	// has no such address on the machine, so the bound dial cannot be made, and nothing reaches the service.
	hits = ps.hits.Load()
	path.setRoute(torrentnet.Route{Mode: torrentnet.Interface, Iface: "vpn0", IPv4: net.ParseIP("192.0.2.1").To4()})
	want("bound to an address that is not there", d.ExternalCheck(ctx, ps.url()), PortNotTested, ReasonUnreached, hits)
	path.setRoute(torrentnet.Route{Mode: torrentnet.Interface, Iface: "lo", IPv4: net.ParseIP("127.0.0.1").To4()})
	want("bound to the loopback address", d.ExternalCheck(ctx, ps.url()), PortOpen, "", hits+1)
	hits++

	// SOCKS5: nothing listens, nothing is asked.
	path.setRoute(torrentnet.Route{Mode: torrentnet.SOCKS5})
	want("socks5", d.ExternalCheck(ctx, ps.url()), PortNotTested, ReasonSOCKS5, hits)

	// The path is down (the kill switch): nothing is asked.
	path.setRoute(torrentnet.Route{Mode: torrentnet.Direct})
	path.setDown("the VPN is gone")
	c = d.ExternalCheck(ctx, ps.url())
	want("path down", c, PortNotTested, ReasonPathDown, hits)
	if !strings.Contains(c.Detail, "the VPN is gone") {
		t.Errorf("the reason is not given: %+v", c)
	}
}
