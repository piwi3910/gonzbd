package api

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
)

// TestPreviewSmartDuplicate covers GONZBD-212.
// Fails if the Add download preview does not name the original of a similar
// release (the same episode or movie in another quality) with the reason, what
// matched and where the original is (queue or history); if an exact match is
// reported as smart as well; if a different episode, or the first PROPER of an
// episode, is reported as a duplicate; or if the action that applies to each
// category (its own, else the global default) is missing from the answer.
func TestPreviewSmartDuplicate(t *testing.T) {
	e := newEnv(t, 0)
	ctx := context.Background()
	cats := categories.NewRepo(e.st)
	for _, c := range []categories.Category{
		{Name: "tv", Dir: "tv", PostProcess: categories.PPUnpackDelete, DuplicateAction: "pause"},
		{Name: "movies", Dir: "movies", PostProcess: categories.PPUnpackDelete},
	} {
		if err := cats.Put(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	e.api = New(Options{
		Jobs: e.jobs, Control: e.ctl, Settings: e.set,
		Intake: intake.New(intake.Options{Jobs: e.jobs, Categories: cats, DuplicateAction: func(context.Context) string { return "backup" }}),
	})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)

	submit := func(name, body string) string {
		t.Helper()
		b, ct := form(t, map[string]string{"category": "tv"}, nil, [2]string{name, body})
		rec := e.do(http.MethodPost, "/api/v1/jobs", b, ct)
		var r addResp
		_ = json.Unmarshal(rec.Body.Bytes(), &r)
		if rec.Code != http.StatusCreated || len(r.Items) != 1 {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
		return r.Items[0].ID
	}
	queued := submit("Some.Show.S02E05.720p.HDTV.nzb", nzbWith("ep5"))
	done := submit("Dune.2021.1080p.BluRay.nzb", nzbWith("dune"))
	for _, st := range []job.State{job.Downloading, job.Verifying, job.Finalizing, job.Completed} {
		if err := e.jobs.Transition(ctx, done, st, ""); err != nil {
			t.Fatal(err)
		}
	}

	body, ct := form(t, nil, nil,
		[2]string{"Some.Show.S02E05.1080p.WEB-DL.nzb", nzbWith("ep5-hd")}, // the same episode, another quality
		[2]string{"Some.Show.S02E06.1080p.WEB-DL.nzb", nzbWith("ep6")},    // another episode
		[2]string{"Some.Show.S02E05.PROPER.1080p.nzb", nzbWith("ep5-p")},  // the first PROPER passes
		[2]string{"Dune.2021.2160p.UHD.nzb", nzbWith("dune-4k")},          // the same movie, finished before
		[2]string{"Some.Show.S02E05.720p.HDTV.nzb", nzbWith("ep5")},       // an exact copy: listed in matches, not as smart
	)
	rec := e.do(http.MethodPost, "/api/v1/jobs/check-duplicates", body, ct)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	type smart struct {
		Reason, Detail string
		Job            struct {
			ID, Name, Where string
			FinishedAt      *string `json:"finished_at"`
		}
	}
	var resp struct {
		Items []struct {
			Matches []struct{ By string }
			Smart   *smart
		}
		DuplicateActions map[string]string `json:"duplicate_actions"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Items) != 5 {
		t.Fatalf("%v %s", err, rec.Body)
	}
	it := resp.Items
	if s := it[0].Smart; s == nil || s.Reason != "smart" || s.Detail != "Some Show S02E05" || s.Job.ID != queued || s.Job.Where != "queue" || len(it[0].Matches) != 0 {
		t.Errorf("the same episode in another quality: %+v", it[0])
	}
	if it[1].Smart != nil {
		t.Errorf("another episode is not a duplicate: %+v", it[1].Smart)
	}
	if it[2].Smart != nil {
		t.Errorf("the first PROPER passes: %+v", it[2].Smart)
	}
	if s := it[3].Smart; s == nil || s.Detail != "Dune (2021)" || s.Job.ID != done || s.Job.Where != "history" || s.Job.FinishedAt == nil {
		t.Errorf("the same movie finished before: %+v", it[3].Smart)
	}
	if len(it[4].Matches) != 1 || it[4].Smart != nil {
		t.Errorf("an exact copy is listed once, as an exact match: %+v", it[4])
	}
	want := map[string]string{"": "backup", "tv": "pause", "movies": "backup"}
	if len(resp.DuplicateActions) != len(want) {
		t.Fatalf("duplicate_actions = %v, want %v", resp.DuplicateActions, want)
	}
	for k, v := range want {
		if resp.DuplicateActions[k] != v {
			t.Errorf("duplicate_actions[%q] = %q, want %q", k, resp.DuplicateActions[k], v)
		}
	}
}
