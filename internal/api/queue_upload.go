package api

import (
	"context"
	"slices"
	"strings"

	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// Upload and ratio on the queue row (GONZBD-309). A torrent job uploads while it downloads and after
// it, while it seeds; the row and the "job" events carry the same numbers for both. Jobs of another
// kind carry none of these fields.

// stateSeeding is the state of a seeding torrent's row in GET /api/v1/queue?include=seeding. It is not a
// state a job is in: the job is completed and its seeding is a record beside it.
const stateSeeding job.State = "seeding"

// uploadStatsReader is the cheap read of the upload numbers of one torrent; the downloader has it, and
// without it they come from the full live stats.
type uploadStatsReader interface {
	UploadStats(id string) (torrentdl.UploadStats, bool)
}

// uploadStatsOf reads the upload numbers of the torrent of job id from the client.
func (a *API) uploadStatsOf(id string) (torrentdl.UploadStats, bool) {
	if a.torrent == nil {
		return torrentdl.UploadStats{}, false
	}
	if r, ok := a.torrent.(uploadStatsReader); ok {
		return r.UploadStats(id)
	}
	ls, ok := a.torrent.LiveStats(id)
	return torrentdl.UploadStats{Rate: ls.UpRate, Uploaded: ls.Uploaded, Downloaded: ls.Downloaded, Peers: ls.Peers, Seeds: ls.Seeds}, ok
}

// uploadView is the upload part of the row of j; nil when j is not a torrent job.
func (a *API) uploadView(j job.Job) *engine.Upload {
	if j.Kind != job.KindTorrent {
		return nil
	}
	ctx := context.Background()
	u := &engine.Upload{}
	rec, err := a.jobs.Seed(ctx, j.ID)
	seeds := err == nil
	switch {
	case seeds && rec.State == job.SeedSeeding:
		u.UploadedBytes = rec.Uploaded
		if a.seeding != nil {
			if l, ok := a.seeding.Live(j.ID); ok {
				u.UploadedBytes = max(l.Uploaded, rec.Uploaded)
			}
		}
		if rec.Size > 0 {
			u.Ratio = float64(u.UploadedBytes) / float64(rec.Size)
		}
	case seeds:
		// Done seeding: what it uploaded is final, and no goal applies any more.
		u.UploadedBytes = rec.Uploaded
		if rec.Size > 0 {
			u.Ratio = float64(rec.Uploaded) / float64(rec.Size)
		}
		return u
	}
	if st, ok := a.uploadStatsOf(j.ID); ok {
		u.UploadSpeed = st.Rate
		u.Peers, u.Seeds, u.Swarm = st.Peers, st.Seeds, true
		if !seeds { // still downloading: the ratio is over what it has downloaded so far
			u.UploadedBytes = st.Uploaded
			if st.Downloaded > 0 {
				u.Ratio = float64(st.Uploaded) / float64(st.Downloaded)
			}
		}
	}
	if a.seeding != nil {
		p := a.seeding.Policy(ctx, j)
		u.RatioLimit, u.MinutesLimit = p.Ratio, p.Minutes
	}
	return u
}

// seedingRows are the torrents that seed right now as queue rows with state "seeding", for
// ?include=seeding. They follow the whole queue: their position starts after its last job. A row
// answers to the same filters as a queue row (search, category, owner, kind) and to the state filter
// when it names "seeding".
func (a *API) seedingRows(ctx context.Context, f job.ListFilter, states []job.State, base int) ([]queueJobDTO, error) {
	if len(states) > 0 && !slices.Contains(states, stateSeeding) {
		return nil, nil
	}
	if len(f.Kinds) > 0 && !slices.Contains(f.Kinds, job.KindTorrent) {
		return nil, nil
	}
	recs, err := a.jobs.Seeds(ctx, job.SeedSeeding)
	if err != nil {
		return nil, err
	}
	names := a.ownerNames(ctx)
	var out []queueJobDTO
	for _, rec := range recs {
		j, err := a.jobs.Get(ctx, rec.JobID)
		if err != nil || j.Kind != job.KindTorrent {
			continue
		}
		if (f.Category != "" && j.Category != f.Category) || (f.Owner != nil && j.OwnerID != *f.Owner) ||
			(f.Search != "" && !strings.Contains(strings.ToLower(j.Name), strings.ToLower(f.Search))) {
			continue
		}
		d := a.toQueueDTO(j, base+len(out))
		d.State = stateSeeding
		d.BytesDone, d.BytesTotal, d.Progress = j.Bytes, j.Bytes, 1
		d.Owner = names[j.OwnerID]
		out = append(out, d)
	}
	a.fillQueueFacts(ctx, out)
	return out, nil
}

// jobEventDTO is the data of a "jobs" event of a torrent job: the job with its upload numbers.
type jobEventDTO struct {
	jobDTO
	*engine.Upload
}

// jobEvent is the data of the "jobs" event of j: the job, and for a torrent job its upload numbers too.
func (a *API) jobEvent(j job.Job) any {
	if u := a.uploadView(j); u != nil {
		return jobEventDTO{jobDTO: toDTO(j), Upload: u}
	}
	return toDTO(j)
}
