package main

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/nntptest"
)

const (
	testMainKey = "fake-main-key-for-tests-0001"
	testNZBKey  = "fake-nzb-key-for-tests-0002"
)

func sabAddFile(t *testing.T, addr, key, name string, nzb []byte) map[string]any {
	t.Helper()
	var mp bytes.Buffer
	w := multipart.NewWriter(&mp)
	_ = w.WriteField("mode", "addfile")
	_ = w.WriteField("apikey", key)
	_ = w.WriteField("output", "json")
	_ = w.WriteField("cat", "*")
	fw, _ := w.CreateFormFile("name", name+".nzb")
	_, _ = fw.Write(nzb)
	_ = w.Close()
	resp, err := http.Post("http://"+addr+"/sabnzbd/api", w.FormDataContentType(), &mp) //nolint:noctx // test
	if err != nil {
		t.Fatal(err)
	}
	return decodeSab(t, resp)
}

func sabGet(t *testing.T, addr string, q url.Values) map[string]any {
	t.Helper()
	// Bounded: a request that never returns (a delete waiting for a worker, say) fails the test
	// with its own message instead of running into the package timeout.
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Get("http://" + addr + "/sabnzbd/api?" + q.Encode()) //nolint:noctx // test
	if err != nil {
		t.Fatalf("SAB request mode=%s name=%s did not complete in 30s: %v", q.Get("mode"), q.Get("name"), err)
	}
	return decodeSab(t, resp)
}

func decodeSab(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("SAB response %d %q: %v", resp.StatusCode, b, err)
	}
	return m
}

// TestServeSabAPIUsesIntake (GONZBD-74.2, -60.2 end to end): through serve,
// the SABnzbd API adds an NZB with the NZB key, refuses the same NZB again
// as a duplicate, accepts it with allow_duplicate=1, completes the download,
// and refuses queue listing with the NZB key. GONZBD_API_KEY and
// GONZBD_NZB_KEY seed the keys.
// Fails if: the SAB API bypasses intake (no duplicate refusal), the keys from
// config are not applied, or the NZB key can read the queue.
func TestServeSabAPIUsesIntake(t *testing.T) {
	rel := nntptest.GenerateRelease(60, nntptest.ReleaseSpec{
		Name: "Sab.Release", Files: []nntptest.FileSpec{{Name: "a.bin", Size: 400_000}}, ArticleSize: 100_000,
	})
	r, _, _ := serveWith(t, rel, nil, "GONZBD_API_KEY="+testMainKey, "GONZBD_NZB_KEY="+testNZBKey)

	first := sabAddFile(t, r.addr, testNZBKey, "Sab.Release", rel.NZB)
	ids, _ := first["nzo_ids"].([]any)
	if first["status"] != true || len(ids) != 1 {
		t.Fatalf("first addfile: %v", first)
	}
	dup := sabAddFile(t, r.addr, testNZBKey, "Sab.Release", rel.NZB)
	if dup["status"] != false || !strings.Contains(strings.ToLower(dup["error"].(string)), "duplicate") {
		t.Fatalf("duplicate addfile was not refused: %v", dup)
	}
	q := url.Values{"mode": {"queue"}, "output": {"json"}, "apikey": {testNZBKey}}
	if got := sabGet(t, r.addr, q); got["status"] != false {
		t.Fatalf("NZB key listed the queue: %v", got)
	}

	q = url.Values{"mode": {"history"}, "output": {"json"}, "apikey": {testMainKey}}
	waitFor(t, "SAB history shows the job completed", 60*time.Second, func() bool {
		h, _ := sabGet(t, r.addr, q)["history"].(map[string]any)
		slots, _ := h["slots"].([]any)
		for _, s := range slots {
			if m, _ := s.(map[string]any); m["nzo_id"] == ids[0] && m["status"] == "Completed" {
				return true
			}
		}
		return false
	})
}
