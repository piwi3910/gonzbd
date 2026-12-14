package remote

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/net/webdav"
)

func davServer(t *testing.T, root string, tls bool) *httptest.Server {
	t.Helper()
	h := &webdav.Handler{Prefix: "/dav", FileSystem: webdav.Dir(root), LockSystem: webdav.NewMemLS()}
	wrap := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != "gonzbd" || p != "dav-pass" {
			w.Header().Set("WWW-Authenticate", `Basic realm="dav"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	})
	if tls {
		return httptest.NewTLSServer(wrap)
	}
	return httptest.NewServer(wrap)
}

func TestWebDAVDestination(t *testing.T) {
	root := t.TempDir()
	srv := davServer(t, root, false)
	defer srv.Close()
	// The collection does not exist yet; it is created, parents included.
	cfg := Config{URL: srv.URL + "/dav/gonzbd/backups/", Username: "gonzbd"}
	b, err := Open(context.Background(), KindWebDAV, cfg, Secrets{Password: "dav-pass"}, Env{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Close() }()
	exercise(t, b)
	ents, _ := os.ReadDir(filepath.Join(root, "gonzbd", "backups"))
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") {
			t.Errorf("left behind: %s", e.Name())
		}
	}

	wrong, _ := Open(context.Background(), KindWebDAV, cfg, Secrets{Password: "nope"}, Env{})
	if err := wrong.Put(context.Background(), "backup-20261214T100000Z.tar.gz", strings.NewReader("x")); err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("wrong password: %v", err)
	}
	if err := Validate(KindWebDAV, Config{URL: "https://u:p@host/x"}, Secrets{}); err == nil { //nolint:gosec // fake
		t.Error("credentials in the address were accepted")
	}
}

// A WebDAV server over https with a certificate the system does not trust:
// refused by default, accepted when that one certificate is pinned.
func TestWebDAVCertificate(t *testing.T) {
	srv := davServer(t, t.TempDir(), true)
	defer srv.Close()
	cfg := Config{URL: srv.URL + "/dav/b", Username: "gonzbd"}
	open := func(c Config, env Env) error {
		b, err := Open(context.Background(), KindWebDAV, c, Secrets{Password: "dav-pass"}, env)
		if err != nil {
			return err
		}
		defer func() { _ = b.Close() }()
		for _, s := range Probe(context.Background(), b) {
			if !s.OK {
				return &FieldError{Msg: s.Name + ": " + s.Error}
			}
		}
		return nil
	}
	var seen string
	err := open(cfg, Env{Observed: func(_, fp string) { seen = fp }})
	if err == nil || !strings.Contains(err.Error(), "not trusted") {
		t.Fatalf("an untrusted certificate: %v", err)
	}
	if len(seen) != 64 {
		t.Fatalf("the certificate fingerprint was not reported: %q", seen)
	}
	pinned := cfg
	pinned.CertPin = seen
	if err := open(pinned, Env{}); err != nil {
		t.Errorf("pinned certificate: %v", err)
	}
	pinned.CertPin = strings.Repeat("ab", 32)
	if err := open(pinned, Env{}); err == nil || !strings.Contains(err.Error(), "not the pinned") {
		t.Errorf("another pin: %v", err)
	}
}
