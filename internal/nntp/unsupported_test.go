package nntp

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// script is a one-connection NNTP server driven by a function: greeting is
// written on accept, then handle is called for every command line and returns
// the raw bytes to send (nil sends nothing). It records every command.
type script struct {
	ln       net.Listener
	mu       sync.Mutex
	commands []string
}

func newScript(t *testing.T, greeting string, handle func(cmd string) (reply string, closeAfter bool)) *script {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &script{ln: ln}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = c.Close() }()
				if greeting != "" {
					_, _ = io.WriteString(c, greeting)
				}
				br := bufio.NewReader(c)
				for {
					line, err := br.ReadString('\n')
					if err != nil {
						return
					}
					line = strings.TrimRight(line, "\r\n")
					s.mu.Lock()
					s.commands = append(s.commands, line)
					s.mu.Unlock()
					reply, closeAfter := handle(line)
					if reply != "" {
						_, _ = io.WriteString(c, reply)
					}
					if closeAfter {
						return
					}
				}
			}()
		}
	}()
	return s
}

func (s *script) cfg() Config {
	host, port, _ := net.SplitHostPort(s.ln.Addr().String())
	p, _ := strconv.Atoi(port)
	return Config{Host: host, Port: p, DialTimeout: 2 * time.Second, IOTimeout: 2 * time.Second}
}

func (s *script) seen() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.commands...)
}

func bodyOK(string) (string, bool) { return "222 0 <x>\r\nhello\r\n.\r\n", false }

// TestUnsupportedInputsFailClearly: every server behaviour the compatibility
// profile (docs/compatibility.md) lists as unsupported or invalid ends in a
// typed error, never in a partial or misread body.
func TestUnsupportedInputsFailClearly(t *testing.T) {
	ctx := context.Background()
	canary := []byte("prefix")

	// fetch dials cfg, fetches one article and requires failure with dst
	// untouched.
	fetch := func(t *testing.T, cfg Config) error {
		t.Helper()
		c, err := Dial(ctx, cfg)
		if err != nil {
			return err
		}
		defer func() { _ = c.Close() }()
		out, err := c.Body(ctx, "x", append([]byte(nil), canary...))
		if err == nil {
			t.Fatalf("accepted a bad reply, body %q", out)
		}
		if string(out) != string(canary) {
			t.Fatalf("bytes leaked into dst on error: %q", out)
		}
		return err
	}
	wantCode := func(t *testing.T, err error, code int) *Error {
		t.Helper()
		var e *Error
		if !errors.As(err, &e) || e.Code != code {
			t.Fatalf("error %v, want *Error with code %d", err, code)
		}
		return e
	}

	t.Run("greeting_not_200", func(t *testing.T) {
		// Fails if: a 502/400 greeting is treated as a usable session.
		s := newScript(t, "502 too many connections\r\n", bodyOK)
		err := fetch(t, s.cfg())
		_ = wantCode(t, err, 502)
		if !IsTransient(err) {
			t.Fatalf("connection-limit greeting must be transient: %v", err)
		}
	})
	t.Run("greeting_is_http", func(t *testing.T) {
		// Fails if: a non-NNTP service answering on the port is accepted.
		s := newScript(t, "HTTP/1.1 400 Bad Request\r\n", bodyOK)
		if err := fetch(t, s.cfg()); !errors.Is(err, ErrProtocol) {
			t.Fatalf("error %v is not ErrProtocol", err)
		}
	})
	t.Run("status_four_digits", func(t *testing.T) {
		// Fails if: status parsing accepts codes longer than three digits.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "2220 body\r\nx\r\n.\r\n", false })
		if err := fetch(t, s.cfg()); !errors.Is(err, ErrProtocol) {
			t.Fatalf("error %v is not ErrProtocol", err)
		}
	})
	t.Run("status_not_numeric", func(t *testing.T) {
		// Fails if: a non-numeric status line is read as a code.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "ABC what\r\n", false })
		if err := fetch(t, s.cfg()); !errors.Is(err, ErrProtocol) {
			t.Fatalf("error %v is not ErrProtocol", err)
		}
	})
	t.Run("status_line_too_long", func(t *testing.T) {
		// Fails if: the line buffer limit is removed and a hostile server can grow memory.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "222 " + strings.Repeat("a", readerBufSize) + "\r\n", false })
		err := fetch(t, s.cfg())
		if !errors.Is(err, ErrProtocol) || !strings.Contains(err.Error(), "line longer") {
			t.Fatalf("error %v, want ErrProtocol line longer", err)
		}
	})
	t.Run("body_line_too_long", func(t *testing.T) {
		// Fails if: a single body line may exceed the reader buffer.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) {
			return "222 0 <x>\r\n" + strings.Repeat("a", readerBufSize+10) + "\r\n.\r\n", false
		})
		if err := fetch(t, s.cfg()); !errors.Is(err, ErrProtocol) {
			t.Fatalf("error %v is not ErrProtocol", err)
		}
	})
	t.Run("body_without_terminator_eof", func(t *testing.T) {
		// Fails if: a body cut off by a closed connection is returned as a complete article.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "222 0 <x>\r\npartial data\r\n", true })
		err := fetch(t, s.cfg())
		if !errors.Is(err, io.ErrUnexpectedEOF) || !IsTransient(err) {
			t.Fatalf("error %v, want transient unexpected EOF", err)
		}
	})
	t.Run("body_oversized", func(t *testing.T) {
		// Fails if: maxBodyBytes is removed and a server can make the client buffer without limit.
		if testing.Short() {
			t.Skip("sends 64 MiB")
		}
		line := strings.Repeat("a", 4000) + "\r\n"
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) {
			return "222 0 <x>\r\n" + strings.Repeat(line, maxBodyBytes/len(line)+2), true
		})
		cfg := s.cfg()
		cfg.IOTimeout = 60 * time.Second // 64 MiB under -race on a loaded CI runner can exceed the 2 s default
		err := fetch(t, cfg)
		if !errors.Is(err, ErrProtocol) || !strings.Contains(err.Error(), "body larger") {
			t.Fatalf("error %v, want ErrProtocol body larger", err)
		}
	})
	for _, code := range []string{"200", "220", "221", "223", "224"} {
		t.Run("body_reply_"+code, func(t *testing.T) {
			// Fails if: any reply other than 222 to BODY (ARTICLE, HEAD, STAT, OVER style) is read as a body.
			s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return code + " 0 <x>\r\nheader\r\n.\r\n", false })
			n, _ := strconv.Atoi(code)
			_ = wantCode(t, fetch(t, s.cfg()), n)
		})
	}
	t.Run("body_480_authentication_required", func(t *testing.T) {
		// Fails if: a mid-session 480 is silently retried or ignored instead of reported as an auth error.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "480 authentication required\r\n", false })
		err := fetch(t, s.cfg())
		_ = wantCode(t, err, 480)
		if !IsAuthError(err) || IsTransient(err) {
			t.Fatalf("480 must be a non-transient auth error: %v", err)
		}
	})
	t.Run("body_400_service_discontinued", func(t *testing.T) {
		// Fails if: 400 stops being transient (server shutting down, retry elsewhere later).
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "400 service discontinued\r\n", false })
		err := fetch(t, s.cfg())
		_ = wantCode(t, err, 400)
		if !IsTransient(err) {
			t.Fatalf("400 must be transient: %v", err)
		}
	})
	t.Run("body_unknown_code_is_not_transient", func(t *testing.T) {
		// Fails if: an unrecognised 5xx reply is retried forever as if it were transient.
		// (A 500 to BODY is the exception: it is retried, see TestPoolBody500IsRetriedOnTheSameConnection.)
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "555 command not supported\r\n", false })
		err := fetch(t, s.cfg())
		_ = wantCode(t, err, 555)
		if IsTransient(err) || IsAuthError(err) {
			t.Fatalf("555 must be a plain permanent error: %v", err)
		}
	})
	t.Run("auth_rejected_481", func(t *testing.T) {
		// Fails if: rejected credentials let the connection through.
		s := newScript(t, "200 ok\r\n", func(cmd string) (string, bool) {
			if strings.HasPrefix(cmd, "AUTHINFO USER") {
				return "381 password\r\n", false
			}
			return "481 authentication failed\r\n", false
		})
		cfg := s.cfg()
		cfg.Username, cfg.Password = "u", "bad"
		_, err := Dial(ctx, cfg)
		if !IsAuthError(err) {
			t.Fatalf("error %v is not an auth error", err)
		}
	})
	t.Run("auth_mechanism_unsupported_500", func(t *testing.T) {
		// Fails if: a server that does not know AUTHINFO USER is treated as authenticated.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "500 what?\r\n", false })
		cfg := s.cfg()
		cfg.Username, cfg.Password = "u", "p"
		_, err := Dial(ctx, cfg)
		if e := wantCode(t, err, 500); !e.Auth {
			t.Fatalf("auth failure not flagged Auth: %+v", e)
		}
	})
	t.Run("auth_reply_malformed", func(t *testing.T) {
		// Fails if: any reply except 281 after authentication counts as success.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "281x\r\n", false })
		cfg := s.cfg()
		cfg.Username, cfg.Password = "u", "p"
		if _, err := Dial(ctx, cfg); !errors.Is(err, ErrProtocol) {
			t.Fatalf("error %v is not ErrProtocol", err)
		}
	})
	t.Run("tls_configured_but_server_is_plaintext", func(t *testing.T) {
		// Fails if: a TLS-configured server entry falls back to plaintext (credentials would leak).
		s := newScript(t, "200 ok\r\n", bodyOK)
		cfg := s.cfg()
		cfg.TLS, cfg.Username, cfg.Password = true, "u", "secret-password"
		if _, err := Dial(ctx, cfg); err == nil {
			t.Fatal("TLS dial succeeded against a plaintext server")
		}
		for _, c := range s.seen() {
			if strings.Contains(c, "AUTHINFO") || strings.Contains(c, "secret-password") {
				t.Errorf("credentials sent in plaintext: %q", c)
			}
		}
	})
	t.Run("plaintext_configured_but_server_is_implicit_tls", func(t *testing.T) {
		// Fails if: the TLS greeting bytes are misread as an NNTP session.
		srv := nntptest.NewServer(t, nntptest.Options{TLS: true})
		host, port, _ := net.SplitHostPort(srv.Addr())
		p, _ := strconv.Atoi(port)
		_, err := Dial(ctx, Config{Host: host, Port: p, DialTimeout: time.Second, IOTimeout: time.Second})
		if err == nil {
			t.Fatal("plaintext dial succeeded against an implicit-TLS server")
		}
	})
	t.Run("starttls_is_never_negotiated", func(t *testing.T) {
		// Fails if: the client starts sending STARTTLS, CAPABILITIES, MODE READER or compression commands.
		s := newScript(t, "200 ok\r\n", func(cmd string) (string, bool) {
			switch {
			case strings.HasPrefix(cmd, "AUTHINFO USER"):
				return "381 pw\r\n", false
			case strings.HasPrefix(cmd, "AUTHINFO PASS"):
				return "281 ok\r\n", false
			}
			return bodyOK(cmd)
		})
		cfg := s.cfg()
		cfg.Username, cfg.Password = "u", "p"
		c, err := Dial(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Body(ctx, "x", nil); err != nil {
			t.Fatal(err)
		}
		_ = c.Close()
		time.Sleep(50 * time.Millisecond)
		got := s.seen()
		want := []string{"AUTHINFO USER u", "AUTHINFO PASS p", "BODY <x>", "QUIT"}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("commands %q, want exactly %q", got, want)
		}
	})
	t.Run("message_id_injection", func(t *testing.T) {
		// Fails if: a message-id containing CR/LF or '>' reaches the wire and smuggles a second command.
		s := newScript(t, "200 ok\r\n", bodyOK)
		c, err := Dial(ctx, s.cfg())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = c.Close() }()
		for _, id := range []string{"", "a>\r\nQUIT", "a b", "<a>", "a\nb"} {
			if out, err := c.Body(ctx, id, nil); err == nil || len(out) != 0 {
				t.Fatalf("id %q accepted: %q %v", id, out, err)
			}
		}
		for _, cmd := range s.seen() {
			t.Errorf("server received %q for an invalid id", cmd)
		}
	})
	t.Run("pool_unknown_reply_is_not_data", func(t *testing.T) {
		// Fails if: the pipelined reader treats a non-222, non-430 reply as an article or leaves the request hanging.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "999 nonsense\r\n", false })
		p := NewPool(s.cfg(), PoolOptions{MaxConns: 1, PipelineDepth: 4})
		defer func() { _ = p.Close() }()
		out, err := p.Body(ctx, "x", append([]byte(nil), canary...))
		_ = wantCode(t, err, 999)
		if string(out) != string(canary) {
			t.Fatalf("bytes leaked into dst: %q", out)
		}
		if IsTransient(err) {
			t.Fatalf("unknown reply must not be transient: %v", err)
		}
	})
	t.Run("pool_garbage_status_disables_pipelining", func(t *testing.T) {
		// Fails if: a server answering with protocol garbage keeps being pipelined against.
		s := newScript(t, "200 ok\r\n", func(string) (string, bool) { return "not nntp at all\r\n", false })
		p := NewPool(s.cfg(), PoolOptions{MaxConns: 1, PipelineDepth: 4})
		defer func() { _ = p.Close() }()
		out, err := p.Body(ctx, "x", nil)
		if !errors.Is(err, ErrProtocol) || len(out) != 0 {
			t.Fatalf("got %q, %v; want ErrProtocol and no bytes", out, err)
		}
		if d := p.Stats().PipelineDepth; d != 1 {
			t.Fatalf("pipeline depth %d after protocol garbage, want 1", d)
		}
	})
}
