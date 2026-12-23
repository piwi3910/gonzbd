package arr

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/test/arr/results"
)

// The qBittorrent-compatible API (GONZBD-231). Sonarr v4 and Radarr v5 get gonzbd as a qBittorrent
// download client, search a Torznab indexer of the fixtures (the indexer is the application's own, not
// gonzbd's), grab a torrent, watch it download from the fixtures' seeder, import it while it seeds, and
// remove it once seeding is over: the whole path of a torrent through the API gonzbd exposes. The
// endpoints the applications used are read from gonzbd's request log into qbit-results.json.

const (
	chkQbitClient     = "gonzbd added as qBittorrent download client and tested"
	chkTorznab        = "Torznab indexer added and tested"
	chkTorrentGrab    = "torrent grabbed through indexer search"
	chkTorrentGrabbed = "grab recorded with the torrent's info hash as download id"
	chkTorrentQueue   = "gonzbd lists the torrent under that hash, its content_path in the shared folder"
	chkTorrentDone    = "completed torrent imported while it seeds"
	chkSeeding        = "torrent still seeds in gonzbd after the import"
	chkRemoved        = "torrent removed by the application after seeding, library file kept"
	chkEndpoints      = "every endpoint the application called is one gonzbd answers"
)

// qbitEndpoints are the endpoints docs/compatibility.md lists. A request to another one under /api/v2 is
// a 404 and fails the run.
var qbitEndpoints = []string{
	"POST /api/v2/auth/login",
	"GET /api/v2/app/version", "GET /api/v2/app/webapiVersion", "GET /api/v2/app/preferences",
	"GET /api/v2/torrents/info", "GET /api/v2/torrents/properties", "GET /api/v2/torrents/files",
	"GET /api/v2/torrents/categories",
	"POST /api/v2/torrents/add", "POST /api/v2/torrents/delete", "POST /api/v2/torrents/createCategory",
	"POST /api/v2/torrents/setCategory", "POST /api/v2/torrents/setShareLimits", "POST /api/v2/torrents/topPrio",
	"POST /api/v2/torrents/setForceStart",
}

func TestArrQbittorrent(t *testing.T) {
	if os.Getenv("GONZBD_ARR_IT") != "1" {
		t.Skip("GONZBD_ARR_IT=1 not set: the Sonarr/Radarr integration suite needs Docker and internet access")
	}
	mustDocker(t, "info", "--format", "{{.ServerVersion}}")
	e := newEnv(t)
	run := results.Run{Date: time.Now().UTC().Format(time.RFC3339), GonzbdVersion: e.gitDescribe(t), GonzbdRevision: e.gitRev(t)}
	e.buildImages(t)
	e.startFixtures(t)

	var mu sync.Mutex
	t.Run("apps", func(t *testing.T) {
		for _, spec := range e.specs() {
			t.Run(spec.name, func(t *testing.T) {
				t.Parallel()
				app := &results.App{Name: spec.title, Image: spec.image, Modes: map[string]results.ModeStat{}}
				mu.Lock()
				if spec.name == "sonarr" {
					run.Sonarr = app
				} else {
					run.Radarr = app
				}
				mu.Unlock()
				e.runQbit(t, spec, app)
			})
		}
	})
	if err := run.Save(filepath.Join(e.out, "qbit-results.json")); err != nil {
		t.Fatal(err)
	}
	t.Logf("results written to %s", filepath.Join(e.out, "qbit-results.json"))
}

func (e *env) runQbit(t *testing.T, spec appSpec, app *results.App) {
	f := &flow{t: t, e: e, spec: spec, app: app}
	defer func() {
		if f.gonzbd != nil {
			app.Modes = results.ParseQbitEndpoints(f.gonzbd.logs())
		}
		if f.arr != nil && t.Failed() {
			t.Logf("%s log tail:\n%s", spec.title, tail(f.arr.logs(), 4000))
		}
		if f.gonzbd != nil && t.Failed() {
			t.Logf("gonzbd log tail:\n%s", tail(f.gonzbd.logs(), 6000))
		}
	}()

	title := "Breaking.Bad.S01E01.720p.WEB-DL.DD5.1.H.264-GONZT"
	if spec.name == "radarr" {
		title = "Big.Buck.Bunny.2008.1080p.BluRay.x264-GONZT"
	}
	f.must(chkGonzbd, f.startGonzbdTorrent())
	f.must(chkApp, f.startArr())
	f.must(chkQbitClient, f.addQbitClient())
	f.must(chkHandling, f.enableFailedHandling())
	f.must(chkTorznab, f.addTorznab())
	f.must(chkLibrary, f.addLibrary())

	f.must(chkTorrentGrab, f.searchAndGrabTitle(title))
	// The torrent is over within a second (the fixtures' seeder is next door) and the application imports
	// it at once, so there is no queue to watch as for a usenet download: the grab names it by its hash.
	g, err := f.historyRecord(title, "", "grabbed")
	if err == nil && g == nil {
		err = fmt.Errorf("no grabbed event for %s", title)
	}
	f.must(chkTorrentGrabbed, err)
	dlID := fmt.Sprint(g["downloadId"])
	qb := f.qbit()
	f.must(chkTorrentQueue, f.checkDownloadID(qb, title, dlID))
	f.must(chkTorrentDone, f.waitImported(title, dlID))
	f.must(chkSeeding, qb.waitState(f.t, dlID, "uploading", "stalledUP", "stoppedUP"))
	f.must(chkRemoved, f.waitTorrentRemoved(qb, dlID))
	f.must(chkEndpoints, f.checkEndpoints())
}

// qbitPassword is the password Radarr signs in with, set in gonzbd by the test.
const qbitPassword = "arr-qbit-test-password" //nolint:gosec // a fixture of a throwaway container

func (f *flow) qbitUsername() string { return f.spec.name }

// startGonzbdTorrent starts gonzbd for the torrent path: seeding ends one minute after the publish so the
// removal after the import can be watched, and the fixtures' private address is allowed for the tracker.
func (f *flow) startGonzbdTorrent() error {
	t := f.t
	f.hostDL = sharedDir(t, "downloads")
	cfg := sharedDir(t, "gonzbd-config")
	f.mainKey = randomKey()
	alias := "gonzbd-" + f.spec.name
	f.gonzbd = f.e.run(t, alias, alias, []string{"8080"},
		"--user", f.e.uid+":"+f.e.gid,
		"-v", cfg+":/config", "-v", f.hostDL+":/downloads",
		"-e", "GONZBD_API_KEY="+f.mainKey, "-e", "GONZBD_NZB_KEY="+randomKey(),
		"-e", "GONZBD_LOG_LEVEL=debug",
		"-e", "GONZBD_URL_FETCH_ALLOW_PRIVATE=true", // the tracker and the seeder are on a private address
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
	ui, err := f.uiClient()
	if err != nil {
		return err
	}
	if err := ui.do("PUT", "/api/v1/settings/downloads", map[string]any{"seeding_enabled": true, "seed_ratio_limit": 0, "seed_minutes_limit": 1}, nil); err != nil {
		return fmt.Errorf("seeding limits: %w", err)
	}
	// Sonarr signs in with a per-app key (its API key field); Radarr with the user name and password of
	// Settings. Both ways are the ones the API offers.
	if f.spec.name == "radarr" {
		return ui.do("PUT", "/api/v1/settings/qbittorrent", map[string]any{"username": f.qbitUsername(), "password": qbitPassword}, nil)
	}
	var created struct {
		Key string `json:"key"`
	}
	if err := ui.do("POST", "/api/v1/apikeys", map[string]any{"name": "sonarr", "scope": "full"}, &created); err != nil {
		return fmt.Errorf("per-app key: %w", err)
	}
	if created.Key == "" {
		return fmt.Errorf("per-app key: no key in the answer")
	}
	f.clientKey = created.Key
	return nil
}

// uiClient signs in to the native API as the admin (the first call creates the account).
func (f *flow) uiClient() (*httpJSON, error) {
	jar, _ := cookiejar.New(nil)
	ui := &httpJSON{base: f.gonzbdURL, headers: map[string]string{"Origin": f.gonzbdURL}, hc: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
	var sess struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := ui.do("POST", "/api/v1/auth/setup", map[string]string{"username": "admin", "password": "arr-integration-test"}, &sess); err != nil {
		return nil, fmt.Errorf("gonzbd setup: %w", err)
	}
	ui.headers["X-CSRF-Token"] = sess.CSRFToken
	return ui, nil
}

func (f *flow) addQbitClient() error {
	vals := map[string]any{"host": "gonzbd-" + f.spec.name, "port": 8080, "useSsl": false, "urlBase": ""}
	if f.spec.name == "sonarr" {
		vals["apiKey"] = f.clientKey
		vals["tvCategory"] = "tv-sonarr"
	} else {
		vals["username"] = f.qbitUsername()
		vals["password"] = qbitPassword
		vals["movieCategory"] = "radarr"
	}
	it, err := f.schemaItem("/api/v3/downloadclient/schema", "QBittorrent", vals)
	if err != nil {
		return err
	}
	it["name"] = "gonzbd (qBittorrent)"
	it["enable"] = true
	it["priority"] = 1
	it["removeCompletedDownloads"] = true
	it["removeFailedDownloads"] = true
	if err := f.api.do("POST", "/api/v3/downloadclient/test", it, nil); err != nil {
		return fmt.Errorf("test download client: %w", err)
	}
	return f.api.do("POST", "/api/v3/downloadclient", it, nil)
}

func (f *flow) addTorznab() error {
	it, err := f.schemaItem("/api/v3/indexer/schema", "Torznab", map[string]any{
		"baseUrl": "http://fixtures:8081", "apiPath": "/torznab/api", "apiKey": "fixtures", "minimumSeeders": 1,
	})
	if err != nil {
		return err
	}
	it["name"] = "fixtures (torrents)"
	it["enableRss"] = true
	it["enableAutomaticSearch"] = true
	it["enableInteractiveSearch"] = true
	if err := f.api.do("POST", "/api/v3/indexer/test", it, nil); err != nil {
		return fmt.Errorf("test indexer: %w", err)
	}
	return f.api.do("POST", "/api/v3/indexer?forceSave=true", it, nil)
}

// qbitClient is a client of gonzbd's qBittorrent-compatible API, signed in with the main key.
type qbitClient struct {
	base string
	hc   *http.Client
}

func (f *flow) qbit() *qbitClient {
	jar, _ := cookiejar.New(nil)
	q := &qbitClient{base: f.gonzbdURL, hc: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
	resp, err := q.hc.PostForm(q.base+"/api/v2/auth/login", url.Values{"username": {"test"}, "password": {f.mainKey}}) //nolint:noctx // test
	if err != nil {
		f.t.Fatalf("qBittorrent login: %v", err)
	}
	_ = resp.Body.Close()
	return q
}

type qbitTorrent struct {
	Hash        string `json:"hash"`
	Name        string `json:"name"`
	State       string `json:"state"`
	ContentPath string `json:"content_path"`
	SavePath    string `json:"save_path"`
}

func (q *qbitClient) list() ([]qbitTorrent, error) {
	h := &httpJSON{base: q.base, hc: q.hc}
	var out []qbitTorrent
	err := h.do("GET", "/api/v2/torrents/info", nil, &out)
	return out, err
}

// waitState waits for the torrent with the info hash (upper case, as the application's download id) to be
// in one of the states.
func (q *qbitClient) waitState(t *testing.T, hash string, states ...string) error {
	return poll(2*time.Minute, 2*time.Second, "the torrent to be in state "+strings.Join(states, " or "), func() (bool, error) {
		l, err := q.list()
		if err != nil {
			return false, err
		}
		for _, tr := range l {
			if strings.EqualFold(tr.Hash, hash) {
				for _, s := range states {
					if tr.State == s {
						return true, nil
					}
				}
				return false, fmt.Errorf("state %s", tr.State)
			}
		}
		return false, fmt.Errorf("not listed")
	})
}

// checkDownloadID checks the application's download id of the release is the info hash gonzbd lists the
// torrent under, and that the output gonzbd reports is in the shared downloads folder.
func (f *flow) checkDownloadID(qb *qbitClient, title, dlID string) error {
	l, err := qb.list()
	if err != nil {
		return err
	}
	for _, tr := range l {
		if strings.EqualFold(tr.Hash, dlID) {
			if !strings.HasPrefix(tr.ContentPath, "/downloads/complete/") {
				return fmt.Errorf("content_path %q is not below /downloads/complete", tr.ContentPath)
			}
			return nil
		}
	}
	return fmt.Errorf("the application's download id %s of %s is not an info hash gonzbd lists: %v", dlID, title, l)
}

// waitTorrentRemoved waits for the application to remove the torrent from gonzbd once its seeding is over
// (one minute after the publish), and checks that what it imported into its library is still there.
func (f *flow) waitTorrentRemoved(qb *qbitClient, hash string) error {
	err := poll(6*time.Minute, 5*time.Second, "the application to remove the torrent from gonzbd", func() (bool, error) {
		f.refresh()
		l, err := qb.list()
		if err != nil {
			return false, err
		}
		for _, tr := range l {
			if strings.EqualFold(tr.Hash, hash) {
				return false, fmt.Errorf("still listed, state %s", tr.State)
			}
		}
		return true, nil
	})
	if err != nil {
		return err
	}
	var kept []string
	_ = filepath.WalkDir(f.hostMedia, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".mkv") {
			kept = append(kept, p)
		}
		return nil
	})
	if len(kept) == 0 {
		return fmt.Errorf("removing the torrent took the imported file with it")
	}
	return nil
}

// checkEndpoints compares the requests to /api/v2 in gonzbd's log with the endpoints the documentation lists:
// the application may not have called one that gonzbd does not answer.
func (f *flow) checkEndpoints() error {
	known := map[string]bool{}
	for _, k := range qbitEndpoints {
		known[k] = true
	}
	seen := results.ParseQbitEndpoints(f.gonzbd.logs())
	var keys []string
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var bad []string
	for _, k := range keys {
		s := seen[k]
		f.t.Logf("%s: %d calls, %d not 2xx", k, s.Count, s.Errors)
		if !known[k] {
			bad = append(bad, k+" is not an endpoint of the documentation")
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("%s", strings.Join(bad, "; "))
	}
	if seen["POST /api/v2/torrents/add"].Count == 0 || seen["GET /api/v2/torrents/info"].Count == 0 {
		return fmt.Errorf("the application never added a torrent or listed torrents: %v", keys)
	}
	return nil
}
