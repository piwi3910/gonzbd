package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
)

// kindJobs records one job of every kind, "q-<kind>" in the queue and "h-<kind>" finished.
func kindJobs(t *testing.T, e *env) {
	t.Helper()
	ctx := context.Background()
	for _, k := range job.AllKinds {
		for _, p := range []string{"q-", "h-"} {
			j, err := e.jobs.Create(ctx, job.NewJob{Name: p + string(k), Kind: k, Bytes: 10})
			if err != nil {
				t.Fatal(err)
			}
			steps := []job.State{job.Queued}
			if p == "h-" {
				steps = append(steps, job.Downloading, job.Finalizing, job.Completed)
			}
			for _, to := range steps {
				if err := e.jobs.Transition(ctx, j.ID, to, ""); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

type kindPage struct {
	Total int `json:"total"`
	Jobs  []struct {
		Name       string `json:"name"`
		SourceKind string `json:"source_kind"`
	} `json:"jobs"`
	Kinds []string `json:"kinds"`
}

func (p kindPage) names() []string {
	var out []string
	for _, j := range p.Jobs {
		out = append(out, j.Name)
	}
	slices.Sort(out)
	return out
}

// TestQueueKindFilter fails if GET /api/v1/queue ignores kind, does not take it repeatedly or as a
// list, lets a kind that does not exist through, or counts the jobs of the other kinds in the total
// (GONZBD-275).
func TestQueueKindFilter(t *testing.T) {
	e := addEnv(t)
	kindJobs(t, e)
	get := func(q string, want int) kindPage {
		t.Helper()
		var p kindPage
		e.json(t, http.MethodGet, "/api/v1/queue"+q, "", want, &p)
		return p
	}
	if p := get("", 200); p.Total != len(job.AllKinds) {
		t.Fatalf("no filter: total %d, want %d", p.Total, len(job.AllKinds))
	}
	p := get("?kind=torrent", 200)
	if got := p.names(); !slices.Equal(got, []string{"q-torrent"}) || p.Total != 1 {
		t.Errorf("kind=torrent: %v (total %d)", got, p.Total)
	}
	for _, q := range []string{"?kind=torrent&kind=http", "?kind=torrent,http", "?kind=http&kind=torrent&kind=http"} {
		if got := get(q, 200).names(); !slices.Equal(got, []string{"q-http", "q-torrent"}) {
			t.Errorf("%s: %v", q, got)
		}
	}
	if got := get("?kind=debrid&state=paused", 200).names(); len(got) != 0 {
		t.Errorf("a kind and a state that do not meet gave %v", got)
	}
	if got := get("?kind=remote&q=q-", 200).names(); !slices.Equal(got, []string{"q-remote"}) {
		t.Errorf("kind with a search: %v", got)
	}
	// The protocols on offer: the five have jobs here.
	if want := []string{"nzb", "http", "remote", "debrid", "torrent"}; !slices.Equal(get("", 200).Kinds, want) {
		t.Errorf("kinds = %v, want %v", get("", 200).Kinds, want)
	}
	for _, bad := range []string{"?kind=usenet", "?kind=torrent&kind=nope", "?kind=NZB"} {
		var eb errorBody
		e.json(t, http.MethodGet, "/api/v1/queue"+bad, "", http.StatusBadRequest, &eb)
		if !strings.Contains(eb.Detail, "torrent") {
			t.Errorf("%s: the 400 does not list the kinds: %+v", bad, eb)
		}
	}
}

// TestHistoryKindFilter fails if GET /api/v1/history, its summary or the removal by filter ignores
// kind, or a kind that does not exist is accepted (GONZBD-275).
func TestHistoryKindFilter(t *testing.T) {
	e := addEnv(t)
	kindJobs(t, e)
	get := func(q string) kindPage {
		t.Helper()
		var p kindPage
		e.json(t, http.MethodGet, "/api/v1/history"+q, "", 200, &p)
		return p
	}
	if p := get(""); p.Total != len(job.AllKinds) {
		t.Fatalf("no filter: total %d", p.Total)
	}
	p := get("?kind=debrid")
	if got := p.names(); !slices.Equal(got, []string{"h-debrid"}) || p.Total != 1 {
		t.Errorf("kind=debrid: %v (total %d)", got, p.Total)
	}
	for _, q := range []string{"?kind=nzb&kind=remote", "?kind=remote,nzb"} {
		if got := get(q).names(); !slices.Equal(got, []string{"h-nzb", "h-remote"}) {
			t.Errorf("%s: %v", q, got)
		}
	}
	if want := []string{"nzb", "http", "remote", "debrid", "torrent"}; !slices.Equal(get("").Kinds, want) {
		t.Errorf("kinds = %v, want %v", get("").Kinds, want)
	}
	for _, bad := range []string{"?kind=usenet", "?kind=nzb&kind=nope"} {
		e.json(t, http.MethodGet, "/api/v1/history"+bad, "", http.StatusBadRequest, nil)
		e.json(t, http.MethodGet, "/api/v1/history/summary"+bad, "", http.StatusBadRequest, nil)
	}
	var s struct {
		Completed int `json:"completed"`
	}
	e.json(t, http.MethodGet, "/api/v1/history/summary?kind=torrent&kind=http", "", 200, &s)
	if s.Completed != 2 {
		t.Errorf("summary of two kinds counts %d completed, want 2", s.Completed)
	}
	// Removing by filter with a kind removes only the jobs of that kind.
	var d struct {
		Deleted int `json:"deleted"`
	}
	e.json(t, http.MethodDelete, "/api/v1/history", `{"filter":{"outcome":"completed","kind":["http"]}}`, 200, &d)
	if d.Deleted != 1 {
		t.Errorf("deleted %d, want 1", d.Deleted)
	}
	if p := get(""); p.Total != len(job.AllKinds)-1 || slices.Contains(p.names(), "h-http") {
		t.Errorf("after the removal: %v", p.names())
	}
}

// TestProtocolChoices fails if the protocols on offer list a kind that has no job and is not set up
// or leave Usenet out.
func TestProtocolChoices(t *testing.T) {
	e := addEnv(t)
	ctx := context.Background()
	if _, err := e.jobs.Create(ctx, job.NewJob{Name: "only", Kind: job.KindHTTP, Bytes: 1}); err != nil {
		t.Fatal(err)
	}
	var p kindPage
	e.json(t, http.MethodGet, "/api/v1/queue", "", 200, &p)
	if want := []string{"nzb", "http"}; !slices.Equal(p.Kinds, want) {
		t.Errorf("kinds = %v, want %v: Usenet is always there, the rest only with a job or a setup", p.Kinds, want)
	}
}

// TestProtocolChoicesIncludeWhatIsSetUp fails if a debrid account does not add Debrid to the
// protocols on offer before it has a job.
func TestProtocolChoicesIncludeWhatIsSetUp(t *testing.T) {
	e, _ := debridEnv(t)
	var p kindPage
	e.json(t, http.MethodGet, "/api/v1/queue", "", 200, &p)
	if want := []string{"nzb"}; !slices.Equal(p.Kinds, want) {
		t.Fatalf("kinds = %v, want %v", p.Kinds, want)
	}
	e.createAccount(t, "main")
	e.json(t, http.MethodGet, "/api/v1/history", "", 200, &p)
	if want := []string{"nzb", "debrid"}; !slices.Equal(p.Kinds, want) {
		t.Errorf("kinds = %v, want %v", p.Kinds, want)
	}
}
