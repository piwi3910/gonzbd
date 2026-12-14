package nntp

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// socksServer is an in-test SOCKS5 proxy (RFC 1928 and 1929, CONNECT only).
type socksServer struct {
	ln         net.Listener
	user, pass string // required when user is set

	mu      sync.Mutex
	targets []string // host:port of every CONNECT, as asked
	logins  int
	wg      sync.WaitGroup
}

func newSocksServer(t *testing.T, user, pass string) *socksServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &socksServer{ln: ln, user: user, pass: pass}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			s.wg.Add(1)
			go func() { defer s.wg.Done(); s.serve(c) }()
		}
	}()
	t.Cleanup(func() { _ = ln.Close(); s.wg.Wait() })
	return s
}

func (s *socksServer) addr() string { return s.ln.Addr().String() }

func (s *socksServer) seen() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.targets...)
}

func (s *socksServer) serve(c net.Conn) {
	defer func() { _ = c.Close() }()
	var hd [2]byte
	if _, err := io.ReadFull(c, hd[:]); err != nil || hd[0] != 5 {
		return
	}
	methods := make([]byte, hd[1])
	if _, err := io.ReadFull(c, methods); err != nil {
		return
	}
	want := byte(0x00)
	if s.user != "" {
		want = 0x02
	}
	ok := false
	for _, m := range methods {
		ok = ok || m == want
	}
	if !ok {
		_, _ = c.Write([]byte{5, 0xff})
		return
	}
	_, _ = c.Write([]byte{5, want})
	if want == 0x02 {
		var v [2]byte
		if _, err := io.ReadFull(c, v[:1]); err != nil {
			return
		}
		ul := make([]byte, 1)
		if _, err := io.ReadFull(c, ul); err != nil {
			return
		}
		u := make([]byte, ul[0])
		_, _ = io.ReadFull(c, u)
		pl := make([]byte, 1)
		_, _ = io.ReadFull(c, pl)
		p := make([]byte, pl[0])
		_, _ = io.ReadFull(c, p)
		if string(u) != s.user || string(p) != s.pass {
			_, _ = c.Write([]byte{1, 1})
			return
		}
		s.mu.Lock()
		s.logins++
		s.mu.Unlock()
		_, _ = c.Write([]byte{1, 0})
	}
	var rq [4]byte
	if _, err := io.ReadFull(c, rq[:]); err != nil || rq[1] != 1 {
		return
	}
	var host string
	switch rq[3] {
	case 1:
		var a [4]byte
		_, _ = io.ReadFull(c, a[:])
		host = net.IP(a[:]).String()
	case 4:
		var a [16]byte
		_, _ = io.ReadFull(c, a[:])
		host = net.IP(a[:]).String()
	case 3:
		l := make([]byte, 1)
		_, _ = io.ReadFull(c, l)
		b := make([]byte, l[0])
		_, _ = io.ReadFull(c, b)
		host = string(b)
	}
	var pb [2]byte
	_, _ = io.ReadFull(c, pb[:])
	target := net.JoinHostPort(host, strconv.Itoa(int(pb[0])<<8|int(pb[1])))
	s.mu.Lock()
	s.targets = append(s.targets, target)
	s.mu.Unlock()
	up, err := net.Dial("tcp", target)
	if err != nil {
		_, _ = c.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	defer func() { _ = up.Close() }()
	// Report the local address of the upstream connection, as proxies do.
	la := up.LocalAddr().(*net.TCPAddr)
	rep := []byte{5, 0, 0, 1}
	rep = append(rep, la.IP.To4()...)
	rep = append(rep, byte(la.Port>>8), byte(la.Port)) //nolint:gosec // port range
	_, _ = c.Write(rep)
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(up, c); done <- struct{}{} }()
	go func() { _, _ = io.Copy(c, up); done <- struct{}{} }()
	<-done
}

func serverCfg(t *testing.T, s *nntptest.Server, host string) Config {
	t.Helper()
	_, port, err := net.SplitHostPort(s.Addr())
	if err != nil {
		t.Fatal(err)
	}
	p, _ := strconv.Atoi(port)
	return Config{Host: host, Port: p, DialTimeout: 3 * time.Second, IOTimeout: 3 * time.Second}
}

// TestNNTPViaSocks5 fails if connecting through a SOCKS5 proxy does not
// reach the server, does not log in to the proxy with the configured
// credentials, hands the proxy anything but the server's name, or lets TLS
// end at the proxy or verify the certificate against the proxy's name.
func TestNNTPViaSocks5(t *testing.T) {
	id, rel := oneArticle()
	ctx := context.Background()

	t.Run("plain with credentials", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		px := newSocksServer(t, "pu", "p@ss:w/rd")
		cfg := serverCfg(t, s, "localhost")
		cfg.Proxy = "socks5://pu:p%40ss%3Aw%2Frd@" + px.addr()
		var info ConnInfo
		cfg.OnConnect = func(i ConnInfo) { info = i }
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if _, err := c.Body(ctx, id, nil); err != nil {
			t.Fatalf("body through the proxy: %v", err)
		}
		seen := px.seen()
		if len(seen) != 1 || seen[0] != net.JoinHostPort("localhost", strconv.Itoa(cfg.Port)) {
			t.Fatalf("the proxy was asked for %v, want the server name", seen)
		}
		if px.logins != 1 {
			t.Fatalf("proxy logins = %d", px.logins)
		}
		if info.Proxy != "socks5://"+px.addr() || info.Family != "IPv4" {
			t.Fatalf("info = %+v", info)
		}
	})

	t.Run("wrong proxy password", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		px := newSocksServer(t, "pu", "secret")
		cfg := serverCfg(t, s, "localhost")
		cfg.Proxy = "socks5://pu:nope@" + px.addr()
		_, err := Dial(ctx, cfg)
		if err == nil || !contains(err.Error(), "rejected the username or password") {
			t.Fatalf("err = %v", err)
		}
		if contains(err.Error(), "nope") {
			t.Fatalf("the proxy password leaked into the error: %v", err)
		}
	})

	t.Run("tls end to end", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, TLS: true})
		px := newSocksServer(t, "", "")
		cfg := serverCfg(t, s, "localhost")
		cfg.TLS, cfg.RootCAs = true, s.CertPool()
		cfg.Proxy = "socks5://" + px.addr()
		var st tls.ConnectionState
		cfg.OnTLS = func(cs tls.ConnectionState) { st = cs }
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if _, err := c.Body(ctx, id, nil); err != nil {
			t.Fatalf("body: %v", err)
		}
		if len(st.PeerCertificates) == 0 || st.PeerCertificates[0].DNSNames[0] != "localhost" {
			t.Fatalf("the TLS session did not end at the news server: %+v", st.PeerCertificates)
		}
	})

	t.Run("proxy down", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
		ln, _ := net.Listen("tcp", "127.0.0.1:0")
		addr := ln.Addr().String()
		_ = ln.Close()
		cfg := serverCfg(t, s, "localhost")
		cfg.Proxy = "socks5://" + addr
		_, err := Dial(ctx, cfg)
		if err == nil || !contains(err.Error(), "socks5 proxy") {
			t.Fatalf("err = %v", err)
		}
		if !IsConnectionError(err) && !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("a dead proxy must read as a connection error: %v", err)
		}
	})

	t.Run("bad address", func(t *testing.T) {
		for _, bad := range []string{"http://p:1", "socks5://", "socks5://h:99999", "socks5://h:1/x"} {
			if _, err := ParseProxy(bad); err == nil {
				t.Errorf("%q accepted", bad)
			}
		}
	})
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// TestServerIPVersion fails if an IPv4 or IPv6 restriction is ignored by
// the dialer, or if the family a connection used is misreported.
func TestServerIPVersion(t *testing.T) {
	id, rel := oneArticle()
	ctx := context.Background()
	s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles}) // listens on IPv4 only

	t.Run("auto reports IPv4", func(t *testing.T) {
		cfg := serverCfg(t, s, "localhost")
		var info ConnInfo
		cfg.OnConnect = func(i ConnInfo) { info = i }
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		_ = c.Close()
		if info.Family != "IPv4" || info.Remote != "127.0.0.1" {
			t.Fatalf("info = %+v", info)
		}
	})

	t.Run("ipv4 only connects", func(t *testing.T) {
		cfg := serverCfg(t, s, "127.0.0.1")
		cfg.IPVersion = 4
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if _, err := c.Body(ctx, id, nil); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("ipv6 only does not reach an IPv4 server", func(t *testing.T) {
		cfg := serverCfg(t, s, "127.0.0.1")
		cfg.IPVersion = 6
		if c, err := Dial(ctx, cfg); err == nil {
			_ = c.Close()
			t.Fatal("an IPv6-only dial reached an IPv4 address")
		}
	})

	t.Run("ipv6 only through a proxy", func(t *testing.T) {
		px := newSocksServer(t, "", "")
		cfg := serverCfg(t, s, "127.0.0.1")
		cfg.IPVersion, cfg.Proxy = 6, "socks5://"+px.addr()
		if c, err := Dial(ctx, cfg); err == nil {
			_ = c.Close()
			t.Fatal("an IPv6-only dial through a proxy reached an IPv4 address")
		}
	})
}
