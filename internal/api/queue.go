package api

import (
	"cmp"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/job"
)

// queueJobDTO is a queue entry: the job plus its live progress. The progress
// fields carry the values of the "job" events on /api/v1/events, so a client
// that reloads shows what the stream was showing.
type queueJobDTO struct {
	jobDTO
	// Position is the zero-based place in the whole queue, the number
	// PATCH /api/v1/jobs/{id} takes.
	Position   int     `json:"position"`
	BytesDone  int64   `json:"bytes_done"`
	BytesTotal int64   `json:"bytes_total"`
	Progress   float64 `json:"progress"`
	Speed      int64   `json:"speed"`
	// ETASeconds is null while the job is not downloading or has no speed.
	ETASeconds    *int64  `json:"eta_seconds"`
	Stage         string  `json:"stage"`
	StageProgress float64 `json:"stage_progress"`
	FilesTotal    int     `json:"files_total"`
	FilesDone     int     `json:"files_done"`
	// Remote is where a debrid job's item is at the service while it works on it ("queued",
	// "downloading", "ready"; GONZBD-227), RemotePercent how far; both absent otherwise.
	Remote        string  `json:"remote,omitempty"`
	RemotePercent float64 `json:"remote_percent,omitempty"`
	Health        health  `json:"health"`
	// NeedsSpaceBytes is how much must be freed before a job waiting for
	// space resumes; 0 otherwise.
	NeedsSpaceBytes int64            `json:"needs_space_bytes"`
	ServerBytes     map[string]int64 `json:"server_bytes,omitempty"`
	Source          source           `json:"source"`
	// HeldBy says what keeps the job from downloading (a schedule rule
	// scoped to its category, or too little free space); null when nothing.
	HeldBy *heldBy `json:"held_by"`
	// Duplicate says the job duplicates another one and what was done about
	// it (GONZBD-181); null when it does not.
	Duplicate *duplicateDTO `json:"duplicate"`
	// Forecast is the completion forecast recorded with the job in brief
	// (GONZBD-203); null while none was made. Only the queue list sets it.
	Forecast *queueForecastDTO `json:"forecast"`
	// Order is where the job stands in the order the jobs start in and why, while the queue
	// order is "by user in turn" (GONZBD-253); null otherwise, and for jobs that are not queued.
	Order *orderDTO `json:"order"`
	// Facts are the row's secondary line as data (GONZBD-310): codes with params, per protocol; an empty
	// array when the row has none.
	Facts []factDTO `json:"facts"`
	// The upload side of a torrent job (GONZBD-309): upload_speed, uploaded_bytes, ratio, ratio_limit and
	// minutes_limit; absent for a job of another kind.
	*engine.Upload
}

type health struct {
	OK          int `json:"ok"`
	Missing     int `json:"missing"`
	Recoverable int `json:"recoverable"`
}

type source struct {
	// Kind is "url" for an NZB fetched from a URL and "upload" otherwise.
	Kind string `json:"kind"`
	// Client is the host the NZB was fetched from; empty for an upload.
	Client string `json:"client"`
}

func toSource(j job.Job) source {
	if j.Source == "" {
		return source{Kind: "upload"}
	}
	s := source{Kind: "url"}
	if u, err := url.Parse(j.Source); err == nil {
		s.Client = u.Host
	}
	return s
}

func (a *API) toQueueDTO(j job.Job, pos int) queueJobDTO {
	v := a.qs.View(j)
	p := v.Progress
	d := queueJobDTO{
		jobDTO: toDTO(j), Position: pos,
		BytesDone: p.BytesDone, BytesTotal: p.BytesTotal, Speed: p.Speed, ETASeconds: v.ETASeconds,
		Stage: p.Stage, StageProgress: p.StageProgress, FilesTotal: p.FilesTotal, FilesDone: p.FilesDone,
		Health:          health{OK: p.Health.OK, Missing: p.Health.Missing, Recoverable: p.Health.Recoverable},
		NeedsSpaceBytes: p.NeedsSpaceBytes, ServerBytes: p.ServerBytes, Source: toSource(j),
		HeldBy: a.heldByFor(j), Remote: p.Remote, RemotePercent: p.RemotePercent, Upload: p.Upload,
	}
	if p.BytesTotal > 0 {
		d.Progress = min(float64(p.BytesDone)/float64(p.BytesTotal), 1)
	}
	return d
}

type queueResponse struct {
	Total  int           `json:"total"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
	Jobs   []queueJobDTO `json:"jobs"`
	// Owners are the owners of the jobs in the whole queue and history, for the owner filter
	// (GONZBD-241). Empty for an account of the user role, which sees its own jobs only.
	Owners []ownerDTO `json:"owners"`
	// Kinds are the protocols the filter by protocol offers (GONZBD-275): those with a job, Usenet and
	// those that are set up.
	Kinds []job.Kind `json:"kinds"`
}

// queueStateFilter parses ?state=a,b (repeatable) into queue states.
//
// With allowSeeding, "seeding" is a state too: the one of the rows ?include=seeding adds (GONZBD-309).
func queueStateFilter(r *http.Request, allowSeeding bool) ([]job.State, string) {
	var out []job.State
	for _, v := range r.URL.Query()["state"] {
		for _, s := range strings.Split(v, ",") {
			if s = strings.TrimSpace(s); s == "" {
				continue
			}
			st := job.State(s)
			if !slices.Contains(job.QueueStates, st) && (!allowSeeding || st != stateSeeding) {
				return nil, s
			}
			if !slices.Contains(out, st) {
				out = append(out, st)
			}
		}
	}
	return out, ""
}

// queueSorts are the values of ?sort; a leading "-" reverses the order.
var queueSorts = []string{"position", "priority", "name", "size", "added", "progress", "eta"}

func (a *API) queueList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	include := q.Get("include")
	if include != "" && include != "seeding" {
		writeErr(w, http.StatusBadRequest, "invalid include", "use seeding")
		return
	}
	withSeeding := include == "seeding"
	states, bad := queueStateFilter(r, withSeeding)
	if bad != "" {
		writeErr(w, http.StatusBadRequest, "invalid state", bad+" is not a queue state; use one of "+joinStates(job.QueueStates))
		return
	}
	// The queue states of the filter; "seeding" only picks the seeding rows. A filter of "seeding" alone
	// asks for no queue row.
	queueStates := slices.DeleteFunc(slices.Clone(states), func(s job.State) bool { return s == stateSeeding })
	queueRows := len(states) == 0 || len(queueStates) > 0
	key, desc := strings.TrimPrefix(q.Get("sort"), "-"), strings.HasPrefix(q.Get("sort"), "-")
	if key == "" {
		key = "position"
	}
	if !slices.Contains(queueSorts, key) {
		writeErr(w, http.StatusBadRequest, "invalid sort", "use one of "+strings.Join(queueSorts, ", ")+", optionally with a leading -")
		return
	}
	limit, offset, ok := paging(w, r)
	if !ok {
		return
	}
	f := job.ListFilter{States: job.QueueStates, Search: q.Get("q"), Category: q.Get("category")}
	var ok2 bool
	if f.Owner, ok2 = parseOwner(w, q); !ok2 {
		return
	}
	if f.Kinds, ok2 = parseKinds(w, q); !ok2 {
		return
	}
	if len(queueStates) > 0 {
		f.States = queueStates
	}
	ctx := r.Context()
	var total int
	var err error
	if queueRows {
		if total, err = a.jobs.Count(ctx, f); err != nil {
			a.fail(w, err)
			return
		}
	}
	plain := key == "position" && !desc
	if plain {
		f.Limit, f.Offset = limit, offset
	}
	var js []job.Job
	if queueRows {
		if js, err = a.jobs.List(ctx, f); err != nil {
			a.fail(w, err)
			return
		}
	}
	// Positions are in the whole queue, so a filter needs the full order.
	var order map[string]int
	if len(states) > 0 || q.Get("q") != "" || q.Get("category") != "" || len(f.Kinds) > 0 || !plain {
		ids, err := a.jobs.QueueOrder(ctx)
		if err != nil {
			a.fail(w, err)
			return
		}
		order = make(map[string]int, len(ids))
		for i, id := range ids {
			order[id] = i
		}
	}
	out := make([]queueJobDTO, len(js))
	ids := make([]string, len(js))
	for i, j := range js {
		ids[i] = j.ID
	}
	dups := a.duplicatesOf(ctx, ids)
	briefs := a.forecastBriefs(ctx, ids)
	names := a.ownerNames(ctx)
	for i, j := range js {
		pos := offset + i
		if order != nil {
			pos = order[j.ID]
		}
		out[i] = a.toQueueDTO(j, pos)
		out[i].Owner = names[j.OwnerID]
		out[i].Forecast = settledForecast(briefs[j.ID], j.State, out[i].Health)
		if d, ok := dups[j.ID]; ok {
			out[i].Duplicate = toDuplicateDTO(d)
		}
	}
	a.fillOrder(r, js, out)
	a.fillQueueFacts(ctx, out)
	if withSeeding {
		// Seeding torrents follow the queue, so the page that runs past its end continues with them.
		whole, err := a.jobs.Count(ctx, job.ListFilter{States: job.QueueStates})
		if err != nil {
			a.fail(w, err)
			return
		}
		rows, err := a.seedingRows(ctx, f, states, whole)
		if err != nil {
			a.fail(w, err)
			return
		}
		if plain {
			lo, hi := max(offset-total, 0), max(offset+limit-total, 0)
			out = append(out, rows[min(lo, len(rows)):min(hi, len(rows))]...)
		} else {
			out = append(out, rows...)
		}
		total += len(rows)
	}
	if !plain {
		sortQueue(out, key, desc)
		out = out[min(offset, len(out)):]
		if len(out) > limit {
			out = out[:limit]
		}
	}
	writeJSON(w, http.StatusOK, queueResponse{Total: total, Limit: limit, Offset: offset, Jobs: out, Owners: a.ownerChoices(ctx), Kinds: a.protocolChoices(ctx)})
}

func joinStates(ss []job.State) string {
	parts := make([]string, len(ss))
	for i, s := range ss {
		parts[i] = string(s)
	}
	return strings.Join(parts, ", ")
}

func sortQueue(js []queueJobDTO, key string, desc bool) {
	etaOf := func(d queueJobDTO) int64 {
		if d.ETASeconds == nil {
			return 1<<62 - 1 // no ETA sorts last
		}
		return *d.ETASeconds
	}
	slices.SortStableFunc(js, func(a, b queueJobDTO) int {
		c := 0
		switch key {
		case "position":
			c = cmp.Compare(a.Position, b.Position)
		case "priority":
			c = cmp.Compare(a.Priority, b.Priority)
		case "name":
			c = strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		case "size":
			c = cmp.Compare(a.Bytes, b.Bytes)
		case "added":
			c = a.CreatedAt.Compare(b.CreatedAt)
		case "progress":
			c = cmp.Compare(a.Progress, b.Progress)
		case "eta":
			c = cmp.Compare(etaOf(a), etaOf(b))
		}
		if desc {
			c = -c
		}
		if c == 0 {
			c = cmp.Compare(a.Position, b.Position)
		}
		return c
	})
}

// queueSummary serves GET /api/v1/queue/summary.
func (a *API) queueSummary(w http.ResponseWriter, r *http.Request) {
	s, err := a.qs.Summary(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

// queueProtocol is the queue of one protocol (GONZBD-281): what the dashboard shows by protocol.
type queueProtocol struct {
	Protocol job.Kind `json:"protocol"`
	// Counts is the number of jobs per queue state; every state is present.
	Counts map[job.State]int `json:"counts"`
	Total  int               `json:"total"`
	// BytesTotal is the declared size of the jobs of the protocol in the queue.
	BytesTotal int64 `json:"bytes_total"`
	// ActiveDownloads counts downloading jobs, ActivePostProcessing the jobs verifying, repairing,
	// extracting or finalizing.
	ActiveDownloads      int `json:"active_downloads"`
	ActivePostProcessing int `json:"active_postprocessing"`
}

// queueProtocols serves GET /api/v1/queue/protocols: the queue split by the source kind of its jobs.
func (a *API) queueProtocols(w http.ResponseWriter, r *http.Request) {
	totals, err := a.jobs.QueueTotalsByKind(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	out := []queueProtocol{}
	for _, k := range job.AllKinds {
		byState, ok := totals[k]
		if !ok {
			continue
		}
		p := queueProtocol{Protocol: k, Counts: make(map[job.State]int, len(job.QueueStates))}
		for _, st := range job.QueueStates {
			t := byState[st]
			p.Counts[st] = t.Count
			p.Total += t.Count
			p.BytesTotal += t.Bytes
			switch st {
			case job.Downloading:
				p.ActiveDownloads += t.Count
			case job.Verifying, job.Repairing, job.Extracting, job.Finalizing:
				p.ActivePostProcessing += t.Count
			}
		}
		out = append(out, p)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"protocols": out})
}
