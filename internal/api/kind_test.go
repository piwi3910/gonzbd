package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

// TestJobDTOReportsSourceKind fails if the queue, the history, a job's detail or the answer of an
// add leaves out the source kind (GONZBD-223), or reports a kind other than the one recorded.
func TestJobDTOReportsSourceKind(t *testing.T) {
	e := addEnv(t)
	ctx := context.Background()
	var ids []string
	for _, k := range job.AllKinds {
		j, err := e.jobs.Create(ctx, job.NewJob{Name: "kind-" + string(k), Kind: k, Bytes: 10})
		if err != nil {
			t.Fatal(err)
		}
		if err := e.jobs.Transition(ctx, j.ID, job.Queued, ""); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, j.ID)
	}
	kindOf := func(raw json.RawMessage) string {
		var d struct {
			Name       string `json:"name"`
			SourceKind string `json:"source_kind"`
		}
		if err := json.Unmarshal(raw, &d); err != nil {
			t.Fatal(err)
		}
		return strings.TrimPrefix(d.Name, "kind-") + "=" + d.SourceKind
	}

	var q struct {
		Jobs []json.RawMessage `json:"jobs"`
	}
	e.json(t, http.MethodGet, "/api/v1/queue", "", http.StatusOK, &q)
	if len(q.Jobs) != len(job.AllKinds) {
		t.Fatalf("queue has %d jobs: %s", len(q.Jobs), e.do(http.MethodGet, "/api/v1/queue", nil, "").Body)
	}
	for _, raw := range q.Jobs {
		if got := kindOf(raw); got[:strings.Index(got, "=")] != got[strings.Index(got, "=")+1:] {
			t.Errorf("queue shows %s", got)
		}
	}

	for i, k := range job.AllKinds {
		var d struct {
			Job json.RawMessage `json:"job"`
		}
		e.json(t, http.MethodGet, "/api/v1/jobs/"+ids[i], "", http.StatusOK, &d)
		if got := kindOf(d.Job); got != string(k)+"="+string(k) {
			t.Errorf("detail of a %s job shows %s", k, got)
		}
		for _, to := range []job.State{job.Downloading, job.Finalizing, job.Completed} {
			if err := e.jobs.Transition(ctx, ids[i], to, ""); err != nil {
				t.Fatal(err)
			}
		}
	}
	var h struct {
		Jobs []json.RawMessage `json:"jobs"`
	}
	e.json(t, http.MethodGet, "/api/v1/history", "", http.StatusOK, &h)
	if len(h.Jobs) != len(job.AllKinds) {
		t.Fatalf("history has %d jobs: %s", len(h.Jobs), e.do(http.MethodGet, "/api/v1/history", nil, "").Body)
	}
	for _, raw := range h.Jobs {
		if got := kindOf(raw); got[:strings.Index(got, "=")] != got[strings.Index(got, "=")+1:] {
			t.Errorf("history shows %s", got)
		}
	}

	// An add answers with the kind of the new job: today only an NZB can be added.
	body, ct := form(t, nil, nil, [2]string{"New.Show.S01E01.nzb", nzbWith("kind")})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	var add struct {
		Jobs []struct {
			SourceKind string `json:"source_kind"`
		} `json:"jobs"`
	}
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &add) != nil || len(add.Jobs) != 1 || add.Jobs[0].SourceKind != "nzb" {
		t.Errorf("add answered %d %s", rec.Code, rec.Body)
	}
}

// TestAddRejectsKindsWithoutDownloader fails if a magnet link or a .torrent file is accepted as a job
// (it could never run), is treated as an NZB, or is refused without saying that the kind is not
// supported yet; or if an NZB URL, which stays the NZB-URL path, is refused.
func TestAddRejectsKindsWithoutDownloader(t *testing.T) {
	e := addEnv(t)
	ctx := context.Background()
	torrent := "d8:announce20:http://tracker.test/a4:infod6:lengthi3e4:name1:xee"

	refused := []struct {
		name  string
		urls  []string
		files [][2]string
	}{
		{"magnet", []string{"magnet:?xt=urn:btih:c12fe1c06bba254a9dc9f519b335aa7c1367a88a&dn=x"}, nil},
		{"torrent URL", []string{"https://tracker.test/files/show.torrent?passkey=secret"}, nil},
		{"torrent file", nil, [][2]string{{"show.torrent", torrent}}},
		{"torrent file renamed", nil, [][2]string{{"show.nzb", torrent}}},
	}
	for _, c := range refused {
		body, ct := form(t, nil, c.urls, c.files...)
		rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
		var eb errorBody
		if rec.Code != http.StatusUnprocessableEntity || json.Unmarshal(rec.Body.Bytes(), &eb) != nil {
			t.Errorf("%s: %d %s, want 422", c.name, rec.Code, rec.Body)
			continue
		}
		if eb.Reason != "kind_not_supported" || !strings.Contains(eb.Error, "not supported yet") || !strings.Contains(eb.Detail, "torrent") {
			t.Errorf("%s: error body %+v does not say the torrent kind is not supported yet", c.name, eb)
		}
		if strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%s: the answer repeats the URL's secret: %s", c.name, rec.Body)
		}
	}
	if js, err := e.jobs.List(ctx, job.ListFilter{}); err != nil || len(js) != 0 {
		t.Errorf("%d jobs were recorded by refused submissions (%v)", len(js), err)
	}

	// One refused item refuses the request, and no job of it is stored.
	body, ct := form(t, nil, []string{"magnet:?xt=urn:btih:abc"}, [2]string{"ok.nzb", nzbWith("fine")})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("mixed request: %d %s", rec.Code, rec.Body)
	}
	if js, _ := e.jobs.List(ctx, job.ListFilter{}); len(js) != 0 {
		t.Errorf("the NZB of a refused request was stored: %d jobs", len(js))
	}

	// An NZB upload still works, and an NZB URL is still the NZB-URL path (the job records the fetch).
	body, ct = form(t, nil, nil, [2]string{"ok.nzb", nzbWith("fine")})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusCreated {
		t.Errorf("NZB upload: %d %s", rec.Code, rec.Body)
	}
	body, ct = form(t, nil, []string{"https://indexer.test/getnzb/abc"})
	if rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct); rec.Code != http.StatusCreated {
		t.Errorf("NZB URL: %d %s", rec.Code, rec.Body)
	}
}
