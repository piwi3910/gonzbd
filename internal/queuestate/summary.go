package queuestate

import (
	"context"
	"math"
	"slices"
	"time"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/owner"
	"github.com/piwi3910/gonzo/internal/settings"
)

// Blocked names the first job the queue cannot advance and why.
type Blocked struct {
	JobID string    `json:"job_id,omitempty"`
	Name  string    `json:"name,omitempty"`
	State job.State `json:"state,omitempty"`
	// Reason is a machine code: "waiting_for_space", "downloads_paused" or
	// "required_server_down".
	Reason string `json:"reason"`
	Detail string `json:"detail,omitempty"`
	// Until is when a timed pause ends, for "downloads_paused".
	Until *time.Time `json:"until,omitempty"`
}

// Summary is the state of the whole queue.
type Summary struct {
	// Counts is the number of jobs per queue state; every state is present.
	Counts map[job.State]int `json:"counts"`
	Total  int               `json:"total"`
	// BytesTotal is the size of every job in the queue and BytesRemaining
	// what is still to download for the jobs that are not paused or waiting.
	BytesTotal     int64 `json:"bytes_total"`
	BytesRemaining int64 `json:"bytes_remaining"`
	// BytesBlocked is what paused jobs and jobs waiting for space still hold.
	BytesBlocked int64 `json:"bytes_blocked"`
	// Speed is the decoded bytes per second of the running downloads.
	Speed int64 `json:"speed"`
	// ETASeconds and FinishAt are nil while nothing is downloading.
	ETASeconds *int64     `json:"eta_seconds"`
	FinishAt   *time.Time `json:"finish_at"`
	// ActiveDownloads counts downloading jobs, ActivePostProcessing the jobs
	// verifying, repairing, extracting or finalizing.
	ActiveDownloads      int `json:"active_downloads"`
	ActivePostProcessing int `json:"active_postprocessing"`
	// DownloadsPaused mirrors the global pause switch.
	DownloadsPaused bool `json:"downloads_paused"`
	// PausedProtocols are the protocols the user paused one by one (GONZBD-311), as source kinds; empty
	// when none. The tab status and the live summary carry it with the global flag.
	PausedProtocols []string `json:"paused_protocols"`
	NextBlocked     *Blocked `json:"next_blocked"`
}

type dbPart struct {
	totals  map[job.State]job.StateTotal
	waiting *job.Job
	paused  bool
	until   *time.Time
	pausedP []string
}

// active are the states whose bytes still have to be downloaded and count
// towards the ETA.
func activeState(s job.State) bool {
	switch s {
	case job.Submitted, job.FetchingNZB, job.Queued, job.Downloading:
		return true
	}
	return false
}

func blockedState(s job.State) bool { return s == job.Paused || s == job.WaitingForSpace }

func postState(s job.State) bool {
	switch s {
	case job.Verifying, job.Repairing, job.Extracting, job.Finalizing:
		return true
	}
	return false
}

func (t *Tracker) db(ctx context.Context) (dbPart, error) {
	if _, scoped := owner.Scope(ctx); scoped {
		return t.dbRead(ctx) // the cache holds the whole queue's numbers
	}
	t.cmu.Lock()
	defer t.cmu.Unlock()
	if t.cvalid && t.now().Sub(t.cached) < cacheTTL {
		return t.cache, nil
	}
	d, err := t.dbRead(ctx)
	if err != nil {
		return dbPart{}, err
	}
	t.cache, t.cached, t.cvalid = d, t.now(), true
	return d, nil
}

// dbRead reads the database part for the scope of ctx.
func (t *Tracker) dbRead(ctx context.Context) (dbPart, error) {
	totals, err := t.o.Jobs.QueueTotals(ctx)
	if err != nil {
		return dbPart{}, err
	}
	d := dbPart{totals: totals}
	if totals[job.WaitingForSpace].Count > 0 {
		js, err := t.o.Jobs.List(ctx, job.ListFilter{States: []job.State{job.WaitingForSpace}, Limit: 1})
		if err != nil {
			return dbPart{}, err
		}
		if len(js) > 0 {
			d.waiting = &js[0]
		}
	}
	if t.o.Settings != nil {
		if d.paused, err = t.o.Settings.DownloadsPaused(ctx); err != nil {
			return dbPart{}, err
		}
		pp, err := t.o.Settings.ProtocolsPaused(ctx)
		if err != nil {
			return dbPart{}, err
		}
		d.pausedP = pausedList(pp)
		if d.paused {
			if u, ok, err := t.o.Settings.PausedUntil(ctx); err != nil {
				return dbPart{}, err
			} else if ok {
				d.until = &u
			}
		}
	}
	return d, nil
}

// fillInfo reads the size and state of the few tracked jobs the tracker has
// not seen change yet (progress arrives before the first change notice for a
// job that started before the tracker did).
func (t *Tracker) fillInfo(ctx context.Context) {
	var ids []string
	t.mu.Lock()
	for id, e := range t.m {
		if e.jobBytes == 0 {
			ids = append(ids, id)
		}
	}
	t.mu.Unlock()
	ctx = owner.Unscoped(ctx) // the tracker knows every job; Summary filters by owner
	for _, id := range ids {
		j, err := t.o.Jobs.Get(ctx, id)
		if err != nil {
			continue
		}
		t.mu.Lock()
		if e := t.m[id]; e != nil {
			e.state, e.jobBytes = j.State, j.Bytes
			e.owner, e.haveOwner = j.OwnerID, true
		}
		t.mu.Unlock()
	}
}

// fillOwners learns the owner of the tracked jobs whose owner is not known yet.
func (t *Tracker) fillOwners(ctx context.Context) {
	var ids []string
	t.mu.Lock()
	for id, e := range t.m {
		if !e.haveOwner {
			ids = append(ids, id)
		}
	}
	t.mu.Unlock()
	for _, id := range ids {
		o, ok := t.o.Jobs.OwnerOf(ctx, id)
		if !ok {
			continue
		}
		t.mu.Lock()
		if e := t.m[id]; e != nil {
			e.owner, e.haveOwner = o, true
		}
		t.mu.Unlock()
	}
}

// Summary returns the state of the queue.
func (t *Tracker) Summary(ctx context.Context) (Summary, error) {
	d, err := t.db(ctx)
	if err != nil {
		return Summary{}, err
	}
	s := Summary{Counts: make(map[job.State]int, len(job.QueueStates)), DownloadsPaused: d.paused, PausedProtocols: append([]string{}, d.pausedP...)}
	var activeBytes, blockedBytes int64
	for _, st := range job.QueueStates {
		tot := d.totals[st]
		s.Counts[st] = tot.Count
		s.Total += tot.Count
		s.BytesTotal += tot.Bytes
		switch {
		case activeState(st):
			activeBytes += tot.Bytes
		case blockedState(st):
			blockedBytes += tot.Bytes
		}
	}
	s.ActiveDownloads = s.Counts[job.Downloading]
	for st, n := range s.Counts {
		if postState(st) {
			s.ActivePostProcessing += n
		}
	}
	// Replace the declared size of the jobs the engine reported on by what
	// they have left, which excludes recovery volumes it never fetches.
	t.fillInfo(ctx)
	me, scoped := owner.Scope(ctx)
	if scoped {
		t.fillOwners(ctx)
	}
	now := t.now()
	t.mu.Lock()
	for _, e := range t.m {
		if scoped && (!e.haveOwner || e.owner != me) {
			continue
		}
		declared := max(e.jobBytes, e.p.BytesTotal)
		left := max(e.p.BytesTotal-e.p.BytesDone, 0)
		switch {
		case activeState(e.state):
			activeBytes += left - declared
			if e.state == job.Downloading && now.Sub(e.at) <= staleAfter && !e.p.Paused {
				s.Speed += e.p.Speed
			}
		case blockedState(e.state):
			blockedBytes += left - declared
		}
	}
	t.mu.Unlock()
	s.BytesRemaining, s.BytesBlocked = max(activeBytes, 0), max(blockedBytes, 0)
	if s.Speed > 0 && s.BytesRemaining > 0 {
		eta := s.BytesRemaining / s.Speed
		fin := now.Add(time.Duration(eta) * time.Second).UTC()
		s.ETASeconds, s.FinishAt = &eta, &fin
	}
	hold, held := "", false
	if t.o.Hold != nil {
		hold, held = t.o.Hold()
	}
	switch {
	case held && s.Counts[job.Queued]+s.Counts[job.Downloading] > 0:
		s.NextBlocked = &Blocked{Reason: "required_server_down", Detail: hold}
	case d.waiting != nil:
		s.NextBlocked = &Blocked{
			JobID: d.waiting.ID, Name: d.waiting.Name, State: d.waiting.State,
			Reason: "waiting_for_space", Detail: d.waiting.Explanation,
		}
	case d.paused && s.Counts[job.Queued]+s.Counts[job.Downloading] > 0:
		s.NextBlocked = &Blocked{Reason: "downloads_paused", Detail: "downloads are paused", Until: d.until}
	}
	return s, nil
}

// Evaluate publishes a queue.summary event when the queue changed enough
// since the last one: any count, the pause switch or the next blocked job
// changed, or the bytes remaining or the ETA moved by more than 5 percent. It
// does nothing when no progress or job change came in since the last call.
// Run calls it once a second.
func (t *Tracker) Evaluate(ctx context.Context) {
	if !t.dirty.Swap(false) {
		return
	}
	s, err := t.Summary(ctx)
	if err != nil {
		t.dirty.Store(true)
		return
	}
	t.emu.Lock()
	defer t.emu.Unlock()
	if t.haveLast && !changed(t.last, s) {
		return
	}
	t.last, t.haveLast = s, true
	t.published.Add(1)
	if t.o.Bus != nil {
		t.o.Bus.Publish("queue.summary", "global", s)
	}
}

// Run evaluates the summary every second until ctx ends.
func (t *Tracker) Run(ctx context.Context) error {
	tk := time.NewTicker(time.Second)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tk.C:
			t.Evaluate(ctx)
		}
	}
}

func changed(a, b Summary) bool {
	if !slices.Equal(a.PausedProtocols, b.PausedProtocols) || a.DownloadsPaused != b.DownloadsPaused || a.ActiveDownloads != b.ActiveDownloads ||
		a.ActivePostProcessing != b.ActivePostProcessing || a.Total != b.Total {
		return true
	}
	for _, st := range job.QueueStates {
		if a.Counts[st] != b.Counts[st] {
			return true
		}
	}
	if (a.NextBlocked == nil) != (b.NextBlocked == nil) ||
		(a.NextBlocked != nil && (a.NextBlocked.Reason != b.NextBlocked.Reason || a.NextBlocked.JobID != b.NextBlocked.JobID)) {
		return true
	}
	if moved(float64(a.BytesRemaining), float64(b.BytesRemaining)) {
		return true
	}
	if (a.ETASeconds == nil) != (b.ETASeconds == nil) {
		return true
	}
	return a.ETASeconds != nil && moved(float64(*a.ETASeconds), float64(*b.ETASeconds))
}

// moved reports whether b differs from a by more than changeRatio of a.
func moved(a, b float64) bool {
	if a == b {
		return false
	}
	if a == 0 {
		return true
	}
	return math.Abs(b-a) > changeRatio*math.Abs(a)
}

// pausedList lists the paused protocols in the order of job.AllKinds.
func pausedList(p settings.PausedProtocols) (list []string) {
	for _, k := range job.AllKinds {
		if _, ok := p[k]; ok {
			list = append(list, string(k))
		}
	}
	return list
}
