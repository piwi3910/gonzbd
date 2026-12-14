package api

import (
	"context"
	"testing"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// TestDuplicateActionSettings: GONZBD-181. The global duplicate action and the
// category's are stored and validated; a PUT without the field keeps the
// category's value, an empty one follows the default again.
// Fails if: an unknown action is accepted, a PUT without the field resets it,
// or the global default is not "refuse".
func TestDuplicateActionSettings(t *testing.T) {
	e, _, _ := newPanesEnv(t, nil)
	var p settings.PostProcess
	e.json(t, "GET", "/api/v1/settings/postprocess", "", 200, &p)
	if p.DuplicateAction != "refuse" {
		t.Fatalf("default duplicate_action = %q, want refuse", p.DuplicateAction)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"duplicate_action":"backup"}`, 200, &p)
	if p.DuplicateAction != "backup" {
		t.Fatalf("duplicate_action = %q", p.DuplicateAction)
	}
	e.json(t, "PUT", "/api/v1/settings/postprocess", `{"duplicate_action":"discard"}`, 400, nil)

	var c struct {
		DuplicateAction string `json:"duplicate_action"`
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv","duplicate_action":"pause"}`, 200, &c)
	if c.DuplicateAction != "pause" {
		t.Fatalf("category duplicate_action = %q", c.DuplicateAction)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2"}`, 200, &c)
	if c.DuplicateAction != "pause" {
		t.Fatalf("a PUT without the field reset it to %q", c.DuplicateAction)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2","duplicate_action":""}`, 200, &c)
	if c.DuplicateAction != "" {
		t.Fatalf("empty did not clear it: %q", c.DuplicateAction)
	}
	e.json(t, "PUT", "/api/v1/categories/tv", `{"dir":"tv2","duplicate_action":"ignore"}`, 400, nil)
}

// TestQueueShowsDuplicate: GONZBD-181.4. The queue lists, on a job that
// duplicates another one, why and which job.
// Fails if: the duplicate record is missing from the queue or the job detail,
// or a job that is no duplicate carries one.
func TestQueueShowsDuplicate(t *testing.T) {
	d := newDetailEnv(t)
	ctx := context.Background()
	orig := d.create(t, "Some.Show.S02E05.720p-A", nzbOf(nzbSpec{"a.mkv", 1}))
	// Record it the way intake does: through a batch with the duplicate set.
	two, err := d.jobs.SubmitBatch(ctx, []job.NewJob{{
		Name: "Some.Show.S02E05.2160p-C", Bytes: 5, NZB: []byte(nzbOf(nzbSpec{"c.mkv", 1})),
		Dup: &job.Dup{OriginalID: orig.ID, OriginalName: orig.Name, Reason: job.DupBySmart, Detail: "Some Show S02E05", Action: job.DupBackup},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var page struct {
		Jobs []struct {
			ID        string        `json:"id"`
			State     string        `json:"state"`
			Duplicate *duplicateDTO `json:"duplicate"`
		} `json:"jobs"`
	}
	d.json(t, "GET", "/api/v1/queue", "", 200, &page)
	seen := map[string]*duplicateDTO{}
	for _, j := range page.Jobs {
		seen[j.ID] = j.Duplicate
	}
	if seen[orig.ID] != nil {
		t.Fatalf("the original carries a duplicate record: %+v", seen[orig.ID])
	}
	got := seen[two[0].ID]
	if got == nil || got.OriginalID != orig.ID || got.OriginalName != orig.Name || got.Reason != "smart" || got.Action != "backup" || !got.Backup || got.Detail != "Some Show S02E05" {
		t.Fatalf("queue duplicate = %+v, want the backup of %s", got, orig.ID)
	}
	var detail struct {
		Detail struct {
			Progress struct {
				Duplicate *duplicateDTO `json:"duplicate"`
			} `json:"progress"`
		} `json:"detail"`
	}
	d.json(t, "GET", "/api/v1/jobs/"+two[0].ID, "", 200, &detail)
	if detail.Detail.Progress.Duplicate == nil {
		t.Fatal("the job detail has no duplicate record")
	}
}
