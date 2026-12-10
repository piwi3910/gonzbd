package intake

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// tlsOpts trusts the test server's certificate and allows its loopback address.
func tlsOpts(srv *httptest.Server) func(*Options) {
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	return func(o *Options) {
		o.TLSConfig = &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}
		o.AllowPrivate = func(context.Context) bool { return true }
	}
}

func reasonOf(t *testing.T, e *env, id string) string {
	t.Helper()
	j := waitState(t, e.jobs, id, job.Failed)
	return j.Explanation
}

// TestURLSubmission covers GONZBD-71.1 and 71.3.
// Fails if: the job is not durably recorded in fetching_nzb before the fetch,
// a fetched NZB is not stored and queued, a non-http(s) scheme is fetched or
// fails without a clear reason, the size cap or timeout is not enforced, TLS
// is not verified, or a secret from the URL reaches the job record, a failure
// reason or the logs.
func TestURLSubmission(t *testing.T) {
	ctx := context.Background()
	nzbBody := nzbXML("u.bin", 500, "u1@x", "u2@x")
	release := make(chan struct{})
	var hits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/getnzb/Some.Show.S01.nzb", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		<-release // hold the response so the fetching state can be observed
		if r.URL.Query().Get("apikey") != "SUPERSECRETKEY" || r.URL.Query().Get("r") != "indexerkey123" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		_, _ = w.Write(nzbBody)
	})
	mux.HandleFunc("/big", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(append(nzbBody, make([]byte, 20000)...))
	})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, _ *http.Request) { http.NotFound(w, nil) })
	mux.HandleFunc("/html", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html><body>login</body></html>"))
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()

	e := newEnv(t, func(o *Options) {
		tlsOpts(srv)(o)
		o.MaxNZBBytes = 10000
		o.FetchTimeout = 1500 * time.Millisecond
	})

	t.Run("fetched and queued", func(t *testing.T) {
		url := srv.URL + "/getnzb/Some.Show.S01.nzb?apikey=SUPERSECRETKEY&r=indexerkey123&keep=visible"
		ids, err := e.svc.Submit(ctx, Submission{URL: url, Category: "tv"})
		if err != nil || len(ids) != 1 {
			t.Fatalf("submit: %v %v", ids, err)
		}
		// Durable and fetching before the response is served.
		j, err := e.jobs.Get(ctx, ids[0])
		if err != nil || j.State != job.FetchingNZB {
			t.Fatalf("job %+v err %v, want fetching_nzb", j, err)
		}
		close(release)
		j = waitState(t, e.jobs, ids[0], job.Queued)
		raw, err := e.jobs.NZB(ctx, ids[0])
		if err != nil || len(raw) == 0 {
			t.Fatalf("stored NZB: %d bytes, %v", len(raw), err)
		}
		if j.Bytes != 1000 || j.NZBHash == "" || j.Name != "Some.Show.S01" {
			t.Fatalf("job %+v", j)
		}
		for _, f := range []string{j.Source, j.Name, j.Explanation} {
			if strings.Contains(f, "SUPERSECRETKEY") || strings.Contains(f, "indexerkey123") {
				t.Fatalf("secret in the job record: %q", f)
			}
		}
		if !strings.Contains(j.Source, "keep=visible") || !strings.Contains(j.Source, "apikey=REDACTED") || !strings.Contains(j.Source, "r=REDACTED") {
			t.Fatalf("source %q: want redacted secrets and the harmless parameter kept", j.Source)
		}
	})

	t.Run("only http and https", func(t *testing.T) {
		before := hits.Load()
		for _, u := range []string{"ftp://example.com/x.nzb", "file:///etc/passwd", "gopher://example.com/", "javascript:alert(1)", "//example.com/x.nzb", "example.com/x.nzb"} {
			ids, err := e.svc.Submit(ctx, Submission{URL: u})
			if err != nil {
				t.Fatalf("%s: %v", u, err)
			}
			if r := reasonOf(t, e, ids[0]); !strings.Contains(r, "fetching NZB") || !strings.Contains(strings.ToLower(r), "scheme") {
				t.Errorf("%s: reason %q does not explain the scheme", u, r)
			}
			hs, _ := e.jobs.History(ctx, ids[0])
			if len(hs) != 3 || hs[1].To != job.FetchingNZB || hs[2].To != job.Failed {
				t.Errorf("%s: history %+v, want submitted, fetching_nzb, failed", u, hs)
			}
		}
		if hits.Load() != before {
			t.Fatal("the server was contacted")
		}
	})

	failures := map[string]string{
		"/big":     "larger than",
		"/missing": "404",
		"/html":    "not a supported NZB",
		"/slow":    "deadline",
	}
	for path, want := range failures {
		t.Run("fails "+path, func(t *testing.T) {
			ids, err := e.svc.Submit(ctx, Submission{URL: srv.URL + path + "?apikey=SUPERSECRETKEY"})
			if err != nil {
				t.Fatal(err)
			}
			r := reasonOf(t, e, ids[0])
			if !strings.Contains(r, want) {
				t.Fatalf("reason %q, want it to contain %q", r, want)
			}
			if strings.Contains(r, "SUPERSECRETKEY") {
				t.Fatalf("secret in the failure reason: %q", r)
			}
		})
	}

	t.Run("tls is verified", func(t *testing.T) {
		strict := newEnv(t, func(o *Options) {
			o.AllowPrivate = func(context.Context) bool { return true } // no RootCAs: the test CA is unknown
		})
		ids, err := strict.svc.Submit(ctx, Submission{URL: srv.URL + "/html"})
		if err != nil {
			t.Fatal(err)
		}
		if r := reasonOf(t, strict, ids[0]); !strings.Contains(r, "certificate") {
			t.Fatalf("reason %q, want a certificate error", r)
		}
	})

	t.Run("a dead server redacts the url in errors", func(t *testing.T) {
		//nolint:gosec // fake credentials
		ids, err := e.svc.Submit(ctx, Submission{URL: "https://user:hunter2pw@127.0.0.1:1/x.nzb?token=TOKENVALUE"})
		if err != nil {
			t.Fatal(err)
		}
		j := waitState(t, e.jobs, ids[0], job.Failed)
		if strings.Contains(j.Explanation+j.Source, "hunter2pw") || strings.Contains(j.Explanation+j.Source, "TOKENVALUE") {
			t.Fatalf("secret in %q / %q", j.Explanation, j.Source)
		}
	})

	e.svc.Wait()
	for _, secret := range []string{"SUPERSECRETKEY", "indexerkey123", "hunter2pw", "TOKENVALUE"} {
		if strings.Contains(e.logs.String(), secret) {
			t.Errorf("log leaks %q:\n%s", secret, e.logs.String())
		}
	}
	if !strings.Contains(e.logs.String(), "REDACTED") {
		t.Errorf("expected the redacted URL in the log:\n%s", e.logs.String())
	}
}

// TestURLPrivateNetworkPolicy covers GONZBD-71.2.
// Fails if: loopback, private or link-local targets are reachable by default,
// a redirect from an allowed host to a private address is followed, the
// policy is only checked before connecting (DNS rebinding), or enabling
// url_fetch_allow_private does not allow them.
func TestURLPrivateNetworkPolicy(t *testing.T) {
	ctx := context.Background()
	var secretHits atomic.Int32
	secret := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		secretHits.Add(1)
		_, _ = w.Write(nzbXML("s.bin", 1, "s@x"))
	}))
	defer secret.Close()

	t.Run("blocked by default", func(t *testing.T) {
		e := newEnv(t, nil) // AllowPrivate unset: never
		for _, u := range []string{secret.URL + "/a.nzb", "http://localhost:" + strings.TrimPrefix(secret.URL, "http://127.0.0.1:") + "/a.nzb", "http://169.254.169.254/latest/meta-data", "http://[::1]:80/a.nzb"} {
			ids, err := e.svc.Submit(ctx, Submission{URL: u})
			if err != nil {
				t.Fatal(err)
			}
			if r := reasonOf(t, e, ids[0]); !strings.Contains(r, "blocked") {
				t.Errorf("%s: reason %q, want a policy refusal", u, r)
			}
		}
		if secretHits.Load() != 0 {
			t.Fatal("the private server received a request")
		}
	})

	t.Run("allowed when enabled", func(t *testing.T) {
		e := newEnv(t, func(o *Options) { o.AllowPrivate = func(context.Context) bool { return true } })
		ids, err := e.svc.Submit(ctx, Submission{URL: secret.URL + "/a.nzb"})
		if err != nil {
			t.Fatal(err)
		}
		waitState(t, e.jobs, ids[0], job.Queued)
	})

	t.Run("redirect to a private address is blocked", func(t *testing.T) {
		// The first hop is allowed; the policy turns strict before the
		// redirect target is dialled, which only a check at connect time catches.
		var allow atomic.Bool
		allow.Store(true)
		before := secretHits.Load()
		hop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allow.Store(false)
			http.Redirect(w, r, secret.URL+"/a.nzb?apikey=REDIRSECRET", http.StatusFound)
		}))
		defer hop.Close()
		e := newEnv(t, func(o *Options) { o.AllowPrivate = func(context.Context) bool { return allow.Load() } })
		ids, err := e.svc.Submit(ctx, Submission{URL: hop.URL + "/start"})
		if err != nil {
			t.Fatal(err)
		}
		r := reasonOf(t, e, ids[0])
		if !strings.Contains(r, "blocked") || strings.Contains(r, "REDIRSECRET") {
			t.Fatalf("reason %q", r)
		}
		if secretHits.Load() != before {
			t.Fatal("the redirect target was contacted")
		}
	})

	t.Run("redirect to another scheme is refused", func(t *testing.T) {
		hop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "ftp://example.com/x.nzb", http.StatusFound)
		}))
		defer hop.Close()
		e := newEnv(t, func(o *Options) { o.AllowPrivate = func(context.Context) bool { return true } })
		ids, _ := e.svc.Submit(ctx, Submission{URL: hop.URL})
		if r := reasonOf(t, e, ids[0]); !strings.Contains(r, "scheme") {
			t.Fatalf("reason %q", r)
		}
	})

	t.Run("address classes", func(t *testing.T) {
		for addr, want := range map[string]bool{
			"127.0.0.1": true, "10.1.2.3": true, "172.16.0.1": true, "192.168.1.1": true, "169.254.169.254": true,
			"100.64.0.1": true, "0.0.0.0": true, "::1": true, "fc00::1": true, "fe80::1": true, "::ffff:127.0.0.1": true,
			"224.0.0.1": true, "8.8.8.8": false, "1.1.1.1": false, "2001:4860:4860::8888": false, "172.32.0.1": false,
		} {
			if got := blockedAddr(netip.MustParseAddr(addr)); got != want {
				t.Errorf("blockedAddr(%s) = %v, want %v", addr, got, want)
			}
		}
	})
}

// TestRedactURL: secrets are removed from URLs and text.
// Fails if: a sensitive parameter or the user info survives, or harmless
// parameters are damaged.
func TestRedactURL(t *testing.T) {
	for in, want := range map[string]string{ //nolint:gosec // fake credentials
		"https://h/x?apikey=A&keep=1":                  "https://h/x?apikey=REDACTED&keep=1",
		"https://h/x?API_KEY=A&Token=B&i=3&r=C":        "https://h/x?API_KEY=REDACTED&Token=REDACTED&i=REDACTED&r=REDACTED",
		"https://h/x?password=p&pass=q&secret=s&key=k": "https://h/x?password=REDACTED&pass=REDACTED&secret=REDACTED&key=REDACTED",
		"https://user:pw@h/x":                          "https://REDACTED@h/x",
		"https://h/x?a=1&b=2":                          "https://h/x?a=1&b=2",
	} {
		if got := RedactURL(in); got != want {
			t.Errorf("RedactURL(%q) = %q, want %q", in, got, want)
		}
	}
	if got := RedactText(`Get "https://u:p@h/x?apikey=ZZ&a=1": dial tcp: refused`); strings.Contains(got, "ZZ") || strings.Contains(got, "u:p") {
		t.Errorf("RedactText leaks: %q", got)
	}
}
