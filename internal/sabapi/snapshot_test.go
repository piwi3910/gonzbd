package sabapi

import (
	"testing"

	"github.com/piwi3910/gonzo/internal/job"
)

// TestQueueAndHistoryPartitionTheStates (GONZBD-296): the queue and the history are built from disjoint
// sets of job states, and a job has one state, so one answer never lists a job twice and the queue and
// the history never both list it in the same answer. The hand-over to TorBox Usenet moves a job from
// downloading to queued (a queue state), never through failed (a history state).
// Fails if a state is added to both lists, or the fallback's hand-over would leave the queue.
func TestQueueAndHistoryPartitionTheStates(t *testing.T) {
	inQueue := map[job.State]bool{}
	for _, s := range queueStates {
		inQueue[s] = true
	}
	for _, s := range historyStates {
		if inQueue[s] {
			t.Errorf("state %s is listed in both the queue and the history", s)
		}
	}
	if !inQueue[job.Queued] || !inQueue[job.Downloading] || !job.CanTransition(job.Downloading, job.Queued) {
		t.Error("the hand-over downloading -> queued must stay inside the queue")
	}
}
