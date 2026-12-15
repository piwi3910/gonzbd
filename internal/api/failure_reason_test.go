package api

import (
	"sort"
	"strings"
	"testing"
	"time"

	openapi "github.com/piwi3910/gonzbd/api"
	"github.com/piwi3910/gonzbd/internal/job"
	"gopkg.in/yaml.v3"
)

// TestFailureReasonInAPI fails when a failed job stops carrying its precise
// reason (code, params, text) in the job and in the history, keeps the old
// explanation and coarse code, or a job that did not fail grows a failure.
func TestFailureReasonInAPI(t *testing.T) {
	e := newEnv(t, 0)
	e.seed(t,
		seedJob{id: "a", name: "Alpha", state: "failed", updated: day.Add(time.Hour), trans: []tr{
			{"queued", "downloading", day, ""},
			{"downloading", "failed", day.Add(time.Minute), "12 of 100 articles missing on all servers"}}},
		seedJob{id: "b", name: "Bravo", state: "failed", updated: day.Add(2 * time.Hour), trans: []tr{
			{"queued", "downloading", day, ""},
			{"downloading", "extracting", day.Add(time.Minute), ""},
			{"extracting", "failed", day.Add(2 * time.Minute), "extract failed: the archive needs a password"}}},
		seedJob{id: "c", name: "Charlie", state: "completed", updated: day.Add(3 * time.Hour), trans: done(day, 60, 20, false)},
	)
	e.exec(t, `UPDATE jobs SET failure_code = 'articles_missing', reason_code = 'download.articles_missing',
	  reason_params = '{"missing":12,"total":100}' WHERE id = 'a'`)
	e.exec(t, `UPDATE jobs SET explanation = '12 of 100 articles missing on all servers' WHERE id = 'a'`)
	e.exec(t, `UPDATE jobs SET failure_code = 'password_required', reason_code = 'unpack.password_missing' WHERE id = 'b'`)

	type reason struct {
		Code   string
		Params map[string]any
		Text   string
	}
	var one struct {
		Job struct {
			Explanation string
			Failure     *reason
		}
	}
	e.json(t, "GET", "/api/v1/jobs/a", "", 200, &one)
	f := one.Job.Failure
	if f == nil || f.Code != "download.articles_missing" || f.Params["missing"] != float64(12) ||
		f.Text != "12 of 100 articles are missing on every server and no recovery data covers them" {
		t.Errorf("job failure = %+v", f)
	}
	if one.Job.Explanation != "12 of 100 articles missing on all servers" {
		t.Errorf("the explanation changed: %q", one.Job.Explanation)
	}
	var done1 struct{ Job struct{ Failure *reason } }
	e.json(t, "GET", "/api/v1/jobs/c", "", 200, &done1)
	if done1.Job.Failure != nil {
		t.Errorf("a completed job has a failure: %+v", done1.Job.Failure)
	}

	var page struct {
		Jobs []struct {
			ID      string
			Failure *struct {
				Code   string
				Reason string
				Detail *reason
			}
		}
	}
	e.json(t, "GET", "/api/v1/history", "", 200, &page)
	got := map[string]string{}
	for _, j := range page.Jobs {
		if j.Failure == nil {
			continue
		}
		if j.Failure.Detail == nil {
			t.Fatalf("history job %s has no failure detail", j.ID)
		}
		got[j.ID] = j.Failure.Code + "/" + j.Failure.Detail.Code
	}
	if got["a"] != "articles_missing/download.articles_missing" || got["b"] != "password_required/unpack.password_missing" {
		t.Errorf("history failures = %v", got)
	}
}

// TestOpenAPIFailureReasonCodes fails when the reason codes the document lists
// and the closed set in the code differ: a client generated from the document
// would not know a code, or would expect one that is never sent.
func TestOpenAPIFailureReasonCodes(t *testing.T) {
	var doc struct {
		Components struct {
			Schemas map[string]struct {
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
	have := doc.Components.Schemas["FailureReason"].Properties.Code.Enum
	var want []string
	for _, c := range job.Reasons() {
		want = append(want, string(c))
	}
	sort.Strings(have)
	if strings.Join(have, ",") != strings.Join(want, ",") {
		t.Errorf("FailureReason.code enum = %v, want the reasons of the code: %v", have, want)
	}
}
