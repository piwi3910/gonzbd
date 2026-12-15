package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
)

// TestAddLinkListAPI covers GONZBD-254: POST /api/v1/jobs/links answers per
// line, applies the shared options and the category's duplicate action, and
// refuses a list that is empty, too long or has bad options before any fetch.
// Fails if: a line is missing from the answer or has the wrong status, the
// answer has no reason for a skipped line, the shared category, priority and
// paused choice are not applied, a duplicate is added under refuse, the text
// form (blank and # lines, CRLF) numbers lines wrongly, more than the limit is
// accepted, or a secret of a link is echoed.
func TestAddLinkListAPI(t *testing.T) {
	ctx := context.Background()
	var hitCount atomic.Int32
	nzbSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitCount.Add(1)
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(nzbWith(strings.Trim(r.URL.Path, "/") + "@x"))) //nolint:gosec // a test server answering an NZB built from the test's own path
	}))
	defer nzbSrv.Close()
	hits := func() int32 { return hitCount.Load() }

	e := newEnv(t, 0)
	cats := categories.NewRepo(e.st)
	for _, c := range []categories.Category{
		{Name: "tv", Dir: "tv", PostProcess: categories.PPUnpackDelete},
		{Name: "movies", Dir: "movies", PostProcess: categories.PPUnpackDelete, DuplicateAction: "pause"},
	} {
		if err := cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set,
		Intake: intake.New(intake.Options{
			Jobs: e.jobs, Categories: cats,
			AllowPrivate: func(context.Context) bool { return true },
		}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)

	type item struct {
		Line                                    int
		URL, Status, ID, Name, Category, Reason string
		ExistingID                              string `json:"existing_id"`
		DuplicateAction                         string `json:"duplicate_action"`
	}
	type answer struct {
		Items                                        []item
		Added, Duplicates, Invalid, Unsupported, Max int
		IDs                                          []string
	}
	post := func(body string, want int) (answer, string) {
		t.Helper()
		rec := e.do(http.MethodPost, "/api/v1/jobs/links", strings.NewReader(body), "application/json")
		if rec.Code != want {
			t.Fatalf("%d, want %d: %s", rec.Code, want, rec.Body)
		}
		var a answer
		if want == http.StatusOK {
			if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
				t.Fatal(err)
			}
		}
		return a, rec.Body.String()
	}
	link := func(p string) string { return nzbSrv.URL + "/" + p }

	// The text form: CRLF, blank lines, a comment, a byte order mark; line numbers are the text's own.
	text := "\ufeff# my season\r\n" + link("ep1.nzb?apikey=SUPERSECRETKEY") + "\r\n\r\n" + link("ep2.nzb") + "\r\n" +
		"magnet:?xt=urn:btih:abc\r\n" + link("ep1.nzb?apikey=SUPERSECRETKEY") + "\r\n" + link("missing") + "\r\nftp://x/y.nzb\r\n"
	body, _ := json.Marshal(map[string]any{"text": text, "category": "tv", "priority": 2, "start_paused": true})
	got, raw := post(string(body), http.StatusOK)
	if len(got.Items) != 6 || got.Max != 100 {
		t.Fatalf("%s", raw)
	}
	wantStatus := []string{"added", "added", "unsupported", "duplicate", "invalid", "invalid"}
	wantLine := []int{2, 4, 5, 6, 7, 8}
	for i, it := range got.Items {
		if it.Status != wantStatus[i] || it.Line != wantLine[i] {
			t.Errorf("item %d: %+v, want %s on line %d", i, it, wantStatus[i], wantLine[i])
		}
		if it.Status != "added" && it.Reason == "" {
			t.Errorf("item %d has no reason: %+v", i, it)
		}
	}
	if got.Added != 2 || got.Duplicates != 1 || got.Unsupported != 1 || got.Invalid != 2 || len(got.IDs) != 2 {
		t.Errorf("counts: %s", raw)
	}
	if got.Items[2].Reason != "not supported yet" {
		t.Errorf("magnet reason %q", got.Items[2].Reason)
	}
	if strings.Contains(raw, "SUPERSECRETKEY") {
		t.Errorf("a secret is echoed: %s", raw)
	}
	for _, it := range got.Items[:2] {
		j, err := e.jobs.Get(ctx, it.ID)
		if err != nil || j.Category != "tv" || j.Priority != 2 || j.State != job.Paused {
			t.Errorf("job %s: %+v %v", it.ID, j, err)
		}
	}
	if hits() != 3 { // ep1, ep2, missing: the repeated line and the others are not fetched
		t.Errorf("%d fetches, want 3", hits())
	}

	ep2ID := got.Items[1].ID
	// The array form; a copy of an existing job under a category whose action is pause is held, not refused.
	got, raw = post(`{"links":["`+link("ep2.nzb?x=1")+`"],"category":"movies"}`, http.StatusOK)
	it := got.Items[0]
	if it.Status != "duplicate" || it.Line != 1 || it.DuplicateAction != "pause" || it.ExistingID != ep2ID || it.ID == "" {
		t.Errorf("duplicate under pause: %s", raw)
	}
	// Refused under the default action: no job, the original named.
	got, raw = post(`{"links":["`+link("ep1.nzb?again=1")+`"],"category":"tv"}`, http.StatusOK)
	it = got.Items[0]
	if it.Status != "duplicate" || it.DuplicateAction != "refuse" || it.ID != "" || it.ExistingID == "" || got.Added != 0 {
		t.Errorf("refused duplicate: %s", raw)
	}
	// allow_duplicate adds it.
	got, raw = post(`{"links":["`+link("ep1.nzb?again=2")+`"],"allow_duplicate":true}`, http.StatusOK)
	if got.Items[0].Status != "added" {
		t.Errorf("allow_duplicate: %s", raw)
	}

	// Refusals before any fetch.
	before := hits()
	many := make([]string, 101)
	for i := range many {
		many[i] = link(fmt.Sprintf("n%d.nzb", i))
	}
	manyBody, _ := json.Marshal(map[string]any{"links": many})
	for name, body := range map[string]string{
		"nothing":          `{}`,
		"only blanks":      `{"links":["", "  "],"text":"\n# c\n"}`,
		"too many":         string(manyBody),
		"bad priority":     `{"links":["http://x/a.nzb"],"priority":9}`,
		"bad post_process": `{"links":["http://x/a.nzb"],"post_process":4}`,
		"bad category":     `{"links":["http://x/a.nzb"],"category":"a/b"}`,
		"unknown field":    `{"links":["http://x/a.nzb"],"colour":"red"}`,
		"not json":         `http://x/a.nzb`,
		"bad output_dir":   `{"links":["http://x/a.nzb"],"output_dir":"../../etc"}`,
	} {
		rec := e.do(http.MethodPost, "/api/v1/jobs/links", strings.NewReader(body), "application/json")
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if hits() != before {
		t.Errorf("a refused list fetched %d links", hits()-before)
	}
	// A list of exactly the limit is taken.
	manyBody, _ = json.Marshal(map[string]any{"links": many[:100], "start_paused": true})
	got, raw = post(string(manyBody), http.StatusOK)
	if got.Added != 100 {
		t.Errorf("100 links: added %d: %s", got.Added, raw)
	}
}
