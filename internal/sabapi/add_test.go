package sabapi

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
)

func TestSabAPIAdd(t *testing.T) {
	// Fails if addfile/addurl stop creating a durable job with an nzo_id in
	// SABnzbd format, or drop the category, priority or password parameters.
	h := newHarness(t)
	ctx := context.Background()

	getJob := func(t *testing.T, nzo string) job.Job {
		t.Helper()
		if !nzoRe.MatchString(nzo) {
			t.Fatalf("nzo_id %q is not SABnzbd_nzo_<hex>", nzo)
		}
		j, err := h.jobs.Get(ctx, jobID(nzo))
		if err != nil {
			t.Fatalf("job %s is not stored: %v", nzo, err)
		}
		return j
	}

	tests := []struct {
		name     string
		field    string
		file     string
		q        []string
		wantName string
		wantCat  string
		wantPrio int
		wantPW   string
		wantPoS  job.State
	}{
		// Sonarr/Radarr: file in "name", cat, priority as query parameters.
		{"sonarr shape", "name", "Show.S01E01.nzb", []string{"cat", "tv", "priority", "1"}, "Show.S01E01", "tv", 1, "", job.Queued},
		{"nzbfile field", "nzbfile", "Other.nzb.gz", []string{"cat", "tv"}, "Other", "tv", 0, "", job.Queued},
		{"category default priority", "name", "Movie.nzb", []string{"cat", "movies"}, "Movie", "movies", 2, "", job.Queued},
		{"priority -100 is the category default", "name", "Movie2.nzb", []string{"cat", "movies", "priority", "-100"}, "Movie2", "movies", 2, "", job.Queued},
		{"explicit priority beats category", "name", "Movie3.nzb", []string{"cat", "movies", "priority", "-1"}, "Movie3", "movies", -1, "", job.Queued},
		{"nzbname and password", "name", "x.nzb", []string{"nzbname", "My Release", "password", "hunter2"}, "My Release", "", 0, "hunter2", job.Queued},
		{"password from name", "name", "x.nzb", []string{"nzbname", "Rel{{pw1}}"}, "Rel", "", 0, "pw1", job.Queued},
		{"unknown category falls back", "name", "u.nzb", []string{"cat", "nope"}, "u", "", 0, "", job.Queued},
		{"star is the default", "name", "s.nzb", []string{"cat", "*"}, "s", "", 0, "", job.Queued},
		{"priority -2 adds paused", "name", "p.nzb", []string{"priority", "-2"}, "p", "", -1, "", job.Paused},
	}
	for _, tc := range tests {
		t.Run("addfile/"+tc.name, func(t *testing.T) {
			got := decode[addResp](t, h.upload(tc.field, tc.file, testNZB, vals(tc.q...)))
			if !got.Status || len(got.IDs) != 1 {
				t.Fatalf("response %+v", got)
			}
			j := getJob(t, got.IDs[0])
			if j.Name != tc.wantName || j.Category != tc.wantCat || j.Priority != tc.wantPrio || j.Password != tc.wantPW || j.State != tc.wantPoS {
				t.Fatalf("job = %+v", j)
			}
			if b, err := h.jobs.NZB(ctx, j.ID); err != nil || !bytes.Equal(b, []byte(testNZB)) {
				t.Fatalf("stored NZB differs: %v", err)
			}
		})
	}

	t.Run("addurl", func(t *testing.T) {
		h.fetched["http://indexer.test/get/1"] = []byte(testNZB)
		got := decode[addResp](t, h.call(vals("mode", "addurl", "name", "http://indexer.test/get/1", "cat", "tv", "priority", "2", "nzbname", "From URL", "pp", "3")))
		if !got.Status || len(got.IDs) != 1 {
			t.Fatalf("response %+v", got)
		}
		j := getJob(t, got.IDs[0])
		if j.Name != "From URL" || j.Category != "tv" || j.Priority != 2 || j.State != job.Queued {
			t.Fatalf("job = %+v", j)
		}
		// addid is addurl's alias.
		if a := decode[addResp](t, h.call(vals("mode", "addid", "name", "http://indexer.test/get/1"))); !a.Status {
			t.Fatalf("addid = %+v", a)
		}
	})

	t.Run("default fetch over http", func(t *testing.T) {
		origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Disposition", `attachment; filename="Fetched.Release.nzb"`)
			_, _ = w.Write([]byte(testNZB))
		}))
		defer origin.Close()
		b := &BasicSubmitter{Jobs: h.jobs, Categories: h.cats}
		ids, err := b.Submit(ctx, Submission{URL: origin.URL + "/x"})
		if err != nil || len(ids) != 1 {
			t.Fatalf("Submit = %v, %v", ids, err)
		}
		if j, _ := h.jobs.Get(ctx, ids[0]); j.Name != "Fetched.Release" {
			t.Fatalf("name = %q", j.Name)
		}
		if _, err := b.Submit(ctx, Submission{URL: "file:///etc/passwd"}); err == nil {
			t.Fatal("a file:// URL was fetched")
		}
	})

	t.Run("failures create no job", func(t *testing.T) {
		before, _ := h.jobs.Count(ctx, job.ListFilter{})
		for _, c := range []struct {
			got  []byte
			want string
		}{
			{h.upload("name", "bad.nzb", "this is not xml", vals()), "unsupported NZB"},
			{h.upload("other", "x.nzb", testNZB, vals()), "no file uploaded"},
			{h.call(vals("mode", "addfile")), "no file uploaded"},
			{h.call(vals("mode", "addurl")), "no URL given"},
			{h.call(vals("mode", "addurl", "name", "http://unreachable.test/x")), "cannot fetch NZB"},
		} {
			e := decode[errResp](t, c.got)
			if e.Status != false || !strings.Contains(e.Error, c.want) {
				t.Fatalf("got %s, want error containing %q", c.got, c.want)
			}
		}
		if after, _ := h.jobs.Count(ctx, job.ListFilter{}); after != before {
			t.Fatalf("failed adds created %d jobs", after-before)
		}
	})
}

func TestClientName(t *testing.T) {
	// Fails if the history would show a garbage or unbounded client name
	// instead of the product token of the User-Agent.
	for ua, want := range map[string]string{
		"Sonarr/4.0.9.2244 (ubuntu 22.04)": "Sonarr",
		"Radarr/5.0":                       "Radarr",
		"  Lidarr  ":                       "Lidarr",
		"Mozilla/5.0 (X11)":                "Mozilla",
		"":                                 "",
		"<script>/1":                       "",
		strings.Repeat("a", 60):            strings.Repeat("a", 40),
	} {
		if got := ClientName(ua); got != want {
			t.Errorf("ClientName(%q) = %q, want %q", ua, got, want)
		}
	}
}

// TestAddRecordsTheClientWithTheJob: the User-Agent's product is stored with
// the job in the same write, not by a second call after the add.
// Fails if the add handler stops passing the client to the submitter.
func TestAddRecordsTheClientWithTheJob(t *testing.T) {
	h := newHarness(t)
	got := decode[addResp](t, h.upload("name", "a.nzb", testNZB, vals()))
	if !got.Status || len(got.IDs) != 1 {
		t.Fatalf("response %+v", got)
	}
	var client string
	if err := h.st.Read().QueryRow(`SELECT client FROM job_client WHERE job_id = ?`, jobID(got.IDs[0])).Scan(&client); err != nil || client != "Go-http-client" {
		t.Fatalf("client = %q, %v", client, err)
	}
}
