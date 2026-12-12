package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
)

// addEnv is newEnv with categories tv and movies, so guesses have a target.
func addEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, 0)
	cats := categories.NewRepo(e.st)
	for _, n := range []string{"tv", "movies"} {
		if err := cats.Put(context.Background(), categories.Category{Name: n, Dir: n, PostProcess: categories.PPUnpackDelete}); err != nil {
			t.Fatal(err)
		}
	}
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set,
		Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: cats}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

func form(t *testing.T, fields map[string]string, urls []string, files ...[2]string) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	for _, u := range urls {
		_ = mw.WriteField("url", u)
	}
	for _, f := range files {
		w, err := mw.CreateFormFile("nzb", f[0])
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(f[1]))
	}
	_ = mw.Close()
	return &buf, mw.FormDataContentType()
}

type addResp struct {
	Items []struct {
		ID, Name, Category string
		CategoryGuess      string `json:"category_guess"`
	} `json:"items"`
	Jobs []struct{ ID, State string }
}

func TestAddJobOptions(t *testing.T) {
	// Fails if start_paused does not store the job paused, per-file options are applied to the wrong file or ignored,
	// a duplicate is accepted without force_duplicate (or refused with it), or a bad name, category or priority is stored.
	e := addEnv(t)
	ctx := context.Background()
	body, ct := form(t, map[string]string{
		"start_paused": "true",
		"category":     "movies",
		"items":        `[{"category":"tv","priority":2,"name":"Renamed Show"},{"priority":-1}]`,
	}, nil, [2]string{"Some.Show.S01E02.1080p.nzb", nzbWith("a")}, [2]string{"Other.Movie.2024.nzb", nzbWith("b")})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if rec.Code != http.StatusCreated {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var resp addResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Items) != 2 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	if resp.Items[0].CategoryGuess != "tv" || resp.Items[1].CategoryGuess != "" {
		t.Fatalf("guesses: %+v", resp.Items)
	}
	j0, err := e.jobs.Get(ctx, resp.Items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	j1, _ := e.jobs.Get(ctx, resp.Items[1].ID)
	if j0.State != job.Paused || j1.State != job.Paused {
		t.Fatalf("start_paused: %s, %s", j0.State, j1.State)
	}
	if j0.Name != "Renamed Show" || j0.Category != "tv" || j0.Priority != 2 {
		t.Fatalf("item 0: %+v", j0)
	}
	if j1.Name != "Other.Movie.2024" || j1.Category != "movies" || j1.Priority != -1 {
		t.Fatalf("item 1 must keep the shared category and take its own priority: %+v", j1)
	}
	// A paused job resumes into the queue; the history records how it got there.
	if err := e.jobs.Resume(ctx, j0.ID); err != nil {
		t.Fatalf("resume: %v", err)
	}

	// Without force_duplicate a repeat is refused with 409 and a reason; nothing is stored.
	before, _ := e.jobs.Count(ctx, job.ListFilter{})
	body, ct = form(t, nil, nil, [2]string{"again.nzb", nzbWith("a")})
	rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	var eb struct {
		Error, Reason string
		ExistingID    string `json:"existing_id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &eb)
	if rec.Code != http.StatusConflict || eb.Reason != "duplicate" || eb.ExistingID != j0.ID {
		t.Fatalf("duplicate: %d %s", rec.Code, rec.Body)
	}
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != before {
		t.Fatalf("a refused request stored jobs: %d -> %d", before, n)
	}
	// force_duplicate, request-wide or per item, submits it.
	for _, c := range []struct {
		fields map[string]string
	}{{map[string]string{"force_duplicate": "true"}}, {map[string]string{"items": `[{"force_duplicate":true}]`}}} {
		body, ct = form(t, c.fields, nil, [2]string{"again.nzb", nzbWith("a")})
		if rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusCreated {
			t.Fatalf("force %v: %d %s", c.fields, rec.Code, rec.Body)
		}
	}

	// Validation: nothing is stored for any of these.
	before, _ = e.jobs.Count(ctx, job.ListFilter{})
	for name, fields := range map[string]map[string]string{
		"name with a control character": {"name": "bad\x07name"},
		"name too long":                 {"name": strings.Repeat("x", 201)},
		"category with a slash":         {"category": "a/b"},
		"item category with a slash":    {"items": `[{"category":"../x"}]`},
		"priority out of range":         {"priority": "9"},
		"item priority out of range":    {"items": `[{"priority":-2}]`},
		"unknown item key":              {"items": `[{"colour":"red"}]`},
		"items not json":                {"items": `nope`},
		"too many items":                {"items": `[{},{}]`},
		"bad start_paused":              {"start_paused": "maybe"},
	} {
		body, ct = form(t, fields, nil, [2]string{"v.nzb", nzbWith("v" + fmt.Sprint(len(name)))})
		if rec = e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != before {
		t.Fatalf("validation failures stored jobs: %d -> %d", before, n)
	}
}

func TestCheckDuplicates(t *testing.T) {
	// Fails if a repeat is not matched by NZB hash (even renamed), a renamed release is not matched by normalised name,
	// a failed job counts, finished jobs lack their finish time, a bad file fails the whole call or a guess invents a category.
	e := addEnv(t)
	ctx := context.Background()
	submit := func(name, body string) string {
		t.Helper()
		b, ct := form(t, nil, nil, [2]string{name, body})
		rec := e.do(http.MethodPost, "/api/v1/jobs", b, ct)
		var r addResp
		_ = json.Unmarshal(rec.Body.Bytes(), &r)
		if rec.Code != http.StatusCreated || len(r.Items) != 1 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return r.Items[0].ID
	}
	queued := submit("Spring.Blender.Studio.4K.nzb", nzbWith("spring"))
	done := submit("Done.Movie.2023.1080p.nzb", nzbWith("done"))
	for _, st := range []job.State{job.Downloading, job.Verifying, job.Finalizing, job.Completed} {
		if err := e.jobs.Transition(ctx, done, st, ""); err != nil {
			t.Fatal(err)
		}
	}
	failed := submit("Failed.Thing.nzb", nzbWith("failed"))
	if err := e.jobs.Transition(ctx, failed, job.Failed, "x"); err != nil {
		t.Fatal(err)
	}

	body, ct := form(t, nil, []string{"https://idx.example/get/Spring_Blender_Studio-4K.nzb?apikey=SECRET"},
		[2]string{"renamed-copy.nzb", nzbWith("spring")},            // same content, other name
		[2]string{"spring blender studio 4k.nzb", nzbWith("other")}, // same release name, other content
		[2]string{"Done.Movie.2023.1080p.nzb", nzbWith("done")},
		[2]string{"Failed.Thing.nzb", nzbWith("failed")},
		[2]string{"Fresh.Show.S02E05.720p.nzb", nzbWith("fresh")},
		[2]string{"Fresh.Show.S02E05.720p.again.nzb", nzbWith("fresh")},
		[2]string{"broken.nzb", "not an nzb"},
	)
	rec := e.do(http.MethodPost, "/api/v1/jobs/check-duplicates", body, ct)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "SECRET") {
		t.Fatalf("a URL secret leaked: %s", rec.Body)
	}
	var resp struct {
		Items []struct {
			Index         int
			Name, Hash    string
			CategoryGuess string `json:"category_guess"`
			DuplicateOf   *int   `json:"duplicate_of"`
			Error         string
			Matches       []struct {
				By  string
				Job struct {
					ID, State, Where string
					FinishedAt       *string `json:"finished_at"`
				}
			}
		}
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Items) != 8 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	it := resp.Items
	// Files come first, URLs last.
	if len(it[0].Matches) != 1 || it[0].Matches[0].By != "hash" || it[0].Matches[0].Job.ID != queued || it[0].Matches[0].Job.Where != "queue" || it[0].Matches[0].Job.FinishedAt != nil {
		t.Fatalf("hash match of a renamed copy: %+v", it[0])
	}
	if len(it[1].Matches) != 1 || it[1].Matches[0].By != "name" || it[1].Matches[0].Job.ID != queued {
		t.Fatalf("name match: %+v", it[1])
	}
	m := it[2].Matches
	if len(m) != 1 || m[0].By != "hash" || m[0].Job.ID != done || m[0].Job.Where != "history" || m[0].Job.State != "completed" || m[0].Job.FinishedAt == nil {
		t.Fatalf("a completed job reports state, history and finish time: %+v", it[2])
	}
	if len(it[3].Matches) != 0 {
		t.Fatalf("a failed job is not a duplicate: %+v", it[3])
	}
	if len(it[4].Matches) != 0 || it[4].CategoryGuess != "tv" || it[4].Hash == "" {
		t.Fatalf("fresh file: %+v", it[4])
	}
	if it[5].DuplicateOf == nil || *it[5].DuplicateOf != 4 {
		t.Fatalf("a repeat inside the request names the first: %+v", it[5])
	}
	if it[6].Error == "" || it[6].Name != "" {
		t.Fatalf("a broken file reports its own error: %+v", it[6])
	}
	if it[7].Hash != "" || len(it[7].Matches) != 1 || it[7].Matches[0].By != "name" {
		t.Fatalf("a URL is matched by name only: %+v", it[7])
	}
	if it[2].CategoryGuess != "movies" || it[1].CategoryGuess != "movies" {
		t.Fatalf("guesses: %q %q", it[2].CategoryGuess, it[1].CategoryGuess)
	}

	// Nothing to check is a 400; the call stores nothing.
	b, c := form(t, nil, nil)
	if rec = e.do(http.MethodPost, "/api/v1/jobs/check-duplicates", b, c); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty: %d", rec.Code)
	}
	if n, _ := e.jobs.Count(ctx, job.ListFilter{}); n != 3 {
		t.Fatalf("a check stored jobs: %d", n)
	}
}

func TestGuessCategory(t *testing.T) {
	// Fails if a guess names a category that is not configured, or the documented rules change.
	cats := []string{"movies", "tv", "audio", "software", "Sci Fi"}
	for _, c := range []struct {
		name    string
		indexer []string
		want    string
	}{
		{"Show.S01E02.720p", nil, "tv"},
		{"Show.1x05.HDTV", nil, "tv"},
		{"Film.2020.2160p.WEB-DL", nil, "movies"},
		{"Band.Discography.FLAC", nil, "audio"},
		{"Tool.v2.x64.Portable", nil, "software"},
		{"Whatever.2020", []string{"Movies > HD"}, "movies"},
		{"Plain.Name", nil, ""},
		{"Show.S01E02", []string{"Sci-Fi"}, "Sci Fi"},
	} {
		if got := intake.GuessCategory(c.name, c.indexer, cats); got != c.want {
			t.Errorf("%q %v: got %q, want %q", c.name, c.indexer, got, c.want)
		}
	}
	if got := intake.GuessCategory("Show.S01E02", nil, []string{"movies"}); got != "" {
		t.Errorf("tv guess without a tv category: %q", got)
	}
}
