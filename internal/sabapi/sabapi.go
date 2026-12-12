package sabapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
)

// DefaultVersion is the SABnzbd version string reported by mode=version.
// Sonarr and Radarr accept 0.7.0 and newer, and switch to the 2.0 and 4.3
// behaviours (fullstatus, history_retention_option) by comparing it.
const DefaultVersion = "4.3.3"

// The auth errors SABnzbd answers with; Sonarr and Radarr match on the text.
const (
	msgKeyRequired  = "API Key Required"
	msgKeyIncorrect = "API Key Incorrect"
)

// Keys checks API keys. *apikeys.Repo implements it.
type Keys interface {
	Check(ctx context.Context, key string) (apikeys.Scope, error)
}

// Categories lists categories. *categories.Repo implements it.
type Categories interface {
	List(ctx context.Context) ([]categories.Category, error)
}

// Jobs is the job store as the SABnzbd API uses it. *job.Repo implements it.
type Jobs interface {
	List(ctx context.Context, f job.ListFilter) ([]job.Job, error)
	Count(ctx context.Context, f job.ListFilter) (int, error)
	Get(ctx context.Context, id string) (job.Job, error)
	History(ctx context.Context, id string) ([]job.Transition, error)
	Pause(ctx context.Context, id string) error
	Resume(ctx context.Context, id string) error
	SetPriority(ctx context.Context, id string, p int) error
	Move(ctx context.Context, id string, position int) error
	Transition(ctx context.Context, id string, to job.State, explanation string) error
}

// Control is the part of the download engine the API drives. The controller
// the native API uses implements it.
type Control interface {
	PauseDownloads(paused bool)
	// Cancel stops the job, moves it to cancelled and, with deleteData,
	// removes its incomplete files.
	Cancel(ctx context.Context, jobID string, deleteData bool) error
}

// Settings persists the global pause. *settings.Store implements it.
type Settings interface {
	DownloadsPaused(ctx context.Context) (bool, error)
	SetDownloadsPaused(ctx context.Context, v bool) error
}

// History reads what the job rows do not carry and removes finished jobs
// (StoreHistory is the production implementation).
type History interface {
	// OutputPath is where the job's output was published, "" before that.
	OutputPath(ctx context.Context, id string) (string, error)
	// Delete removes a finished job's rows. It must refuse jobs that are
	// still in the pipeline.
	Delete(ctx context.Context, id string) error
}

// Options configure an API.
type Options struct {
	Keys       Keys
	Categories Categories
	Jobs       Jobs
	Control    Control
	Settings   Settings
	History    History
	Submitter  Submitter
	Progress   Progress // optional: without it queue slots show no speed or ETA

	CompleteDir   string // reported to clients and the root del_files may delete under
	IncompleteDir string // job directories removed by del_files live below it

	// OnAdded, when set, is told which client added the jobs of an add
	// request (its name from the User-Agent, "" when unknown), so the history
	// can show who is waiting for the result. Errors are the callback's own.
	OnAdded func(ctx context.Context, ids []string, client string)

	// OnCall, when set, is told about every authorized call: the client's
	// name and version from its User-Agent ("" when unknown) and the scope of
	// the key it used. It runs on the request goroutine and must be cheap.
	OnCall func(client, version string, scope apikeys.Scope)

	// Retry re-queues a failed job (mode=retry). Default: failed -> queued.
	Retry func(ctx context.Context, id string) error

	Version        string // default DefaultVersion
	MaxUploadBytes int64  // request body cap, default 128 MiB
	Logger         *slog.Logger
}

// API serves the SABnzbd-compatible endpoint.
type API struct {
	o     Options
	log   *slog.Logger
	pages pageCache
}

const defaultMaxUpload = 128 << 20

// New returns an API.
func New(o Options) *API {
	if o.Version == "" {
		o.Version = DefaultVersion
	}
	if o.MaxUploadBytes <= 0 {
		o.MaxUploadBytes = defaultMaxUpload
	}
	a := &API{o: o, log: o.Logger}
	if a.log == nil {
		a.log = slog.Default()
	}
	return a
}

// Routes registers /sabnzbd/api and /api for GET and POST. The mux prefixes
// its patterns with the base URL (httpserver.Server does).
func (a *API) Routes(mux interface {
	Handle(pattern string, h http.Handler)
},
) {
	for _, p := range []string{"/sabnzbd/api", "/api"} {
		mux.Handle("GET "+p, http.HandlerFunc(a.serve))
		mux.Handle("POST "+p, http.HandlerFunc(a.serve))
	}
}

// reply is a JSON object body.
type reply = map[string]any

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, msg string) {
	writeJSON(w, reply{"status": false, "error": msg})
}

func ok(w http.ResponseWriter) { writeJSON(w, reply{"status": true}) }

// modes the NZB key may use.
func addMode(mode string) bool {
	switch mode {
	case "addfile", "addurl", "addid":
		return true
	}
	return false
}

// openMode is true for the modes that answer without a key.
func openMode(mode string) bool { return mode == "version" || mode == "auth" }

func (a *API) serve(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, a.o.MaxUploadBytes)
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(8 << 20); err != nil { //nolint:gosec // body capped above
			writeErr(w, "invalid upload: "+err.Error())
			return
		}
		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll()
			}
		}()
	} else if err := r.ParseForm(); err != nil {
		writeErr(w, "invalid request: "+err.Error())
		return
	}
	mode := strings.ToLower(r.FormValue("mode"))
	scope, ok := a.authorize(w, r, mode)
	if !ok {
		return
	}
	if a.o.OnCall != nil && scope != apikeys.ScopeNone {
		name, version := ClientInfo(r.UserAgent())
		a.o.OnCall(name, version, scope)
	}
	ctx := r.Context()
	switch mode {
	case "version":
		writeJSON(w, reply{"version": a.o.Version})
	case "auth":
		writeJSON(w, reply{"auth": "apikey"})
	case "get_config":
		a.getConfig(w, r)
	case "get_cats":
		a.getCats(w, r)
	case "fullstatus":
		a.fullStatus(w, r)
	case "addfile", "addurl", "addid":
		a.add(w, r, mode)
	case "queue":
		a.queue(w, r)
	case "history":
		a.history(w, r)
	case "pause":
		a.setPaused(ctx, w, true)
	case "resume":
		a.setPaused(ctx, w, false)
	case "switch":
		a.switchPos(w, r)
	case "retry":
		a.retry(w, r)
	default:
		writeErr(w, "not implemented")
	}
}

// authorize enforces the key rules; it writes the error and returns false
// when the request must stop. The scope is that of the key the request
// carried (ScopeNone without one).
func (a *API) authorize(w http.ResponseWriter, r *http.Request, mode string) (apikeys.Scope, bool) {
	key := r.FormValue("apikey")
	if key == "" {
		key = r.FormValue("nzbkey")
	}
	if key == "" {
		if openMode(mode) {
			return apikeys.ScopeNone, true
		}
		writeErr(w, msgKeyRequired)
		return apikeys.ScopeNone, false
	}
	scope, err := a.o.Keys.Check(r.Context(), key)
	if err != nil {
		a.log.Error("sabapi: key check", "err", err)
		writeErr(w, "internal error")
		return apikeys.ScopeNone, false
	}
	switch {
	case scope == apikeys.ScopeMain, scope == apikeys.ScopeNZB && addMode(mode):
		return scope, true
	default:
		writeErr(w, msgKeyIncorrect)
		return apikeys.ScopeNone, false
	}
}

// fail answers an operation error and logs the unexpected ones.
func (a *API) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, job.ErrNotFound):
		writeErr(w, "Unknown nzo_id")
	case errors.Is(err, errUnsafeOutput):
		a.log.Warn("sabapi: refused to delete files", "err", err)
		writeErr(w, errUnsafeOutput.Error())
	case errors.Is(err, job.ErrInvalidTransition):
		writeErr(w, err.Error())
	default:
		a.log.Error("sabapi: request failed", "err", err)
		writeErr(w, "internal error")
	}
}
