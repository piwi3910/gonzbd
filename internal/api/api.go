// Package api is gonzbd's native JSON API under /api/v1. It does no
// authentication of its own: the caller wraps the routes with the auth
// middleware. The routes are documented in api/openapi.yaml, and a test keeps
// the two in step.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/events"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
	"github.com/piwi3910/gonzbd/internal/postproc"
	"github.com/piwi3910/gonzbd/internal/settings"
)

// Controller is what the API needs from the download engine.
type Controller interface {
	PauseDownloads(paused bool)
	PausePostProcessing(paused bool)
	SetBandwidthLimit(bytesPerSec int64)
	// Cancel stops work on the job and, when deleteData is true, removes its
	// downloaded data. The API moves the job to cancelled afterwards if the
	// controller has not already done so.
	Cancel(ctx context.Context, jobID string, deleteData bool) error
}

// Options configure an API.
type Options struct {
	Jobs           *job.Repo
	Control        Controller
	Bus            *events.Bus
	Settings       *settings.Store
	Logger         *slog.Logger
	MaxUploadBytes int64 // total request body cap; default 64 MiB
	// Reprocess re-runs post-processing of a failed job from the files kept
	// after the failure, without downloading anything. It returns
	// ErrNoRetainedData when the files are gone. Nil disables the endpoint.
	Reprocess func(ctx context.Context, jobID string) error
	// StageLogs returns the job's post-processing attempts with their logs
	// (GET /api/v1/jobs/{id}/logs). Nil serves an empty list.
	StageLogs func(ctx context.Context, jobID string) ([]postproc.AttemptLog, error)
}

// ErrNoRetainedData is returned by Options.Reprocess when the job's
// downloaded files no longer exist.
var ErrNoRetainedData = errors.New("api: the job's downloaded files are not retained")

// API serves the native JSON API.
type API struct {
	jobs     *job.Repo
	control  Controller
	bus      *events.Bus
	settings *settings.Store
	log      *slog.Logger
	maxBody  int64

	// submit durably stores new jobs. It is a field so tests can inject a
	// failure before commit; production uses Repo.SubmitBatch.
	submit    func(context.Context, []job.NewJob) ([]job.Job, error)
	reprocess func(context.Context, string) error
	stageLogs func(context.Context, string) ([]postproc.AttemptLog, error)
}

const (
	defaultMaxUpload = 64 << 20
	defaultLimit     = 50
	maxLimit         = 500
)

// New returns an API.
func New(o Options) *API {
	a := &API{jobs: o.Jobs, control: o.Control, bus: o.Bus, settings: o.Settings, log: o.Logger, maxBody: o.MaxUploadBytes}
	if a.log == nil {
		a.log = slog.Default()
	}
	if a.maxBody <= 0 {
		a.maxBody = defaultMaxUpload
	}
	a.submit = o.Jobs.SubmitBatch
	a.reprocess = o.Reprocess
	a.stageLogs = o.StageLogs
	if a.bus != nil {
		// Every committed job change, including the engine's transitions,
		// reaches live clients on topic "jobs".
		o.Jobs.OnChange(func(j job.Job) { a.bus.Publish("jobs", j.ID, toDTO(j)) })
	}
	return a
}

// Routes registers every route on mux using Go 1.22 method patterns.
func (a *API) Routes(mux interface {
	Handle(pattern string, h http.Handler)
},
) {
	h := func(p string, f http.HandlerFunc) { mux.Handle(p, f) }
	h("POST /api/v1/jobs", a.submitJobs)
	h("GET /api/v1/queue", a.queue)
	h("GET /api/v1/history", a.history)
	h("GET /api/v1/history/retention", a.getRetention)
	h("PUT /api/v1/history/retention", a.putRetention)
	h("GET /api/v1/jobs/{id}/logs", a.jobLogs)
	h("GET /api/v1/jobs/{id}", a.getJob)
	h("PATCH /api/v1/jobs/{id}", a.patchJob)
	h("POST /api/v1/jobs/{id}/pause", a.pause)
	h("POST /api/v1/jobs/{id}/resume", a.resume)
	h("POST /api/v1/jobs/{id}/cancel", a.cancel)
	h("POST /api/v1/jobs/{id}/postprocess", a.postprocess)
	h("GET /api/v1/status", a.getStatus)
	h("PUT /api/v1/status", a.putStatus)
	if a.bus != nil {
		mux.Handle("GET /api/v1/events", a.bus.Handler())
	}
}

// ---- JSON helpers ----

type errorBody struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg, detail string) {
	writeJSON(w, code, errorBody{Error: msg, Detail: detail})
}

// fail maps a repo error to a response, logging unexpected ones.
func (a *API) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, job.ErrNotFound):
		writeErr(w, http.StatusNotFound, "job not found", "")
	case errors.Is(err, job.ErrInvalidTransition):
		writeErr(w, http.StatusConflict, "invalid state transition", err.Error())
	default:
		a.log.Error("api: request failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "internal error", "")
	}
}

type jobDTO struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	Priority    int       `json:"priority"`
	State       job.State `json:"state"`
	Explanation string    `json:"explanation,omitempty"`
	Bytes       int64     `json:"bytes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func toDTO(j job.Job) jobDTO {
	return jobDTO{
		ID: j.ID, Name: j.Name, Category: j.Category, Priority: j.Priority, State: j.State,
		Explanation: j.Explanation, Bytes: j.Bytes, CreatedAt: j.CreatedAt, UpdatedAt: j.UpdatedAt,
	}
}

func toDTOs(js []job.Job) []jobDTO {
	out := make([]jobDTO, len(js))
	for i, j := range js {
		out[i] = toDTO(j)
	}
	return out
}

// publish pushes the job's current state to live clients.
func (a *API) publish(ctx context.Context, id string) {
	if a.bus == nil {
		return
	}
	if j, err := a.jobs.Get(ctx, id); err == nil {
		a.bus.Publish("jobs", id, toDTO(j))
	}
}

// ---- submission ----

type submitResponse struct {
	IDs  []string `json:"ids"`
	Jobs []jobDTO `json:"jobs"`
}

func (a *API) submitJobs(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, a.maxBody)
	if err := r.ParseMultipartForm(8 << 20); err != nil { //nolint:gosec // body is capped by MaxBytesReader above
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeErr(w, http.StatusRequestEntityTooLarge, "upload too large", "limit is "+strconv.FormatInt(a.maxBody, 10)+" bytes")
			return
		}
		writeErr(w, http.StatusBadRequest, "expected a multipart/form-data upload", err.Error())
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()
	headers := r.MultipartForm.File["nzb"]
	if len(headers) == 0 {
		writeErr(w, http.StatusBadRequest, "no NZB uploaded", `send one or more files in the "nzb" form field`)
		return
	}
	priority := 0
	if v := r.FormValue("priority"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid priority", "priority must be an integer")
			return
		}
		priority = n
	}
	category, password, name := r.FormValue("category"), r.FormValue("password"), r.FormValue("name")

	// Validate every file before storing anything, so a bad file in a batch
	// rejects the whole request instead of submitting part of it.
	var newJobs []job.NewJob
	for _, fh := range headers {
		f, err := fh.Open()
		if err != nil {
			writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
			return
		}
		raw, err := io.ReadAll(f)
		_ = f.Close()
		if err != nil {
			writeErr(w, http.StatusBadRequest, "cannot read upload", err.Error())
			return
		}
		docs, err := nzb.Open(fh.Filename, bytes.NewReader(raw))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "unsupported NZB: "+fh.Filename, err.Error())
			return
		}
		if len(docs) != 1 {
			// The stored blob is the upload itself, so it must hold one NZB.
			writeErr(w, http.StatusBadRequest, "unsupported NZB: "+fh.Filename, "archive holds "+strconv.Itoa(len(docs))+" NZB files; upload them individually")
			return
		}
		n := name
		if n == "" || len(headers) > 1 {
			n = baseName(fh.Filename)
		}
		// "Name{{password}}": the password leaves the display name; an
		// explicit password still takes precedence.
		n, namePW := job.SplitNamePassword(n)
		pw := password
		if pw == "" {
			pw = namePW
		}
		newJobs = append(newJobs, job.NewJob{
			Name: n, Category: category, Password: pw, Priority: priority,
			Bytes: docs[0].TotalBytes(), NZB: raw,
		})
	}

	// Jobs are created directly in the queued state in one transaction; the
	// 201 below is written only after that transaction has committed.
	jobs, err := a.submit(r.Context(), newJobs)
	if err != nil {
		a.fail(w, err)
		return
	}
	resp := submitResponse{IDs: make([]string, len(jobs)), Jobs: toDTOs(jobs)}
	for i, j := range jobs {
		resp.IDs[i] = j.ID
		if a.bus != nil {
			a.bus.Publish("jobs", j.ID, toDTO(j))
		}
	}
	writeJSON(w, http.StatusCreated, resp)
}

func baseName(filename string) string {
	n := filepath.Base(filename)
	for {
		ext := strings.ToLower(filepath.Ext(n))
		switch ext {
		case ".gz", ".bz2", ".zip", ".nzb":
			n = strings.TrimSuffix(n, filepath.Ext(n))
			continue
		}
		break
	}
	if n == "" || n == "." || n == string(filepath.Separator) {
		return "untitled"
	}
	return n
}

// ---- listing ----

type listResponse struct {
	Total  int      `json:"total"`
	Limit  int      `json:"limit"`
	Offset int      `json:"offset"`
	Jobs   []jobDTO `json:"jobs"`
}

func paging(w http.ResponseWriter, r *http.Request) (limit, offset int, ok bool) {
	limit, offset = defaultLimit, 0
	q := r.URL.Query()
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > maxLimit {
			writeErr(w, http.StatusBadRequest, "invalid limit", "limit must be 1.."+strconv.Itoa(maxLimit))
			return 0, 0, false
		}
		limit = n
	}
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			writeErr(w, http.StatusBadRequest, "invalid offset", "offset must be a non-negative integer")
			return 0, 0, false
		}
		offset = n
	}
	return limit, offset, true
}

func (a *API) list(w http.ResponseWriter, r *http.Request, f job.ListFilter) {
	var ok bool
	if f.Limit, f.Offset, ok = paging(w, r); !ok {
		return
	}
	total, err := a.jobs.Count(r.Context(), f)
	if err != nil {
		a.fail(w, err)
		return
	}
	js, err := a.jobs.List(r.Context(), f)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, listResponse{Total: total, Limit: f.Limit, Offset: f.Offset, Jobs: toDTOs(js)})
}

func (a *API) queue(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	a.list(w, r, job.ListFilter{States: job.QueueStates, Search: q.Get("q"), Category: q.Get("category")})
}

type transitionDTO struct {
	From        job.State `json:"from"`
	To          job.State `json:"to"`
	Explanation string    `json:"explanation,omitempty"`
	At          time.Time `json:"at"`
}

func (a *API) getJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	j, err := a.jobs.Get(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	h, err := a.jobs.History(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	ts := make([]transitionDTO, len(h))
	for i, t := range h {
		ts[i] = transitionDTO{From: t.From, To: t.To, Explanation: t.Explanation, At: t.At}
	}
	writeJSON(w, http.StatusOK, struct {
		Job         jobDTO          `json:"job"`
		Transitions []transitionDTO `json:"transitions"`
	}{toDTO(j), ts})
}

// ---- queue operations ----

func (a *API) patchJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body struct {
		Priority *int `json:"priority"`
		Position *int `json:"position"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if body.Priority == nil && body.Position == nil {
		writeErr(w, http.StatusBadRequest, "nothing to change", `send "priority" and/or "position"`)
		return
	}
	if body.Position != nil && *body.Position < 0 {
		writeErr(w, http.StatusBadRequest, "invalid position", "position is zero-based and must not be negative")
		return
	}
	if _, err := a.jobs.Get(r.Context(), id); err != nil {
		a.fail(w, err)
		return
	}
	if body.Priority != nil {
		if err := a.jobs.SetPriority(r.Context(), id, *body.Priority); err != nil {
			a.fail(w, err)
			return
		}
	}
	if body.Position != nil {
		if err := a.jobs.Move(r.Context(), id, *body.Position); err != nil {
			a.fail(w, err)
			return
		}
	}
	a.publish(r.Context(), id)
	j, err := a.jobs.Get(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDTO(j))
}

func (a *API) transition(w http.ResponseWriter, r *http.Request, op func(context.Context, string) error) {
	id := r.PathValue("id")
	if err := op(r.Context(), id); err != nil {
		a.fail(w, err)
		return
	}
	j, err := a.jobs.Get(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	if a.bus != nil {
		a.bus.Publish("jobs", id, toDTO(j))
	}
	writeJSON(w, http.StatusOK, toDTO(j))
}

func (a *API) pause(w http.ResponseWriter, r *http.Request)  { a.transition(w, r, a.jobs.Pause) }
func (a *API) resume(w http.ResponseWriter, r *http.Request) { a.transition(w, r, a.jobs.Resume) }

func (a *API) cancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()
	var deleteData bool
	if v := r.URL.Query().Get("delete_data"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid delete_data", "use true or false")
			return
		}
		deleteData = b
	} else if a.settings != nil {
		p, err := a.settings.CancelPolicy(ctx)
		if err != nil {
			a.fail(w, err)
			return
		}
		deleteData = p == settings.CancelDelete
	}
	j, err := a.jobs.Get(ctx, id)
	if err != nil {
		a.fail(w, err)
		return
	}
	if !job.CanTransition(j.State, job.Cancelled) {
		writeErr(w, http.StatusConflict, "invalid state transition", string(j.State)+" jobs cannot be cancelled")
		return
	}
	if a.control != nil {
		if err := a.control.Cancel(ctx, id, deleteData); err != nil {
			a.fail(w, err)
			return
		}
	}
	// The controller normally cancels the job itself; make sure it is.
	if cur, err := a.jobs.Get(ctx, id); err == nil && cur.State != job.Cancelled {
		if err := a.jobs.Cancel(ctx, id); err != nil {
			a.fail(w, err)
			return
		}
	}
	a.publish(ctx, id)
	cur, err := a.jobs.Get(ctx, id)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDTO(cur))
}

// postprocess re-runs post-processing of a failed job from its retained files.
func (a *API) postprocess(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx := r.Context()
	j, err := a.jobs.Get(ctx, id)
	if err != nil {
		a.fail(w, err)
		return
	}
	if a.reprocess == nil {
		writeErr(w, http.StatusNotImplemented, "post-processing is not available", "")
		return
	}
	if j.State != job.Failed {
		writeErr(w, http.StatusConflict, "invalid state transition", "only failed jobs can be post-processed again, this one is "+string(j.State))
		return
	}
	if err := a.reprocess(ctx, id); err != nil {
		if errors.Is(err, ErrNoRetainedData) {
			writeErr(w, http.StatusConflict, "nothing to post-process", "the job's downloaded files are gone; submit it again")
			return
		}
		a.fail(w, err)
		return
	}
	a.publish(ctx, id)
	cur, err := a.jobs.Get(ctx, id)
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, toDTO(cur))
}

// ---- status ----

type statusDTO struct {
	DownloadsPaused      bool  `json:"downloads_paused"`
	PostProcessingPaused bool  `json:"postprocessing_paused"`
	BandwidthLimit       int64 `json:"bandwidth_limit"`
}

func (a *API) readStatus(ctx context.Context) (statusDTO, error) {
	var s statusDTO
	if a.settings == nil {
		return s, nil
	}
	var err error
	if s.DownloadsPaused, err = a.settings.DownloadsPaused(ctx); err != nil {
		return s, err
	}
	if s.PostProcessingPaused, err = a.settings.PostProcessingPaused(ctx); err != nil {
		return s, err
	}
	s.BandwidthLimit, err = a.settings.BandwidthLimit(ctx)
	return s, err
}

func (a *API) getStatus(w http.ResponseWriter, r *http.Request) {
	s, err := a.readStatus(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

// putStatus applies only the fields present in the body, so each switch is
// independent of the others.
func (a *API) putStatus(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DownloadsPaused      *bool  `json:"downloads_paused"`
		PostProcessingPaused *bool  `json:"postprocessing_paused"`
		BandwidthLimit       *int64 `json:"bandwidth_limit"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if body.BandwidthLimit != nil && *body.BandwidthLimit < 0 {
		writeErr(w, http.StatusBadRequest, "invalid bandwidth_limit", "must be 0 (unlimited) or more bytes per second")
		return
	}
	ctx := r.Context()
	if a.settings == nil {
		writeErr(w, http.StatusInternalServerError, "settings unavailable", "")
		return
	}
	if v := body.DownloadsPaused; v != nil {
		if err := a.settings.SetDownloadsPaused(ctx, *v); err != nil {
			a.fail(w, err)
			return
		}
		if a.control != nil {
			a.control.PauseDownloads(*v)
		}
	}
	if v := body.PostProcessingPaused; v != nil {
		if err := a.settings.SetPostProcessingPaused(ctx, *v); err != nil {
			a.fail(w, err)
			return
		}
		if a.control != nil {
			a.control.PausePostProcessing(*v)
		}
	}
	if v := body.BandwidthLimit; v != nil {
		if err := a.settings.SetBandwidthLimit(ctx, *v); err != nil {
			a.fail(w, err)
			return
		}
		if a.control != nil {
			a.control.SetBandwidthLimit(*v)
		}
	}
	s, err := a.readStatus(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	if a.bus != nil {
		a.bus.Publish("status", "global", s)
	}
	writeJSON(w, http.StatusOK, s)
}
