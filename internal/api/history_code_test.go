package api

import (
	"testing"
	"time"
)

// TestHistoryFilterByCode fails if the code query parameter does not narrow
// the list to failed jobs recorded with that code, accepts an unknown code, or
// reports a code other than the recorded one.
func TestHistoryFilterByCode(t *testing.T) {
	e := newEnv(t, 0)
	failed := func(id, name, why string, at time.Duration) seedJob {
		return seedJob{id: id, name: name, state: "failed", updated: day.Add(at), trans: []tr{
			{"queued", "downloading", day, ""}, {"downloading", "failed", day.Add(time.Minute), why}}}
	}
	e.seed(t,
		failed("a", "Alpha", "12 of 100 articles missing on all servers", time.Hour),
		failed("b", "Bravo", "extract failed: the archive needs a password", 2*time.Hour),
		failed("c", "Charlie", "extract failed: boom", 3*time.Hour),
		seedJob{id: "d", name: "Delta", state: "completed", updated: day.Add(4 * time.Hour), trans: done(day, 60, 20, false)},
	)
	e.exec(t, `UPDATE jobs SET failure_code = 'articles_missing' WHERE id = 'a'`)
	// Recorded by the stage, whatever the message says.
	e.exec(t, `UPDATE jobs SET failure_code = 'extract_failed' WHERE id IN ('b', 'c')`)
	for q, want := range map[string]string{
		"code=articles_missing":                 "Alpha",
		"code=extract_failed":                   "Charlie,Bravo",
		"code=extract_failed&q=bra":             "Bravo",
		"code=password_required":                "",
		"code=extract_failed&outcome=cancelled": "",
	} {
		if p := e.hist(t, q, 200); names(p) != want {
			t.Errorf("%s = %q, want %q", q, names(p), want)
		}
	}
	p := e.hist(t, "code=extract_failed&q=bra", 200)
	if p.Jobs[0].Failure == nil || p.Jobs[0].Failure.Code != "extract_failed" {
		t.Errorf("row code = %+v", p.Jobs[0].Failure)
	}
	e.hist(t, "code=nonsense", 400)
}
