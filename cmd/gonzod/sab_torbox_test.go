package main

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/debrid/debridtest"
	"github.com/piwi3910/gonzo/internal/nntptest"
)

// TestSabapiTorboxFallbackJob (GONZBD-296): a job whose own server lacks articles falls back to TorBox
// Usenet, and the SABnzbd API that Sonarr and Radarr poll shows one job throughout: it is in the queue
// until it completes, it is never listed as failed, and the history holds one completed entry with the
// published files. The whole app runs against a fake TorBox.
// Fails if: the job is reported as failed between the attempts, it shows twice (a second job for the
// second attempt), or the output is not published.
func TestSabapiTorboxFallbackJob(t *testing.T) {
	rel := nntptest.GenerateRelease(96, nntptest.ReleaseSpec{
		Name: "Sab.Torbox", Files: []nntptest.FileSpec{{Name: "a.bin", Size: 400_000}, {Name: "b.bin", Size: 250_000}}, ArticleSize: 100_000,
	})
	first := rel.IDs["a.bin"][0]
	fake := debridtest.New(t, debrid.TorBox)
	for _, f := range rel.Files {
		fake.Files[f.Name] = f.Data
	}
	fake.QueuedPolls, fake.DownloadingPolls = 0, 0
	debridOptionsHook = func(o *debrid.Options) { o.BaseURL = func(debrid.Service) string { return fake.BaseURL() } }
	t.Cleanup(func() { debridOptionsHook = nil })

	r, c, _ := serveWith(t, rel, map[string]bool{first: true},
		"GONZO_API_KEY="+testMainKey, "GONZO_URL_FETCH_ALLOW_PRIVATE=true")

	var acct struct {
		ID string `json:"id"`
	}
	if code := c.json("POST", "/api/v1/settings/debrid-accounts", map[string]any{"name": "tb", "service": "torbox", "token": debridtest.Token}, &acct); code >= 300 {
		t.Fatalf("create account = %d", code)
	}
	if code := c.json("PUT", "/api/v1/categories/*", map[string]any{"dir": "", "torbox_usenet": "fallback", "torbox_account": acct.ID}, nil); code != 200 {
		t.Fatalf("set the category route = %d", code)
	}

	added := sabAddFile(t, r.addr, testMainKey, "Sab.Torbox", rel.NZB)
	ids, _ := added["nzo_ids"].([]any)
	if added["status"] != true || len(ids) != 1 {
		t.Fatalf("addfile: %v", added)
	}
	id := ids[0].(string)

	// Watch the API the way an arr does, until the job is in the history.
	var mu sync.Mutex
	seenQueue, seenFailed, doubled := false, false, false
	done := false
	stop := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for {
			select {
			case <-stop:
				return
			default:
			}
			// History first, then the queue. They are two requests, so a job that completes between
			// them moves from the queue to the history. Read in this order a move is seen as "in
			// neither" at worst, never as "in both"; the other order would count the moved job twice.
			// Within one response a job must appear once: each response is one snapshot.
			h := sabGet(t, r.addr, url.Values{"mode": {"history"}, "output": {"json"}, "apikey": {testMainKey}})
			q := sabGet(t, r.addr, url.Values{"mode": {"queue"}, "output": {"json"}, "apikey": {testMainKey}})
			inQueue, inHistory := 0, 0
			qs, _ := q["queue"].(map[string]any)
			slots, _ := qs["slots"].([]any)
			for _, s := range slots {
				if m, _ := s.(map[string]any); m["nzo_id"] == id {
					inQueue++
				}
			}
			hs, _ := h["history"].(map[string]any)
			hslots, _ := hs["slots"].([]any)
			completed := false
			for _, s := range hslots {
				m, _ := s.(map[string]any)
				if m["nzo_id"] != id {
					continue
				}
				inHistory++
				switch m["status"] {
				case "Failed":
					mu.Lock()
					seenFailed = true
					mu.Unlock()
				case "Completed":
					completed = true
				}
			}
			mu.Lock()
			seenQueue = seenQueue || inQueue > 0
			// Listed twice in one view, or in the history and then still in the queue (a job only
			// moves from the queue to the history).
			doubled = doubled || inQueue > 1 || inHistory > 1 || (inQueue > 0 && inHistory > 0)
			done = completed
			mu.Unlock()
			if completed {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
	waitFor(t, "SAB history shows the job completed", 60*time.Second, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return done
	})
	close(stop)
	<-finished

	mu.Lock()
	defer mu.Unlock()
	if seenFailed {
		t.Error("the SABnzbd history listed the job as failed between the attempts")
	}
	if doubled {
		t.Error("the job showed twice in the queue and history")
	}
	if !seenQueue {
		t.Error("the job was never seen in the queue")
	}
	if n := len(fake.UsenetAdded()); n != 1 {
		t.Fatalf("TorBox received %d NZBs, want 1", n)
	}
	out := outputDir(t, r)
	for _, f := range rel.Files {
		got, err := os.ReadFile(filepath.Join(out, f.Name)) //nolint:gosec // test path
		if err != nil || string(got) != string(f.Data) {
			t.Errorf("%s: %v, equal %v", f.Name, err, string(got) == string(f.Data))
		}
	}
	// The native API shows both attempts on the one job.
	var d struct {
		Detail struct {
			Torbox struct {
				Route      string `json:"route"`
				OwnFailure string `json:"own_failure"`
				Account    string `json:"account"`
			} `json:"torbox"`
		} `json:"detail"`
	}
	if code := c.json("GET", "/api/v1/jobs/"+strings.TrimPrefix(id, "SABnzbd_"), nil, &d); code != 200 || d.Detail.Torbox.Route != "fallback" || d.Detail.Torbox.OwnFailure == "" || d.Detail.Torbox.Account != "tb" {
		t.Errorf("job detail = %d %+v", code, d.Detail.Torbox)
	}
}
