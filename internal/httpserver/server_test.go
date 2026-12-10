package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func get(t *testing.T, h http.Handler, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func status(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q is not JSON: %v", rec.Body.String(), err)
	}
	return body["status"]
}

func quiet() *slog.Logger { return slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)) }

// Fails if a probe returns the wrong code or the readiness flag is not reversible.
func TestHealthEndpoints(t *testing.T) {
	for _, base := range []string{"", "/gonzbd"} {
		s := New(Options{BaseURL: base, Logger: quiet()})
		h := s.Handler()
		paths := []string{"/healthz/"}
		if base != "" {
			paths = append(paths, base+"/healthz/")
		}
		for _, p := range paths {
			check := func(probe string, code int, want string) {
				t.Helper()
				rec := get(t, h, p+probe)
				if rec.Code != code || status(t, rec) != want {
					t.Errorf("base %q GET %s%s = %d %q, want %d %q", base, p, probe, rec.Code, status(t, rec), code, want)
				}
			}
			s.started.Store(false)
			s.SetReady(false)
			check("startup", 503, "starting")
			check("live", 200, "ok")
			check("ready", 503, "not_ready")
			s.MarkStarted()
			check("startup", 200, "ok")
			check("ready", 503, "not_ready") // started does not imply ready
			s.SetReady(true)
			check("ready", 200, "ok")
			s.SetReady(false)
			check("ready", 503, "not_ready")
		}
	}
}

// Fails if the UI is not mounted at BaseURL/ or the prefix is not stripped.
func TestServesUIUnderBaseURL(t *testing.T) {
	ui := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("spa:" + r.URL.Path)) //nolint:gosec // test stub echoing a path
	})
	s := New(Options{BaseURL: "/gonzbd/", UI: ui, Logger: quiet()})
	h := s.Handler()
	if got := get(t, h, "/gonzbd/queue/deep").Body.String(); got != "spa:/queue/deep" {
		t.Errorf("got %q", got)
	}
	if got := get(t, h, "/gonzbd/").Body.String(); got != "spa:/" {
		t.Errorf("got %q", got)
	}
	if rec := get(t, h, "/other"); rec.Code != http.StatusNotFound {
		t.Errorf("outside base: %d", rec.Code)
	}
	root := New(Options{UI: ui, Logger: quiet()}).Handler()
	if got := get(t, root, "/settings").Body.String(); got != "spa:/settings" {
		t.Errorf("root UI got %q", got)
	}
}

// Fails if Handle stops prefixing patterns with BaseURL (with or without a method).
func TestHandlePrefixesBaseURL(t *testing.T) {
	s := New(Options{BaseURL: "/gonzbd", Logger: quiet()})
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(r.PathValue("id"))) }) //nolint:gosec // test stub
	s.Handle("GET /api/jobs/{id}", ok)
	s.Handle("/plain", ok)
	h := s.Handler()
	if got := get(t, h, "/gonzbd/api/jobs/42").Body.String(); got != "42" {
		t.Errorf("got %q", got)
	}
	if rec := get(t, h, "/api/jobs/42"); rec.Code != http.StatusNotFound {
		t.Errorf("unprefixed route served: %d", rec.Code)
	}
	if rec := get(t, h, "/gonzbd/plain"); rec.Code != http.StatusOK {
		t.Errorf("plain: %d", rec.Code)
	}
}

// Fails if a sensitive query value reaches the log, or the log stops being structured JSON.
func TestRequestLogRedaction(t *testing.T) {
	var buf bytes.Buffer
	s := New(Options{Logger: slog.New(slog.NewJSONHandler(&buf, nil))})
	s.Handle("/api", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("hello")) }))
	secrets := []string{"s3cr3tkey", "nzbsecret", "hunter2", "tok-123", "passval", "mapw"}
	q := "/api?apikey=s3cr3tkey&NZBKey=nzbsecret&password=hunter2&token=tok-123&pass=passval&ma_password=mapw&keep=visible"
	req := httptest.NewRequest(http.MethodPost, q, strings.NewReader("body-secret-payload"))
	s.Handler().ServeHTTP(httptest.NewRecorder(), req)

	out := buf.String()
	for _, secret := range append(secrets, "body-secret-payload") {
		if strings.Contains(out, secret) {
			t.Errorf("log leaks %q: %s", secret, out)
		}
	}
	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("log not JSON: %v: %s", err, out)
	}
	if !strings.Contains(out, "REDACTED") || !strings.Contains(out, "keep=visible") {
		t.Errorf("want REDACTED and untouched keep: %s", out)
	}
	for _, k := range []string{"method", "path", "status", "duration", "bytes"} {
		if _, ok := rec[k]; !ok {
			t.Errorf("log missing %q: %s", k, out)
		}
	}
	if rec["status"] != float64(200) || rec["bytes"] != float64(5) {
		t.Errorf("status/bytes wrong: %v", rec)
	}
}

// Fails if a panicking handler is not turned into a 500 plus an error log.
func TestRecoversPanics(t *testing.T) {
	var buf bytes.Buffer
	s := New(Options{Logger: slog.New(slog.NewJSONHandler(&buf, nil))})
	s.Handle("/boom", http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("kaboom") }))
	rec := get(t, s.Handler(), "/boom")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status %d", rec.Code)
	}
	if !strings.Contains(buf.String(), "kaboom") || !strings.Contains(buf.String(), `"status":500`) {
		t.Errorf("panic or 500 not logged: %s", buf.String())
	}
}

// Fails if cancelling the context does not stop the server gracefully and flip readiness off.
func TestServeShutsDownOnCancel(t *testing.T) {
	s := New(Options{Logger: quiet()})
	s.MarkStarted()
	s.SetReady(true)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()

	resp, err := http.Get("http://" + ln.Addr().String() + "/healthz/ready")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("ready = %d", resp.StatusCode)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("server did not stop")
	}
	if s.ready.Load() {
		t.Error("still ready after shutdown")
	}
}
