package main

import (
	"net/http"
	"strings"
	"testing"
)

// TestUserSpeedLimitOwnJobsOnly: GONZBD-252 with the ownership rules of
// GONZBD-241. A user sets, reads and clears a speed limit on a job it owns, a
// job of another user answers 404 and is left unchanged, and the admin may
// limit any job.
// Fails if: the limit is not stored or shown on the job and the queue row, a
// user reaches a job it does not own with it, a bad value is accepted, or the
// admin is refused.
func TestUserSpeedLimitOwnJobsOnly(t *testing.T) {
	f := newOwnFixture(t)
	limitOf := func(c *client, id string) (int64, int) {
		var out struct {
			Job struct {
				SpeedLimit int64 `json:"speed_limit"`
			} `json:"job"`
		}
		code := c.do("GET", "/api/v1/jobs/"+id, "", nil, &out)
		return out.Job.SpeedLimit, code
	}
	if got, code := limitOf(f.alice, f.aliceJob); code != http.StatusOK || got != 0 {
		t.Fatalf("a new job's limit = %d (%d), want none", got, code)
	}
	if code := f.alice.json("PATCH", "/api/v1/jobs/"+f.aliceJob, map[string]any{"speed_limit": 2 << 20}, nil); code != http.StatusOK {
		t.Fatalf("alice limiting her own job = %d", code)
	}
	if got, _ := limitOf(f.alice, f.aliceJob); got != 2<<20 {
		t.Fatalf("limit after setting = %d, want %d", got, 2<<20)
	}
	var queue struct {
		Jobs []struct {
			ID         string `json:"id"`
			SpeedLimit int64  `json:"speed_limit"`
		} `json:"jobs"`
	}
	if code := f.alice.do("GET", "/api/v1/queue", "", nil, &queue); code != http.StatusOK || len(queue.Jobs) != 1 || queue.Jobs[0].SpeedLimit != 2<<20 {
		t.Fatalf("alice's queue row = %d %+v, want her limit on it", code, queue)
	}
	// Another user's job: not found, and unchanged.
	if code := f.alice.json("PATCH", "/api/v1/jobs/"+f.bobJob, map[string]any{"speed_limit": 1 << 20}, nil); code != http.StatusNotFound {
		t.Fatalf("alice limiting bob's job = %d, want 404", code)
	}
	if got, _ := limitOf(f.bob, f.bobJob); got != 0 {
		t.Fatalf("bob's limit after alice's attempt = %d, want none", got)
	}
	for _, bad := range []any{-1, "fast", 1.5, 1 << 50} {
		if code := f.alice.json("PATCH", "/api/v1/jobs/"+f.aliceJob, map[string]any{"speed_limit": bad}, nil); code != http.StatusBadRequest {
			t.Errorf("speed_limit %v = %d, want 400", bad, code)
		}
	}
	if got, _ := limitOf(f.alice, f.aliceJob); got != 2<<20 {
		t.Fatalf("limit after refused values = %d, want it unchanged", got)
	}
	if code := f.alice.do("PATCH", "/api/v1/jobs/"+f.aliceJob, "application/json", strings.NewReader(`{"speed_limit":null}`), nil); code != http.StatusOK {
		t.Fatalf("clearing with null = %d", code)
	}
	if got, _ := limitOf(f.alice, f.aliceJob); got != 0 {
		t.Fatalf("limit after null = %d, want none", got)
	}
	// The admin limits any job, and 0 clears it.
	if code := f.admin.json("PATCH", "/api/v1/jobs/"+f.bobJob, map[string]any{"speed_limit": 3 << 20}, nil); code != http.StatusOK {
		t.Fatalf("the admin limiting bob's job = %d", code)
	}
	if got, _ := limitOf(f.bob, f.bobJob); got != 3<<20 {
		t.Fatalf("bob's limit = %d, want %d", got, 3<<20)
	}
	if code := f.admin.json("PATCH", "/api/v1/jobs/"+f.bobJob, map[string]any{"speed_limit": 0}, nil); code != http.StatusOK {
		t.Fatalf("the admin clearing it = %d", code)
	}
	if got, _ := limitOf(f.bob, f.bobJob); got != 0 {
		t.Fatalf("bob's limit after 0 = %d, want none", got)
	}
}
