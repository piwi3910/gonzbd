package tlsverify_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"go/build"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/backup/remote/remotetest"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/notify"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/tlsverify"
)

func fingerprintOf(srv *httptest.Server) string {
	sum := sha256.Sum256(srv.Certificate().Raw)
	return hex.EncodeToString(sum[:])
}

func allowPrivate(context.Context) bool { return true }

func wantUntrusted(t *testing.T, what string, err error, srv *httptest.Server) {
	t.Helper()
	var te *tlsverify.Error
	if !errors.As(err, &te) {
		t.Fatalf("%s: err = %v, want a *tlsverify.Error", what, err)
	}
	if te.Code != tlsverify.CodeUntrusted || te.Fingerprint != fingerprintOf(srv) || te.Params()["fingerprint"] != fingerprintOf(srv) {
		t.Fatalf("%s: code %q fingerprint %q, want %s and %s", what, te.Code, te.Fingerprint, tlsverify.CodeUntrusted, fingerprintOf(srv))
	}
}

// TestVerifyTLSOffPerClass: a self-signed target fails with the code and the certificate fingerprint
// while its class verifies, and the call succeeds once that class is off; another class being off does
// not help, and neither does a redirect to a host the class was not named for. Fails if a class that is
// on skips verification, if one class's switch reaches another class, or if the failure lacks the code
// or the fingerprint.
func TestVerifyTLSOffPerClass(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "<rss/>") }))
	defer srv.Close()
	pol := &tlsverify.Policy{}

	t.Run("indexers", func(t *testing.T) {
		svc := intake.New(intake.Options{AllowPrivate: allowPrivate, TLSPolicy: pol, FetchTimeout: 5 * time.Second})
		get := func() error {
			_, err := svc.FetchFeed(t.Context(), intake.FeedRequest{URL: srv.URL + "/api?t=caps&apikey=SECRETKEY", TLSClass: tlsverify.Indexers})
			return err
		}
		err := get()
		wantUntrusted(t, "indexers on", err, srv)
		if strings.Contains(err.Error(), "SECRETKEY") {
			t.Errorf("the failure shows the key: %v", err)
		}
		pol.Set(tlsverify.Setting{tlsverify.Webhooks: false, tlsverify.Remote: false})
		wantUntrusted(t, "another class off", get(), srv)
		pol.Set(tlsverify.Setting{tlsverify.Indexers: false})
		if err := get(); err != nil {
			t.Fatalf("indexers off: %v", err)
		}
		// An RSS feed is not an indexer call: no class, so it still verifies.
		if _, err := svc.FetchFeed(t.Context(), intake.FeedRequest{URL: srv.URL + "/feed"}); err == nil {
			t.Error("a call without a class skipped verification")
		}
		pol.Set(nil)
	})

	t.Run("indexer NZB link", func(t *testing.T) {
		svc := intake.New(intake.Options{AllowPrivate: allowPrivate, TLSPolicy: pol, FetchTimeout: 5 * time.Second,
			IndexerHost: func(_ context.Context, host string) bool { return host == "127.0.0.1" }})
		_, _, err := svc.FetchNZB(t.Context(), srv.URL+"/getnzb/x.nzb")
		if err == nil || !strings.Contains(err.Error(), "certificate") {
			t.Fatalf("indexers on: %v", err)
		}
		pol.Set(tlsverify.Setting{tlsverify.Indexers: false})
		// The server answers 200 with a body that is not an NZB: reaching it is the point.
		if _, _, err := svc.FetchNZB(t.Context(), srv.URL+"/getnzb/x.nzb"); err != nil && strings.Contains(err.Error(), "certificate") {
			t.Fatalf("indexers off, a saved indexer's host: %v", err)
		}
		other := intake.New(intake.Options{AllowPrivate: allowPrivate, TLSPolicy: pol, FetchTimeout: 5 * time.Second,
			IndexerHost: func(context.Context, string) bool { return false }})
		if _, _, err := other.FetchNZB(t.Context(), srv.URL+"/getnzb/x.nzb"); err == nil || !strings.Contains(err.Error(), "certificate") {
			t.Fatalf("a host that is no indexer must verify: %v", err)
		}
		pol.Set(nil)
	})

	t.Run("webhooks", func(t *testing.T) {
		notify.WebhookTLS = pol
		defer func() { notify.WebhookTLS = nil }()
		s := notify.NewSender()
		send := func() notify.WebhookResult {
			return s.SendWebhook(t.Context(), notify.Webhook{URL: srv.URL + "/hook?token=HOOKTOKEN", Method: http.MethodPost}, nil, notify.Message{Type: "job.completed"}, nil, "d1")
		}
		r := send()
		if r.OK() || !strings.Contains(r.Err, "certificate") {
			t.Fatalf("webhooks on: %+v", r)
		}
		pol.Set(tlsverify.Setting{tlsverify.Indexers: false, tlsverify.Remote: false})
		if r := send(); r.OK() {
			t.Fatalf("another class off: %+v", r)
		}
		pol.Set(tlsverify.Setting{tlsverify.Webhooks: false})
		if r := send(); !r.OK() {
			t.Fatalf("webhooks off: %+v", r)
		}
		pol.Set(nil)
	})

	t.Run("remote", func(t *testing.T) {
		dav := remotetest.StartDAV(t, t.TempDir(), true)
		defer dav.Close()
		cfg := remote.Config{URL: dav.URL + "/dav", Username: "gonzo"}
		open := func(c remote.Config) error {
			tr, err := remotedl.OpenVia(pol)(t.Context(), remote.KindWebDAV, c, remote.Secrets{Password: "dav-pass"}, remote.Env{})
			if err != nil {
				return err
			}
			defer func() { _ = tr.Close() }()
			_, err = tr.List(t.Context(), "")
			return err
		}
		if err := open(cfg); err == nil || !strings.Contains(err.Error(), "not trusted") {
			t.Fatalf("remote on: %v", err)
		}
		pol.Set(tlsverify.Setting{tlsverify.Indexers: false, tlsverify.Webhooks: false})
		if err := open(cfg); err == nil {
			t.Fatal("another class off")
		}
		pol.Set(tlsverify.Setting{tlsverify.Remote: false})
		if err := open(cfg); err != nil {
			t.Fatalf("remote off: %v", err)
		}
		// A pinned certificate always wins: a wrong pin still fails while the class is off.
		pinned := cfg
		pinned.CertPin = strings.Repeat("ab", 32)
		if err := open(pinned); err == nil || !strings.Contains(err.Error(), "not the pinned") {
			t.Fatalf("a wrong pin with the class off: %v", err)
		}
		pol.Set(nil)
	})
}

// TestVerifyTLSRouterScopesTheTarget: only a request to the host it was named for skips verification;
// the same request after a redirect to another host verifies again.
func TestVerifyTLSRouterScopesTheTarget(t *testing.T) {
	other := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "other") }))
	defer other.Close()
	first := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusFound)
	}))
	defer first.Close()
	pol := &tlsverify.Policy{}
	pol.Set(tlsverify.Setting{tlsverify.Webhooks: false})
	tr := &http.Transport{} // the test server's own client trusts its certificate; this one does not
	un := tr.Clone()
	un.TLSClientConfig = tlsverify.UnverifiedConfig(nil)
	c := &http.Client{Transport: &tlsverify.Router{Verified: tr, Unverified: un, Policy: pol}}
	// 127.0.0.1 is both servers' host, so name the port in the target through a distinct hostname.
	req, _ := http.NewRequestWithContext(tlsverify.WithTarget(t.Context(), tlsverify.Webhooks, "other.example"), http.MethodGet, first.URL, http.NoBody)
	if _, err := c.Do(req); err == nil {
		t.Fatal("a request to a host that was not named skipped verification")
	}
	req, _ = http.NewRequestWithContext(tlsverify.WithTarget(t.Context(), tlsverify.Webhooks, "127.0.0.1"), http.MethodGet, first.URL, http.NoBody)
	if _, err := c.Do(req); err != nil {
		t.Fatalf("the named host: %v", err)
	}
}

// TestVerifyTLSNeverOffForCredentialClasses: with every class off, debrid calls, the update check, plugin
// installs and backup destinations still verify. Fails if one of them can be reached by the switch: the
// packages must not use it, the debrid client must refuse a self-signed service, and a backup
// destination opened as a backup opens it must refuse a self-signed server.
func TestVerifyTLSNeverOffForCredentialClasses(t *testing.T) {
	pol := &tlsverify.Policy{}
	pol.Set(tlsverify.Setting{tlsverify.Indexers: false, tlsverify.Webhooks: false, tlsverify.Remote: false})

	if len(tlsverify.Classes) != 3 {
		t.Fatalf("classes = %v: a class for debrid, the update check, plugin installs or backups must not exist", tlsverify.Classes)
	}
	// Structure: none of those packages imports the switch (or the remote opener that applies it).
	for _, pkg := range []string{"debrid", "update", "plugins", "backup", "backup/remote"} {
		p, err := build.ImportDir(filepath.Join("..", filepath.FromSlash(pkg)), 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range p.Imports {
			if strings.HasSuffix(imp, "/internal/tlsverify") || strings.HasSuffix(imp, "/internal/remotedl") {
				t.Errorf("internal/%s imports %s: it must always verify", pkg, imp)
			}
		}
	}

	// Behaviour: the debrid client against a self-signed service.
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "{}") }))
	defer srv.Close()
	hc := debrid.NewHTTPClient(outbound.Guard{AllowPrivate: allowPrivate}, nil)
	if _, err := hc.Get(srv.URL); err == nil {
		t.Fatal("a self-signed debrid service was accepted")
	}

	// Behaviour: a backup destination (the remote package opened directly) over WebDAV.
	dav := remotetest.StartDAV(t, t.TempDir(), true)
	defer dav.Close()
	tr, err := remote.OpenTree(t.Context(), remote.KindWebDAV, remote.Config{URL: dav.URL + "/dav", Username: "gonzo"}, remote.Secrets{Password: "dav-pass"}, remote.Env{})
	if err == nil {
		_, err = tr.List(t.Context(), "")
		_ = tr.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "not trusted") {
		t.Fatalf("a backup destination with every class off: %v", err)
	}
}

// TestUnverifiedCallRedaction: an unverified call is redacted like a verified one: the token of a webhook
// address, a header secret and an indexer's key never reach the result a log or the Activity shows, in a
// failure or in an answer that echoes them.
func TestUnverifiedCallRedaction(t *testing.T) {
	const token, secret, key = "HOOKTOKEN12345", "HEADERSECRET98765", "INDEXERKEY54321"
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/drop" { // the connection dies: the client's error names the address
			c, _, _ := w.(http.Hijacker).Hijack()
			_ = c.Close()
			return
		}
		http.Error(w, "bad "+r.URL.RawQuery+" "+r.Header.Get("Authorization")+" "+key, http.StatusInternalServerError)
	}))
	defer srv.Close()
	pol := &tlsverify.Policy{}
	pol.Set(tlsverify.Setting{tlsverify.Webhooks: false, tlsverify.Indexers: false})
	notify.WebhookTLS = pol
	defer func() { notify.WebhookTLS = nil }()

	hook := notify.Webhook{URL: srv.URL + "/hook?token=" + token, Method: http.MethodPost, Headers: map[string]string{"Authorization": "Bearer " + secret}}
	r := notify.NewSender().SendWebhook(t.Context(), hook, nil, notify.Message{Type: "job.completed"}, nil, "d2")
	if r.Code != http.StatusInternalServerError {
		t.Fatalf("the unverified call did not reach the server: %+v", r)
	}
	for _, field := range []string{r.Target, r.Err, r.Body, r.Request} {
		for _, s := range []string{token, secret} {
			if strings.Contains(field, s) {
				t.Errorf("%q leaks %q", field, s)
			}
		}
	}

	// A call that fails after the handshake: the error names the address, with its token.
	drop := notify.Webhook{URL: srv.URL + "/drop?token=" + token, Method: http.MethodPost, Headers: map[string]string{"Authorization": "Bearer " + secret}}
	d := notify.NewSender().SendWebhook(t.Context(), drop, nil, notify.Message{Type: "job.completed"}, nil, "d3")
	if d.OK() || d.Err == "" {
		t.Fatalf("the dropped call: %+v", d)
	}
	for _, field := range []string{d.Target, d.Err} {
		if strings.Contains(field, token) || strings.Contains(field, secret) {
			t.Errorf("%q leaks a credential", field)
		}
	}

	svc := intake.New(intake.Options{AllowPrivate: allowPrivate, TLSPolicy: pol, FetchTimeout: 5 * time.Second})
	_, err := svc.FetchFeed(t.Context(), intake.FeedRequest{URL: srv.URL + "/api?t=caps&apikey=" + key, TLSClass: tlsverify.Indexers})
	if err == nil || strings.Contains(err.Error(), key) {
		t.Fatalf("an unverified indexer call: %v", err)
	}
}
