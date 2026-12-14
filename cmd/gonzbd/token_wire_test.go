package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

// TestNativeAPIWithTokenEndToEnd fails if the personal tokens, the per-app keys, the audit trail
// or the Deprecation header are not wired into `gonzbd serve` (GONZBD-214).
func TestNativeAPIWithTokenEndToEnd(t *testing.T) {
	r := startServe(t)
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

	var tok struct {
		Token  string `json:"token"`
		Prefix string `json:"prefix"`
	}
	if code := c.json("POST", "/api/v1/me/tokens", map[string]string{"name": "ci", "scope": "write"}, &tok); code != http.StatusCreated || tok.Token == "" {
		t.Fatalf("create token = %d", code)
	}
	var key struct {
		Key string `json:"key"`
	}
	if code := c.do("GET", "/api/v1/apikeys/main/reveal", "", nil, &key); code != 200 || key.Key == "" {
		t.Fatalf("reveal = %d", code)
	}

	// A plain client: no cookie, no Origin, no CSRF header.
	call := func(method, path string, body *bytes.Buffer, ct string, hdr map[string]string) (int, http.Header) {
		t.Helper()
		if body == nil {
			body = &bytes.Buffer{}
		}
		req, err := http.NewRequest(method, c.base+path, body)
		if err != nil {
			t.Fatal(err)
		}
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode, resp.Header
	}
	bearer := map[string]string{"Authorization": "Bearer " + tok.Token}
	if code, _ := call("GET", "/api/v1/queue", nil, "", bearer); code != 200 {
		t.Fatalf("queue with a token = %d", code)
	}
	if code, _ := call("GET", "/api/v1/queue", nil, "", map[string]string{"X-Api-Key": key.Key}); code != 200 {
		t.Fatalf("queue with the main key = %d", code)
	}
	if code, _ := call("GET", "/api/v1/queue?apikey="+key.Key, nil, "", nil); code != 401 {
		t.Fatalf("key in the query string = %d", code)
	}
	if code, _ := call("GET", "/api/v1/users", nil, "", bearer); code != 403 {
		t.Fatalf("a write token reads the user list = %d", code)
	}

	rel := nntptest.GenerateRelease(3, nntptest.ReleaseSpec{Name: "Token.Release", Files: []nntptest.FileSpec{{Name: "a.bin", Size: 50_000}}, ArticleSize: 50_000})
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", "Token.Release.nzb")
	_, _ = fw.Write(rel.NZB)
	_ = w.Close()
	if code, _ := call("POST", "/api/v1/jobs", &mp, w.FormDataContentType(), bearer); code != http.StatusCreated {
		t.Fatalf("submit with a token = %d", code)
	}

	// The deprecated alias carries the header from the document.
	code, h := call("GET", "/api/v1/webhooks", nil, "", bearer)
	if code != 200 && code != 501 {
		t.Fatalf("webhooks = %d", code)
	}
	if got := h.Get("Deprecation"); !strings.HasPrefix(got, "@") {
		t.Fatalf("Deprecation = %q", got)
	}
	if code, h := call("GET", "/api/v1/queue", nil, "", bearer); code != 200 || h.Get("Deprecation") != "" {
		t.Fatalf("queue Deprecation = %q", h.Get("Deprecation"))
	}

	// The audit trail names the user and the token (name and prefix), and never the secret. The
	// activity log is written in the background, so wait for it.
	var found string
	waitFor(t, "the audit entry", 10*time.Second, func() bool {
		var list struct {
			Events []struct {
				Type, Title, Detail, Actor string
			} `json:"events"`
		}
		b := &bytes.Buffer{}
		resp, err := c.hc.Get(c.base + "/api/v1/activity?source=audit&limit=200")
		if err != nil {
			return false
		}
		_, _ = b.ReadFrom(resp.Body)
		_ = resp.Body.Close()
		_ = json.Unmarshal(b.Bytes(), &list)
		for _, e := range list.Events {
			if e.Type == "audit.api.call" && strings.Contains(e.Detail, "POST /api/v1/jobs") {
				found = e.Actor + " | " + e.Detail
				return true
			}
		}
		return false
	})
	if !strings.HasPrefix(found, "admin | ") || !strings.Contains(found, `token "ci" (`+tok.Prefix+`)`) || strings.Contains(found, tok.Token) {
		t.Fatalf("audit entry = %q", found)
	}
}
