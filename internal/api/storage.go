package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/unimported"
)

// Defaults of the storage forecast and cleanup.
const (
	defaultForecastHorizon = 90 * time.Minute
	maxForecastHorizon     = 24 * time.Hour
	// cleanupMinAge keeps files of the temp and complete directories out of
	// the cleanup list while something may still be using them.
	cleanupMinAge = time.Hour
	// storageEvery is how often the monitor looks at free space.
	storageEvery = 10 * time.Second
	// orphanScanEvery is how often the weekly scan looks at the clock; the
	// scan itself runs when the last one is a week old.
	orphanScanEvery  = time.Hour
	orphanScanPeriod = 7 * 24 * time.Hour

	// forecastHold is how long a forecast must stay on one side of the
	// threshold before the monitor announces the change (GONZBD-262).
	forecastHold = 2 * time.Minute
	// forecastClearMargin is the share of the threshold the projection has
	// to stay above it, as its lowest point, to count as clear.
	forecastClearMargin = 0.05
	// forecastRenotify is the least time between two forecast_crossing
	// announcements of one volume; a crossing inside it is not announced,
	// nor is the clear that ends it.
	forecastRenotify = 30 * time.Minute
)

// storageService is the storage half of the API: volumes, the forecast, the
// monitor that announces threshold crossings, and the orphan cleanup.
type storageService struct {
	a        *API
	progress func(jobID string) (done, speed int64, ok bool)
	free     func(path string) (uint64, error)
	total    func(path string) (uint64, error)
	now      func() time.Time
	pub      interface {
		Publish(topic, key string, data any)
	}

	mu    sync.Mutex
	state map[string]volState // by volume id
}

// volState is what the monitor remembers of a volume. crossing is the
// announced forecast state, not the latest reading: a reading that differs
// becomes the announced state once it has held for forecastHold.
type volState struct {
	paused, crossing bool
	// pendingSince is when a reading that differs from crossing began; the
	// zero time means there is none.
	pendingSince time.Time
	// lastCrossing is when a crossing was last announced; muted means the
	// current crossing was not (rate limit), so its clear is not either.
	lastCrossing time.Time
	muted        bool
}

// forecastReading classifies a forecast: crossing when the projection drops
// below the threshold, clear when its lowest point stays above the threshold
// plus the margin, undetermined (ok false) in between.
func forecastReading(v storage.VolumeForecast) (crossing, ok bool) {
	if v.CrossesAt != nil {
		return true, true
	}
	if len(v.FreeSeries) == 0 {
		return false, true
	}
	margin := int64(float64(v.PauseThresholdBytes) * forecastClearMargin)
	return false, slices.Min(v.FreeSeries) >= v.PauseThresholdBytes+margin
}

func newStorageService(a *API, progress func(string) (int64, int64, bool)) *storageService {
	s := &storageService{a: a, progress: progress, free: storage.FreeSpace, total: storage.TotalSpace, now: time.Now, state: map[string]volState{}}
	if a.bus != nil {
		s.pub = a.bus
	}
	return s
}

func (a *API) storageRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/storage/forecast", a.stor.getForecast)
	h("POST /api/v1/storage/cleanup", a.stor.postCleanup)
}

// RunStorageMonitor checks free space every few seconds until ctx is done and
// publishes threshold crossings on the "storage" event topic.
func (a *API) RunStorageMonitor(ctx context.Context) {
	go a.stor.runWeeklyScan(ctx, orphanScanEvery)
	a.stor.run(ctx, storageEvery)
}

// volumes groups the managed directories by filesystem.
func (s *storageService) volumes() []storage.ForecastVolume {
	var out []storage.ForecastVolume
	byDev := map[uint64]int{}
	for _, d := range s.a.dirs() {
		dev, derr := storage.DeviceID(d.Path)
		i, seen := byDev[dev]
		if derr != nil || !seen {
			out = append(out, storage.ForecastVolume{})
			i = len(out) - 1
			if derr == nil {
				byDev[dev] = i
				out[i].Dev, out[i].DevKnown = dev, true
			}
			if free, err := s.free(d.Path); err == nil {
				out[i].Free, out[i].Known = free, true
			}
		}
		v := &out[i]
		v.Roles = append(v.Roles, d.Role)
		v.ID = strings.Join(v.Roles, "+")
		v.PauseAt = max(v.PauseAt, d.MinFree)
		v.Incomplete = v.Incomplete || d.Role == "incomplete"
		v.Complete = v.Complete || d.Role == "complete"
	}
	return out
}

// queue turns the queue into the forecast's input: jobs in queue order, what
// each still has to download and the current speed.
func (s *storageService) queue(ctx context.Context) (jobs []storage.ForecastJob, speed int64, err error) {
	list, err := s.a.jobs.List(ctx, job.ListFilter{States: job.QueueStates})
	if err != nil {
		return nil, 0, err
	}
	for _, j := range list {
		// A torrent that seeds keeps its downloaded files in the incomplete folder after its publish
		// (GONZBD-229), and its output is a link to them or a copy: the forecast does not hand that space back.
		fj := storage.ForecastJob{ID: j.ID, Total: j.Bytes, Seeds: j.Kind == job.KindTorrent && s.a.seeding != nil && s.a.seeding.Keeps(ctx, j)}
		switch j.State {
		case job.Paused, job.FetchingNZB:
			continue // not progressing, or its size is not known yet
		case job.Verifying, job.Repairing, job.Extracting, job.Finalizing:
			// downloaded: Remaining stays 0
		default:
			fj.Remaining = j.Bytes
			if s.progress != nil {
				if done, sp, ok := s.progress(j.ID); ok {
					fj.Remaining = max(j.Bytes-done, 0)
					speed += sp
				}
			}
		}
		jobs = append(jobs, fj)
	}
	return jobs, speed, nil
}

func (s *storageService) forecast(ctx context.Context, horizon, step time.Duration) (storage.Forecast, error) {
	jobs, speed, err := s.queue(ctx)
	if err != nil {
		return storage.Forecast{}, err
	}
	return storage.Project(storage.ForecastInput{
		Now: s.now(), Horizon: horizon, Step: step, Speed: speed, Jobs: jobs, Volumes: s.volumes(), ReserveFactor: s.a.reserveFactor(),
	}), nil
}

// ---- GET /api/v1/storage ----

type storageDirDTO struct {
	StorageDir
	FreeBytes *uint64 `json:"free_bytes,omitempty"`
	// TotalBytes is the size of the filesystem; absent when it cannot be read.
	TotalBytes *uint64 `json:"total_bytes,omitempty"`
	Error      string  `json:"error,omitempty"`
	// Volume is the id of the filesystem the directory is on; directories
	// with the same volume share their free space.
	Volume string `json:"volume"`
	// ProjectedNeedBytes and PauseThresholdBytes are those of the volume.
	ProjectedNeedBytes  int64 `json:"projected_need_bytes"`
	PauseThresholdBytes int64 `json:"pause_threshold_bytes"`
}

type storageVolumeDTO struct {
	ID                  string   `json:"id"`
	Roles               []string `json:"roles"`
	FreeBytes           *int64   `json:"free_bytes,omitempty"`
	PauseThresholdBytes int64    `json:"pause_threshold_bytes"`
	ProjectedNeedBytes  int64    `json:"projected_need_bytes"`
	IntakePaused        bool     `json:"intake_paused"`
	// SeedingBytes is what the seeding torrents hold on the volume (GONZBD-229): their own files in the
	// incomplete folder. The output published from them by hard link is the same data and adds
	// nothing; it is counted here once.
	SeedingBytes int64 `json:"seeding_bytes"`
}

// seedingTotalsDTO is the seeding torrents' share of the storage.
type seedingTotalsDTO struct {
	Jobs  int   `json:"jobs"`
	Bytes int64 `json:"bytes"`
}

// seedingBytes returns the bytes the seeding torrents hold, in all and per volume id.
func (s *storageService) seedingBytes(ctx context.Context) (seedingTotalsDTO, map[string]int64) {
	var tot seedingTotalsDTO
	by := map[string]int64{}
	recs, err := s.a.jobs.Seeds(ctx, job.SeedSeeding)
	if err != nil || len(recs) == 0 {
		return tot, by
	}
	vols := s.volumes()
	for _, rec := range recs {
		tot.Jobs++
		tot.Bytes += rec.Size
		dev, err := storage.DeviceID(rec.Dir)
		if err != nil {
			continue
		}
		for _, v := range vols {
			if v.DevKnown && v.Dev == dev {
				by[v.ID] += rec.Size
				break
			}
		}
	}
	return tot, by
}

func (a *API) getStorage(w http.ResponseWriter, r *http.Request) {
	s := a.stor
	fc, err := s.forecast(r.Context(), 0, time.Minute)
	if err != nil {
		a.fail(w, err)
		return
	}
	seedTotal, seedBy := s.seedingBytes(r.Context())
	vols := make([]storageVolumeDTO, 0, len(fc.Volumes))
	byRole := map[string]storage.VolumeForecast{}
	for _, v := range fc.Volumes {
		vols = append(vols, storageVolumeDTO{
			ID: v.ID, Roles: v.Roles, FreeBytes: v.FreeBytes, PauseThresholdBytes: v.PauseThresholdBytes,
			ProjectedNeedBytes: v.ProjectedNeedBytes, IntakePaused: v.Paused, SeedingBytes: seedBy[v.ID],
		})
		for _, role := range v.Roles {
			byRole[role] = v
		}
	}
	all := a.dirs()
	dirs := make([]storageDirDTO, 0, len(all))
	for _, d := range all {
		v := byRole[d.Role]
		dto := storageDirDTO{StorageDir: d, Volume: v.ID, ProjectedNeedBytes: v.ProjectedNeedBytes, PauseThresholdBytes: v.PauseThresholdBytes}
		if free, err := s.free(d.Path); err != nil {
			dto.Error = "free space is unknown: the directory cannot be read"
		} else {
			dto.FreeBytes = &free
			if total, err := s.total(d.Path); err == nil {
				dto.TotalBytes = &total
			}
		}
		dirs = append(dirs, dto)
	}
	// Unimported is the finished output no app picked up (GONZBD-261): how many jobs and their
	// size from the job records.
	var unimp unimported.Totals
	if a.unimp != nil {
		unimp, _ = a.unimp.Totals(r.Context())
	}
	writeJSON(w, http.StatusOK, struct {
		Dirs       []storageDirDTO    `json:"dirs"`
		Volumes    []storageVolumeDTO `json:"volumes"`
		Intake     intakeDTO          `json:"intake"`
		Unimported unimported.Totals  `json:"unimported"`
		Seeding    seedingTotalsDTO   `json:"seeding"`
	}{dirs, vols, s.intake(r.Context(), fc), unimp, seedTotal})
}

// ---- GET /api/v1/storage/forecast ----

func (s *storageService) getForecast(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	horizon, step := defaultForecastHorizon, time.Duration(0)
	if v := q.Get("horizon"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Minute || d > maxForecastHorizon {
			writeFieldErr(w, "horizon must be a duration between 1m and 24h", "", "horizon")
			return
		}
		horizon = d
	}
	if v := q.Get("step"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Second {
			writeFieldErr(w, "step must be a duration of at least 1s", "", "step")
			return
		}
		step = d
	} else {
		step = max(10*time.Second, (horizon / 90).Round(time.Second))
	}
	fc, err := s.forecast(r.Context(), horizon, step)
	if err != nil {
		s.a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, fc)
}

// ---- the monitor ----

// storageEvent is the payload of topic "storage", keyed by volume id. The bus
// keeps only the newest per key, so a flapping volume is one event per flush.
type storageEvent struct {
	// Kind is intake_paused, intake_resumed, forecast_crossing or
	// forecast_cleared.
	Kind                string     `json:"kind"`
	Volume              string     `json:"volume"`
	Roles               []string   `json:"roles"`
	FreeBytes           int64      `json:"free_bytes"`
	PauseThresholdBytes int64      `json:"pause_threshold_bytes"`
	CrossesAt           *time.Time `json:"crosses_at,omitempty"`
	At                  time.Time  `json:"at"`
}

func (s *storageService) run(ctx context.Context, every time.Duration) {
	s.check(ctx) // seed the state; nothing is announced for how things already are
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.check(ctx)
		}
	}
}

// check compares every volume with what it saw last time and publishes the
// changes: intake paused or resumed (free space crossed the floor) and the
// forecast starting or ceasing to cross it within the default horizon. The
// pause and resume are immediate; the forecast events need the new reading to
// hold for forecastHold and a clear needs the margin (GONZBD-262).
func (s *storageService) check(ctx context.Context) {
	fc, err := s.forecast(ctx, defaultForecastHorizon, time.Minute)
	if err != nil {
		if ctx.Err() == nil {
			s.a.log.Warn("storage monitor: forecast failed", "err", err)
		}
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range fc.Volumes {
		old, seen := s.state[v.ID]
		cur := old
		cur.paused = v.Paused
		reading, ok := forecastReading(v)
		switch {
		case !seen:
			cur.crossing = ok && reading && !v.Paused
		case v.Paused || !ok || reading == old.crossing:
			cur.pendingSince = time.Time{} // nothing to announce, or not decided
		case old.pendingSince.IsZero():
			cur.pendingSince = s.now()
		}
		flipped := false
		if seen && !cur.pendingSince.IsZero() && s.now().Sub(cur.pendingSince) >= forecastHold {
			cur.crossing, cur.pendingSince, flipped = !old.crossing, time.Time{}, true
			if cur.crossing {
				cur.muted = !old.lastCrossing.IsZero() && s.now().Sub(old.lastCrossing) < forecastRenotify
				if !cur.muted {
					cur.lastCrossing = s.now()
				}
			}
		}
		s.state[v.ID] = cur
		if !seen || s.pub == nil {
			continue
		}
		emit := func(kind string) {
			ev := storageEvent{Kind: kind, Volume: v.ID, Roles: v.Roles, PauseThresholdBytes: v.PauseThresholdBytes, CrossesAt: v.CrossesAt, At: s.now()}
			if v.FreeBytes != nil {
				ev.FreeBytes = *v.FreeBytes
			}
			s.pub.Publish("storage", v.ID, ev)
			s.a.noteStorage(ev)
		}
		switch {
		case cur.paused && !old.paused:
			emit("intake_paused")
		case !cur.paused && old.paused:
			emit("intake_resumed")
		case flipped && cur.crossing && !cur.muted:
			emit("forecast_crossing")
		case flipped && !cur.crossing && !old.muted:
			emit("forecast_cleared")
		}
	}
}

// ---- POST /api/v1/storage/cleanup ----

type cleanupRequest struct {
	// DryRun lists the orphans and removes nothing. It defaults to true: a
	// request has to say dry_run=false to delete.
	DryRun *bool `json:"dry_run"`
	// Paths selects what to remove when applying: exactly paths from a dry
	// run's list that are still orphans.
	Paths []string `json:"paths"`
}

type cleanupSkip struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type cleanupResponse struct {
	DryRun     bool             `json:"dry_run"`
	Orphans    []storage.Orphan `json:"orphans"`
	TotalBytes int64            `json:"total_bytes"`
	Removed    []storage.Orphan `json:"removed,omitempty"`
	FreedBytes int64            `json:"freed_bytes,omitempty"`
	Skipped    []cleanupSkip    `json:"skipped,omitempty"`
	Errors     []string         `json:"errors,omitempty"`
}

// find lists the orphans now. A job counts as owning its directory in every
// state, including failed and cancelled: their files are kept for a retry.
func (s *storageService) find(ctx context.Context) ([]storage.Orphan, error) {
	var roots []storage.OrphanRoot
	for _, d := range s.a.dirs() {
		switch d.Role {
		case "incomplete":
			// The folders jobs started in before the setting changed are
			// scanned too: what a job owns there is not an orphan.
			paths := []string{d.Path}
			if s.a.folders != nil {
				paths = s.a.incompleteRoots()
			}
			for _, p := range paths {
				roots = append(roots, storage.OrphanRoot{Role: d.Role, Path: p})
			}
		case "temp", "complete":
			roots = append(roots, storage.OrphanRoot{Role: d.Role, Path: d.Path})
		}
	}
	found, err := storage.FindOrphans(storage.OrphanScan{
		Roots: roots, MinAge: cleanupMinAge, Now: s.now(),
		Owned: func(name string) bool {
			_, err := s.a.jobs.Get(ctx, name)
			return !errors.Is(err, job.ErrNotFound) // when in doubt, it is owned
		},
	})
	if found == nil {
		found = []storage.Orphan{}
	}
	return found, err
}

func (s *storageService) postCleanup(w http.ResponseWriter, r *http.Request) {
	var req cleanupRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	dry := req.DryRun == nil || *req.DryRun
	if !dry && len(req.Paths) == 0 {
		writeFieldErr(w, "paths is required to apply a cleanup: send the list a dry run returned", "", "paths")
		return
	}
	found, err := s.find(r.Context())
	resp := cleanupResponse{DryRun: dry, Orphans: found}
	if err != nil {
		resp.Errors = append(resp.Errors, err.Error())
	}
	if !dry {
		removed, skipped, rerr := storage.RemoveOrphans(found, req.Paths)
		for _, o := range removed {
			resp.FreedBytes += o.Bytes
			s.a.log.Info("storage cleanup removed an orphan", slog.String("path", o.Path), slog.String("role", o.Role), slog.Int64("bytes", o.Bytes))
		}
		resp.Removed = removed
		for p, reason := range skipped {
			resp.Skipped = append(resp.Skipped, cleanupSkip{Path: p, Reason: reason})
		}
		slices.SortFunc(resp.Skipped, func(a, b cleanupSkip) int { return strings.Compare(a.Path, b.Path) })
		if rerr != nil {
			resp.Errors = append(resp.Errors, rerr.Error())
		}
		resp.Orphans, _ = s.find(r.Context()) // what is left
	}
	for _, o := range resp.Orphans {
		resp.TotalBytes += o.Bytes
	}
	writeJSON(w, http.StatusOK, resp)
}
