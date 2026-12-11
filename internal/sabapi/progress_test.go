package sabapi

import (
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
)

type sink struct{ topics []string }

func (s *sink) Publish(topic, _ string, _ any) { s.topics = append(s.topics, topic) }

func TestProgressTrackerTee(t *testing.T) {
	// Fails if the tee swallows events meant for the UI bus, records non-progress
	// data, or serves stale values to the queue.
	tr := NewProgressTracker()
	now := time.Now()
	tr.now = func() time.Time { return now }
	next := &sink{}
	pub := tr.Tee(next)

	pub.Publish("job", "j1", engine.Progress{JobID: "j1", BytesDone: 10, BytesTotal: 40, Speed: 5, ETASeconds: 6})
	pub.Publish("jobs", "j2", "not progress")
	if len(next.topics) != 2 {
		t.Fatalf("forwarded %v", next.topics)
	}
	p, ok := tr.Progress("j1")
	if !ok || p.BytesDone != 10 || p.BytesTotal != 40 || p.Speed != 5 || p.ETA != 6*time.Second {
		t.Fatalf("progress = %+v %v", p, ok)
	}
	if _, ok := tr.Progress("j2"); ok {
		t.Fatal("recorded a non-progress publication")
	}
	now = now.Add(staleAfter + time.Second)
	if _, ok := tr.Progress("j1"); ok {
		t.Fatal("served a stale value")
	}
}
