package notify

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/store"
)

func newRepo(t *testing.T) (*Repo, *store.Store) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "gonzbd.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewRepo(st), st
}

var msg = Message{Type: "job.failed", At: time.Date(2026, 12, 12, 14, 44, 3, 0, time.UTC), Level: "error", Source: "job",
	Title: "Elephants.Dream failed", Detail: "Verify: 1.7% short", TargetType: "job", TargetID: "j1"}

// fakeSMTP is a minimal SMTP server that records the messages it accepts.
type fakeSMTP struct {
	ln       net.Listener
	tlsCfg   *tls.Config // implicit TLS when implicit, STARTTLS offer otherwise
	implicit bool
	starttls bool
	user     string
	pass     string

	mu       sync.Mutex
	messages []string
	rcpts    []string
	froms    []string
	authed   bool
}

func newFakeSMTP(t *testing.T, cert tls.Certificate, implicit, starttls bool) *fakeSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeSMTP{ln: ln, tlsCfg: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}, implicit: implicit, starttls: starttls}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(c)
		}
	}()
	return f
}

func (f *fakeSMTP) port() int { return f.ln.Addr().(*net.TCPAddr).Port }

func (f *fakeSMTP) serve(c net.Conn) {
	defer func() { _ = c.Close() }()
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	if f.implicit {
		c = tls.Server(c, f.tlsCfg)
	}
	r := bufio.NewReader(c)
	w := func(s string) { _, _ = io.WriteString(c, s+"\r\n") }
	w("220 fake ESMTP")
	secure := f.implicit
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		up := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(up, "EHLO"), strings.HasPrefix(up, "HELO"):
			w("250-fake")
			if f.starttls && !secure {
				w("250-STARTTLS")
			}
			if secure {
				w("250-AUTH PLAIN")
			}
			w("250 8BITMIME")
		case up == "STARTTLS":
			w("220 go ahead")
			c = tls.Server(c, f.tlsCfg)
			r = bufio.NewReader(c)
			w = func(s string) { _, _ = io.WriteString(c, s+"\r\n") }
			secure = true
		case strings.HasPrefix(up, "AUTH PLAIN"):
			raw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(line[len("AUTH PLAIN"):]))
			if string(raw) == "\x00"+f.user+"\x00"+f.pass {
				f.mu.Lock()
				f.authed = true
				f.mu.Unlock()
				w("235 ok")
			} else {
				w("535 bad credentials")
			}
		case strings.HasPrefix(up, "MAIL FROM:"):
			f.mu.Lock()
			f.froms = append(f.froms, line[len("MAIL FROM:"):])
			f.mu.Unlock()
			w("250 ok")
		case strings.HasPrefix(up, "RCPT TO:"):
			f.mu.Lock()
			f.rcpts = append(f.rcpts, line[len("RCPT TO:"):])
			f.mu.Unlock()
			w("250 ok")
		case up == "DATA":
			w("354 go")
			var b strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				b.WriteString(l)
			}
			f.mu.Lock()
			f.messages = append(f.messages, b.String())
			f.mu.Unlock()
			w("250 queued")
		case up == "QUIT":
			w("221 bye")
			return
		default:
			w("250 ok")
		}
	}
}

func (f *fakeSMTP) got() (msgs, rcpts []string, authed bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.messages...), append([]string(nil), f.rcpts...), f.authed
}

func trustServer(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(srv.Close)
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	return srv.TLS.Certificates[0], pool
}

// TestNotificationChannels covers what each channel kind puts on the wire,
// the HMAC signature, the masking of stored secrets and the validation of
// outbound URLs.
func TestNotificationChannels(t *testing.T) {
	ctx := context.Background()
	cert, pool := trustServer(t)
	s := NewSender()
	s.TLS = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}

	t.Run("ntfy", func(t *testing.T) {
		var got map[string]any
		var auth string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth = r.Header.Get("Authorization")
			_ = json.NewDecoder(r.Body).Decode(&got)
		}))
		defer srv.Close()
		c := Channel{Kind: KindNtfy, Config: Config{URL: srv.URL, Topic: "gonzbd-pascal", Token: "tk_secret"}}
		if err := s.Send(ctx, c, msg); err != nil {
			t.Fatal(err)
		}
		if got["topic"] != "gonzbd-pascal" || got["title"] != msg.Title || got["message"] != msg.Detail || got["priority"] != float64(4) {
			t.Fatalf("ntfy body = %v", got)
		}
		if auth != "Bearer tk_secret" {
			t.Fatalf("authorization = %q", auth)
		}
	})

	t.Run("webhook is signed", func(t *testing.T) {
		var body []byte
		var sig, ev string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ = io.ReadAll(r.Body)
			sig, ev = r.Header.Get(SignatureHeader), r.Header.Get("X-Gonzbd-Event")
		}))
		defer srv.Close()
		c := Channel{Kind: KindWebhook, Config: Config{URL: srv.URL, Secret: "whsec"}}
		if err := s.Send(ctx, c, msg); err != nil {
			t.Fatal(err)
		}
		if sig != Sign("whsec", body) || !strings.HasPrefix(sig, "sha256=") || len(sig) != len("sha256=")+64 {
			t.Fatalf("signature %q does not match the body", sig)
		}
		if Sign("other", body) == sig {
			t.Fatal("the signature does not depend on the secret")
		}
		var m Message
		if err := json.Unmarshal(body, &m); err != nil || m.Type != "job.failed" || m.TargetID != "j1" || ev != "job.failed" {
			t.Fatalf("body = %s (%v)", body, err)
		}
		// Without a secret the body is sent unsigned.
		sig = "unset"
		if err := s.Send(ctx, Channel{Kind: KindWebhook, Config: Config{URL: srv.URL}}, msg); err != nil || sig != "" {
			t.Fatalf("unsigned: sig=%q err=%v", sig, err)
		}
	})

	t.Run("apprise", func(t *testing.T) {
		var got map[string]string
		var path string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path = r.URL.Path
			_ = json.NewDecoder(r.Body).Decode(&got)
		}))
		defer srv.Close()
		c := Channel{Kind: KindApprise, Config: Config{URL: srv.URL + "/notify/gonzbd", Tag: "all"}}
		if err := s.Send(ctx, c, msg); err != nil {
			t.Fatal(err)
		}
		if path != "/notify/gonzbd" || got["type"] != "failure" || got["title"] != msg.Title || got["body"] != msg.Detail || got["tag"] != "all" {
			t.Fatalf("apprise = %s %v", path, got)
		}
	})

	t.Run("a failing endpoint is an error without the URL or secret", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", 500) }))
		defer srv.Close()
		err := s.Send(ctx, Channel{Kind: KindWebhook, Config: Config{URL: srv.URL + "?token=SEKRET", Secret: "whsec"}}, msg)
		if err == nil || !strings.Contains(err.Error(), "500") || strings.Contains(err.Error(), "SEKRET") {
			t.Fatalf("err = %v", err)
		}
		err = s.Send(ctx, Channel{Kind: KindWebhook, Config: Config{URL: "http://127.0.0.1:1/x?token=SEKRET"}}, msg)
		if err == nil || strings.Contains(err.Error(), "SEKRET") {
			t.Fatalf("dial error = %v", err)
		}
	})

	for _, tc := range []struct {
		name     string
		security string
		implicit bool
		starttls bool
	}{{"email over TLS", SecTLS, true, false}, {"email with STARTTLS", SecSTARTTLS, false, true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeSMTP(t, cert, tc.implicit, tc.starttls)
			f.user, f.pass = "mailer", "smtp-pass"
			c := Channel{Kind: KindEmail, Config: Config{Host: "127.0.0.1", Port: f.port(), Security: tc.security,
				Username: "mailer", Password: "smtp-pass", From: "gonzbd <gonzbd@example.com>", To: "a@example.com, b@example.com"}}
			if err := s.Send(ctx, c, msg); err != nil {
				t.Fatal(err)
			}
			msgs, rcpts, authed := f.got()
			if !authed || len(msgs) != 1 || len(rcpts) != 2 {
				t.Fatalf("authed=%v msgs=%d rcpts=%v", authed, len(msgs), rcpts)
			}
			if !strings.Contains(msgs[0], "Subject: [gonzbd] Elephants.Dream failed") || !strings.Contains(msgs[0], "Verify: 1.7% short") ||
				!strings.Contains(msgs[0], "To: a@example.com, b@example.com") {
				t.Fatalf("message = %q", msgs[0])
			}
			// A wrong password is an authentication error, not a delivery.
			c.Config.Password = "wrong"
			if err := s.Send(ctx, c, msg); err == nil || strings.Contains(err.Error(), "wrong") {
				t.Fatalf("bad password err = %v", err)
			}
		})
	}

	t.Run("email refuses a password without TLS", func(t *testing.T) {
		f := newFakeSMTP(t, cert, false, false)
		c := Channel{Kind: KindEmail, Config: Config{Host: "127.0.0.1", Port: f.port(), Security: SecNone, Username: "u", Password: "p",
			From: "gonzbd@example.com", To: "a@example.com"}}
		if err := s.Send(ctx, c, msg); err == nil || !strings.Contains(err.Error(), "without TLS") {
			t.Fatalf("err = %v", err)
		}
		c.Config.Username, c.Config.Password = "", ""
		if err := s.Send(ctx, c, msg); err != nil {
			t.Fatal(err)
		}
		if m, _, _ := f.got(); len(m) != 1 {
			t.Fatalf("messages = %d", len(m))
		}
	})

	t.Run("a title cannot add mail headers", func(t *testing.T) {
		b := string(buildMail("a@example.com", []string{"b@example.com"}, Message{Title: "hi\r\nBcc: x@evil.example", At: msg.At}))
		head, _, _ := strings.Cut(b, "\r\n\r\n")
		if strings.Contains(head, "\r\nBcc:") {
			t.Fatalf("header injected: %q", b)
		}
	})

	t.Run("validation", func(t *testing.T) {
		ok := Channel{Kind: KindNtfy, Name: "ntfy", Events: []string{EventJobFailed}, Config: Config{Topic: "t"}}
		if err := ok.Validate(); err != nil || ok.Config.URL != "https://ntfy.sh" {
			t.Fatalf("ntfy default: %v %q", err, ok.Config.URL)
		}
		for name, c := range map[string]Channel{
			"file scheme":     {Kind: KindWebhook, Name: "x", Config: Config{URL: "file:///etc/passwd"}},
			"ftp scheme":      {Kind: KindApprise, Name: "x", Config: Config{URL: "ftp://h/x"}},
			"no host":         {Kind: KindWebhook, Name: "x", Config: Config{URL: "http://"}},
			"relative":        {Kind: KindWebhook, Name: "x", Config: Config{URL: "/hook"}},
			"ntfy javascript": {Kind: KindNtfy, Name: "x", Config: Config{URL: "javascript:alert(1)", Topic: "t"}},
			"no name":         {Kind: KindWebhook, Config: Config{URL: "https://h/x"}},
			"bad kind":        {Kind: "sms", Name: "x"},
			"bad event":       {Kind: KindWebhook, Name: "x", Events: []string{"nope"}, Config: Config{URL: "https://h/x"}},
			"email no to":     {Kind: KindEmail, Name: "x", Config: Config{Host: "h", From: "a@b.c"}},
			"email bad port":  {Kind: KindEmail, Name: "x", Config: Config{Host: "h", Port: 70000, From: "a@b.c", To: "d@e.f"}},
			"email bad sec":   {Kind: KindEmail, Name: "x", Config: Config{Host: "h", Security: "ssl", From: "a@b.c", To: "d@e.f"}},
		} {
			if err := c.Validate(); err == nil {
				t.Errorf("%s was accepted", name)
			}
		}
		em := Channel{Kind: KindEmail, Name: "mail", Config: Config{Host: "h", From: "a@b.c", To: "d@e.f"}}
		if err := em.Validate(); err != nil || em.Config.Port != 587 || em.Config.Security != SecSTARTTLS {
			t.Fatalf("email defaults: %v %+v", err, em.Config)
		}
	})

	t.Run("secrets are stored but masked and kept", func(t *testing.T) {
		repo, _ := newRepo(t)
		in := []Channel{
			{ID: "c1", Kind: KindWebhook, Name: "hook", Enabled: true, Events: []string{EventJobFailed}, Config: Config{URL: "https://h.example/x", Secret: "whsec"}},
			{ID: "c2", Kind: KindEmail, Name: "mail", Events: []string{}, Config: Config{Host: "h", Port: 587, Security: SecSTARTTLS, Password: "pw", From: "a@b.c", To: "d@e.f"}},
		}
		if err := repo.Replace(ctx, in); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.List(ctx)
		if len(got) != 2 || got[0].Config.Secret != "whsec" || got[1].Config.Password != "pw" || !got[0].Enabled || got[1].Enabled {
			t.Fatalf("stored = %+v", got)
		}
		m := got[0].Masked()
		b, _ := json.Marshal(m)
		if strings.Contains(string(b), "whsec") || m.Config.Secret != MaskedSecret {
			t.Fatalf("masked = %s", b)
		}
		if got[0].Masked().Config.Token != "" {
			t.Fatal("an unset secret was shown as set")
		}
		// A client sending the mask back keeps the secret; a new value replaces it.
		edit := m
		edit.Name = "renamed"
		edit.KeepSecrets(got[0])
		if edit.Config.Secret != "whsec" {
			t.Fatalf("secret lost: %q", edit.Config.Secret)
		}
		edit.Config.Secret = "new"
		edit.KeepSecrets(got[0])
		if edit.Config.Secret != "new" {
			t.Fatal("a new secret was overwritten")
		}
		// A masked secret on a channel that changed kind is not carried over.
		other := Channel{Kind: KindNtfy, Config: Config{Token: MaskedSecret}}
		other.KeepSecrets(got[0])
		if other.Config.Token != "" {
			t.Fatal("secret moved to another kind")
		}
		if err := repo.SetResult(ctx, "c1", time.Now(), true, ""); err != nil {
			t.Fatal(err)
		}
		// Replacing keeps the delivery result and drops channels that are gone.
		if err := repo.Replace(ctx, in[:1]); err != nil {
			t.Fatal(err)
		}
		got, _ = repo.List(ctx)
		if len(got) != 1 || !got[0].LastOK || got[0].LastAt.IsZero() {
			t.Fatalf("after replace = %+v", got)
		}
	})
}

type noteRec struct {
	mu sync.Mutex
	ev []activity.Event
}

func (n *noteRec) Note(_ context.Context, e activity.Event) {
	n.mu.Lock()
	n.ev = append(n.ev, e)
	n.mu.Unlock()
}

func (n *noteRec) list() []activity.Event {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]activity.Event(nil), n.ev...)
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Delivery must reach only the channels that subscribe to the event, retry a
// failing endpoint a bounded number of times, and turn the final failure into
// an activity entry rather than losing it.
func TestNotificationDelivery(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	repo, _ := newRepo(t)

	var mu sync.Mutex
	hits := map[string]int{}
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits["good"]++
		mu.Unlock()
	}))
	defer good.Close()
	flaky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits["flaky"]++
		n := hits["flaky"]
		mu.Unlock()
		if n < 3 {
			http.Error(w, "later", http.StatusServiceUnavailable)
		}
	}))
	defer flaky.Close()
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits["dead"]++
		mu.Unlock()
		http.Error(w, "gone", http.StatusBadGateway)
	}))
	defer dead.Close()
	count := func(k string) int {
		mu.Lock()
		defer mu.Unlock()
		return hits[k]
	}

	if err := repo.Replace(ctx, []Channel{
		{ID: "good", Kind: KindWebhook, Name: "Good", Enabled: true, Events: []string{EventJobFailed}, Config: Config{URL: good.URL}},
		{ID: "flaky", Kind: KindWebhook, Name: "Flaky", Enabled: true, Events: []string{EventJobFailed}, Config: Config{URL: flaky.URL}},
		{ID: "dead", Kind: KindWebhook, Name: "Dead", Enabled: true, Events: []string{EventJobFailed}, Config: Config{URL: dead.URL}},
		{ID: "other", Kind: KindWebhook, Name: "Other", Enabled: true, Events: []string{EventDiskLow}, Config: Config{URL: good.URL}},
		{ID: "off", Kind: KindWebhook, Name: "Off", Enabled: false, Events: []string{EventJobFailed}, Config: Config{URL: good.URL}},
	}); err != nil {
		t.Fatal(err)
	}
	rec := &noteRec{}
	d := NewDispatcher(Options{Repo: repo, Recorder: rec, Backoff: []time.Duration{5 * time.Millisecond}})
	go func() { _ = d.Run(ctx) }()

	d.Notify(activity.Event{Type: "job.failed", Source: "job", Level: "error", Title: "X failed", At: time.Now()})
	d.Notify(activity.Event{Type: "settings.changed", Source: "settings", Title: "ignored"}) // not a notified event
	waitFor(t, "the flaky channel to succeed on its third try", func() bool { return count("flaky") == 3 })
	waitFor(t, "the dead channel to give up", func() bool { return count("dead") == Attempts })
	waitFor(t, "the failure entry", func() bool { return len(rec.list()) == 1 })

	if count("good") != 1 {
		t.Errorf("good channel got %d deliveries, want 1 (the disk-low and disabled channels must not receive it)", count("good"))
	}
	ev := rec.list()[0]
	if ev.Type != "notify.failed" || ev.Source != activity.SourceNotification || !strings.Contains(ev.Title, "Dead") || strings.Contains(ev.Detail, dead.URL) {
		t.Errorf("failure entry = %+v", ev)
	}
	// Give any stray retries time to show up, then check nothing exceeded the bound.
	time.Sleep(100 * time.Millisecond)
	if count("dead") != Attempts {
		t.Errorf("dead channel tried %d times, want %d", count("dead"), Attempts)
	}
	cs, _ := repo.List(ctx)
	byID := map[string]Channel{}
	for _, c := range cs {
		byID[c.ID] = c
	}
	if !byID["good"].LastOK || !byID["flaky"].LastOK || byID["dead"].LastOK || !strings.Contains(byID["dead"].LastError, "502") {
		t.Errorf("results: good=%+v flaky=%+v dead=%+v", byID["good"], byID["flaky"], byID["dead"])
	}

	// A test message is sent at once, to one channel, whatever its events.
	if err := d.Test(ctx, byID["other"]); err != nil {
		t.Fatal(err)
	}
	if count("good") != 2 {
		t.Errorf("test message not sent: %d", count("good"))
	}
	if err := d.Test(ctx, byID["dead"]); err == nil {
		t.Error("test of a failing channel reported success")
	}
}

// The queue is bounded: a flood of events beyond it is dropped, never held.
func TestDispatcherQueueBounded(t *testing.T) {
	repo, _ := newRepo(t)
	if err := repo.Replace(context.Background(), []Channel{
		{ID: "c", Kind: KindWebhook, Name: "C", Enabled: true, Events: []string{EventJobFailed}, Config: Config{URL: "http://127.0.0.1:1/x"}},
	}); err != nil {
		t.Fatal(err)
	}
	d := NewDispatcher(Options{Repo: repo}) // not running: nothing drains the queue
	for range QueueSize + 50 {
		d.Notify(activity.Event{Type: "job.failed", Title: "x"})
	}
	_ = repo.st.Settle(context.Background()) // the deliveries are queued once the events are stored
	if d.Dropped() != 50 {
		t.Fatalf("dropped = %d, want 50", d.Dropped())
	}
}
