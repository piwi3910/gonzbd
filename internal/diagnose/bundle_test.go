package diagnose

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/config"
	"github.com/piwi3910/gonzbd/internal/metrics"
)

// Fake secrets the bundle must never contain (test values, not credentials).
const (
	fakeServerPass = "fake-server-password-one"
	fakeServerUser = "fake-usenet-username"
	fakeAPIKey     = "fake-main-api-key-aaaa" //nolint:gosec // a fake value for the redaction test
	fakeNZBKey     = "fake-nzb-only-key-bbbb"
	fakeURLKey     = "fake-indexer-url-key-cccc"
)

func fakeSources() (BundleSources, *Tail) {
	tail := NewTail(0)
	// Log lines as they could come from a component that did not redact.
	for _, l := range []string{
		"level=INFO msg=started",
		"level=WARN msg=\"fetch failed\" url=\"https://indexer.example/api?t=get&apikey=" + fakeURLKey + "&id=1\"",
		"level=ERROR msg=\"auth failed for " + fakeServerUser + " with " + fakeServerPass + "\"",
		"level=INFO msg=\"nzb link\" url=https://u:" + fakeServerPass + "@host.example/get?nzbkey=" + fakeNZBKey,
		"level=INFO msg=\"main key " + fakeAPIKey + " accepted\"",
	} {
		_, _ = tail.Write([]byte(l + "\n"))
	}
	ser := metrics.NewSeries()
	ser.Observe(&metrics.Summary{Time: time.Now(), NetworkBytesPerSec: 5})
	return BundleSources{
		Version: "v-test",
		Config: config.Config{
			Listen: ":8080", StateDir: "/state", IncompleteDir: "/inc", CompleteDir: "/done",
			APIKey: fakeAPIKey, NZBKey: fakeNZBKey,
			BaseURL: "/gonzbd",
		},
		Servers: func(context.Context) ([]BundleServer, error) {
			return []BundleServer{{ID: "s1", Name: "Alpha", Host: "news.example", Port: 563, TLS: true, MaxConns: 20, Enabled: true}}, nil
		},
		Secrets: func(context.Context) []string {
			return []string{fakeServerPass, fakeServerUser, fakeAPIKey, fakeNZBKey, "ab"}
		},
		Series:  ser,
		Summary: func() metrics.Summary { return metrics.Summary{Time: time.Now()} },
		Benchmark: func() any {
			// A benchmark note that quotes a secret-looking URL.
			return map[string]any{"note": "tested https://indexer.example/x?apikey=" + fakeURLKey}
		},
		Logs:          tail,
		SchemaVersion: func(context.Context) (int, error) { return 133, nil },
	}, tail
}

func readZip(t *testing.T, b []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	out := map[string]string{}
	for _, f := range zr.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[f.Name] = string(data)
	}
	return out
}

func TestBundleRedacted(t *testing.T) {
	src, _ := fakeSources()
	svc := &Service{Series: src.Series, Summary: src.Summary, Bundle: src}
	mux := http.NewServeMux()
	svc.Routes(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/v1/diagnostics/bundle", nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("status %d, type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment; filename=\"gonzbd-support-") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	files := readZip(t, rec.Body.Bytes())

	for _, want := range []string{
		"about.json", "config.json", "servers.json", "verdict.json", "benchmark.json",
		"metrics/summary.json", "metrics/series-1h.json", "metrics/series-24h.json", "logs/gonzbd.log",
	} {
		if _, ok := files["gonzbd-support/"+want]; !ok {
			t.Errorf("bundle lacks %s; has %v", want, keys(files))
		}
	}
	for name, body := range files {
		for _, secret := range []string{fakeServerPass, fakeServerUser, fakeAPIKey, fakeNZBKey, fakeURLKey} {
			if strings.Contains(body, secret) || strings.Contains(name, secret) {
				t.Errorf("%s contains the secret %q", name, secret)
			}
		}
	}
	// The useful parts survive.
	if c := files["gonzbd-support/config.json"]; !strings.Contains(c, "/inc") || !strings.Contains(c, "REDACTED") {
		t.Errorf("config.json lost its content or shows no masking:\n%s", c)
	}
	if a := files["gonzbd-support/about.json"]; !strings.Contains(a, `"schema_version": 133`) || !strings.Contains(a, "v-test") {
		t.Errorf("about.json:\n%s", a)
	}
	if s := files["gonzbd-support/servers.json"]; !strings.Contains(s, "news.example") {
		t.Errorf("servers.json:\n%s", s)
	}
	if l := files["gonzbd-support/logs/gonzbd.log"]; !strings.Contains(l, "msg=started") || !strings.Contains(l, "apikey=REDACTED") {
		t.Errorf("log tail:\n%s", l)
	}
}

func TestBundleServersCarryNoCredentialFields(t *testing.T) {
	// The type has no field for them: a credential cannot be added by accident.
	src, _ := fakeSources()
	var buf bytes.Buffer
	if err := WriteBundle(context.Background(), &buf, src); err != nil {
		t.Fatal(err)
	}
	s := readZip(t, buf.Bytes())["gonzbd-support/servers.json"]
	for _, bad := range []string{"password", "username", "user"} {
		if strings.Contains(strings.ToLower(s), bad) {
			t.Errorf("servers.json mentions %q:\n%s", bad, s)
		}
	}
}

func TestTailIsBounded(t *testing.T) {
	tl := NewTail(3)
	for _, l := range []string{"a", "b", "c", "d", strings.Repeat("x", 5000)} {
		_, _ = tl.Write([]byte(l + "\n"))
	}
	_, _ = tl.Write([]byte("par"))
	_, _ = tl.Write([]byte("tial\n"))
	got := tl.Lines()
	if len(got) != 3 || got[0] != "d" || got[2] != "partial" || len(got[1]) != TailLineBytes {
		t.Errorf("tail = %q", got)
	}
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
