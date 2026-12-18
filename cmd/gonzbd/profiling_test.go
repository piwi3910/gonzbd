package main

import (
	"bytes"
	"io"
	"net/http"
	"testing"
	"time"
)

// TestProfilingEndpoint: GET /api/v1/debug/pprof/{name} answers 404 to everyone while profiling
// is off, and when it is on only the admin (a session or the main key) gets a profile: a user, a
// viewer-level credential and the NZB-only key are refused, and the SABnzbd API path never serves
// it. Fails if the route can be reached by a role below admin, if it is on without the switch, or
// if it is mounted under /sabnzbd/api.
func TestProfilingEndpoint(t *testing.T) {
	const nzbKey = "fake-nzb-key-for-profiling-0001"
	fetch := func(c *client, path string, hdr map[string]string) (int, []byte) {
		req, err := http.NewRequest("GET", c.base+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := c.hc.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, b
	}
	get := func(c *client, path string, hdr map[string]string) (int, int) {
		code, b := fetch(c, path, hdr)
		return code, len(b)
	}
	for _, on := range []bool{false, true} {
		env := []string{"GONZBD_API_KEY=" + ownMainKey, "GONZBD_NZB_KEY=" + nzbKey}
		if on {
			env = append(env, "GONZBD_PROFILING=true")
		}
		f := newOwnFixture(t, env[1:]...)
		const heap, cpu = "/api/v1/debug/pprof/heap", "/api/v1/debug/pprof/profile?seconds=1"
		key := map[string]string{"X-Api-Key": ownMainKey}
		nzb := map[string]string{"X-Api-Key": nzbKey}
		if !on {
			for name, c := range map[string]*client{"admin": f.admin, "alice": f.alice} {
				code, _ := get(c, heap, nil)
				want := http.StatusNotFound
				if name == "alice" {
					want = http.StatusForbidden
				}
				if code != want {
					t.Errorf("profiling off: %s = %d, want %d", name, code, want)
				}
			}
			if code, _ := get(f.admin, heap, key); code != http.StatusNotFound {
				t.Errorf("profiling off: main key = %d, want 404", code)
			}
			continue
		}
		if code, n := get(f.admin, heap, nil); code != http.StatusOK || n == 0 {
			t.Errorf("admin session heap = %d (%d bytes), want 200 with a body", code, n)
		}
		if code, n := get(f.admin, "/api/v1/debug/pprof/mutex", nil); code != http.StatusOK || n == 0 {
			t.Errorf("admin session mutex = %d (%d bytes)", code, n)
		}
		start := time.Now()
		if code, n := get(f.admin, cpu, nil); code != http.StatusOK || n == 0 || time.Since(start) < 900*time.Millisecond {
			t.Errorf("admin session cpu profile = %d (%d bytes) after %v", code, n, time.Since(start))
		}
		if code, _ := get(f.admin, "/api/v1/debug/pprof/nope", nil); code != http.StatusNotFound {
			t.Errorf("unknown profile = %d, want 404", code)
		}
		if code, _ := get(f.admin, "/api/v1/debug/pprof/profile?seconds=9999", nil); code != http.StatusBadRequest {
			t.Errorf("seconds=9999 = %d, want 400", code)
		}
		if code, _ := get(f.admin, "/api/v1/debug/pprof/cmdline", nil); code != http.StatusNotFound {
			t.Errorf("cmdline = %d, want 404 (not served)", code)
		}
		anon := &client{t: t, base: f.admin.base, hc: &http.Client{Timeout: 10 * time.Second}}
		if code, n := get(anon, heap, key); code != http.StatusOK || n == 0 {
			t.Errorf("main key heap = %d (%d bytes), want 200", code, n)
		}
		for name, c := range map[string]struct {
			c *client
			h map[string]string
		}{
			"user session": {f.alice, nil}, "nzb key": {anon, nzb}, "no credential": {anon, nil},
		} {
			if code, _ := get(c.c, heap, c.h); code != http.StatusForbidden && code != http.StatusUnauthorized {
				t.Errorf("%s heap = %d, want 401 or 403", name, code)
			}
		}
		for _, p := range []string{"/sabnzbd/api/v1/debug/pprof/heap", "/sabnzbd/debug/pprof/heap", "/debug/pprof/heap", "/debug/pprof/"} {
			// With the web UI embedded, the UI fallback answers 200 with the HTML shell for
			// any unknown path, so the status says nothing: a served profile is gzipped
			// protobuf (or, for the index, a listing of profile links), the shell is neither.
			code, body := fetch(anon, p, key)
			if code == http.StatusOK && (bytes.HasPrefix(body, []byte{0x1f, 0x8b}) || bytes.Contains(body, []byte("/debug/pprof/heap"))) {
				t.Errorf("%s served a profile: profiles must not be served outside /api/v1/debug", p)
			}
		}
	}
}
