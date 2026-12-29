package api

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/pem"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/acmetls"
	"github.com/piwi3910/gonzo/internal/acmetls/acmetest"
	"github.com/piwi3910/gonzo/internal/backup"
	"github.com/piwi3910/gonzo/internal/redact"
)

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().String()
}

// acmeEnv wires the HTTPS certificate service to the test API, with a fake authority, and returns the
// state directory the keys go to, the fake, and the log everything the service logs goes to.
func acmeEnv(t *testing.T, e *env) (state string, ca *acmetest.Server, chalAddr string, logs *bytes.Buffer) {
	t.Helper()
	state = t.TempDir()
	chalAddr = freePort(t)
	ca = acmetest.New(chalAddr)
	t.Cleanup(ca.Close)
	logs = &bytes.Buffer{}
	logger := slog.New(redact.NewHandler(logs, "json", slog.LevelDebug))
	solver := acmetls.NewHTTP01()
	mgr := acmetls.NewManager(acmetls.Options{Store: acmetls.NewStore(state), Solver: solver, Logger: logger, RetryWait: time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	svc := &acmetls.Service{
		Manager: mgr, HTTP01: solver, Logger: logger, Context: ctx,
		Serve: func(ctx context.Context, ln net.Listener, cfg *tls.Config) error {
			srv := &http.Server{Handler: http.NotFoundHandler(), TLSConfig: cfg, ReadHeaderTimeout: time.Second}
			go func() { <-ctx.Done(); _ = srv.Close() }()
			return srv.ServeTLS(ln, "", "")
		},
	}
	t.Cleanup(func() { cancel(); svc.Close() })
	e.api.acme = svc
	return state, ca, chalAddr, logs
}

// TestACMESettingsValidation fails if enabling without accepting the terms or without a domain is not
// refused with a 400 naming the field, if a bad domain, email, directory or address is stored, or if
// the default is not off.
func TestACMESettingsValidation(t *testing.T) {
	e := newEnv(t, 1<<20)
	acmeEnv(t, e)

	var d acmeDTO
	e.json(t, "GET", "/api/v1/settings/network/acme", "", 200, &d)
	if d.Enabled || d.Status.State != "off" || d.Directory != "production" || d.HTTPSListen != ":8443" || d.DirectoryURL != acmetls.ProductionURL {
		t.Fatalf("default = %+v", d)
	}
	bad := []struct{ body, field string }{
		{`{"enabled":true,"domains":["gonzo.example.com"]}`, "accept_terms"},
		{`{"enabled":true,"accept_terms":true}`, "domains"},
		{`{"enabled":true,"accept_terms":true,"domains":[]}`, "domains"},
		{`{"domains":["*.example.com"]}`, "domains"},
		{`{"domains":["192.168.1.2"]}`, "domains"},
		{`{"email":"nobody"}`, "email"},
		{`{"directory":"ftp://ca.example.com"}`, "directory"},
		{`{"directory":"http://ca.example.com/dir"}`, "directory"},
		{`{"https_listen":"443"}`, "https_listen"},
		{`{"challenge_listen":":8443"}`, "challenge_listen"},
	}
	for _, c := range bad {
		rec := e.do("PUT", "/api/v1/settings/network/acme", strings.NewReader(c.body), "application/json")
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), `"field":"`+c.field+`"`) {
			t.Errorf("PUT %s = %d %s, want 400 naming %s", c.body, rec.Code, rec.Body, c.field)
		}
	}
	// nothing refused was stored
	e.json(t, "GET", "/api/v1/settings/network/acme", "", 200, &d)
	if d.Enabled || len(d.Domains) != 0 || d.Email != "" || d.Status.State != "off" {
		t.Fatalf("a refused change was stored: %+v", d)
	}
	// staging with terms accepted, switched off: stored, nothing starts
	e.json(t, "PUT", "/api/v1/settings/network/acme", `{"domains":["Gonzo.Example.com"],"directory":"staging","accept_terms":true,"email":"a@example.com"}`, 200, &d)
	if d.Enabled || d.Domains[0] != "gonzo.example.com" || d.DirectoryURL != acmetls.StagingURL || d.Status.State != "off" {
		t.Fatalf("after save = %+v", d)
	}
	if v, _, _ := e.set.Get(context.Background(), "acme"); !strings.Contains(v, "gonzo.example.com") {
		t.Fatalf("stored %q", v)
	}
}

// TestACMEKeyRedaction fails if the account key or the certificate key shows up in the API answers, in
// the logs (also when something logs a PEM key), or in a backup archive.
func TestACMEKeyRedaction(t *testing.T) {
	e := newEnv(t, 1<<20)
	state, ca, chalAddr, logs := acmeEnv(t, e)
	body := `{"enabled":true,"accept_terms":true,"domains":["gonzo.test"],"directory":"` + ca.DirectoryURL() +
		`","https_listen":"` + freePort(t) + `","challenge_listen":"` + chalAddr + `"}`
	var d acmeDTO
	e.json(t, "PUT", "/api/v1/settings/network/acme", body, 200, &d)
	deadline := time.Now().Add(15 * time.Second)
	for d.Status.State != "ready" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
		e.json(t, "GET", "/api/v1/settings/network/acme", "", 200, &d)
	}
	if d.Status.State != "ready" {
		t.Fatalf("no certificate: %+v\n%s", d.Status, logs)
	}

	// the key material on disk
	var secrets []string
	_ = filepath.WalkDir(state, func(p string, de os.DirEntry, _ error) error {
		if de.IsDir() || !strings.HasSuffix(p, ".key") {
			return nil
		}
		b, _ := os.ReadFile(p) //nolint:gosec // test file in a temp dir
		blk, _ := pem.Decode(b)
		if blk == nil {
			t.Fatalf("%s is not PEM", p)
		}
		secrets = append(secrets, base64.StdEncoding.EncodeToString(blk.Bytes)[:40], base64.RawURLEncoding.EncodeToString(blk.Bytes)[:40])
		return nil
	})
	if len(secrets) != 4 {
		t.Fatalf("expected two key files, found secrets %v", secrets)
	}
	leaks := func(where string, b []byte) {
		t.Helper()
		if bytes.Contains(b, []byte("PRIVATE KEY")) {
			t.Errorf("%s holds a PEM private key", where)
		}
		for _, s := range secrets {
			if bytes.Contains(b, []byte(s)) {
				t.Errorf("%s holds key material", where)
			}
		}
	}

	// the API, with the setting on and in the error state
	rec := e.do("GET", "/api/v1/settings/network/acme", nil, "")
	leaks("the API answer", rec.Body.Bytes())

	// a log line that carries a key is masked
	keyPEM, _ := os.ReadFile(filepath.Join(state, "acme", firstDir(t, state), "account.key")) //nolint:gosec // test file in a temp dir
	logger := slog.New(redact.NewHandler(logs, "json", slog.LevelDebug))
	logger.Warn("account key "+string(keyPEM), "err", io.ErrUnexpectedEOF, "pem", string(keyPEM), "key", string(keyPEM))
	leaks("the log", logs.Bytes())

	// a backup holds no key
	var buf bytes.Buffer
	if _, err := backup.Write(context.Background(), e.st, &buf, backup.Options{AppVersion: "test", Key: bytes.Repeat([]byte{7}, 32)}); err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	tarBytes, _ := io.ReadAll(zr)
	leaks("the backup archive", tarBytes)
}

func firstDir(t *testing.T, state string) string {
	t.Helper()
	ents, err := os.ReadDir(filepath.Join(state, "acme"))
	if err != nil || len(ents) == 0 {
		t.Fatalf("no acme folder: %v", err)
	}
	return ents[0].Name()
}
