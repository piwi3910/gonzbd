package main

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/nntptest"
	"github.com/piwi3910/gonzo/internal/torrentdl/torrenttest"
)

// TestCompatAddIgnoresStartPausedDefault (GONZBD-313, end to end through serve): with the instance
// default "start new downloads paused" on, a native add that leaves start_paused out is paused, but
// an NZB added through the SABnzbd API, a torrent added through the qBittorrent API and an NZB dropped
// in the watched folder all start as before: Sonarr and Radarr expect a download to start.
// Fails if any of the three is recorded paused, or the native add is not (the setting did not take).
func TestCompatAddIgnoresStartPausedDefault(t *testing.T) {
	t.Parallel() // its own server, state and ports; the hooks it relies on are the same for every test (hooks_test.go)
	watch := t.TempDir()
	sw := torrenttest.New(t, "Compat.S01E01.720p-GRP", map[string][]byte{"Compat.S01E01.720p-GRP.mkv": randBytes(21, 60_000)}, 16<<10)
	r := startServe(t, "GONZO_API_KEY="+testMainKey, "GONZO_NZB_KEY="+testNZBKey, "GONZO_URL_FETCH_ALLOW_PRIVATE=true", "GONZO_WATCH_DIR="+watch)
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	base := "http://" + r.addr
	jar, _ := cookiejar.New(nil)
	admin := &client{t: t, base: base, hc: &http.Client{Jar: jar, Timeout: 20 * time.Second}}
	if code := admin.json("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "correct horse battery"}, nil); code >= 300 {
		t.Fatalf("setup = %d", code)
	}
	admin.refreshCSRF()
	if code := admin.json("PUT", "/api/v1/settings/general", map[string]any{"start_paused_default": true}, nil); code != http.StatusOK {
		t.Fatalf("turn the default on = %d", code)
	}

	nzb := func(seed int64, name string) []byte {
		return nntptest.GenerateRelease(seed, nntptest.ReleaseSpec{Name: name, Files: []nntptest.FileSpec{{Name: "a.bin", Size: 50_000}}, ArticleSize: 50_000}).NZB
	}

	// Native API: start_paused left out, so the default applies.
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("nzb", "Native.Release.nzb")
	_, _ = fw.Write(nzb(31, "Native.Release"))
	_ = w.Close()
	if code := admin.do("POST", "/api/v1/jobs", w.FormDataContentType(), &mp, nil); code != http.StatusCreated {
		t.Fatalf("native add = %d", code)
	}

	// SABnzbd API.
	mp.Reset()
	w = multipart.NewWriter(&mp)
	fw, _ = w.CreateFormFile("name", "Sab.Release.nzb")
	_, _ = fw.Write(nzb(32, "Sab.Release"))
	_ = w.WriteField("mode", "addfile")
	_ = w.WriteField("apikey", testMainKey)
	_ = w.WriteField("output", "json")
	_ = w.Close()
	resp, err := http.Post(base+"/sabnzbd/api", w.FormDataContentType(), &mp) //nolint:noctx // test
	if err != nil {
		t.Fatal(err)
	}
	if add := decodeSab(t, resp); add["status"] != true {
		t.Fatalf("SAB add = %v", add)
	}

	// qBittorrent API.
	hc := &http.Client{Jar: func() *cookiejar.Jar { j, _ := cookiejar.New(nil); return j }(), Timeout: 20 * time.Second}
	if code, body := qbitCall(t, hc, base, http.MethodPost, "/api/v2/auth/login", url.Values{"username": {"sonarr"}, "password": {testMainKey}}); code != 200 || body != "Ok." {
		t.Fatalf("qbit login: %d %q", code, body)
	}
	mp.Reset()
	w = multipart.NewWriter(&mp)
	fw, _ = w.CreateFormFile("torrents", "Compat.S01E01.720p-GRP.torrent")
	_, _ = fw.Write(sw.Torrent)
	_ = w.Close()
	req, _ := http.NewRequest(http.MethodPost, base+"/api/v2/torrents/add", &mp) //nolint:noctx // test
	req.Header.Set("Content-Type", w.FormDataContentType())
	qr, err := hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	qb, _ := io.ReadAll(qr.Body)
	_ = qr.Body.Close()
	if qr.StatusCode != 200 || string(qb) != "Ok." {
		t.Fatalf("qbit add: %d %q", qr.StatusCode, qb)
	}

	// The watched folder.
	if err := os.WriteFile(filepath.Join(watch, "Watched.Release.nzb"), nzb(33, "Watched.Release"), 0o600); err != nil {
		t.Fatal(err)
	}

	// A job leaves the queue when it ends (the torrent finishes at once and seeds), so every state a
	// job was seen in is kept.
	seen := map[string]map[string]bool{}
	waitFor(t, "all four jobs seen in the queue", 45*time.Second, func() bool {
		var q struct {
			Jobs []struct{ Name, State string } `json:"jobs"`
		}
		if admin.json("GET", "/api/v1/queue?limit=100", nil, &q) != 200 {
			return false
		}
		for _, j := range q.Jobs {
			if seen[j.Name] == nil {
				seen[j.Name] = map[string]bool{}
			}
			seen[j.Name][j.State] = true
		}
		return len(seen) == 4
	})
	for name, states := range seen {
		if strings.HasPrefix(name, "Native.Release") {
			if !states["paused"] {
				t.Errorf("the native add (start_paused left out, default on) was %v, want paused", states)
			}
		} else if states["paused"] {
			t.Errorf("%s was paused: the default must not reach the SABnzbd and qBittorrent APIs or the watched folder", name)
		}
	}
}
