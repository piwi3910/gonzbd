package sabapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/store"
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
	// Identify resolves a key to its scope and, for a client key, its id.
	Identify(ctx context.Context, key string) (apikeys.Principal, error)
	// Touch notes a use of a client key by the named client.
	Touch(ctx context.Context, keyID, client string)
	// RecordJobs notes which client key added the jobs.
	RecordJobs(ctx context.Context, keyID string, jobIDs []string) error
	// Owned lists the jobs a client key added.
	Owned(ctx context.Context, keyID string) (map[string]bool, error)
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
	Update(ctx context.Context, id string, u job.Update) error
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

// propagationHolder is the optional part of Control that says whether a queued
// job is held back because its post is very new (GONZBD-178); the queue then
// shows it as Propagating, the status SABnzbd uses.
type propagationHolder interface {
	PropagationHold(j job.Job) (until time.Time, held bool)
}

// quotaHolder is the optional part of Control that says whether a queued job is held by the
// download allowance of its owner (GONZBD-242); the queue then shows it as a paused job, which
// is what SABnzbd shows for a job that does not download.
type quotaHolder interface {
	QuotaHold(j job.Job) (kind string, held bool)
}

// downloadHolder is the optional part of Control that says whether the engine
// holds downloads by itself, because a required server is unreachable
// (GONZBD-179).
type downloadHolder interface {
	DownloadHold() (reason string, held bool)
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
	Store      *store.Store // optional: server_stats and warnings read it; without it they answer "not implemented"
	// WatchDir is the watched folder as it is now ("" for none); addlocalfile
	// may read from it. Optional.
	WatchDir func(ctx context.Context) string
	// CategoryDir turns a category's destination into the job's output
	// directory (intake.CategoryDir); change_cat uses it. Optional.
	CategoryDir func(dir string) (string, error)
	Progress    Progress // optional: without it queue slots show no speed or ETA
	// DiskSpace reads the free and total bytes of a folder's filesystem for the queue's
	// diskspace figures; default statfs.
	DiskSpace DiskSpace

	CompleteDir   string // reported to clients and the root del_files may delete under
	IncompleteDir string // job directories removed by del_files live below it
	// Folders, when set, supplies both directories as they are now
	// (GONZBD-153) instead of the two fields above.
	Folders *storage.Folders

	// OnCall, when set, is told about every authorized call: the client's
	// name and version from its User-Agent ("" when unknown) and the scope of
	// the key it used. It runs on the request goroutine and must be cheap.
	OnCall func(client, version string, scope apikeys.Scope)
	// OnCategory, when set, is told the category an authorized call names (the
	// cat or category parameter; empty when it names none): the apps that
	// import finished jobs poll their own category (GONZBD-261). It must be cheap.
	OnCategory func(ctx context.Context, category string)

	// Actor says who a client key a user owns acts for (GONZBD-241): the user's id, and whether
	// it is limited to its own jobs. A key it cannot resolve (the user is gone) is refused. Nil
	// leaves every key global.
	Actor func(ctx context.Context, userID int64) (owner.Actor, bool)
	// CategoryAllowed says whether the actor of ctx may add jobs to the category, for the list a
	// scoped key gets from mode=get_cats. Nil allows all.
	CategoryAllowed func(ctx context.Context, category string) bool

	// LineSpeed returns the measured line speed in bytes per second, 0 when none is known: a plain
	// number given to mode=speedlimit is a percent of it, as SABnzbd takes a percent of its
	// bandwidth_max (GONZBD-251). Optional.
	LineSpeed func() int64

	// RSSNow starts a fetch of every RSS feed (mode=rss_now). Nil answers
	// "not implemented", as before the feeds existed.
	RSSNow func()

	// Retry re-queues a failed job (mode=retry). Default: failed -> queued.
	Retry func(ctx context.Context, id string) error
	// RetryPlan says what a retry of a failed job would do (articles kept and
	// fetched); mode=retry carries it in the "retry" field of its answer.
	// Nil leaves the field out (GONZBD-212).
	RetryPlan func(ctx context.Context, j job.Job) (job.RetryPlan, error)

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

// class is what a request does: read, add jobs, or change jobs.
type class int

const (
	classRead class = iota
	classAdd
	classWrite
)

// classify sorts a request by what it does. name is the sub-command of the
// queue and history modes; the global pause and resume count as writes, and so
// does any mode this API does not know.
func classify(mode, name string) class {
	switch mode {
	case "version", "auth", "translate", "get_config", "get_cats", "fullstatus", "server_stats":
		return classRead
	case "addfile", "addlocalfile", "addurl", "addid":
		return classAdd
	case "queue", "history", "warnings":
		if strings.TrimSpace(name) == "" {
			return classRead
		}
	}
	return classWrite
}

// permitted applies the scope matrix (GONZBD-ADR-13):
//
//	main, full     everything
//	nzb            adding NZBs only (as before)
//	add_only       adding and reading
//	read_only      reading
//	widget         the read modes a dashboard widget uses: version, auth, translate, queue and history without a sub-command
//	own_jobs_only  adding, reading and changing, each limited to the jobs the key added
//
// For own_jobs_only the per-job limits are applied where the jobs are listed
// and changed; here it may only not switch the whole downloader.
func permitted(scope apikeys.Scope, mode, name string) bool {
	c := classify(strings.ToLower(mode), strings.ToLower(name))
	switch scope {
	case apikeys.ScopeMain, apikeys.ScopeFull:
		return true
	case apikeys.ScopeNZB:
		return c == classAdd
	case apikeys.ScopeAddOnly:
		return c != classWrite
	case apikeys.ScopeReadOnly:
		return c == classRead
	case apikeys.ScopeOwnJobs:
		return c != classWrite || perJobMode(strings.ToLower(mode))
	case apikeys.ScopeWidget:
		return c == classRead && widgetMode(strings.ToLower(mode))
	}
	return false
}

// userMode is true for the modes a key that a user owns may use (GONZBD-241): the ones that act on
// jobs. Not the configuration (folders, servers), the server statistics, the global pause and
// resume, an RSS fetch, or reading a file from a path on the server.
func userMode(mode, name string) bool {
	switch strings.ToLower(mode) {
	case "version", "auth", "translate", "get_cats", "addfile", "addurl", "addid", "change_cat", "switch", "retry", "history":
		return true
	case "queue":
		return true // the sub-commands act on named jobs, which the store limits to the user's own
	}
	return false
}

// widgetMode is true for the read modes the dashboard widgets of Homepage and
// Homarr call: queue and history (the speed, the slots, the time left) and the
// version, auth and translate calls that check the connection. The
// configuration, which lists the servers, is not among them.
func widgetMode(mode string) bool {
	switch mode {
	case "version", "auth", "translate", "queue", "history":
		return true
	}
	return false
}

// perJobMode is true for the modes that act on named jobs, which an
// own_jobs_only key may use on its own jobs. The global pause and resume are
// not among them.
func perJobMode(mode string) bool {
	switch mode {
	case "queue", "history", "switch", "retry", "change_cat":
		return true
	}
	return false
}

type principalKey struct{}

// principalOf is the key the request was made with.
func principalOf(ctx context.Context) apikeys.Principal {
	p, _ := ctx.Value(principalKey{}).(apikeys.Principal)
	return p
}

// ownOnly reports whether the request is limited to the jobs its key added.
func ownOnly(ctx context.Context) (keyID string, limited bool) {
	p := principalOf(ctx)
	return p.KeyID, p.Scope == apikeys.ScopeOwnJobs
}

// ownedIDs keeps, of ids, those the request may change: all of them unless its
// key is limited to its own jobs.
func (a *API) ownedIDs(ctx context.Context, ids []string) ([]string, error) {
	// An actor limited to its own jobs (a key a user owns, GONZBD-241) keeps those the store shows it.
	if _, scoped := owner.Scope(ctx); scoped {
		visible := ids[:0:0]
		for _, id := range ids {
			if _, err := a.o.Jobs.Get(ctx, id); err == nil {
				visible = append(visible, id)
			}
		}
		ids = visible
	}
	keyID, limited := ownOnly(ctx)
	if !limited {
		return ids, nil
	}
	own, err := a.o.Keys.Owned(ctx, keyID)
	if err != nil {
		return nil, err
	}
	out := ids[:0:0]
	for _, id := range ids {
		if own[id] {
			out = append(out, id)
		}
	}
	return out, nil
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
	if strings.EqualFold(r.FormValue("output"), "xml") {
		xw := &xmlWriter{ResponseWriter: w}
		defer xw.finish()
		w = xw
	}
	mode := strings.ToLower(r.FormValue("mode"))
	p, ok := a.authorize(w, r, mode)
	if !ok {
		return
	}
	if p.Scope != apikeys.ScopeNone {
		actor := owner.Actor{ID: owner.System} // a global key: the jobs it adds belong to no person
		if p.OwnerID != 0 {
			var ok bool
			if a.o.Actor != nil {
				actor, ok = a.o.Actor(r.Context(), p.OwnerID)
			}
			if !ok {
				writeErr(w, msgKeyIncorrect)
				return
			}
			if actor.Scoped && !userMode(mode, r.FormValue("name")) {
				writeErr(w, msgKeyIncorrect) // the settings and the whole downloader are the admin's
				return
			}
		}
		r = r.WithContext(owner.With(r.Context(), actor))
		name, version := ClientInfo(r.UserAgent())
		if a.o.OnCall != nil {
			a.o.OnCall(name, version, p.Scope)
		}
		if a.o.OnCategory != nil {
			cat := r.FormValue("cat")
			if cat == "" {
				cat = r.FormValue("category")
			}
			if cat != "" {
				a.o.OnCategory(r.Context(), cat)
			}
		}
		if p.KeyID != "" {
			a.o.Keys.Touch(r.Context(), p.KeyID, strings.TrimSpace(name+" "+version))
		}
		r = r.WithContext(context.WithValue(r.Context(), principalKey{}, p))
	}
	ctx := r.Context()
	switch mode {
	case "version":
		xmlRoot(w, "version")
		writeJSON(w, reply{"version": a.o.Version})
	case "auth":
		xmlRoot(w, "auth")
		writeJSON(w, reply{"auth": "apikey"})
	case "translate":
		// SABnzbd answers the text of an acronym in its language; gonzbd has no
		// translations of it, so the value comes back as it was sent. Homarr calls
		// it with value=ping to check the connection and the key.
		xmlRoot(w, "value")
		v := r.FormValue("value")
		if len(v) > 64 {
			v = v[:64]
		}
		writeJSON(w, reply{"value": v})
	case "get_config":
		a.getConfig(w, r)
	case "get_cats":
		a.getCats(w, r)
	case "fullstatus":
		a.fullStatus(w, r)
	case "addfile", "addlocalfile", "addurl", "addid":
		a.add(w, r, mode)
	case "change_cat":
		a.changeCat(w, r)
	case "server_stats":
		a.serverStats(w, r)
	case "warnings":
		a.warnings(w, r)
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
	case "rss_now":
		a.rssNow(w)
	case "speedlimit":
		a.speedLimit(w, r)
	default:
		writeErr(w, "not implemented")
	}
}

// authorize enforces the key rules; it writes the error and returns false
// when the request must stop. The scope is that of the key the request
// carried (ScopeNone without one).
func (a *API) authorize(w http.ResponseWriter, r *http.Request, mode string) (apikeys.Principal, bool) {
	key := r.FormValue("apikey")
	if key == "" {
		key = r.FormValue("nzbkey")
	}
	if key == "" {
		if openMode(mode) {
			return apikeys.Principal{}, true
		}
		writeErr(w, msgKeyRequired)
		return apikeys.Principal{}, false
	}
	p, err := a.o.Keys.Identify(r.Context(), key)
	if err != nil {
		a.log.Error("sabapi: key check", "err", err)
		writeErr(w, "internal error")
		return apikeys.Principal{}, false
	}
	if !permitted(p.Scope, mode, r.FormValue("name")) {
		writeErr(w, msgKeyIncorrect)
		return apikeys.Principal{}, false
	}
	return p, true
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

// complete and incomplete are the directories as they are now.
func (a *API) complete() string {
	if a.o.Folders != nil {
		return a.o.Folders.Complete()
	}
	return a.o.CompleteDir
}

func (a *API) incomplete() string {
	if a.o.Folders != nil {
		return a.o.Folders.Incomplete()
	}
	return a.o.IncompleteDir
}

// incompleteRoots are the incomplete folder and the earlier ones that may
// still hold the files of jobs that started in them.
func (a *API) incompleteRoots() []string {
	if a.o.Folders != nil {
		return a.o.Folders.IncompleteRoots()
	}
	if a.o.IncompleteDir == "" {
		return nil
	}
	return []string{a.o.IncompleteDir}
}
