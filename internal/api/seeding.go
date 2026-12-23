package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/seeding"
)

// Seeding of finished torrents (GONZBD-229). A torrent job is completed from its publish on, and its
// own files keep uploading until a ratio or seed time limit, or the user, ends it. The state is a
// record beside the job (state "seeding" or "done"), not a state of the job.

// SeedingControl is what the API needs from the seeding manager.
type SeedingControl interface {
	// Keeps reports whether a torrent job seeds once it is published.
	Keeps(ctx context.Context, j job.Job) bool
	// Policy is the limits that apply to j: its category's, else the global ones.
	Policy(ctx context.Context, j job.Job) seeding.Policy
	// Stop ends the seeding of a job and, when remove is set, removes its seeding copy.
	Stop(ctx context.Context, id string, remove bool) error
	// Live is the state of a job that seeds right now.
	Live(id string) (seeding.Live, bool)
}

// seedingDTO is the seeding of a torrent job: absent for a job that never seeded.
type seedingDTO struct {
	// State is "seeding" while the job uploads and "done" once it stopped.
	State string `json:"state"`
	// Reason is why it stopped: ratio, time, user, removed or missing; absent while it seeds.
	Reason        string  `json:"reason,omitempty"`
	UploadedBytes int64   `json:"uploaded_bytes"`
	SizeBytes     int64   `json:"size_bytes"`
	Ratio         float64 `json:"ratio"`
	// Seconds is how long it has seeded: from the publish until now, or until it stopped.
	Seconds   int64      `json:"seconds"`
	StartedAt time.Time  `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at"`
	Peers     int        `json:"peers"`
	// RatioLimit and MinutesLimit are the limits that apply now (0 is none); zero for a job that is done.
	RatioLimit   float64 `json:"ratio_limit"`
	MinutesLimit int     `json:"minutes_limit"`
}

func (a *API) seedingOf(ctx context.Context, j job.Job) *seedingDTO {
	if j.Kind != job.KindTorrent {
		return nil
	}
	rec, err := a.jobs.Seed(ctx, j.ID)
	if err != nil {
		return nil
	}
	return a.toSeedingDTO(ctx, j, rec)
}

func (a *API) toSeedingDTO(ctx context.Context, j job.Job, rec job.Seed) *seedingDTO {
	d := &seedingDTO{State: rec.State, Reason: rec.Reason, UploadedBytes: rec.Uploaded, SizeBytes: rec.Size, StartedAt: rec.StartedAt}
	end := time.Now()
	if !rec.EndedAt.IsZero() {
		end = rec.EndedAt
		e := rec.EndedAt
		d.EndedAt = &e
	}
	d.Seconds = max(int64(end.Sub(rec.StartedAt)/time.Second), 0)
	if rec.State == job.SeedSeeding && a.seeding != nil {
		if l, ok := a.seeding.Live(j.ID); ok {
			d.UploadedBytes, d.Peers = max(l.Uploaded, rec.Uploaded), l.Peers
		}
		p := a.seeding.Policy(ctx, j)
		d.RatioLimit, d.MinutesLimit = p.Ratio, p.Minutes
	}
	if rec.Size > 0 {
		d.Ratio = float64(d.UploadedBytes) / float64(rec.Size)
	}
	return d
}

func (a *API) seedingRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/seeding", a.listSeeding)
	h("POST /api/v1/jobs/{id}/seeding/stop", a.stopSeeding)
}

type seedingJobDTO struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	// Seeding is the state of its seeding.
	Seeding *seedingDTO `json:"seeding"`
}

// listSeeding serves GET /api/v1/seeding: the torrent jobs that seed right now, the ones that were
// published first at the top.
func (a *API) listSeeding(w http.ResponseWriter, r *http.Request) {
	recs, err := a.jobs.Seeds(r.Context(), job.SeedSeeding)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := make([]seedingJobDTO, 0, len(recs))
	for _, rec := range recs {
		j, err := a.jobs.Get(r.Context(), rec.JobID)
		if err != nil {
			continue
		}
		out = append(out, seedingJobDTO{ID: j.ID, Name: j.Name, Category: j.Category, Seeding: a.toSeedingDTO(r.Context(), j, rec)})
	}
	writeJSON(w, http.StatusOK, struct {
		Total int             `json:"total"`
		Jobs  []seedingJobDTO `json:"jobs"`
	}{len(out), out})
}

// stopSeeding serves POST /api/v1/jobs/{id}/seeding/stop?remove_files=true|false (default true): the
// torrent stops uploading and, unless remove_files is false, the job's seeding copy is removed. The
// published output is never touched.
func (a *API) stopSeeding(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	j, err := a.jobs.Get(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	remove := true
	if v := r.URL.Query().Get("remove_files"); v != "" {
		if remove, err = strconv.ParseBool(v); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid remove_files", "use true or false")
			return
		}
	}
	if a.seeding == nil {
		writeErr(w, http.StatusConflict, "not seeding", "this job does not seed")
		return
	}
	if err := a.seeding.Stop(r.Context(), id, remove); err != nil {
		if errors.Is(err, seeding.ErrNotSeeding) {
			writeErr(w, http.StatusConflict, "not seeding", "this job does not seed")
			return
		}
		a.fail(w, err)
		return
	}
	a.publish(r.Context(), id)
	d := a.seedingOf(r.Context(), j)
	if d == nil {
		writeErr(w, http.StatusConflict, "not seeding", "this job does not seed")
		return
	}
	writeJSON(w, http.StatusOK, d)
}
