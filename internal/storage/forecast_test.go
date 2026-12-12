package storage

import (
	"testing"
	"time"
)

func near(got, want, tol int64) bool { return got >= want-tol && got <= want+tol }

// Fails if the projection stops following the model: downloads add to the
// incomplete directory in queue order, extraction needs 1.1x the NZB size on
// top, and a finished job leaves its output (not its downloaded files) behind.
func TestProjectForecast(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	vol := ForecastVolume{ID: "incomplete+complete", Roles: []string{"incomplete", "complete"}, Free: 10000, Known: true, Incomplete: true, Complete: true}
	// One job of 2000 bytes with 1000 left, 1000 B/s: it downloads for 1 s,
	// then extracts (2200 bytes, assumed 2.2 s).
	in := ForecastInput{
		Now: now, Horizon: 10 * time.Second, Step: time.Second, Speed: 1000,
		Jobs: []ForecastJob{{ID: "a", Total: 2000, Remaining: 1000}}, Volumes: []ForecastVolume{vol},
	}
	f := Project(in)
	v := f.Volumes[0]
	want := []int64{10000, 9000, 8000, 7000, 8800, 8800}
	for i, w := range want {
		if !near(v.FreeSeries[i], w, 2) {
			t.Fatalf("free at +%ds = %d, want %d (series %v)", i, v.FreeSeries[i], w, v.FreeSeries)
		}
	}
	if !near(v.ProjectedNeedBytes, 3200, 2) {
		t.Fatalf("projected need = %d, want the peak 1000 downloaded + 2200 extracted", v.ProjectedNeedBytes)
	}
	if v.CrossesAt != nil || v.Paused {
		t.Fatalf("no threshold, yet crossing %v paused %v", v.CrossesAt, v.Paused)
	}

	// A pause line at 7500 is crossed at +3 s.
	in.Volumes = []ForecastVolume{{ID: vol.ID, Roles: vol.Roles, Free: 10000, Known: true, PauseAt: 7500, Incomplete: true, Complete: true}}
	v = Project(in).Volumes[0]
	if v.CrossesAt == nil || !v.CrossesAt.Equal(now.Add(3*time.Second)) || v.Paused || v.PauseThresholdBytes != 7500 {
		t.Fatalf("crossing %v paused %v", v.CrossesAt, v.Paused)
	}

	// Already below the line: paused, crossing at the start.
	in.Volumes[0].Free = 7000
	v = Project(in).Volumes[0]
	if !v.Paused || v.CrossesAt == nil || !v.CrossesAt.Equal(now) {
		t.Fatalf("below the line: paused %v crossing %v", v.Paused, v.CrossesAt)
	}

	// Nothing downloads: a flat line, but the need is still reported.
	in.Speed = 0
	in.Volumes[0].Free, in.Volumes[0].PauseAt = 10000, 5000
	v = Project(in).Volumes[0]
	for i, x := range v.FreeSeries {
		if x != 10000 {
			t.Fatalf("idle series not flat at %d: %v", i, v.FreeSeries)
		}
	}
	if v.CrossesAt != nil || !near(v.ProjectedNeedBytes, 3200, 2) {
		t.Fatalf("idle: crossing %v need %d", v.CrossesAt, v.ProjectedNeedBytes)
	}
}

// Fails if the two download directories on different filesystems are not
// projected separately: the incomplete one gets its space back, the complete
// one receives the output.
func TestProjectSeparateVolumes(t *testing.T) {
	now := time.Now()
	inc := ForecastVolume{ID: "incomplete", Roles: []string{"incomplete"}, Free: 10000, Known: true, Incomplete: true}
	comp := ForecastVolume{ID: "complete", Roles: []string{"complete"}, Free: 10000, Known: true, Complete: true}
	f := Project(ForecastInput{
		Now: now, Horizon: 10 * time.Second, Step: time.Second, Speed: 1000,
		Jobs: []ForecastJob{{ID: "a", Total: 2000, Remaining: 1000}}, Volumes: []ForecastVolume{inc, comp},
	})
	i, c := f.Volumes[0], f.Volumes[1]
	if !near(i.FreeSeries[5], 11000, 2) || !near(c.FreeSeries[5], 10000-2200, 2) {
		t.Fatalf("incomplete %v complete %v", i.FreeSeries, c.FreeSeries)
	}
	if c.FreeSeries[1] != 10000 {
		t.Fatalf("the complete volume is untouched while downloading: %v", c.FreeSeries)
	}
}

// Fails if the queue order is ignored or jobs already past their download are
// not extracting from the start.
func TestProjectQueueOrder(t *testing.T) {
	vol := ForecastVolume{ID: "x", Roles: []string{"incomplete"}, Free: 100000, Known: true, Incomplete: true}
	f := Project(ForecastInput{
		Now: time.Now(), Horizon: 6 * time.Second, Step: time.Second, Speed: 1000,
		Jobs: []ForecastJob{
			{ID: "post", Total: 1000, Remaining: 0},     // extracting now: 1100 bytes over 1.1 s
			{ID: "first", Total: 2000, Remaining: 2000}, // downloads 0..2 s
			{ID: "second", Total: 2000, Remaining: 2000},
		},
		Volumes: []ForecastVolume{vol},
	})
	s := f.Volumes[0].FreeSeries
	// at +1 s: the post-processing job staged 1000 of 1100; the first job has 1000 downloaded.
	if !near(s[1], 100000-1000*1100/1100-1000, 5) {
		t.Fatalf("series %v", s)
	}
	// The second job has not started before +4 s, so +3 s only has the first job's 2000 plus its extraction.
	if s[3] > 100000-2000 {
		t.Fatalf("first job's bytes missing at +3s: %v", s)
	}
}
