package sabapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// listJobs returns the jobs in states matching the category filter, paged.
// Category "*" is the default category, stored as "" (or "*"), which the
// repo filter cannot express, so that case filters here.
func (a *API) listJobs(ctx context.Context, states []job.State, category, search string, newestFirst bool, start, limit int) ([]job.Job, int, error) {
	return a.listJobsIn(ctx, states, category, search, newestFirst, job.ArchiveAny, start, limit)
}

// listJobsIn is listJobs limited to the history or the archive (GONZBD-189).
func (a *API) listJobsIn(ctx context.Context, states []job.State, category, search string, newestFirst bool, arch job.ArchiveMode, start, limit int) ([]job.Job, int, error) {
	// The clients that speak this API download from Usenet only (GONZBD-223): jobs of the other source
	// kinds stay in gonzbd's own views.
	f := job.ListFilter{States: states, Search: search, NewestFirst: newestFirst, Archived: arch, Kinds: usenetKinds}
	// A completed job whose notify flag is off is not listed for the client
	// (GONZBD-158); it stays in gonzbd's own history.
	f.HideSilent = slices.Contains(states, job.Completed)
	if keyID, limited := ownOnly(ctx); limited {
		// A key limited to its own jobs sees only those: filter before paging.
		own, err := a.o.Keys.Owned(ctx, keyID)
		if err != nil {
			return nil, 0, err
		}
		if category != "*" {
			f.Category = category
		}
		all, err := a.o.Jobs.List(ctx, f)
		if err != nil {
			return nil, 0, err
		}
		var js []job.Job
		for _, j := range all {
			if own[j.ID] && (category != "*" || j.Category == "" || j.Category == "*") {
				js = append(js, j)
			}
		}
		total := len(js)
		js = js[min(max(start, 0), total):]
		if limit > 0 && len(js) > limit {
			js = js[:limit]
		}
		return js, total, nil
	}
	if category != "*" {
		f.Category = category
		total, err := a.o.Jobs.Count(ctx, f)
		if err != nil {
			return nil, 0, err
		}
		f.Offset, f.Limit = max(start, 0), max(limit, 0)
		js, err := a.o.Jobs.List(ctx, f)
		return js, total, err
	}
	all, err := a.o.Jobs.List(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	var js []job.Job
	for _, j := range all {
		if j.Category == "" || j.Category == "*" {
			js = append(js, j)
		}
	}
	total := len(js)
	js = js[min(max(start, 0), total):]
	if limit > 0 && len(js) > limit {
		js = js[:limit]
	}
	return js, total, nil
}

func (a *API) globalPaused(ctx context.Context) (bool, error) {
	return a.o.Settings.DownloadsPaused(ctx)
}

func (a *API) queue(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	switch strings.ToLower(r.FormValue("name")) {
	case "":
		a.queueList(w, r)
	case "delete":
		a.queueDelete(w, r)
	case "pause", "resume":
		a.queuePauseResume(w, r, strings.EqualFold(r.FormValue("name"), "pause"))
	case "priority":
		id, p := jobID(r.FormValue("value")), atoi(r.FormValue("value2"), 0)
		if mine, err := a.ownedIDs(ctx, []string{id}); err != nil || len(mine) == 0 {
			a.fail(w, errors.Join(job.ErrNotFound, err))
			return
		}
		if err := a.setJobPriority(ctx, id, p); err != nil {
			a.fail(w, err)
			return
		}
		writeJSON(w, reply{"status": true, "position": 0})
	case "purge":
		a.removeFromQueue(w, r, "all", r.FormValue("del_files") == "1")
	default:
		writeErr(w, "not implemented")
	}
}

type slot struct {
	Status     string   `json:"status"`
	Index      int      `json:"index"`
	Password   string   `json:"password"`
	AvgAge     string   `json:"avg_age"`
	Script     string   `json:"script"`
	MB         string   `json:"mb"`
	MBLeft     string   `json:"mbleft"`
	MBMissing  string   `json:"mbmissing"`
	Size       string   `json:"size"`
	SizeLeft   string   `json:"sizeleft"`
	Filename   string   `json:"filename"`
	Labels     []string `json:"labels"`
	Priority   string   `json:"priority"`
	Cat        string   `json:"cat"`
	TimeLeft   string   `json:"timeleft"`
	Percentage string   `json:"percentage"`
	NzoID      string   `json:"nzo_id"`
}

func (a *API) queueList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start, limit := atoi(r.FormValue("start"), 0), atoi(r.FormValue("limit"), 0)
	paused, err := a.globalPaused(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	js, total, err := a.listJobs(ctx, queueStates, r.FormValue("category"), r.FormValue("search"), false, start, limit)
	if err != nil {
		a.fail(w, err)
		return
	}
	var (
		slots              = make([]slot, 0, len(js))
		sumSize, sumLeft   int64
		speed              int64
		maxETA             time.Duration
		downloading, ready bool
	)
	for i, j := range js {
		size, left := j.Bytes, j.Bytes
		var eta time.Duration
		if a.o.Progress != nil && j.State == job.Downloading {
			if p, ok := a.o.Progress.Progress(j.ID); ok {
				if p.BytesTotal > 0 {
					size = p.BytesTotal
				}
				left = max(size-p.BytesDone, 0)
				speed += p.Speed
				eta = p.ETA
				if eta == 0 && p.Speed > 0 {
					eta = time.Duration(left/p.Speed) * time.Second
				}
			}
		}
		status := QueueStatus(j.State)
		if status == statusPaused {
			eta = 0
		}
		if ph, ok := a.o.Control.(propagationHolder); ok && j.State == job.Queued {
			if _, held := ph.PropagationHold(j); held {
				status = statusPropagating // GONZBD-178: waiting for the post to reach every server
			}
		}
		if qh, ok := a.o.Control.(quotaHolder); ok && j.State == job.Queued {
			if kind, held := qh.QuotaHold(j); held && kind == "quota" {
				status, eta = statusPaused, 0 // GONZBD-242: held by the user's download allowance, as a paused job
			}
		}
		downloading = downloading || j.State == job.Downloading
		ready = ready || j.State == job.Queued
		sumSize += size
		sumLeft += left
		maxETA = max(maxETA, eta)
		pct := 0
		if size > 0 {
			pct = int((size - left) * 100 / size)
		}
		slots = append(slots, slot{
			Status: status, Index: start + i, Password: j.Password, AvgAge: "0d", Script: "None",
			MB: mb(size), MBLeft: mb(left), MBMissing: "0.0",
			Size: humanSize(size), SizeLeft: humanSize(left),
			Filename: j.Name, Labels: []string{}, Priority: priorityName(j.Priority),
			Cat: categoryName(j.Category), TimeLeft: timeLeft(eta), Percentage: strconv.Itoa(pct), NzoID: nzoID(j.ID),
		})
	}
	state := "Idle"
	holdWhy := ""
	if dh, ok := a.o.Control.(downloadHolder); ok {
		holdWhy, _ = dh.DownloadHold()
	}
	switch {
	case paused:
		state = "Paused"
	case holdWhy != "":
		state, paused = "Paused", true
	case downloading:
		state = "Downloading"
	case ready:
		state = "Queued"
	}
	q := reply{
		"status": state, "paused": paused, "pause_int": "0", "version": a.o.Version,
		"noofslots_total": total, "noofslots": len(slots), "start": start, "limit": limit,
		"speed": speedStr(speed), "kbpersec": fmt.Sprintf("%.2f", float64(speed)/1024),
		"size": humanSize(sumSize), "sizeleft": humanSize(sumLeft), "mb": mb(sumSize), "mbleft": mb(sumLeft),
		"timeleft": timeLeft(maxETA),
		"slots":    slots,
	}
	a.addDiskspace(q)
	a.addSpeedLimit(ctx, q)
	if holdWhy != "" {
		q["pause_reason"] = holdWhy // an addition: SABnzbd has none, clients ignore it
	}
	writeJSON(w, reply{"queue": q})
}

// setJobPriority applies a SABnzbd priority number: -100 restores the
// default, -2 pauses, anything else is the job priority.
func (a *API) setJobPriority(ctx context.Context, id string, p int) error {
	switch p {
	case prioPaused:
		return a.o.Jobs.Pause(ctx, id)
	case prioDefault:
		p = 0
	}
	return a.o.Jobs.SetPriority(ctx, id, max(min(p, 2), -1))
}

func (a *API) queuePauseResume(w http.ResponseWriter, r *http.Request, pause bool) {
	ctx := r.Context()
	var want []string
	for _, id := range splitIDs(r.FormValue("value")) {
		want = append(want, jobID(id)) // normalise first: ownership is recorded by bare job id
	}
	ids, err := a.ownedIDs(ctx, want)
	if err != nil {
		a.fail(w, err)
		return
	}
	for _, id := range ids {
		var err error
		if pause {
			err = a.o.Jobs.Pause(ctx, id)
		} else {
			err = a.o.Jobs.Resume(ctx, id)
		}
		if err != nil {
			a.fail(w, err)
			return
		}
	}
	ok(w)
}

func (a *API) queueDelete(w http.ResponseWriter, r *http.Request) {
	a.removeFromQueue(w, r, r.FormValue("value"), r.FormValue("del_files") == "1")
}

// removeFromQueue cancels the listed queue jobs ("all" for every one).
func (a *API) removeFromQueue(w http.ResponseWriter, r *http.Request, value string, delFiles bool) {
	ctx := r.Context()
	var ids []string
	if strings.EqualFold(strings.TrimSpace(value), "all") {
		js, err := a.o.Jobs.List(ctx, job.ListFilter{States: queueStates, Kinds: usenetKinds})
		if err != nil {
			a.fail(w, err)
			return
		}
		for _, j := range js {
			ids = append(ids, j.ID)
		}
	} else {
		for _, id := range splitIDs(value) {
			ids = append(ids, jobID(id))
		}
	}
	ids, err := a.ownedIDs(ctx, ids)
	if err != nil {
		a.fail(w, err)
		return
	}
	removed := []string{}
	for _, id := range ids {
		j, err := a.o.Jobs.Get(ctx, id)
		if err != nil {
			if errors.Is(err, job.ErrNotFound) {
				continue // SABnzbd ignores ids that are not in the queue
			}
			a.fail(w, err)
			return
		}
		if !inQueue(j.State) {
			continue
		}
		if err := a.cancel(ctx, id, delFiles); err != nil {
			a.fail(w, err)
			return
		}
		removed = append(removed, nzoID(id))
	}
	writeJSON(w, reply{"status": true, "nzo_ids": removed})
}

// cancel stops a job through the controller, then makes sure it is cancelled.
func (a *API) cancel(ctx context.Context, id string, deleteData bool) error {
	if a.o.Control != nil {
		if err := a.o.Control.Cancel(ctx, id, deleteData); err != nil {
			return err
		}
	}
	if cur, err := a.o.Jobs.Get(ctx, id); err == nil && cur.State != job.Cancelled {
		return a.o.Jobs.Transition(ctx, id, job.Cancelled, "cancelled")
	}
	return nil
}

func (a *API) setPaused(ctx context.Context, w http.ResponseWriter, paused bool) {
	if err := a.o.Settings.SetDownloadsPaused(ctx, paused); err != nil {
		a.fail(w, err)
		return
	}
	if a.o.Control != nil {
		a.o.Control.PauseDownloads(paused)
	}
	ok(w)
}

// switchPos serves mode=switch: move value to the zero-based position value2.
func (a *API) switchPos(w http.ResponseWriter, r *http.Request) {
	if mine, err := a.ownedIDs(r.Context(), []string{jobID(r.FormValue("value"))}); err != nil || len(mine) == 0 {
		a.fail(w, errors.Join(job.ErrNotFound, err))
		return
	}
	if err := a.o.Jobs.Move(r.Context(), jobID(r.FormValue("value")), atoi(r.FormValue("value2"), 0)); err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, reply{"result": reply{"priority": 0, "position": atoi(r.FormValue("value2"), 0)}})
}

// retry serves mode=retry: a failed job goes back to the queue.
func (a *API) retry(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := jobID(r.FormValue("value"))
	var err error
	if mine, oerr := a.ownedIDs(ctx, []string{id}); oerr != nil || len(mine) == 0 {
		a.fail(w, errors.Join(job.ErrNotFound, oerr))
		return
	}
	var plan reply
	if a.o.RetryPlan != nil {
		// Read before the job is queued: the engine may start it at once.
		if j, gerr := a.o.Jobs.Get(ctx, id); gerr == nil && j.State == job.Failed {
			if p, perr := a.o.RetryPlan(ctx, j); perr == nil {
				plan = reply{"mode": map[bool]string{true: "full", false: "resume"}[p.Full()], "articles_total": p.Total,
					"articles_kept": p.Kept, "articles_download": p.Download(), "text": p.Text()}
			}
		}
	}
	if a.o.Retry != nil {
		err = a.o.Retry(ctx, id)
	} else {
		var j job.Job
		if j, err = a.o.Jobs.Get(ctx, id); err == nil {
			if j.State != job.Failed {
				writeErr(w, "job is not failed")
				return
			}
			err = a.o.Jobs.Transition(ctx, id, job.Queued, "")
		}
	}
	if err != nil {
		a.fail(w, err)
		return
	}
	out := reply{"status": true, "nzo_id": nzoID(id)}
	if plan != nil {
		out["retry"] = plan
	}
	writeJSON(w, out)
}

func splitIDs(v string) []string {
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// usenetKinds is the source kinds the API lists.
var usenetKinds = []job.Kind{job.KindNZB}
