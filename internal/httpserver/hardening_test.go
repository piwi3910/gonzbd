package httpserver

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func prefixes(t *testing.T, cidrs ...string) []netip.Prefix {
	t.Helper()
	var out []netip.Prefix
	for _, c := range cidrs {
		p, err := netip.ParsePrefix(c)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, p)
	}
	return out
}

// TestClientResolution fails if forwarded headers are believed from an
// untrusted peer, if a forged left-most X-Forwarded-For entry is believed
// behind a trusted proxy, or if a chain of trusted proxies is not walked.
func TestClientResolution(t *testing.T) {
	trusted := prefixes(t, "10.0.0.0/8", "192.168.1.5/32")
	cases := []struct {
		name, peer, xff, proto string
		wantIP                 string
		wantSecure             bool
	}{
		{"untrusted peer ignores headers", "198.51.100.7:1234", "1.2.3.4", "https", "198.51.100.7", false},
		{"trusted peer, one hop", "10.1.2.3:99", "203.0.113.9", "https", "203.0.113.9", true},
		{"forged left entry", "10.1.2.3:99", "6.6.6.6, 203.0.113.9", "", "203.0.113.9", false},
		{"chain of trusted proxies", "10.1.2.3:99", "203.0.113.9, 10.9.9.9", "http", "203.0.113.9", false},
		{"all hops trusted keeps the left-most", "10.1.2.3:99", "10.4.4.4, 10.9.9.9", "", "10.4.4.4", false},
		{"garbage keeps the peer", "10.1.2.3:99", "not-an-ip", "", "10.1.2.3", false},
		{"no header", "192.168.1.5:80", "", "", "192.168.1.5", false},
		{"ipv4-mapped peer", "[::ffff:10.0.0.1]:80", "203.0.113.1", "", "203.0.113.1", false},
	}
	for _, tc := range cases {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = tc.peer
		if tc.xff != "" {
			req.Header.Set("X-Forwarded-For", tc.xff)
		}
		if tc.proto != "" {
			req.Header.Set("X-Forwarded-Proto", tc.proto)
		}
		got := resolveClient(req, trusted)
		if got.ip != tc.wantIP || got.secure != tc.wantSecure {
			t.Errorf("%s: got %+v, want ip %s secure %v", tc.name, got, tc.wantIP, tc.wantSecure)
		}
	}
	if got := ClientIP(httptest.NewRequest("GET", "/", nil)); got != "192.0.2.1" {
		t.Errorf("ClientIP without middleware = %q, want the peer", got)
	}
}

// TestDrainRefusesWrites fails if, after Drain, a write or a SABnzbd add*
// request is still served, or if reads and probes stop working, or readiness
// stays true.
func TestDrainRefusesWrites(t *testing.T) {
	s := New(Options{Addr: "x"})
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	s.Handle("POST /api/v1/jobs", ok)
	s.Handle("GET /api/v1/queue", ok)
	s.Handle("GET /sabnzbd/api", ok)
	s.MarkStarted()
	s.SetReady(true)
	h := s.Handler()
	do := func(method, target string) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
		return rec.Code
	}
	if do("POST", "/api/v1/jobs") != 200 || do("GET", "/healthz/ready") != 200 {
		t.Fatal("not serving before Drain")
	}
	s.Drain()
	for _, c := range []struct {
		method, target string
		want           int
	}{
		{"POST", "/api/v1/jobs", 503},
		{"GET", "/sabnzbd/api?mode=addurl&name=x", 503},
		{"GET", "/sabnzbd/api?mode=addfile", 503},
		{"GET", "/api/v1/queue", 200},
		{"GET", "/sabnzbd/api?mode=queue", 200},
		{"GET", "/healthz/live", 200},
		{"GET", "/healthz/ready", 503},
	} {
		if got := do(c.method, c.target); got != c.want {
			t.Errorf("%s %s during drain = %d, want %d", c.method, c.target, got, c.want)
		}
	}
}

// TestBasePathServesUI fails if the UI, its assets or a client-side route
// are not served below the base path, or leak to the root.
func TestBasePathServesUI(t *testing.T) {
	ui := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/", "/queue/1":
			_, _ = w.Write([]byte("<html>index</html>"))
		case "/assets/app.js":
			_, _ = w.Write([]byte("console.log(1)"))
		default:
			http.NotFound(w, r)
		}
	})
	s := New(Options{BaseURL: "/gonzbd/", UI: ui})
	h := s.Handler()
	get := func(target string) (int, string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", target, nil))
		return rec.Code, rec.Body.String()
	}
	for target, want := range map[string]string{
		"/gonzbd/": "index", "/gonzbd/queue/1": "index", "/gonzbd/assets/app.js": "console.log",
	} {
		if code, body := get(target); code != 200 || !strings.Contains(body, want) {
			t.Errorf("GET %s = %d %q", target, code, body)
		}
	}
	if code, _ := get("/assets/app.js"); code != 404 {
		t.Errorf("asset served at the root: %d", code)
	}
}
