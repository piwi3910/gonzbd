package api

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/piwi3910/gonzo/internal/audit"
	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/crossretry"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/jobview"
	"github.com/piwi3910/gonzo/internal/owner"
	"github.com/piwi3910/gonzo/internal/storage"
)

// maxJobNameLen bounds a renamed job.
const maxJobNameLen = 255

// Files view paging.
const (
	defaultFilesLimit = 500
	maxFilesLimit     = 5000
)

func (a *API) detailRoutes(h func(string, http.HandlerFunc)) {
	h("GET /api/v1/jobs/{id}/files", a.jobFiles)
	h("GET /api/v1/jobs/{id}/articles", a.jobArticles)
	h("GET /api/v1/jobs/{id}/servers", a.jobServers)
	h("GET /api/v1/jobs/{id}/explain", a.jobExplain)
	h("GET /api/v1/jobs/{id}/cross-retry", a.jobCrossRetry) // GONZBD-319
	h("GET /api/v1/jobs/{id}/password/reveal", a.revealPassword)
	h("POST /api/v1/jobs/{id}/retry", a.retryJob)
	h("POST /api/v1/jobs/{id}/healthcheck", a.healthcheck)
	h("POST /api/v1/jobs/check-health", a.checkHealth) // GONZBD-158
}

// viewJob loads the job of a detail request, writing the error response when
// it is not found or the views are unavailable.
func (a *API) viewJob(w http.ResponseWriter, r *http.Request) (job.Job, bool) {
	if a.detail == nil {
		writeErr(w, http.StatusNotImplemented, "job views are not available", "")
		return job.Job{}, false
	}
	j, err := a.jobs.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return job.Job{}, false
	}
	return j, true
}

func intParam(w http.ResponseWriter, r *http.Request, name string, def, lo, hi int) (int, bool) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return def, true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < lo || n > hi {
		writeErr(w, http.StatusBadRequest, "invalid "+name, name+" must be "+strconv.Itoa(lo)+".."+strconv.Itoa(hi))
		return 0, false
	}
	return n, true
}

// jobFiles serves GET /api/v1/jobs/{id}/files.
func (a *API) jobFiles(w http.ResponseWriter, r *http.Request) {
	j, ok := a.viewJob(w, r)
	if !ok {
		return
	}
	limit, ok := intParam(w, r, "limit", defaultFilesLimit, 1, maxFilesLimit)
	if !ok {
		return
	}
	offset, ok := intParam(w, r, "offset", 0, 0, 1<<30)
	if !ok {
		return
	}
	f, err := a.detail.Files(r.Context(), j, offset, limit)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

// jobArticles serves GET /api/v1/jobs/{id}/articles?buckets=N.
func (a *API) jobArticles(w http.ResponseWriter, r *http.Request) {
	j, ok := a.viewJob(w, r)
	if !ok {
		return
	}
	n, ok := intParam(w, r, "buckets", jobview.DefaultBuckets, 1, jobview.MaxBuckets)
	if !ok {
		return
	}
	m, err := a.detail.Articles(r.Context(), j, n)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// jobServers serves GET /api/v1/jobs/{id}/servers.
func (a *API) jobServers(w http.ResponseWriter, r *http.Request) {
	j, ok := a.viewJob(w, r)
	if !ok {
		return
	}
	s, err := a.detail.Servers(r.Context(), j)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

// jobCrossRetry serves GET /api/v1/jobs/{id}/cross-retry (GONZBD-319): what the cross-protocol retry
// did for a failed job (one attempt per protocol looked in, each with a code and params) and, for a job
// it added, the failed job it replaces.
func (a *API) jobCrossRetry(w http.ResponseWriter, r *http.Request) {
	if a.crossRetry == nil {
		writeErr(w, http.StatusNotImplemented, "cross-protocol retry is not available", "")
		return
	}
	j, err := a.jobs.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	attempts, err := a.crossRetry.For(r.Context(), j.ID)
	if err != nil {
		a.fail(w, err)
		return
	}
	out := struct {
		Attempts []crossretry.Attempt `json:"attempts"`
		RetryOf  *crossretry.Attempt  `json:"retry_of"`
	}{Attempts: attempts}
	if x, ok, err := a.crossRetry.RetryOf(r.Context(), j.ID); err != nil {
		a.fail(w, err)
		return
	} else if ok {
		out.RetryOf = &x
	}
	writeJSON(w, http.StatusOK, out)
}

// jobExplain serves GET /api/v1/jobs/{id}/explain.
func (a *API) jobExplain(w http.ResponseWriter, r *http.Request) {
	j, ok := a.viewJob(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	v := a.qs.View(j)
	env := jobview.Env{
		BytesDone: v.Progress.BytesDone, BytesTotal: v.Progress.BytesTotal, Waiting: v.Progress.Waiting,
		Speed: v.Progress.Speed, DownloadsPaused: v.Progress.Paused,
	}
	if sum, err := a.qs.Summary(ctx); err == nil {
		env.TotalSpeed, env.ActiveDownloads, env.DownloadsPaused = sum.Speed, sum.ActiveDownloads, sum.DownloadsPaused
	}
	if a.settings != nil {
		if lim, err := a.settings.EffectiveSpeedLimits(ctx); err == nil {
			env.BandwidthLimit = lim.Global // with the alternative speeds on, the one that applies (GONZBD-251)
		}
	}
	if j.State == job.Queued || j.State == job.Submitted || j.State == job.FetchingNZB {
		env.JobsAhead = a.positionOf(ctx, j.ID)
	}
	if a.engineStats != nil {
		st := a.engineStats()
		env.MemoryInUse, env.MemoryBudget = st.MemoryInUse, st.MemoryBudget
	}
	ex, err := a.detail.Explain(ctx, j, env)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ex)
}

// actor names who did something for the audit log: the API has one
// authenticated user, so the record keeps the client's address.
func actor(r *http.Request) (name, detail string) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	// The audit log names the user and, for a call made with a token or key, which one
	// (GONZBD-214); a request without a session (a test) stays "user".
	name, detail = "user", "from "+host
	if u, ok := auth.FromContext(r.Context()); ok && u.Username != "" {
		name = u.Username
	}
	if c, ok := auth.CredentialFromContext(r.Context()); ok {
		detail += " via " + c.Describe()
	}
	return name, detail
}

// revealPassword serves GET /api/v1/jobs/{id}/password/reveal. It records the
// reveal in the audit log first and refuses to answer when that fails; the
// record holds the job id and the client address, never the password.
func (a *API) revealPassword(w http.ResponseWriter, r *http.Request) {
	j, err := a.jobs.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		a.fail(w, err)
		return
	}
	who, detail := actor(r)
	if a.audit != nil {
		if err := a.audit.Append(r.Context(), audit.Entry{
			Actor: who, Action: "job.password.reveal", TargetType: "job", TargetID: j.ID, Detail: detail,
		}); err != nil {
			a.fail(w, err)
			return
		}
	}
	a.log.Info("job password revealed", "job", j.ID, "actor", who, "detail", detail, "has_password", j.Password != "")
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, struct {
		JobID    string `json:"job_id"`
		Password string `json:"password"`
	}{j.ID, j.Password})
}

// retryJob serves POST /api/v1/jobs/{id}/retry. Mode "download" queues a
// failed job again: the articles already written are kept (its checkpoints
// are reused) and the missing ones are asked of every server again. Mode
// "postprocess" runs post-processing again from the retained files.
func (a *API) retryJob(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mode string `json:"mode"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	switch body.Mode {
	case "postprocess":
		a.postprocess(w, r)
	case "download":
		id := r.PathValue("id")
		ctx := r.Context()
		j, err := a.jobs.Get(ctx, id)
		if err != nil {
			a.fail(w, err)
			return
		}
		if j.State != job.Failed {
			writeErr(w, http.StatusConflict, "invalid state transition", "only failed jobs can be downloaded again, this one is "+string(j.State))
			return
		}
		// Read the plan first: once queued, the engine may start at once.
		plan := a.planRetry(ctx, j)
		if err := a.jobs.Transition(ctx, id, job.Queued, ""); err != nil {
			a.fail(w, err)
			return
		}
		a.qs.Invalidate()
		a.publish(ctx, id)
		cur, err := a.jobs.Get(ctx, id)
		if err != nil {
			a.fail(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, retryResponse{jobDTO: toDTO(cur), Retry: plan})
	default:
		writeErr(w, http.StatusBadRequest, "invalid mode", `mode must be "download" or "postprocess"`)
	}
}

// healthcheck serves POST /api/v1/jobs/{id}/healthcheck.
func (a *API) healthcheck(w http.ResponseWriter, r *http.Request) {
	j, ok := a.viewJob(w, r)
	if !ok {
		return
	}
	hc, err := a.detail.Healthcheck(r.Context(), j)
	if errors.Is(err, jobview.ErrNoProbe) {
		writeErr(w, http.StatusNotImplemented, "health checks are not available", "")
		return
	}
	if err != nil {
		writeErr(w, http.StatusConflict, "cannot check this job", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, hc)
}

// ---- PATCH fields ----

// maxJobSpeedLimit bounds a job speed limit: far above any line, so it only catches typos.
const maxJobSpeedLimit = 1 << 40

// patchBody is the body of PATCH /api/v1/jobs/{id}.
type patchBody struct {
	Priority    *int    `json:"priority"`
	Position    *int    `json:"position"`
	Category    *string `json:"category"`
	Name        *string `json:"name"`
	Password    *string `json:"password"`
	PostProcess *int    `json:"post_process"`
	OutputDir   *string `json:"output_dir"`
	// PausedUntil is a time to pause the job until, or null to clear the timer.
	PausedUntil json.RawMessage `json:"paused_until"`
	// DirectUnpack is true or false to override whether the job extracts
	// finished volumes while it downloads, or null to follow the category and
	// the post-processing default again (GONZBD-158).
	DirectUnpack json.RawMessage `json:"direct_unpack"`
	// NotifyOnCompletion says whether the job is listed as completed in the
	// SABnzbd history that clients poll. It can change in any state.
	NotifyOnCompletion *bool `json:"notify_on_completion"`
	// SpeedLimit is the job's own speed limit in bytes per second, or null or 0
	// to remove it (GONZBD-252). It can change in any state a job is edited in.
	SpeedLimit json.RawMessage `json:"speed_limit"`
}

func (b patchBody) hasFields() bool {
	return b.Category != nil || b.Name != nil || b.Password != nil || b.PostProcess != nil || b.OutputDir != nil || b.PausedUntil != nil ||
		b.DirectUnpack != nil || b.NotifyOnCompletion != nil || b.SpeedLimit != nil
}

// onlyNotify reports whether the notify flag is the only setting in b: it is
// the one setting that stays editable after a job finished.
func (b patchBody) onlyNotify() bool {
	return b.NotifyOnCompletion != nil && b.Category == nil && b.Name == nil && b.Password == nil && b.PostProcess == nil &&
		b.OutputDir == nil && b.PausedUntil == nil && b.DirectUnpack == nil && b.SpeedLimit == nil
}

// editable reports whether a job's settings can change: not once it is
// finished or while post-processing works on its files.
func editable(s job.State) bool {
	switch s {
	case job.Completed, job.Cancelled, job.Verifying, job.Repairing, job.Extracting, job.Finalizing:
		return false
	}
	return true
}

func fieldErr(w http.ResponseWriter, field, msg, detail string) {
	writeJSON(w, http.StatusBadRequest, errorBody{Error: msg, Detail: detail, Field: field})
}

// patchFields validates and applies the settings fields of a PATCH. It
// writes the response and returns false when the request is refused; nothing
// is changed unless every field is valid.
func (a *API) patchFields(w http.ResponseWriter, r *http.Request, id string, b patchBody) bool {
	ctx := r.Context()
	j, err := a.jobs.Get(ctx, id)
	if err != nil {
		a.fail(w, err)
		return false
	}
	if !editable(j.State) && !b.onlyNotify() {
		writeErr(w, http.StatusConflict, "job cannot be edited", "a "+string(j.State)+" job's settings are fixed")
		return false
	}
	var u job.Update
	if b.Name != nil {
		name := strings.TrimSpace(*b.Name)
		if name == "" || len(name) > maxJobNameLen || strings.IndexFunc(name, unicode.IsControl) >= 0 {
			fieldErr(w, "name", "invalid name", "a name is 1 to 255 characters without control characters")
			return false
		}
		u.Name = &name
	}
	if b.Category != nil {
		label, dir, ok := a.resolveCategory(w, ctx, *b.Category)
		if !ok {
			return false
		}
		u.Category = &label
		if b.OutputDir == nil {
			u.OutputDir = &dir
		}
	}
	if b.OutputDir != nil {
		if _, scoped := owner.Scope(ctx); scoped {
			writeErr(w, http.StatusForbidden, "output_dir is not allowed", "an admin decides where finished downloads go: they follow the category's folder")
			return false
		}
		dir, err := a.intake.CategoryDir(*b.OutputDir)
		if err != nil {
			fieldErr(w, "output_dir", "invalid output_dir", err.Error())
			return false
		}
		u.OutputDir = &dir
	}
	if b.PostProcess != nil {
		if *b.PostProcess < 0 || *b.PostProcess > 3 {
			fieldErr(w, "post_process", "invalid post_process", "use 0 (none), 1 (repair), 2 (unpack) or 3 (unpack and delete)")
			return false
		}
		u.PostProcess = b.PostProcess
	}
	if b.Password != nil {
		if len(*b.Password) > 1024 {
			fieldErr(w, "password", "invalid password", "at most 1024 bytes")
			return false
		}
		u.Password = b.Password
	}
	if b.DirectUnpack != nil {
		if string(b.DirectUnpack) == "null" {
			u.ClearDirectUnpack = true
		} else {
			var v bool
			if err := json.Unmarshal(b.DirectUnpack, &v); err != nil {
				fieldErr(w, "direct_unpack", "invalid direct_unpack", "send true, false or null")
				return false
			}
			u.DirectUnpack = &v
		}
	}
	if b.SpeedLimit != nil {
		var v int64
		if string(b.SpeedLimit) != "null" {
			if err := json.Unmarshal(b.SpeedLimit, &v); err != nil || v < 0 || v > maxJobSpeedLimit {
				fieldErr(w, "speed_limit", "invalid speed_limit", "send bytes per second (a whole number from 0 to 1 TiB/s), 0 or null for no limit")
				return false
			}
		}
		u.SpeedLimit = &v
	}
	u.NotifyOnCompletion = b.NotifyOnCompletion
	var until time.Time
	clearUntil := false
	if b.PausedUntil != nil {
		if string(b.PausedUntil) == "null" {
			clearUntil = true
		} else if err := json.Unmarshal(b.PausedUntil, &until); err != nil {
			fieldErr(w, "paused_until", "invalid paused_until", "send an RFC 3339 time or null")
			return false
		} else if now := time.Now(); !until.After(now) || until.After(now.Add(maxTimedStatus)) {
			fieldErr(w, "paused_until", "invalid paused_until", "must be a time in the future, at most a year ahead")
			return false
		}
		if !clearUntil && !job.CanTransition(j.State, job.Paused) && j.State != job.Paused {
			writeErr(w, http.StatusConflict, "invalid state transition", string(j.State)+" jobs cannot be paused")
			return false
		}
	}
	if !u.Empty() {
		if err := a.jobs.Update(ctx, id, u); err != nil {
			a.fail(w, err)
			return false
		}
		if a.detail != nil && u.Name != nil {
			a.detail.Forget(id)
		}
	}
	if b.Password != nil {
		who, detail := actor(r)
		a.log.Info("job password changed", "job", id, "actor", who, "detail", detail, "cleared", *b.Password == "")
		if a.audit != nil {
			if err := a.audit.Append(ctx, audit.Entry{Actor: who, Action: "job.password.set", TargetType: "job", TargetID: id, Detail: detail}); err != nil {
				a.log.Error("api: audit entry failed", "err", err)
			}
		}
	}
	switch {
	case clearUntil:
		if j.State == job.Paused {
			if err := a.jobs.SetPausedUntil(ctx, id, time.Time{}); err != nil {
				a.fail(w, err)
				return false
			}
		}
	case !until.IsZero():
		if err := a.jobs.SetPausedUntil(ctx, id, until); err != nil {
			a.fail(w, err)
			return false
		}
	}
	return true
}

// RunJobTimers resumes jobs paused for a limited time when it ends, until
// ctx is done.
func (a *API) RunJobTimers(ctx context.Context) error {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
		ids, err := a.jobs.ResumeDue(ctx, time.Now())
		if err != nil && ctx.Err() == nil {
			a.log.Warn("api: resuming timed pauses failed", "err", err)
		}
		if len(ids) > 0 {
			a.qs.Invalidate()
		}
	}
}

// ---- job detail block ----

type jobDetailDTO struct {
	OutputDir   string `json:"output_dir"`
	PostProcess int    `json:"post_process"`
	HasPassword bool   `json:"has_password"`
	// PausedUntil is when a timed pause ends; absent without one.
	PausedUntil *time.Time `json:"paused_until,omitempty"`
	Source      source     `json:"source"`
	NZBHash     string     `json:"nzb_hash"`
	// IncompleteDir is where the job's files are while it downloads and
	// OutputPath where they are (or will be) published.
	IncompleteDir string `json:"incomplete_dir"`
	OutputPath    string `json:"output_path"`
	// SpaceNeeded is the free space the job needs including extraction (the
	// estimate of package storage); equal to its size when it only downloads.
	SpaceNeededBytes int64 `json:"space_needed_bytes"`
	// DirectUnpack is whether the job extracts while it downloads: the
	// override when DirectUnpackOverride is set, else what the category and
	// the post-processing default say. NotifyOnCompletion says the job is
	// listed as completed in the SABnzbd history the clients poll
	// (GONZBD-158).
	DirectUnpack         bool  `json:"direct_unpack"`
	DirectUnpackOverride *bool `json:"direct_unpack_override"`
	NotifyOnCompletion   bool  `json:"notify_on_completion"`
	// Retries counts how often the job was queued again after failing.
	Retries  int         `json:"retries"`
	Progress queueJobDTO `json:"progress"`
	// Torrent is the files and download order of a torrent job (GONZBD-228); absent for other kinds.
	Torrent *torrentDTO `json:"torrent,omitempty"`
	// HTTP, Remote and Debrid are where a web, remote or debrid job gets its files and how it is going
	// (GONZBD-277); only the part of the job's kind is present.
	HTTP   *httpDTO      `json:"http,omitempty"`
	Remote *remoteJobDTO `json:"remote,omitempty"`
	Debrid *debridDTO    `json:"debrid,omitempty"`
	// Torbox is present on an NZB job that went to TorBox's Usenet downloader (GONZBD-296): the route,
	// why the own servers did not complete it, and how far TorBox is. The job is one job with both
	// attempts.
	Torbox *torboxDTO `json:"torbox,omitempty"`
	// Route is the route a torrent took and why (GONZBD-293); absent when there was no route decision.
	Route *routeDTO `json:"route,omitempty"`
	// RetryOf is the failed job this one was added to replace, RetriedAs the jobs added in place of
	// this one when it failed (GONZBD-320). Each link has a code and params for the interface to word;
	// a deleted job is still named, with deleted set.
	RetryOf   *crossretry.Link  `json:"retry_of"`
	RetriedAs []crossretry.Link `json:"retried_as"`
}

func (a *API) storageDir(role string) string {
	for _, d := range a.dirs() {
		if d.Role == role {
			return d.Path
		}
	}
	return ""
}

func (a *API) detailOf(ctx context.Context, j job.Job, ts []job.Transition) jobDetailDTO {
	d := jobDetailDTO{
		OutputDir: j.OutputDir, PostProcess: j.PostProcess, HasPassword: j.Password != "",
		Source: toSource(j), NZBHash: j.NZBHash, Progress: a.withDuplicate(ctx, a.toQueueDTO(j, a.positionOf(ctx, j.ID))),
	}
	if t, ok, err := a.jobs.PausedUntil(ctx, j.ID); err == nil && ok && j.State == job.Paused {
		d.PausedUntil = &t
	}
	if inc := a.storageDir("incomplete"); inc != "" {
		d.IncompleteDir = filepath.Join(inc, j.ID)
		if a.folders != nil {
			if p, err := a.folders.JobDir(j.ID); err == nil {
				d.IncompleteDir = p // the folder it started in, if the setting changed since
			}
		}
	}
	if out, err := a.jobs.OutputPath(ctx, j.ID); err == nil && out != "" {
		d.OutputPath = out
	} else if comp := a.storageDir("complete"); comp != "" {
		d.OutputPath = filepath.Join(comp, j.OutputDir, storage.SafeName(j.Name, j.ID))
	}
	d.DirectUnpackOverride, d.NotifyOnCompletion = j.DirectUnpack, j.NotifyOnCompletion
	d.DirectUnpack = a.directUnpackOf(ctx, j)
	d.SpaceNeededBytes = j.Bytes
	if j.PostProcess >= 2 {
		d.SpaceNeededBytes += storage.EstimateExtractionFactor(j.Bytes, -1, a.reserveFactor()).Bytes
	}
	for i, t := range ts {
		if i > 0 && t.From == job.Failed && t.To == job.Queued {
			d.Retries++
		}
	}
	d.Torrent = a.torrentOf(ctx, j)
	if rt, ok, err := a.jobs.Route(ctx, j.ID); err == nil && ok {
		d.Route = toRouteDTO(&rt)
	}
	a.sourceDetail(ctx, j, &d)
	d.RetriedAs = []crossretry.Link{}
	if a.crossRetry != nil {
		if l, err := a.crossRetry.LinksOf(ctx, j.ID); err == nil {
			d.RetryOf, d.RetriedAs = l.Of, l.As
		}
	}
	return d
}

// tailLines returns the last n lines of s (all of it when n <= 0).
func tailLines(s string, n int) string {
	if n <= 0 || s == "" {
		return s
	}
	s = strings.TrimRight(s, "\n")
	idx := len(s)
	for k := 0; k < n; k++ {
		i := strings.LastIndexByte(s[:idx], '\n')
		if i < 0 {
			return s
		}
		idx = i
	}
	return s[idx+1:]
}

// directUnpackOf is whether j extracts while it downloads: its own setting,
// else its category's, else the post-processing default (the same order as
// the engine's start hook).
func (a *API) directUnpackOf(ctx context.Context, j job.Job) bool {
	if j.DirectUnpack != nil {
		return *j.DirectUnpack
	}
	if a.intake == nil {
		return a.directUnpackDefault
	}
	if cats := a.intake.Categories(); cats != nil {
		if c, err := cats.Get(ctx, j.Category); err == nil && c.DirectUnpack != nil {
			return *c.DirectUnpack
		}
	}
	if a.settings != nil {
		if p, err := a.settings.PostProcess(ctx, a.directUnpackDefault); err == nil {
			return p.DirectUnpack
		}
	}
	return a.directUnpackDefault
}
