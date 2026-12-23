package qbitapi

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/sabapi"
	"github.com/piwi3910/gonzbd/internal/seeding"
	"github.com/piwi3910/gonzbd/internal/settings"
)

var updateGoldens = flag.Bool("update", false, "rewrite the golden files of testdata")

// golden compares body, normalised, with testdata/<name>.golden.json. The goldens are written by hand
// from the field shapes of the qBittorrent classes in Sonarr, Radarr and Prowlarr (see
// docs/compatibility.md): -update rewrites them from the answer, to be reviewed against those classes.
func (h *harness) golden(name, body string) {
	h.t.Helper()
	var v any
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		h.t.Fatalf("%s: not JSON: %v\n%s", name, err, body)
	}
	h.normalise(v)
	got, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		h.t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("testdata", name+".golden.json")
	if *updateGoldens {
		if err := os.WriteFile(path, got, 0o644); err != nil { //nolint:gosec // a test fixture
			h.t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path) //nolint:gosec // a test fixture
	if err != nil {
		h.t.Fatalf("%s: %v (run with -update to write it)", name, err)
	}
	if !bytes.Equal(got, want) {
		h.t.Errorf("%s differs from %s\n--- got\n%s\n--- want\n%s", name, path, got, want)
	}
}

// normalise replaces what differs from run to run: the temporary folders and the times a job was
// created or last changed. The meaning of the other times (the seeding time, completion_on's -1) stays.
func (h *harness) normalise(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			switch s := e.(type) {
			case string:
				x[k] = strings.ReplaceAll(strings.ReplaceAll(s, h.complete, "/downloads/complete"), h.incompl, "/downloads/incomplete")
			case float64:
				if (k == "added_on" || k == "last_activity") || (k == "completion_on" && s > 0) {
					x[k] = 1
				}
			default:
				h.normalise(e)
			}
		}
	case []any:
		for _, e := range x {
			h.normalise(e)
		}
	}
}

const (
	hQueued = "1111111111111111111111111111111111111111"
	hDown   = "2222222222222222222222222222222222222222"
	hMeta   = "3333333333333333333333333333333333333333"
	hPaused = "4444444444444444444444444444444444444444"
	hSeed   = "5555555555555555555555555555555555555555"
	hRatio  = "6666666666666666666666666666666666666666"
	hNone   = "7777777777777777777777777777777777777777"
	hUser   = "8888888888888888888888888888888888888888"
	hFail   = "9999999999999999999999999999999999999999"
	hTime   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
)

// scenario records the torrents a Sonarr or Radarr meets: one in every state a client maps.
func (h *harness) scenario() map[string]job.Job {
	h.t.Helper()
	js := map[string]job.Job{}
	js["queued"] = h.torrent("Show.S01E01.720p-GRP", hQueued, "tv", 1000, job.Queued)
	js["down"] = h.torrent("Show.S01E02.720p-GRP", hDown, "tv", 1000, job.Downloading)
	h.prog.set(js["down"].ID, sabapi.ProgressInfo{BytesDone: 250, BytesTotal: 1000, Speed: 100, ETA: 8 * time.Second})
	// A magnet link whose metadata has not arrived: no size, no files.
	js["meta"] = h.torrent("Show.S01E03.720p-GRP", hMeta, "tv", 0, job.Downloading)
	js["paused"] = h.torrent("Show.S01E04.720p-GRP", hPaused, "tv", 1000, job.Paused)

	start := h.clk.now().Add(-2 * time.Hour)
	// Seeding, upload at half the global ratio of 1: not over.
	seed := h.torrent("Show.S01E05.720p-GRP", hSeed, "tv", 1000, job.Completed)
	h.published(seed, "tv")
	h.seeding(seed, 1000, 500, "", start)
	h.seed.mu.Lock()
	h.seed.live[seed.ID] = seeding.Live{Uploaded: 600, Size: 1000, Peers: 3}
	h.seed.mu.Unlock()
	js["seed"] = seed
	// Over by the ratio, a movie: its category's ratio 2.5 and no time limit.
	ratio := h.torrent("Movie.2008.1080p-GRP", hRatio, "movies", 4000, job.Completed)
	h.published(ratio, "movies")
	h.seeding(ratio, 4000, 10000, job.SeedReasonRatio, start)
	js["ratio"] = ratio
	// Seeding is off for this one: it was published and stopped.
	none := h.torrent("Show.S01E06.720p-GRP", hNone, "tv", 1000, job.Completed)
	h.published(none, "tv")
	js["none"] = none
	// Stopped by the user before its limit.
	user := h.torrent("Show.S01E07.720p-GRP", hUser, "tv", 1000, job.Completed)
	h.published(user, "tv")
	h.seeding(user, 1000, 100, job.SeedReasonUser, start)
	js["user"] = user
	js["fail"] = h.torrent("Show.S01E08.720p-GRP", hFail, "tv", 1000, job.Failed)
	return js
}

// TestQbitAPI answers the endpoints Sonarr v4, Radarr v5 and Prowlarr use from a qBittorrent client
// (docs/compatibility.md lists them with their sources): their JSON against goldens built from the
// fields those applications read, the state of every kind of torrent as Sonarr's own mapping reads it,
// and the calls that change something: add, categories, tags, pause and resume, delete with files.
func TestQbitAPI(t *testing.T) {
	t.Run("app", func(t *testing.T) {
		h := newHarness(t)
		c := h.client()
		c.login()
		if r := c.get("/api/v2/app/version"); r.Body != AppVersion || r.Status != 200 {
			t.Errorf("app/version: %d %q", r.Status, r.Body)
		}
		if r := c.get("/api/v2/app/webapiVersion"); r.Body != WebAPIVersion {
			t.Errorf("app/webapiVersion: %q", r.Body)
		}
		h.golden("preferences", c.get("/api/v2/app/preferences").Body)
		// With seeding off and then with a time limit as well.
		h.global = settings.SeedingDefaults{Enabled: false}
		h.golden("preferences_seeding_off", c.get("/api/v2/app/preferences").Body)
		h.global = settings.SeedingDefaults{Enabled: true, Ratio: 2, Minutes: 120}
		h.golden("preferences_limits", c.get("/api/v2/app/preferences").Body)
	})

	t.Run("info", func(t *testing.T) {
		h := newHarness(t)
		h.scenario()
		c := h.client()
		c.login()
		r := c.get("/api/v2/torrents/info")
		if r.Status != 200 {
			t.Fatalf("torrents/info: %d %s", r.Status, r.Body)
		}
		h.golden("info_all", sortedByHash(t, r.Body))
		tv := jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info", "category", "tv"))
		if len(tv) != 8 {
			t.Errorf("category=tv lists %d torrents, want 8", len(tv))
		}
		movies := jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info", "category", "movies"))
		if len(movies) != 1 || movies[0]["hash"] != hRatio {
			t.Errorf("category=movies: %v", movies)
		}
		some := jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info", "hashes", hSeed+"|"+hRatio+"|"+strings.Repeat("f", 40)))
		if len(some) != 2 {
			t.Errorf("hashes lists %d torrents, want 2", len(some))
		}
		// POST works as GET, as qBittorrent accepts both.
		if got := jsonOf[[]map[string]any](t, c.post("/api/v2/torrents/info", "category", "movies")); len(got) != 1 {
			t.Errorf("POST torrents/info: %d torrents", len(got))
		}
	})

	t.Run("properties and files", func(t *testing.T) {
		h := newHarness(t)
		js := h.scenario()
		c := h.client()
		c.login()
		h.golden("properties_seeding", c.get("/api/v2/torrents/properties", "hash", hSeed).Body)
		h.golden("properties_done", c.get("/api/v2/torrents/properties", "hash", hRatio).Body)
		h.golden("files_done", c.get("/api/v2/torrents/files", "hash", hRatio).Body)
		if r := c.get("/api/v2/torrents/properties", "hash", strings.Repeat("e", 40)); r.Status != http.StatusNotFound {
			t.Errorf("an unknown hash: HTTP %d, want 404 (Sonarr's IsTorrentLoaded reads that as not loaded yet)", r.Status)
		}
		// The hash is case-insensitive, as Sonarr upper-cases the id it stores.
		if r := c.get("/api/v2/torrents/properties", "hash", strings.ToUpper(hSeed)); r.Status != 200 {
			t.Errorf("an upper-case hash: HTTP %d", r.Status)
		}
		_ = js
	})

	t.Run("categories", func(t *testing.T) {
		h := newHarness(t)
		c := h.client()
		c.login()
		h.golden("categories", c.get("/api/v2/torrents/categories").Body)
		if r := c.post("/api/v2/torrents/createCategory", "category", "tv-sonarr", "savePath", ""); r.Status != 200 {
			t.Fatalf("createCategory: %d %s", r.Status, r.Body)
		}
		if r := c.post("/api/v2/torrents/createCategory", "category", "tv-sonarr"); r.Status != http.StatusConflict {
			t.Errorf("creating a category twice: HTTP %d, want 409", r.Status)
		}
		for _, bad := range []string{"", "a/b", " x", "*"} {
			if r := c.post("/api/v2/torrents/createCategory", "category", bad); r.Status != http.StatusBadRequest {
				t.Errorf("category %q: HTTP %d, want 400", bad, r.Status)
			}
		}
		got := jsonOf[map[string]categoryInfo](t, c.get("/api/v2/torrents/categories"))
		if got["tv-sonarr"].SavePath != filepath.Join(h.complete, "tv-sonarr") {
			t.Errorf("the new category's save path is %q", got["tv-sonarr"].SavePath)
		}
		cat, err := h.cats.Get(context.Background(), "tv-sonarr")
		if err != nil || cat.Dir != "tv-sonarr" || cat.PostProcess != 3 {
			t.Errorf("the created category: %+v, %v", cat, err)
		}
	})

	t.Run("sonarr's reading of the states", func(t *testing.T) {
		h := newHarness(t)
		h.scenario()
		c := h.client()
		c.login()
		prefs := jsonOf[arrPreferences](t, c.get("/api/v2/app/preferences"))
		got := map[string]arrItem{}
		for _, tr := range jsonOf[[]arrTorrent](t, c.get("/api/v2/torrents/info", "category", "tv")) {
			got[tr.Hash] = arrRead(tr, prefs, h.clk.now())
		}
		for _, tr := range jsonOf[[]arrTorrent](t, c.get("/api/v2/torrents/info", "category", "movies")) {
			got[tr.Hash] = arrRead(tr, prefs, h.clk.now())
		}
		want := map[string]arrItem{
			hQueued: {status: "Queued", remaining: 1000},
			hDown:   {status: "Downloading", remaining: 750, eta: 8},
			hMeta:   {status: "Queued"},
			hPaused: {status: "Paused", remaining: 1000},
			hSeed:   {status: "Completed", output: true},
			hRatio:  {status: "Completed", output: true, removable: true},
			hNone:   {status: "Completed", output: true, removable: true},
			hUser:   {status: "Completed", output: true},
			hFail:   {status: "Warning", remaining: 1000},
		}
		for hash, w := range want {
			g := got[hash]
			if g.status != w.status || g.output != w.output || g.removable != w.removable || g.remaining != w.remaining || g.eta != w.eta {
				t.Errorf("%s: Sonarr reads %+v, want %+v", hash[:1], g, w)
			}
		}
	})

	t.Run("path mappings", func(t *testing.T) {
		// The mappings of Settings (Integrations) turn gonzbd's folders into the application's, as for the
		// SABnzbd API's storage path: what Sonarr imports from is the mapped content_path.
		var h *harness
		h = newHarness(t, func(o *Options) {
			o.Mappings = func(context.Context) []settings.PathMapping {
				return []settings.PathMapping{{From: h.complete, To: "/data/complete"}}
			}
		})
		h.scenario()
		c := h.client()
		c.login()
		got := jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info", "hashes", hSeed))
		if got[0]["content_path"] != "/data/complete/tv/Show.S01E05.720p-GRP" || got[0]["save_path"] != "/data/complete/tv" {
			t.Errorf("mapped paths: %v %v", got[0]["content_path"], got[0]["save_path"])
		}
		if p := jsonOf[map[string]any](t, c.get("/api/v2/torrents/properties", "hash", hSeed)); p["save_path"] != "/data/complete/tv" {
			t.Errorf("mapped properties: %v", p)
		}
		if p := jsonOf[map[string]any](t, c.get("/api/v2/app/preferences")); p["save_path"] != "/data/complete/" {
			t.Errorf("mapped preferences: %v", p["save_path"])
		}
		if cs := jsonOf[map[string]categoryInfo](t, c.get("/api/v2/torrents/categories")); cs["tv"].SavePath != "/data/complete/tv" {
			t.Errorf("mapped categories: %v", cs)
		}
		// What is deleted is the real path, not the mapped one.
		out := h.jobOutput(js(t, h, hSeed))
		if c.post("/api/v2/torrents/delete", "hashes", hSeed, "deleteFiles", "true"); fileExists(out) {
			t.Errorf("%s was not removed", out)
		}
	})

	t.Run("add", func(t *testing.T) {
		h := newHarness(t)
		c := h.client()
		c.login()
		r := c.do(http.MethodPost, "/api/v2/torrents/add", vals(
			"urls", "magnet:?xt=urn:btih:"+strings.Repeat("c", 40)+"&dn=x\nhttps://tracker.example/t.torrent",
			"category", "tv", "stopped", "true", "sequentialDownload", "true", "firstLastPiecePrio", "true",
			"ratioLimit", "-2", "seedingTimeLimit", "-2", "savepath", "/elsewhere", "contentLayout", "Original"),
			map[string]string{"User-Agent": "Radarr/5.28.0.10274 (alpine 3.20)"})
		if r.Status != 200 || r.Body != "Ok." {
			t.Fatalf("add urls: %d %q", r.Status, r.Body)
		}
		subs := h.sub.submissions()
		if len(subs) != 2 || subs[0].URL == "" || !subs[0].Paused || !subs[0].Sequential || subs[0].Category != "tv" || subs[0].Client != "Radarr" {
			t.Fatalf("submissions: %+v", subs)
		}
		if r := c.upload([]byte("d4:infod4:name1:xee"), "category", "tv", "paused", "true"); r.Body != "Ok." {
			t.Fatalf("add file: %d %q", r.Status, r.Body)
		}
		if subs = h.sub.submissions(); len(subs) != 3 || !bytes.Equal(subs[2].Torrent, []byte("d4:infod4:name1:xee")) || !subs[2].Paused || subs[2].Client != "Sonarr" {
			t.Errorf("the upload: %+v", subs[len(subs)-1])
		}
		h.sub.fail(&RejectedError{Msg: "refused"})
		if r := c.post("/api/v2/torrents/add", "urls", "magnet:?xt=urn:btih:"+strings.Repeat("d", 40)); r.Body != "Fails." || r.Status != 200 {
			t.Errorf("a refused torrent: %d %q, want 200 Fails. (Sonarr reads that as a failure)", r.Status, r.Body)
		}
		h.sub.fail(&RejectedError{Msg: "duplicate", Duplicate: true})
		if r := c.post("/api/v2/torrents/add", "urls", "magnet:?xt=urn:btih:"+strings.Repeat("d", 40)); r.Body != "Ok." {
			t.Errorf("a torrent that is there already: %q, want Ok.", r.Body)
		}
		if r := c.post("/api/v2/torrents/add", "category", "tv"); r.Status != http.StatusBadRequest {
			t.Errorf("add without torrent: HTTP %d, want 400", r.Status)
		}
		// The jobs that were added are listed, with the hash as their id.
		got := jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info"))
		if len(got) != 3 || got[0]["state"] != stateStoppedDL || got[2]["state"] != stateStoppedDL {
			t.Errorf("the added torrents: %v", got)
		}
	})

	t.Run("set category", func(t *testing.T) {
		h := newHarness(t)
		js := h.scenario()
		c := h.client()
		c.login()
		if r := c.post("/api/v2/torrents/setCategory", "hashes", hRatio, "category", "nope"); r.Status != http.StatusConflict {
			t.Errorf("an unknown category: HTTP %d, want 409", r.Status)
		}
		if r := c.post("/api/v2/torrents/setCategory", "hashes", hSeed, "category", "movies"); r.Status != 200 {
			t.Fatalf("setCategory: %d %s", r.Status, r.Body)
		}
		got, err := h.jobs.Get(context.Background(), js["seed"].ID)
		if err != nil || got.Category != "movies" {
			t.Errorf("the job's category: %q, %v", got.Category, err)
		}
		// Sonarr's post-import category and "no category".
		if r := c.post("/api/v2/torrents/setCategory", "hashes", hSeed, "category", ""); r.Status != 200 {
			t.Fatalf("setCategory to none: %d", r.Status)
		}
		if got, _ = h.jobs.Get(context.Background(), js["seed"].ID); got.Category != "" {
			t.Errorf("the default category is stored as %q", got.Category)
		}
	})

	t.Run("tags", func(t *testing.T) {
		h := newHarness(t)
		h.scenario()
		c := h.client()
		c.login()
		if r := c.post("/api/v2/torrents/addTags", "hashes", hSeed+"|"+hRatio, "tags", "keep, arr,keep"); r.Status != 200 {
			t.Fatalf("addTags: %d", r.Status)
		}
		if got := jsonOf[[]string](t, c.get("/api/v2/torrents/tags")); !slices.Equal(got, []string{"arr", "keep"}) {
			t.Errorf("tags: %v", got)
		}
		info := jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info", "hashes", hSeed))
		if info[0]["tags"] != "arr, keep" {
			t.Errorf("the tags of a torrent: %v, want the comma separated string qBittorrent sends", info[0]["tags"])
		}
		c.post("/api/v2/torrents/removeTags", "hashes", hSeed, "tags", "keep")
		info = jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info", "hashes", hSeed))
		if info[0]["tags"] != "arr" {
			t.Errorf("after removing one tag: %v", info[0]["tags"])
		}
	})

	t.Run("pause and resume", func(t *testing.T) {
		h := newHarness(t)
		js := h.scenario()
		c := h.client()
		c.login()
		ctx := context.Background()
		state := func(id string) job.State {
			j, err := h.jobs.Get(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			return j.State
		}
		c.post("/api/v2/torrents/pause", "hashes", hQueued+"|"+hDown)
		if state(js["queued"].ID) != job.Paused || state(js["down"].ID) != job.Paused {
			t.Errorf("pause: states %s and %s", state(js["queued"].ID), state(js["down"].ID))
		}
		c.post("/api/v2/torrents/stop", "hashes", hSeed)
		if got := h.seed.stops(); len(got) != 1 || got[0] != (stopCall{js["seed"].ID, false}) {
			t.Errorf("stopping a seeding torrent: %+v (its seeding copy must stay)", got)
		}
		c.post("/api/v2/torrents/resume", "hashes", "all")
		if state(js["queued"].ID) != job.Queued || state(js["paused"].ID) != job.Queued {
			t.Errorf("resume: states %s and %s", state(js["queued"].ID), state(js["paused"].ID))
		}
		c.post("/api/v2/torrents/start", "hashes", hDown)
		// topPrio and setForceStart are accepted.
		for _, p := range []string{"topPrio", "setForceStart", "setShareLimits"} {
			if r := c.post("/api/v2/torrents/"+p, "hashes", hQueued, "value", "true", "ratioLimit", "1", "seedingTimeLimit", "60"); r.Status != 200 {
				t.Errorf("%s: HTTP %d", p, r.Status)
			}
		}
	})

	t.Run("delete", func(t *testing.T) {
		h := newHarness(t)
		js := h.scenario()
		c := h.client()
		c.login()
		ctx := context.Background()
		out := h.jobOutput(js["ratio"])
		own := filepath.Join(h.incompl, js["ratio"].ID)
		if err := os.MkdirAll(own, 0o750); err != nil {
			t.Fatal(err)
		}
		// Without deleteFiles the files stay and the job leaves the list.
		if r := c.post("/api/v2/torrents/delete", "hashes", hRatio); r.Status != 200 {
			t.Fatalf("delete: %d", r.Status)
		}
		if _, err := os.Stat(out); err != nil {
			t.Errorf("delete without deleteFiles removed the output: %v", err)
		}
		if _, err := os.Stat(own); err != nil {
			t.Errorf("delete without deleteFiles removed the job's own folder: %v", err)
		}
		if got := jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info", "hashes", hRatio)); len(got) != 0 {
			t.Errorf("a deleted torrent is still listed: %v", got)
		}
		if j, err := h.jobs.Get(ctx, js["ratio"].ID); err != nil || !j.Archived {
			t.Errorf("a deleted finished torrent goes to the archive: %+v, %v", j.Archived, err)
		}
		// With deleteFiles the output and the job's own folder go; the seeding torrent stops first and its
		// copy is removed with it.
		seedOut := h.jobOutput(js["seed"])
		other := filepath.Join(h.complete, "tv", "Imported.Library.File.mkv") // what a client imported next to it is never touched
		if err := os.WriteFile(other, []byte("library"), 0o600); err != nil {
			t.Fatal(err)
		}
		if r := c.post("/api/v2/torrents/delete", "hashes", hSeed+"|"+hQueued, "deleteFiles", "true"); r.Status != 200 {
			t.Fatalf("delete with files: %d", r.Status)
		}
		if _, err := os.Stat(seedOut); !os.IsNotExist(err) {
			t.Errorf("deleteFiles left the output: %v", err)
		}
		if _, err := os.Stat(other); err != nil {
			t.Errorf("deleteFiles removed a file that is not the job's: %v", err)
		}
		if got := h.seed.stops(); len(got) != 1 || got[0] != (stopCall{js["seed"].ID, true}) {
			t.Errorf("seeding stops: %+v, want the seeding torrent stopped with its copy removed", got)
		}
		if got := h.ctl.calls(); len(got) != 1 || got[0] != (cancelCall{js["queued"].ID, true}) {
			t.Errorf("cancels: %+v, want the queued torrent cancelled with its files", got)
		}
		if got := jsonOf[[]map[string]any](t, c.get("/api/v2/torrents/info")); len(got) != 6 {
			t.Errorf("%d torrents are left, want 6", len(got))
		}
	})

	t.Run("a path outside the completed folders is never deleted", func(t *testing.T) {
		h := newHarness(t)
		js := h.scenario()
		c := h.client()
		c.login()
		elsewhere := t.TempDir()
		if err := os.WriteFile(filepath.Join(elsewhere, "keep.txt"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := h.st.Tx(context.Background(), func(tx *sql.Tx) error {
			_, err := tx.Exec(`UPDATE jobs SET output_path = ? WHERE id = ?`, elsewhere, js["none"].ID)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if r := c.post("/api/v2/torrents/delete", "hashes", hNone, "deleteFiles", "true"); r.Status != http.StatusConflict {
			t.Errorf("an output outside the completed folders: HTTP %d, want 409", r.Status)
		}
		if _, err := os.Stat(filepath.Join(elsewhere, "keep.txt")); err != nil {
			t.Errorf("a file outside the completed folders was removed: %v", err)
		}
	})
}

// jobOutput is the published output of the job, which the scenario made.
func (h *harness) jobOutput(j job.Job) string {
	h.t.Helper()
	var out string
	if err := h.st.Read().QueryRow(`SELECT output_path FROM jobs WHERE id = ?`, j.ID).Scan(&out); err != nil {
		h.t.Fatal(err)
	}
	return out
}

// sortedByHash orders a torrents/info list by hash so a golden does not depend on the queue order.
func sortedByHash(t testing.TB, body string) string {
	t.Helper()
	var list []map[string]any
	if err := json.Unmarshal([]byte(body), &list); err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(list, func(a, b map[string]any) int { return strings.Compare(a["hash"].(string), b["hash"].(string)) })
	b, _ := json.Marshal(list)
	return string(b)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// js finds the job with the info hash.
func js(t *testing.T, h *harness, hash string) job.Job {
	t.Helper()
	var id string
	if err := h.st.Read().QueryRow(`SELECT job_id FROM job_torrent WHERE info_hash = ?`, hash).Scan(&id); err != nil {
		t.Fatal(err)
	}
	j, err := h.jobs.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return j
}
