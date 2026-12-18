package api

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/clients"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/sabapi"
)

// newPanesEnv is newEnv with a real intake service (categories, a complete
// directory) and the directories of the Settings panes.
func newPanesEnv(t *testing.T, mod func(*Options)) (*env, string, string) {
	t.Helper()
	e := newEnv(t, 0)
	root := t.TempDir()
	inc, comp := filepath.Join(root, "incomplete"), filepath.Join(root, "complete")
	for _, d := range []string{inc, comp} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	svc := intake.New(intake.Options{Jobs: e.jobs, Categories: categories.NewRepo(e.st), CompleteDir: comp})
	t.Cleanup(svc.Wait)
	o := Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Intake: svc, Store: e.st, CompleteDir: comp, IncompleteDir: inc}
	if mod != nil {
		mod(&o)
	}
	e.api = New(o)
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e, inc, comp
}

// TestCategoryExtended: GONZBD-137. The new category fields round-trip, a
// body that leaves them out keeps them, the order can be set, bad values are
// refused, and the match names decide the category guess of the Add NZB
// dialog (first category in order wins, whole words only).
// Fails if a field is dropped on save, an omitted field is reset, reorder
// ignores a name, or match names do not reach the category guess.
func TestCategoryExtended(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	e.json(t, "PUT", "/api/v1/categories/software",
		`{"dir":"software","priority":0,"post_process":2,"speed_cap":52428800,"direct_unpack":false,"match_patterns":["iso","DVD","x86_64"," iso ","amd64"],"start_before_lower":true}`, 200, nil)
	e.json(t, "PUT", "/api/v1/categories/games", `{"dir":"games","match_patterns":["iso"]}`, 200, nil)
	e.json(t, "PUT", "/api/v1/categories/audio", `{"dir":"audio","post_process":2}`, 200, nil)

	var got categories.Category
	e.json(t, "GET", "/api/v1/categories/software", "", 200, &got)
	if got.SpeedCap != 52428800 || got.DirectUnpack == nil || *got.DirectUnpack || !got.StartBeforeLower || got.Order != 1 ||
		strings.Join(got.MatchPatterns, ",") != "iso,DVD,x86_64,amd64" {
		t.Fatalf("software = %+v (direct unpack %v)", got, got.DirectUnpack)
	}
	var audio categories.Category
	e.json(t, "GET", "/api/v1/categories/audio", "", 200, &audio)
	if audio.SpeedCap != 0 || audio.DirectUnpack != nil || audio.StartBeforeLower || len(audio.MatchPatterns) != 0 || audio.Order != 3 {
		t.Fatalf("a new category must take the defaults: %+v", audio)
	}

	// Leaving the new fields out keeps them; null sets direct_unpack back to
	// following the default.
	e.json(t, "PUT", "/api/v1/categories/software", `{"dir":"software2","priority":1,"post_process":2}`, 200, &got)
	if got.Dir != "software2" || got.SpeedCap != 52428800 || got.DirectUnpack == nil || len(got.MatchPatterns) != 4 || !got.StartBeforeLower {
		t.Fatalf("a PUT without the new fields reset them: %+v", got)
	}
	e.json(t, "PUT", "/api/v1/categories/software", `{"dir":"software2","direct_unpack":null,"speed_cap":0}`, 200, &got)
	if got.DirectUnpack != nil || got.SpeedCap != 0 {
		t.Fatalf("null / 0 not applied: %+v", got)
	}
	e.json(t, "PUT", "/api/v1/categories/software", `{"dir":"software2","direct_unpack":true}`, 200, &got)
	if got.DirectUnpack == nil || !*got.DirectUnpack {
		t.Fatalf("direct_unpack true not stored: %+v", got)
	}

	for _, body := range []string{
		`{"speed_cap":-1}`, `{"match_patterns":[""]}`, `{"match_patterns":["` + strings.Repeat("a", 101) + `"]}`,
		`{"direct_unpack":"yes"}`, `{"start_before_lower":"x"}`,
	} {
		e.json(t, "PUT", "/api/v1/categories/bad", body, 400, nil)
	}

	// Order.
	var list struct{ Categories []categories.Category }
	e.json(t, "POST", "/api/v1/categories/reorder", `{"order":["audio","software"]}`, 200, &list)
	names := []string{}
	for _, c := range list.Categories {
		names = append(names, c.Name)
	}
	if strings.Join(names, ",") != "*,audio,software,games" {
		t.Fatalf("order = %v", names)
	}
	e.json(t, "POST", "/api/v1/categories/reorder", `{"order":["nope"]}`, 404, nil)
	e.json(t, "POST", "/api/v1/categories/reorder", `{"order":["audio","audio"]}`, 400, nil)
	e.json(t, "POST", "/api/v1/categories/reorder", `{"order":["audio"],"bogus":1}`, 400, nil)

	// The category guess. "iso" is a match name of software and games; the
	// category first in the order wins, and "Isolated" does not contain the
	// word "iso".
	guess := func(file string) string {
		t.Helper()
		body, ct := form(t, nil, nil, [2]string{file, nzbWith(file)})
		rec := e.do("POST", "/api/v1/jobs/check-duplicates", body, ct)
		if rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		var resp struct {
			Items []struct {
				CategoryGuess string `json:"category_guess"`
			}
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Items) != 1 {
			t.Fatalf("%v %s", err, rec.Body)
		}
		return resp.Items[0].CategoryGuess
	}
	if g := guess("Some.Distro.2024.x86_64.iso.nzb"); g != "software" {
		t.Fatalf("guess = %q, want software (first in order among the matches)", g)
	}
	e.json(t, "POST", "/api/v1/categories/reorder", `{"order":["games","software"]}`, 200, nil)
	if g := guess("Some.Distro.2024.iso.nzb"); g != "games" {
		t.Fatalf("guess = %q, want games after the reorder", g)
	}
	if g := guess("Isolated.Island.nzb"); g != "" {
		t.Fatalf("guess = %q: a match name is a whole word", g)
	}
	// A job added without a category goes where the match names say.
	e.json(t, "PUT", "/api/v1/categories/documentary", `{"dir":"docs","match_patterns":["docu*"]}`, 200, nil)
	body, ct := upload(t, nil, [2]string{"Docuseries.Planet.nzb", nzbWith("docu")})
	rec := e.do("POST", "/api/v1/jobs", body, ct)
	if rec.Code != 202 && rec.Code != 200 && rec.Code != 201 {
		t.Fatalf("submit %d %s", rec.Code, rec.Body)
	}
	jobs, err := e.jobs.List(context.Background(), job.ListFilter{})
	if err != nil || len(jobs) != 1 || jobs[0].Category != "documentary" {
		t.Fatalf("job = %+v %v, want category documentary from its match name", jobs, err)
	}
}

// TestStorageCheck: GONZBD-137. The folder check reports what exists, what is
// writable, who owns it and whether it shares a file system with the
// incomplete folder, without creating anything, and refuses paths that
// traverse.
// Fails if a missing folder is created, a file counts as a folder, a
// read-only folder counts as writable, or a ".." path is followed.
func TestStorageCheck(t *testing.T) {
	e, inc, comp := newPanesEnv(t, nil)
	type result struct {
		Path, Resolved               string
		Exists, IsDir, Writable      bool
		Owner                        string
		FreeBytes, TotalBytes        uint64
		SameIncomplete, SameComplete *bool
		Error                        string
	}
	check := func(path string, want int) result {
		t.Helper()
		b, _ := json.Marshal(map[string]string{"path": path})
		var raw map[string]any
		e.json(t, "POST", "/api/v1/storage/check", string(b), want, &raw)
		var r result
		if want == 200 {
			r = result{
				Path: raw["path"].(string), Resolved: raw["resolved"].(string), Exists: raw["exists"].(bool), IsDir: raw["is_dir"].(bool),
				Writable: raw["writable"].(bool), Owner: raw["owner"].(string),
			}
			r.FreeBytes, r.TotalBytes = uint64(raw["free_bytes"].(float64)), uint64(raw["total_bytes"].(float64))
			if v, ok := raw["same_filesystem_as_incomplete"].(bool); ok {
				r.SameIncomplete = &v
			}
			if v, ok := raw["same_filesystem_as_complete"].(bool); ok {
				r.SameComplete = &v
			}
			if v, ok := raw["error"].(string); ok {
				r.Error = v
			}
		}
		return r
	}

	r := check(comp, 200)
	if !r.Exists || !r.IsDir || !r.Writable || r.Owner == "" || r.FreeBytes == 0 || r.TotalBytes < r.FreeBytes ||
		r.SameIncomplete == nil || !*r.SameIncomplete || r.SameComplete == nil || !*r.SameComplete {
		t.Fatalf("complete dir: %+v", r)
	}
	// A relative path is read against the complete folder; a folder that is
	// not there yet reports whether it could be created, and stays missing.
	r = check("movies/hd", 200)
	if r.Exists || !r.Writable || r.Resolved != filepath.Join(comp, "movies", "hd") || r.SameIncomplete == nil || !*r.SameIncomplete {
		t.Fatalf("missing relative folder: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(comp, "movies")); !os.IsNotExist(err) {
		t.Fatalf("the check created a folder: %v", err)
	}
	// A file is not a folder.
	f := filepath.Join(inc, "a.txt")
	if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if r = check(f, 200); !r.Exists || r.IsDir || r.Error == "" {
		t.Fatalf("file: %+v", r)
	}
	// A folder the process cannot write into.
	if os.Getuid() != 0 {
		ro := filepath.Join(comp, "ro")
		if err := os.Mkdir(ro, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(ro, 0o700) }) //nolint:gosec // a test folder, made removable again
		if r = check(ro, 200); !r.Exists || r.Writable {
			t.Fatalf("read-only folder reported writable: %+v", r)
		}
	}
	// Invalid input is refused naming the field.
	for _, p := range []string{"", "   ", "../escape", "a/../../b", comp + "/../x", "a\\..\\b", "bad\x00path", strings.Repeat("a", 5000)} {
		b, _ := json.Marshal(map[string]string{"path": p})
		var eb struct{ Field string }
		e.json(t, "POST", "/api/v1/storage/check", string(b), 400, &eb)
		if eb.Field != "path" {
			t.Errorf("path %q: field %q", p, eb.Field)
		}
	}
	e.json(t, "POST", "/api/v1/storage/check", `{"path":"x","extra":1}`, 400, nil)
}

// TestWatchSettings: GONZBD-137. The watched folder is set at run time and
// scanned on request; the stored setting wins over the configured folder, an
// empty path turns watching off, and the category comes from the sub-folder
// only when asked.
// Fails if the watcher does not follow the settings, the config folder is not
// the starting point, a bad folder is accepted, or the sub-folder switch is ignored.
func TestWatchSettings(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	root := t.TempDir()
	cfgDir, dir := filepath.Join(root, "cfg"), filepath.Join(root, "watch")
	for _, d := range []string{cfgDir, dir} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	var ctl *intake.WatchController
	e, _, _ := newPanesEnv(t, func(o *Options) {
		ctl = intake.NewWatchController(ctx, o.Intake, nil)
		o.Watch, o.ConfigWatchDir = ctl, cfgDir
	})
	t.Cleanup(ctl.Stop)

	type view struct {
		Path                  string `json:"path"`
		Source                string `json:"source"`
		IntervalSeconds       int    `json:"interval_seconds"`
		CategoryFromSubfolder bool   `json:"category_from_subfolder"`
		Enabled               bool   `json:"enabled"`
		LastScan              *struct {
			Added, Failed int
		} `json:"last_scan"`
	}
	var v view
	e.json(t, "GET", "/api/v1/settings/watch", "", 200, &v)
	if v.Path != cfgDir || v.Source != "config" || !v.Enabled || v.IntervalSeconds != 10 || !v.CategoryFromSubfolder || v.LastScan != nil {
		t.Fatalf("defaults: %+v", v)
	}
	e.json(t, "PUT", "/api/v1/settings/watch", `{"path":"`+dir+`","interval_seconds":3600}`, 200, &v)
	if v.Path != dir || v.Source != "settings" || v.IntervalSeconds != 3600 {
		t.Fatalf("after PUT: %+v", v)
	}
	if got := ctl.Settings(); got.Path != dir || got.Interval != time.Hour || !got.CategoryFromSubfolder {
		t.Fatalf("the watcher did not follow: %+v", got)
	}

	// A file in the folder and one in a sub-folder.
	if err := os.WriteFile(filepath.Join(dir, "One.nzb"), []byte(nzbWith("one")), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "tv"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tv", "Two.nzb"), []byte(nzbWith("two")), 0o600); err != nil {
		t.Fatal(err)
	}
	var scan struct {
		Added, Failed int
		At            time.Time
	}
	e.json(t, "POST", "/api/v1/watch/scan", "", 200, &scan)
	if scan.Added != 2 || scan.Failed != 0 || scan.At.IsZero() {
		t.Fatalf("scan: %+v", scan)
	}
	for _, f := range []string{filepath.Join(dir, "One.nzb"), filepath.Join(dir, "tv", "Two.nzb")} {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Fatalf("%s should have been moved aside: %v", f, err)
		}
	}
	jobs, err := e.jobs.List(ctx, job.ListFilter{})
	if err != nil || len(jobs) != 2 {
		t.Fatalf("jobs = %v %v", jobs, err)
	}
	cats := map[string]string{}
	for _, j := range jobs {
		cats[j.Name] = j.Category
	}
	if cats["Two"] != "tv" || cats["One"] != "" {
		t.Fatalf("categories = %v, want Two in tv", cats)
	}
	e.json(t, "GET", "/api/v1/settings/watch", "", 200, &v)
	if v.LastScan == nil || v.LastScan.Added != 2 {
		t.Fatalf("last scan: %+v", v)
	}

	// Without the sub-folder category the file keeps none.
	e.json(t, "PUT", "/api/v1/settings/watch", `{"category_from_subfolder":false}`, 200, &v)
	if v.CategoryFromSubfolder || v.Path != dir || v.IntervalSeconds != 3600 {
		t.Fatalf("a PUT must keep what it leaves out: %+v", v)
	}
	if err := os.WriteFile(filepath.Join(dir, "tv", "Three.nzb"), []byte(nzbWith("three")), 0o600); err != nil {
		t.Fatal(err)
	}
	e.json(t, "POST", "/api/v1/watch/scan", "", 200, &scan)
	if scan.Added != 1 {
		t.Fatalf("scan: %+v", scan)
	}
	if jobs, _ = e.jobs.List(ctx, job.ListFilter{}); len(jobs) != 3 {
		t.Fatalf("jobs = %d", len(jobs))
	}
	for _, j := range jobs {
		if j.Name == "Three" && j.Category != "" {
			t.Fatalf("Three has category %q", j.Category)
		}
	}

	// Refused: bad intervals and folders.
	for _, body := range []string{
		`{"interval_seconds":0}`, `{"interval_seconds":3601}`, `{"path":"relative/dir"}`,
		`{"path":"` + filepath.Join(root, "missing") + `"}`, `{"path":"/../etc"}`, `{"bogus":1}`,
	} {
		e.json(t, "PUT", "/api/v1/settings/watch", body, 400, nil)
	}
	f := filepath.Join(root, "file")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	e.json(t, "PUT", "/api/v1/settings/watch", `{"path":"`+f+`"}`, 400, nil)

	// An empty path turns watching off even though the config names a folder.
	e.json(t, "PUT", "/api/v1/settings/watch", `{"path":""}`, 200, &v)
	if v.Path != "" || v.Enabled || v.Source != "" || ctl.Settings().Path != "" {
		t.Fatalf("disabled: %+v / %+v", v, ctl.Settings())
	}
	e.json(t, "POST", "/api/v1/watch/scan", "", 409, nil)
}

// TestPostProcessSettings: GONZBD-137. The post-processing switches default
// as documented, keep what a PUT leaves out and refuse bad values.
func TestPostProcessSettings(t *testing.T) {
	e, _, _ := newPanesEnv(t, func(o *Options) { o.DirectUnpackDefault = true })
	var p struct {
		HealthCheckOnIntake bool    `json:"health_check_on_intake"`
		SampleRate          float64 `json:"sample_rate"`
		SampleMin           int     `json:"sample_min"`
		FailEarlyThreshold  float64 `json:"fail_early_threshold"`
		IncompleteAction    string  `json:"incomplete_action"`
		DirectUnpack        bool    `json:"direct_unpack"`
	}
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if p.HealthCheckOnIntake || p.SampleRate != 0.02 || p.SampleMin != 50 || p.FailEarlyThreshold != 0.9 || p.IncompleteAction != "fail" || !p.DirectUnpack {
		t.Fatalf("defaults: %+v", p)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"health_check_on_intake":true,"sample_rate":0.05,"incomplete_action":"pause","direct_unpack":false}`, 200, &p)
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"fail_early_threshold":0.75}`, 200, &p)
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if !p.HealthCheckOnIntake || p.SampleRate != 0.05 || p.FailEarlyThreshold != 0.75 || p.IncompleteAction != "pause" || p.DirectUnpack {
		t.Fatalf("stored: %+v", p)
	}
	for _, body := range []string{`{"sample_rate":0}`, `{"sample_rate":1.5}`, `{"fail_early_threshold":-0.1}`, `{"incomplete_action":"ignore"}`, `{"x":1}`} {
		e.json(t, "PUT", "/api/v1/settings/postprocess", body, 400, nil)
	}
}

// TestDirectUnpackArchivesSetting: direct unpack of 7z and ZIP sets is on until
// it is switched off, is kept by a PUT that leaves it out, and is independent
// of direct_unpack (RAR). Fails if the default is off, a later PUT resets it, or
// it follows direct_unpack.
func TestDirectUnpackArchivesSetting(t *testing.T) {
	e, _, _ := newPanesEnv(t, func(o *Options) { o.DirectUnpackDefault = true })
	var p struct {
		DirectUnpack         bool `json:"direct_unpack"`
		DirectUnpackArchives bool `json:"direct_unpack_archives"`
	}
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if !p.DirectUnpack || !p.DirectUnpackArchives {
		t.Fatalf("defaults: %+v", p)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"direct_unpack_archives":false}`, 200, &p)
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"sample_rate":0.05}`, 200, &p)
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if !p.DirectUnpack || p.DirectUnpackArchives {
		t.Fatalf("archives off, RAR on: %+v", p)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"direct_unpack":false}`, 200, &p)
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if p.DirectUnpack || p.DirectUnpackArchives {
		t.Fatalf("both off: %+v", p)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"direct_unpack_archives":true}`, 200, &p)
	if p.DirectUnpack || !p.DirectUnpackArchives {
		t.Fatalf("archives on again, RAR still off: %+v", p)
	}
}

// TestCleanupSettings: GONZBD-175, GONZBD-177. Renaming obfuscated files is on
// and sample removal off until set, a category's null follows the default,
// and a bad exception list is refused.
// Fails if a default differs, a value is not kept, or a category override is
// lost on a PUT that leaves it out.
func TestCleanupSettings(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	var p struct {
		Deobfuscate   bool   `json:"deobfuscate"`
		SkipExt       string `json:"deobfuscate_skip_ext"`
		RemoveSamples bool   `json:"remove_samples"`
	}
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if !p.Deobfuscate || p.SkipExt != "" || p.RemoveSamples {
		t.Fatalf("defaults: %+v", p)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"deobfuscate":false,"deobfuscate_skip_ext":".iso, avi","remove_samples":true}`, 200, &p)
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"sample_rate":0.05}`, 200, nil)
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if p.Deobfuscate || p.SkipExt != ".iso, avi" || !p.RemoveSamples {
		t.Fatalf("stored: %+v", p)
	}
	for _, body := range []string{`{"deobfuscate_skip_ext":"a/b"}`, `{"deobfuscate_skip_ext":"."}`, `{"deobfuscate":"yes"}`} {
		e.json(t, "PUT", "/api/v1/settings/postprocess", body, 400, nil)
	}

	var c categories.Category
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv","deobfuscate":false,"remove_samples":true}`, 200, &c)
	if c.Deobfuscate == nil || *c.Deobfuscate || c.RemoveSamples == nil || !*c.RemoveSamples {
		t.Fatalf("overrides: %+v", c)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2"}`, 200, &c)
	if c.Deobfuscate == nil || c.RemoveSamples == nil {
		t.Fatalf("a PUT without them reset the overrides: %+v", c)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"deobfuscate":null,"remove_samples":null}`, 200, &c)
	if c.Deobfuscate != nil || c.RemoveSamples != nil {
		t.Fatalf("null must follow the default: %+v", c)
	}
}

// TestIntegrationClientsSeen: GONZBD-137. Calls on the SABnzbd API are
// counted in memory, show at once in the list with name, version and key
// scope, survive a flush and a restart, and the table stays bounded.
// Fails if a call is not listed, the scope or version is wrong, a restart
// forgets a client, or a flood of names grows the list without bound.
func TestIntegrationClientsSeen(t *testing.T) {
	var tr *clients.Tracker
	e, _, _ := newPanesEnv(t, func(o *Options) {})
	tr = clients.New(e.st)
	e.api.clients = tr
	seen := func(ua string, scope string) {
		n, v := sabapi.ClientInfo(ua)
		tr.Seen(n, v, scope)
	}
	type listed struct {
		Clients []struct {
			Name, Version, Scope string
			Calls                int64
			LastSeen             time.Time `json:"last_seen"`
		}
		WindowHours int `json:"window_hours"`
	}
	var l listed
	e.json(t, "GET", "/api/v1/integrations/clients", "", 200, &l)
	if len(l.Clients) != 0 || l.WindowHours != 24 {
		t.Fatalf("empty: %+v", l)
	}
	seen("Sonarr/4.0.9.2244 (ubuntu 22.04)", "main")
	seen("Sonarr/4.0.9.2244 (ubuntu 22.04)", "main")
	seen("Radarr/5.14.0", "nzb")
	seen("", "main")                    // no name: not recorded
	seen("Sonarr/4.0.9.2244", "nobody") // unknown scope: not recorded
	e.json(t, "GET", "/api/v1/integrations/clients", "", 200, &l)
	if len(l.Clients) != 2 {
		t.Fatalf("clients: %+v", l.Clients)
	}
	byName := map[string]int{}
	for i, c := range l.Clients {
		byName[c.Name] = i
	}
	sn, rd := l.Clients[byName["Sonarr"]], l.Clients[byName["Radarr"]]
	if sn.Version != "4.0.9.2244" || sn.Scope != "main" || sn.Calls != 2 || rd.Version != "5.14.0" || rd.Scope != "nzb" || rd.Calls != 1 || sn.LastSeen.IsZero() {
		t.Fatalf("sonarr %+v radarr %+v", sn, rd)
	}

	// Flushed, then a new process: the stored rows are listed and counted on.
	if err := tr.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	tr = clients.New(e.st)
	e.api.clients = tr
	seen("Sonarr/4.1.0.1", "main")
	e.json(t, "GET", "/api/v1/integrations/clients", "", 200, &l)
	if len(l.Clients) != 2 || l.Clients[0].Name != "Sonarr" || l.Clients[0].Calls != 3 || l.Clients[0].Version != "4.1.0.1" {
		t.Fatalf("after restart: %+v", l.Clients)
	}
	// Unwritten calls are not lost by a failed flush, and a flood of names
	// stays bounded in memory and in the table.
	for i := range 300 {
		tr.Seen("bot"+strings.Repeat("x", i%30)+string(rune('a'+i%26)), "", "main")
		if i%100 == 99 {
			if err := tr.Flush(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
	}
	e.json(t, "GET", "/api/v1/integrations/clients", "", 200, &l)
	if len(l.Clients) > 64 {
		t.Fatalf("%d clients listed, the bound is 64", len(l.Clients))
	}
	var rows int
	if err := e.st.Read().QueryRow(`SELECT COUNT(*) FROM sab_clients`).Scan(&rows); err != nil || rows > 64 {
		t.Fatalf("%d stored rows %v", rows, err)
	}
}
