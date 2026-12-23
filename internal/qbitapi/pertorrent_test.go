package qbitapi

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/job"
)

// tracked records a torrent job with two files and the trackers a private tracker gives.
func (h *harness) tracked(hash string, state job.State) job.Job {
	h.t.Helper()
	src := job.TorrentSource{
		Input: job.TorrentFile, Torrent: []byte("d4:infod4:name1:xee"), InfoHash: hash,
		Files:    []job.TorrentFileInfo{{Index: 0, Path: "a.mkv", Size: 700}, {Index: 1, Path: "b.nfo", Size: 300}},
		Trackers: [][]string{{"https://private.example/0123456789abcdef0123456789abcdef/announce", "udp://open.example:6969/announce"}, {"http://backup.example/announce"}},
	}
	js, err := h.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: "Tracked." + hash[:2], Category: "tv", Bytes: 1000, Kind: job.KindTorrent, Torrent: &src, OutputDir: "tv"}})
	if err != nil {
		h.t.Fatal(err)
	}
	if state != job.Queued {
		if err := h.jobs.Transition(context.Background(), js[0].ID, state, ""); err != nil {
			h.t.Fatal(err)
		}
	}
	return js[0]
}

// TestQbitPerTorrentCalls: the calls tools other than the arr applications make on one torrent
// (torrents/trackers, editTracker, setDownloadLimit, setUploadLimit, downloadLimit, uploadLimit and
// filePrio) answer as qBittorrent's Web API 2 documents, change what the native API shows, keep a
// tracker's passkey out of every answer, and refuse what the documentation says they refuse.
func TestQbitPerTorrentCalls(t *testing.T) {
	const pk = "0123456789abcdef0123456789abcdef"
	h := newHarness(t)
	j := h.tracked(hQueued, job.Queued)
	c := h.client()
	c.login()

	t.Run("trackers", func(t *testing.T) {
		r := c.get("/api/v2/torrents/trackers", "hash", hQueued)
		if r.Status != 200 || strings.Contains(r.Body, pk) {
			t.Fatalf("torrents/trackers: %d %s", r.Status, r.Body)
		}
		h.golden("trackers", r.Body)
		if r := c.get("/api/v2/torrents/trackers", "hash", strings.Repeat("e", 40)); r.Status != http.StatusNotFound {
			t.Errorf("an unknown hash: %d, want 404", r.Status)
		}
	})

	t.Run("editTracker", func(t *testing.T) {
		listed := jsonOf[[]trackerInfo](t, c.get("/api/v2/torrents/trackers", "hash", hQueued))
		// The address as it was listed (redacted) names the tracker.
		if r := c.post("/api/v2/torrents/editTracker", "hash", hQueued, "origUrl", listed[0].URL, "newUrl", "https://moved.example/"+pk+"/announce"); r.Status != 200 {
			t.Fatalf("editTracker: %d %s", r.Status, r.Body)
		}
		src, _ := h.jobs.TorrentSource(context.Background(), j.ID)
		if got := src.Trackers[0][0]; got != "https://moved.example/"+pk+"/announce" || len(src.Trackers[0]) != 2 || len(src.Trackers) != 2 {
			t.Fatalf("what the job keeps: %v", src.Trackers)
		}
		// The full address names it as well.
		if r := c.post("/api/v2/torrents/editTracker", "hash", hQueued, "origUrl", "http://backup.example/announce", "newUrl", "http://backup2.example/announce"); r.Status != 200 {
			t.Fatalf("editTracker by the full address: %d %s", r.Status, r.Body)
		}
		for _, bad := range []struct {
			orig, next string
			want       int
		}{
			{"http://backup2.example/announce", "ftp://x.example/a", http.StatusBadRequest},
			{"http://backup2.example/announce", "", http.StatusBadRequest},
			{"http://nobody.example/announce", "http://x.example/a", http.StatusConflict},
			{"http://backup2.example/announce", "udp://open.example:6969/announce", http.StatusConflict},
		} {
			if r := c.post("/api/v2/torrents/editTracker", "hash", hQueued, "origUrl", bad.orig, "newUrl", bad.next); r.Status != bad.want {
				t.Errorf("editTracker %q to %q: %d, want %d", bad.orig, bad.next, r.Status, bad.want)
			}
		}
		if r := c.post("/api/v2/torrents/editTracker", "hash", strings.Repeat("e", 40), "origUrl", "http://a.example/x", "newUrl", "http://b.example/x"); r.Status != http.StatusNotFound {
			t.Errorf("an unknown hash: %d, want 404", r.Status)
		}
		if r := c.get("/api/v2/torrents/trackers", "hash", hQueued); strings.Contains(r.Body, pk) {
			t.Errorf("a passkey is listed: %s", r.Body)
		}
	})

	t.Run("limits", func(t *testing.T) {
		if r := c.post("/api/v2/torrents/setDownloadLimit", "hashes", hQueued, "limit", "524288"); r.Status != 200 {
			t.Fatalf("setDownloadLimit: %d %s", r.Status, r.Body)
		}
		if r := c.post("/api/v2/torrents/setUploadLimit", "hashes", hQueued, "limit", "65536"); r.Status != 200 {
			t.Fatalf("setUploadLimit: %d %s", r.Status, r.Body)
		}
		got, _ := h.jobs.Get(context.Background(), j.ID)
		src, _ := h.jobs.TorrentSource(context.Background(), j.ID)
		if got.SpeedLimit != 524288 || src.UpLimit != 65536 {
			t.Fatalf("the job keeps a download limit of %d and an upload limit of %d", got.SpeedLimit, src.UpLimit)
		}
		if dl := jsonOf[map[string]int64](t, c.get("/api/v2/torrents/downloadLimit", "hashes", hQueued)); dl[hQueued] != 524288 {
			t.Errorf("downloadLimit: %v", dl)
		}
		if ul := jsonOf[map[string]int64](t, c.post("/api/v2/torrents/uploadLimit", "hashes", "all")); ul[hQueued] != 65536 {
			t.Errorf("uploadLimit: %v", ul)
		}
		// 0 and -1 are no limit, as in qBittorrent.
		c.post("/api/v2/torrents/setDownloadLimit", "hashes", hQueued, "limit", "-1")
		c.post("/api/v2/torrents/setUploadLimit", "hashes", hQueued, "limit", "0")
		got, _ = h.jobs.Get(context.Background(), j.ID)
		src, _ = h.jobs.TorrentSource(context.Background(), j.ID)
		if got.SpeedLimit != 0 || src.UpLimit != 0 {
			t.Fatalf("the limits were not removed: %d %d", got.SpeedLimit, src.UpLimit)
		}
		for _, bad := range []string{"fast", "", "99999999999999999"} {
			if r := c.post("/api/v2/torrents/setDownloadLimit", "hashes", hQueued, "limit", bad); r.Status != http.StatusBadRequest {
				t.Errorf("a limit of %q: %d, want 400", bad, r.Status)
			}
		}
	})

	t.Run("filePrio", func(t *testing.T) {
		if r := c.post("/api/v2/torrents/filePrio", "hash", hQueued, "id", "0", "priority", "7"); r.Status != 200 {
			t.Fatalf("filePrio: %d %s", r.Status, r.Body)
		}
		h.golden("files_priority_high", c.get("/api/v2/torrents/files", "hash", hQueued).Body)
		if r := c.post("/api/v2/torrents/filePrio", "hash", hQueued, "id", "1", "priority", "0"); r.Status != 200 {
			t.Fatalf("filePrio skip: %d %s", r.Status, r.Body)
		}
		files := jsonOf[[]torrentFile](t, c.get("/api/v2/torrents/files", "hash", hQueued))
		if files[0].Priority != 6 || files[1].Priority != 0 {
			t.Fatalf("files: %+v", files)
		}
		src, _ := h.jobs.TorrentSource(context.Background(), j.ID)
		if len(src.Selected) != 1 || src.Selected[0] != 0 || src.Priorities[0] != job.FilePrioHigh {
			t.Fatalf("what the job keeps: %v %v", src.Selected, src.Priorities)
		}
		for _, bad := range []struct {
			hash, id, prio string
			want           int
		}{
			{hQueued, "0", "2", http.StatusBadRequest},
			{hQueued, "x", "1", http.StatusBadRequest},
			{hQueued, "-1", "1", http.StatusBadRequest},
			{hQueued, "0|9", "1", http.StatusConflict},
			{hQueued, "0", "0", http.StatusConflict}, // nothing would be left to download
			{strings.Repeat("e", 40), "0", "1", http.StatusNotFound},
		} {
			if r := c.post("/api/v2/torrents/filePrio", "hash", bad.hash, "id", bad.id, "priority", bad.prio); r.Status != bad.want {
				t.Errorf("filePrio %v: %d, want %d", bad, r.Status, bad.want)
			}
		}
		// A magnet link before its metadata has no files to give a priority to.
		meta := h.torrent("Meta", hMeta, "tv", 0, job.Downloading)
		_ = meta
		if r := c.post("/api/v2/torrents/filePrio", "hash", hMeta, "id", "0", "priority", "1"); r.Status != http.StatusConflict {
			t.Errorf("before the metadata: %d, want 409", r.Status)
		}
		// A finished download's files are fixed.
		done := h.tracked(hDown, job.Downloading)
		for _, s := range []job.State{job.Finalizing, job.Completed} {
			if err := h.jobs.Transition(context.Background(), done.ID, s, ""); err != nil {
				t.Fatal(err)
			}
		}
		if r := c.post("/api/v2/torrents/filePrio", "hash", hDown, "id", "0", "priority", "6"); r.Status != http.StatusConflict {
			t.Errorf("a finished torrent: %d, want 409", r.Status)
		}
	})

	t.Run("scopes", func(t *testing.T) {
		// A key that only reads may list the trackers and the limits, and change nothing.
		_, roKey, err := h.keys.CreateClient(context.Background(), "reader", apikeys.ScopeReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		rc := h.client()
		if r := rc.post("/api/v2/auth/login", "username", "x", "password", roKey); r.Body != "Ok." {
			t.Fatalf("login: %q", r.Body)
		}
		if r := rc.get("/api/v2/torrents/trackers", "hash", hQueued); r.Status != 200 {
			t.Errorf("a read-only key lists trackers: %d", r.Status)
		}
		for _, p := range []string{"editTracker", "setDownloadLimit", "setUploadLimit", "filePrio"} {
			if r := rc.do(http.MethodPost, "/api/v2/torrents/"+p, url.Values{"hash": {hQueued}, "hashes": {hQueued}, "limit": {"1"}, "id": {"0"}, "priority": {"1"}, "origUrl": {"a"}, "newUrl": {"http://x.example/a"}}, nil); r.Status != http.StatusForbidden {
				t.Errorf("%s with a read-only key: %d, want 403", p, r.Status)
			}
		}
		for _, p := range []string{"trackers", "downloadLimit", "uploadLimit"} {
			if r := rc.do(http.MethodPost, "/api/v2/torrents/"+p, url.Values{"hash": {hQueued}, "hashes": {hQueued}}, nil); r.Status != 200 {
				t.Errorf("%s with a read-only key: %d", p, r.Status)
			}
		}
	})
}
