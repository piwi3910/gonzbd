package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestWidgetEndpoint (GONZBD-208) runs `gonzbd serve` and fails if
//   - GET /api/v1/widget lacks one of the documented fields, or nests, or holds
//     an API key, a path, an address or a password;
//   - a key with the widget scope can do anything beyond that endpoint and the
//     SABnzbd API's read modes the dashboard widgets use (queue and history
//     lists, the connection check): the native queue, status, settings and the
//     writes, and the SABnzbd API's pause, queue changes, configuration and adds;
//   - the SABnzbd queue lacks the fields Homepage and Homarr read, or the
//     translate call Homarr checks the connection with is not answered;
//   - the other keys and a session do not read the endpoint as they should (the
//     read-only key and the session may; the NZB and metrics keys may not);
//   - the state does not follow the pause switch.
func TestWidgetEndpoint(t *testing.T) {
	r := startServe(t)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	jar, _ := cookiejar.New(nil)
	c := &client{t: t, base: "http://" + r.addr, hc: &http.Client{Jar: jar, Timeout: 10 * time.Second}}
	if code := c.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse"}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	c.refreshCSRF()

	newKey := func(name, scope string) string {
		t.Helper()
		var k struct {
			Key string `json:"key"`
		}
		if code := c.json("POST", "/api/v1/apikeys", map[string]string{"name": name, "scope": scope}, &k); code != http.StatusCreated || k.Key == "" {
			t.Fatalf("create %s key = %d", scope, code)
		}
		return k.Key
	}
	widgetKey, readKey, metricsKey := newKey("homepage", "widget"), newKey("viewer", "read_only"), newKey("scraper", "metrics")
	var main struct {
		Key string `json:"key"`
	}
	if c.do("GET", "/api/v1/apikeys/main/reveal", "", nil, &main) != 200 {
		t.Fatal("reveal the main key")
	}
	var nzb struct {
		Key string `json:"key"`
	}
	if c.do("GET", "/api/v1/apikeys/nzb/reveal", "", nil, &nzb) != 200 {
		t.Fatal("reveal the NZB key")
	}

	call := func(method, path, key string, body io.Reader) (int, []byte) {
		t.Helper()
		req, err := http.NewRequest(method, c.base+path, body)
		if err != nil {
			t.Fatal(err)
		}
		if key != "" {
			req.Header.Set("X-Api-Key", key)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, b
	}

	// The fields.
	code, body := call("GET", "/api/v1/widget", widgetKey, nil)
	if code != 200 {
		t.Fatalf("widget with a widget key = %d %s", code, body)
	}
	var w map[string]any
	if err := json.Unmarshal(body, &w); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"state", "paused", "speed_bytes_per_second", "queue_jobs", "bytes_left", "time_left_seconds", "time_left", "current_job",
		"current_job_time_left_seconds", "disk_free_incomplete_bytes", "disk_free_complete_bytes", "completed_today", "failed_today",
		"bandwidth_limit_bytes_per_second", "bandwidth_percent", "at"} {
		v, ok := w[f]
		if !ok {
			t.Errorf("the widget has no %s", f)
		}
		switch v.(type) {
		case map[string]any, []any:
			t.Errorf("%s is nested: %v", f, v)
		}
	}
	if w["state"] != "idle" || w["paused"] != false || w["queue_jobs"] != 0.0 || w["time_left"] != "0:00:00" {
		t.Errorf("an empty queue = %v", w)
	}
	if free, _ := w["disk_free_incomplete_bytes"].(float64); free <= 0 {
		t.Errorf("free space = %v", w["disk_free_incomplete_bytes"])
	}
	// No secrets: none of the keys, and nothing that looks like a path or an address.
	for _, secret := range []string{main.Key, nzb.Key, widgetKey, readKey, metricsKey, "correct horse"} {
		if strings.Contains(string(body), secret) {
			t.Errorf("the widget holds a secret: %q", secret)
		}
	}
	if strings.Contains(string(body), `"/`) || strings.Contains(string(body), "http") {
		t.Errorf("the widget holds a path or an address: %s", body)
	}

	// Who may read it.
	for name, want := range map[string]struct {
		key  string
		code int
	}{"main": {main.Key, 200}, "read_only": {readKey, 200}, "widget": {widgetKey, 200},
		"nzb": {nzb.Key, 403}, "metrics": {metricsKey, 403}, "no credential": {"", 401}} {
		if got, _ := call("GET", "/api/v1/widget", want.key, nil); got != want.code {
			t.Errorf("widget with the %s key = %d, want %d", name, got, want.code)
		}
	}
	if c.do("GET", "/api/v1/widget", "", nil, nil) != 200 {
		t.Error("a signed-in session cannot read the widget")
	}

	// What the widget key may not do on the native API.
	for _, tc := range []struct{ method, path, body string }{
		{"GET", "/api/v1/queue", ""}, {"GET", "/api/v1/status", ""}, {"PUT", "/api/v1/status", `{"downloads_paused":true}`},
		{"GET", "/api/v1/settings/integrations", ""}, {"GET", "/api/v1/integrations", ""}, {"GET", "/api/v1/apikeys", ""},
		{"POST", "/api/v1/jobs", ""}, {"GET", "/api/v1/history", ""}, {"POST", "/api/v1/widget", ""}, {"DELETE", "/api/v1/widget", ""},
	} {
		var rd io.Reader
		if tc.body != "" {
			rd = strings.NewReader(tc.body)
		}
		if got, _ := call(tc.method, tc.path, widgetKey, rd); got != http.StatusForbidden && got != http.StatusMethodNotAllowed {
			t.Errorf("%s %s with the widget key = %d, want 403", tc.method, tc.path, got)
		}
	}
	if st := func() bool {
		var s struct {
			DownloadsPaused bool `json:"downloads_paused"`
		}
		c.do("GET", "/api/v1/status", "", nil, &s)
		return s.DownloadsPaused
	}(); st {
		t.Fatal("a refused PUT paused the downloads")
	}

	// The SABnzbd API: what Homepage reads (mode=queue: queue.speed, queue.noofslots, queue.timeleft)
	// and Homarr (mode=translate&value=ping, mode=queue with paused, kbpersec and slots, mode=history).
	sab := func(query string) (int, map[string]any) {
		t.Helper()
		code, b := call("GET", "/api?output=json&apikey="+widgetKey+"&"+query, "", nil)
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		return code, m
	}
	if _, m := sab("mode=queue"); m["queue"] == nil {
		t.Fatalf("mode=queue = %v", m)
	} else {
		q := m["queue"].(map[string]any)
		for _, f := range []string{"speed", "noofslots", "timeleft", "paused", "kbpersec", "slots"} {
			if _, ok := q[f]; !ok {
				t.Errorf("queue.%s is missing", f)
			}
		}
		// Homepage splits queue.speed at the space and reads the unit from "BKMGTP".
		if sp, _ := q["speed"].(string); !regexp.MustCompile(`^\d+(\.\d+)? [BKMGTP]$`).MatchString(sp) {
			t.Errorf("queue.speed = %q, not the number, a space and one unit letter Homepage parses", q["speed"])
		}
	}
	if _, m := sab("mode=translate&value=ping"); m["value"] != "ping" {
		t.Errorf("mode=translate = %v", m)
	}
	if _, m := sab("mode=history&limit=5"); m["history"] == nil {
		t.Errorf("mode=history = %v", m)
	}
	if _, m := sab("mode=version"); m["version"] == nil {
		t.Errorf("mode=version = %v", m)
	}
	for _, q := range []string{"mode=pause", "mode=resume", "mode=queue&name=pause&value=all", "mode=queue&name=delete&value=all", "mode=history&name=delete&value=all",
		"mode=get_config", "mode=fullstatus", "mode=addurl&name=http://example.invalid/x.nzb", "mode=switch&value=a&value2=1", "mode=rss_now", "mode=retry&value=a"} {
		if _, m := sab(q); m["error"] != "API Key Incorrect" {
			t.Errorf("%s with the widget key = %v, want API Key Incorrect", q, m)
		}
	}
	if st := func() bool {
		var s struct {
			DownloadsPaused bool `json:"downloads_paused"`
		}
		c.do("GET", "/api/v1/status", "", nil, &s)
		return s.DownloadsPaused
	}(); st {
		t.Fatal("a refused SABnzbd pause paused the downloads")
	}

	// The state follows the pause switch.
	if c.json("PUT", "/api/v1/status", map[string]any{"downloads_paused": true}, nil) != 200 {
		t.Fatal("pause")
	}
	_, body = call("GET", "/api/v1/widget", widgetKey, nil)
	_ = json.Unmarshal(body, &w)
	if w["state"] != "paused" || w["paused"] != true {
		t.Errorf("paused: %v", w)
	}
}
