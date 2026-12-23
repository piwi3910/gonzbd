package main

import (
	"bytes"
	"encoding/json"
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

	"github.com/piwi3910/gonzbd/internal/torrentdl/torrenttest"
)

// qbitGet and qbitPost call the qBittorrent-compatible API as Sonarr does: a cookie jar, no Origin.
func qbitCall(t *testing.T, hc *http.Client, base, method, path string, form url.Values) (int, string) {
	t.Helper()
	var body io.Reader
	target := base + path
	if method == http.MethodGet && form != nil {
		target += "?" + form.Encode()
	} else if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequest(method, target, body) //nolint:noctx // test
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("User-Agent", "Sonarr/4.0.20.3014 (alpine 3.20)")
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// TestServeQbitTorrent (GONZBD-231, end to end through serve): a client signs in to /api/v2 with the
// main key, adds a torrent file as Sonarr does (a multipart upload with a category), watches it download
// from a swarm on localhost, finish and seed, and reads content_path, which is where gonzbd published
// the output. Deleting it with files removes that output.
// Fails if the API is not mounted, does not reach intake as a torrent, or reports a state or a path that
// Sonarr cannot import from.
func TestServeQbitTorrent(t *testing.T) {
	movie := randBytes(11, 120_000)
	sw := torrenttest.New(t, "Show.S01E01.720p-GRP", map[string][]byte{"Show.S01E01.720p-GRP.mkv": movie}, 16<<10)
	r := startServe(t, "GONZBD_API_KEY="+testMainKey, "GONZBD_NZB_KEY="+testNZBKey, "GONZBD_URL_FETCH_ALLOW_PRIVATE=true")
	waitFor(t, "ready", 10*time.Second, func() bool { return probe(r.addr, "ready") == http.StatusOK })
	base := "http://" + r.addr
	jar, _ := cookiejar.New(nil)
	hc := &http.Client{Jar: jar, Timeout: 20 * time.Second}

	if code, _ := qbitCall(t, hc, base, http.MethodGet, "/api/v2/app/webapiVersion", nil); code != http.StatusForbidden {
		t.Fatalf("webapiVersion without a login: HTTP %d, want 403", code)
	}
	if code, body := qbitCall(t, hc, base, http.MethodPost, "/api/v2/auth/login", url.Values{"username": {"sonarr"}, "password": {testMainKey}}); code != 200 || body != "Ok." {
		t.Fatalf("login: %d %q", code, body)
	}
	if code, body := qbitCall(t, hc, base, http.MethodPost, "/api/v2/torrents/createCategory", url.Values{"category": {"tv-sonarr"}}); code != 200 {
		t.Fatalf("createCategory: %d %q", code, body)
	}

	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	fw, _ := w.CreateFormFile("torrents", "Show.S01E01.720p-GRP.torrent")
	_, _ = fw.Write(sw.Torrent)
	_ = w.WriteField("category", "tv-sonarr")
	_ = w.Close()
	req, _ := http.NewRequest(http.MethodPost, base+"/api/v2/torrents/add", &mp) //nolint:noctx // test
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 || string(b) != "Ok." {
		t.Fatalf("add: %d %q\n%s", resp.StatusCode, b, r.logs)
	}

	type torrent struct {
		Hash, Name, State, Category string
		ContentPath                 string  `json:"content_path"`
		SavePath                    string  `json:"save_path"`
		Progress                    float64 `json:"progress"`
		RatioLimit                  float64 `json:"ratio_limit"`
	}
	list := func() []torrent {
		code, body := qbitCall(t, hc, base, http.MethodGet, "/api/v2/torrents/info", url.Values{"category": {"tv-sonarr"}})
		var out []torrent
		if code != 200 || json.Unmarshal([]byte(body), &out) != nil {
			t.Fatalf("torrents/info: %d %q", code, body)
		}
		return out
	}
	var got torrent
	waitFor(t, "the torrent to finish and seed", 60*time.Second, func() bool {
		l := list()
		if len(l) != 1 {
			return false
		}
		got = l[0]
		return got.State == "uploading" || got.State == "stalledUP"
	})
	if got.Hash != sw.InfoHash || got.Category != "tv-sonarr" || got.Progress != 1 {
		t.Errorf("the torrent: %+v, want hash %s", got, sw.InfoHash)
	}
	if got.ContentPath == got.SavePath || filepath.Dir(got.ContentPath) != got.SavePath || filepath.Base(got.SavePath) != "tv-sonarr" {
		t.Errorf("content_path %q and save_path %q: Sonarr imports from the first and needs it below the second", got.ContentPath, got.SavePath)
	}
	if b, err := os.ReadFile(filepath.Join(got.ContentPath, "Show.S01E01.720p-GRP.mkv")); err != nil || !bytes.Equal(b, movie) {
		t.Errorf("the published file: %v", err)
	}
	if code, body := qbitCall(t, hc, base, http.MethodGet, "/api/v2/torrents/files", url.Values{"hash": {strings.ToUpper(sw.InfoHash)}}); code != 200 || !strings.Contains(body, "Show.S01E01.720p-GRP/Show.S01E01.720p-GRP.mkv") {
		t.Errorf("torrents/files: %d %s", code, body)
	}
	// The same torrent again is the one that is there.
	if code, body := qbitCall(t, hc, base, http.MethodPost, "/api/v2/torrents/add", url.Values{"urls": {sw.Magnet}, "category": {"tv-sonarr"}}); code != 200 || body != "Ok." {
		t.Errorf("adding it again: %d %q", code, body)
	}
	if l := list(); len(l) != 1 {
		t.Errorf("%d torrents after adding the same one twice", len(l))
	}

	if code, _ := qbitCall(t, hc, base, http.MethodPost, "/api/v2/torrents/delete", url.Values{"hashes": {sw.InfoHash}, "deleteFiles": {"true"}}); code != 200 {
		t.Fatalf("delete: %d", code)
	}
	waitFor(t, "the output to be removed", 10*time.Second, func() bool {
		_, err := os.Stat(got.ContentPath)
		return os.IsNotExist(err) && len(list()) == 0
	})
}
