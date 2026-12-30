package torrentdl

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// The check of all trackers of the active torrents (GONZBD-347).
//
// It answers one question for a Diagnostics row: which trackers of the torrents in the client answer
// at all. Every tracker address of every torrent in the client is reduced to scheme, host and port, the
// torrents are counted per such group, and each group is tried once:
//
//   - http and https: a HEAD request to the root of the origin ("/"), any HTTP answer counts as reachable.
//   - udp: the connect request of BEP 15; a valid answer is reachable, an ICMP refusal is refused.
//
// The announce path and the query (where a private tracker keeps the passkey) are never sent, kept or
// shown: only the host, the port and the scheme leave the grouping. The addresses are untrusted input
// (a .torrent or a magnet link names them), so only http, https and udp addresses with a host and a
// usable port are looked at, the list is capped, and every connection runs under the address policy
// of the client.
//
// The requests go where every tracker request of the client goes (netroute.go): the interface's address
// in interface mode, the SOCKS5 proxy in SOCKS5 mode (UDP trackers cannot, so they are "not_checkable"
// there, as the client does not use them either), the default route only in direct mode. Nothing is sent
// while the path is down: the kill switch holds, and the result says so. The result is kept, and a new
// check within trackerCheckEvery answers the kept one, so the button cannot make the app hit trackers
// over and over. Hosts are tried at most trackerCheckParallel at a time.

// Limits of a check.
const (
	// trackerCheckEvery is the shortest time between two checks that touch the network.
	trackerCheckEvery = 30 * time.Second
	// trackerCheckParallel is how many hosts are tried at once.
	trackerCheckParallel = 8
	// trackerCheckHostTimeout bounds the try of one host; trackerCheckTotal bounds the whole check.
	trackerCheckHostTimeout = 8 * time.Second
	trackerCheckTotal       = 45 * time.Second
	// maxTrackerHosts is how many host groups one check looks at; the others are not checked.
	maxTrackerHosts = 64
	// maxTrackerURL bounds the length of an address that is looked at.
	maxTrackerURL = 2048
)

// States of a TrackerCheck.
const (
	TrackerCheckNever   = "never"   // no check was made since start
	TrackerCheckDone    = "checked" // the hosts were tried
	TrackerCheckSkipped = "skipped" // nothing was sent; Reason says why
)

// Reasons a check was skipped (TrackerCheck.Reason); codes for the web app to word.
const (
	// TrackerSkipPathDown: the torrent network path is down, so the kill switch holds. The mode is the param "mode".
	TrackerSkipPathDown = "path_down"
)

// Results of one host. They are codes, never text.
const (
	HostReachable    = "reachable"     // it answered
	HostTimedOut     = "timed_out"     // no answer in time
	HostRefused      = "refused"       // the connection was refused
	HostUnresolved   = "unresolved"    // the name did not resolve
	HostFailed       = "failed"        // another failure (a TLS error, a refusal by the address policy, a bad answer)
	HostNotCheckable = "not_checkable" // this route cannot carry that kind of tracker (UDP through SOCKS5)
)

// TrackerHost is one tracker host and what the check found.
type TrackerHost struct {
	// Scheme is "http", "https" or "udp"; Host is the name or address and Port the port. Nothing of the
	// announce path or its query is kept.
	Scheme string
	Host   string
	Port   int
	// Torrents is how many active torrents name a tracker on this host.
	Torrents int
	// Result is one of the Host* codes; CheckedAt is when it was found.
	Result    string
	CheckedAt time.Time
}

// TrackerCheck is the result of a check of all trackers of the active torrents.
type TrackerCheck struct {
	// State is TrackerCheckNever, TrackerCheckDone or TrackerCheckSkipped.
	State string
	// Reason and Params say why a check was skipped.
	Reason string
	Params map[string]string
	// At is when the check ran (or was skipped).
	At time.Time
	// Hosts are the host groups, the ones that do not answer first.
	Hosts []TrackerHost
	// Torrents is how many active torrents have a tracker that was looked at.
	Torrents int
	// Unchecked is how many host groups were left out because of the cap of maxTrackerHosts.
	Unchecked int
	// Cached is true when this is the kept result of an earlier check and not a new one.
	Cached bool
	// NextAt is the earliest time a new check touches the network again.
	NextAt time.Time
}

// Count returns how many hosts have result.
func (c TrackerCheck) Count(result string) int {
	n := 0
	for _, h := range c.Hosts {
		if h.Result == result {
			n++
		}
	}
	return n
}

// trackerChecker is the state of the checks; the zero value is usable.
type trackerChecker struct {
	run  sync.Mutex // one check at a time
	mu   sync.Mutex
	last TrackerCheck
	// netAt is when the last check that touched the network ended.
	netAt time.Time

	// Seams for the tests; nil is the real thing.
	source func(ctx context.Context) map[string][]string
	probe  func(ctx context.Context, rt torrentnet.Route, h TrackerHost) string
	now    func() time.Time
	// hostTimeout replaces trackerCheckHostTimeout when set.
	hostTimeout time.Duration
}

func (c *trackerChecker) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

// LastTrackerCheck returns the kept result of the last check, without touching the network.
func (d *Downloader) LastTrackerCheck() TrackerCheck {
	d.tc.mu.Lock()
	defer d.tc.mu.Unlock()
	return d.tc.view()
}

func (c *trackerChecker) view() TrackerCheck {
	out := c.last
	if out.State == "" {
		out.State = TrackerCheckNever
	}
	out.Hosts = append([]TrackerHost(nil), out.Hosts...)
	if !c.netAt.IsZero() {
		out.NextAt = c.netAt.Add(trackerCheckEvery)
	}
	return out
}

// CheckTrackers checks the trackers of the active torrents and keeps the result. Within
// trackerCheckEvery of the last check that touched the network it answers that result (Cached) and sends
// nothing. Concurrent calls share one check. It sends nothing while the network path is down.
func (d *Downloader) CheckTrackers(ctx context.Context) (TrackerCheck, error) {
	c := &d.tc
	c.run.Lock()
	defer c.run.Unlock()
	if err := ctx.Err(); err != nil {
		return TrackerCheck{}, err
	}
	now := c.clock()
	c.mu.Lock()
	if !c.netAt.IsZero() && now.Sub(c.netAt) < trackerCheckEvery && c.last.State == TrackerCheckDone {
		out := c.view()
		out.Cached = true
		c.mu.Unlock()
		return out, nil
	}
	c.mu.Unlock()

	rt, err := d.resolve(ctx)
	if err != nil {
		skipped := TrackerCheck{State: TrackerCheckSkipped, Reason: TrackerSkipPathDown, Params: map[string]string{}, At: now}
		var de *torrentnet.DownError
		if errors.As(err, &de) && de.Mode != "" {
			skipped.Params["mode"] = string(de.Mode)
		}
		c.mu.Lock()
		c.last = skipped
		out := c.view()
		c.mu.Unlock()
		return out, nil
	}

	tctx, cancel := context.WithTimeout(ctx, trackerCheckTotal)
	defer cancel()
	hosts, torrents, unchecked := groupTrackers(c.lists(tctx, d))
	res := TrackerCheck{State: TrackerCheckDone, At: now, Torrents: torrents, Unchecked: unchecked}
	res.Hosts = d.probeHosts(tctx, rt, hosts)
	if err := ctx.Err(); err != nil {
		return TrackerCheck{}, err // the caller went away: a half result is not kept
	}
	sortHosts(res.Hosts)
	c.mu.Lock()
	c.last, c.netAt = res, c.clock()
	out := c.view()
	c.mu.Unlock()
	return out, nil
}

// lists returns the tracker addresses of every torrent in the client, by job id.
func (c *trackerChecker) lists(ctx context.Context, d *Downloader) map[string][]string {
	if c.source != nil {
		return c.source(ctx)
	}
	d.mu.Lock()
	ids := make([]string, 0, len(d.tors))
	for id := range d.tors {
		ids = append(ids, id)
	}
	d.mu.Unlock()
	out := map[string][]string{}
	for _, id := range ids {
		src, err := d.o.Jobs.TorrentSource(ctx, id)
		if err != nil {
			continue
		}
		tiers, err := d.currentTiers(src)
		if err != nil {
			continue
		}
		for _, tier := range tiers {
			out[id] = append(out[id], tier...)
		}
	}
	return out
}

type hostKey struct {
	scheme, host string
	port         int
}

// parseTracker reduces a tracker address to its host group. It refuses what is not an http, https or
// udp address with a host and a usable port.
func parseTracker(raw string) (hostKey, bool) {
	if raw == "" || len(raw) > maxTrackerURL {
		return hostKey{}, false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return hostKey{}, false
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "udp4", "udp6":
		scheme = "udp"
	case "http", "https", "udp":
	default:
		return hostKey{}, false
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || len(host) > 253 {
		return hostKey{}, false
	}
	port := 0
	if p := u.Port(); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			return hostKey{}, false
		}
		port = n
	} else {
		switch scheme {
		case "http":
			port = 80
		case "https":
			port = 443
		default:
			return hostKey{}, false // a UDP tracker has no default port
		}
	}
	return hostKey{scheme: scheme, host: host, port: port}, true
}

// groupTrackers groups the addresses by host: how many torrents name each, how many torrents have a
// usable tracker, and how many groups the cap left out. The groups kept are those of the most torrents.
func groupTrackers(lists map[string][]string) (hosts []TrackerHost, torrents, unchecked int) {
	per := map[hostKey]map[string]struct{}{}
	counted := map[string]struct{}{}
	for id, urls := range lists {
		for _, raw := range urls {
			k, ok := parseTracker(raw)
			if !ok {
				continue
			}
			if per[k] == nil {
				per[k] = map[string]struct{}{}
			}
			per[k][id] = struct{}{}
			counted[id] = struct{}{}
		}
	}
	for k, ids := range per {
		hosts = append(hosts, TrackerHost{Scheme: k.scheme, Host: k.host, Port: k.port, Torrents: len(ids)})
	}
	sort.Slice(hosts, func(i, j int) bool {
		if hosts[i].Torrents != hosts[j].Torrents {
			return hosts[i].Torrents > hosts[j].Torrents
		}
		return hostLess(hosts[i], hosts[j])
	})
	if len(hosts) > maxTrackerHosts {
		unchecked = len(hosts) - maxTrackerHosts
		hosts = hosts[:maxTrackerHosts]
	}
	return hosts, len(counted), unchecked
}

func hostLess(a, b TrackerHost) bool {
	if a.Host != b.Host {
		return a.Host < b.Host
	}
	if a.Scheme != b.Scheme {
		return a.Scheme < b.Scheme
	}
	return a.Port < b.Port
}

// hostRank orders results for the listing: what needs a look comes first.
func hostRank(result string) int {
	switch result {
	case HostRefused:
		return 0
	case HostTimedOut:
		return 1
	case HostUnresolved:
		return 2
	case HostFailed:
		return 3
	case HostNotCheckable:
		return 4
	}
	return 5
}

func sortHosts(hs []TrackerHost) {
	sort.Slice(hs, func(i, j int) bool {
		if ri, rj := hostRank(hs[i].Result), hostRank(hs[j].Result); ri != rj {
			return ri < rj
		}
		if hs[i].Torrents != hs[j].Torrents {
			return hs[i].Torrents > hs[j].Torrents
		}
		return hostLess(hs[i], hs[j])
	})
}

// probeHosts tries every host, trackerCheckParallel at a time.
func (d *Downloader) probeHosts(ctx context.Context, rt torrentnet.Route, hosts []TrackerHost) []TrackerHost {
	probe := d.tc.probe
	if probe == nil {
		p := d.newProber(rt)
		defer p.close()
		probe = p.probe
	}
	sem := make(chan struct{}, trackerCheckParallel)
	var wg sync.WaitGroup
	for i := range hosts {
		sem <- struct{}{}
		wg.Add(1)
		go func(h *TrackerHost) {
			defer wg.Done()
			defer func() { <-sem }()
			to := trackerCheckHostTimeout
			if d.tc.hostTimeout > 0 {
				to = d.tc.hostTimeout
			}
			hc, cancel := context.WithTimeout(ctx, to)
			defer cancel()
			h.Result = probe(hc, rt, *h)
			h.CheckedAt = d.tc.clock()
		}(&hosts[i])
	}
	wg.Wait()
	return hosts
}

// prober tries hosts over the route of the torrent network.
type prober struct {
	d  *Downloader
	rt torrentnet.Route
	tr *http.Transport
}

func (d *Downloader) newProber(rt torrentnet.Route) *prober {
	p := &prober{d: d, rt: rt}
	tr := &http.Transport{DisableKeepAlives: true, TLSHandshakeTimeout: trackerCheckHostTimeout, ResponseHeaderTimeout: trackerCheckHostTimeout}
	switch rt.Mode {
	case torrentnet.SOCKS5:
		// As the client does it: the only connection it makes itself is the one to the proxy, which the
		// user named; the proxy reaches the tracker.
		nd := &net.Dialer{Timeout: 20 * time.Second}
		tr.DialContext = nd.DialContext
		proxyURL := rt.Proxy
		tr.Proxy = func(*http.Request) (*url.URL, error) { return proxyURL, nil }
	case torrentnet.Interface:
		tr.DialContext = d.dialer(&rt)
		tr.Proxy = d.o.Network.HTTPProxy
	default:
		tr.DialContext = d.dialer(nil)
		tr.Proxy = d.o.Network.HTTPProxy
	}
	p.tr = tr
	return p
}

func (p *prober) close() { p.tr.CloseIdleConnections() }

func (p *prober) probe(ctx context.Context, rt torrentnet.Route, h TrackerHost) string {
	addr := net.JoinHostPort(h.Host, strconv.Itoa(h.Port))
	if h.Scheme == "udp" {
		if rt.Mode == torrentnet.SOCKS5 {
			return HostNotCheckable
		}
		return p.probeUDP(ctx, rt, addr)
	}
	client := &http.Client{
		Transport:     p.tr,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, h.Scheme+"://"+addr+"/", nil)
	if err != nil {
		return HostFailed
	}
	resp, err := client.Do(req)
	if err != nil {
		return classifyDialError(err)
	}
	_ = resp.Body.Close()
	return HostReachable
}

// udpMagic is the protocol id of the connect request of BEP 15.
const udpMagic = 0x41727101980

func (p *prober) probeUDP(ctx context.Context, rt torrentnet.Route, addr string) string {
	var local *torrentnet.Route
	if rt.Mode == torrentnet.Interface {
		local = &rt
	}
	conn, err := p.d.dialer(local)(ctx, "udp", addr)
	if err != nil {
		return classifyDialError(err)
	}
	defer func() { _ = conn.Close() }()
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	var txn [4]byte
	_, _ = rand.Read(txn[:])
	req := make([]byte, 16)
	binary.BigEndian.PutUint64(req[0:], udpMagic)
	binary.BigEndian.PutUint32(req[8:], 0) // action: connect
	copy(req[12:], txn[:])
	if _, err := conn.Write(req); err != nil {
		return classifyDialError(err)
	}
	buf := make([]byte, 64)
	n, err := conn.Read(buf)
	if err != nil {
		return classifyDialError(err)
	}
	if n < 8 || string(buf[4:8]) != string(txn[:]) {
		return HostFailed
	}
	if a := binary.BigEndian.Uint32(buf[0:4]); a != 0 && a != 3 { // connect answer, or an error answer
		return HostFailed
	}
	return HostReachable
}

// classifyDialError turns the error of a try into a result code. Its text is never kept: it can hold the
// address that was tried.
func classifyDialError(err error) string {
	var ne net.Error
	var dns *net.DNSError
	switch {
	case errors.Is(err, syscall.ECONNREFUSED):
		return HostRefused
	case errors.As(err, &dns) && dns.IsNotFound:
		return HostUnresolved
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()):
		return HostTimedOut
	}
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "refused"):
		return HostRefused
	case strings.Contains(s, "no such host"):
		return HostUnresolved
	case strings.Contains(s, "timed out") || strings.Contains(s, "deadline exceeded") || strings.Contains(s, "i/o timeout"):
		return HostTimedOut
	}
	return HostFailed
}
