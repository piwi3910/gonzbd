package torrentdl

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// countingHTTP is an HTTP "tracker" that counts the requests it gets and remembers their paths.
type countingHTTP struct {
	*httptest.Server
	hits  atomic.Int64
	mu    sync.Mutex
	paths []string
}

func newCountingHTTP(t *testing.T) *countingHTTP {
	t.Helper()
	c := &countingHTTP{}
	c.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.hits.Add(1)
		c.mu.Lock()
		c.paths = append(c.paths, r.URL.RequestURI())
		c.mu.Unlock()
		http.NotFound(w, r) // a tracker answers a request to the root with an error; any answer is "reachable"
	}))
	t.Cleanup(c.Close)
	return c
}

func (c *countingHTTP) hostport() string { return strings.TrimPrefix(c.URL, "http://") }

// closedTCPPort is a port nobody listens on.
func closedTCPPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return p
}

// udpTracker answers the connect request of BEP 15 (or stays silent when mute).
func udpTracker(t *testing.T, mute bool) (port int, packets *atomic.Int64) {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	packets = &atomic.Int64{}
	go func() {
		buf := make([]byte, 64)
		for {
			n, from, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			packets.Add(1)
			if mute || n < 16 {
				continue
			}
			resp := make([]byte, 16)
			binary.BigEndian.PutUint32(resp[0:], 0)
			copy(resp[4:8], buf[12:16])
			binary.BigEndian.PutUint64(resp[8:], 42)
			_, _ = pc.WriteTo(resp, from)
		}
	}()
	return pc.LocalAddr().(*net.UDPAddr).Port, packets
}

func closedUDPPort(t *testing.T) int {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := pc.LocalAddr().(*net.UDPAddr).Port
	_ = pc.Close()
	return p
}

func hostResult(c TrackerCheck, scheme, host string, port int) (TrackerHost, bool) {
	for _, h := range c.Hosts {
		if h.Scheme == scheme && h.Host == host && h.Port == port {
			return h, true
		}
	}
	return TrackerHost{}, false
}

// TestTrackerDiagnosticGroupsByHost: the trackers of all active torrents are grouped by scheme, host and
// port with the count of torrents, reachable, timed-out and refused hosts are told apart, the announce
// path and its passkey are never in the result, and addresses that are not usable trackers are left out.
func TestTrackerDiagnosticGroupsByHost(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	d := e.downloader(nil)

	up := newCountingHTTP(t)
	upURL, _ := url.Parse(up.URL)
	deadPort := closedTCPPort(t)
	udpOK, _ := udpTracker(t, false)
	udpMute, _ := udpTracker(t, true)
	udpGone := closedUDPPort(t)

	pk := strings.Repeat("zq7x", 8)
	passkeyURL := func(path string) string { return up.URL + "/" + pk + path + "?k=" + pk }
	d.tc.source = func(context.Context) map[string][]string {
		return map[string][]string{
			"job1": {passkeyURL("/announce"), "udp://127.0.0.1:" + strconv.Itoa(udpOK) + "/announce"},
			"job2": {passkeyURL("/announce"), fmt.Sprintf("http://127.0.0.1:%d/announce?k=%s", deadPort, pk)},
			"job3": {up.URL + "/other/announce", "udp://127.0.0.1:" + strconv.Itoa(udpMute), "udp://127.0.0.1:" + strconv.Itoa(udpGone)},
			"job4": {"ftp://example.org/announce", "http:///announce", "udp://127.0.0.1/announce", "http://127.0.0.1:0/a", "not a url", "wss://127.0.0.1:1/x", ""},
		}
	}
	d.tc.hostTimeout = 400 * time.Millisecond

	c, err := d.CheckTrackers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if c.State != TrackerCheckDone || c.Cached || c.Torrents != 3 {
		t.Fatalf("state %q cached %v torrents %d (job4 names no usable tracker): %+v", c.State, c.Cached, c.Torrents, c)
	}
	upPort, _ := strconv.Atoi(upURL.Port())
	want := []struct {
		scheme string
		port   int
		result string
		n      int
	}{
		{"http", upPort, HostReachable, 3}, // job1, job2 and job3 under different paths: one host
		{"http", deadPort, HostRefused, 1},
		{"udp", udpOK, HostReachable, 1},
		{"udp", udpMute, HostTimedOut, 1},
		{"udp", udpGone, HostRefused, 1},
	}
	if len(c.Hosts) != len(want) {
		t.Fatalf("%d hosts, want %d: %+v", len(c.Hosts), len(want), c.Hosts)
	}
	// job1, job2 and job3 all use the one http host: it is 3 torrents, not 4 trackers.
	for _, w := range want {
		h, ok := hostResult(c, w.scheme, "127.0.0.1", w.port)
		if !ok || h.Result != w.result || h.Torrents != w.n || h.CheckedAt.IsZero() {
			t.Errorf("%s %d: got %+v (found %v), want %s for %d torrent(s)", w.scheme, w.port, h, ok, w.result, w.n)
		}
	}
	// What does not answer is listed before what does.
	if c.Hosts[0].Result == HostReachable || c.Hosts[len(c.Hosts)-1].Result != HostReachable {
		t.Errorf("order: %+v", c.Hosts)
	}
	if c.Count(HostReachable) != 2 || c.Count(HostTimedOut) != 1 || c.Count(HostRefused) != 2 {
		t.Errorf("counts: %+v", c)
	}

	// The passkey and the announce path neither left the process nor are in the result.
	for _, p := range up.paths {
		if p != "/" {
			t.Errorf("the tracker was sent %q, not the root of the origin", p)
		}
	}
	if up.hits.Load() != 1 {
		t.Errorf("one host, one request: got %d", up.hits.Load())
	}
	dump := fmt.Sprintf("%+v", c)
	for _, bad := range []string{pk, "announce", "/other"} {
		if strings.Contains(dump, bad) {
			t.Errorf("the result holds %q: %s", bad, dump)
		}
	}
}

// socksPath is a path that is always up on a SOCKS5 proxy.
func socksRoute(s *socksServer) torrentnet.Route {
	return torrentnet.Route{Mode: torrentnet.SOCKS5, Proxy: s.url()}
}

// TestTrackerCheckUsesTorrentPath: with a SOCKS5 path every HTTP tracker is tried through the proxy
// (which receives the tracker's name, so the name is resolved there), UDP trackers are not tried at all,
// and with an interface that has no address nothing is sent over the default route as a fallback.
func TestTrackerCheckUsesTorrentPath(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	up := newCountingHTTP(t)
	udpPort, udpPackets := udpTracker(t, false)

	t.Run("socks5", func(t *testing.T) {
		sx := startSocks(t, "u", "p")
		path := newFakePath(socksRoute(sx))
		d := e.downloader(func(o *Options) { o.Path = path; o.PollInterval = time.Hour })
		d.tc.source = func(context.Context) map[string][]string {
			return map[string][]string{"j": {up.URL + "/announce", "udp://127.0.0.1:" + strconv.Itoa(udpPort) + "/announce"}}
		}
		c, err := d.CheckTrackers(ctx)
		if err != nil {
			t.Fatal(err)
		}
		targets, logins := sx.seen()
		if len(targets) != 1 || targets[0] != up.hostport() || len(logins) != 1 {
			t.Fatalf("the proxy saw targets %v and logins %v, want the tracker %s once", targets, logins, up.hostport())
		}
		if h, ok := hostResult(c, "http", "127.0.0.1", mustPort(t, up.URL)); !ok || h.Result != HostReachable {
			t.Errorf("http tracker through the proxy: %+v", c.Hosts)
		}
		var udp TrackerHost
		for _, h := range c.Hosts {
			if h.Scheme == "udp" {
				udp = h
			}
		}
		if udp.Result != HostNotCheckable || udpPackets.Load() != 0 {
			t.Errorf("a UDP tracker cannot go through SOCKS5: %+v, %d packets sent", udp, udpPackets.Load())
		}
	})

	t.Run("interface without an address", func(t *testing.T) {
		before := up.hits.Load()
		path := newFakePath(torrentnet.Route{Mode: torrentnet.Interface, Iface: "wg0"}) // no address of either family
		d := e.downloader(func(o *Options) { o.Path = path; o.PollInterval = time.Hour })
		d.tc.source = func(context.Context) map[string][]string {
			return map[string][]string{"j": {up.URL + "/announce", "udp://127.0.0.1:" + strconv.Itoa(udpPort) + "/announce"}}
		}
		c, err := d.CheckTrackers(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if up.hits.Load() != before || udpPackets.Load() != 0 {
			t.Fatalf("something left over the default route: %d http requests, %d udp packets", up.hits.Load()-before, udpPackets.Load())
		}
		if c.Count(HostReachable) != 0 || c.Count(HostFailed) != 2 {
			t.Errorf("both must fail: %+v", c.Hosts)
		}
	})

	t.Run("interface address", func(t *testing.T) {
		before := up.hits.Load()
		path := newFakePath(torrentnet.Route{Mode: torrentnet.Interface, Iface: "lo", IPv4: net.ParseIP("127.0.0.1")})
		d := e.downloader(func(o *Options) { o.Path = path; o.PollInterval = time.Hour })
		d.tc.source = func(context.Context) map[string][]string {
			return map[string][]string{"j": {up.URL + "/announce", "udp://127.0.0.1:" + strconv.Itoa(udpPort) + "/announce"}}
		}
		c, err := d.CheckTrackers(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if c.Count(HostReachable) != 2 || up.hits.Load() != before+1 || udpPackets.Load() != 1 {
			t.Errorf("both trackers answer from the bound address: %+v", c.Hosts)
		}
	})
}

func mustPort(t *testing.T, raw string) int {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	return n
}

type downPath struct{ mode torrentnet.Mode }

func (p downPath) Resolve(context.Context) (torrentnet.Route, error) {
	return torrentnet.Route{}, &torrentnet.DownError{Mode: p.mode, Reason: "the interface wg0 is down"}
}

// TestTrackerCheckSkippedWhenKilled: while the kill switch holds, the check sends nothing, no source
// of tracker addresses is read, and the result says so with a code and the mode of the path; when the
// path is up again the same call checks.
func TestTrackerCheckSkippedWhenKilled(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	up := newCountingHTTP(t)
	path := newFakePath(torrentnet.Route{Mode: torrentnet.Direct})
	d := e.downloader(func(o *Options) { o.Path = path; o.PollInterval = time.Hour })
	var read atomic.Int64
	d.tc.source = func(context.Context) map[string][]string {
		read.Add(1)
		return map[string][]string{"j": {up.URL + "/announce"}}
	}

	d.o.Path = downPath{mode: torrentnet.Interface}
	c, err := d.CheckTrackers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if c.State != TrackerCheckSkipped || c.Reason != TrackerSkipPathDown || c.Params["mode"] != "interface" || len(c.Hosts) != 0 {
		t.Fatalf("killed: %+v", c)
	}
	if strings.Contains(fmt.Sprintf("%+v", c), "wg0") {
		t.Errorf("the reason text of the path leaked into the result: %+v", c)
	}
	if up.hits.Load() != 0 || read.Load() != 0 {
		t.Fatalf("the kill switch held, yet %d requests were sent and the torrents were read %d times", up.hits.Load(), read.Load())
	}
	if l := d.LastTrackerCheck(); l.State != TrackerCheckSkipped {
		t.Errorf("last: %+v", l)
	}

	d.o.Path = path
	c, err = d.CheckTrackers(ctx)
	if err != nil || c.State != TrackerCheckDone || up.hits.Load() != 1 {
		t.Fatalf("path up: %+v %v, %d requests", c, err, up.hits.Load())
	}
}

// TestTrackerCheckBounded: at most trackerCheckParallel hosts are tried at once, at most maxTrackerHosts
// are looked at (the rest is counted), a second call within the minimum gap answers the kept result
// without a request, concurrent calls share one check, and a call after the gap checks again.
func TestTrackerCheckBounded(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	d := e.downloader(nil)
	lists := map[string][]string{}
	for i := 0; i < maxTrackerHosts+36; i++ {
		lists[fmt.Sprintf("j%d", i)] = []string{fmt.Sprintf("http://tracker%03d.example.org/announce", i)}
	}
	d.tc.source = func(context.Context) map[string][]string { return lists }

	var cur, peak, calls atomic.Int64
	d.tc.probe = func(ctx context.Context, _ torrentnet.Route, _ TrackerHost) string {
		n := cur.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		calls.Add(1)
		select {
		case <-time.After(5 * time.Millisecond):
		case <-ctx.Done():
		}
		cur.Add(-1)
		return HostReachable
	}
	var clk atomic.Int64
	base := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	d.tc.now = func() time.Time { return base.Add(time.Duration(clk.Load())) }

	// Ten callers at once make one check.
	var wg sync.WaitGroup
	res := make([]TrackerCheck, 10)
	for i := range res {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := d.CheckTrackers(ctx)
			if err != nil {
				t.Error(err)
			}
			res[i] = c
		}()
	}
	wg.Wait()
	if calls.Load() != maxTrackerHosts {
		t.Fatalf("%d probes for ten callers; want one check of %d hosts", calls.Load(), maxTrackerHosts)
	}
	if p := peak.Load(); p > trackerCheckParallel || p < 2 {
		t.Errorf("peak concurrency %d, want 2..%d", p, trackerCheckParallel)
	}
	fresh := 0
	for _, c := range res {
		if !c.Cached {
			fresh++
		}
		if len(c.Hosts) != maxTrackerHosts || c.Unchecked != 36 {
			t.Fatalf("hosts %d unchecked %d", len(c.Hosts), c.Unchecked)
		}
	}
	if fresh != 1 {
		t.Errorf("%d callers got a new check, want 1", fresh)
	}

	// Within the gap: the kept result, no probe.
	clk.Store(int64(trackerCheckEvery - time.Second))
	c, _ := d.CheckTrackers(ctx)
	if !c.Cached || calls.Load() != maxTrackerHosts {
		t.Fatalf("within the gap: cached %v, %d probes", c.Cached, calls.Load())
	}
	if c.NextAt.Sub(base) != trackerCheckEvery {
		t.Errorf("next at %v", c.NextAt)
	}
	if l := d.LastTrackerCheck(); len(l.Hosts) != maxTrackerHosts {
		t.Errorf("last: %d hosts", len(l.Hosts))
	}

	// After it: a new check.
	clk.Store(int64(trackerCheckEvery + time.Second))
	c, _ = d.CheckTrackers(ctx)
	if c.Cached || calls.Load() != 2*maxTrackerHosts {
		t.Fatalf("after the gap: cached %v, %d probes", c.Cached, calls.Load())
	}
}

// TestTrackerCheckNeverBeforeFirst: without a check the kept result says so and holds no host.
func TestTrackerCheckNeverBeforeFirst(t *testing.T) {
	d := newEnv(t).downloader(nil)
	if c := d.LastTrackerCheck(); c.State != TrackerCheckNever || len(c.Hosts) != 0 || !c.NextAt.IsZero() {
		t.Fatalf("%+v", c)
	}
}

// TestTrackerCheckReadsActiveTorrentsOnly: the addresses come from the torrents in the client, with the
// list the user made of them; a job that is not in the client is not looked at.
func TestTrackerCheckReadsActiveTorrentsOnly(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	d := e.downloader(nil)
	magnet := func(ih string, tr ...string) string {
		m := "magnet:?xt=urn:btih:" + ih
		for _, u := range tr {
			m += "&tr=" + url.QueryEscape(u)
		}
		return m
	}
	ihA, ihB, ihC := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	a := e.newJob(job.TorrentSource{Input: job.TorrentMagnet, Magnet: magnet(ihA, "http://one.example.org:8080/announce?k=s"), InfoHash: ihA})
	b := e.newJob(job.TorrentSource{Input: job.TorrentMagnet, Magnet: magnet(ihB, "http://two.example.org/announce"), InfoHash: ihB, Trackers: [][]string{{"http://edited.example.org:81/a"}}})
	idle := e.newJob(job.TorrentSource{Input: job.TorrentMagnet, Magnet: magnet(ihC, "http://idle.example.org/announce"), InfoHash: ihC})
	d.mu.Lock()
	d.tors = map[string]*liveTorrent{a.ID: {id: a.ID}, b.ID: {id: b.ID}}
	d.mu.Unlock()

	var seen []string
	var seenMu sync.Mutex
	d.tc.probe = func(_ context.Context, _ torrentnet.Route, h TrackerHost) string {
		seenMu.Lock()
		defer seenMu.Unlock()
		seen = append(seen, fmt.Sprintf("%s://%s:%d", h.Scheme, h.Host, h.Port))
		return HostReachable
	}
	c, err := d.CheckTrackers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(seen)
	want := []string{"http://edited.example.org:81", "http://one.example.org:8080"}
	if fmt.Sprint(seen) != fmt.Sprint(want) || c.Torrents != 2 {
		t.Fatalf("looked at %v (%d torrents), want %v; the idle job %s must not be read", seen, c.Torrents, want, idle.ID)
	}
}
