package torrentdl

import (
	"context"
	"errors"
	"net"
	"os"
	"sync"
	"time"

	"github.com/anacrolix/torrent"

	"github.com/piwi3910/gonzo/internal/torrentnet"
)

// session is one torrent client for as long as the network path stays the same and a torrent job
// uses it. A session ends when the last job releases it, when the path goes down (the kill switch),
// or when the route, the port or the port mapping changes. Jobs of a session that ended before they
// finished continue in the next one from their checkpoint.
type session struct {
	cl      *torrent.Client
	route   torrentnet.Route
	port    int
	mapping bool
	peering Peering // what the client was made with; it differs from the settings after a change (RestartRequired)
	refs    int     // guarded by Downloader.mu

	once sync.Once
	// dead is closed when the client is closed; why (read after dead) is the *pathError of a stop
	// caused by the path or the settings, nil when the last job left.
	dead chan struct{}
	why  error
	log  func(error)
}

func (s *session) close(why error) {
	s.once.Do(func() {
		s.why = why
		errs := s.cl.Close()
		close(s.dead)
		for _, err := range errs {
			s.log(err)
		}
	})
}

// pathError ends a run before it finished, because the session it ran in ended: the path is down
// (down), or the settings changed and the client has to be made again.
type pathError struct {
	down   bool
	reason string
}

func (e *pathError) Error() string {
	if e.down {
		return "the torrent network path is down: " + e.reason
	}
	return "the torrent network settings changed"
}

// resolve asks the path where traffic may go, and keeps the answer for PathDown and the status.
func (d *Downloader) resolve(ctx context.Context) (torrentnet.Route, error) {
	if d.o.Path == nil {
		return torrentnet.Route{Mode: torrentnet.Direct}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	rt, err := d.o.Path.Resolve(ctx)
	why, code := "", ""
	var params map[string]any
	if err != nil {
		why, code = err.Error(), "unknown"
		var de *torrentnet.DownError
		if errors.As(err, &de) {
			why, code, params = de.Reason, de.Code, de.Params
		}
	}
	d.mu.Lock()
	was := d.pathDown
	d.pathDown, d.pathAt = why, time.Now()
	d.mu.Unlock()
	if (was == "") != (why == "") && d.o.OnPath != nil {
		d.o.OnPath(PathChange{Down: why != "", Reason: why, Code: code, Params: params})
	}
	return rt, err
}

// PathDown reports whether the torrents must wait for the configured network path, and why: it was found
// down at the last look, or it was not looked at yet. Until the first look a path that may be down cannot
// be told from one that is up, and the kill switch (GONZBD-230) must not let a job start on a guess, so
// that counts as down. It reads memory only. Without a path (direct traffic) nothing waits.
func (d *Downloader) PathDown() (reason string, down bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.pathDown == "" && d.o.Path != nil && d.pathAt.IsZero() {
		return "the network path has not been checked yet", true
	}
	return d.pathDown, d.pathDown != ""
}

// Start starts the look at the network path: every PollInterval, until ctx ends or Close. It stops the
// client when the path is down or its settings changed. Run starts it too when it was not.
func (d *Downloader) Start(ctx context.Context) {
	d.mu.Lock()
	if d.watching {
		d.mu.Unlock()
		return
	}
	d.watching = true
	d.watchCtx, d.stop = context.WithCancel(ctx)
	wctx := d.watchCtx
	d.mu.Unlock()
	go func() {
		tk := time.NewTicker(d.o.PollInterval)
		defer tk.Stop()
		for {
			d.Refresh(wctx)
			select {
			case <-wctx.Done():
				return
			case <-tk.C:
			}
		}
	}()
}

// Close stops the look at the network path. The client is closed by the last job that leaves.
func (d *Downloader) Close() {
	d.mu.Lock()
	stop := d.stop
	d.mu.Unlock()
	if stop != nil {
		stop()
	}
}

// Refresh looks at the path now and, when it is down or changed, stops the client.
func (d *Downloader) Refresh(ctx context.Context) {
	rt, err := d.resolve(ctx)
	d.mu.Lock()
	s := d.sess
	d.mu.Unlock()
	if s == nil || ctx.Err() != nil {
		return
	}
	switch {
	case err != nil:
		d.endSession(s, &pathError{down: true, reason: reasonOf(err)})
	case d.stale(s, rt):
		d.endSession(s, &pathError{})
	}
}

func reasonOf(err error) string {
	var de *torrentnet.DownError
	if errors.As(err, &de) {
		return de.Reason
	}
	return err.Error()
}

// stale says the session was made for other settings than the current ones.
func (d *Downloader) stale(s *session, rt torrentnet.Route) bool {
	return s.route.Key() != rt.Key() || s.port != d.listenPort() || s.mapping != d.mapping(rt)
}

func (d *Downloader) listenPort() int {
	if d.o.ListenPort == nil {
		return 0
	}
	return d.o.ListenPort()
}

// mapping reports whether UPnP and NAT-PMP are on for the route: only for the direct one.
func (d *Downloader) mapping(rt torrentnet.Route) bool {
	return rt.Mode == torrentnet.Direct && d.o.PortMapping != nil && d.o.PortMapping()
}

// endSession closes s, the kill switch: nothing the client had open stays open.
func (d *Downloader) endSession(s *session, why error) {
	d.mu.Lock()
	if d.sess == s {
		d.sess = nil
	}
	d.mu.Unlock()
	s.close(why)
}

// acquire returns the client's session, starting it when no torrent job has. With the path down it
// starts nothing and returns a *pathError: that is the fail-closed start. Every acquire is paired with
// a release; the last release stops the client. This is the only place that decides when the client
// (its listening sockets, DHT node and trackers) exists.
func (d *Downloader) acquire(ctx context.Context) (*session, error) {
	d.Start(context.Background())
	rt, err := d.resolve(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &pathError{down: true, reason: reasonOf(err)}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sess == nil {
		s, err := d.newSession(rt)
		if err != nil {
			return nil, err
		}
		d.sess = s
	}
	d.sess.refs++
	return d.sess, nil
}

func (d *Downloader) release(s *session) {
	d.mu.Lock()
	s.refs--
	last := s.refs <= 0
	if last && d.sess == s {
		d.sess = nil
	}
	d.mu.Unlock()
	if last {
		s.close(nil)
	}
}

func (d *Downloader) newSession(rt torrentnet.Route) (*session, error) {
	if err := os.MkdirAll(d.o.StateDir, 0o700); err != nil {
		return nil, fail("cannot create the torrent state folder: %s", err)
	}
	cfg := d.config(rt)
	d.down, d.up = cfg.DownloadRateLimiter, cfg.UploadRateLimiter
	cl, err := torrent.NewClient(cfg)
	if err != nil {
		return nil, fail("cannot start the torrent client (port %d): %s", cfg.ListenPort, err)
	}
	if err := d.after(cl, rt); err != nil {
		cl.Close()
		return nil, err
	}
	return &session{
		cl: cl, route: rt, port: d.listenPort(), mapping: d.mapping(rt), peering: d.peering(), dead: make(chan struct{}),
		log: func(err error) { d.log.Debug("torrentdl: closing the client", "err", err) },
	}, nil
}

// Status is what the settings page and the queue show about the network path.
type Status struct {
	// Mode is the configured route: direct, interface or socks5.
	Mode string
	// State is "direct" (no path is configured: the default route is used and the address is
	// exposed), "up" or "down" (the kill switch holds the torrents back).
	State string
	// Reason says why the path is down.
	Reason string
	// Route describes where traffic leaves from, without any credential.
	Route string
	// Running is whether the torrent client exists now (it does only while a torrent job runs).
	Running bool
}

// Status looks at the path now.
func (d *Downloader) Status(ctx context.Context) Status {
	rt, err := d.resolve(ctx)
	st := Status{Mode: string(torrentnet.Direct), State: "direct", Route: rt.Label(), Running: d.Running()}
	switch {
	case err != nil:
		var de *torrentnet.DownError
		if errors.As(err, &de) {
			st.Mode = string(de.Mode)
		}
		st.State, st.Reason, st.Route = "down", reasonOf(err), ""
	case rt.Mode != torrentnet.Direct:
		st.Mode, st.State = string(rt.Mode), "up"
	}
	return st
}

// PortCheck is what Gonzo can tell about the listening port without asking anyone outside.
type PortCheck struct {
	Port int
	// Result is "listening" (the client holds the port now), "free" (no client runs and the port can be
	// bound), "in_use" (another program holds it), "no_listener" (the SOCKS5 route has no listener),
	// "path_down" (the path is down, so nothing is bound) or "cannot_bind" (the port cannot be bound
	// for another reason).
	Result string
	// Listening is true when the client holds the port now.
	Listening bool
	// InboundSeen is how many peers connected to this client since Gonzo started: the only proof from
	// the outside there is without calling a service.
	InboundSeen int64
	// External is "not_checked": no external service is ever called, so whether the port is open from
	// the internet is not known.
	External string
}

// CheckPort reports on the listening port from inside.
func (d *Downloader) CheckPort(ctx context.Context) PortCheck {
	c := PortCheck{Port: d.listenPort(), External: "not_checked", InboundSeen: d.inbound.Load()}
	rt, err := d.resolve(ctx)
	d.mu.Lock()
	s := d.sess
	d.mu.Unlock()
	switch {
	case err != nil:
		c.Result = "path_down"
	case rt.Mode == torrentnet.SOCKS5:
		c.Result = "no_listener"
	case s != nil:
		c.Result, c.Listening = "listening", true
		if p := s.cl.LocalPort(); p != 0 {
			c.Port = p
		}
	default:
		c.Result = d.tryBind(rt, c.Port)
	}
	return c
}

// tryBind finds out whether the port can be bound on the address the client would listen on.
func (d *Downloader) tryBind(rt torrentnet.Route, port int) string {
	host := ""
	switch {
	case rt.IPv4 != nil:
		host = rt.IPv4.String()
	case rt.IPv6 != nil:
		host = rt.IPv6.String()
	case d.o.Network.ListenHost != nil:
		host = d.o.Network.ListenHost("tcp")
	}
	addr := net.JoinHostPort(host, itoa(port))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if isAddrInUse(err) {
			return "in_use"
		}
		return "cannot_bind"
	}
	_ = ln.Close()
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		if isAddrInUse(err) {
			return "in_use"
		}
		return "cannot_bind"
	}
	_ = pc.Close()
	return "free"
}
