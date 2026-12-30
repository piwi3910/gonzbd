// Package api is Gonzo's native JSON API under /api/v1. It does no
// authentication of its own: the caller wraps the routes with the auth
// middleware. The routes are documented in api/openapi.yaml, and a test keeps
// the two in step.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/acmetls"
	"github.com/piwi3910/gonzo/internal/activity"
	"github.com/piwi3910/gonzo/internal/audit"
	"github.com/piwi3910/gonzo/internal/auth"
	"github.com/piwi3910/gonzo/internal/backup"
	"github.com/piwi3910/gonzo/internal/backup/remote"
	"github.com/piwi3910/gonzo/internal/clients"
	"github.com/piwi3910/gonzo/internal/crossretry"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/dscp"
	"github.com/piwi3910/gonzo/internal/engine"
	"github.com/piwi3910/gonzo/internal/events"
	"github.com/piwi3910/gonzo/internal/forecast"
	"github.com/piwi3910/gonzo/internal/geo"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/integrations"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/jobview"
	"github.com/piwi3910/gonzo/internal/linespeed"
	"github.com/piwi3910/gonzo/internal/logring"
	"github.com/piwi3910/gonzo/internal/netdns"
	"github.com/piwi3910/gonzo/internal/notify"
	"github.com/piwi3910/gonzo/internal/outbound"
	"github.com/piwi3910/gonzo/internal/passwordsrc"
	"github.com/piwi3910/gonzo/internal/plugins"
	"github.com/piwi3910/gonzo/internal/postproc"
	"github.com/piwi3910/gonzo/internal/prefs"
	"github.com/piwi3910/gonzo/internal/queuepolicy"
	"github.com/piwi3910/gonzo/internal/queuestate"
	"github.com/piwi3910/gonzo/internal/quota"
	"github.com/piwi3910/gonzo/internal/remotedl"
	"github.com/piwi3910/gonzo/internal/rss"
	"github.com/piwi3910/gonzo/internal/schedule"
	"github.com/piwi3910/gonzo/internal/search"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/sorting"
	"github.com/piwi3910/gonzo/internal/stats"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/store"
	"github.com/piwi3910/gonzo/internal/stream"
	"github.com/piwi3910/gonzo/internal/syshealth"
	"github.com/piwi3910/gonzo/internal/timedstatus"
	"github.com/piwi3910/gonzo/internal/tlsverify"
	"github.com/piwi3910/gonzo/internal/torrentnet"
	"github.com/piwi3910/gonzo/internal/tuning"
	"github.com/piwi3910/gonzo/internal/unimported"
	"github.com/piwi3910/gonzo/internal/update"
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
	// RetryPlan says what a retry of a failed job would do (articles kept and
	// fetched), for the answer of the retry (GONZBD-212). Nil leaves it out.
	RetryPlan RetryPlanFunc
	// StageLogs returns the job's post-processing attempts with their logs
	// (GET /api/v1/jobs/{id}/logs). Nil serves an empty list.
	StageLogs func(ctx context.Context, jobID string) ([]postproc.AttemptLog, error)
	// HTTPSites holds the credentials per site of web file downloads (GONZBD-224); nil serves an empty
	// list.
	HTTPSites *httpdl.Sites
	// HTTP is the web file downloader (GONZBD-224); nil leaves the mirrors and the live numbers of a web job out of
	// its detail.
	HTTP HTTPControl
	// Debrid builds the clients of the debrid accounts (GONZBD-227); nil serves no accounts.
	Debrid *debrid.Manager
	// DebridRules holds the routing rules for debrid (GONZBD-294); nil serves none.
	DebridRules *debrid.Rules
	// Torrent controls the torrent downloader (GONZBD-228); nil leaves the live file progress and the
	// download order of a running job out.
	Torrent TorrentControl
	// Seeding is the seeding of finished torrents (GONZBD-229); nil leaves it out of the API.
	Seeding SeedingControl
	// RemoteSources holds the saved remote sources of remote file downloads (GONZBD-226); nil answers 501.
	RemoteSources *remotedl.Sources
	// RemoteEnv is what the remote file clients take from the running application (the outbound proxy of S3
	// and WebDAV); nil connects directly.
	RemoteEnv func() remote.Env
	// Intake validates and stores submissions (categories, duplicates, URL
	// fetching). Nil means a plain service without categories.
	Intake *intake.Service
	// Schedule serves GET/PUT /api/v1/schedules; nil answers 501.
	Schedule *schedule.Scheduler
	// Hours serves the provider hours of a server, /api/v1/servers/{id}/hours
	// (GONZBD-243); nil answers 501.
	Hours *tuning.HourTuner
	// StorageDirs are the directories GET /api/v1/storage reports.
	StorageDirs []StorageDir
	// Queue holds the live queue numbers (see package queuestate). Nil makes
	// the API create one of its own, which has no engine progress to show.
	Queue *queuestate.Tracker
	// Timer ends timed pauses and limits; the API tells it when one is set.
	// Nil leaves them without an effect.
	Timer *timedstatus.Timer
	// StorageProgress reports a running job's downloaded bytes and speed, for
	// the storage forecast; nil means every job is taken as not started.
	StorageProgress func(jobID string) (done, speed int64, ok bool)
	// Store lets the job views read checkpoints and server totals and the
	// audit log write; nil disables the views and the audit entries.
	Store *store.Store
	// Live reads a running job's articles (the engine); nil serves every job
	// from its checkpoints.
	Live jobview.Live
	// ServerSource gives the job views server names, connection figures and
	// the connections to health-check with (the server manager).
	ServerSource jobview.Servers
	// EngineStats reads the engine's buffer pressure for the speed
	// explanation; nil leaves that evidence out.
	EngineStats func() engine.Stats
	// CompleteDir and IncompleteDir bound what DELETE /api/v1/history with
	// delete_files may remove: published output below CompleteDir (or a
	// category folder) and the job's own folder below IncompleteDir.
	CompleteDir, IncompleteDir string
	// Folders and Storage are the live storage settings and the service that
	// changes them (GONZBD-153). With Folders set, the directories above and
	// StorageDirs give only their roles; the paths and thresholds are the
	// live ones. Storage nil answers 501 on PUT /api/v1/storage/settings.
	Folders *storage.Folders
	Storage *storage.Service
	// Unimported counts the finished output nobody imported, for the Storage page
	// (GONZBD-261); nil leaves the count out.
	Unimported *unimported.Service
	// Stats serves GET /api/v1/stats/*; nil answers 501.
	Stats *stats.Service
	// Providers measures the servers per article age and ranks them
	// (GONZBD-204); Forecasts records the completion forecast of each job
	// and its accuracy (GONZBD-203). Either nil leaves that feature out.
	Providers *stats.Providers
	Forecasts *forecast.Service
	// Activity serves GET /api/v1/activity and records what the API does
	// (GONZBD-135); nil answers 501 and records nothing.
	Activity *activity.Service
	// Logs serves GET /api/v1/logs and PUT /api/v1/logs/level; nil answers 501.
	Logs *logring.Ring
	// Profiling turns on GET /api/v1/debug/pprof/{name} (GONZO_PROFILING); off, it answers 404.
	Profiling bool
	// Notify delivers the test notification of a channel; with Store it
	// enables /api/v1/notifications/channels.
	Notify *notify.Dispatcher
	// Stream serves a job's media files over range requests and StreamSigner makes
	// the signed links to them (GONZBD-205); nil answers 501.
	Stream       *stream.Service
	StreamSigner *auth.StreamSigner
	// PushActions checks the tokens of the buttons on push notifications (GONZBD-239); nil answers 501.
	PushActions PushActionUser
	// Integrations runs the actions of the 3rd-party integrations and their
	// tests (GONZBD-211); nil answers 501 for those calls.
	Integrations *integrations.Runner

	// GONZBD-137: the Settings panes.
	//
	// Backups serves /api/v1/backups; nil answers 501.
	Backups *backup.Service
	// BackupDestinations and BackupUploader serve /api/v1/backup-destinations
	// (GONZBD-213); nil answers 501.
	BackupDestinations *backup.Destinations
	BackupUploader     *backup.Uploader
	// RevealGuard runs before the backup key is shown (GONZBD-161): it passes
	// for a signed-in browser session that carries its CSRF token, and writes
	// the refusal itself. Nil refuses to show the key.
	RevealGuard func(w http.ResponseWriter, r *http.Request) bool
	// Clients lists the clients seen on the SABnzbd API; nil lists none.
	Clients *clients.Tracker
	// Watch applies and scans the watched folder; nil answers 501 for a scan.
	Watch *intake.WatchController
	// ConfigWatchDir is the watched folder of the configuration, used until
	// one is stored in the settings.
	ConfigWatchDir string
	// DirectUnpackDefault is the direct unpack default of the configuration,
	// used until one is stored in the settings.
	DirectUnpackDefault bool
	// HardLinkDev replaces the device lookup of the hard link check
	// (GONZBD-188); nil is storage.DeviceID. It is a test seam.
	HardLinkDev storage.DevFunc

	// GONZBD-140: preferences, search and the setup state.
	//
	// PrefsUser names the user whose preferences a request reads and writes:
	// the session's user id or name. Nil, or an empty answer, uses the single
	// global row; a user without a row of their own reads that row until they
	// save.
	PrefsUser func(*http.Request) string

	// GONZBD-154: the General, Network and About panes.
	//
	// Runtime holds what the process was started with.
	Runtime Runtime
	// OutboundProxy is told the proxy when it is saved; nil keeps it stored only.
	OutboundProxy *outbound.Proxy
	// TLSPolicy is the live switch of certificate verification (GONZBD-345); a change is applied to it
	// at once. Nil keeps a private one, which no client reads.
	TLSPolicy *tlsverify.Policy
	// GONZBD-183: NewsProxy is the global SOCKS5 proxy for news servers;
	// OnNewsProxy runs after it is saved so the servers reconnect through it.
	NewsProxy   *outbound.NewsProxy
	OnNewsProxy func(context.Context) error
	// GONZBD-343: DNS is the set of DNS servers outbound connections use; a saved change applies to it at once.
	DNS *netdns.Set
	// DSCP marks the traffic per class (GONZBD-258); the API sets it when an
	// admin saves the Traffic marking section and reports whether it took effect.
	DSCP *dscp.Marker
	// ACME gets and renews the certificate for the web server's own HTTPS (GONZBD-350); nil leaves
	// the setting unavailable.
	ACME *acmetls.Service
	// Updates is the release check About reports on and wakes when it is
	// turned on; nil reports it as off.
	Updates *update.Checker
	// Geo is the IP-to-country database (GONZBD-332); nil when the build has
	// none. About reports it; later features place peers in a country with it.
	Geo *geo.DB

	// GONZBD-155: StatsResetters forget the statistics held outside Stats on
	// POST /api/v1/stats/reset (server counters, tuner learning), in order.
	StatsResetters []StatsResetter
	// GONZBD-157: the Queue order card and speed limits as a share of the line.
	//
	// QueuePolicy stores where new jobs go; nil answers 501. LineSpeed is the
	// measured line speed percent limits resolve against; nil reads as none
	// measured.
	QueuePolicy *queuepolicy.Repo
	LineSpeed   *linespeed.Tracker
	// Quota holds the download allowance of each user (GONZBD-242); nil answers 501.
	Quota *quota.Tracker

	// RSS polls the feeds behind /api/v1/rss (GONZBD-190); nil answers 501.
	RSS *rss.Service
	// Indexers serves /api/v1/indexers and the release search (GONZBD-201, GONZBD-202); nil answers 501.
	Indexers *indexers.Service
	// CrossRetry reads what the cross-protocol retry did for a job (GONZBD-319); nil answers 501.
	CrossRetry *crossretry.Attempts
	// Passwords serves the archive password list sources (GONZBD-235); nil answers 501.
	Passwords *passwordsrc.Service

	// GONZBD-195: the system health checks and the speed tests; nil answers 501.
	Health     *syshealth.Service
	SpeedTests *syshealth.Tests

	// Plugins serves /api/v1/plugins (GONZBD-197); nil answers 501.
	Plugins *plugins.Manager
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

	intake        *intake.Service
	httpSites     *httpdl.Sites
	debrid        *debrid.Manager
	debridRules   *debrid.Rules
	http          HTTPControl
	torrent       TorrentControl
	seeding       SeedingControl                     // GONZBD-229
	torrentIfaces func() ([]torrentnet.Iface, error) // tests; nil lists the system's interfaces
	schedule      *schedule.Scheduler
	hours         *tuning.HourTuner
	storageDirs   []StorageDir
	qs            *queuestate.Tracker
	timer         *timedstatus.Timer
	stor          *storageService
	stats         *stats.Service
	providers     *stats.Providers  // GONZBD-204
	forecasts     *forecast.Service // GONZBD-203
	srvSource     jobview.Servers
	reprocess     func(context.Context, string) error
	retryPlan     RetryPlanFunc
	stageLogs     func(context.Context, string) ([]postproc.AttemptLog, error)
	detail        *jobview.Service
	stream        *stream.Service    // GONZBD-205
	streamSigner  *auth.StreamSigner // GONZBD-205
	pushActions   PushActionUser     // GONZBD-239
	audit         *audit.Log
	tlsPolicy     *tlsverify.Policy
	engineStats   func() engine.Stats

	completeDir, incompleteDir string
	folders                    *storage.Folders // live storage settings (GONZBD-153); nil: the fixed directories above
	storageSvc                 *storage.Service
	unimp                      *unimported.Service
	chownCheck                 func() bool // test seam of privdrop.CanChown
	hsum                       historySummaryCache
	probes                     probes     // the last test of each debrid account and remote source (GONZBD-280)
	inUse                      kindsInUse // which protocols have jobs (GONZBD-280)

	act                 *activity.Service
	logs                *logring.Ring
	profiling           bool
	notifRepo           *notify.Repo
	integ               *integrations.Repo    // GONZBD-211
	runner              *integrations.Runner  // GONZBD-211
	nlog                *notify.Log           // GONZBD-207
	quotaAlerts         *activity.QuotaAlerts // GONZBD-184
	push                *notify.PushRepo      // GONZBD-139
	disp                *notify.Dispatcher
	backups             *backup.Service
	destinations        *backup.Destinations
	remoteSources       *remotedl.Sources
	remoteEnv           func() remote.Env
	uploader            *backup.Uploader
	revealGuard         func(w http.ResponseWriter, r *http.Request) bool
	clients             *clients.Tracker
	watch               *intake.WatchController
	configWatchDir      string
	directUnpackDefault bool
	hardLinkDev         storage.DevFunc
	prefs               *prefs.Repo
	prefsKey            func(*http.Request) string
	srch                *search.Service
	runtime             Runtime
	proxy               *outbound.Proxy
	newsProxy           *outbound.NewsProxy
	onNewsProxy         func(context.Context) error
	dns                 *netdns.Set
	dscp                *dscp.Marker
	acme                *acmetls.Service
	updates             *update.Checker
	geo                 *geo.DB
	resetters           []StatsResetter
	queuePolicy         *queuepolicy.Repo
	quota               *quota.Tracker
	lineSpeed           *linespeed.Tracker
	rss                 *rss.Service
	indexers            *indexers.Service    // GONZBD-201
	crossRetry          *crossretry.Attempts // GONZBD-319
	health              *syshealth.Service   // GONZBD-195
	speedTests          *syshealth.Tests     // GONZBD-195
	sorters             *sorting.Repo        // GONZBD-191
	plugins             *plugins.Manager     // GONZBD-197
	store               *store.Store
	checkSlots          chan struct{} // health checks on intake running (bounded)
	inspectDeadline     time.Duration // how long POST /jobs/inspect works (GONZBD-314); 0 is the default
	inspectMetadata     time.Duration // how long it waits for the metadata of a magnet link; 0 is the default
	inspectCache        time.Duration // how long its cache questions to debrid services may take in all; 0 is the default
	checkWaiting        atomic.Int32  // ... running or waiting
	preSlots            chan struct{} // pre-submit health checks running (GONZBD-158, bounded)

	passwords *passwordsrc.Service // GONZBD-235

	owners ownerCache // who owns a job, for the event stream (GONZBD-241)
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
	a.intake = o.Intake
	a.httpSites = o.HTTPSites
	a.debrid = o.Debrid
	a.debridRules = o.DebridRules
	a.http = o.HTTP
	a.torrent = o.Torrent
	a.seeding = o.Seeding
	a.remoteSources, a.remoteEnv = o.RemoteSources, o.RemoteEnv
	if a.intake == nil {
		a.intake = intake.New(intake.Options{Jobs: o.Jobs, Logger: a.log})
	}
	a.schedule, a.storageDirs = o.Schedule, o.StorageDirs
	a.hours = o.Hours
	a.stor = newStorageService(a, o.StorageProgress)
	a.stats = o.Stats
	a.providers, a.forecasts, a.srvSource = o.Providers, o.Forecasts, o.ServerSource
	a.reprocess = o.Reprocess
	a.retryPlan = o.RetryPlan
	a.completeDir, a.incompleteDir = o.CompleteDir, o.IncompleteDir
	a.folders, a.storageSvc = o.Folders, o.Storage
	a.unimp = o.Unimported
	a.backups, a.clients, a.watch = o.Backups, o.Clients, o.Watch
	a.destinations, a.uploader = o.BackupDestinations, o.BackupUploader
	a.revealGuard = o.RevealGuard
	a.configWatchDir, a.directUnpackDefault = o.ConfigWatchDir, o.DirectUnpackDefault
	a.hardLinkDev = o.HardLinkDev
	a.checkSlots = make(chan struct{}, intakeChecksAtOnce)
	a.preSlots = make(chan struct{}, preChecksAtOnce)
	a.stageLogs = o.StageLogs
	a.timer = o.Timer
	a.engineStats = o.EngineStats
	if o.Store != nil {
		a.detail = jobview.New(jobview.Options{Jobs: o.Jobs, Store: o.Store, Live: o.Live, Servers: o.ServerSource})
		a.audit = audit.New(o.Store)
		a.notifRepo, a.nlog = notify.NewRepo(o.Store), notify.NewLog(o.Store)
		a.quotaAlerts = activity.NewQuotaAlerts(o.Store)
		a.integ, a.push = integrations.NewRepo(o.Store), notify.NewPushRepo(o.Store)
		a.store, a.prefs, a.prefsKey = o.Store, prefs.New(o.Store), o.PrefsUser
		a.srch = &search.Service{DB: o.Store.Read(), Servers: serverRefs(o.ServerSource)}
		a.sorters = sorting.NewRepo(o.Store)
	}
	a.act, a.logs, a.disp = o.Activity, o.Logs, o.Notify
	a.profiling = o.Profiling
	a.runner = o.Integrations
	a.stream, a.streamSigner = o.Stream, o.StreamSigner
	a.pushActions = o.PushActions
	a.runtime, a.proxy, a.updates, a.geo = o.Runtime, o.OutboundProxy, o.Updates, o.Geo
	a.newsProxy, a.onNewsProxy = o.NewsProxy, o.OnNewsProxy
	a.dns = o.DNS
	a.dscp = o.DSCP
	a.acme = o.ACME
	if a.tlsPolicy = o.TLSPolicy; a.tlsPolicy == nil {
		a.tlsPolicy = &tlsverify.Policy{}
	}
	a.resetters = o.StatsResetters
	a.queuePolicy, a.lineSpeed = o.QueuePolicy, o.LineSpeed
	a.quota = o.Quota
	a.rss = o.RSS
	a.indexers = o.Indexers
	a.crossRetry = o.CrossRetry
	a.passwords = o.Passwords
	a.health, a.speedTests = o.Health, o.SpeedTests
	a.plugins = o.Plugins
	if a.audit != nil && a.act != nil {
		a.audit.OnAppend = a.act.FromAudit // the Audit tab of the activity log
	}
	if a.qs = o.Queue; a.qs == nil {
		qo := queuestate.Options{Jobs: o.Jobs, Settings: o.Settings}
		if o.Bus != nil {
			qo.Bus = o.Bus
		}
		a.qs = queuestate.New(qo)
		a.qs.Watch(o.Jobs)
	}
	a.qs.SetUpload(a.uploadView) // GONZBD-309
	if a.bus != nil {
		// Every committed job change, including the engine's transitions,
		// reaches live clients on topic "jobs".
		o.Jobs.OnChange(func(j job.Job) { a.bus.Publish("jobs", j.ID, a.jobEvent(j)) })
		// A user is told about its own jobs only (GONZBD-241).
		a.bus.SetViewer(a.eventView)
	}
	return a
}

// Routes registers every route on mux using Go 1.22 method patterns.
func (a *API) Routes(mux interface {
	Handle(pattern string, h http.Handler)
},
) {
	h := func(p string, f http.HandlerFunc) {
		if isJobRoute(p) {
			f = a.ownedJob(f) // a job of another owner answers 404 on every route of the job
		}
		mux.Handle(p, f)
	}
	h("POST /api/v1/jobs", a.submitJobs)
	h("POST /api/v1/jobs/check-duplicates", a.checkDuplicates)
	h("POST /api/v1/jobs/links", a.addLinkList)    // GONZBD-254
	h("POST /api/v1/jobs/inspect", a.inspectItems) // GONZBD-314
	a.categoryRoutes(h)
	a.categoryOrderRoutes(h)
	a.settingsPaneRoutes(h) // GONZBD-137
	a.prefsRoutes(h)        // GONZBD-140
	a.instanceRoutes(h)     // GONZBD-154
	a.dscpRoutes(h)         // GONZBD-258
	a.acmeRoutes(h)         // GONZBD-350
	a.scheduleRoutes(h)
	a.scheduleOverrideRoutes(h) // GONZBD-145
	a.hoursRoutes(h)            // GONZBD-243
	a.storageSettingsRoutes(h)  // GONZBD-153
	a.fsRoutes(h)
	a.statsRoutes(h)
	a.integrationRoutes(h) // GONZBD-155
	a.activityRoutes(h)
	a.integrationAppRoutes(h) // GONZBD-211
	a.webhookAliasRoutes(h)   // deprecated aliases of v0.1.0
	a.notifLogRoutes(h)       // GONZBD-207
	a.quotaAlertRoutes(h)     // GONZBD-184
	a.pushRoutes(h)
	a.pushActionRoutes(h)
	a.queueOrderRoutes(h)     // GONZBD-157
	a.quotaRoutes(h)          // GONZBD-242
	a.rssRoutes(h)            // GONZBD-190
	a.dashboardRoutes(h)      // GONZBD-331
	a.indexerRoutes(h)        // GONZBD-201, GONZBD-202
	a.healthRoutes(h)         // GONZBD-195
	a.protocolHealthRoutes(h) // GONZBD-280
	a.sourcesRoutes(h)        // GONZBD-304
	a.protocolRoutes(h)       // GONZBD-308
	a.sorterRoutes(h)         // GONZBD-191
	a.pluginRoutes(h)         // GONZBD-197
	a.pluginInstallRoutes(h)  // GONZBD-199
	a.pluginUIRoutes(h)       // GONZBD-198
	a.forecastRoutes(h)       // GONZBD-203, GONZBD-204
	a.profilingRoutes(h)
	h("GET /api/v1/queue", a.queueList)
	h("GET /api/v1/queue/summary", a.queueSummary)
	h("GET /api/v1/queue/protocols", a.queueProtocols)
	h("POST /api/v1/jobs/bulk", a.bulkJobs)
	h("POST /api/v1/jobs/{id}/force", a.forceJob)
	h("GET /api/v1/history", a.history)
	h("GET /api/v1/history/retention", a.getRetention)
	h("PUT /api/v1/history/retention", a.putRetention)
	a.detailRoutes(h)
	a.torrentRoutes(h)      // GONZBD-228
	a.torrentFilesRoutes(h) // GONZBD-250
	a.seedingRoutes(h)      // GONZBD-229
	a.peerCountryRoutes(h)  // GONZBD-334
	a.streamRoutes(h)       // GONZBD-205
	a.historyRoutes(h)
	h("GET /api/v1/jobs/{id}/logs", a.jobLogs)
	h("GET /api/v1/jobs/{id}", a.getJob)
	h("PATCH /api/v1/jobs/{id}", a.patchJob)
	h("POST /api/v1/jobs/{id}/pause", a.pause)
	h("POST /api/v1/jobs/{id}/resume", a.resume)
	h("POST /api/v1/jobs/{id}/cancel", a.cancel)
	h("POST /api/v1/jobs/{id}/postprocess", a.postprocess)
	h("GET /api/v1/status", a.getStatus)
	h("GET /api/v1/widget", a.getWidget)
	h("PUT /api/v1/status", a.putStatus)
	a.passwordSourceRoutes(h)
	if a.bus != nil {
		mux.Handle("GET /api/v1/events", a.bus.Handler())
	}
}

// ---- JSON helpers ----

type errorBody struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
	// ExistingID names the job a duplicate submission collided with.
	ExistingID string `json:"existing_id,omitempty"`
	// By says how a duplicate was recognised: "hash" (the same NZB), "info_hash" (the same
	// torrent), "url" (the same address) or "name" (the same name and size).
	By string `json:"by,omitempty"`
	// Field names the request field a validation error is about, so a form
	// can show it next to that field.
	Field string `json:"field,omitempty"`
	// Reason is a stable machine code for a refusal (see /jobs/{id}/force).
	Reason string `json:"reason,omitempty"`
	// Code is the code the web app renders in the user's language, with Params (the speed tests,
	// GONZBD-349); Error stays the English text.
	Code string `json:"code,omitempty"`
	// Params are the values a client puts in the text of Reason (for kind_not_supported, the kind);
	// absent when the reason has none.
	Params map[string]string `json:"params,omitempty"`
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
	if refuseDisabledProtocol(w, err) { // GONZBD-308: every way a job is added ends here
		return
	}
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
	// Failure is why a failed job failed (and user.cancelled for a cancelled
	// one), as a stable code with parameters and text; absent otherwise.
	Failure *reasonDTO `json:"failure,omitempty"`
	// PausedReason says why a paused job is paused when Gonzo recorded it paused at intake:
	// "start_paused" (the request or the instance default asked for it, GONZBD-313) or
	// "protocol_disabled" (the user switched the job's protocol off, GONZBD-308) or "protocol_paused"
	// (the user paused the job's protocol, GONZBD-311). Absent for a job the
	// user paused, any other held job and every other state.
	PausedReason string `json:"paused_reason,omitempty"`
	// PausedParams are the facts of PausedReason: protocol for "protocol_disabled" and
	// "protocol_paused", the job's protocol switched off in Settings (GONZBD-308) or paused
	// (GONZBD-311); absent for "start_paused".
	PausedParams map[string]any `json:"paused_params,omitempty"`
	// OwnerID is the user that added the job; 0 for the system: a job no person added (the
	// watched folder, RSS, an app using a global key). Owner is the username, set in the lists
	// and the job's detail, and absent for the system (GONZBD-241).
	OwnerID int64  `json:"owner_id"`
	Owner   string `json:"owner,omitempty"`
	// SpeedLimit is the job's own speed limit in bytes per second; 0 is none (GONZBD-252).
	SpeedLimit int64 `json:"speed_limit"`
	// SourceKind is where the job's data comes from: nzb, http, torrent, remote or debrid
	// (GONZBD-223). Every job recorded before kinds existed is nzb.
	SourceKind job.Kind `json:"source_kind"`
}

func toDTO(j job.Job) jobDTO {
	d := jobDTO{
		ID: j.ID, Name: j.Name, Category: j.Category, Priority: j.Priority, State: j.State,
		Explanation: j.Explanation, Bytes: j.Bytes, CreatedAt: j.CreatedAt, UpdatedAt: j.UpdatedAt,
		OwnerID: j.OwnerID, SpeedLimit: j.SpeedLimit, SourceKind: j.Kind,
	}
	if d.SourceKind == "" {
		d.SourceKind = job.KindNZB
	}
	if j.State == job.Failed || j.State == job.Cancelled {
		d.Failure = toReasonDTO(j.Reason)
	}
	if j.State == job.Paused && j.Reason.Code == job.ReasonStartPaused {
		d.PausedReason = string(job.ReasonStartPaused)
	}
	if j.State == job.Paused && (j.Reason.Code == job.ReasonProtocolDisabled || j.Reason.Code == job.ReasonProtocolPaused) {
		d.PausedReason, d.PausedParams = string(j.Reason.Code), j.Reason.Params
	}
	return d
}

// publish pushes the job's current state to live clients.
func (a *API) publish(ctx context.Context, id string) {
	if a.bus == nil {
		return
	}
	if j, err := a.jobs.Get(ctx, id); err == nil {
		a.bus.Publish("jobs", id, a.jobEvent(j))
	}
}

// ---- listing ----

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
	dto := toDTO(j)
	dto.Owner = a.ownerNames(r.Context())[j.OwnerID]
	writeJSON(w, http.StatusOK, struct {
		Job         jobDTO          `json:"job"`
		Transitions []transitionDTO `json:"transitions"`
		Detail      jobDetailDTO    `json:"detail"`
	}{dto, ts, a.detailOf(r.Context(), j, h)})
}

// ---- queue operations ----

func (a *API) patchJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var body patchBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body", err.Error())
		return
	}
	if body.Priority == nil && body.Position == nil && !body.hasFields() {
		writeErr(w, http.StatusBadRequest, "nothing to change", `send "priority", "position", "category", "name", "password", "post_process", "output_dir", "paused_until", "direct_unpack", "speed_limit" and/or "notify_on_completion"`)
		return
	}
	if body.Position != nil && *body.Position < 0 {
		writeErr(w, http.StatusBadRequest, "invalid position", "position is zero-based and must not be negative")
		return
	}
	if body.hasFields() && !a.patchFields(w, r, id, body) {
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
		a.bus.Publish("jobs", id, a.jobEvent(j))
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
	// BandwidthPercent is the limit as a share of the measured line speed when it
	// was given as one (GONZBD-157), 0 when the limit is in bytes or off. While
	// no line speed is measured, bandwidth_limit is 0 and the percent does nothing.
	BandwidthPercent int `json:"bandwidth_percent"`
	// PauseUntil is when a timed pause ends by itself; absent otherwise.
	PauseUntil *time.Time `json:"pause_until,omitempty"`
	// LimitUntil is when a timed bandwidth limit lifts; absent otherwise.
	LimitUntil *time.Time `json:"limit_until,omitempty"`
	// LimitSource says who set the limit in force: "manual" or "rule" (a
	// schedule rule). Absent while there is no limit.
	LimitSource string `json:"limit_source,omitempty"`
	// Speed holds the limit of every protocol, the alternative values and what applies now
	// (GONZBD-251); bandwidth_limit above stays the global limit as stored.
	Speed speedDTO `json:"speed"`
	// PausedProtocols lists the protocols the user paused (GONZBD-311), as source kinds; empty when
	// none. downloads_paused above is the global pause and wins over it.
	PausedProtocols []string `json:"paused_protocols"`
	// ProtocolPauseUntil is when the timed pause of each paused protocol ends by itself; a protocol
	// without an end is not in it, and the object is absent while no protocol has one.
	ProtocolPauseUntil map[string]time.Time `json:"protocol_pause_until,omitempty"`
	// SeedingPaused is true while uploading is paused (GONZBD-312): no torrent sends data, downloads
	// go on, and the time of the pause does not count toward a seed time goal. It is separate from
	// downloads_paused.
	SeedingPaused bool `json:"seeding_paused"`
}

func (a *API) readStatus(ctx context.Context) (statusDTO, error) {
	return readStatus(ctx, a.settings)
}

// ReadStatus reads the global status from st; the scheduler and the timed
// pause use it to publish what GET /api/v1/status would answer.
func ReadStatus(ctx context.Context, st *settings.Store) (any, error) {
	return readStatus(ctx, st)
}

func readStatus(ctx context.Context, st *settings.Store) (statusDTO, error) {
	var s statusDTO
	if st == nil {
		return s, nil
	}
	st, err := st.StatusSnapshot(ctx)
	if err != nil {
		return s, err
	}
	if s.DownloadsPaused, err = st.DownloadsPaused(ctx); err != nil {
		return s, err
	}
	if s.PostProcessingPaused, err = st.PostProcessingPaused(ctx); err != nil {
		return s, err
	}
	if s.BandwidthLimit, err = st.BandwidthLimit(ctx); err != nil {
		return s, err
	}
	if s.BandwidthPercent, err = st.BandwidthPercent(ctx); err != nil {
		return s, err
	}
	if s.DownloadsPaused {
		if t, ok, err := st.PausedUntil(ctx); err != nil {
			return s, err
		} else if ok {
			s.PauseUntil = &t
		}
	}
	if t, ok, err := st.LimitUntil(ctx); err != nil {
		return s, err
	} else if ok {
		s.LimitUntil = &t
	}
	if s.LimitSource, err = st.LimitSource(ctx); err != nil {
		return s, err
	}
	if s.SeedingPaused, err = st.SeedingPaused(ctx); err != nil {
		return s, err
	}
	pp, err := st.ProtocolsPaused(ctx)
	if err != nil {
		return s, err
	}
	s.PausedProtocols, s.ProtocolPauseUntil = pausedProtocolsDTO(pp)
	ss, err := st.SpeedState(ctx)
	s.Speed = toSpeedDTO(ss)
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

// maxTimedStatus bounds how far ahead pause_until and limit_until may lie.
const maxTimedStatus = 366 * 24 * time.Hour

// putStatus applies only the fields present in the body, so each switch is
// independent of the others. pause_until pauses downloads until that time and
// limit_until holds the bandwidth_limit of the same request until then; both
// end by themselves and survive a restart.
func (a *API) putStatus(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DownloadsPaused      *bool      `json:"downloads_paused"`
		PostProcessingPaused *bool      `json:"postprocessing_paused"`
		BandwidthLimit       *int64     `json:"bandwidth_limit"`
		BandwidthPercent     *int       `json:"bandwidth_percent"`
		PauseUntil           *time.Time `json:"pause_until"`
		LimitUntil           *time.Time `json:"limit_until"`
		SeedingPaused        *bool      `json:"seeding_paused"`
		protocolPauseRequest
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
	if body.BandwidthPercent != nil {
		switch {
		case *body.BandwidthPercent < 1 || *body.BandwidthPercent > settings.MaxBandwidthPercent:
			writeErr(w, http.StatusBadRequest, "invalid bandwidth_percent", "use 1 to 100 percent of the measured line speed")
			return
		case body.BandwidthLimit != nil:
			writeErr(w, http.StatusBadRequest, "invalid bandwidth_percent", "send bandwidth_limit or bandwidth_percent, not both")
			return
		case body.LimitUntil != nil:
			writeErr(w, http.StatusBadRequest, "invalid bandwidth_percent", "a timed limit takes a bandwidth_limit in bytes per second")
			return
		}
	}
	now := time.Now()
	for field, t := range map[string]*time.Time{"pause_until": body.PauseUntil, "limit_until": body.LimitUntil} {
		if t != nil && (!t.After(now) || t.After(now.Add(maxTimedStatus))) {
			writeErr(w, http.StatusBadRequest, "invalid "+field, "must be a time in the future, at most a year ahead")
			return
		}
	}
	if body.PauseUntil != nil && body.DownloadsPaused != nil && !*body.DownloadsPaused {
		writeErr(w, http.StatusBadRequest, "invalid pause_until", "a timed pause cannot come with downloads_paused false")
		return
	}
	if body.LimitUntil != nil && (body.BandwidthLimit == nil || *body.BandwidthLimit == 0) {
		writeErr(w, http.StatusBadRequest, "invalid limit_until", "send a bandwidth_limit above 0 to hold until then")
		return
	}
	ctx := r.Context()
	if a.settings == nil {
		writeErr(w, http.StatusInternalServerError, "settings unavailable", "")
		return
	}
	var protoCur, protoNext settings.PausedProtocols
	if body.present() { // validate everything before anything is applied
		var err error
		if protoCur, err = a.settings.ProtocolsPaused(ctx); err != nil {
			a.fail(w, err)
			return
		}
		var ok bool
		if protoNext, ok = body.plan(w, protoCur, now); !ok {
			return
		}
	}
	if protoNext != nil {
		touched, err := applyProtocolPause(ctx, a.settings, a.jobs, protoCur, protoNext)
		if mark, ok := a.control.(dimMarker); ok {
			for _, k := range touched {
				mark.ManualDim(schedule.DimProtocolPause(string(k))) // GONZBD-321: the schedule holds off until its next boundary
			}
		}
		if err != nil {
			a.fail(w, err)
			return
		}
	}
	switch {
	case body.PauseUntil != nil:
		if err := a.settings.SetPausedUntil(ctx, *body.PauseUntil); err != nil {
			a.fail(w, err)
			return
		}
		if a.control != nil {
			a.control.PauseDownloads(true)
		}
	case body.DownloadsPaused != nil:
		if err := a.settings.SetDownloadsPaused(ctx, *body.DownloadsPaused); err != nil {
			a.fail(w, err)
			return
		}
		if a.control != nil {
			a.control.PauseDownloads(*body.DownloadsPaused)
		}
	}
	if v := body.SeedingPaused; v != nil {
		was, _ := a.settings.SeedingPaused(ctx)
		if err := a.settings.SetSeedingPaused(ctx, *v); err != nil { // the torrent client reads it at its next tick
			a.fail(w, err)
			return
		}
		if was != *v { // GONZBD-322: a change by hand takes the pause out of the schedule's hands
			_ = a.settings.ReleaseScheduledSeeding(ctx)
			if mark, ok := a.control.(dimMarker); ok {
				mark.ManualDim(schedule.DimSeeding)
			}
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
	switch {
	case body.LimitUntil != nil:
		if err := a.settings.SetLimitUntil(ctx, *body.BandwidthLimit, *body.LimitUntil); err != nil {
			a.fail(w, err)
			return
		}
		if a.control != nil {
			a.control.SetBandwidthLimit(*body.BandwidthLimit)
		}
	case body.BandwidthPercent != nil:
		if err := a.setPercentLimit(r, *body.BandwidthPercent); err != nil {
			a.fail(w, err)
			return
		}
	case body.BandwidthLimit != nil:
		if err := a.settings.SetBandwidthLimit(ctx, *body.BandwidthLimit); err != nil {
			a.fail(w, err)
			return
		}
		if a.control != nil {
			a.control.SetBandwidthLimit(*body.BandwidthLimit)
		}
	}
	if a.timer != nil && (body.PauseUntil != nil || body.LimitUntil != nil || body.DownloadsPaused != nil || body.present() || body.BandwidthLimit != nil || body.BandwidthPercent != nil) {
		a.timer.Reschedule()
	}
	a.noteStatus(r, body.PostProcessingPaused, body.BandwidthLimit, body.LimitUntil)
	if body.BandwidthPercent != nil {
		a.note(r, "status.limit", activity.SourceScheduler, activity.LevelInfo,
			"Manual speed limit "+strconv.Itoa(*body.BandwidthPercent)+"% of the line speed", "Set manually")
	}
	s, err := a.readStatus(ctx)
	if err != nil {
		a.fail(w, err)
		return
	}
	a.qs.Invalidate()
	if a.bus != nil {
		a.bus.Publish("status", "global", s)
	}
	writeJSON(w, http.StatusOK, s)
}
