package main

import (
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/metrics"
	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/worker"
)

const metricsTestKey = "fake-main-key-0123456789abcdef"

// serveMetrics starts serve against a news server that loses articles and
// drops connections mid-article, so missing articles, retries and the repair
// stage all happen, and returns a signed-in client.
func serveMetrics(t *testing.T, news nntptest.Options, extraEnv ...string) (*running, *client) {
	t.Helper()
	workerOptionsHook = func(o *worker.Options) {
		o.Exe, o.Env = os.Args[0], []string{"GONZO_TEST_AS_GONZO=1"}
	}
	t.Cleanup(func() { workerOptionsHook = nil })
	srv := nntptest.NewServer(t, news)
	host, portStr, _ := net.SplitHostPort(srv.Addr())
	port, _ := strconv.Atoi(portStr)
	env := append([]string{"GONZO_API_KEY=" + metricsTestKey}, extraEnv...)
	r := startServe(t, env...)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + r.addr, hc: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
	if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	c.do("GET", "/api/v1/auth/session", "", nil, &sess)
	c.csrf = sess.CSRFToken
	// Depth 1 on purpose: a connection that dies while several requests are
	// pipelined on it is not a failed fetch (nothing is counted, the requests
	// are re-issued: gonzo_server_reissues_total), so with pipelining the
	// drops below may never count as a retry. Without it each drop fails the
	// article in flight with a transient error, which is retried and counted.
	body := map[string]any{"name": "primary", "host": host, "port": port, "username": news.Username, "password": news.Password,
		"max_conns": 4, "pipeline_depth": 1, "enabled": true, "role": "primary"}
	if code := c.json("POST", "/api/v1/servers", body, nil); code != http.StatusCreated && code != http.StatusOK {
		t.Fatalf("create server = %d", code)
	}
	return r, c
}

func fetchText(t *testing.T, url string, hdr map[string]string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func snapshot(c *client) metrics.Snapshot {
	c.t.Helper()
	var s metrics.Snapshot
	if code := c.do("GET", "/api/v1/metrics", "", nil, &s); code != http.StatusOK {
		c.t.Fatalf("GET /api/v1/metrics = %d", code)
	}
	return s
}

// TestMetricsCoverage (GONZBD-81.1): every measurement of spec section 17 is
// present in the native API and moves during a real download through the
// engine, the NNTP pool, the servers manager and the post-processing
// pipeline, against a server that drops articles and connections. The list
// is metrics.Spec17, so a measurement added to the spec table without a
// metric, or a metric that stops being fed, fails here.
// Fails if: a collector is not registered in the app wiring, a hot-path
// counter is not incremented (decode time, write latency, retries, network
// bytes), stage timings are not reported by the pipeline, or the HTTP/event
// timings are not recorded.
func TestMetricsCoverage(t *testing.T) {
	rel, err := nntptest.ReleaseWithPar2(81, nntptest.ReleaseSpec{
		Name:        "Metrics.Release",
		Files:       []nntptest.FileSpec{{Name: "movie.mkv", Size: 2_000_000}, {Name: "extra.nfo", Size: 3_000}},
		ArticleSize: 100_000,
	}, nntptest.Par2Options{RecoveryPercent: 20, SliceSize: 100_000, Volumes: 4})
	if err != nil {
		t.Fatal(err)
	}
	missing := nntptest.DropArticles(rel, "movie.mkv", 3, 11)
	r, c := serveMetrics(t, nntptest.Options{
		Articles: rel.Articles, Missing: missing, Username: "u", Password: "p",
		DropAfterBytes: 450_000, // connections die mid-article now and then: transient errors, retries
	}, "GONZO_METRICS=1")

	before := snapshot(c)
	id := submitNZB(c, "Metrics.Release", rel.NZB)
	if state, why := waitTerminal(t, c, id); state != "completed" {
		t.Fatalf("job %s: %s\nlogs:\n%s", state, why, r.logs)
	}
	// One more sample after the job so gauges and rates have settled.
	time.Sleep(2500 * time.Millisecond)
	after := snapshot(c)

	for _, req := range metrics.Spec17 {
		for _, name := range req.Names {
			if _, ok := metrics.Lookup(after.Families, name); !ok {
				t.Errorf("%s: metric %s is not exposed", req.Item, name)
			}
		}
		for _, spec := range req.Moving {
			b, _ := metrics.Lookup(before.Families, spec)
			a, ok := metrics.Lookup(after.Families, spec)
			if !ok || a <= b {
				t.Errorf("%s: %s did not move during the download (before %v, after %v)", req.Item, spec, b, a)
			}
		}
	}

	// The digest the Diagnostics view draws agrees with the families.
	s := after.Summary
	if s.DecodedBytesTotal < 1_800_000 || s.NetworkBytesTotal < s.DecodedBytesTotal/2 {
		t.Errorf("summary totals: decoded %v network %v", s.DecodedBytesTotal, s.NetworkBytesTotal)
	}
	if len(s.Servers) != 1 || s.Servers[0].Name != "primary" || s.Servers[0].PipelineDepth != 1 || s.Servers[0].ConnCeiling != 4 {
		t.Errorf("server summary = %+v", s.Servers)
	}
	if s.Servers[0].ArticlesMissing < 2 || s.Articles.Retries < 1 {
		t.Errorf("missing %v retries %v, want missing >= 2 and retries >= 1", s.Servers[0].ArticlesMissing, s.Articles.Retries)
	}
	stages := map[string]bool{}
	for _, st := range s.Stages {
		stages[st.Stage] = st.Runs > 0
	}
	for _, want := range []string{"verify", "repair", "finalize"} {
		if !stages[want] {
			t.Errorf("stage %q not timed: %+v", want, s.Stages)
		}
	}
	if s.Process.ResidentBytes <= 0 || s.Process.Goroutines <= 0 {
		t.Errorf("process summary = %+v", s.Process)
	}
}

// TestMetricsEndpointAuthAndDefault (GONZBD-82.1): /metrics is off by
// default and answers 404 (not the app shell); when enabled it exposes the
// same families as the JSON snapshot in the Prometheus text format and
// demands the main API key (query, bearer or X-Api-Key), refusing a missing
// or wrong key and the NZB-only key.
// Fails if: the endpoint is served while disabled, is served without a key,
// accepts a wrong key, or names a family the JSON snapshot lacks.
func TestMetricsEndpointAuthAndDefault(t *testing.T) {
	t.Run("disabled by default", func(t *testing.T) {
		r, c := serveMetrics(t, nntptest.Options{Username: "u", Password: "p"})
		for _, q := range []string{"", "?apikey=" + metricsTestKey} {
			code, body := fetchText(t, "http://"+r.addr+"/metrics"+q, nil)
			if code != http.StatusNotFound || strings.Contains(body, "<html") {
				t.Errorf("/metrics%s = %d %q, want 404", q, code, body)
			}
		}
		if s := snapshot(c); len(s.Families) == 0 {
			t.Error("the JSON snapshot must work without Prometheus")
		}
	})
	t.Run("enabled", func(t *testing.T) {
		r, c := serveMetrics(t, nntptest.Options{Username: "u", Password: "p"}, "GONZO_METRICS=true", "GONZO_NZB_KEY=fake-nzb-key-0123456789abcdef")
		url := "http://" + r.addr + "/metrics"
		for name, tc := range map[string]struct {
			url  string
			hdr  map[string]string
			want int
		}{
			"no key":     {url, nil, http.StatusUnauthorized},
			"wrong key":  {url + "?apikey=nope", nil, http.StatusUnauthorized},
			"nzb key":    {url + "?apikey=fake-nzb-key-0123456789abcdef", nil, http.StatusUnauthorized},
			"query key":  {url + "?apikey=" + metricsTestKey, nil, http.StatusOK},
			"bearer":     {url, map[string]string{"Authorization": "Bearer " + metricsTestKey}, http.StatusOK},
			"x-api-key":  {url, map[string]string{"X-Api-Key": metricsTestKey}, http.StatusOK},
			"bad bearer": {url, map[string]string{"Authorization": "Bearer nope"}, http.StatusUnauthorized},
		} {
			if code, _ := fetchText(t, tc.url, tc.hdr); code != tc.want {
				t.Errorf("%s: /metrics = %d, want %d", name, code, tc.want)
			}
		}
		code, text := fetchText(t, url, map[string]string{"Authorization": "Bearer " + metricsTestKey})
		if code != http.StatusOK {
			t.Fatalf("scrape = %d", code)
		}
		for _, f := range snapshot(c).Families {
			if !strings.Contains(text, "# TYPE "+f.Name+" "+string(f.Kind)+"\n") {
				t.Errorf("/metrics lacks family %s (%s)", f.Name, f.Kind)
			}
		}
		if strings.Contains(text, metricsTestKey) {
			t.Error("the scrape leaks the API key")
		}
		if !strings.Contains(r.logs.String(), "REDACTED") || strings.Contains(r.logs.String(), metricsTestKey) {
			t.Errorf("request log must mask the apikey query parameter; logs:\n%s", r.logs)
		}
	})
}

// TestMetricNames: every metric family that /metrics and the JSON snapshot
// expose carries the gonzo_ prefix, and no family keeps the prefix of the
// product's old name (dashboards and alerts must follow the rename).
// Fails if: a registered family does not start with "gonzo_", or one starts
// with the old prefix.
func TestMetricNames(t *testing.T) {
	r, c := serveMetrics(t, nntptest.Options{Username: "u", Password: "p"}, "GONZO_METRICS=true")
	code, text := fetchText(t, "http://"+r.addr+"/metrics", map[string]string{"Authorization": "Bearer " + metricsTestKey})
	if code != http.StatusOK {
		t.Fatalf("scrape = %d", code)
	}
	families := 0
	for _, line := range strings.Split(text, "\n") {
		if f := strings.Fields(line); len(f) >= 3 && f[0] == "#" && f[1] == "TYPE" {
			families++
			if !strings.HasPrefix(f[2], "gonzo_") {
				t.Errorf("/metrics family %q lacks the gonzo_ prefix", f[2])
			}
		}
	}
	if families == 0 {
		t.Fatal("/metrics exposes no family")
	}
	for _, f := range snapshot(c).Families {
		if !strings.HasPrefix(f.Name, "gonzo_") {
			t.Errorf("snapshot family %q lacks the gonzo_ prefix", f.Name)
		}
	}
	if strings.Contains(text, "gonzb"+"d_") {
		t.Error("/metrics still carries a series with the old prefix")
	}
}
