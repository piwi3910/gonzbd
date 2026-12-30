package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/clients"
	"github.com/piwi3910/gonzo/internal/prefs"
	"github.com/piwi3910/gonzo/internal/search"
	"github.com/piwi3910/gonzo/internal/servers"
)

// TestPreferencesRoundTrip: GONZBD-140. Defaults come back before anything
// is saved; a partial PUT keeps the other fields; the dashboard cards keep
// their order, width and visibility; bad values are refused with their field;
// and with a user resolver each user has their own document while a user
// without one reads the global row.
// Fails if a field is dropped or reset on save, the card order is lost, an
// unknown card or width is accepted, or users share one document once the
// resolver is set.
func TestPreferencesRoundTrip(t *testing.T) {
	var user string
	e, _, _ := newPanesEnv(t, func(o *Options) { o.PrefsUser = func(*http.Request) string { return user } })

	var p prefs.Prefs
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if p.Theme != "system" || p.TimeRange != "1h" || len(p.Dashboard.Cards) != prefs.DefaultCardCount || p.Dashboard.Cards[3].ID != "throughput" || p.Dashboard.Cards[3].Width != "m" {
		t.Fatalf("defaults = %+v", p)
	}

	// Global row (no resolver answer yet).
	e.json(t, "PUT", "/api/v1/me/preferences",
		`{"theme":"light","density":"compact","time_range":"6h",
		  "dashboard":{"cards":[{"id":"queue","width":"l","hidden":false},{"id":"speed","width":"m","hidden":true},{"id":"bottleneck","width":"s","hidden":false}]}}`, 200, &p)
	e.json(t, "PUT", "/api/v1/me/preferences", `{"theme":"dark"}`, 200, &p)
	var got prefs.Prefs
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &got)
	if got.Theme != "dark" || got.Density != "compact" || got.TimeRange != "6h" {
		t.Fatalf("a partial PUT must keep the other fields: %+v", got)
	}
	want := []prefs.Card{{ID: "queue", Width: "l"}, {ID: "speed", Width: "m", Hidden: true}, {ID: "bottleneck", Width: "s"}}
	// The cards of each protocol (GONZBD-281) are placed like any other.
	for _, id := range []string{"downloads", "protocol-volume", "server-volume", "torrent-peers", "torrent-upload", "torrent-ratio", "torrent-seeding", "debrid-conversions", "debrid-usage", "web-transfers", "web-sources"} {
		e.json(t, "PUT", "/api/v1/me/preferences", `{"dashboard":{"cards":[{"id":"`+id+`","width":"s","hidden":false}]}}`, 200, nil)
	}
	e.json(t, "PUT", "/api/v1/me/preferences",
		`{"dashboard":{"cards":[{"id":"queue","width":"l","hidden":false},{"id":"speed","width":"m","hidden":true},{"id":"bottleneck","width":"s","hidden":false}]}}`, 200, nil)
	if fmt.Sprint(got.Dashboard.Cards) != fmt.Sprint(want) {
		t.Fatalf("cards = %+v, want %+v (order, width, hidden)", got.Dashboard.Cards, want)
	}

	for _, body := range []string{
		`{"theme":"purple"}`, `{"density":"huge"}`, `{"time_range":"2d"}`,
		`{"quiet_hours":{"enabled":true,"start":"22:00","end":"06:00"}}`,
		`{"dashboard":{"cards":[{"id":"nope","width":"s"}]}}`,
		`{"dashboard":{"cards":[{"id":"queue","width":"xl"}]}}`,
		`{"dashboard":{"cards":[{"id":"queue","width":"s"},{"id":"queue","width":"m"}]}}`,
		`{"bogus":1}`,
	} {
		e.json(t, "PUT", "/api/v1/me/preferences", body, 400, nil)
	}
	var eb struct{ Field string }
	e.json(t, "PUT", "/api/v1/me/preferences", `{"theme":"purple"}`, 400, &eb)
	if eb.Field != "theme" {
		t.Fatalf("field = %q", eb.Field)
	}

	// Per user: alice reads the global row until she saves, bob is separate.
	user = "alice"
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &got)
	if got.Theme != "dark" {
		t.Fatalf("a user without a row reads the global one: %+v", got)
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"theme":"light"}`, 200, &got)
	user = "bob"
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &got)
	if got.Theme != "dark" {
		t.Fatalf("bob must not see alice's choice: %+v", got)
	}
	user = "alice"
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &got)
	if got.Theme != "light" || got.TimeRange != "6h" {
		t.Fatalf("alice = %+v", got)
	}
	user = ""
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &got)
	if got.Theme != "dark" {
		t.Fatalf("the global row changed: %+v", got)
	}
}

// TestSpeedUnitsStoredAsBytes: GONZBD-194. The speed unit is an interface
// preference: it defaults to bits on a new installation (existing ones keep
// bytes through migration 0360), only accepts bytes or bits, and setting it
// to bits changes no API value, so a limit is still stored and returned in
// bytes per second.
// Fails if the preference rescales bandwidth_limit, is lost on save, or
// accepts another unit.
func TestSpeedUnitsStoredAsBytes(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	var p prefs.Prefs
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if p.SpeedUnits != "bits" {
		t.Fatalf("default speed units on a new installation = %q, want bits", p.SpeedUnits)
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"speed_units":"bytes"}`, 200, &p)
	if p.SpeedUnits != "bytes" {
		t.Fatalf("speed units = %q after the PUT of bytes", p.SpeedUnits)
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"speed_units":"bits"}`, 200, &p)
	if p.SpeedUnits != "bits" {
		t.Fatalf("speed units = %q after the PUT", p.SpeedUnits)
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"speed_units":"nibbles"}`, 400, nil)

	var s struct {
		B int64 `json:"bandwidth_limit"`
	}
	// 100 Mbit/s is 12,500,000 bytes per second; the API only knows bytes.
	e.json(t, "PUT", "/api/v1/status", `{"bandwidth_limit":12500000}`, 200, &s)
	if s.B != 12500000 || len(e.ctl.limits) != 1 || e.ctl.limits[0] != 12500000 {
		t.Fatalf("limit = %d, controller %v: bits mode must not rescale it", s.B, e.ctl.limits)
	}
	e.json(t, "GET", "/api/v1/status", "", 200, &s)
	if s.B != 12500000 {
		t.Fatalf("persisted limit = %d", s.B)
	}
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if p.SpeedUnits != "bits" {
		t.Fatalf("the choice was lost: %q", p.SpeedUnits)
	}
}

// TestLanguagePreference: GONZBD-192. The language of the interface is a
// preference: it defaults to "auto", takes a language tag and only that, and
// is kept per user.
// Fails if the default is not auto, a tag is refused, a value that is no
// tag is accepted, or the choice is lost on the next read.
func TestLanguagePreference(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	var p prefs.Prefs
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if p.Language != "auto" {
		t.Fatalf("default language = %q, want auto", p.Language)
	}
	for _, ok := range []string{"nl", "pt-BR", "auto"} {
		e.json(t, "PUT", "/api/v1/me/preferences", `{"language":"`+ok+`"}`, 200, &p)
		if p.Language != ok {
			t.Fatalf("language = %q after PUT %q", p.Language, ok)
		}
	}
	for _, bad := range []string{"", "Dutch", "nl_NL", "<b>"} {
		e.json(t, "PUT", "/api/v1/me/preferences", `{"language":"`+bad+`"}`, 400, nil)
	}
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if p.Language != "auto" {
		t.Fatalf("a refused value changed the language to %q", p.Language)
	}
}

// TestSetupStateResumes: GONZBD-140. The state lists the steps in wizard
// order and Current is the first one not done, so a wizard left half way
// resumes there: a tested server, the two storage folders checked through
// the existing endpoint, a category and a SABnzbd API client each move it on.
// Skipping a step passes it; dismissing hides the wizard; a used install
// (a job exists) never shows it.
// Fails if Current does not advance with the evidence, a step is done without
// it, or Show ignores dismissal or use.
func TestSetupStateResumes(t *testing.T) {
	tracker := (*clients.Tracker)(nil)
	e, inc, comp := newPanesEnv(t, func(o *Options) {
		tracker = clients.New(o.Store)
		o.Clients = tracker
	})
	type state struct {
		Steps []struct {
			ID            string
			Done, Skipped bool
			Detail        string
		}
		Current                   string
		Complete, Dismissed, Show bool
	}
	get := func() state {
		t.Helper()
		var s state
		e.json(t, "GET", "/api/v1/setup/state", "", 200, &s)
		return s
	}
	doneIDs := func(s state) string {
		var ids []string
		for _, x := range s.Steps {
			if x.Done {
				ids = append(ids, x.ID)
			}
		}
		return strings.Join(ids, ",")
	}

	s := get()
	if len(s.Steps) != 5 || s.Steps[0].ID != "account" || s.Current != "account" || !s.Show || doneIDs(s) != "" {
		t.Fatalf("fresh install: %+v", s)
	}
	e.exec(t, `INSERT INTO users(id, username, password_hash, role, created_at, updated_at) VALUES (1, 'admin', 'x', 'admin', 'now', 'now')`)
	if s = get(); s.Current != "protocols" || doneIDs(s) != "account" {
		t.Fatalf("after the admin: %+v", s)
	}
	e.json(t, "PUT", "/api/v1/setup/state", `{"protocols":["nzb"]}`, 200, &s)
	if s.Current != "server" || doneIDs(s) != "account,protocols" || len(s.Steps) != 6 {
		t.Fatalf("after choosing Usenet: %+v", s)
	}

	// A server that was added but not tested does not count.
	if _, err := servers.NewRepo(e.st).Create(context.Background(), servers.Server{Name: "Alpha", Host: "news.example", Port: 563, TLS: true, MaxConns: 10, Enabled: true, Role: servers.RolePrimary}); err != nil {
		t.Fatal(err)
	}
	if s = get(); s.Current != "server" || !strings.Contains(s.Steps[2].Detail, "not tested") {
		t.Fatalf("added, not tested: %+v", s)
	}
	NoteServerTested(context.Background(), e.set, false)
	if s = get(); s.Current != "server" {
		t.Fatalf("a failed test must not count: %+v", s)
	}
	NoteServerTested(context.Background(), e.set, true)
	if s = get(); s.Current != "storage" || doneIDs(s) != "account,protocols,server" {
		t.Fatalf("after the server test: %+v", s)
	}

	// Storage: both configured folders must pass the existing check.
	e.json(t, "POST", "/api/v1/storage/check", `{"path":`+jsonStr(inc)+`}`, 200, nil)
	e.json(t, "POST", "/api/v1/storage/check", `{"path":`+jsonStr(filepath.Join(inc, "elsewhere"))+`}`, 200, nil)
	if s = get(); s.Current != "storage" || !strings.Contains(s.Steps[3].Detail, "complete") {
		t.Fatalf("one folder checked: %+v", s)
	}
	e.json(t, "POST", "/api/v1/storage/check", `{"path":`+jsonStr(comp)+`}`, 200, nil)
	if s = get(); s.Current != "categories" {
		t.Fatalf("after storage: %+v", s)
	}

	// Categories: one exists; apps: the SABnzbd API was called with the main key.
	if err := categories.NewRepo(e.st).Put(context.Background(), categories.Category{Name: "movies", Dir: "movies"}); err != nil {
		t.Fatal(err)
	}
	if s = get(); s.Current != "apps" {
		t.Fatalf("after categories: %+v", s)
	}
	tracker.Seen("Sonarr", "4.0", "nzb") // the NZB-only key is not a connection
	if err := tracker.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s = get(); s.Current != "apps" {
		t.Fatalf("an nzb-scope client must not count: %+v", s)
	}
	tracker.Seen("Sonarr", "4.0", "main")
	if err := tracker.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s = get(); s.Current != "" || !s.Complete || s.Show || doneIDs(s) != "account,protocols,server,storage,categories,apps" {
		t.Fatalf("all done: %+v", s)
	}

	// Skipped steps pass; dismissal and use hide the wizard.
	e.exec(t, `DELETE FROM categories`)
	e.json(t, "PUT", "/api/v1/setup/state", `{"skipped":["categories"]}`, 200, &s)
	if !s.Complete || !s.Steps[4].Skipped || s.Steps[4].Done {
		t.Fatalf("skipped: %+v", s)
	}
	e.json(t, "PUT", "/api/v1/setup/state", `{"skipped":["bogus"]}`, 400, nil)
	e.json(t, "PUT", "/api/v1/setup/state", `{"skipped":[]}`, 200, &s)
	if !s.Show || s.Current != "categories" {
		t.Fatalf("un-skipped: %+v", s)
	}
	e.json(t, "PUT", "/api/v1/setup/state", `{"dismissed":true}`, 200, &s)
	if s.Show || !s.Dismissed || s.Current != "categories" {
		t.Fatalf("dismissed: %+v", s)
	}
	e.json(t, "PUT", "/api/v1/setup/state", `{"dismissed":false}`, 200, &s)
	e.seed(t, seedJob{id: "j1", name: "First.Job", state: "queued", updated: time.Now()})
	if s = get(); s.Show {
		t.Fatalf("an install with jobs is in use: %+v", s)
	}
}

// A setup that chose only BitTorrent (or only debrid) is never asked for a Usenet server: it
// finishes with no server, and finished it is not shown again.
func TestSetupWithoutUsenetCompletes(t *testing.T) {
	e, inc, comp := newPanesEnv(t, nil)
	type state struct {
		Steps []struct {
			ID            string
			Done, Skipped bool
		}
		Current                   string
		Complete, Dismissed, Show bool
		Protocols                 []string
	}
	get := func() state {
		t.Helper()
		var s state
		e.json(t, "GET", "/api/v1/setup/state", "", 200, &s)
		return s
	}
	ids := func(s state) string {
		var out []string
		for _, x := range s.Steps {
			out = append(out, x.ID)
		}
		return strings.Join(out, ",")
	}
	e.exec(t, `INSERT INTO users(id, username, password_hash, role, created_at, updated_at) VALUES (1, 'admin', 'x', 'admin', 'now', 'now')`)
	if s := get(); len(s.Protocols) != 0 {
		t.Fatalf("protocols before the choice = %v, want none (and not null)", s.Protocols)
	}
	for _, bad := range []string{`{"protocols":[]}`, `{"protocols":["gopher"]}`, `{"confirmed":["server"]}`, `{"confirmed":["bogus"]}`} {
		e.json(t, "PUT", "/api/v1/setup/state", bad, 400, nil)
	}

	var s state
	e.json(t, "PUT", "/api/v1/setup/state", `{"protocols":["torrent"]}`, 200, &s)
	if got := ids(s); got != "account,protocols,torrent,storage,categories,apps" {
		t.Fatalf("steps of a BitTorrent-only setup = %s: there must be no server step", got)
	}
	if s.Current != "torrent" || strings.Join(s.Protocols, ",") != "torrent" {
		t.Fatalf("after choosing BitTorrent: %+v", s)
	}
	// Direct is a valid choice with nothing added: the user confirms it.
	e.json(t, "PUT", "/api/v1/setup/state", `{"confirmed":["torrent"]}`, 200, &s)
	if s.Current != "storage" {
		t.Fatalf("after confirming BitTorrent: %+v", s)
	}
	e.json(t, "POST", "/api/v1/storage/check", `{"path":`+jsonStr(inc)+`}`, 200, nil)
	e.json(t, "POST", "/api/v1/storage/check", `{"path":`+jsonStr(comp)+`}`, 200, nil)
	e.json(t, "PUT", "/api/v1/setup/state", `{"skipped":["categories","apps"]}`, 200, &s)
	if !s.Complete || s.Current != "" {
		t.Fatalf("a BitTorrent-only setup must be able to finish: %+v", s)
	}
	e.json(t, "PUT", "/api/v1/setup/state", `{"dismissed":true}`, 200, &s)
	if s.Show || !s.Dismissed || !s.Complete {
		t.Fatalf("a finished BitTorrent-only setup must not be shown again: %+v", s)
	}

	// Debrid: the account is the data, no confirmation needed.
	e.json(t, "PUT", "/api/v1/setup/state", `{"skipped":[],"dismissed":false}`, 200, &s)
	e.exec(t, `DELETE FROM settings WHERE key = 'setup.confirmed'`)
	e.json(t, "PUT", "/api/v1/setup/state", `{"protocols":["debrid","http"]}`, 200, &s)
	if got := ids(s); got != "account,protocols,debrid,web,storage,categories,apps" || s.Current != "debrid" {
		t.Fatalf("debrid and web steps = %s, current %s", got, s.Current)
	}
	e.exec(t, `INSERT INTO http_sites(host, updated_at) VALUES ('example.com', 'now')`)
	s = get()
	if s.Current != "debrid" || !s.Steps[3].Done || s.Steps[2].Done {
		t.Fatalf("a site completes the web step and not the debrid one: %+v", s)
	}
}

func jsonStr(s string) string { return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"` }

// searchEnv is an API with a fake server list and a mix of jobs.
func searchEnv(t *testing.T) *env {
	t.Helper()
	e, _, _ := newPanesEnv(t, func(o *Options) {
		o.ServerSource = &fakeServers{snaps: []servers.Snapshot{
			{ID: "s1", Name: "Alpha EU", Enabled: true},
			{ID: "s2", Name: "Charlie block", Enabled: false, Fallback: true},
		}}
	})
	return e
}

type hit struct {
	Kind, ID, Title, Hint, Href string
	Score                       float64
}

func (e *env) search(t *testing.T, q string) []hit {
	t.Helper()
	var r struct{ Results []hit }
	e.json(t, "GET", "/api/v1/search?q="+url.QueryEscape(q), "", 200, &r)
	return r.Results
}

func titles(hs []hit) string {
	var out []string
	for _, h := range hs {
		out = append(out, h.Kind+":"+h.Title)
	}
	return strings.Join(out, " | ")
}

// TestSearchRanked: GONZBD-140. One list ranks queue jobs, history, servers,
// settings panes and actions: an exact or prefix match outranks a word or
// substring match, a title match outranks a keyword match, jobs are split
// into queue and history by state, a name that merely contains the query is
// found, LIKE wildcards in the query are literal, and the list is bounded.
// Fails if the order of the matches changes, a kind is missing, a wildcard
// matches everything, or a result list is unbounded.
func TestSearchRanked(t *testing.T) {
	e := searchEnv(t)
	now := time.Now()
	e.seed(t,
		seedJob{id: "a", name: "Pause.Menu.Sounds.Pack", state: "queued", bytes: 2_500_000_000, updated: now},
		seedJob{id: "b", name: "Podcast.Archive.2026.W49", state: "paused", bytes: 2_300_000_000, updated: now},
		seedJob{id: "c", name: "Ubuntu.24.04.Desktop.amd64", state: "downloading", bytes: 6_100_000_000, updated: now},
		seedJob{id: "d", name: "Old.Show.S01E01.pause", state: "completed", bytes: 900_000_000, updated: now.Add(-time.Hour)},
		seedJob{id: "e", name: "100%_Real.Thing", state: "failed", updated: now},
		seedJob{id: "f", name: "Some.Other.Thing", state: "cancelled", updated: now},
	)

	got := e.search(t, "pause")
	if len(got) < 5 {
		t.Fatalf("pause: %s", titles(got))
	}
	// Actions "Pause all downloads" (prefix, 1) first, then the queue job
	// that starts with it; the history job that only contains the word comes
	// after the prefix matches.
	if got[0].Kind != "action" || !strings.HasPrefix(got[0].Title, "Pause") {
		t.Fatalf("pause: first = %s", titles(got))
	}
	idx := func(kind, title string) int {
		for i, h := range got {
			if h.Kind == kind && h.Title == title {
				return i
			}
		}
		return -1
	}
	q, h := idx("job", "Pause.Menu.Sounds.Pack"), idx("history", "Old.Show.S01E01.pause")
	if q < 0 || h < 0 || q > h {
		t.Fatalf("a queue job starting with the query must precede a history job containing it: %s", titles(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i].Score < got[i-1].Score {
			t.Fatalf("scores must not decrease: %s", titles(got))
		}
	}
	if got[q].Href != "#/job/a" || !strings.HasPrefix(got[q].Hint, "Queued") {
		t.Fatalf("job hit = %+v", got[q])
	}

	// Settings panes and servers, title before keywords.
	got = e.search(t, "path")
	if len(got) == 0 || got[0].Kind != "setting" || got[0].Title != "Path mapping" || got[0].Hint != "API access" || got[0].Href != "#/settings/integrations/path-mapping" {
		t.Fatalf("path: %s", titles(got))
	}
	got = e.search(t, "alpha")
	if len(got) != 1 || got[0].Kind != "server" || got[0].Href != "#/servers" {
		t.Fatalf("alpha: %s", titles(got))
	}
	if got = e.search(t, "charlie"); len(got) != 1 || !strings.Contains(got[0].Hint, "Fallback") || !strings.Contains(got[0].Hint, "disabled") {
		t.Fatalf("charlie: %+v", got)
	}
	// Contains, not just prefix: the word inside the name.
	if got = e.search(t, "amd64"); len(got) != 1 || got[0].Kind != "job" || got[0].Title != "Ubuntu.24.04.Desktop.amd64" {
		t.Fatalf("amd64: %s", titles(got))
	}
	// Several words in order, separators ignored.
	if got = e.search(t, "ubuntu 24"); len(got) == 0 || got[0].ID != "job:c" {
		t.Fatalf("ubuntu 24: %s", titles(got))
	}
	// Case-insensitive prefix through the index.
	if got = e.search(t, "PODCAST"); len(got) == 0 || got[0].ID != "job:b" {
		t.Fatalf("PODCAST: %s", titles(got))
	}
	// Wildcards are literal.
	if got = e.search(t, "%"); len(got) != 1 || got[0].ID != "job:e" {
		t.Fatalf("%%: %s", titles(got))
	}
	if got = e.search(t, "_"); len(got) != 0 {
		t.Fatalf("a query of separators is empty: %s", titles(got))
	}
	// Empty and bad input.
	if got = e.search(t, "   "); len(got) != 0 {
		t.Fatalf("empty query: %s", titles(got))
	}
	e.json(t, "GET", "/api/v1/search?q=a&limit=0", "", 400, nil)
	e.json(t, "GET", "/api/v1/search?q=a&limit=51", "", 400, nil)

	// Bounded: many matching jobs, but never more than PerKind per kind and
	// limit overall.
	var many []seedJob
	for i := 0; i < 200; i++ {
		many = append(many, seedJob{id: fmt.Sprintf("m%03d", i), name: fmt.Sprintf("Bulk.Item.%03d", i), state: "completed", updated: now.Add(-time.Duration(i) * time.Second)})
	}
	e.seed(t, many...)
	got = e.search(t, "bulk")
	if len(got) != search.PerKind {
		t.Fatalf("bulk: %d results, want %d", len(got), search.PerKind)
	}
	var lim struct{ Results []hit }
	e.json(t, "GET", "/api/v1/search?q=a&limit=3", "", 200, &lim)
	if len(lim.Results) != 3 {
		t.Fatalf("limit: %d", len(lim.Results))
	}
}

// The top bar shows CPU and memory unless the user turned it off; a patch
// without the field keeps the stored value.
func TestShowResourcesPreference(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	var p prefs.Prefs
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if !p.ShowResources {
		t.Fatal("show_resources must default to true")
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"show_resources":false}`, 200, &p)
	if p.ShowResources {
		t.Fatal("show_resources = true after turning it off")
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"density":"compact"}`, 200, &p)
	if p.ShowResources {
		t.Fatal("a patch without show_resources must keep the stored value")
	}
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if p.ShowResources {
		t.Fatal("show_resources not persisted")
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"show_resources":true}`, 200, &p)
	if !p.ShowResources {
		t.Fatal("show_resources not turned back on")
	}
}

// The add dialog shows the files of a torrent unless the user turned that off; a patch without the field
// keeps the stored value (GONZBD-250).
func TestShowTorrentFilesPreference(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	var p prefs.Prefs
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if !p.ShowTorrentFiles {
		t.Fatal("show_torrent_files must default to true")
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"show_torrent_files":false}`, 200, &p)
	if p.ShowTorrentFiles {
		t.Fatal("show_torrent_files = true after turning it off")
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"density":"compact"}`, 200, &p)
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if p.ShowTorrentFiles {
		t.Fatal("show_torrent_files not persisted")
	}
	e.json(t, "PUT", "/api/v1/me/preferences", `{"show_torrent_files":true}`, 200, &p)
	if !p.ShowTorrentFiles {
		t.Fatal("show_torrent_files not turned back on")
	}
}

// TestPrefsPeersMapCard: GONZBD-335. The card id peers-map is accepted by /me/preferences in the cards and in a
// layout of a size class, kept with its width, and is not in the default layout (off until the user adds it).
// Fails if the id is refused, its width is lost, or the default layout holds it.
func TestPrefsPeersMapCard(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	var p prefs.Prefs
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	for _, c := range p.Dashboard.Cards {
		if c.ID == "peers-map" {
			t.Fatalf("peers-map is in the default layout: %+v", p.Dashboard.Cards)
		}
	}
	e.json(t, "PUT", "/api/v1/me/preferences",
		`{"dashboard":{"layouts":{"wide":[{"id":"peers-map","width":"m","hidden":false}]},"cards":[{"id":"peers-map","width":"l","hidden":false}]}}`, 200, &p)
	if len(p.Dashboard.Cards) != 1 || p.Dashboard.Cards[0].ID != "peers-map" || p.Dashboard.Cards[0].Width != "l" ||
		p.Dashboard.Layouts["wide"][0].ID != "peers-map" {
		t.Fatalf("the card was not kept: %+v", p.Dashboard)
	}
	e.json(t, "GET", "/api/v1/me/preferences", "", 200, &p)
	if len(p.Dashboard.Cards) != 1 || p.Dashboard.Cards[0].ID != "peers-map" {
		t.Fatalf("the card was not stored: %+v", p.Dashboard)
	}
}
