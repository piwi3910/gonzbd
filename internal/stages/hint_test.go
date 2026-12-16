package stages

import "testing"

// TestDropHintForgetsTheJob: what the verify stage left for the repair stage is
// forgotten when the job is finalized, so a job that never reached a repair
// that takes it leaks nothing.
// Fails if: the flag survives dropHint.
func TestDropHintForgetsTheJob(t *testing.T) {
	s := New(Options{})
	s.inlineJobs["j"] = true
	s.dropHint("j")
	if s.takeHint("j") {
		t.Fatal("the flag survived dropHint")
	}
}
