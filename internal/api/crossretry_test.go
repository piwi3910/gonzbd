package api

import (
	"context"
	"strings"
	"testing"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/crossretry"
	"github.com/piwi3910/gonzo/internal/job"
)

// TestCrossProtocolRetrySettings (GONZBD-318): GET and PUT /settings/general carry cross_protocol_retry
// {enabled, from, to, max_attempts, compat_jobs}, off until set, with validation.
// Fails if the object is missing from GET or on by default, a save does not persist, a save of
// another field or a partial object changes the rest, a bad value is stored, or a refusal does not name
// its field.
func TestCrossProtocolRetrySettings(t *testing.T) {
	e, _, _ := instanceEnv(t, Runtime{})
	var g generalDTO
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	c := g.CrossProtocolRetry
	if c.Enabled || c.CompatJobs || c.MaxAttempts != 1 || strings.Join(c.From, ",") != "nzb" || strings.Join(c.To, ",") != "torrent" {
		t.Fatalf("default = %+v", c)
	}
	var raw map[string]any
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &raw)
	for _, k := range []string{"enabled", "from", "to", "max_attempts", "compat_jobs"} {
		if _, ok := raw["cross_protocol_retry"].(map[string]any)[k]; !ok {
			t.Errorf("GET lacks cross_protocol_retry.%s", k)
		}
	}

	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"enabled":true,"from":["nzb","debrid"],"to":["torrent"],"max_attempts":3}}`, 200, &g)
	c = g.CrossProtocolRetry
	if !c.Enabled || strings.Join(c.From, ",") != "nzb,debrid" || strings.Join(c.To, ",") != "torrent" || c.MaxAttempts != 3 {
		t.Fatalf("PUT answered %+v", c)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"instance_name":"Box"}`, 200, &g)
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"compat_jobs":true}}`, 200, &g)
	c = g.CrossProtocolRetry
	if !c.Enabled || !c.CompatJobs || c.MaxAttempts != 3 || len(c.From) != 2 {
		t.Fatalf("a partial object changed other fields: %+v", c)
	}
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if !g.CrossProtocolRetry.Enabled || g.InstanceName != "Box" {
		t.Fatalf("GET after save: %+v", g)
	}

	for field, body := range map[string]string{
		"cross_protocol_retry.from":         `{"cross_protocol_retry":{"from":["usenet"]}}`,
		"cross_protocol_retry.from ":        `{"cross_protocol_retry":{"from":[]}}`,
		"cross_protocol_retry.to":           `{"cross_protocol_retry":{"to":["debrid"]}}`,
		"cross_protocol_retry.to ":          `{"cross_protocol_retry":{"to":["nzb","nzb"]}}`,
		"cross_protocol_retry.max_attempts": `{"cross_protocol_retry":{"max_attempts":0}}`,
	} {
		var eb errorBody
		e.json(t, "PUT", "/api/v1/settings/general", body, 400, &eb)
		if eb.Field != strings.TrimSpace(field) {
			t.Errorf("%s: refused with field %q", body, eb.Field)
		}
	}
	// Nothing to try: every listed target is the protocol itself.
	var eb errorBody
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"from":["nzb"],"to":["nzb"]}}`, 400, &eb)
	if eb.Field != "cross_protocol_retry.to" {
		t.Errorf("same protocol: field %q", eb.Field)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"max_attempts":6}}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"enabled":"yes"}}`, 400, nil)
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"nope":1}}`, 400, nil)
	e.json(t, "GET", "/api/v1/settings/general", "", 200, &g)
	if c = g.CrossProtocolRetry; c.MaxAttempts != 3 || strings.Join(c.To, ",") != "torrent" {
		t.Fatalf("a refused save changed the setting: %+v", c)
	}
	e.json(t, "PUT", "/api/v1/settings/general", `{"cross_protocol_retry":{"enabled":false}}`, 200, &g)
	if g.CrossProtocolRetry.Enabled {
		t.Fatal("still on after turning it off")
	}
}

// TestCategoryCrossRetryOff (GONZBD-318): a category carries cross_retry_off, kept by a save that leaves it out.
// Fails if the flag is not stored, is cleared by a save without it, or is on by default.
func TestCategoryCrossRetryOff(t *testing.T) {
	e := addEnv(t)
	var c categories.Category
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv"}`, 200, &c)
	if c.CrossRetryOff {
		t.Fatal("on by default")
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"cross_retry_off":true}`, 200, &c)
	if !c.CrossRetryOff {
		t.Fatalf("not stored: %+v", c)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"priority":1}`, 200, &c)
	if !c.CrossRetryOff {
		t.Fatal("a save without the flag cleared it")
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"cross_retry_off":false}`, 200, &c)
	if c.CrossRetryOff {
		t.Fatal("not turned off")
	}
}

// TestJobCrossRetryEndpoint (GONZBD-319): GET /jobs/{id}/cross-retry lists the attempts of a failed
// job with code and params, and names the failed job a job was added for.
// Fails if the attempts or the link are missing, a job with none answers anything but an empty list,
// or the endpoint answers without the attempts store.
func TestJobCrossRetryEndpoint(t *testing.T) {
	e, _, _ := instanceEnv(t, Runtime{})
	e.json(t, "GET", "/api/v1/jobs/none/cross-retry", "", 501, nil)
	e.api.crossRetry = crossretry.NewAttempts(e.st)
	ctx := context.Background()
	failed, err := e.jobs.Create(ctx, job.NewJob{Name: "Show.S01E01"})
	if err != nil {
		t.Fatal(err)
	}
	added, err := e.jobs.Create(ctx, job.NewJob{Name: "Show.S01E01", Kind: job.KindNZB})
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Attempts []crossretry.Attempt `json:"attempts"`
		RetryOf  *crossretry.Attempt  `json:"retry_of"`
	}
	e.json(t, "GET", "/api/v1/jobs/"+failed.ID+"/cross-retry", "", 200, &out)
	if out.Attempts == nil || len(out.Attempts) != 0 || out.RetryOf != nil {
		t.Fatalf("a job with none: %+v", out)
	}
	at := e.api.crossRetry
	if ok, err := at.Claim(ctx, failed.ID, "torrent"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if err := at.Finish(ctx, failed.ID, "torrent", crossretry.StateAdded, "", nil, added.ID, "Show.S01E01"); err != nil {
		t.Fatal(err)
	}
	e.json(t, "GET", "/api/v1/jobs/"+failed.ID+"/cross-retry", "", 200, &out)
	if len(out.Attempts) != 1 || out.Attempts[0].NewJobID != added.ID || out.Attempts[0].State != "added" {
		t.Fatalf("failed job: %+v", out)
	}
	out.RetryOf = nil
	e.json(t, "GET", "/api/v1/jobs/"+added.ID+"/cross-retry", "", 200, &out)
	if out.RetryOf == nil || out.RetryOf.JobID != failed.ID || out.RetryOf.Target != "torrent" {
		t.Fatalf("added job: %+v", out)
	}
	e.json(t, "GET", "/api/v1/jobs/missing/cross-retry", "", 404, nil)
}

// TestJobRetryLinkFields (GONZBD-320): the job detail and the history list link a retried job to its
// origin and back, with a code and params the web app words; a job outside a chain has none; a deleted
// end is still named.
// Fails if retry_of or retried_as is missing from the detail or a history row, the code or params are
// absent, the two ends are swapped, or a deleted job drops out of the link.
func TestJobRetryLinkFields(t *testing.T) {
	e, _, _ := instanceEnv(t, Runtime{})
	e.api.crossRetry = crossretry.NewAttempts(e.st)
	ctx := context.Background()
	failed, err := e.jobs.Create(ctx, job.NewJob{Name: "Show.S01E01", Kind: job.KindNZB})
	if err != nil {
		t.Fatal(err)
	}
	added, err := e.jobs.Create(ctx, job.NewJob{Name: "Show.S01E01.torrent", Kind: job.KindTorrent})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := e.jobs.Create(ctx, job.NewJob{Name: "Other"})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{failed.ID, added.ID, plain.ID} {
		if err := e.jobs.FailReason(ctx, id, job.NewReason(job.ReasonArticlesMissing), "failed"); err != nil {
			t.Fatal(err)
		}
	}
	at := e.api.crossRetry
	if ok, err := at.Claim(ctx, failed.ID, "torrent"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if err := at.Finish(ctx, failed.ID, "torrent", crossretry.StateAdded, "", nil, added.ID, "Show.S01E01.1080p"); err != nil {
		t.Fatal(err)
	}

	type detail struct {
		Detail struct {
			RetryOf   *crossretry.Link  `json:"retry_of"`
			RetriedAs []crossretry.Link `json:"retried_as"`
		} `json:"detail"`
	}
	var d detail
	e.json(t, "GET", "/api/v1/jobs/"+added.ID, "", 200, &d)
	if l := d.Detail.RetryOf; l == nil || l.JobID != failed.ID || l.Name != "Show.S01E01" || l.Kind != "nzb" || l.Deleted ||
		l.Code != "cross_protocol" || l.Params["from_kind"] != "nzb" || l.Params["to_kind"] != "torrent" || l.Params["release"] != "Show.S01E01.1080p" {
		t.Fatalf("detail of the added job: retry_of = %+v", l)
	}
	e.json(t, "GET", "/api/v1/jobs/"+failed.ID, "", 200, &d)
	if d.Detail.RetryOf != nil || len(d.Detail.RetriedAs) != 1 || d.Detail.RetriedAs[0].JobID != added.ID || d.Detail.RetriedAs[0].Name != "Show.S01E01.torrent" || d.Detail.RetriedAs[0].Code != "cross_protocol" {
		t.Fatalf("detail of the failed job: %+v", d.Detail)
	}
	var raw map[string]any
	e.json(t, "GET", "/api/v1/jobs/"+plain.ID, "", 200, &raw)
	dt, _ := raw["detail"].(map[string]any)
	if v, ok := dt["retry_of"]; !ok || v != nil {
		t.Errorf("a job outside a chain: retry_of = %v (present %v), want null", v, ok)
	}
	if v, ok := dt["retried_as"].([]any); !ok || len(v) != 0 {
		t.Errorf("a job outside a chain: retried_as = %v, want []", dt["retried_as"])
	}

	var h struct {
		Jobs []struct {
			ID        string            `json:"id"`
			RetryOf   *crossretry.Link  `json:"retry_of"`
			RetriedAs []crossretry.Link `json:"retried_as"`
		} `json:"jobs"`
	}
	e.json(t, "GET", "/api/v1/history", "", 200, &h)
	seen := 0
	for _, r := range h.Jobs {
		switch r.ID {
		case added.ID:
			seen++
			if r.RetryOf == nil || r.RetryOf.JobID != failed.ID || r.RetryOf.Code != "cross_protocol" {
				t.Errorf("history row of the added job: %+v", r.RetryOf)
			}
		case failed.ID:
			seen++
			if len(r.RetriedAs) != 1 || r.RetriedAs[0].JobID != added.ID || r.RetriedAs[0].Params["to_kind"] != "torrent" {
				t.Errorf("history row of the failed job: %+v", r.RetriedAs)
			}
		case plain.ID:
			seen++
			if r.RetryOf != nil || r.RetriedAs == nil || len(r.RetriedAs) != 0 {
				t.Errorf("history row outside a chain: %+v %+v", r.RetryOf, r.RetriedAs)
			}
		}
	}
	if seen != 3 {
		t.Fatalf("history lists %d of the 3 jobs", seen)
	}

	// Deleting the added job leaves the failed one with a named, deleted link.
	if _, err := e.jobs.DeleteHistory(ctx, []string{added.ID}); err != nil {
		t.Fatal(err)
	}
	e.json(t, "GET", "/api/v1/jobs/"+failed.ID, "", 200, &d)
	if len(d.Detail.RetriedAs) != 1 || !d.Detail.RetriedAs[0].Deleted || d.Detail.RetriedAs[0].Name != "Show.S01E01.torrent" {
		t.Errorf("after deleting the added job: %+v", d.Detail.RetriedAs)
	}
}
