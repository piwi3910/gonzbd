package qbitapi

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/settings"
)

func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

func decodeFiles(raw string) ([]job.TorrentFileInfo, error) {
	var fs []job.TorrentFileInfo
	if raw == "" {
		return nil, nil
	}
	if err := json.Unmarshal([]byte(raw), &fs); err != nil {
		return nil, err
	}
	return fs, nil
}

// qBittorrent's states, by the names of Web API 2.11 (qBittorrent 5).
const (
	stateQueuedDL   = "queuedDL"
	stateMetaDL     = "metaDL"
	stateDownloding = "downloading"
	stateStalledDL  = "stalledDL"
	stateStoppedDL  = "stoppedDL"
	stateChecking   = "checkingDL"
	stateMoving     = "moving"
	stateUploading  = "uploading"
	stateStalledUP  = "stalledUP"
	stateStoppedUP  = "stoppedUP"
	stateError      = "error"
)

// unknownETA is the eta qBittorrent sends when it is not known, and for a finished torrent.
const unknownETA = 8640000

// torrentInfo is one element of the torrents/info list. The fields are those Sonarr and Radarr read
// (docs/compatibility.md) and the few that every qBittorrent client shows.
type torrentInfo struct {
	AddedOn                  int64   `json:"added_on"`
	AmountLeft               int64   `json:"amount_left"`
	Category                 string  `json:"category"`
	CompletionOn             int64   `json:"completion_on"`
	ContentPath              string  `json:"content_path"`
	Dlspeed                  int64   `json:"dlspeed"`
	Downloaded               int64   `json:"downloaded"`
	ETA                      int64   `json:"eta"`
	Hash                     string  `json:"hash"`
	InactiveSeedingTimeLimit int64   `json:"inactive_seeding_time_limit"`
	LastActivity             int64   `json:"last_activity"`
	Name                     string  `json:"name"`
	Progress                 float64 `json:"progress"`
	Ratio                    float64 `json:"ratio"`
	RatioLimit               float64 `json:"ratio_limit"`
	SavePath                 string  `json:"save_path"`
	SeedingTime              int64   `json:"seeding_time"`
	SeedingTimeLimit         int64   `json:"seeding_time_limit"`
	Size                     int64   `json:"size"`
	State                    string  `json:"state"`
	Tags                     string  `json:"tags"`
	TotalSize                int64   `json:"total_size"`
	Uploaded                 int64   `json:"uploaded"`
}

// entry is a torrent job with what the API knows beside it.
type entry struct {
	j   job.Job
	row Row
}

// snapshot is the torrent jobs of one request, by info hash.
type snapshot struct {
	list   []entry
	byHash map[string]entry
	byID   map[string]entry
	cats   []categories.Category
	maps   []settings.PathMapping
}

func (a *API) snapshot(ctx context.Context) (*snapshot, error) {
	rows, err := a.o.Store.Rows(ctx)
	if err != nil {
		return nil, err
	}
	js, err := a.o.Jobs.List(ctx, job.ListFilter{Kinds: []job.Kind{job.KindTorrent}, Archived: job.ArchiveHide})
	if err != nil {
		return nil, err
	}
	cats, err := a.o.Categories.List(ctx)
	if err != nil {
		return nil, err
	}
	s := &snapshot{byHash: map[string]entry{}, byID: map[string]entry{}, cats: cats, maps: a.mappings(ctx)}
	for _, j := range js {
		row, ok := rows[j.ID]
		if !ok {
			continue // cancelled, or a torrent job without its source row
		}
		e := entry{j: j, row: row}
		s.list = append(s.list, e)
		s.byID[j.ID] = e
		if row.InfoHash != "" {
			s.byHash[strings.ToLower(row.InfoHash)] = e
		}
	}
	return s, nil
}

// pick returns the entries named by a hashes parameter: "all", or hashes separated by "|". Unknown
// hashes are skipped.
func (s *snapshot) pick(hashes string) []entry {
	hashes = strings.TrimSpace(hashes)
	if strings.EqualFold(hashes, "all") {
		return s.list
	}
	var out []entry
	seen := map[string]bool{}
	for _, h := range strings.Split(hashes, "|") {
		h = strings.ToLower(strings.TrimSpace(h))
		if e, ok := s.byHash[h]; ok && !seen[h] {
			seen[h] = true
			out = append(out, e)
		}
	}
	return out
}

// category finds the category of a job by its label.
func (s *snapshot) category(label string) categories.Category {
	for _, c := range s.cats {
		if c.Name == label || (label != "" && strings.EqualFold(c.Name, label)) {
			return c
		}
	}
	return s.cats[0]
}

// savePath is the folder a job's output is in: the parent of the published output, or where it will
// be published (the completed folder and the category's destination).
func (a *API) savePath(s *snapshot, e entry) string {
	p := filepath.Join(a.complete(), e.j.OutputDir)
	if e.row.OutputPath != "" {
		p = filepath.Dir(e.row.OutputPath)
	}
	return settings.MapPath(s.maps, p)
}

// contentPath is where the torrent's content is: the published output (what Sonarr and Radarr import
// from), or where it will be.
func (a *API) contentPath(s *snapshot, e entry) string {
	p := filepath.Join(a.complete(), e.j.OutputDir, e.j.Name)
	if e.row.OutputPath != "" {
		p = e.row.OutputPath
	}
	return settings.MapPath(s.maps, p)
}

// mappings reads the path mappings of Settings (Integrations), the ones the SABnzbd API applies to the
// paths it reports: gonzbd's folder as the application sees it.
func (a *API) mappings(ctx context.Context) []settings.PathMapping {
	if a.o.Mappings == nil {
		return nil
	}
	return a.o.Mappings(ctx)
}

func inPostProcess(s job.State) bool {
	switch s {
	case job.Verifying, job.Repairing, job.Extracting, job.Finalizing:
		return true
	}
	return false
}

// stateOf maps a job and its seeding record to the state qBittorrent would show.
//
//	queued, waiting for space           queuedDL
//	downloading, magnet metadata        metaDL
//	downloading                         downloading, or stalledDL while nothing arrives
//	verifying, repairing                checkingDL (not finished: the output is not published)
//	extracting, finalizing              moving
//	paused                              stoppedDL
//	completed, seeding                  uploading, or stalledUP with no peer
//	completed, seeding over or none     stoppedUP (what Sonarr and Radarr remove after the import)
//	failed                              error
func (a *API) stateOf(e entry, prog progress, live liveSeed) string {
	switch j := e.j; j.State {
	case job.Submitted, job.FetchingNZB, job.Queued, job.WaitingForSpace:
		return stateQueuedDL
	case job.Paused:
		return stateStoppedDL
	case job.Downloading:
		switch {
		case e.row.NoMeta:
			return stateMetaDL
		case prog.known && prog.speed == 0:
			return stateStalledDL
		}
		return stateDownloding
	case job.Verifying, job.Repairing:
		return stateChecking
	case job.Extracting, job.Finalizing:
		return stateMoving
	case job.Completed:
		if e.row.Seed != nil && e.row.Seed.State == job.SeedSeeding {
			if live.ok && live.peers > 0 {
				return stateUploading
			}
			return stateStalledUP
		}
		return stateStoppedUP
	}
	return stateError
}

type progress struct {
	known       bool
	done, total int64
	speed       int64
	etaSeconds  int64
}

type liveSeed struct {
	ok       bool
	peers    int
	uploaded int64
}

// info builds the torrents/info element of an entry.
func (a *API) info(ctx context.Context, s *snapshot, e entry, global globalSeed) torrentInfo {
	j := e.j
	var prog progress
	if a.o.Progress != nil && (j.State == job.Downloading) {
		if p, ok := a.o.Progress.Progress(j.ID); ok {
			prog = progress{known: true, done: p.BytesDone, total: p.BytesTotal, speed: p.Speed, etaSeconds: int64(p.ETA / time.Second)}
		}
	}
	var live liveSeed
	size := j.Bytes
	seed := e.row.Seed
	if seed != nil && size == 0 {
		size = seed.Size
	}
	uploaded, seedingTime := int64(0), int64(0)
	if seed != nil {
		uploaded = seed.Uploaded
		end := a.now()
		if !seed.EndedAt.IsZero() {
			end = seed.EndedAt
		}
		if !seed.StartedAt.IsZero() {
			seedingTime = max(int64(end.Sub(seed.StartedAt)/time.Second), 0)
		}
		if seed.State == job.SeedSeeding && a.o.Seeding != nil {
			if l, ok := a.o.Seeding.Live(j.ID); ok {
				live = liveSeed{ok: true, peers: l.Peers, uploaded: l.Uploaded}
				uploaded = max(uploaded, l.Uploaded)
			}
		}
	}
	state := a.stateOf(e, prog, live)

	done := int64(0)
	switch {
	case j.State == job.Completed, inPostProcess(j.State):
		done = size
	case prog.known:
		done = min(prog.done, size)
		if size == 0 {
			done = prog.done
		}
	}
	frac := 0.0
	if size > 0 {
		frac = float64(done) / float64(size)
	}
	eta := int64(unknownETA)
	if j.State == job.Downloading && prog.known && prog.etaSeconds > 0 {
		eta = prog.etaSeconds
	}
	ratio := 0.0
	if seed != nil && seed.Size > 0 {
		ratio = float64(uploaded) / float64(seed.Size)
	}
	ratioLimit, timeLimit := a.limits(ctx, s, e, global)
	completion := int64(-1)
	if j.State == job.Completed {
		completion = j.UpdatedAt.Unix()
	}
	speed := int64(0)
	if state == stateDownloding {
		speed = prog.speed
	}
	return torrentInfo{
		AddedOn: j.CreatedAt.Unix(), AmountLeft: max(size-done, 0), Category: label(j.Category), CompletionOn: completion,
		ContentPath: a.contentPath(s, e), Dlspeed: speed, Downloaded: done, ETA: eta, Hash: strings.ToLower(e.row.InfoHash),
		InactiveSeedingTimeLimit: -1, LastActivity: j.UpdatedAt.Unix(), Name: j.Name, Progress: frac, Ratio: ratio,
		RatioLimit: ratioLimit, SavePath: a.savePath(s, e), SeedingTime: seedingTime, SeedingTimeLimit: timeLimit, Size: size, State: state,
		Tags: strings.Join(e.row.Tags, ", "), TotalSize: size, Uploaded: uploaded,
	}
}

// label is the category name a client sees: the default category has none.
func label(c string) string {
	if c == categories.Default {
		return ""
	}
	return c
}

type globalSeed struct{ enabled bool }

// limits returns the per-torrent ratio and seeding time limits a client reads (qBittorrent's
// ratio_limit and seeding_time_limit): -2 follows the global limit of app/preferences, -1 is no limit,
// and the limit of the torrent's category when it has one. A torrent that does not seed (seeding is off,
// or it has no seeding record) reports ratio 0, a limit that is reached at once, which is what lets
// Sonarr and Radarr remove it after the import.
func (a *API) limits(_ context.Context, s *snapshot, e entry, g globalSeed) (ratio float64, minutes int64) {
	if !g.enabled || (e.row.Seed == nil && e.j.State == job.Completed) {
		return 0, -2
	}
	ratio, minutes = -2, -2
	c := s.category(e.j.Category)
	if c.SeedRatio != nil {
		ratio = -1
		if *c.SeedRatio > 0 {
			ratio = *c.SeedRatio
		}
	}
	if c.SeedMinutes != nil {
		minutes = -1
		if *c.SeedMinutes > 0 {
			minutes = int64(*c.SeedMinutes)
		}
	}
	return ratio, minutes
}
