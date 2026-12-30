// Package nntptest provides an in-process NNTP server with fault injection
// and a deterministic release generator, for tests of the download path.
package nntptest

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/big"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Options configures a Server. The zero value serves nothing over plain TCP.
type Options struct {
	// Articles maps message-id (without <>) to the article body exactly as
	// served: dot-stuffed, CRLF line endings, without the terminating ".".
	Articles map[string][]byte
	// Missing lists ids answered with 430 even when present in Articles.
	Missing map[string]bool
	// Removed lists ids answered "451 0 <id>", how some providers answer an
	// article they took down, even when present in Articles.
	Removed map[string]bool
	// Latency is the delay before each response.
	Latency time.Duration
	// DropAfterBytes closes a connection after it has been sent this many
	// bytes (0 = never).
	DropAfterBytes int
	// MaxConns rejects connections beyond this many concurrent ones with a
	// 502 greeting (0 = unlimited).
	MaxConns int
	// Username and Password, when Username is set, require AUTHINFO.
	Username, Password string
	// TLS serves TLS with a self-signed certificate; see Server.CertPool.
	TLS bool
	// NoPipelining makes the server close the connection when a client
	// sends a command before the previous response was fully read.
	NoPipelining bool
	// ArticleFunc, when set, supplies articles not found in Articles. It is
	// called concurrently and must be safe for that. Returning false answers
	// 430. It lets a benchmark serve gigabytes without holding them.
	ArticleFunc func(id string) ([]byte, bool)
	// BytesPerSec caps the send rate of each connection (0 = unlimited),
	// modelling a provider's per-connection speed limit.
	BytesPerSec int
	// ClockOffset is added to the clock the DATE command answers with.
	ClockOffset time.Duration
	// Error500, when set, is asked before a BODY or ARTICLE is answered, with
	// the verb, the id and how many earlier requests of that verb the id had
	// (0 for the first); true answers "500 command not recognized" and keeps
	// the connection, as some providers do for a random request. It is called
	// concurrently and must be safe for that.
	Error500 func(verb, id string, n int) bool
	// DropBody, when set, is asked before a BODY is answered, with the id and
	// how many earlier BODY requests the id had (0 for the first); true sends
	// the status line and the first half of the article, then closes the
	// connection, as a server that drops mid-article does. Unlike
	// DropAfterBytes it depends on the article and the try, not on how the
	// requests happen to be spread over connections, so a test can bound how
	// often one article fails. It is called concurrently and must be safe for
	// that.
	DropBody func(id string, n int) bool
	// Gauge, when set, counts the served connections of every server that
	// shares it, so a test can assert the most connections open at once across
	// several servers (the endpoints of one account).
	Gauge *Gauge
}

// Gauge counts connections open at once across servers.
type Gauge struct {
	mu       sync.Mutex
	cur, top int
	// Limit, when above zero, makes every server sharing the gauge refuse
	// connections beyond that many open at once across all of them with a 502
	// greeting, as a provider does for an account.
	Limit   int
	refused int
}

// Refused is how many connections the limit turned away.
func (g *Gauge) Refused() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.refused
}

// admit counts a connection unless the limit is reached.
func (g *Gauge) admit() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Limit > 0 && g.cur >= g.Limit {
		g.refused++
		return false
	}
	g.cur++
	g.top = max(g.top, g.cur)
	return true
}

// Max is the most connections that were open at the same time.
func (g *Gauge) Max() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.top
}

func (g *Gauge) add(d int) {
	g.mu.Lock()
	g.cur += d
	g.top = max(g.top, g.cur)
	g.mu.Unlock()
}

// Stats is a snapshot of what the server has seen.
type Stats struct {
	Connections        int            // connections accepted, including rejected ones
	MaxConcurrentConns int            // high-water mark of simultaneously served connections
	Commands           map[string]int // upper-cased verb -> count
	BodyRequests       map[string]int // message-id -> BODY count
	// MaxOutstanding is the high-water mark of commands received on one
	// connection whose response had not yet been fully sent.
	MaxOutstanding int
	// BytesSent is the total written to clients, which is what the clients
	// read from their sockets (protocol overhead included).
	BytesSent int64
}

// Server is a running test NNTP server.
type Server struct {
	o    Options
	ln   net.Listener
	pool *x509.CertPool

	done      chan struct{}
	closeOnce sync.Once
	wg        sync.WaitGroup

	sent atomic.Int64

	mu     sync.Mutex
	active int
	conns  map[net.Conn]struct{}
	stats  Stats
	// verbIDs counts the requests per verb and id, for Error500.
	verbIDs map[string]int
}

// NewServer starts a server on 127.0.0.1:0 that is closed when t finishes.
func NewServer(t testing.TB, o Options) *Server {
	t.Helper()
	s, err := Listen(o)
	if err != nil {
		t.Fatalf("nntptest: %v", err)
	}
	t.Cleanup(s.Close)
	return s
}

// Listen starts a server on 127.0.0.1:0. The caller must Close it. It is
// NewServer for programs that are not tests, such as the benchmark harness.
func Listen(o Options) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}
	s := &Server{
		o:       o,
		done:    make(chan struct{}),
		conns:   map[net.Conn]struct{}{},
		stats:   Stats{Commands: map[string]int{}, BodyRequests: map[string]int{}},
		verbIDs: map[string]int{},
	}
	if o.TLS {
		cert, pool, err := selfSigned()
		if err != nil {
			_ = ln.Close()
			return nil, fmt.Errorf("certificate: %w", err)
		}
		s.pool = pool
		ln = tls.NewListener(ln, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
	}
	s.ln = ln
	s.wg.Add(1)
	go s.acceptLoop()
	return s, nil
}

// Addr returns the listen address as host:port.
func (s *Server) Addr() string { return s.ln.Addr().String() }

// CertPool returns a pool trusting the server's certificate (nil without TLS).
func (s *Server) CertPool() *x509.CertPool { return s.pool }

// Close stops the server and closes every connection. It is idempotent.
func (s *Server) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
		_ = s.ln.Close()
		s.mu.Lock()
		for c := range s.conns {
			_ = c.Close()
		}
		s.mu.Unlock()
	})
	s.wg.Wait()
}

// DropConns closes every currently open client connection from the server
// side, as an idle timeout or a restart would. The listener keeps running.
func (s *Server) DropConns() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.conns {
		_ = c.Close()
	}
}

// Stats returns a copy of the counters.
func (s *Server) Stats() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.stats
	st.BytesSent = s.sent.Load()
	st.Commands = make(map[string]int, len(s.stats.Commands))
	for k, v := range s.stats.Commands {
		st.Commands[k] = v
	}
	st.BodyRequests = make(map[string]int, len(s.stats.BodyRequests))
	for k, v := range s.stats.BodyRequests {
		st.BodyRequests[k] = v
	}
	return st
}

func selfSigned() (tls.Certificate, *x509.CertPool, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "nntptest"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		DNSNames:              []string{"localhost"},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return tls.Certificate{}, nil, err
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, pool, nil
}

func (s *Server) acceptLoop() {
	defer s.wg.Done()
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		s.mu.Lock()
		s.stats.Connections++
		reject := s.o.MaxConns > 0 && s.active >= s.o.MaxConns
		if !reject && s.o.Gauge != nil && !s.o.Gauge.admit() {
			reject = true
		}
		if !reject {
			s.active++
			if s.active > s.stats.MaxConcurrentConns {
				s.stats.MaxConcurrentConns = s.active
			}
		}
		s.conns[c] = struct{}{}
		s.mu.Unlock()
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer func() {
				// The shared gauge drops before the socket closes, so a client
				// that sees the hang-up and dials again never counts as one
				// more than the connections the test allows.
				if !reject && s.o.Gauge != nil {
					s.o.Gauge.add(-1)
				}
				_ = c.Close()
				s.mu.Lock()
				delete(s.conns, c)
				if !reject {
					s.active--
				}
				s.mu.Unlock()
			}()
			if reject {
				_ = c.SetWriteDeadline(time.Now().Add(2 * time.Second))
				_, _ = c.Write([]byte("502 Too many connections\r\n"))
				return
			}
			s.serve(c)
		}()
	}
}

// limitWriter forwards writes until the byte budget is spent, then closes the
// connection mid-write, which is how a dropped connection looks to a client.
type limitWriter struct {
	c      net.Conn
	budget int // remaining bytes; <0 means unlimited
	sent   *atomic.Int64
	rate   int       // bytes per second; 0 = unlimited
	next   time.Time // earliest time the next write may start (rate limiting)
}

func (w *limitWriter) Write(p []byte) (int, error) {
	if w.rate > 0 {
		now := time.Now()
		if w.next.After(now) {
			time.Sleep(w.next.Sub(now))
		} else {
			w.next = now
		}
		w.next = w.next.Add(time.Duration(float64(len(p)) / float64(w.rate) * float64(time.Second)))
	}
	if w.budget < 0 {
		n, err := w.c.Write(p)
		w.sent.Add(int64(n))
		return n, err
	}
	if len(p) <= w.budget {
		w.budget -= len(p)
		n, err := w.c.Write(p)
		w.sent.Add(int64(n))
		return n, err
	}
	n, _ := w.c.Write(p[:w.budget])
	w.sent.Add(int64(n))
	w.budget = 0
	_ = w.c.Close()
	return n, net.ErrClosed
}

type session struct {
	s       *Server
	c       net.Conn
	br      *bufio.Reader
	bw      *bufio.Writer
	authed  bool
	pending string
	out     int // commands received and not yet answered; guarded by s.mu
}

// request is one received command line and when it arrived.
type request struct {
	fields []string
	at     time.Time
}

func (s *Server) serve(c net.Conn) {
	lw := &limitWriter{c: c, budget: -1, sent: &s.sent, rate: s.o.BytesPerSec}
	if s.o.DropAfterBytes > 0 {
		lw.budget = s.o.DropAfterBytes
	}
	ss := &session{s: s, c: c, br: bufio.NewReader(c), bw: bufio.NewWriterSize(lw, 32<<10), authed: s.o.Username == ""}
	ss.reply("200 nntptest ready\r\n")
	if ss.flush() != nil {
		return
	}
	// Commands are read concurrently with handling so the server can count
	// how many are outstanding and so Latency models a round trip: a command
	// is answered Latency after it arrived, not Latency after the previous
	// answer, which is what lets a pipelining client gain throughput.
	reqs := make(chan request, 4096)
	s.wg.Add(1)
	go ss.readLoop(reqs)
	for r := range reqs {
		verb := strings.ToUpper(r.fields[0])
		s.mu.Lock()
		s.stats.Commands[verb]++
		s.mu.Unlock()
		if s.o.Latency > 0 {
			t := time.NewTimer(time.Until(r.at.Add(s.o.Latency)))
			select {
			case <-t.C:
			case <-s.done:
				t.Stop()
				return
			}
		}
		// The command stops counting as outstanding when its answer starts:
		// decrementing after the flush let a fast client send its next
		// command before the counter dropped and be overcounted.
		s.mu.Lock()
		ss.out--
		s.mu.Unlock()
		ok := ss.handle(verb, r.fields[1:]) && ss.flush() == nil
		if !ok {
			return
		}
	}
}

func (ss *session) readLoop(reqs chan<- request) {
	s := ss.s
	defer s.wg.Done()
	defer close(reqs)
	for {
		line, err := ss.br.ReadString('\n')
		if err != nil {
			return
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		s.mu.Lock()
		ss.out++
		if ss.out > s.stats.MaxOutstanding {
			s.stats.MaxOutstanding = ss.out
		}
		prev := ss.out > 1
		s.mu.Unlock()
		if s.o.NoPipelining && (prev || ss.pipelined()) {
			_ = ss.c.Close()
			return
		}
		select {
		case reqs <- request{fields: fields, at: time.Now()}:
		case <-s.done:
			return
		}
	}
}

// pipelined reports whether the client has already sent more data than the
// one command being handled.
func (ss *session) pipelined() bool {
	if ss.br.Buffered() > 0 {
		return true
	}
	_ = ss.c.SetReadDeadline(time.Now().Add(2 * time.Millisecond))
	_, err := ss.br.Peek(1)
	_ = ss.c.SetReadDeadline(time.Time{})
	return err == nil
}

func (ss *session) reply(s string) { _, _ = ss.bw.WriteString(s) }

func (ss *session) flush() error { return ss.bw.Flush() }

// handle runs one command and reports whether the session continues.
func (ss *session) handle(verb string, args []string) bool {
	switch verb {
	case "QUIT":
		ss.reply("205 bye\r\n")
		_ = ss.flush()
		return false
	case "CAPABILITIES":
		ss.reply("101 Capability list:\r\nVERSION 2\r\nREADER\r\nAUTHINFO USER\r\n.\r\n")
	case "DATE":
		ss.reply("111 " + time.Now().Add(ss.s.o.ClockOffset).UTC().Format("20060102150405") + "\r\n")
	case "MODE":
		ss.reply("200 reader mode\r\n")
	case "AUTHINFO":
		ss.authinfo(args)
	case "BODY", "ARTICLE", "STAT":
		if !ss.authed {
			ss.reply("480 authentication required\r\n")
			return true
		}
		ss.article(verb, args)
	default:
		ss.reply("500 unknown command\r\n")
	}
	return true
}

func (ss *session) authinfo(args []string) {
	if len(args) < 2 {
		ss.reply("501 syntax error\r\n")
		return
	}
	o := ss.s.o
	switch strings.ToUpper(args[0]) {
	case "USER":
		ss.pending = args[1]
		if o.Username == "" {
			ss.reply("281 no authentication needed\r\n")
			return
		}
		ss.reply("381 password required\r\n")
	case "PASS":
		if ss.pending == "" {
			ss.reply("482 USER first\r\n")
			return
		}
		if o.Username != "" && (ss.pending != o.Username || args[1] != o.Password) {
			ss.reply("481 authentication failed\r\n")
			return
		}
		ss.authed = true
		ss.reply("281 authentication accepted\r\n")
	default:
		ss.reply("501 syntax error\r\n")
	}
}

func (ss *session) article(verb string, args []string) {
	s := ss.s
	if len(args) != 1 || !strings.HasPrefix(args[0], "<") || !strings.HasSuffix(args[0], ">") {
		ss.reply("412 no newsgroup selected\r\n")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(args[0], "<"), ">")
	s.mu.Lock()
	if verb == "BODY" {
		s.stats.BodyRequests[id]++
	}
	n := s.verbIDs[verb+" "+id]
	s.verbIDs[verb+" "+id] = n + 1
	s.mu.Unlock()
	if (verb == "BODY" || verb == "ARTICLE") && s.o.Error500 != nil && s.o.Error500(verb, id, n) {
		ss.reply("500 command not recognized\r\n")
		return
	}
	body, ok := s.o.Articles[id]
	if !ok && s.o.ArticleFunc != nil {
		body, ok = s.o.ArticleFunc(id)
	}
	if s.o.Removed[id] {
		fmt.Fprintf(ss.bw, "451 0 <%s>\r\n", id)
		return
	}
	if !ok || s.o.Missing[id] {
		ss.reply("430 no such article\r\n")
		return
	}
	switch verb {
	case "STAT":
		fmt.Fprintf(ss.bw, "223 0 <%s>\r\n", id)
	case "BODY":
		fmt.Fprintf(ss.bw, "222 0 <%s>\r\n", id)
		if s.o.DropBody != nil && s.o.DropBody(id, n) {
			_, _ = ss.bw.Write(body[:len(body)/2])
			_ = ss.bw.Flush()
			_ = ss.c.Close()
			return
		}
		_, _ = ss.bw.Write(body)
		ss.reply(".\r\n")
	case "ARTICLE":
		fmt.Fprintf(ss.bw, "220 0 <%s>\r\nMessage-ID: <%s>\r\nSubject: nntptest\r\n\r\n", id, id)
		_, _ = ss.bw.Write(body)
		ss.reply(".\r\n")
	}
}
