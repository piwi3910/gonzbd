package diagnose

import (
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/nzb"
)

func TestObserverSumsActiveDownloads(t *testing.T) {
	// Fails if the observed rate counts paused or stale jobs, or misses an active one.
	o := NewObserver()
	now := time.Now()
	o.now = func() time.Time { return now }
	tee := o.Tee(nil)
	tee.Publish("job", "a", engine.Progress{JobID: "a", Speed: 3000})
	tee.Publish("job", "b", engine.Progress{JobID: "b", Speed: 2000})
	tee.Publish("job", "c", engine.Progress{JobID: "c", Speed: 9000, Paused: true})
	if v, ok := o.Rate(); !ok || v != 5000 {
		t.Fatalf("rate = %v, %v; want 5000, true", v, ok)
	}
	now = now.Add(time.Minute)
	if v, ok := o.Rate(); ok || v != 0 {
		t.Fatalf("stale rate = %v, %v; want none", v, ok)
	}
}

func TestSegmentIDsSpreadsOverFiles(t *testing.T) {
	// Fails if the sample of message-ids is not bounded by the limit or ignores later files.
	var files []nzb.File
	for f := range 3 {
		var segs []nzb.Segment
		for i := range 100 {
			segs = append(segs, nzb.Segment{Number: i + 1, MessageID: string(rune('a'+f)) + "-" + time.Duration(i).String()})
		}
		files = append(files, nzb.File{Segments: segs})
	}
	ids := SegmentIDs([]*nzb.NZB{{Files: files}}, 30)
	if len(ids) != 30 {
		t.Fatalf("got %d ids, want 30", len(ids))
	}
	seen := map[byte]bool{}
	for _, id := range ids {
		seen[id[0]] = true
	}
	if len(seen) != 3 {
		t.Errorf("sample covers %d of 3 files", len(seen))
	}
}
