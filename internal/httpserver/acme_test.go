package httpserver

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestACMEChallengeMount fails if the HTTP-01 path is answered while no handler is mounted, if it is
// not answered ahead of the middleware (sign-in) once mounted, or if other paths are affected.
func TestACMEChallengeMount(t *testing.T) {
	s := New(Options{Addr: "127.0.0.1:0", BaseURL: "/gonzo"})
	s.SetMiddleware(func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	})
	get := func(path string) int {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Code
	}
	const p = "/.well-known/acme-challenge/tok"
	if got := get(p); got != http.StatusUnauthorized {
		t.Fatalf("unmounted: %d, want the normal routes (401)", got)
	}
	s.SetACMEChallenge(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("answer")) }))
	if got := get(p); got != http.StatusOK {
		t.Fatalf("mounted: %d", got)
	}
	if got := get("/api/v1/jobs"); got != http.StatusUnauthorized {
		t.Fatalf("other paths: %d", got)
	}
	s.SetACMEChallenge(nil)
	if got := get(p); got != http.StatusUnauthorized {
		t.Fatalf("unmounted again: %d", got)
	}
}

// TestServeTLSKeepsReadiness fails if stopping the secondary TLS listener turns the readiness probe off.
func TestServeTLSKeepsReadiness(t *testing.T) {
	s := New(Options{Addr: "127.0.0.1:0"})
	s.SetReady(true)
	ln := mustListen(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- s.ServeTLS(ctx, ln, &tls.Config{GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) { return nil, errors.New("none") }})
	}()
	cancel()
	if err := <-done; err == nil {
		t.Log("ServeTLS returned nil")
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/healthz/ready", nil))
	if w.Code != 200 {
		t.Fatalf("readiness %d after the TLS listener stopped", w.Code)
	}
}

func mustListen(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return ln
}
