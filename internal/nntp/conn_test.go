package nntp

import (
	"bytes"
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

func cfgFor(t testing.TB, s *nntptest.Server) Config {
	t.Helper()
	host, port, err := net.SplitHostPort(s.Addr())
	if err != nil {
		t.Fatal(err)
	}
	p, _ := strconv.Atoi(port)
	return Config{Host: host, Port: p, DialTimeout: 2 * time.Second, IOTimeout: 2 * time.Second}
}

func oneArticle() (string, nntptest.Release) {
	rel := nntptest.GenerateRelease(11, nntptest.ReleaseSpec{Name: "r", ArticleSize: 4000, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 9000}}})
	for id := range rel.Articles {
		return id, rel
	}
	return "", rel
}

// unstuff is an independent reference implementation of dot-unstuffing.
func unstuff(b []byte) []byte {
	var out []byte
	for _, l := range bytes.SplitAfter(b, []byte("\r\n")) {
		if bytes.HasPrefix(l, []byte("..")) {
			l = l[1:]
		}
		out = append(out, l...)
	}
	return out
}

// TestNNTPResponseClassification fails if a reply or failure mode is mapped to
// the wrong class: 430 must be "not found", 480/481/482 an auth failure, and
// timeouts, resets and connection-limit replies transient.
func TestNNTPResponseClassification(t *testing.T) {
	id, rel := oneArticle()
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Username: "u", Password: "p"})
		cfg := cfgFor(t, s)
		cfg.Username, cfg.Password = "u", "p"
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if err := c.Stat(ctx, id); err != nil {
			t.Fatalf("stat: %v", err)
		}
		body, err := c.Body(ctx, id, nil)
		if err != nil || !bytes.Equal(body, unstuff(rel.Articles[id])) {
			t.Fatalf("body mismatch, err=%v", err)
		}
	})

	t.Run("430 is missing", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Missing: map[string]bool{id: true}})
		c, err := Dial(ctx, cfgFor(t, s))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		for name, err := range map[string]error{
			"body": func() error { _, err := c.Body(ctx, id, nil); return err }(),
			"stat": c.Stat(ctx, id),
		} {
			if !errors.Is(err, ErrArticleNotFound) || IsTransient(err) || IsAuthError(err) {
				t.Errorf("%s: %v misclassified", name, err)
			}
		}
		// A 430 must not poison the connection.
		if _, err := c.Body(ctx, "unknown@x", nil); !errors.Is(err, ErrArticleNotFound) {
			t.Fatalf("connection unusable after 430: %v", err)
		}
	})

	t.Run("481 bad credentials is auth", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Username: "u", Password: "p"})
		cfg := cfgFor(t, s)
		cfg.Username, cfg.Password = "u", "wrong"
		_, err := Dial(ctx, cfg)
		if !IsAuthError(err) || IsTransient(err) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("480 missing credentials is auth", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Username: "u", Password: "p"})
		c, err := Dial(ctx, cfgFor(t, s))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		if _, err := c.Body(ctx, id, nil); !IsAuthError(err) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("482 is auth", func(t *testing.T) {
		if !IsAuthError(&Error{Code: 482}) || IsAuthError(&Error{Code: 430}) || IsAuthError(errors.New("x")) {
			t.Fatal("IsAuthError misclassifies synthetic errors")
		}
	})

	t.Run("502 on connect is transient", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{MaxConns: 1})
		cfg := cfgFor(t, s)
		first, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = first.Close() }()
		_, err = Dial(ctx, cfg)
		if !IsTransient(err) || IsAuthError(err) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("timeout is transient", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 400 * time.Millisecond})
		cfg := cfgFor(t, s)
		cfg.DialTimeout = 3 * time.Second
		cfg.IOTimeout = 50 * time.Millisecond
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		start := time.Now()
		_, err = c.Body(ctx, id, nil)
		if !IsTransient(err) || IsAuthError(err) || time.Since(start) > 300*time.Millisecond {
			t.Fatalf("got %v after %v", err, time.Since(start))
		}
		if _, err := c.Body(ctx, id, nil); err == nil {
			t.Fatal("connection reused after a timeout left the stream out of step")
		}
	})

	t.Run("drop mid-body is transient", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, DropAfterBytes: 1000})
		c, err := Dial(ctx, cfgFor(t, s))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		_, err = c.Body(ctx, id, nil)
		if !IsTransient(err) || errors.Is(err, ErrArticleNotFound) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("cancel is not transient", func(t *testing.T) {
		s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, Latency: 2 * time.Second})
		c, err := Dial(ctx, cfgFor(t, s))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		cctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		defer cancel()
		_, err = c.Body(cctx, id, nil)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("got %v", err)
		}
	})
}

// TestNNTPInvalidMessageID fails if a message id containing CR/LF or angle
// brackets can reach the wire, which would allow command injection.
func TestNNTPInvalidMessageID(t *testing.T) {
	s := nntptest.NewServer(t, nntptest.Options{})
	c, err := Dial(context.Background(), cfgFor(t, s))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	for _, id := range []string{"", "a\r\nQUIT", "<a@b>", "a b"} {
		if err := c.Stat(context.Background(), id); err == nil || strings.Contains(err.Error(), "nntp: 4") {
			t.Errorf("id %q accepted: %v", id, err)
		}
	}
	if got := s.Stats().Commands["STAT"] + s.Stats().Commands["QUIT"]; got != 0 {
		t.Fatalf("%d commands reached the server", got)
	}
}

// TestNNTPTLSCertificateValidation fails if a self-signed certificate is
// accepted without explicit trust, or rejected despite RootCAs or
// InsecureSkipVerify.
func TestNNTPTLSCertificateValidation(t *testing.T) {
	id, rel := oneArticle()
	s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles, TLS: true})
	ctx := context.Background()
	base := cfgFor(t, s)
	base.TLS = true

	if _, err := Dial(ctx, base); err == nil {
		t.Fatal("untrusted certificate was accepted")
	}

	trusted := base
	trusted.RootCAs = s.CertPool()
	insecure := base
	insecure.InsecureSkipVerify = true
	for name, cfg := range map[string]Config{"RootCAs": trusted, "InsecureSkipVerify": insecure} {
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := c.Stat(ctx, id); err != nil {
			t.Fatalf("%s: stat over TLS: %v", name, err)
		}
		_ = c.Close()
	}
}

// TestNNTPReleaseRoundTrip fails if any article of a generated release comes
// back different from the served body after dot-unstuffing, which would mean
// the client corrupts data on the way in.
func TestNNTPReleaseRoundTrip(t *testing.T) {
	rel := nntptest.GenerateRelease(21, nntptest.ReleaseSpec{
		Name:        "round.trip",
		ArticleSize: 30000,
		Files:       []nntptest.FileSpec{{Name: "a.bin", Size: 200000}, {Name: "b.bin", Size: 77777}},
	})
	s := nntptest.NewServer(t, nntptest.Options{Articles: rel.Articles})
	ctx := context.Background()
	c, err := Dial(ctx, cfgFor(t, s))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	var buf []byte
	for id, served := range rel.Articles {
		buf, err = c.Body(ctx, id, buf[:0])
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if !bytes.Equal(buf, unstuff(served)) {
			t.Fatalf("%s: body differs from the served article after unstuffing", id)
		}
	}
	if got := s.Stats().Connections; got != 1 {
		t.Fatalf("%d connections used, want 1", got)
	}
}

// TestNNTPBodyAppendsAndUnstuffs fails if Body overwrites dst instead of
// appending, or leaves dot-stuffing or the terminator in the result.
func TestNNTPBodyAppendsAndUnstuffs(t *testing.T) {
	served := []byte("..hidden\r\nplain\r\n...\r\n")
	s := nntptest.NewServer(t, nntptest.Options{Articles: map[string][]byte{"x@y": served}})
	c, err := Dial(context.Background(), cfgFor(t, s))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	got, err := c.Body(context.Background(), "x@y", []byte("pre|"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "pre|.hidden\r\nplain\r\n..\r\n"; string(got) != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
