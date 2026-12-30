package api

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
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

// acmeDNSEnv is acmeEnv with DNS-01 available through a fake Cloudflare, which the fake authority also
// reads its TXT records from.
func acmeDNSEnv(t *testing.T, e *env) (cf *acmetest.Cloudflare, ca *acmetest.Server, logs *bytes.Buffer) {
	t.Helper()
	state := t.TempDir()
	cf = acmetest.NewCloudflare(t, "gonzo.test")
	ca = acmetest.New(freePort(t))
	ca.SetDNS(cf.TXT)
	t.Cleanup(ca.Close)
	logs = &bytes.Buffer{}
	logger := slog.New(redact.NewHandler(logs, "json", slog.LevelDebug))
	mgr := acmetls.NewManager(acmetls.Options{
		Store: acmetls.NewStore(state), Solver: acmetls.NewHTTP01(), Logger: logger, RetryWait: time.Millisecond,
		DNS: func(c acmetls.Config) (acmetls.Solver, error) {
			p := acmetls.NewCloudflare(c.DNSSecret, c.DNSZone, nil)
			p.API = cf.URL
			return acmetls.NewDNS01(p, 0), nil
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	svc := &acmetls.Service{
		Manager: mgr, HTTP01: acmetls.NewHTTP01(), Logger: logger, Context: ctx,
		Serve: func(ctx context.Context, ln net.Listener, cfg *tls.Config) error {
			srv := &http.Server{Handler: http.NotFoundHandler(), TLSConfig: cfg, ReadHeaderTimeout: time.Second}
			go func() { <-ctx.Done(); _ = srv.Close() }()
			return srv.ServeTLS(ln, "", "")
		},
	}
	t.Cleanup(func() { cancel(); svc.Close() })
	e.api.acme = svc
	return cf, ca, logs
}

// TestACMEDNS01Settings fails if challenge and provider settings are not stored and shown, if dns-01
// without a provider or credential is accepted while HTTPS is on, if a wildcard name is accepted for
// http-01, if a refusal lacks its field and stable code (reason), or if the default is not http-01.
func TestACMEDNS01Settings(t *testing.T) {
	e := newEnv(t, 1<<20)
	acmeDNSEnv(t, e)
	var d acmeDTO
	e.json(t, "GET", "/api/v1/settings/network/acme", "", 200, &d)
	if d.Challenge != "http-01" || d.DNSProvider != "" || d.DNSSecret != "" {
		t.Fatalf("default = %+v", d)
	}
	bad := []struct{ body, field, code string }{
		{`{"challenge":"tls-alpn-01"}`, "challenge", "invalid_challenge"},
		{`{"challenge":"dns-01","dns_provider":"route53"}`, "dns_provider", "invalid_dns_provider"},
		{`{"enabled":true,"accept_terms":true,"domains":["gonzo.test"],"challenge":"dns-01"}`, "dns_provider", "dns_provider_missing"},
		{`{"enabled":true,"accept_terms":true,"domains":["gonzo.test"],"challenge":"dns-01","dns_provider":"cloudflare"}`, "dns_secret", "dns_secret_missing"},
		{`{"enabled":true,"accept_terms":true,"domains":["gonzo.test"],"challenge":"dns-01","dns_provider":"rfc2136","dns_secret":"c2VjcmV0"}`, "dns_server", "dns_server_missing"},
		{`{"challenge":"dns-01","dns_provider":"rfc2136","dns_key_algorithm":"md5"}`, "dns_key_algorithm", "invalid_dns_key_algorithm"},
		{`{"domains":["*.gonzo.test"]}`, "domains", "invalid_domain"},
		{`{"enabled":true,"accept_terms":true,"domains":[]}`, "domains", "no_domain"},
	}
	for _, c := range bad {
		rec := e.do("PUT", "/api/v1/settings/network/acme", strings.NewReader(c.body), "application/json")
		if rec.Code != 400 || !strings.Contains(rec.Body.String(), `"field":"`+c.field+`"`) || !strings.Contains(rec.Body.String(), `"reason":"`+c.code+`"`) {
			t.Errorf("PUT %s = %d %s, want 400 naming %s / %s", c.body, rec.Code, rec.Body, c.field, c.code)
		}
	}
	e.json(t, "GET", "/api/v1/settings/network/acme", "", 200, &d)
	if d.Challenge != "http-01" || d.DNSProvider != "" {
		t.Fatalf("a refused change was stored: %+v", d)
	}
	// a wildcard and its base name, through DNS, switched off: stored as given
	e.json(t, "PUT", "/api/v1/settings/network/acme",
		`{"domains":["gonzo.test","*.Gonzo.test"],"challenge":"dns-01","dns_provider":"cloudflare","dns_zone":"Gonzo.test.","dns_secret":"tok","accept_terms":true}`, 200, &d)
	if d.Challenge != "dns-01" || d.DNSProvider != "cloudflare" || d.DNSZone != "gonzo.test" || d.DNSSecret != "********" ||
		len(d.Domains) != 2 || d.Domains[1] != "*.gonzo.test" {
		t.Fatalf("after save = %+v", d)
	}
	// RFC 2136 fields; the algorithm defaults
	e.json(t, "PUT", "/api/v1/settings/network/acme",
		`{"dns_provider":"rfc2136","dns_server":"ns1.example.com:5353","dns_key_name":"gonzo-key","dns_secret":"c2VjcmV0"}`, 200, &d)
	if d.DNSProvider != "rfc2136" || d.DNSServer != "ns1.example.com:5353" || d.DNSKeyName != "gonzo-key" || d.DNSKeyAlgorithm != "hmac-sha256" {
		t.Fatalf("rfc2136 = %+v", d)
	}
	// back to http-01 keeps the provider fields for later, but not a wildcard name
	rec := e.do("PUT", "/api/v1/settings/network/acme", strings.NewReader(`{"challenge":"http-01"}`), "application/json")
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), `"reason":"invalid_domain"`) {
		t.Fatalf("a wildcard name with http-01 = %d %s", rec.Code, rec.Body)
	}
	e.json(t, "PUT", "/api/v1/settings/network/acme", `{"challenge":"http-01","domains":["gonzo.test"]}`, 200, &d)
	if d.Challenge != "http-01" || d.DNSProvider != "rfc2136" {
		t.Fatalf("http-01 = %+v", d)
	}
}

// TestACMEDNSCredentialsRedacted fails if the provider credential shows up in an API answer (it must
// be masked, and the mask sent back must keep it, an empty value remove it), in the log, in the
// status of a failed attempt, or in a backup archive in the clear; or if a certificate is not issued
// through DNS-01 once the setting is on.
func TestACMEDNSCredentialsRedacted(t *testing.T) {
	e := newEnv(t, 1<<20)
	cf, ca, logs := acmeDNSEnv(t, e)
	token := acmetest.CloudflareToken
	put := func(body string) (acmeDTO, string) {
		t.Helper()
		var d acmeDTO
		rec := e.do("PUT", "/api/v1/settings/network/acme", strings.NewReader(body), "application/json")
		if rec.Code != 200 {
			t.Fatalf("PUT %s = %d %s", body, rec.Code, rec.Body)
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &d)
		return d, rec.Body.String()
	}
	base := `"enabled":true,"accept_terms":true,"domains":["gonzo.test","*.gonzo.test"],"directory":"` + ca.DirectoryURL() +
		`","https_listen":"` + freePort(t) + `","challenge":"dns-01","dns_provider":"cloudflare"`

	// a wrong token: the provider's answer is a failure, reported as code and params
	d, body := put(`{` + base + `,"dns_secret":"wrong-token-value"}`)
	if strings.Contains(body, "wrong-token-value") || d.DNSSecret != "********" {
		t.Fatalf("PUT answer %s", body)
	}
	waitState := func(want string) acmeDTO {
		t.Helper()
		var d acmeDTO
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			e.json(t, "GET", "/api/v1/settings/network/acme", "", 200, &d)
			if d.Status.State == want {
				return d
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("state %q, want %q: %+v\n%s", d.Status.State, want, d.Status, logs)
		return d
	}
	d = waitState("failed")
	if d.Status.LastError == nil || d.Status.LastError.Code != "dns_provider_failed" || d.Status.LastError.Params["provider"] != "cloudflare" {
		t.Fatalf("status %+v", d.Status)
	}

	// the right token, sent as the only change: it is stored and the setting works
	d, body = put(`{"dns_secret":"` + token + `"}`)
	if strings.Contains(body, token) || d.DNSSecret != "********" {
		t.Fatalf("PUT answer %s", body)
	}
	d = waitState("ready")
	if !slices.Equal(d.Status.Domains, []string{"gonzo.test", "*.gonzo.test"}) {
		t.Fatalf("names %v", d.Status.Domains)
	}
	if cf.Count() != 0 || cf.Adds() != cf.Removes() || cf.Adds() == 0 {
		t.Fatalf("records: %d left, %d added, %d removed", cf.Count(), cf.Adds(), cf.Removes())
	}
	// the mask sent back keeps the credential; the stored value is untouched
	put(`{"dns_secret":"********","email":"a@example.com"}`)
	if v, _, _ := e.set.Get(context.Background(), "acme_dns_secret"); v != token {
		t.Fatalf("stored credential %q after sending the mask", v)
	}
	if v, _, _ := e.set.Get(context.Background(), "acme"); strings.Contains(v, token) {
		t.Fatalf("the credential is in the acme setting: %s", v)
	}

	// nowhere in the answers, the log or the backup
	for _, p := range []string{"GET /api/v1/settings/network/acme", "GET /api/v1/settings"} {
		m, path, _ := strings.Cut(p, " ")
		if rec := e.do(m, path, nil, ""); strings.Contains(rec.Body.String(), token) {
			t.Errorf("%s shows the credential", p)
		}
	}
	slog.New(redact.NewHandler(logs, "json", slog.LevelDebug)).Warn("calling the provider with Authorization: Bearer "+token, "dns_secret", token, "token", token)
	if strings.Contains(logs.String(), token) {
		t.Errorf("the log holds the credential:\n%s", logs)
	}
	var buf bytes.Buffer
	if _, err := backup.Write(context.Background(), e.st, &buf, backup.Options{AppVersion: "test", Key: bytes.Repeat([]byte{7}, 32)}); err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	tarBytes, _ := io.ReadAll(zr)
	if bytes.Contains(tarBytes, []byte(token)) {
		t.Error("the backup holds the credential in the clear")
	}

	// removing it: an empty value, refused while HTTPS is on and DNS needs it
	if rec := e.do("PUT", "/api/v1/settings/network/acme", strings.NewReader(`{"dns_secret":""}`), "application/json"); rec.Code != 400 {
		t.Fatalf("removing the credential while on = %d %s", rec.Code, rec.Body)
	}
	d, _ = put(`{"enabled":false,"dns_secret":""}`)
	if d.DNSSecret != "" {
		t.Fatalf("after removal = %+v", d)
	}
	if v, _, _ := e.set.Get(context.Background(), "acme_dns_secret"); v != "" {
		t.Fatalf("stored credential %q after removal", v)
	}
}
