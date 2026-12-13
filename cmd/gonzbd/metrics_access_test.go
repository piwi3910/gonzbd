package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// metricsSettings reads or changes the stored /metrics settings.
type metricsSettings struct {
	Enabled        bool   `json:"enabled"`
	TrustedNetwork bool   `json:"trusted_network"`
	GrafanaURL     string `json:"grafana_url"`
}

// TestMetricsSettingRuntime (GONZBD-150): /metrics is off by default, and the
// stored setting turns it on and off without a restart; with "trusted
// network" on, a request from the local network needs no key while one that
// arrives through an untrusted proxy still does; the Grafana address is
// stored and validated, and the dashboard downloads.
// Fails if: the endpoint is on by default, a change needs a restart, the
// trusted-network switch lets in a request behind an unconfigured proxy or
// is on without being asked, a bad Grafana address is stored, or the
// dashboard is not served as a JSON download.
func TestMetricsSettingRuntime(t *testing.T) {
	r, c := serveMetrics(t, nntptest.Options{Username: "u", Password: "p"})
	url := "http://" + r.addr + "/metrics"
	bearer := map[string]string{"Authorization": "Bearer " + metricsTestKey}
	status := func(hdr map[string]string) int {
		t.Helper()
		code, body := fetchText(t, url, hdr)
		if code == http.StatusNotFound && strings.Contains(body, "<html") {
			t.Fatal("/metrics answered with the app shell")
		}
		return code
	}

	var s metricsSettings
	if code := c.do("GET", "/api/v1/settings/metrics", "", nil, &s); code != http.StatusOK || s.Enabled || s.TrustedNetwork || s.GrafanaURL != "" {
		t.Fatalf("defaults = %d %+v, want everything off", code, s)
	}
	if got := status(bearer); got != http.StatusNotFound {
		t.Fatalf("disabled by default: /metrics = %d", got)
	}

	if code := c.json("PUT", "/api/v1/settings/metrics", map[string]any{"enabled": true}, &s); code != http.StatusOK || !s.Enabled {
		t.Fatalf("enable = %d %+v", code, s)
	}
	if got := status(nil); got != http.StatusUnauthorized {
		t.Errorf("enabled without a key = %d, want 401", got)
	}
	if got := status(bearer); got != http.StatusOK {
		t.Errorf("enabled with the main key = %d, want 200", got)
	}

	// Trusted network: the test client is on loopback.
	if code := c.json("PUT", "/api/v1/settings/metrics", map[string]any{"trusted_network": true}, &s); code != http.StatusOK || !s.TrustedNetwork || !s.Enabled {
		t.Fatalf("trusted network = %d %+v (the other fields must keep their value)", code, s)
	}
	if got := status(nil); got != http.StatusOK {
		t.Errorf("loopback without a key, trusted network on = %d, want 200", got)
	}
	if got := status(map[string]string{"X-Forwarded-For": "10.0.0.7"}); got != http.StatusUnauthorized {
		t.Errorf("behind a proxy that is not trusted = %d, want 401", got)
	}
	if got := status(map[string]string{"Authorization": "Bearer nope"}); got != http.StatusOK {
		t.Errorf("trusted network with a wrong key = %d; the network decides, not the key", got)
	}
	if code := c.json("PUT", "/api/v1/settings/metrics", map[string]any{"trusted_network": false}, &s); code != http.StatusOK {
		t.Fatalf("trusted network off = %d", code)
	}
	if got := status(nil); got != http.StatusUnauthorized {
		t.Errorf("trusted network off, no key = %d, want 401", got)
	}

	// Grafana address.
	for _, bad := range []string{"javascript:alert(1)", "ftp://x/y", "https://u:p@grafana.lan/", "grafana.lan/d/x", "http://"} {
		if code := c.json("PUT", "/api/v1/settings/metrics", map[string]any{"grafana_url": bad}, nil); code != http.StatusBadRequest {
			t.Errorf("grafana_url %q = %d, want 400", bad, code)
		}
	}
	if code := c.json("PUT", "/api/v1/settings/metrics", map[string]any{"grafana_url": " https://grafana.lan/d/gonzbd "}, &s); code != http.StatusOK || s.GrafanaURL != "https://grafana.lan/d/gonzbd" {
		t.Fatalf("grafana_url = %d %+v", code, s)
	}

	// The dashboard downloads.
	req, _ := http.NewRequest(http.MethodGet, "http://"+r.addr+"/api/v1/metrics/dashboard", nil)
	req.Header.Set("X-Csrf-Token", c.csrf)
	resp, err := c.hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK || !strings.Contains(resp.Header.Get("Content-Disposition"), "attachment") || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		t.Errorf("dashboard = %d %v", resp.StatusCode, resp.Header)
	}

	// Switching off takes effect at once, and survives a read.
	if code := c.json("PUT", "/api/v1/settings/metrics", map[string]any{"enabled": false}, &s); code != http.StatusOK || s.Enabled {
		t.Fatalf("disable = %d %+v", code, s)
	}
	if got := status(bearer); got != http.StatusNotFound {
		t.Errorf("disabled again: /metrics = %d, want 404", got)
	}
	if code := c.do("GET", "/api/v1/settings/metrics", "", nil, &s); code != http.StatusOK || s.Enabled || s.GrafanaURL == "" {
		t.Errorf("stored settings = %+v", s)
	}
}

// TestMetricsKeyScope (GONZBD-150, GONZBD-ADR-13): a client key with the
// "metrics" scope reads /metrics and nothing else; the main key still does,
// while the NZB key, a read-only client key, a revoked metrics key and a
// disabled one do not. A metrics key is refused by the SABnzbd API.
// Fails if: the scope is not accepted when creating a key, /metrics refuses
// it, it opens the SABnzbd API, or another scope reads /metrics.
func TestMetricsKeyScope(t *testing.T) {
	r, c := serveMetrics(t, nntptest.Options{Username: "u", Password: "p"}, "GONZBD_METRICS=1", "GONZBD_NZB_KEY=fake-nzb-key-0123456789abcdef")
	url := "http://" + r.addr + "/metrics"

	type created struct {
		ID  string `json:"id"`
		Key string `json:"key"`
	}
	mk := func(name, scope string) created {
		t.Helper()
		var k created
		if code := c.json("POST", "/api/v1/apikeys", map[string]string{"name": name, "scope": scope}, &k); code != http.StatusCreated || k.Key == "" {
			t.Fatalf("create %s key = %d", scope, code)
		}
		return k
	}
	scraper, reader := mk("Prometheus", "metrics"), mk("Reader", "read_only")

	for name, tc := range map[string]struct {
		url  string
		hdr  map[string]string
		want int
	}{
		"metrics key, bearer": {url, map[string]string{"Authorization": "Bearer " + scraper.Key}, http.StatusOK},
		"metrics key, query":  {url + "?apikey=" + scraper.Key, nil, http.StatusOK},
		"main key":            {url, map[string]string{"Authorization": "Bearer " + metricsTestKey}, http.StatusOK},
		"read-only key":       {url, map[string]string{"Authorization": "Bearer " + reader.Key}, http.StatusUnauthorized},
		"nzb key":             {url + "?apikey=fake-nzb-key-0123456789abcdef", nil, http.StatusUnauthorized},
		"no key":              {url, nil, http.StatusUnauthorized},
	} {
		if code, _ := fetchText(t, tc.url, tc.hdr); code != tc.want {
			t.Errorf("%s: /metrics = %d, want %d", name, code, tc.want)
		}
	}

	// The metrics key does not open the SABnzbd API.
	_, body := fetchText(t, "http://"+r.addr+"/api?mode=queue&output=json&apikey="+scraper.Key, nil)
	if strings.Contains(body, `"queue"`) || !strings.Contains(strings.ToLower(body), "incorrect") {
		t.Errorf("SABnzbd API with a metrics key: %s", body)
	}

	// Off and revoked keys stop working.
	if code := c.json("PATCH", "/api/v1/apikeys/"+scraper.ID, map[string]any{"enabled": false}, nil); code != http.StatusOK {
		t.Fatalf("disable key = %d", code)
	}
	if code, _ := fetchText(t, url+"?apikey="+scraper.Key, nil); code != http.StatusUnauthorized {
		t.Errorf("disabled metrics key = %d, want 401", code)
	}
	again := mk("Prometheus 2", "metrics")
	if code := c.json("POST", "/api/v1/apikeys/"+again.ID+"/revoke", nil, nil); code >= 300 {
		t.Fatalf("revoke = %d", code)
	}
	if code, _ := fetchText(t, url+"?apikey="+again.Key, nil); code != http.StatusUnauthorized {
		t.Errorf("revoked metrics key = %d, want 401", code)
	}
}
