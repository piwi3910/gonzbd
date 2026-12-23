package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"

	"github.com/piwi3910/gonzbd/internal/job"
)

// Torrent jobs (GONZBD-228). The detail of a torrent job lists its files (which ones are selected and how
// far each is verified), and its sequential flag can be changed while it runs.

// TorrentControl is what the API needs from the torrent downloader: to change the download order of a
// running job and to read how far its files are verified. Both may be absent for a job that is not
// running.
type TorrentControl interface {
	SetSequential(id string, on bool)
	FileProgress(id string) map[int]int64
}

type torrentFileDTO struct {
	Index    int    `json:"index"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	Selected bool   `json:"selected"`
	// Done is the verified bytes of the file: pieces count only after their hash was checked.
	Done int64 `json:"done"`
}

// torrentDTO is the "torrent" part of a job's detail; it is absent for a job of another kind.
type torrentDTO struct {
	InfoHash   string           `json:"info_hash"`
	Sequential bool             `json:"sequential"`
	Files      []torrentFileDTO `json:"files"`
	// Seeding is the state of the upload of a finished torrent (GONZBD-229); absent for a job that never seeded.
	Seeding *seedingDTO `json:"seeding,omitempty"`
}

func (a *API) torrentRoutes(h func(string, http.HandlerFunc)) {
	h("PATCH /api/v1/jobs/{id}/torrent", a.patchTorrent)
}

// torrentOf builds the torrent part of the detail of j; nil when j is not a torrent job.
func (a *API) torrentOf(ctx context.Context, j job.Job) *torrentDTO {
	if j.Kind != job.KindTorrent {
		return nil
	}
	src, err := a.jobs.TorrentSource(ctx, j.ID)
	if err != nil {
		return nil
	}
	out := &torrentDTO{InfoHash: src.InfoHash, Sequential: src.Sequential, Files: make([]torrentFileDTO, 0, len(src.Files))}
	var live map[int]int64
	if a.torrent != nil {
		live = a.torrent.FileProgress(j.ID)
	}
	finished := j.State == job.Completed
	for _, f := range src.Files {
		sel := src.Selected == nil || slices.Contains(src.Selected, f.Index)
		d := live[f.Index]
		if finished && sel {
			d = f.Size
		}
		out.Files = append(out.Files, torrentFileDTO{Index: f.Index, Path: f.Path, Size: f.Size, Selected: sel, Done: min(d, f.Size)})
	}
	out.Seeding = a.seedingOf(ctx, j)
	return out
}

func (a *API) patchTorrent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Sequential *bool `json:"sequential"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil || body.Sequential == nil {
		writeErr(w, http.StatusBadRequest, "nothing to change", `send "sequential": true or false`)
		return
	}
	j, err := a.jobs.Get(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	if j.Kind != job.KindTorrent {
		writeErr(w, http.StatusConflict, "not a torrent", "only a torrent job has a download order")
		return
	}
	if !editable(j.State) {
		writeErr(w, http.StatusConflict, "job is finished", "the download order of a finished job cannot change")
		return
	}
	if err := a.jobs.SetTorrentSequential(r.Context(), id, *body.Sequential); err != nil {
		if errors.Is(err, job.ErrNoTorrentSource) {
			writeErr(w, http.StatusConflict, "not a torrent", "only a torrent job has a download order")
			return
		}
		a.fail(w, err)
		return
	}
	if a.torrent != nil {
		a.torrent.SetSequential(id, *body.Sequential)
	}
	a.publish(r.Context(), id)
	j, err = a.jobs.Get(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.torrentOf(r.Context(), j))
}
