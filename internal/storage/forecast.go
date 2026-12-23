package storage

import (
	"math"
	"sort"
	"time"
)

// ForecastJob is what the forecast needs to know about one job in the queue.
// Jobs are given in queue order.
type ForecastJob struct {
	ID string
	// Total is the NZB size: what the job holds in the incomplete directory
	// once downloaded and the base of its extraction estimate.
	Total int64
	// Remaining is what is still to be downloaded; 0 for a job whose download
	// is done and that is being post-processed.
	Remaining int64
	// Seeds says the job is a torrent that seeds once it is published (GONZBD-229): its downloaded
	// files stay in the incomplete directory, so nothing is released there, and the output on the
	// complete directory is a hard link to them when both are on one filesystem (it adds nothing) and
	// a copy otherwise.
	Seeds bool
}

// ForecastVolume is one filesystem and the managed directories on it.
type ForecastVolume struct {
	ID    string   // the roles joined with "+", e.g. "incomplete+complete"
	Roles []string // state, temp, incomplete, complete
	// Free is the space writable now; Known is false when it could not be read.
	Free  uint64
	Known bool
	// PauseAt is the free space below which work on the volume is held
	// (the larger of the floors of its directories); 0 when there is none.
	PauseAt int64
	// Incomplete and Complete say which of the download directories are here.
	Incomplete, Complete bool
	// Dev identifies the filesystem; DevKnown is false when it could not be read.
	Dev      uint64
	DevKnown bool
}

// ForecastInput describes the situation to project.
type ForecastInput struct {
	Now     time.Time
	Horizon time.Duration
	Step    time.Duration
	// Speed is the current decoded download speed in bytes per second; 0 when
	// nothing downloads, which makes the projection flat.
	Speed int64
	// ReserveFactor is the extraction reserve of the storage settings; 0
	// reads as DefaultReserveFactor.
	ReserveFactor float64
	Jobs          []ForecastJob
	Volumes       []ForecastVolume
}

// VolumeForecast is the projection for one volume.
type VolumeForecast struct {
	ID                  string   `json:"id"`
	Roles               []string `json:"roles"`
	FreeBytes           *int64   `json:"free_bytes,omitempty"`
	PauseThresholdBytes int64    `json:"pause_threshold_bytes"`
	// ProjectedNeedBytes is the most space the queue will take on the volume
	// at any one time until it is done, on top of what is used now.
	ProjectedNeedBytes int64 `json:"projected_need_bytes"`
	// FreeSeries is the projected free space at Start + i*Step; it can go
	// negative, which means the queue would not fit.
	FreeSeries []int64 `json:"free_series,omitempty"`
	// Paused is true while free space is already below the threshold.
	Paused bool `json:"intake_paused"`
	// CrossesAt is when the projection first drops below the threshold within
	// the horizon (Start when Paused); nil when it does not.
	CrossesAt *time.Time `json:"crosses_at"`
}

// Forecast is the projection of every volume.
type Forecast struct {
	Start            time.Time        `json:"start"`
	StepSeconds      int              `json:"step_seconds"`
	HorizonSeconds   int              `json:"horizon_seconds"`
	SpeedBytesPerSec int64            `json:"speed_bytes_per_sec"`
	Volumes          []VolumeForecast `json:"volumes"`
}

// MaxForecastPoints bounds the series length.
const MaxForecastPoints = 721

// Project computes the forecast.
//
// The model is deliberately simple and conservative. Downloads run one after
// another in queue order at the current speed; a download adds its bytes to
// the incomplete directory as it goes. When a download is done its output is
// extracted, which writes the extraction estimate (EstimateExtractionFactor, the
// reserve factor times the NZB size, 1.1 by default) next to the downloaded files; extraction is assumed to take
// as long as the download of the same bytes at the current speed. The
// published output then lands on the complete directory and the job's
// downloaded files are cleaned from the incomplete directory, so on one
// filesystem the net effect of a finished job is its output size (the rename
// moves nothing). Jobs already past the download are extracting from the
// start. Paused jobs are not in the input.
func Project(in ForecastInput) Forecast {
	step := max(in.Step, time.Second)
	n := int(in.Horizon/step) + 1
	if n > MaxForecastPoints {
		step = in.Horizon / (MaxForecastPoints - 1)
		n = MaxForecastPoints
	}
	f := Forecast{
		Start: in.Now, StepSeconds: int(step / time.Second), HorizonSeconds: int(in.Horizon / time.Second),
		SpeedBytesPerSec: in.Speed, Volumes: make([]VolumeForecast, 0, len(in.Volumes)),
	}
	flat := in.Speed <= 0
	sp := float64(max(in.Speed, 1))
	sched := schedule(in.Jobs, sp, in.ReserveFactor)
	for _, v := range in.Volumes {
		vf := VolumeForecast{ID: v.ID, Roles: v.Roles, PauseThresholdBytes: v.PauseAt}
		var free int64
		if v.Known {
			free = int64(min(v.Free, math.MaxInt64)) //nolint:gosec // clamped
			vf.FreeBytes = &free
			vf.Paused = v.PauseAt > 0 && free < v.PauseAt
		}
		// The queue's peak need: the usage curve is piecewise linear, so its
		// maximum is at one of the breakpoints.
		for _, t := range breakpoints(sched) {
			vf.ProjectedNeedBytes = max(vf.ProjectedNeedBytes, usage(sched, v, t, sp))
		}
		if v.Known {
			vf.FreeSeries = make([]int64, n)
			for i := range vf.FreeSeries {
				u := int64(0)
				if !flat {
					u = usage(sched, v, (time.Duration(i) * step).Seconds(), sp)
				}
				vf.FreeSeries[i] = free - u
				if vf.CrossesAt == nil && v.PauseAt > 0 && vf.FreeSeries[i] < v.PauseAt {
					at := in.Now.Add(time.Duration(i) * step)
					vf.CrossesAt = &at
				}
			}
		}
		f.Volumes = append(f.Volumes, vf)
	}
	return f
}

// entry is one job placed on the timeline (seconds from now).
type entry struct {
	held, remaining, out  float64 // bytes on disk now, still to download, extraction estimate
	total                 float64 // the job's size
	seeds                 bool    // its files stay in the incomplete directory after the publish
	dlStart, dlEnd, exEnd float64
}

func schedule(jobs []ForecastJob, speed, factor float64) []entry {
	var cursor float64
	out := make([]entry, 0, len(jobs))
	for _, j := range jobs {
		rem := float64(max(j.Remaining, 0))
		e := entry{
			held: math.Max(float64(j.Total)-rem, 0), remaining: rem, total: float64(j.Total), seeds: j.Seeds,
			out: float64(EstimateExtractionFactor(j.Total, -1, factor).Bytes),
		}
		if rem > 0 {
			e.dlStart = cursor
			cursor += rem / speed
			e.dlEnd = cursor
		} // else extracting from the start: dlStart = dlEnd = 0
		e.exEnd = e.dlEnd + e.out/speed
		out = append(out, e)
	}
	return out
}

func breakpoints(sched []entry) []float64 {
	ts := make([]float64, 0, 4*len(sched)+1)
	ts = append(ts, 0)
	for _, e := range sched {
		ts = append(ts, e.dlStart, e.dlEnd, math.Nextafter(e.exEnd, 0), e.exEnd) // the peak is just before the release
	}
	sort.Float64s(ts)
	return ts
}

// usage is the bytes the queue has added to v at time t seconds from now
// (negative once downloaded files have been cleaned up and the output
// published elsewhere).
func usage(sched []entry, v ForecastVolume, t, speed float64) int64 {
	var u float64
	for _, e := range sched {
		switch {
		case t < e.dlStart:
		case t < e.dlEnd:
			if v.Incomplete {
				u += speed * (t - e.dlStart)
			}
		case t < e.exEnd:
			if v.Incomplete {
				u += e.remaining + e.out*(t-e.dlEnd)/math.Max(e.exEnd-e.dlEnd, 1e-9)
			}
		case e.seeds: // published; the downloaded files stay to seed, and the output is a link or a copy
			if v.Incomplete {
				u += e.remaining
			} else if v.Complete {
				u += e.total
			}
		default: // published and cleaned up
			if v.Incomplete {
				u -= e.held
			}
			if v.Complete {
				u += e.out
			}
		}
	}
	return int64(u)
}
