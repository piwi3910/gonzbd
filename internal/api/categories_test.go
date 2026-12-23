package api

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/intake"
	"github.com/piwi3910/gonzbd/internal/job"
)

// newCategoryEnv is newEnv with a real intake service that knows categories.
func newCategoryEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv(t, 0)
	complete := filepath.Join(t.TempDir(), "complete")
	svc := intake.New(intake.Options{Jobs: e.jobs, Categories: categories.NewRepo(e.st), CompleteDir: complete})
	t.Cleanup(svc.Wait)
	e.api = New(Options{Jobs: e.jobs, Control: e.ctl, Settings: e.set, Intake: svc})
	e.mux = http.NewServeMux()
	e.api.Routes(e.mux)
	return e
}

func nzbWith(id string) string {
	return strings.Replace(sampleNZB, "m1@example.com", id, 1)
}

// TestCategoriesAPI: GET, PUT and validation of the category routes.
// Fails if: a category does not round-trip, the default is missing from the
// list, or a destination outside the complete directory is accepted.
func TestCategoriesAPI(t *testing.T) {
	e := newCategoryEnv(t)
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"TV","priority":1,"post_process":2}`, 200, nil)
	var list struct{ Categories []categories.Category }
	e.json(t, "GET", "/api/v1/categories", "", 200, &list)
	if len(list.Categories) != 2 || list.Categories[0].Name != categories.Default || list.Categories[1].Name != "tv" || list.Categories[1].Dir != "TV" || list.Categories[1].Priority != 1 || list.Categories[1].PostProcess != 2 {
		t.Fatalf("%+v", list.Categories)
	}
	var one categories.Category
	e.json(t, "GET", "/api/v1/categories/TV", "", 200, &one) // case-insensitive
	if one.Name != "tv" {
		t.Fatalf("%+v", one)
	}
	e.json(t, "GET", "/api/v1/categories/nope", "", 404, nil)
	for _, body := range []string{`{"dir":"../escape"}`, `{"dir":"/etc"}`, `{"dir":"a/../../b"}`, `{"post_process":9}`, `{"priority":7}`, `{"bogus":1}`} {
		e.json(t, "PUT", "/api/v1/categories/bad", body, 400, nil)
	}
}

// TestCategoryDeleteInUse covers GONZBD-70.2.
// Fails if: a category used by queued or active jobs is deleted without a
// reassignment, the jobs are not moved to the new category (with its options)
// when reassigning, or the default category can be deleted.
func TestCategoryDeleteInUse(t *testing.T) {
	ctx := context.Background()
	e := newCategoryEnv(t)
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"TV","priority":1}`, 200, nil)
	e.json(t, "PUT", "/api/v1/categories/anime", `{"dir":"Anime","post_process":1}`, 200, nil)

	body, ct := upload(t, map[string]string{"category": "tv"}, [2]string{"s.nzb", sampleNZB})
	var resp submitResp
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.IDs) != 1 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	id := resp.IDs[0]
	if j, _ := e.jobs.Get(ctx, id); j.Priority != 1 || j.OutputDir != "TV" || j.PostProcess != 3 {
		t.Fatalf("the job did not record the category: %+v", j)
	}

	e.json(t, "DELETE", "/api/v1/categories/tv", "", 409, nil)
	e.json(t, "GET", "/api/v1/categories/tv", "", 200, nil) // still there
	e.json(t, "DELETE", "/api/v1/categories/tv?reassign=ghost", "", 400, nil)
	e.json(t, "DELETE", "/api/v1/categories/tv?reassign=tv", "", 400, nil)
	e.json(t, "DELETE", "/api/v1/categories/*", "", 400, nil)
	e.json(t, "GET", "/api/v1/categories/tv", "", 200, nil)

	var del struct {
		Deleted    string
		Reassigned int
	}
	e.json(t, "DELETE", "/api/v1/categories/tv?reassign=anime", "", 200, &del)
	if del.Reassigned != 1 || del.Deleted != "tv" {
		t.Fatalf("%+v", del)
	}
	e.json(t, "GET", "/api/v1/categories/tv", "", 404, nil)
	if j, _ := e.jobs.Get(ctx, id); j.Category != "anime" || j.OutputDir != "Anime" || j.PostProcess != 1 {
		t.Fatalf("the job was not moved to the new category: %+v", j)
	}

	// A finished job does not keep its category alive.
	e.json(t, "DELETE", "/api/v1/categories/anime", "", 409, nil)
	e.json(t, "POST", "/api/v1/jobs/"+id+"/cancel", "", 200, nil)
	e.json(t, "DELETE", "/api/v1/categories/anime", "", 200, nil)
	e.json(t, "DELETE", "/api/v1/categories/anime", "", 404, nil)
}

// TestSubmitDuplicateAPI covers GONZBD-74.1 through the native API.
// Fails if: a second upload of the same NZB is accepted without
// allow_duplicate, the 409 does not carry the existing job's id, or the
// override is ignored.
func TestSubmitDuplicateAPI(t *testing.T) {
	e := newCategoryEnv(t)
	post := func(fields map[string]string, name string) *http.Response {
		body, ct := upload(t, fields, [2]string{name, nzbWith("dup@example.com")})
		return e.do(http.MethodPost, "/api/v1/jobs", body, ct).Result()
	}
	r1 := post(map[string]string{"allow_duplicate": "false"}, "a.nzb")
	var first submitResp
	_ = json.NewDecoder(r1.Body).Decode(&first)
	if r1.StatusCode != http.StatusCreated {
		t.Fatalf("first: %d", r1.StatusCode)
	}
	r2 := post(map[string]string{"allow_duplicate": "false"}, "renamed.nzb")
	var conflict struct {
		Error      string `json:"error"`
		ExistingID string `json:"existing_id"`
	}
	_ = json.NewDecoder(r2.Body).Decode(&conflict)
	if r2.StatusCode != http.StatusConflict || conflict.ExistingID != first.IDs[0] {
		t.Fatalf("second: %d %+v, want 409 naming %s", r2.StatusCode, conflict, first.IDs[0])
	}
	if r3 := post(map[string]string{"allow_duplicate": "true"}, "a.nzb"); r3.StatusCode != http.StatusCreated {
		t.Fatalf("override: %d", r3.StatusCode)
	}
	if n, _ := e.jobs.Count(context.Background(), job.ListFilter{}); n != 2 {
		t.Fatalf("%d jobs", n)
	}
}

// TestSubmitURLAPI: a "url" field creates a job in fetching_nzb first.
// Fails if: a URL submission is rejected up front instead of becoming a job,
// or an unsupported scheme does not end in a failed job with a reason.
func TestSubmitURLAPI(t *testing.T) {
	e := newCategoryEnv(t)
	body, ct := upload(t, map[string]string{"url": "gopher://example.com/x.nzb?apikey=SECRETVALUE"})
	rec := e.do(http.MethodPost, "/api/v1/jobs", body, ct)
	var resp submitResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || rec.Code != http.StatusCreated || len(resp.IDs) != 1 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "SECRETVALUE") {
		t.Fatalf("secret in the response: %s", rec.Body)
	}
	for range 500 {
		j, err := e.jobs.Get(context.Background(), resp.IDs[0])
		if err != nil {
			t.Fatal(err)
		}
		if j.State == job.Failed {
			if !strings.Contains(j.Explanation, "scheme") || strings.Contains(j.Source+j.Explanation, "SECRETVALUE") {
				t.Fatalf("source %q, explanation %q", j.Source, j.Explanation)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the job did not fail")
}
