package api

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	openapi "github.com/piwi3910/gonzo/api"
	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// factsEnv is a queue env with a job of every protocol, queued and in the history.
type factsEnv struct {
	*uploadEnv
	// queued and finished are the ids by protocol name.
	queued, finished map[string]string
}

var queryCount = store.CountQueries()

// newFactsEnv adds n jobs of every protocol to the queue and as many to the history, with the numbers the
// facts show: two servers and 2 of 100 articles missing for Usenet, 4 seeds of 12 peers for a torrent, a
// cached item at Real-Debrid, a Metalink file of two mirrors and a remote source on seedbox.example.net.
func newFactsEnv(t *testing.T, n int) *factsEnv {
	t.Helper()
	u := newUploadEnv(t)
	u.tor.live = &torrentdl.LiveStats{UpRate: 2200, Uploaded: 300, Downloaded: 1000, Peers: 12, Seeds: 4}
	ctx := context.Background()
	acc, err := debrid.NewAccounts(u.st).Create(ctx, debrid.Account{Name: "Main", Service: debrid.RealDebrid, Token: "tok"})
	if err != nil {
		t.Fatal(err)
	}
	rs := remotedl.Source{Name: "Seedbox", Kind: "ftp", Config: remote.Config{Host: "Seedbox.Example.net", Port: 21}, MaxParallel: 2}
	if err := remotedl.NewSources(u.st).Save(ctx, &rs); err != nil {
		t.Fatal(err)
	}
	ml, err := (httpdl.MetalinkFile{Name: "disk.iso", Size: 100, Mirrors: []httpdl.Mirror{
		{URL: "https://m1.example.org/disk.iso", Priority: 1}, {URL: "https://m2.example.org/disk.iso", Priority: 2},
	}}).Source()
	if err != nil {
		t.Fatal(err)
	}
	f := &factsEnv{uploadEnv: u, queued: map[string]string{}, finished: map[string]string{}}
	mk := func(proto, name string, i int) job.NewJob {
		name = fmt.Sprintf("%s.%d", name, i)
		switch proto {
		case "nzb":
			return job.NewJob{Name: name, Bytes: 10_000, NZB: []byte("<nzb/>")}
		case "torrent":
			src := job.TorrentSource{Input: job.TorrentFile, Torrent: []byte("d4:infod4:name1:xee"), InfoHash: name}
			return job.NewJob{Name: name, Bytes: 8_000, Kind: job.KindTorrent, Torrent: &src}
		case "debrid":
			return job.NewJob{Name: name, Bytes: 5_000, Kind: job.KindDebrid, Route: &job.Route{Route: job.RouteDebrid, Cache: "cached", Service: "Real-Debrid"},
				Debrid: &job.DebridSource{AccountID: acc.ID, Input: job.DebridMagnet, Magnet: "magnet:?xt=urn:btih:" + fmt.Sprintf("%040d", i) + name}}
		case "http":
			return job.NewJob{Name: name, Bytes: 100, Kind: job.KindHTTP, HTTP: &job.HTTPSource{URL: "https://m1.example.org/" + name, Metalink: ml.Metalink}}
		default:
			return job.NewJob{Name: name, Bytes: 100, Kind: job.KindRemote, Remote: &job.RemoteSource{SourceID: rs.ID, Path: name}}
		}
	}
	for _, proto := range []string{"nzb", "torrent", "debrid", "http", "remote"} {
		for i := range n {
			js, err := u.jobs.SubmitBatch(ctx, []job.NewJob{mk(proto, "Queued."+proto, i), mk(proto, "Done."+proto, i)})
			if err != nil {
				t.Fatal(err)
			}
			f.queued[proto] = js[0].ID
			f.finished[proto] = js[1].ID
			for _, to := range []job.State{job.Downloading, job.Verifying, job.Finalizing, job.Completed} {
				if err := u.jobs.Transition(ctx, js[1].ID, to, ""); err != nil {
					t.Fatal(err)
				}
			}
			if proto != "nzb" {
				continue
			}
			// The finished Usenet job: two servers delivered bytes, a third answered and delivered none.
			err = u.st.Tx(ctx, func(tx *sql.Tx) error {
				for srv, b := range map[string]int64{"s1": 900, "s2": 100, "s3": 0} {
					if _, err := tx.ExecContext(ctx, `INSERT INTO job_servers(job_id, server_id, bytes, articles, missing, updated_at) VALUES (?, ?, ?, 5, 1, '')`,
						js[1].ID, srv, b); err != nil {
						return err
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			// The queued one downloads: two servers fetched, 2 of the 100 articles resolved are missing.
			if err := u.jobs.Transition(ctx, js[0].ID, job.Downloading, ""); err != nil {
				t.Fatal(err)
			}
			u.qs.Tee(nil).Publish("job", js[0].ID, engine.Progress{JobID: js[0].ID, BytesDone: 100, BytesTotal: 10_000, Speed: 10, Stage: "download",
				ServerBytes: map[string]int64{"s1": 80, "s2": 20}, Health: engine.ProgressHealth{OK: 98, Missing: 2}})
		}
	}
	return f
}

// page is a queue or history page with its rows as raw JSON objects, in order.
func (f *factsEnv) page(t *testing.T, target string) []map[string]any {
	t.Helper()
	var body struct {
		Jobs []map[string]any `json:"jobs"`
	}
	f.json(t, "GET", target, "", 200, &body)
	return body.Jobs
}

// factsOf returns the facts of a row as {code: params}, failing when the row has no facts array.
func factsOf(t *testing.T, row map[string]any) map[string]map[string]any {
	t.Helper()
	raw, ok := row["facts"].([]any)
	if !ok {
		t.Fatalf("row %v has no facts array: %v", row["name"], row["facts"])
	}
	out := map[string]map[string]any{}
	for _, x := range raw {
		fm := x.(map[string]any)
		out[fm["code"].(string)] = fm["params"].(map[string]any)
	}
	return out
}

// TestRowFactsPerProtocol fails if a queue or history row lacks the facts of its protocol, carries those of
// another, or gives them other params: Usenet servers and article health, torrent seeds and peers, debrid
// service and cache, web file mirrors, remote file host.
func TestRowFactsPerProtocol(t *testing.T) {
	f := newFactsEnv(t, 1)
	want := map[string]map[string]map[string]any{
		"nzb":     {"servers": {"count": 2.0}, "articles_ok_percent": {"percent": 98.0}},
		"torrent": {"seeds": {"count": 4.0}, "peers": {"count": 12.0}},
		"debrid":  {"service": {"service": "realdebrid"}, "cached": {"cached": "cached"}},
		"http":    {"mirrors": {"count": 2.0}},
		"remote":  {"host": {"host": "seedbox.example.net"}},
	}
	rows := f.page(t, "/api/v1/queue")
	byID := map[string]map[string]any{}
	for _, r := range rows {
		byID[r["id"].(string)] = r
	}
	for proto, w := range want {
		row := byID[f.queued[proto]]
		if row == nil {
			t.Fatalf("no queue row for %s", proto)
		}
		if got := factsOf(t, row); fmt.Sprint(got) != fmt.Sprint(w) {
			t.Errorf("queue %s facts = %v, want %v", proto, got, w)
		}
	}
	// History rows keep what a finished job still knows: servers that delivered (the third did not), the
	// debrid service and cache, mirrors, host; no live swarm and no article health.
	hist := map[string]map[string]map[string]any{
		"nzb":     {"servers": {"count": 2.0}},
		"torrent": {},
		"debrid":  want["debrid"],
		"http":    want["http"],
		"remote":  want["remote"],
	}
	byID = map[string]map[string]any{}
	for _, r := range f.page(t, "/api/v1/history") {
		byID[r["id"].(string)] = r
	}
	for proto, w := range hist {
		row := byID[f.finished[proto]]
		if row == nil {
			t.Fatalf("no history row for %s", proto)
		}
		if got := factsOf(t, row); fmt.Sprint(got) != fmt.Sprint(w) {
			t.Errorf("history %s facts = %v, want %v", proto, got, w)
		}
	}
	// A row with nothing to say has an empty array, never null; so has a plain web address.
	plain, err := f.jobs.SubmitBatch(context.Background(), []job.NewJob{{Name: "plain", Bytes: 5, Kind: job.KindHTTP, HTTP: &job.HTTPSource{URL: "https://files.example.org/plain.bin"}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range f.page(t, "/api/v1/queue?q=plain") {
		if r["id"] == plain[0].ID {
			if x, ok := r["facts"].([]any); !ok || len(x) != 0 {
				t.Errorf("plain web file facts = %#v, want []", r["facts"])
			}
		}
	}
}

// factValue is the allowed shape of a param value: a number, a flag, or an identifier (a code, a service id,
// a host name), which has no space and so cannot be a sentence.
var factValue = regexp.MustCompile(`^[a-z0-9][a-z0-9._:\[\]-]*$`)

// checkFacts returns what is wrong with the facts of a row: a code the API does not list, params it does not
// list for it, or a value that is text.
func checkFacts(row map[string]any) []string {
	var bad []string
	raw, ok := row["facts"].([]any)
	if !ok {
		return []string{fmt.Sprintf("row %v has no facts array", row["name"])}
	}
	for _, x := range raw {
		fm, _ := x.(map[string]any)
		code, _ := fm["code"].(string)
		var names []string
		known := false
		for _, c := range rowFactCodes {
			if c.Code == code {
				names, known = c.Params, true
			}
		}
		if !known {
			bad = append(bad, "unknown code "+code)
			continue
		}
		params, _ := fm["params"].(map[string]any)
		if len(params) != len(names) {
			bad = append(bad, fmt.Sprintf("%s has params %v, want %v", code, params, names))
		}
		for k, v := range params {
			if !slices.Contains(names, k) {
				bad = append(bad, fmt.Sprintf("%s has the unlisted param %s", code, k))
			}
			switch v := v.(type) {
			case float64, bool:
			case string:
				if !factValue.MatchString(v) {
					bad = append(bad, fmt.Sprintf("%s.%s = %q is not an identifier", code, k, v))
				}
			default:
				bad = append(bad, fmt.Sprintf("%s.%s = %v is not a number, flag or identifier", code, k, v))
			}
		}
		if len(fm) != 2 {
			bad = append(bad, fmt.Sprintf("fact %v has keys besides code and params", fm))
		}
	}
	return bad
}

// TestRowFactsAreCodesOnly fails if a fact of a queue or history row of any protocol holds a value that is
// not a number, a flag or an identifier (a free-text English sentence), carries a code or param the API does
// not list, or adds another key to the fact.
func TestRowFactsAreCodesOnly(t *testing.T) {
	f := newFactsEnv(t, 1)
	n := 0
	for _, target := range []string{"/api/v1/queue", "/api/v1/history"} {
		for _, row := range f.page(t, target) {
			n++
			if bad := checkFacts(row); len(bad) > 0 {
				t.Errorf("%s row %v: %v", target, row["name"], bad)
			}
		}
	}
	if n < 10 {
		t.Fatalf("walked %d rows, want a row of every protocol in the queue and the history", n)
	}
	// The walker does catch a sentence, an unknown code and a stray param.
	sentence := map[string]any{"name": "x", "facts": []any{map[string]any{"code": "servers", "params": map[string]any{"count": "4 servers"}}}}
	if len(checkFacts(sentence)) == 0 {
		t.Error("a sentence in a param passed the check")
	}
	stray := map[string]any{"name": "x", "facts": []any{map[string]any{"code": "nope", "params": map[string]any{}}}}
	if len(checkFacts(stray)) == 0 {
		t.Error("an unknown code passed the check")
	}
}

// TestRowFactsNoExtraQueries fails if listing the queue or the history reads the database more often for
// more rows: the facts come from what the page holds, plus one query per protocol for the page.
func TestRowFactsNoExtraQueries(t *testing.T) {
	reads := func(f *factsEnv, target string) int64 {
		f.page(t, target) // warm: pooled connections, lazily built state
		before := queryCount()
		f.page(t, target)
		return queryCount() - before
	}
	small, large := newFactsEnv(t, 1), newFactsEnv(t, 6)
	// A torrent row reads its seeding record, one read each (GONZBD-309): not what the facts add, so the
	// queue is read without torrents.
	for _, target := range []string{"/api/v1/queue?kind=nzb,http,remote,debrid", "/api/v1/history"} {
		a, b := reads(small, target), reads(large, target)
		if a == 0 {
			t.Fatalf("%s: counted no queries; counting is off", target)
		}
		if a != b {
			t.Errorf("%s reads %d times for 5 rows and %d for 30: the reads grow with the rows", target, a, b)
		}
	}
}

// TestOpenAPIFactCodesListed fails if a fact code or param the API sends is missing from the OpenAPI document
// or the API reference, or either lists one the API does not send.
func TestOpenAPIFactCodesListed(t *testing.T) {
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Params     map[string][]string `yaml:"x-fact-params"`
				Properties struct {
					Code struct {
						Enum []string `yaml:"enum"`
					} `yaml:"code"`
				} `yaml:"properties"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(openapi.Spec, &doc); err != nil {
		t.Fatal(err)
	}
	rf, ok := doc.Components.Schemas["RowFact"]
	if !ok {
		t.Fatal("api/openapi.yaml has no RowFact schema")
	}
	api, err := os.ReadFile(filepath.Join("..", "..", "docs", "api.md"))
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, c := range rowFactCodes {
		codes = append(codes, c.Code)
		if !slices.Contains(rf.Properties.Code.Enum, c.Code) {
			t.Errorf("fact code %s is not in the RowFact enum of api/openapi.yaml", c.Code)
		}
		if got := rf.Params[c.Code]; !slices.Equal(got, c.Params) {
			t.Errorf("x-fact-params of %s = %v in api/openapi.yaml, the API sends %v", c.Code, got, c.Params)
		}
		for _, p := range c.Params {
			if !regexp.MustCompile("\\| `"+c.Code+"`\\s*\\|").Match(api) || !strings.Contains(string(api), "`"+p+"`") {
				t.Errorf("docs/api.md does not list the fact %s with its param %s", c.Code, p)
			}
		}
	}
	for _, c := range rf.Properties.Code.Enum {
		if !slices.Contains(codes, c) {
			t.Errorf("api/openapi.yaml lists the fact code %s, which the API does not send", c)
		}
	}
	for c := range rf.Params {
		if !slices.Contains(codes, c) {
			t.Errorf("x-fact-params lists %s, which the API does not send", c)
		}
	}
}

// TestRowFactsCachedUsesTheAPIWords fails if the debrid cached fact says anything but the cache words the
// rest of the API uses (cached, not_cached, unknown), or sends one when no check was made.
func TestRowFactsCachedUsesTheAPIWords(t *testing.T) {
	for cache, want := range map[string]string{"cached": "cached", "not_cached": "not_cached", "unknown": "unknown", "": ""} {
		var got string
		for _, f := range webFacts(job.KindDebrid, job.RowSource{Service: "torbox", Cache: cache}) {
			if f.Code == factCached {
				got, _ = f.Params[paramCachedFlag].(string)
			}
		}
		if got != want {
			t.Errorf("cache %q gives the fact %q, want %q", cache, got, want)
		}
	}
}
