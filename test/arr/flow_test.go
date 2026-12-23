package arr

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/test/arr/results"
)

// Check names. They are the rows of the scenario table in the matrix, so keep
// them identical for Sonarr and Radarr.
const (
	chkGonzbd   = "gonzbd starts and reaches the fixtures Usenet server"
	chkApp      = "application starts"
	chkClient   = "gonzbd added as SABnzbd download client and tested"
	chkHandling = "failed download handling enabled"
	chkIndexer  = "Newznab indexer added and tested"
	chkLibrary  = "series or movie added with a root folder"
	chkSearch   = "release grabbed through indexer search"
	chkProgress = "queue shows the download with progress"
	chkImported = "completed download imported"
	chkBroken   = "broken release grabbed"
	chkFailed   = "failed download detected"
	// The per-reason checks (GONZBD-206): the application marks the download
	// failed with the reason code in its message, blocklists the release and
	// searches again. The text after the code is the reason.
	chkReason  = "failed download carries the reason code "
	chkAgain   = "new search triggered after the failure of the release with reason "
	chkBlocked = "failed release blocklisted, reason "
)

type flow struct {
	t    *testing.T
	e    *env
	spec appSpec
	app  *results.App

	gonzbd    *container
	gonzbdURL string
	mainKey   string
	clientKey string // a per-app key (the qBittorrent path of Sonarr)

	arr       *container
	api       *httpJSON
	hostMedia string // host directory mounted at /media
	hostDL    string // host directory mounted at /downloads in both containers

	// libraryID is the series id (Sonarr) or the id of the good movie (Radarr).
	libraryID int
	episodeID int // Sonarr: episode S01E01
	// itemIDs maps what a failing release is for (an episode number for Sonarr,
	// a TMDB id for Radarr) to the application's id of that episode or movie.
	itemIDs map[int]int
}

func (e *env) runApp(t *testing.T, spec appSpec, app *results.App) {
	f := &flow{t: t, e: e, spec: spec, app: app}
	defer f.finish()

	f.must(chkGonzbd, f.startGonzbd())
	f.must(chkApp, f.startArr())
	f.must(chkClient, f.addDownloadClient())
	f.must(chkHandling, f.enableFailedHandling())
	f.must(chkIndexer, f.addIndexer())
	f.must(chkLibrary, f.addLibrary())

	// A good release: found by the indexer search, downloaded, imported.
	grabbed := f.check(chkSearch, f.searchAndGrab())
	if !grabbed {
		f.must(chkSearch+" (fallback: push)", f.push(spec.good))
	}
	dlID, err := f.observeQueue(spec.good)
	f.must(chkProgress, err)
	f.must(chkImported, f.waitImported(spec.good, dlID))

	// Releases that fail in different ways. The application must mark each
	// failed, show gonzbd's reason code in its message, blocklist the release
	// and search again for the same episode or movie ("redownload failed" is
	// on). The first has an article gone and no PAR2 to repair it with.
	for i, fl := range spec.failing {
		base := f.maxCommandID()
		if i == 0 {
			f.must(chkBroken, f.push(fl.title))
			f.must(chkFailed, f.waitHistory(fl.title, "", "downloadFailed"))
		} else {
			f.must("release grabbed that fails with "+fl.code, f.push(fl.title))
			f.must("failed download detected, reason "+fl.code, f.waitHistory(fl.title, "", "downloadFailed"))
		}
		f.must(chkReason+fl.code, f.checkReasonCode(fl))
		f.must(chkBlocked+fl.code, f.checkBlocklisted(fl))
		f.must(chkAgain+fl.code, f.waitSearchAgain(fl, base))
	}
}

// check records the outcome of one assertion and fails the test (but goes on)
// when it did not hold. It reports whether it held.
func (f *flow) check(name string, err error) bool {
	c := results.Check{Name: name, Pass: err == nil}
	if err != nil {
		c.Detail = err.Error()
		f.t.Errorf("%s: %v", name, err)
	}
	f.app.Checks = append(f.app.Checks, c)
	f.t.Logf("%s: %s", name, map[bool]string{true: "pass", false: "FAIL"}[err == nil])
	return err == nil
}

// must is check followed by stopping the flow on failure.
func (f *flow) must(name string, err error) {
	if !f.check(name, err) {
		f.t.FailNow()
	}
}

// finish collects what the run left behind: the SABnzbd modes in gonzbd's
// request log and the application logs.
func (f *flow) finish() {
	if f.gonzbd != nil {
		f.app.Modes = results.ParseModes(f.gonzbd.logs())
	}
	if f.arr != nil && f.t.Failed() {
		f.t.Logf("%s log tail:\n%s", f.spec.title, tail(f.arr.logs(), 4000))
	}
	if f.gonzbd != nil && f.t.Failed() {
		f.t.Logf("gonzbd log tail:\n%s", tail(f.gonzbd.logs(), 6000))
	}
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

func randomKey() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// ---- gonzbd ----

func (f *flow) startGonzbd() error {
	t := f.t
	f.hostDL = sharedDir(t, "downloads")
	cfg := sharedDir(t, "gonzbd-config")
	f.mainKey = randomKey()
	alias := "gonzbd-" + f.spec.name
	f.gonzbd = f.e.run(t, alias, alias, []string{"8080"},
		"--user", f.e.uid+":"+f.e.gid,
		"-v", cfg+":/config", "-v", f.hostDL+":/downloads",
		"-e", "GONZBD_API_KEY="+f.mainKey, "-e", "GONZBD_NZB_KEY="+randomKey(),
		// Routine polls are logged at debug; the mode counts need them.
		"-e", "GONZBD_LOG_LEVEL=debug",
		f.e.gonzbdImage)
	f.gonzbdURL = "http://" + f.gonzbd.ports["8080"]

	hc := &httpJSON{base: f.gonzbdURL}
	if err := poll(time.Minute, 500*time.Millisecond, "gonzbd readiness", func() (bool, error) {
		if !f.gonzbd.running() {
			return false, fmt.Errorf("gonzbd exited:\n%s", f.gonzbd.logs())
		}
		return hc.do("GET", "/healthz/ready", nil, nil) == nil, nil
	}); err != nil {
		return err
	}

	// The UI API needs a session and a CSRF token; setup creates both.
	jar, _ := cookiejar.New(nil)
	ui := &httpJSON{base: f.gonzbdURL, headers: map[string]string{"Origin": f.gonzbdURL},
		hc: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := ui.do("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "arr-integration-test"}, &sess); err != nil {
		return fmt.Errorf("gonzbd setup: %w", err)
	}
	ui.headers["X-CSRF-Token"] = sess.CSRFToken
	var created struct {
		ID string `json:"id"`
	}
	if err := ui.do("POST", "/api/v1/servers", map[string]any{
		"name": "fixtures", "host": "fixtures", "port": 1119, "tls": false,
		"max_conns": 2, "pipeline_depth": 1, "priority": 0, "role": "primary", "enabled": true,
	}, &created); err != nil {
		return fmt.Errorf("add Usenet server: %w", err)
	}
	if err := ui.do("POST", "/api/v1/servers/"+created.ID+"/test", nil, nil); err != nil {
		return fmt.Errorf("test Usenet server: %w", err)
	}
	// A job with an unwanted file fails on intake (reason unpack.unwanted_extension).
	var pp map[string]any
	if err := ui.do("PUT", "/api/v1/settings/postprocess", json.RawMessage(unwantedPutBody), &pp); err != nil {
		return fmt.Errorf("set the unwanted extension list: %w", err)
	}
	// The app is configured with this category; gonzbd must list it.
	if err := ui.do("PUT", "/api/v1/categories/"+f.spec.category, map[string]any{
		"dir": f.spec.category, "priority": 0, "post_process": 3,
	}, nil); err != nil {
		return fmt.Errorf("create category %s: %w", f.spec.category, err)
	}
	return nil
}

// ---- the application ----

var apiKeyRE = regexp.MustCompile(`<ApiKey>([^<]+)</ApiKey>`)

func (f *flow) startArr() error {
	t := f.t
	cfg := sharedDir(t, "arr-config")
	media := sharedDir(t, "media", filepath.Base(f.spec.media))
	f.hostMedia = filepath.Dir(media)
	f.arr = f.e.run(t, f.spec.name, f.spec.name, []string{f.spec.port},
		"-e", "PUID="+f.e.uid, "-e", "PGID="+f.e.gid, "-e", "TZ=UTC",
		"-v", cfg+":/config", "-v", f.hostMedia+":/media", "-v", f.hostDL+":/downloads",
		f.spec.image)

	var key string
	if err := poll(3*time.Minute, time.Second, f.spec.title+" config.xml", func() (bool, error) {
		b, err := os.ReadFile(filepath.Join(cfg, "config.xml")) //nolint:gosec // path built by the test
		if err != nil {
			return false, nil
		}
		m := apiKeyRE.FindSubmatch(b)
		if m == nil {
			return false, nil
		}
		key = string(m[1])
		return true, nil
	}); err != nil {
		return err
	}
	f.api = &httpJSON{base: "http://" + f.arr.ports[f.spec.port], headers: map[string]string{"X-Api-Key": key}}
	var status struct {
		Version string `json:"version"`
	}
	if err := poll(5*time.Minute, 2*time.Second, f.spec.title+" to answer", func() (bool, error) {
		if !f.arr.running() {
			return false, fmt.Errorf("%s exited", f.spec.title)
		}
		return f.api.do("GET", "/api/v3/system/status", nil, &status) == nil, nil
	}); err != nil {
		return err
	}
	f.app.Version = status.Version
	f.t.Logf("%s %s is up", f.spec.title, status.Version)
	return nil
}

// schemaItem returns the entry of an application's /schema listing for an
// implementation, with the given field values set.
func (f *flow) schemaItem(path, implementation string, values map[string]any) (map[string]any, error) {
	var schema []map[string]any
	if err := f.api.do("GET", path, nil, &schema); err != nil {
		return nil, err
	}
	for _, it := range schema {
		if it["implementation"] != implementation {
			continue
		}
		fields, _ := it["fields"].([]any)
		for _, raw := range fields {
			fld, _ := raw.(map[string]any)
			if v, ok := values[fmt.Sprint(fld["name"])]; ok {
				fld["value"] = v
			}
		}
		return it, nil
	}
	return nil, fmt.Errorf("%s has no %s implementation", path, implementation)
}

func (f *flow) addDownloadClient() error {
	it, err := f.schemaItem("/api/v3/downloadclient/schema", "Sabnzbd", map[string]any{
		"host":          "gonzbd-" + f.spec.name,
		"port":          8080,
		"useSsl":        false,
		"urlBase":       "sabnzbd",
		"apiKey":        f.mainKey,
		"tvCategory":    f.spec.category,
		"movieCategory": f.spec.category,
	})
	if err != nil {
		return err
	}
	it["name"] = "gonzbd"
	it["enable"] = true
	it["priority"] = 1
	it["removeCompletedDownloads"] = true
	it["removeFailedDownloads"] = true
	if err := f.api.do("POST", "/api/v3/downloadclient/test", it, nil); err != nil {
		return fmt.Errorf("test download client: %w", err)
	}
	return f.api.do("POST", "/api/v3/downloadclient", it, nil)
}

// enableFailedHandling turns on completed and failed download handling,
// which is what makes the application import and react to failures.
func (f *flow) enableFailedHandling() error {
	var cfg map[string]any
	if err := f.api.do("GET", "/api/v3/config/downloadclient", nil, &cfg); err != nil {
		return err
	}
	cfg["enableCompletedDownloadHandling"] = true
	cfg["autoRedownloadFailed"] = true
	return f.api.do("PUT", fmt.Sprintf("/api/v3/config/downloadclient/%v", cfg["id"]), cfg, nil)
}

func (f *flow) addIndexer() error {
	it, err := f.schemaItem("/api/v3/indexer/schema", "Newznab", map[string]any{
		"baseUrl": "http://fixtures:8081",
		"apiPath": "/api",
		"apiKey":  "fixtures",
	})
	if err != nil {
		return err
	}
	it["name"] = "fixtures"
	it["enableRss"] = true
	it["enableAutomaticSearch"] = true
	it["enableInteractiveSearch"] = true
	if err := f.api.do("POST", "/api/v3/indexer/test", it, nil); err != nil {
		return fmt.Errorf("test indexer: %w", err)
	}
	return f.api.do("POST", "/api/v3/indexer?forceSave=true", it, nil)
}

// profileID returns the id of the "Any" quality profile (or the first one).
func (f *flow) profileID() (int, error) {
	var ps []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	if err := f.api.do("GET", "/api/v3/qualityprofile", nil, &ps); err != nil {
		return 0, err
	}
	if len(ps) == 0 {
		return 0, fmt.Errorf("no quality profile")
	}
	for _, p := range ps {
		if p.Name == "Any" {
			return p.ID, nil
		}
	}
	return ps[0].ID, nil
}

func (f *flow) addLibrary() error {
	if err := f.api.do("POST", "/api/v3/rootfolder", map[string]any{"path": f.spec.media}, nil); err != nil {
		return fmt.Errorf("root folder: %w", err)
	}
	prof, err := f.profileID()
	if err != nil {
		return err
	}
	if f.spec.name == "sonarr" {
		return f.addSeries(prof)
	}
	return f.addMovies(prof)
}

// lookup retries the metadata lookup: it goes to the application's public
// metadata service.
func (f *flow) lookup(path string) (map[string]any, error) {
	var found map[string]any
	err := poll(2*time.Minute, 5*time.Second, "metadata lookup "+path, func() (bool, error) {
		var list []map[string]any
		if err := f.api.do("GET", path, nil, &list); err != nil {
			return false, err
		}
		if len(list) == 0 {
			return false, fmt.Errorf("no result")
		}
		found = list[0]
		return true, nil
	})
	return found, err
}

func (f *flow) addSeries(profile int) error {
	s, err := f.lookup("/api/v3/series/lookup?term=tvdb:81189")
	if err != nil {
		return err
	}
	s["qualityProfileId"] = profile
	s["rootFolderPath"] = f.spec.media
	s["monitored"] = true
	s["seasonFolder"] = true
	s["addOptions"] = map[string]any{"monitor": "firstSeason", "searchForMissingEpisodes": false, "searchForCutoffUnmetEpisodes": false}
	var added struct {
		ID int `json:"id"`
	}
	if err := f.api.do("POST", "/api/v3/series", s, &added); err != nil {
		return fmt.Errorf("add series: %w", err)
	}
	f.libraryID = added.ID
	// The episode list is filled by an asynchronous refresh.
	f.itemIDs = map[int]int{}
	return poll(3*time.Minute, 3*time.Second, "episodes S01E01 to S01E04 to be monitored", func() (bool, error) {
		var eps []struct {
			ID        int  `json:"id"`
			Season    int  `json:"seasonNumber"`
			Number    int  `json:"episodeNumber"`
			Monitored bool `json:"monitored"`
		}
		if err := f.api.do("GET", fmt.Sprintf("/api/v3/episode?seriesId=%d", added.ID), nil, &eps); err != nil {
			return false, err
		}
		monitored := 0
		for _, ep := range eps {
			if ep.Season == 1 && ep.Number >= 1 && ep.Number <= 4 && ep.Monitored {
				monitored++
				f.itemIDs[ep.Number] = ep.ID
				if ep.Number == 1 {
					f.episodeID = ep.ID
				}
			}
		}
		return monitored == 4, nil
	})
}

func (f *flow) addMovies(profile int) error {
	f.itemIDs = map[int]int{}
	// Big Buck Bunny (good), then the movies of the failing releases.
	for i, tmdb := range []int{10378, 45745, 603, 550} {
		m, err := f.lookup(fmt.Sprintf("/api/v3/movie/lookup?term=tmdb:%d", tmdb))
		if err != nil {
			return err
		}
		m["qualityProfileId"] = profile
		m["rootFolderPath"] = f.spec.media
		m["monitored"] = true
		m["minimumAvailability"] = "announced"
		m["addOptions"] = map[string]any{"monitor": "movieOnly", "searchForMovie": false}
		var added struct {
			ID int `json:"id"`
		}
		if err := f.api.do("POST", "/api/v3/movie", m, &added); err != nil {
			return fmt.Errorf("add movie %d: %w", tmdb, err)
		}
		if i == 0 {
			f.libraryID = added.ID
		}
		f.itemIDs[tmdb] = added.ID
	}
	return nil
}

// ---- grabbing ----

// searchAndGrab asks the application to search its indexers for the good
// release and waits for it to show up in the queue.
func (f *flow) searchAndGrab() error { return f.searchAndGrabTitle(f.spec.good) }

// searchAndGrabTitle is searchAndGrab for the release with this title.
func (f *flow) searchAndGrabTitle(title string) error {
	cmd := map[string]any{"name": "EpisodeSearch", "episodeIds": []int{f.episodeID}}
	if f.spec.name == "radarr" {
		cmd = map[string]any{"name": "MoviesSearch", "movieIds": []int{f.libraryID}}
	}
	if err := f.api.do("POST", "/api/v3/command", cmd, nil); err != nil {
		return err
	}
	return poll(90*time.Second, 2*time.Second, "the indexer search to grab "+title, func() (bool, error) {
		rec, err := f.queueRecord(title)
		if err != nil {
			return false, err
		}
		if rec != nil {
			return true, nil
		}
		// A grab that has already completed and left the queue shows in history.
		if h, _ := f.historyRecord(title, "", "grabbed"); h != nil {
			return true, nil
		}
		f.refresh()
		return false, nil
	})
}

// push hands the application a release as if an indexer had announced it.
func (f *flow) push(title string) error {
	size := int64(1 << 30)
	if f.spec.name == "radarr" {
		size = 4 << 30
	}
	var out []map[string]any
	err := f.api.do("POST", "/api/v3/release/push", map[string]any{
		"title":       title,
		"downloadUrl": "http://fixtures:8081/nzb/" + title + ".nzb",
		"protocol":    "usenet",
		"publishDate": time.Now().UTC().Format(time.RFC3339),
		"size":        size,
	}, &out)
	if err != nil {
		return fmt.Errorf("push %s: %w", title, err)
	}
	for _, r := range out {
		if r["approved"] == true {
			return nil
		}
	}
	return fmt.Errorf("push %s was not approved: %v", title, out)
}

func (f *flow) refresh() {
	_ = f.api.do("POST", "/api/v3/command", map[string]any{"name": "RefreshMonitoredDownloads"}, nil)
}

// queueRecord returns the queue entry for a release title, or nil.
func (f *flow) queueRecord(title string) (map[string]any, error) {
	var q struct {
		Records []map[string]any `json:"records"`
	}
	if err := f.api.do("GET", "/api/v3/queue?page=1&pageSize=100", nil, &q); err != nil {
		return nil, err
	}
	for _, r := range q.Records {
		if strings.Contains(fmt.Sprint(r["title"]), title) {
			return r, nil
		}
	}
	return nil, nil
}

// historyRecord returns the newest history entry of a type for a release,
// matched by download id or by title.
func (f *flow) historyRecord(title, downloadID, eventType string) (map[string]any, error) {
	var h struct {
		Records []map[string]any `json:"records"`
	}
	if err := f.api.do("GET", "/api/v3/history?page=1&pageSize=200&sortKey=date&sortDirection=descending", nil, &h); err != nil {
		return nil, err
	}
	for _, r := range h.Records {
		if !strings.EqualFold(fmt.Sprint(r["eventType"]), eventType) {
			continue
		}
		if (downloadID != "" && r["downloadId"] == downloadID) || strings.Contains(fmt.Sprint(r["sourceTitle"]), title) {
			return r, nil
		}
	}
	return nil, nil
}

func (f *flow) waitHistory(title, downloadID, eventType string) error {
	var warnSince time.Time
	return poll(5*time.Minute, 3*time.Second, eventType+" for "+title, func() (bool, error) {
		f.refresh()
		r, err := f.historyRecord(title, downloadID, eventType)
		if r != nil || err != nil {
			return r != nil, err
		}
		// An item stuck with a warning (for example "Sample" or a path the
		// application cannot see) will not resolve itself: fail with its reason.
		q, _ := f.queueRecord(title)
		if q == nil || q["trackedDownloadStatus"] == "ok" || eventType == "downloadFailed" {
			warnSince = time.Time{}
			return false, nil
		}
		if warnSince.IsZero() {
			warnSince = time.Now()
		}
		if time.Since(warnSince) > 75*time.Second {
			return false, &stopError{fmt.Errorf("stuck in the queue as %v/%v: %v", q["trackedDownloadState"], q["trackedDownloadStatus"], q["statusMessages"])}
		}
		return false, nil
	})
}

// observeQueue follows a grabbed release through the application's queue and
// returns its download id. It fails when the release never shows in the queue
// or never reports a size.
func (f *flow) observeQueue(title string) (string, error) {
	var downloadID string
	var snaps []string
	last := ""
	seen := false
	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		f.refresh()
		rec, err := f.queueRecord(title)
		if err != nil {
			return "", err
		}
		if rec == nil {
			if seen {
				break // left the queue: imported or removed
			}
			time.Sleep(time.Second)
			continue
		}
		seen = true
		downloadID = fmt.Sprint(rec["downloadId"])
		size, _ := rec["size"].(float64)
		left, _ := rec["sizeleft"].(float64)
		pct := 0.0
		if size > 0 {
			pct = 100 * (size - left) / size
		}
		s := fmt.Sprintf("%v/%v %.0f%%", rec["status"], rec["trackedDownloadState"], pct)
		if s != last {
			snaps = append(snaps, s)
			last = s
		}
		if size <= 0 {
			return downloadID, fmt.Errorf("queue entry has no size: %v", rec)
		}
		switch fmt.Sprint(rec["trackedDownloadState"]) {
		case "importPending", "importing", "imported", "importBlocked", "failedPending", "failed":
			f.t.Logf("%s queue: %s", title, strings.Join(snaps, " -> "))
			return downloadID, nil
		}
		time.Sleep(time.Second)
	}
	f.t.Logf("%s queue: %s", title, strings.Join(snaps, " -> "))
	if !seen {
		return "", fmt.Errorf("%s never appeared in the queue", title)
	}
	return downloadID, nil
}

// waitImported waits for the import event, then checks the application knows
// the file and that it is on disk where the library is.
func (f *flow) waitImported(title, downloadID string) error {
	if err := f.waitHistory(title, downloadID, "downloadFolderImported"); err != nil {
		return err
	}
	var files []map[string]any
	var path string
	if f.spec.name == "sonarr" {
		path = fmt.Sprintf("/api/v3/episodefile?seriesId=%d", f.libraryID)
	} else {
		path = fmt.Sprintf("/api/v3/moviefile?movieId=%d", f.libraryID)
	}
	if err := f.api.do("GET", path, nil, &files); err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("history says imported but %s lists no file", path)
	}
	var onDisk []string
	_ = filepath.WalkDir(f.hostMedia, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".mkv") {
			onDisk = append(onDisk, p)
		}
		return nil
	})
	if len(onDisk) == 0 {
		return fmt.Errorf("no imported .mkv under %s", f.hostMedia)
	}
	f.t.Logf("imported: %v", onDisk)
	return nil
}

// ---- failure reasons (GONZBD-206) ----

// maxCommandID is the highest id among the application's commands, 0 when
// there are none. A command the application starts later has a higher id.
func (f *flow) maxCommandID() int {
	cmds, err := f.commands()
	if err != nil {
		f.t.Logf("listing commands: %v", err)
		return 0
	}
	hi := 0
	for _, c := range cmds {
		if id := intOf(c["id"]); id > hi {
			hi = id
		}
	}
	return hi
}

func (f *flow) commands() ([]map[string]any, error) {
	var cmds []map[string]any
	err := f.api.do("GET", "/api/v3/command", nil, &cmds)
	return cmds, err
}

func intOf(v any) int {
	n, _ := v.(float64)
	return int(n)
}

// checkReasonCode checks that the downloadFailed event of the release carries
// the reason code gonzbd put in brackets at the end of the SABnzbd fail_message.
func (f *flow) checkReasonCode(fl failing) error {
	r, err := f.historyRecord(fl.title, "", "downloadFailed")
	if err != nil {
		return err
	}
	if r == nil {
		return fmt.Errorf("no downloadFailed event for %s", fl.title)
	}
	data, _ := r["data"].(map[string]any)
	msg := fmt.Sprint(data["message"])
	f.t.Logf("%s: downloadFailed message %q", fl.title, msg)
	if !strings.HasSuffix(strings.TrimSpace(msg), "["+fl.code+"]") {
		return fmt.Errorf("the downloadFailed message %q does not end in [%s]", msg, fl.code)
	}
	return nil
}

// checkBlocklisted checks the application blocklisted the failed release, so
// it will not grab it again.
func (f *flow) checkBlocklisted(fl failing) error {
	return poll(time.Minute, 2*time.Second, "the blocklist entry of "+fl.title, func() (bool, error) {
		var b struct {
			Records []map[string]any `json:"records"`
		}
		if err := f.api.do("GET", "/api/v3/blocklist?page=1&pageSize=100", nil, &b); err != nil {
			return false, err
		}
		for _, r := range b.Records {
			if strings.Contains(fmt.Sprint(r["sourceTitle"]), fl.title) {
				return true, nil
			}
		}
		return false, nil
	})
}

// waitSearchAgain waits for the search the application starts after a failed
// download when "redownload failed" is on: a new command (an id above base)
// that searches for the episode or movie of the failed release.
func (f *flow) waitSearchAgain(fl failing, base int) error {
	want := f.itemIDs[fl.item]
	if want == 0 {
		return fmt.Errorf("the id of the episode or movie of %s is not known", fl.title)
	}
	name, ids := "EpisodeSearch", "episodeIds"
	if f.spec.name == "radarr" {
		name, ids = "MoviesSearch", "movieIds"
	}
	return poll(2*time.Minute, time.Second, "a new "+name+" for "+fl.title, func() (bool, error) {
		f.refresh()
		cmds, err := f.commands()
		if err != nil {
			return false, err
		}
		for _, c := range cmds {
			if intOf(c["id"]) <= base || c["name"] != name {
				continue
			}
			body, _ := c["body"].(map[string]any)
			list, _ := body[ids].([]any)
			for _, id := range list {
				if intOf(id) == want {
					f.t.Logf("%s: %s command %d searches again for %d (trigger %v)", fl.title, name, intOf(c["id"]), want, c["trigger"])
					return true, nil
				}
			}
		}
		return false, nil
	})
}
