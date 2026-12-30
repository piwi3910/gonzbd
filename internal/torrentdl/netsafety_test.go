package torrentdl

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// fakePath is a torrentnet.Path a test switches between up and down: interfaces cannot be toggled
// without privileges, so the decision the kill switch acts on is simulated.
type fakePath struct {
	mu    sync.Mutex
	route torrentnet.Route
	down  string
}

func newFakePath(rt torrentnet.Route) *fakePath { return &fakePath{route: rt} }

func (f *fakePath) Resolve(context.Context) (torrentnet.Route, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down != "" {
		return torrentnet.Route{}, &torrentnet.DownError{Reason: f.down}
	}
	return f.route, nil
}

func (f *fakePath) setDown(why string) {
	f.mu.Lock()
	f.down = why
	f.mu.Unlock()
}

func (f *fakePath) setRoute(rt torrentnet.Route) {
	f.mu.Lock()
	f.route = rt
	f.mu.Unlock()
}

// socksServer is an in-process SOCKS5 proxy (RFC 1928, 1929) that records what it was asked to reach.
type socksServer struct {
	ln         net.Listener
	user, pass string // when set, the login is required

	mu      sync.Mutex
	targets []string
	logins  []string
	refused int
}

func startSocks(t *testing.T, user, pass string) *socksServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &socksServer{ln: ln, user: user, pass: pass}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s
}

func (s *socksServer) url() *url.URL {
	u := &url.URL{Scheme: "socks5", Host: s.ln.Addr().String()}
	if s.user != "" {
		u.User = url.UserPassword(s.user, s.pass)
	}
	return u
}

func (s *socksServer) seen() (targets []string, logins []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.targets...), append([]string(nil), s.logins...)
}

func (s *socksServer) serve(c net.Conn) {
	defer func() { _ = c.Close() }()
	br := bufio.NewReader(c)
	head := make([]byte, 2)
	if _, err := io.ReadFull(br, head); err != nil || head[0] != 5 {
		return
	}
	methods := make([]byte, head[1])
	if _, err := io.ReadFull(br, methods); err != nil {
		return
	}
	if s.user != "" {
		_, _ = c.Write([]byte{5, 2})
		var v [2]byte
		if _, err := io.ReadFull(br, v[:1]); err != nil || v[0] != 1 {
			return
		}
		ul, _ := br.ReadByte()
		u := make([]byte, ul)
		_, _ = io.ReadFull(br, u)
		pl, _ := br.ReadByte()
		p := make([]byte, pl)
		_, _ = io.ReadFull(br, p)
		if string(u) != s.user || string(p) != s.pass {
			s.mu.Lock()
			s.refused++
			s.mu.Unlock()
			_, _ = c.Write([]byte{1, 1})
			return
		}
		_, _ = c.Write([]byte{1, 0})
		s.mu.Lock()
		s.logins = append(s.logins, string(u))
		s.mu.Unlock()
	} else {
		_, _ = c.Write([]byte{5, 0})
	}
	req := make([]byte, 4)
	if _, err := io.ReadFull(br, req); err != nil || req[1] != 1 {
		return
	}
	var host string
	switch req[3] {
	case 1:
		ip := make([]byte, 4)
		_, _ = io.ReadFull(br, ip)
		host = net.IP(ip).String()
	case 3:
		n, _ := br.ReadByte()
		h := make([]byte, n)
		_, _ = io.ReadFull(br, h)
		host = string(h)
	case 4:
		ip := make([]byte, 16)
		_, _ = io.ReadFull(br, ip)
		host = net.IP(ip).String()
	default:
		return
	}
	var pb [2]byte
	_, _ = io.ReadFull(br, pb[:])
	target := net.JoinHostPort(host, strconv.Itoa(int(binary.BigEndian.Uint16(pb[:]))))
	s.mu.Lock()
	s.targets = append(s.targets, target)
	s.mu.Unlock()
	up, err := net.Dial("tcp", target)
	if err != nil {
		_, _ = c.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
		return
	}
	defer func() { _ = up.Close() }()
	_, _ = c.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(up, br); done <- struct{}{} }()
	go func() { _, _ = io.Copy(c, up); done <- struct{}{} }()
	<-done
}

// addrLog collects addresses from callbacks that run on the library's goroutines.
type addrLog struct {
	mu sync.Mutex
	a  []string
}

func (l *addrLog) add(s string) {
	l.mu.Lock()
	l.a = append(l.a, s)
	l.mu.Unlock()
}

func (l *addrLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.a...)
}

func hostsOf(addrs []string) map[string]bool {
	out := map[string]bool{}
	for _, a := range addrs {
		h, _, err := net.SplitHostPort(a)
		if err != nil {
			h = a
		}
		out[h] = true
	}
	return out
}

// canBind reports whether this machine can listen on ip (Linux answers for all of 127.0.0.0/8, macOS
// only for 127.0.0.1).
func canBind(ip string) bool {
	ln, err := net.Listen("tcp", net.JoinHostPort(ip, "0"))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

// TestTorrentBindInterface: with a route bound to an interface address every socket of the client
// (listeners, peer dials over TCP and uTP, HTTP and UDP tracker traffic) uses that address, and
// with a SOCKS5 route peers and HTTP trackers go through the proxy while no socket listens and
// DHT, uTP and UDP trackers are off.
func TestTorrentBindInterface(t *testing.T) {
	files := content{"a.bin": payload(400<<10, 11), "b/c.bin": payload(100<<10, 12)}
	want := int64(500 << 10)

	t.Run("interface", func(t *testing.T) {
		const bound = "127.0.0.2"
		if !canBind(bound) {
			t.Skipf("%s cannot be bound here (Linux can; macOS needs an alias)", bound)
		}
		tr := newTracker(t)
		seedDir := t.TempDir()
		raw, ih := writeTree(t, seedDir, "pack", files, 64<<10, tr.announceURL())
		var peers addrLog
		sd := startSeeder(t, seedDir, raw, seedOpts{onPeer: peers.add, quiet: true})
		tr.setPeers(sd.addr())

		path := newFakePath(torrentnet.Route{Mode: torrentnet.Interface, Iface: "vpn0", IPv4: net.ParseIP(bound).To4()})
		e := newEnv(t)
		d := e.downloader(func(o *Options) { o.Path = path; o.PollInterval = 20 * time.Millisecond })
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString()})
		req := e.request(j)
		var listened []string
		req.Progress = func(p Progress) {
			d.mu.Lock()
			if d.sess != nil {
				for _, l := range d.sess.cl.Listeners() {
					listened = append(listened, l.Addr().String())
				}
			}
			d.mu.Unlock()
		}
		res, err := d.Run(bounded(t, 90*time.Second), req)
		if err != nil {
			t.Fatal(err)
		}
		if res.Size != want {
			t.Fatalf("size %d, want %d", res.Size, want)
		}
		readTree(t, req.Dir, files)

		if len(listened) == 0 {
			t.Fatal("no listening socket was seen")
		}
		if h := hostsOf(listened); len(h) != 1 || !h[bound] {
			t.Errorf("listening sockets are not all on %s: %v", bound, listened)
		}
		if h := hostsOf(peers.all()); len(h) == 0 || len(h) != 1 || !h[bound] {
			t.Errorf("the seeder saw peer connections from %v, want only %s", peers.all(), bound)
		}
		tr.mu.Lock()
		remotes := append([]string(nil), tr.remotes...)
		tr.mu.Unlock()
		if h := hostsOf(remotes); len(h) == 0 || len(h) != 1 || !h[bound] {
			t.Errorf("the tracker saw announces from %v, want only %s", remotes, bound)
		}

		// The client's UDP tracker socket binds to the address, too, and no UPnP or NAT-PMP is set up.
		cfg := d.config(path.route)
		pc, err := cfg.TrackerListenPacket("udp4", "tracker.invalid:6969")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = pc.Close() }()
		if got := pc.LocalAddr().(*net.UDPAddr).IP.String(); got != bound {
			t.Errorf("the UDP tracker socket is on %s, want %s", got, bound)
		}
		if !cfg.NoDefaultPortForwarding || cfg.DialForPeerConns {
			t.Error("port mapping is on, or the library's own (unbound) peer dialers are")
		}
	})

	t.Run("socks5", func(t *testing.T) {
		tr := newTracker(t)
		seedDir := t.TempDir()
		raw, ih := writeTree(t, seedDir, "pack", files, 64<<10, tr.announceURL())
		sd := startSeeder(t, seedDir, raw, seedOpts{})
		tr.setPeers(sd.addr())
		proxy := startSocks(t, "gonz", "secret")

		path := newFakePath(torrentnet.Route{Mode: torrentnet.SOCKS5, Proxy: proxy.url()})
		e := newEnv(t)
		d := e.downloader(func(o *Options) {
			o.Path = path
			o.PollInterval = 20 * time.Millisecond
			o.NoDHT = false // the mode, not the option, turns the DHT off
		})
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih.HexString()})
		req := e.request(j)
		var listeners, dhts int
		req.Progress = func(Progress) {
			d.mu.Lock()
			if d.sess != nil {
				listeners = max(listeners, len(d.sess.cl.Listeners()))
				dhts = max(dhts, len(d.sess.cl.DhtServers()))
			}
			d.mu.Unlock()
		}
		res, err := d.Run(bounded(t, 90*time.Second), req)
		if err != nil {
			t.Fatal(err)
		}
		if res.Size != want {
			t.Fatalf("size %d, want %d", res.Size, want)
		}
		readTree(t, req.Dir, files)
		if listeners != 0 || dhts != 0 {
			t.Errorf("the client listened on %d sockets and ran %d DHT nodes: a SOCKS5 proxy carries neither", listeners, dhts)
		}
		targets, logins := proxy.seen()
		th := hostsOf(targets)
		tp := net.JoinHostPort("127.0.0.1", strconv.Itoa(sd.cl.LocalPort()))
		trHost := strings.TrimPrefix(tr.URL, "http://")
		if !contains(targets, tp) || !contains(targets, trHost) {
			t.Errorf("the proxy was asked for %v: want the peer %s and the tracker %s", targets, tp, trHost)
		}
		if len(th) != 1 || len(logins) == 0 || logins[0] != "gonz" {
			t.Errorf("targets %v, logins %v", targets, logins)
		}
		cfg := d.config(path.route)
		if !cfg.NoDHT || !cfg.DisableUTP || !cfg.DisableTCP || cfg.AcceptPeerConnections || cfg.DialForPeerConns || !cfg.NoDefaultPortForwarding {
			t.Errorf("a SOCKS5 client must have no DHT, uTP, listener, own dialer or port mapping: %+v", cfg.ClientDhtConfig)
		}
		if _, err := cfg.TrackerListenPacket("udp4", "x:1"); err == nil {
			t.Error("UDP trackers are not refused in SOCKS5 mode")
		}
	})
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// TestTorrentKillSwitch: with the path down the client never starts (fail closed), a path that
// goes down stops the client at once and the job waits with the reason, and the job resumes by
// itself when the path is back.
func TestTorrentKillSwitch(t *testing.T) {
	files := content{"one.bin": payload(600<<10, 21), "two.bin": payload(300<<10, 22)}
	want := int64(900 << 10)

	setup := func(t *testing.T, up int64, opts ...func(*seedOpts)) (*env, *fakePath, *seeder, []byte, string) {
		tr := newTracker(t)
		seedDir := t.TempDir()
		raw, ih := writeTree(t, seedDir, "pack", files, 64<<10, tr.announceURL())
		so := seedOpts{upLimit: up}
		for _, f := range opts {
			f(&so)
		}
		sd := startSeeder(t, seedDir, raw, so)
		tr.setPeers(sd.addr())
		path := newFakePath(torrentnet.Route{Mode: torrentnet.Interface, Iface: "vpn0", IPv4: net.ParseIP("127.0.0.1").To4()})
		return newEnv(t), path, sd, raw, ih.HexString()
	}
	type watch struct {
		mu       sync.Mutex
		held     string
		done     int64
		sawHeld  bool
		sawAfter bool // progress without a hold after a hold
	}
	run := func(t *testing.T, e *env, d *Downloader, raw []byte, ih string, w *watch) (chan error, Request) {
		j := e.newJob(job.TorrentSource{Input: job.TorrentFile, Torrent: raw, InfoHash: ih})
		req := e.request(j)
		req.Progress = func(p Progress) {
			w.mu.Lock()
			defer w.mu.Unlock()
			w.held, w.done = p.Held, max(w.done, p.BytesDone)
			if p.Held != "" {
				w.sawHeld = true
			} else if w.sawHeld {
				w.sawAfter = true
			}
		}
		out := make(chan error, 1)
		go func() {
			_, err := d.Run(bounded(t, 90*time.Second), req)
			out <- err
		}()
		return out, req
	}
	waitFor := func(t *testing.T, what string, f func() bool) {
		t.Helper()
		deadline := time.Now().Add(20 * time.Second)
		for !f() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}

	t.Run("down at start", func(t *testing.T) {
		e, path, sd, raw, ih := setup(t, 0)
		path.setDown("interface vpn0 is down")
		d := e.downloader(func(o *Options) { o.Path = path; o.PollInterval = 20 * time.Millisecond })
		var w watch
		out, req := run(t, e, d, raw, ih, &w)
		waitFor(t, "the hold", func() bool { w.mu.Lock(); defer w.mu.Unlock(); return w.held != "" })
		time.Sleep(300 * time.Millisecond)
		if d.Running() {
			t.Fatal("the torrent client started with the path down")
		}
		w.mu.Lock()
		if !strings.Contains(w.held, "vpn0 is down") {
			t.Errorf("the hold says %q", w.held)
		}
		w.mu.Unlock()
		if sd.uploaded() != 0 || len(sd.cl.Torrents()[0].PeerConns()) != 0 {
			t.Error("the seeder was contacted with the path down")
		}
		st := d.Status(context.Background())
		if st.State != "down" || !strings.Contains(st.Reason, "vpn0") {
			t.Errorf("status %+v", st)
		}
		if reason, down := d.PathDown(); !down || reason == "" {
			t.Errorf("PathDown %q %v", reason, down)
		}
		path.setDown("")
		if err := <-out; err != nil {
			t.Fatal(err)
		}
		readTree(t, req.Dir, files)
		w.mu.Lock()
		defer w.mu.Unlock()
		if !w.sawAfter || w.done != want {
			t.Errorf("the job did not continue by itself: after-hold %v, done %d", w.sawAfter, w.done)
		}
	})

	// The seeder takes TCP only. A closed TCP connection reaches it at once (FIN), which is the
	// "in flight is over" event waited for below. A uTP connection whose far end is gone may not:
	// the client closes its UDP socket and the seeder keeps the connection until uTP times it
	// out, tens of seconds later (one run in four on a loaded runner), though the client sent
	// nothing after it closed.
	// goesDown trips the kill switch while the seeder is sending and checks that nothing more
	// passes once the client is closed. The seeder is the observer: with the path down it must
	// lose its peer, see no new one, and send nothing from the moment the peer is gone. Bytes it
	// sends before it has noticed the closed connection answer requests made before the trip;
	// they are not torrent traffic of the client, which is closed by then.
	goesDown := func(t *testing.T, readDelay time.Duration) {
		var added atomic.Int64
		e, path, sd, raw, ih := setup(t, 300<<10, func(o *seedOpts) {
			o.readDelay = readDelay
			o.transport = "tcp"
			o.onPeer = func(string) { added.Add(1) }
		})
		d := e.downloader(func(o *Options) { o.Path = path; o.PollInterval = 20 * time.Millisecond })
		var w watch
		out, req := run(t, e, d, raw, ih, &w)
		waitFor(t, "some progress", func() bool { w.mu.Lock(); defer w.mu.Unlock(); return w.done > 128<<10 })
		port := d.LocalPort()
		path.setDown("interface vpn0 lost its address")
		waitFor(t, "the client to close", func() bool { return !d.Running() })
		waitFor(t, "the hold", func() bool { w.mu.Lock(); defer w.mu.Unlock(); return w.held != "" })
		// Nothing of the client is left: its TCP listener and its UDP (uTP) socket are closed, so
		// both ports can be bound again. The library closes its sockets in a goroutine after
		// Client.Close returns, so this takes a moment, but only a moment.
		if port == 0 {
			t.Fatal("the client had no listening port")
		}
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
		unbound := func() error {
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				return err
			}
			_ = ln.Close()
			ua, err := net.ResolveUDPAddr("udp", addr)
			if err != nil {
				return err
			}
			pc, err := net.ListenUDP("udp", ua)
			if err != nil {
				return err
			}
			return pc.Close()
		}
		tb := time.Now()
		var berr error
		for berr = unbound(); berr != nil && time.Since(tb) < 5*time.Second; berr = unbound() {
			time.Sleep(5 * time.Millisecond)
		}
		if berr != nil {
			t.Errorf("a port of the client is still bound 5 s after the trip: %v", berr)
		}
		if d := time.Since(tb); d > 20*time.Millisecond {
			t.Logf("DBGLAG sockets of the closed client lingered %v", d)
		}
		peers := func() int { return len(sd.cl.Torrents()[0].PeerConns()) }
		// The client is closed once the hold shows. Its connection is gone from the seeder when the
		// seeder has read to the end of what was sent before.
		waitFor(t, "the seeder to lose its peer", func() bool { return peers() == 0 })
		before, conns := sd.uploaded(), added.Load()
		time.Sleep(700 * time.Millisecond)
		if after := sd.uploaded(); after != before {
			t.Errorf("the seeder sent %d more bytes with the path down", after-before)
		}
		if n := added.Load(); n != conns || peers() != 0 {
			t.Errorf("a peer connected with the path down: %d new, %d open", n-conns, peers())
		}
		select {
		case err := <-out:
			t.Fatalf("the job ended while the path was down: %v", err)
		default:
		}
		path.setDown("")
		if err := <-out; err != nil {
			t.Fatal(err)
		}
		readTree(t, req.Dir, files)
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.done != want || !w.sawAfter {
			t.Errorf("done %d of %d, resumed %v", w.done, want, w.sawAfter)
		}
	}
	t.Run("goes down while downloading", func(t *testing.T) { goesDown(t, 0) })
	t.Run("goes down with requests still queued at the seeder", func(t *testing.T) { goesDown(t, 25*time.Millisecond) })

	t.Run("a change of the route restarts the client", func(t *testing.T) {
		e, path, _, _, _ := setup(t, 0)
		d := e.downloader(func(o *Options) { o.Path = path; o.PollInterval = 20 * time.Millisecond })
		s, err := d.acquire(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		path.setRoute(torrentnet.Route{Mode: torrentnet.Interface, Iface: "vpn1", IPv4: net.ParseIP("127.0.0.1").To4()})
		select {
		case <-s.dead:
		case <-time.After(5 * time.Second):
			t.Fatal("the client kept running on the old route")
		}
		d.release(s)
		if d.Running() {
			t.Error("a client is left")
		}
	})
}

// TestTorrentPort: the listening port is the setting's, a change of it takes effect, the check says
// what it can know without calling anyone, and UPnP and NAT-PMP are on only when switched on (and
// only for the direct route, the one the library can map for).
func TestTorrentPort(t *testing.T) {
	free := func() int {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = ln.Close() }()
		return ln.Addr().(*net.TCPAddr).Port
	}
	// Two ports that differ: on Linux a port freed a moment ago is handed out again about once in
	// 9,000 tries, and a "change" to the same port restarts nothing.
	p1, p2 := free(), free()
	for p2 == p1 {
		p2 = free()
	}
	var port atomic.Int64
	port.Store(int64(p1))
	var mapping atomic.Bool
	e := newEnv(t)
	d := e.downloader(func(o *Options) {
		o.ListenPort = func() int { return int(port.Load()) }
		o.PortMapping = mapping.Load
		o.PollInterval = 20 * time.Millisecond
	})
	ctx := context.Background()

	if c := d.CheckPort(ctx); c.Port != p1 || c.Result != "free" || c.Listening || c.External != "not_checked" {
		t.Errorf("before any torrent: %+v", c)
	}
	occupied, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(p1)))
	if err != nil {
		t.Fatal(err)
	}
	if c := d.CheckPort(ctx); c.Result != "in_use" {
		t.Errorf("a port another program holds: %+v", c)
	}
	_ = occupied.Close()

	s, err := d.acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.cl.LocalPort(); got != p1 {
		t.Fatalf("the client listens on %d, want the setting's %d", got, p1)
	}
	if c := d.CheckPort(ctx); c.Result != "listening" || !c.Listening || c.Port != p1 {
		t.Errorf("while the client runs: %+v", c)
	}

	port.Store(int64(p2))
	select {
	case <-s.dead:
	case <-time.After(5 * time.Second):
		t.Fatal("a changed port did not restart the client")
	}
	d.release(s)
	s2, err := d.acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := s2.cl.LocalPort(); got != p2 {
		t.Errorf("the client listens on %d after the change, want %d", got, p2)
	}
	d.release(s2)

	// UPnP and NAT-PMP: off unless switched on, and then for the direct route only.
	direct := torrentnet.Route{Mode: torrentnet.Direct}
	if !d.config(direct).NoDefaultPortForwarding {
		t.Error("port mapping is on by default")
	}
	mapping.Store(true)
	if d.config(direct).NoDefaultPortForwarding {
		t.Error("port mapping stays off after it was switched on")
	}
	vpn := torrentnet.Route{Mode: torrentnet.Interface, Iface: "vpn0", IPv4: net.ParseIP("127.0.0.1").To4()}
	if !d.config(vpn).NoDefaultPortForwarding {
		t.Error("port mapping reaches past the interface it is bound to")
	}

	// Through a SOCKS5 proxy nothing listens, and the check says so rather than reporting a port.
	proxy := startSocks(t, "", "")
	d2 := e.downloader(func(o *Options) {
		o.Path = newFakePath(torrentnet.Route{Mode: torrentnet.SOCKS5, Proxy: proxy.url()})
		o.ListenPort = func() int { return p1 }
	})
	if c := d2.CheckPort(ctx); c.Result != "no_listener" || c.Listening {
		t.Errorf("SOCKS5: %+v", c)
	}
}

// TestPathDownBeforeTheFirstLook fails if the kill switch lets a torrent start before the network path was
// looked at once: a path that was never looked at is not known to be up, so PathDown holds until the first
// look, and says nothing for direct traffic (GONZBD-230).
func TestPathDownBeforeTheFirstLook(t *testing.T) {
	d := New(Options{Path: newFakePath(torrentnet.Route{Mode: torrentnet.Direct})})
	if why, down := d.PathDown(); !down || why == "" {
		t.Fatalf("before the first look PathDown is %q %v: a job could start on a guess", why, down)
	}
	if _, err := d.resolve(context.Background()); err != nil {
		t.Fatal(err)
	}
	if why, down := d.PathDown(); down {
		t.Errorf("after a look that found the path up PathDown is %q", why)
	}
	if _, down := New(Options{}).PathDown(); down {
		t.Error("direct traffic without a path waits for a look")
	}
}
