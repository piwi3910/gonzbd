package nntptest

import (
	"bufio"
	"crypto/tls"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

type rawClient struct {
	t  *testing.T
	c  net.Conn
	br *bufio.Reader
}

func dialRaw(t *testing.T, s *Server) *rawClient {
	t.Helper()
	c, err := net.DialTimeout("tcp", s.Addr(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return &rawClient{t: t, c: c, br: bufio.NewReader(c)}
}

func (r *rawClient) line() string {
	r.t.Helper()
	_ = r.c.SetReadDeadline(time.Now().Add(3 * time.Second))
	l, err := r.br.ReadString('\n')
	if err != nil {
		r.t.Fatalf("read line: %v (got %q)", err, l)
	}
	return strings.TrimRight(l, "\r\n")
}

func (r *rawClient) send(cmd string) {
	r.t.Helper()
	if _, err := io.WriteString(r.c, cmd+"\r\n"); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rawClient) cmd(cmd string) string {
	r.t.Helper()
	r.send(cmd)
	return r.line()
}

// untilDot reads lines up to and excluding the lone "." terminator.
func (r *rawClient) untilDot() []string {
	r.t.Helper()
	var out []string
	for {
		l := r.line()
		if l == "." {
			return out
		}
		out = append(out, l)
	}
}

func smallRelease() Release {
	return GenerateRelease(1, ReleaseSpec{Name: "r", Files: []FileSpec{{Name: "a.bin", Size: 5000}}, ArticleSize: 2000})
}

func anyID(r Release) string {
	for id := range r.Articles {
		return id
	}
	return ""
}

// TestServerCommands fails if the server stops answering any of the commands
// the download path relies on, or stops dot-terminating multi-line replies.
func TestServerCommands(t *testing.T) {
	rel := smallRelease()
	id := anyID(rel)
	s := NewServer(t, Options{Articles: rel.Articles})
	c := dialRaw(t, s)
	if g := c.line(); !strings.HasPrefix(g, "200") {
		t.Fatalf("greeting %q", g)
	}
	c.send("CAPABILITIES")
	if l := c.line(); !strings.HasPrefix(l, "101") {
		t.Fatalf("capabilities %q", l)
	}
	if caps := c.untilDot(); len(caps) == 0 {
		t.Fatal("empty capability list")
	}
	if l := c.cmd("STAT <" + id + ">"); !strings.HasPrefix(l, "223") {
		t.Fatalf("stat %q", l)
	}
	c.send("BODY <" + id + ">")
	if l := c.line(); !strings.HasPrefix(l, "222") {
		t.Fatalf("body %q", l)
	}
	if got := strings.Join(c.untilDot(), "\r\n") + "\r\n"; got != string(rel.Articles[id]) {
		t.Fatal("served body differs from the article")
	}
	c.send("ARTICLE <" + id + ">")
	if l := c.line(); !strings.HasPrefix(l, "220") {
		t.Fatalf("article %q", l)
	}
	if !strings.HasSuffix(strings.Join(c.untilDot(), "\r\n")+"\r\n", string(rel.Articles[id])) {
		t.Fatal("ARTICLE reply does not end with the body")
	}
	if l := c.cmd("STAT <nope@x>"); !strings.HasPrefix(l, "430") {
		t.Fatalf("unknown id %q", l)
	}
	if l := c.cmd("FROB"); !strings.HasPrefix(l, "500") {
		t.Fatalf("unknown command %q", l)
	}
	if l := c.cmd("QUIT"); !strings.HasPrefix(l, "205") {
		t.Fatalf("quit %q", l)
	}
	st := s.Stats()
	if st.Commands["BODY"] != 1 || st.Commands["STAT"] != 2 || st.BodyRequests[id] != 1 {
		t.Fatalf("stats %+v", st)
	}
}

// TestServerAuth fails if the server serves articles without credentials or
// accepts a wrong password.
func TestServerAuth(t *testing.T) {
	rel := smallRelease()
	id := anyID(rel)
	s := NewServer(t, Options{Articles: rel.Articles, Username: "u", Password: "p"})
	c := dialRaw(t, s)
	c.line()
	if l := c.cmd("STAT <" + id + ">"); !strings.HasPrefix(l, "480") {
		t.Fatalf("unauthenticated stat %q", l)
	}
	if l := c.cmd("AUTHINFO PASS p"); !strings.HasPrefix(l, "482") {
		t.Fatalf("pass before user %q", l)
	}
	if l := c.cmd("AUTHINFO USER u"); !strings.HasPrefix(l, "381") {
		t.Fatalf("user %q", l)
	}
	if l := c.cmd("AUTHINFO PASS bad"); !strings.HasPrefix(l, "481") {
		t.Fatalf("bad pass %q", l)
	}
	c.cmd("AUTHINFO USER u")
	if l := c.cmd("AUTHINFO PASS p"); !strings.HasPrefix(l, "281") {
		t.Fatalf("good pass %q", l)
	}
	if l := c.cmd("STAT <" + id + ">"); !strings.HasPrefix(l, "223") {
		t.Fatalf("authenticated stat %q", l)
	}
}

// TestServerTLS fails if TLS mode stops serving over TLS or stops exposing a
// pool that validates its certificate.
func TestServerTLS(t *testing.T) {
	s := NewServer(t, Options{TLS: true})
	if s.CertPool() == nil {
		t.Fatal("no cert pool")
	}
	c, err := tls.Dial("tcp", s.Addr(), &tls.Config{RootCAs: s.CertPool(), MinVersion: tls.VersionTLS12})
	if err != nil {
		t.Fatalf("handshake with the server pool: %v", err)
	}
	defer func() { _ = c.Close() }()
	if l, err := bufio.NewReader(c).ReadString('\n'); err != nil || !strings.HasPrefix(l, "200") {
		t.Fatalf("greeting %q %v", l, err)
	}
	if _, err := tls.Dial("tcp", s.Addr(), &tls.Config{MinVersion: tls.VersionTLS12}); err == nil {
		t.Fatal("handshake succeeded without trusting the certificate")
	}
}

// TestFaultMissing fails if Missing stops overriding a present article.
func TestFaultMissing(t *testing.T) {
	rel := smallRelease()
	id := anyID(rel)
	s := NewServer(t, Options{Articles: rel.Articles, Missing: map[string]bool{id: true}})
	c := dialRaw(t, s)
	c.line()
	if l := c.cmd("BODY <" + id + ">"); !strings.HasPrefix(l, "430") {
		t.Fatalf("missing article answered %q", l)
	}
}

// TestFaultLatency fails if Latency stops delaying responses.
func TestFaultLatency(t *testing.T) {
	s := NewServer(t, Options{Latency: 150 * time.Millisecond})
	c := dialRaw(t, s)
	c.line()
	start := time.Now()
	c.cmd("MODE READER")
	if d := time.Since(start); d < 140*time.Millisecond {
		t.Fatalf("response after %v, want >= 150ms", d)
	}
}

// TestFaultDropAfterBytes fails if the connection survives past its byte
// budget or delivers more than the budget.
func TestFaultDropAfterBytes(t *testing.T) {
	rel := smallRelease()
	id := anyID(rel)
	s := NewServer(t, Options{Articles: rel.Articles, DropAfterBytes: 300})
	c := dialRaw(t, s)
	c.send("BODY <" + id + ">")
	_ = c.c.SetReadDeadline(time.Now().Add(3 * time.Second))
	got, err := io.ReadAll(c.br)
	if err != nil {
		t.Fatalf("expected a clean close, got %v", err)
	}
	if len(got) != 300 {
		t.Fatalf("received %d bytes, want exactly 300", len(got))
	}
}

// TestFaultMaxConns fails if connections beyond MaxConns are not refused with
// 502, or if a freed slot cannot be reused.
func TestFaultMaxConns(t *testing.T) {
	s := NewServer(t, Options{MaxConns: 2})
	a, b := dialRaw(t, s), dialRaw(t, s)
	if !strings.HasPrefix(a.line(), "200") || !strings.HasPrefix(b.line(), "200") {
		t.Fatal("first two connections should be accepted")
	}
	c := dialRaw(t, s)
	if l := c.line(); !strings.HasPrefix(l, "502") {
		t.Fatalf("third connection greeted with %q", l)
	}
	a.cmd("QUIT")
	_ = a.c.Close()
	deadline := time.Now().Add(2 * time.Second)
	for {
		d := dialRaw(t, s)
		l := d.line()
		if strings.HasPrefix(l, "200") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("slot never freed, last greeting %q", l)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := s.Stats().MaxConcurrentConns; got != 2 {
		t.Fatalf("MaxConcurrentConns = %d, want 2", got)
	}
}

// TestNoPipelining fails if the server tolerates a second command sent before
// the first response was read.
func TestNoPipelining(t *testing.T) {
	s := NewServer(t, Options{NoPipelining: true})
	c := dialRaw(t, s)
	c.line()
	if l := c.cmd("MODE READER"); !strings.HasPrefix(l, "200") {
		t.Fatalf("sequential command %q", l)
	}
	c.send("MODE READER\r\nMODE READER")
	_ = c.c.SetReadDeadline(time.Now().Add(3 * time.Second))
	if rest, _ := io.ReadAll(c.br); strings.Count(string(rest), "\r\n") > 0 {
		t.Fatalf("pipelined commands were answered: %q", rest)
	}
}

// TestFaultDropBody fails if DropBody does not cut the article off mid-body
// for the tries it names, or drops one it does not name.
func TestFaultDropBody(t *testing.T) {
	rel := smallRelease()
	id := anyID(rel)
	s := NewServer(t, Options{Articles: rel.Articles, DropBody: func(_ string, n int) bool { return n < 1 }})
	c := dialRaw(t, s)
	c.send("BODY <" + id + ">")
	_ = c.c.SetReadDeadline(time.Now().Add(3 * time.Second))
	got, err := io.ReadAll(c.br)
	if err != nil || len(got) == 0 || len(got) >= len(rel.Articles[id]) || strings.HasSuffix(string(got), "\r\n.\r\n") {
		t.Fatalf("first try: %d bytes of %d, err %v; want a cut-off body", len(got), len(rel.Articles[id]), err)
	}
	d := dialRaw(t, s)
	d.line() // greeting
	d.send("BODY <" + id + ">")
	if l := d.line(); !strings.HasPrefix(l, "222") {
		t.Fatalf("second try answered %q, want 222", l)
	}
}
