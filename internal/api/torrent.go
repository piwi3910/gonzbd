package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"strconv"

	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/torrentdl"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

// Torrent jobs (GONZBD-228). The detail of a torrent job lists its files (which ones are selected and how
// far each is verified), and its sequential flag can be changed while it runs.

// TorrentControl is what the API needs from the torrent downloader: to change the download order of a
// running job, to read how far its files are verified, and the settings of one torrent (GONZBD-249): its
// trackers, the priority of its files and its limits. Whatever is live is absent for a job that is not
// running; the rest is recorded with the job and applies when it runs.
type TorrentControl interface {
	SetSequential(id string, on bool)
	FileProgress(id string) map[int]int64
	Trackers(ctx context.Context, id string) ([]torrentdl.Tracker, error)
	EditTrackers(ctx context.Context, id string, edit func(torrentmeta.Tiers) (torrentmeta.Tiers, error)) error
	Reannounce(id string) bool
	// Live says whether the torrent of the job is in the client (downloading or seeding).
	Live(id string) bool
	// LiveStats is the peers, rates, availability and piece map of the torrent while it is in the client.
	LiveStats(id string) (torrentdl.LiveStats, bool)
	// Active lists every torrent in the client, downloading or seeding, with its peers and bytes moved.
	Active() []torrentdl.Active
	// PeerCountries counts the live peers of every torrent by country, placing each address with lookup and
	// keeping none (GONZBD-333).
	PeerCountries(lookup func(netip.Addr) string) []torrentdl.PeerCountry
	SetFilePriorities(ctx context.Context, id string, changes map[int]torrentdl.FilePriority) error
	SetJobLimits(ctx context.Context, id string, up int64, maxPeers int) error
}

type torrentFileDTO struct {
	Index    int    `json:"index"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	Selected bool   `json:"selected"`
	// Priority is skip (the file is not selected), low, normal or high.
	Priority string `json:"priority"`
	// Done is the verified bytes of the file: pieces count only after their hash was checked.
	Done int64 `json:"done"`
}

// torrentDTO is the "torrent" part of a job's detail; it is absent for a job of another kind.
type torrentDTO struct {
	InfoHash   string           `json:"info_hash"`
	Sequential bool             `json:"sequential"`
	Files      []torrentFileDTO `json:"files"`
	// UploadLimit is the torrent's own upload limit in bytes per second and MaxPeers its own maximum of peers;
	// 0 is none: the limits of the client apply (GONZBD-249). The download limit is the job's speed_limit.
	UploadLimit int64 `json:"upload_limit"`
	MaxPeers    int   `json:"max_peers"`
	// Seeding is the state of the upload of a finished torrent (GONZBD-229); absent for a job that never seeded.
	Seeding *seedingDTO `json:"seeding,omitempty"`
	// Live is what the torrent does now; absent while it is not in the client (queued, paused, finished).
	Live *torrentLiveDTO `json:"live,omitempty"`
}

// torrentLiveDTO is the live part of a torrent's detail: the numbers move with the queue's refresh.
type torrentLiveDTO struct {
	Peers int `json:"peers"`
	Seeds int `json:"seeds"`
	// DownloadRate and UploadRate are bytes per second.
	DownloadRate int64 `json:"download_rate"`
	UploadRate   int64 `json:"upload_rate"`
	// DownloadedBytes and UploadedBytes are what moved since the torrent entered the client; Ratio is the
	// second over the first (0 before anything downloaded).
	DownloadedBytes int64   `json:"downloaded_bytes"`
	UploadedBytes   int64   `json:"uploaded_bytes"`
	Ratio           float64 `json:"ratio"`
	// Availability is the full copies the connected peers hold together.
	Availability float64 `json:"availability"`
	Pieces       int     `json:"pieces"`
	PiecesDone   int     `json:"pieces_done"`
	// PieceMap has a cell per bucket of the wanted pieces: the percentage verified, -1 for a bucket
	// without wanted pieces. It is empty while the torrent only seeds.
	PieceMap []int `json:"piece_map"`
}

func (a *API) torrentRoutes(h func(string, http.HandlerFunc)) {
	h("PATCH /api/v1/jobs/{id}/torrent", a.patchTorrent)
	a.torrentTrackerRoutes(h)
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
	out := &torrentDTO{InfoHash: src.InfoHash, Sequential: src.Sequential, Files: make([]torrentFileDTO, 0, len(src.Files)), UploadLimit: src.UpLimit, MaxPeers: src.MaxPeers}
	var live map[int]int64
	if a.torrent != nil {
		live = a.torrent.FileProgress(j.ID)
	}
	finished := j.State == job.Completed
	for _, f := range src.Files {
		prio := torrentdl.PriorityOf(src.Selected, src.Priorities, f.Index)
		sel := prio != torrentdl.PrioSkip
		d := live[f.Index]
		if finished && sel {
			d = f.Size
		}
		out.Files = append(out.Files, torrentFileDTO{Index: f.Index, Path: f.Path, Size: f.Size, Selected: sel, Priority: string(prio), Done: min(d, f.Size)})
	}
	out.Seeding = a.seedingOf(ctx, j)
	if a.torrent != nil {
		if ls, ok := a.torrent.LiveStats(j.ID); ok {
			l := &torrentLiveDTO{Peers: ls.Peers, Seeds: ls.Seeds, DownloadRate: ls.DownRate, UploadRate: ls.UpRate,
				DownloadedBytes: ls.Downloaded, UploadedBytes: ls.Uploaded, Availability: ls.Availability,
				Pieces: ls.Pieces, PiecesDone: ls.PiecesDone, PieceMap: ls.Map}
			if l.PieceMap == nil {
				l.PieceMap = []int{}
			}
			if ls.Downloaded > 0 {
				l.Ratio = float64(ls.Uploaded) / float64(ls.Downloaded)
			}
			out.Live = l
		}
	}
	return out
}

// patchTorrentBody is the body of PATCH /api/v1/jobs/{id}/torrent. A field that is absent is left alone.
type patchTorrentBody struct {
	Sequential *bool `json:"sequential"`
	// FilePriorities maps the index of a file (as a string) to skip, low, normal or high (GONZBD-249).
	FilePriorities map[string]string `json:"file_priorities"`
	// UploadLimit is the torrent's own upload limit in bytes per second, MaxPeers its own maximum of peers;
	// null or 0 removes it.
	UploadLimit json.RawMessage `json:"upload_limit"`
	MaxPeers    json.RawMessage `json:"max_peers"`
}

func (a *API) patchTorrent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body patchTorrentBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil || (body.Sequential == nil && body.FilePriorities == nil && body.UploadLimit == nil && body.MaxPeers == nil) {
		writeErr(w, http.StatusBadRequest, "nothing to change", `send "sequential", "file_priorities", "upload_limit" or "max_peers"`)
		return
	}
	j, ok := a.torrentJob(w, r, id)
	if !ok {
		return
	}
	// Everything is checked before anything is changed.
	var prios map[int]torrentdl.FilePriority
	if body.FilePriorities != nil {
		if prios, ok = parsePriorities(w, body.FilePriorities); !ok {
			return
		}
	}
	src, err := a.jobs.TorrentSource(r.Context(), id)
	if err != nil {
		a.torrentFail(w, err)
		return
	}
	up, peers := src.UpLimit, src.MaxPeers
	limits := body.UploadLimit != nil || body.MaxPeers != nil
	if body.UploadLimit != nil {
		if up, ok = parseCount(w, "upload_limit", body.UploadLimit, 1<<40, "bytes per second"); !ok {
			return
		}
	}
	if body.MaxPeers != nil {
		var n int64
		if n, ok = parseCount(w, "max_peers", body.MaxPeers, torrentdl.MaxPeersLimit, "peers"); !ok {
			return
		}
		peers = int(n)
	}
	if (body.Sequential != nil || prios != nil) && !editable(j.State) {
		writeErr(w, http.StatusConflict, "job is finished", "the download order and the files of a finished job cannot change")
		return
	}
	if a.torrent == nil && (prios != nil || limits) {
		writeErr(w, http.StatusConflict, "torrents are off", "this build does not download torrents")
		return
	}
	if prios != nil {
		if err := a.torrent.SetFilePriorities(r.Context(), id, prios); err != nil {
			a.torrentFail(w, err)
			return
		}
	}
	if limits {
		if err := a.torrent.SetJobLimits(r.Context(), id, up, peers); err != nil {
			a.torrentFail(w, err)
			return
		}
	}
	if body.Sequential != nil {
		if err := a.jobs.SetTorrentSequential(r.Context(), id, *body.Sequential); err != nil {
			a.torrentFail(w, err)
			return
		}
		if a.torrent != nil {
			a.torrent.SetSequential(id, *body.Sequential)
		}
	}
	a.publish(r.Context(), id)
	j, err = a.jobs.Get(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a.torrentOf(r.Context(), j))
}

// torrentJob loads the job of a torrent route and refuses a job that is not a torrent. The ownership of
// the job was checked in front of the route.
func (a *API) torrentJob(w http.ResponseWriter, r *http.Request, id string) (job.Job, bool) {
	j, err := a.jobs.Get(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return job.Job{}, false
	}
	if j.Kind != job.KindTorrent {
		writeErr(w, http.StatusConflict, "not a torrent", "only a torrent job has these settings")
		return job.Job{}, false
	}
	return j, true
}

func parsePriorities(w http.ResponseWriter, in map[string]string) (map[int]torrentdl.FilePriority, bool) {
	out := make(map[int]torrentdl.FilePriority, len(in))
	for k, v := range in {
		i, err := strconv.Atoi(k)
		if err != nil || i < 0 {
			fieldErr(w, "file_priorities", "invalid file_priorities", "the keys are the indexes of the files")
			return nil, false
		}
		switch p := torrentdl.FilePriority(v); p {
		case torrentdl.PrioSkip, torrentdl.PrioLow, torrentdl.PrioNormal, torrentdl.PrioHigh:
			out[i] = p
		default:
			fieldErr(w, "file_priorities", "invalid file_priorities", "a priority is skip, low, normal or high")
			return nil, false
		}
	}
	return out, true
}

// parseCount reads a whole number from 0 to max, or null (0).
func parseCount(w http.ResponseWriter, field string, raw json.RawMessage, limit int64, unit string) (int64, bool) {
	if string(raw) == "null" {
		return 0, true
	}
	var v int64
	if err := json.Unmarshal(raw, &v); err != nil || v < 0 || v > limit {
		fieldErr(w, field, "invalid "+field, "send a whole number of "+unit+" from 0 to "+strconv.FormatInt(limit, 10)+", 0 or null for none")
		return 0, false
	}
	return v, true
}

// torrentFail maps an error of the torrent settings to a response.
func (a *API) torrentFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, job.ErrNoTorrentSource):
		writeErr(w, http.StatusConflict, "not a torrent", "only a torrent job has these settings")
	case errors.Is(err, torrentdl.ErrFilesUnknown):
		writeErr(w, http.StatusConflict, "files not known yet", "the files of the torrent are known once its metadata has arrived")
	case errors.Is(err, torrentdl.ErrNoSuchFile):
		fieldErr(w, "file_priorities", "no such file", "the torrent has no file with that index")
	case errors.Is(err, torrentdl.ErrAllSkipped):
		fieldErr(w, "file_priorities", "no file left", "at least one file must be downloaded")
	case errors.Is(err, torrentdl.ErrTooLate):
		writeErr(w, http.StatusConflict, "download complete", "every wanted piece is already downloaded")
	case errors.Is(err, torrentdl.ErrBadLimit):
		fieldErr(w, "upload_limit", "invalid limit", err.Error())
	case errors.Is(err, torrentmeta.ErrTrackerInvalid):
		fieldErr(w, "url", "invalid tracker", err.Error())
	case errors.Is(err, torrentmeta.ErrTrackerDuplicate):
		writeErr(w, http.StatusConflict, "duplicate tracker", "the torrent already has this tracker")
	case errors.Is(err, torrentmeta.ErrTrackerLimit):
		writeErr(w, http.StatusConflict, "too many trackers", err.Error())
	case errors.Is(err, torrentmeta.ErrTrackerNotFound):
		writeErr(w, http.StatusNotFound, "tracker not found", "the torrent has no such tracker")
	case errors.Is(err, torrentmeta.ErrTrackerAmbiguous):
		writeErr(w, http.StatusConflict, "ambiguous tracker", "more than one tracker has this address")
	default:
		a.fail(w, err)
	}
}
