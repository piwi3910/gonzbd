package qbitapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/apikeys"
	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/httpserver"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/owner"
	"github.com/piwi3910/gonzbd/internal/sabapi"
	"github.com/piwi3910/gonzbd/internal/seeding"
	"github.com/piwi3910/gonzbd/internal/settings"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/torrentdl"
	"github.com/piwi3910/gonzbd/internal/torrentmeta"
)

// What the API reports as the qBittorrent it is. Sonarr and Radarr switch behaviour on the Web API
// version: 2.11 names the stopped state and the "stopped" add parameter, 2.8.1 takes the share limits
// at add time, 2.6.1 reports content_path. The numbers are those of qBittorrent 5.1.
const (
	AppVersion    = "v5.1.0"
	WebAPIVersion = "2.11.4"
)

// Keys checks API keys. *apikeys.Repo implements it.
type Keys interface {
	Identify(ctx context.Context, key string) (apikeys.Principal, error)
	GetClient(ctx context.Context, id string) (apikeys.ClientKey, error)
	Touch(ctx context.Context, keyID, client string)
	RecordJobs(ctx context.Context, keyID string, jobIDs []string) error
	Owned(ctx context.Context, keyID string) (map[string]bool, error)
}

// Categories lists and creates categories. *categories.Repo implements it.
type Categories interface {
	List(ctx context.Context) ([]categories.Category, error)
	Put(ctx context.Context, c categories.Category) error
}

// Jobs is the job store as the API uses it. *job.Repo implements it.
type Jobs interface {
	List(ctx context.Context, f job.ListFilter) ([]job.Job, error)
	Get(ctx context.Context, id string) (job.Job, error)
	Pause(ctx context.Context, id string) error
	Resume(ctx context.Context, id string) error
	Transition(ctx context.Context, id string, to job.State, explanation string) error
	Bulk(ctx context.Context, ids []string, op job.BulkOp) ([]job.BulkResult, error)
	Update(ctx context.Context, id string, u job.Update) error
}

// Torrents is the torrent downloader as the per-torrent calls use it (GONZBD-249): trackers, the priority
// of files and the limits of one torrent. *torrentdl.Downloader implements it.
type Torrents interface {
	Trackers(ctx context.Context, id string) ([]torrentdl.Tracker, error)
	EditTrackers(ctx context.Context, id string, edit func(torrentmeta.Tiers) (torrentmeta.Tiers, error)) error
	SetFilePriorities(ctx context.Context, id string, changes map[int]torrentdl.FilePriority) error
	SetJobLimits(ctx context.Context, id string, up int64, maxPeers int) error
}

// Control is the part of the download engine the API drives.
type Control interface {
	// Cancel stops the job, moves it to cancelled and, with deleteData, removes its incomplete files.
	Cancel(ctx context.Context, jobID string, deleteData bool) error
}

// Seeding is the seeding manager as the API uses it.
type Seeding interface {
	Policy(ctx context.Context, j job.Job) seeding.Policy
	Live(id string) (seeding.Live, bool)
	// Stop ends the seeding of a job and, with remove, removes its seeding copy.
	Stop(ctx context.Context, id string, remove bool) error
}

// Progress is what the engine reports of a downloading job.
type Progress interface {
	Progress(jobID string) (sabapi.ProgressInfo, bool)
}

// Submission is one torrent handed over by torrents/add.
type Submission struct {
	Torrent  []byte // the uploaded .torrent file; empty for a URL
	Filename string
	URL      string // a magnet link or the address of a .torrent file
	Category string
	Paused   bool
	// Sequential downloads the pieces in order.
	Sequential bool
	// Client names the tool that sent the request, from its User-Agent ("" when unknown).
	Client string
}

// Submitter durably records a new torrent job and returns its id. It returns only after the job is
// stored: the API acknowledges nothing earlier.
type Submitter interface {
	Submit(ctx context.Context, s Submission) ([]string, error)
}

// RejectedError is a submission the Submitter refused. A duplicate is the torrent that is already
// there: qBittorrent answers that as a success.
type RejectedError struct {
	Msg       string
	Duplicate bool
}

func (e *RejectedError) Error() string { return e.Msg }

// AuditEvent is what the API tells the audit log: a login, or a call that changes something. The
// credential is worded by name and prefix, never by its secret.
type AuditEvent struct {
	// Action is "login", "login_failed" or "call".
	Action     string
	Credential string
	Method     string
	Path       string
	Status     int
	IP         string
	// Denied is set for a call that was refused (its scope or the rate limit) and for a failed login.
	Denied bool
	Client string
}

// Options configure an API.
type Options struct {
	Keys       Keys
	Categories Categories
	Jobs       Jobs
	Control    Control
	Seeding    Seeding
	// Torrents serves the per-torrent calls (editTracker, filePrio, the limits); nil answers them as a
	// build without torrent downloads would.
	Torrents  Torrents
	Store     Store
	Submitter Submitter
	Access    *Access
	Progress  Progress // optional: without it a downloading torrent shows no speed or ETA

	// CompleteDir is the completed folder, the save path a client is told; Folders, when set, supplies
	// it and the incomplete folders as they are now.
	CompleteDir   string
	IncompleteDir string
	Folders       *storage.Folders
	// CategoryDir turns a category's destination into the job's output directory (intake.CategoryDir).
	CategoryDir func(dir string) (string, error)
	// GlobalSeeding returns the default seeding limits; nil is seeding on without limits.
	GlobalSeeding func(ctx context.Context) (settings.SeedingDefaults, error)
	// Mappings returns the path mappings of Settings (Integrations): gonzbd's folders as Sonarr and Radarr
	// see them, applied to every path the API reports, as the SABnzbd API does. Nil reports the paths as
	// they are.
	Mappings func(ctx context.Context) []settings.PathMapping
	// DHT says whether the torrent client uses DHT (it does not behind a SOCKS5 proxy); nil is true.
	DHT func(ctx context.Context) bool
	// KeepDeleted says whether deleting a finished torrent moves it to the history archive instead of
	// removing it, as for the SABnzbd API (disable_archive off); nil is true.
	KeepDeleted func(ctx context.Context) bool

	// Actor says who a key a user owns acts for; a key it cannot resolve is refused. Nil leaves every
	// key global.
	Actor func(ctx context.Context, userID int64) (owner.Actor, bool)
	// CategoryAllowed says whether the actor of ctx may add jobs to the category; nil allows all.
	CategoryAllowed func(ctx context.Context, category string) bool
	// OriginAllowed refuses a request whose Origin header names another site (qBittorrent's CSRF
	// check); nil allows all. Sonarr and Radarr send no Origin.
	OriginAllowed func(r *http.Request) bool
	// OnCall is told about every authorized call: the client's name and version from its User-Agent.
	OnCall func(client, version string, scope apikeys.Scope)
	// OnCategory is told the category a call names (the category parameter of add and info).
	OnCategory func(ctx context.Context, category string)
	// Audit receives logins and the calls that change something. It must be cheap.
	Audit func(AuditEvent)

	// Rate and Burst limit each credential; zero is DefaultRate and DefaultBurst.
	Rate, Burst    int
	MaxUploadBytes int64 // request body cap, default 64 MiB
	Now            func() time.Time
	Logger         *slog.Logger
}

// API serves the qBittorrent-compatible endpoints.
type API struct {
	o      Options
	log    *slog.Logger
	now    func() time.Time
	sess   *sessions
	logins *loginLimiter
	rate   *rateLimiter
}

const defaultMaxUpload = 64 << 20

// New returns an API.
func New(o Options) *API {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.MaxUploadBytes <= 0 {
		o.MaxUploadBytes = defaultMaxUpload
	}
	rate, burst := o.Rate, o.Burst
	if rate <= 0 {
		rate = DefaultRate
	}
	if burst <= 0 {
		burst = DefaultBurst
	}
	a := &API{o: o, log: o.Logger, now: o.Now}
	if a.log == nil {
		a.log = slog.Default()
	}
	a.sess = newSessions(a.now)
	a.logins = newLoginLimiter(a.now)
	a.rate = newRateLimiter(a.now, float64(rate), float64(burst))
	return a
}

// class is what a request does.
type class int

const (
	classRead   class = iota // lists and reads
	classAdd                 // adds a torrent
	classWrite               // changes or removes torrents
	classConfig              // changes the configuration (a category)
)

// permitted applies the scope matrix of the SABnzbd API (GONZBD-ADR-13) to the calls of this one:
//
//	main, full     everything
//	add_only       adding and reading
//	read_only      reading
//	own_jobs_only  adding, reading and changing, each limited to the torrents the key added
//
// The other scopes (nzb, widget, metrics, mcp, stream) do not sign in.
func permitted(scope apikeys.Scope, c class) bool {
	switch scope {
	case apikeys.ScopeMain, apikeys.ScopeFull:
		return true
	case apikeys.ScopeAddOnly:
		return c == classRead || c == classAdd
	case apikeys.ScopeReadOnly:
		return c == classRead
	case apikeys.ScopeOwnJobs:
		return c != classConfig
	}
	return false
}

// signsIn is true for the key scopes a client may log in with.
func signsIn(scope apikeys.Scope) bool {
	switch scope {
	case apikeys.ScopeMain, apikeys.ScopeFull, apikeys.ScopeAddOnly, apikeys.ScopeReadOnly, apikeys.ScopeOwnJobs:
		return true
	}
	return false
}

// Routes registers the endpoints below /api/v2. The mux prefixes its patterns with the base URL
// (httpserver.Server does).
func (a *API) Routes(mux interface {
	Handle(pattern string, h http.Handler)
},
) {
	const p = "/api/v2/"
	mux.Handle("POST "+p+"auth/login", http.HandlerFunc(a.login))
	read := func(path string, fn handler) {
		mux.Handle("GET "+p+path, a.guard(classRead, fn))
		mux.Handle("POST "+p+path, a.guard(classRead, fn))
	}
	write := func(path string, c class, fn handler) { mux.Handle("POST "+p+path, a.guard(c, fn)) }

	read("app/version", a.version)
	read("app/webapiVersion", a.webapiVersion)
	read("app/preferences", a.preferences)
	read("torrents/info", a.infoList)
	read("torrents/properties", a.properties)
	read("torrents/files", a.files)
	read("torrents/categories", a.categoriesList)
	// Used by tools other than the arr applications (GONZBD-249): docs/compatibility.md section 7.2.
	read("torrents/trackers", a.trackers)
	read("torrents/downloadLimit", a.limitsOf(false))
	read("torrents/uploadLimit", a.limitsOf(true))
	read("torrents/tags", a.tagsList)
	write("torrents/add", classAdd, a.add)
	write("torrents/createCategory", classConfig, a.createCategory)
	write("torrents/setCategory", classWrite, a.setCategory)
	write("torrents/delete", classWrite, a.deleteTorrents)
	write("torrents/pause", classWrite, a.pause)
	write("torrents/stop", classWrite, a.pause)
	write("torrents/resume", classWrite, a.resume)
	write("torrents/start", classWrite, a.resume)
	write("torrents/addTags", classWrite, a.addTags)
	write("torrents/removeTags", classWrite, a.removeTags)
	write("torrents/setShareLimits", classWrite, a.setShareLimits)
	write("torrents/topPrio", classWrite, a.topPrio)
	write("torrents/setForceStart", classWrite, a.setForceStart)
	write("torrents/editTracker", classWrite, a.editTracker)
	write("torrents/setDownloadLimit", classWrite, a.setLimit(false))
	write("torrents/setUploadLimit", classWrite, a.setLimit(true))
	write("torrents/filePrio", classWrite, a.filePrio)
}

// handler serves one endpoint for an authenticated client.
type handler func(w http.ResponseWriter, r *http.Request, c credential)

func text(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=UTF-8")
	w.WriteHeader(code)
	_, _ = w.Write([]byte(body))
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

// parse reads the form of a request: the query, an urlencoded body or a multipart upload.
func (a *API) parse(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, a.o.MaxUploadBytes)
	var err error
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		err = r.ParseMultipartForm(8 << 20) //nolint:gosec // body capped above
	} else {
		err = r.ParseForm()
	}
	if err != nil {
		text(w, http.StatusBadRequest, "Bad Request")
		return false
	}
	return true
}

func (a *API) audit(e AuditEvent) {
	if a.o.Audit != nil {
		a.o.Audit(e)
	}
}

// label words a credential for the audit log.
func (a *API) label(ctx context.Context, c credential) string {
	switch {
	case c.kind == "login":
		return "qBittorrent API login"
	case c.keyID == "":
		return "main API key"
	}
	k, err := a.o.Keys.GetClient(ctx, c.keyID)
	if err != nil {
		return "API key " + c.keyID
	}
	return `API key "` + k.Name + `" (` + k.Prefix + `)`
}

// login serves POST /api/v2/auth/login: the user name and password of Settings, or a password that
// is a key. The answer is "Ok." with the SID cookie, or "Fails." with status 200 as qBittorrent
// does; an address with too many failures is refused with 403.
func (a *API) login(w http.ResponseWriter, r *http.Request) {
	if !a.o.Access.Enabled() {
		http.NotFound(w, r)
		return
	}
	if a.o.OriginAllowed != nil && !a.o.OriginAllowed(r) {
		text(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	ip := httpserver.ClientIP(r)
	if wait := a.logins.blockedFor(ip); wait > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		text(w, http.StatusForbidden, "Your IP address has been banned after too many failed authentication attempts.")
		return
	}
	if !a.parse(w, r) {
		return
	}
	user, pw := r.FormValue("username"), r.FormValue("password")
	cred, ok := a.checkLogin(r.Context(), user, pw)
	client, _ := sabapi.ClientInfo(r.UserAgent())
	if !ok {
		banned := a.logins.fail(ip)
		a.audit(AuditEvent{Action: "login_failed", Credential: "user " + strconv.Quote(clip(user)), Method: r.Method, Path: "/api/v2/auth/login", Status: http.StatusOK, IP: ip, Denied: true, Client: client})
		if banned {
			text(w, http.StatusForbidden, "Your IP address has been banned after too many failed authentication attempts.")
			return
		}
		text(w, http.StatusOK, "Fails.")
		return
	}
	a.logins.ok(ip)
	sid, err := a.sess.open(cred)
	if err != nil {
		a.log.Error("qbitapi: session", "err", err)
		text(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}
	//nolint:gosec // HttpOnly and SameSite are set; Secure follows the connection (a proxy may terminate TLS)
	http.SetCookie(w, &http.Cookie{Name: "SID", Value: sid, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: httpserver.Secure(r)})
	a.audit(AuditEvent{Action: "login", Credential: cred.label, Method: r.Method, Path: "/api/v2/auth/login", Status: http.StatusOK, IP: ip, Client: client})
	text(w, http.StatusOK, "Ok.")
}

func clip(s string) string {
	if len(s) > 64 {
		return s[:64]
	}
	return s
}

// checkLogin resolves a login to a credential.
func (a *API) checkLogin(ctx context.Context, user, pw string) (credential, bool) {
	if _, ok := a.o.Access.Check(user, pw); ok {
		return credential{kind: "login", scope: apikeys.ScopeFull, label: "qBittorrent API login", gen: a.o.Access.gen.Load()}, true
	}
	return a.keyCredential(ctx, pw)
}

// keyCredential resolves a key to a credential.
func (a *API) keyCredential(ctx context.Context, key string) (credential, bool) {
	if key == "" {
		return credential{}, false
	}
	p, err := a.o.Keys.Identify(ctx, key)
	if err != nil {
		a.log.Error("qbitapi: key check", "err", err)
		return credential{}, false
	}
	if !signsIn(p.Scope) {
		return credential{}, false
	}
	c := credential{kind: "key", scope: p.Scope, keyID: p.KeyID, ownerID: p.OwnerID, secret: key}
	c.label = a.label(ctx, c)
	return c, true
}

// authenticate returns the credential of a request: a Bearer key, or the session of the SID cookie.
func (a *API) authenticate(r *http.Request) (credential, bool) {
	// A Bearer header is a key. Another Authorization header (Radarr sends Basic with every request,
	// whatever it did to sign in) means nothing here: the session of the cookie decides.
	if tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
		return a.keyCredential(r.Context(), strings.TrimSpace(tok))
	}
	c, err := r.Cookie("SID")
	if err != nil {
		return credential{}, false
	}
	cred, ok := a.sess.get(c.Value)
	if !ok {
		return credential{}, false
	}
	// A session ends with the credential it was opened with: a key that was revoked, disabled or
	// replaced, or the API's own login after its user name or password changed.
	valid := cred.kind == "login" && cred.gen == a.o.Access.gen.Load()
	if cred.kind == "key" {
		now, ok := a.keyCredential(r.Context(), cred.secret)
		valid = ok && now.keyID == cred.keyID && now.scope == cred.scope
		cred = now
	}
	if !valid {
		a.sess.drop(c.Value)
		return credential{}, false
	}
	return cred, true
}

// statusRecorder remembers the status a handler wrote.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (w *statusRecorder) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// guard authenticates, rate limits and authorizes a request, then runs fn. A request without a valid
// credential is answered 403, which is what makes Sonarr and Radarr sign in again.
func (a *API) guard(c class, fn handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.o.Access.Enabled() {
			http.NotFound(w, r)
			return
		}
		if a.o.OriginAllowed != nil && !a.o.OriginAllowed(r) {
			text(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		ip := httpserver.ClientIP(r)
		cred, ok := a.authenticate(r)
		if !ok {
			if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
				// A key nobody holds counts as a failed login of the address.
				a.logins.fail(ip)
			}
			text(w, http.StatusForbidden, "Forbidden")
			return
		}
		client, version := sabapi.ClientInfo(r.UserAgent())
		path := r.URL.Path
		if ok, wait := a.rate.take(cred.limitKey()); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
			a.audit(AuditEvent{Action: "call", Credential: cred.label, Method: r.Method, Path: path, Status: http.StatusTooManyRequests, IP: ip, Denied: true, Client: client})
			text(w, http.StatusTooManyRequests, "Too Many Requests")
			return
		}
		if !permitted(cred.scope, c) {
			a.audit(AuditEvent{Action: "call", Credential: cred.label, Method: r.Method, Path: path, Status: http.StatusForbidden, IP: ip, Denied: true, Client: client})
			text(w, http.StatusForbidden, "Forbidden")
			return
		}
		act := owner.Actor{ID: owner.System} // a global credential: the jobs it adds belong to no person
		if cred.ownerID != 0 {
			var ok bool
			if a.o.Actor != nil {
				act, ok = a.o.Actor(r.Context(), cred.ownerID)
			}
			if !ok || (act.Scoped && c == classConfig) {
				text(w, http.StatusForbidden, "Forbidden")
				return
			}
		}
		ctx := owner.With(r.Context(), act)
		if a.o.OnCall != nil {
			a.o.OnCall(client, version, cred.scope)
		}
		if cred.keyID != "" {
			a.o.Keys.Touch(ctx, cred.keyID, strings.TrimSpace(client+" "+version))
		}
		if !a.parse(w, r) {
			return
		}
		if r.MultipartForm != nil {
			defer func() { _ = r.MultipartForm.RemoveAll() }()
		}
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		fn(rec, r.WithContext(ctx), cred)
		if c != classRead {
			a.audit(AuditEvent{Action: "call", Credential: cred.label, Method: r.Method, Path: path, Status: rec.status, IP: ip, Client: client})
		}
	})
}

// owned limits ids to the jobs a key limited to its own jobs added; every other credential keeps them
// all.
func (a *API) owned(ctx context.Context, c credential, ids []string) ([]string, error) {
	if c.scope != apikeys.ScopeOwnJobs || c.keyID == "" {
		return ids, nil
	}
	own, err := a.o.Keys.Owned(ctx, c.keyID)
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

// internal answers an unexpected error.
func (a *API) internal(w http.ResponseWriter, err error) {
	if errors.Is(err, context.Canceled) {
		return
	}
	a.log.Error("qbitapi: request failed", "err", err)
	text(w, http.StatusInternalServerError, "Internal Server Error")
}

func (a *API) complete() string {
	if a.o.Folders != nil {
		return a.o.Folders.Complete()
	}
	return a.o.CompleteDir
}

func (a *API) incompleteRoots() []string {
	if a.o.Folders != nil {
		return a.o.Folders.IncompleteRoots()
	}
	if a.o.IncompleteDir == "" {
		return nil
	}
	return []string{a.o.IncompleteDir}
}

var errNoCategory = errors.New("category does not exist")

func (a *API) category(ctx context.Context, name string) (categories.Category, error) {
	cs, err := a.o.Categories.List(ctx)
	if err != nil {
		return categories.Category{}, err
	}
	if name == "" || name == categories.Default {
		return cs[0], nil
	}
	for _, c := range cs {
		if strings.EqualFold(c.Name, name) {
			return c, nil
		}
	}
	return categories.Category{}, fmt.Errorf("%w: %q", errNoCategory, name)
}
