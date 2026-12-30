// Package intake is how work enters Gonzo: uploaded NZBs, NZB URLs and the
// watched folder all become jobs through Service (GONZBD-70, -71, -72, -74).
//
// Service validates the NZB, applies the job's category (destination,
// default priority, post-processing level), refuses duplicates unless told
// otherwise and records the job durably before it returns. URL submissions
// are recorded first in the fetching_nzb state and fetched in the background
// (see fetch.go). The Watcher feeds Service from a folder (watch.go).
//
// Duplicate window: a submission is a duplicate of any job that is not failed
// or cancelled and is still in the database, that is every queued, active
// and completed job. Identity is the NZB content hash (HashNZB, which
// ignores file names, so a renamed copy matches) or, failing that, the same
// name (case-insensitive) and total size.
package intake

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/debrid"
	"github.com/piwi3910/gonzo/internal/dscp"
	"github.com/piwi3910/gonzo/internal/httpdl"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/nzb"
	"github.com/piwi3910/gonzo/internal/owner"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/tlsverify"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
	"github.com/piwi3910/gonzo/internal/unwanted"
)

// Submission is one request to add a download. Exactly one of NZB (the NZB
// as uploaded, possibly gzip, bzip2 or a zip holding one NZB) and URL is set.
type Submission struct {
	NZB      []byte
	Filename string // the upload's file name; names the job when Name is empty
	URL      string // an http(s) NZB to fetch in the background
	Name     string // display name; may carry "{{password}}"
	Category string
	Password string
	// Priority and PostProcess override the category's defaults when non-nil.
	Priority    *int
	PostProcess *int
	// AllowDuplicate submits the job although the same download exists.
	AllowDuplicate bool
	// StartPaused records the job paused; the user resumes it.
	StartPaused bool
	// OutputDir, when non-nil, replaces the category's destination for this
	// job. It is checked like a category's destination (see CategoryDir):
	// relative to the complete folder and inside it ("" is the folder itself).
	OutputDir *string
	// ArchiveKey is set on a submission that ExpandArchives made from an entry
	// of an uploaded archive: the archive's hash and the entry's path. The job
	// records it, so submitting the same archive again (after a crash between
	// recording the jobs and moving the file aside) adds nothing twice.
	ArchiveKey string
	// ViaAPI says another tool submitted this through the SABnzbd API or the
	// native API with a key or token (GONZBD-191): sorting leaves the job
	// alone unless a sorter opts in. The GUI, the watched folder and RSS feeds
	// leave it false.
	ViaAPI bool
	// Client names the tool that submitted this ("" when unknown); the job
	// records it in the transaction that creates it.
	Client string
	// Origin names the compatibility API the submission came through, job.OriginSABnzbd or
	// job.OriginQBittorrent; "" for every other way in (GONZBD-318). The job records it.
	Origin string
	// Kind says what a URL is (GONZBD-224). "" and "nzb" fetch it as an NZB, as they always did (the
	// indexer links, feeds and the SABnzbd API). "http" downloads it as a web file. "auto" asks the
	// server: an NZB stays the NZB-URL path, anything else becomes a web file.
	Kind string
	// Checksum is the digest of a web file, "sha256:<hex>" or bare hex; the download is verified
	// against it before it goes on. Only for the kinds http and auto.
	Checksum string
	// Metalink is one file of a Metalink file (GONZBD-225), with its mirrors, priorities and hashes:
	// SubmitReport makes one from every <file> of an uploaded or fetched Metalink. The submission is
	// then a web file (Kind http) whose address is its best mirror.
	Metalink *httpdl.MetalinkFile
	// Remote is a file or folder of a saved remote source (GONZBD-226); the submission is then a remote
	// download (Kind remote). A pasted ftp, ftps, sftp, webdav, webdavs or s3 address (Kind auto or
	// remote) is turned into one by ResolveRemote, which keeps nothing of the address but the source's
	// id and the path.
	Remote *RemoteRef
	// TrustHosts are host:port values (see HostPort) whose private addresses
	// this URL's fetch may reach although url_fetch_allow_private is off: the
	// host of the indexer a search result came from (GONZBD-201). Redirects to
	// other hosts are not trusted.
	TrustHosts []string
	// Debrid is the id of the debrid account (GONZBD-227) that fetches this submission: a torrent,
	// a magnet link, a .torrent file or an http(s) link to a hoster. A torrent or magnet link without
	// it goes to the account its category names, if any.
	Debrid string
	// DebridGroup is the accounts the job may fail over to, in priority order, with Debrid chosen
	// from it; the intake fills it in from the category (GONZBD-295).
	DebridGroup []string
	// Indexer names the indexer or feed this came from ("" when unknown) and Size is its size in bytes
	// as the indexer gave it (0 when unknown); routing rules (GONZBD-294) match on them.
	Indexer string
	Size    int64
	// Files, for a torrent (GONZBD-228), are the indexes of the files to download in the torrent's own
	// file list; nil is every file.
	Files []int
	// Sequential downloads a torrent's pieces in order, for streaming.
	Sequential bool

	// route is the route a torrent took and why (GONZBD-293), set by planRoutes and recorded with the
	// job; display is the source a job shows when the submission was an address whose .torrent file
	// planRoutes already fetched.
	route   *job.Route
	display string
	// info is what torrentInfo read of a torrent; ruleWait and ruleAfter are what a job that is sent to
	// the service at a debrid_uncached step carries (GONZBD-294).
	info      *torrentInfo
	ruleWait  int
	ruleAfter []string
}

// RemoteRef names what a remote download pulls: a saved source and a path inside it.
type RemoteRef struct {
	SourceID string
	// Path is relative to the root of the source; "" is the whole source.
	Path string
	// DeleteRemote and Item are set by the folder watcher only: the remote copy is deleted once the job
	// is published, and the item is what the watcher remembers the job by. The API never sets them.
	DeleteRemote bool
	Item         string
}

// RemoteSources is what intake needs from the saved remote sources (see package remotedl). A failure
// that carries a stable machine code implements ErrorCode() string; intake answers it as the refusal's
// code.
type RemoteSources interface {
	// Match maps a pasted address onto a saved source and a path inside it.
	Match(ctx context.Context, rawURL string) (sourceID, path string, err error)
	// Describe returns the name of the source, or an error when there is none.
	Describe(ctx context.Context, sourceID string) (name string, err error)
}

// Errors.
var (
	// ErrInvalid matches every *InputError.
	ErrInvalid = errors.New("intake: invalid submission")
	// ErrNothingToSubmit means a submission has neither an NZB nor a URL.
	ErrNothingToSubmit = &InputError{Title: "nothing to submit", Detail: "send an NZB file or a URL"}
)

// InputError is a submission the caller must fix. Title is a short summary
// and Detail the reason.
type InputError struct {
	Title, Detail string
	// Forbidden says the input is valid but the account may not do it (GONZBD-241): the API
	// answers 403 and not 400.
	Forbidden bool
	// Code is a stable machine code for the refusal ("" for none); the API answers it as the
	// "reason" of the error body and answers 422 (see CodeKindNotSupported).
	Code string
	// Params are the values a client puts in the text of Code ("kind": "torrent" for
	// kind_not_supported); nil for none. They never hold a secret.
	Params map[string]string
}

func (e *InputError) Error() string {
	if e.Detail == "" {
		return e.Title
	}
	return e.Title + ": " + e.Detail
}

// Is makes errors.Is(err, ErrInvalid) true for every InputError.
func (e *InputError) Is(target error) bool { return target == ErrInvalid }

// ErrDuplicate is returned when the submission is the same download as an
// existing job. ExistingID names that job (empty when it is another NZB of the same request).
type ErrDuplicate struct {
	ExistingID   string
	ExistingName string
	// By says how the copy was recognised (job.DupBy*): "hash" (the same NZB), "info_hash" (the same
	// torrent), "url" (the same address) or "name" (the same name and size); "" when it is not known.
	By string
}

// Title names what was duplicated, in the words of the kind: "duplicate NZB", "duplicate torrent",
// "duplicate address" or, when the kind is not known or the match is by name, "duplicate download".
func (e *ErrDuplicate) Title() string {
	switch e.By {
	case job.DupByHash:
		return "duplicate NZB"
	case job.DupByInfoHash:
		return "duplicate torrent"
	case job.DupByURL:
		return "duplicate address"
	}
	return "duplicate download"
}

// how says the way the copy was recognised, for the message.
func (e *ErrDuplicate) how() string {
	switch e.By {
	case job.DupByHash:
		return " by NZB hash"
	case job.DupByInfoHash:
		return " by info hash"
	case job.DupByURL:
		return " by address"
	case job.DupByName:
		return " by name and size"
	}
	return ""
}

func (e *ErrDuplicate) Error() string {
	if e.ExistingID == "" {
		return "duplicate of another download in the same request (" + e.ExistingName + ")" + e.how() + "; submit with allow_duplicate to add it anyway"
	}
	return "duplicate of job " + e.ExistingID + " (" + e.ExistingName + ")" + e.how() + "; submit with allow_duplicate to add it anyway"
}

// Options configure a Service.
type Options struct {
	Jobs *job.Repo
	// Categories supplies destination, priority and post-processing defaults;
	// nil means every job gets the built-in defaults.
	Categories *categories.Repo
	// Owners holds the categories each user may add jobs to; a submission of a scoped actor (the
	// user role, GONZBD-241) to any other is refused with the reason. Nil allows every category.
	Owners *owner.Categories
	// CompleteDir bounds category destinations: they must stay inside it.
	CompleteDir string
	// Folders, when set, supplies the complete directory as it is now
	// (GONZBD-153) instead of CompleteDir.
	Folders *storage.Folders
	Logger  *slog.Logger
	// Context bounds background fetches; default context.Background().
	Context context.Context
	// MaxNZBBytes caps one NZB, uploaded or fetched; default 64 MiB.
	MaxNZBBytes int64
	// Remote, when set, makes remote downloads available: a pasted remote address is matched to a saved
	// source (GONZBD-226). Without it a remote source kind is refused as not supported.
	Remote RemoteSources
	// FetchTimeout bounds one URL fetch; default 2 minutes.
	FetchTimeout time.Duration
	// MaxFetches caps concurrent URL fetches; default 4.
	MaxFetches int
	// AllowPrivate reports whether URL fetches may reach loopback, private
	// and link-local addresses (url_fetch_allow_private). Nil means never.
	AllowPrivate func(context.Context) bool
	// Proxy, when set, is the outbound proxy of URL fetches (GONZBD-154):
	// the URL it returns is used for the request, nil connects directly.
	// The address policy then applies to the target the proxy would reach,
	// checked before the request, instead of the connection.
	Proxy func(*http.Request) (*url.URL, error)
	// DuplicateAction, when set, is the global default action for a job that
	// duplicates another one (GONZBD-181; see dup.go); nil means "refuse".
	DuplicateAction func(context.Context) string
	// OnStored, when set, is called for every job that is recorded with its
	// NZB (a submitted NZB, or a fetched one once it is stored), after the
	// submission is durable. It runs on the submitting goroutine: it must
	// hand work off quickly.
	OnStored func(job.Job)
	// ArchiveExtract extracts an uploaded archive of NZBs (see archive.go); nil
	// reads zip and 7z in process and refuses RAR.
	ArchiveExtract ArchiveExtractor
	// MaxArchiveEntries caps the files of an NZB archive (default 100) and
	// MaxArchiveBytes the uncompressed bytes of them (default 256 MiB).
	MaxArchiveEntries int
	MaxArchiveBytes   int64
	// TempDir holds the temporary folder an archive is extracted into; default
	// the system temporary folder.
	TempDir string
	// TLSConfig customises certificate verification of fetches (tests add a
	// root CA); nil uses the system roots. Verification is always on.
	TLSConfig *tls.Config
	// TLSPolicy is the switch of GONZBD-345: while its indexers class is off, a call to an indexer's own
	// host accepts any certificate. Nil verifies everything. IndexerHost says whether host (lower case,
	// no port) is the host of a saved indexer; it is asked only while the class is off, and lets the NZB
	// an indexer result points at be fetched like the indexer's own calls. Nothing else is ever
	// unverified here: a URL a user submits, an RSS feed and a password list verify.
	TLSPolicy   *tlsverify.Policy
	IndexerHost func(ctx context.Context, host string) bool
	// Marker marks the sockets of fetches with their DSCP value (GONZBD-258):
	// NZB downloads as "download", feed and indexer calls as "api". Nil marks nothing.
	Marker *dscp.Marker
	// DebridAccounts holds the debrid accounts (GONZBD-227); nil sends nothing to debrid.
	DebridAccounts *debrid.Accounts
	// DebridCache asks a debrid account's service whether it has torrents cached (GONZBD-293); the
	// debrid Manager does. Nil makes every check fail, so a category's "unknown" policy applies.
	DebridCache DebridCache
	// CacheTimeout bounds a cache check; the default is 15 seconds. A check that is not answered in
	// time counts as failed, so a submission never waits for a service that is slow.
	CacheTimeout time.Duration
	// OnRoute is told, after a torrent was recorded or refused, which route it took and why
	// (the activity log). It must not block.
	OnRoute func(ctx context.Context, e RouteEvent)
	// OnCacheCheck is told the answer of every cache check made for a torrent that was meant for a debrid
	// account, whatever route it then took, including one that was refused (GONZBD-325). state is
	// "cached", "not_cached" or "unknown". Nil to ignore.
	OnCacheCheck func(ctx context.Context, accountID, state string)
	// DebridRules returns the routing rules (GONZBD-294); nil has none, and a download is routed by its
	// category alone.
	DebridRules DebridRuleSource
	// TorrentPathDown reports whether the torrent network path is down (the kill switch holds torrents
	// back) and why; a torrent step of a route list is then skipped (GONZBD-294). Nil means it is up.
	TorrentPathDown func() (reason string, down bool)
	// DebridPicker chooses the account of a group for a new job (debrid.Manager); nil takes the
	// first account that exists (GONZBD-295).
	DebridPicker DebridPicker
	// Torrents says this installation has a torrent downloader (GONZBD-228): a torrent or magnet link
	// that is not routed to debrid becomes a job instead of being refused. Without it, as in a build
	// without the engine, it is refused with kind_not_supported.
	Torrents bool
	// TorrentLimits bound the files and the size of a torrent; zero takes the defaults.
	TorrentLimits torrentmeta.Limits
	// UnwantedRules returns the unwanted-extension rules (GONZBD-176). A torrent that comes without a
	// choice of files does not take the files they refuse (GONZBD-250). Nil takes every file.
	UnwantedRules func(context.Context) unwanted.Rules
	// TorrentMeta returns the metainfo that was fetched for a magnet link before it was submitted
	// (info hash in lower-case hex), so the job needs no second fetch from the swarm. Nil has none.
	TorrentMeta func(infoHash string) ([]byte, bool)
}

// DebridRuleSource returns the routing rules (debrid.Rules does).
type DebridRuleSource interface {
	Get(ctx context.Context) (debrid.RuleSet, error)
}

// DebridPicker chooses the debrid account of a group: the first healthy one with a free slot.
type DebridPicker interface {
	PickAccount(ctx context.Context, group []string, exclude ...string) (debrid.Account, string, error)
}

// Service turns submissions into jobs.
type Service struct {
	o   Options
	log *slog.Logger
	ctx context.Context

	// mu serialises "is it a duplicate" and "store the job", so two
	// concurrent submissions of one NZB cannot both pass.
	mu    sync.Mutex
	store func(context.Context, []job.NewJob) ([]job.Job, error)

	stopped atomic.Bool

	wg     sync.WaitGroup
	sem    chan struct{}
	client *httpClient
}

const (
	defaultMaxNZB       = 64 << 20
	defaultFetchTimeout = 2 * time.Minute
	defaultMaxFetches   = 4
)

// New returns a Service.
func New(o Options) *Service {
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if o.Context == nil {
		o.Context = context.Background()
	}
	if o.MaxNZBBytes <= 0 {
		o.MaxNZBBytes = defaultMaxNZB
	}
	if o.ArchiveExtract == nil {
		o.ArchiveExtract = extractInProcess
	}
	if o.MaxArchiveEntries <= 0 {
		o.MaxArchiveEntries = defaultMaxArchiveEntries
	}
	if o.MaxArchiveBytes <= 0 {
		o.MaxArchiveBytes = defaultMaxArchiveBytes
	}
	if o.FetchTimeout <= 0 {
		o.FetchTimeout = defaultFetchTimeout
	}
	if o.MaxFetches <= 0 {
		o.MaxFetches = defaultMaxFetches
	}
	s := &Service{o: o, log: o.Logger, ctx: o.Context, sem: make(chan struct{}, o.MaxFetches)}
	s.store = o.Jobs.SubmitBatch
	s.client = newHTTPClient(s)
	return s
}

// SetStore replaces how new jobs are stored. It is a seam for tests that
// inject a failure before commit.
func (s *Service) SetStore(f func(context.Context, []job.NewJob) ([]job.Job, error)) { s.store = f }

// ErrShuttingDown is returned by every submission after Stop.
var ErrShuttingDown = errors.New("intake: shutting down, no new jobs are accepted")

// Stop makes the service refuse new submissions (ErrShuttingDown). Jobs
// already recorded are unaffected. It is the second step of a graceful
// shutdown, after the HTTP server started refusing writes.
func (s *Service) Stop() { s.stopped.Store(true) }

// Wait blocks until every background fetch has finished. Cancel the
// Options.Context first to make them stop.
func (s *Service) Wait() { s.wg.Wait() }

// Submit adds one download and returns the ids of the jobs it created. A
// URL submission returns once the job is recorded in the fetching_nzb state;
// the fetch result shows on the job. Submit returns *ErrDuplicate for a
// duplicate and an *InputError for input the caller must fix.
func (s *Service) Submit(ctx context.Context, sub Submission) ([]string, error) {
	jobs, err := s.SubmitBatch(ctx, []Submission{sub})
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(jobs))
	for i, j := range jobs {
		ids[i] = j.ID
	}
	return ids, nil
}

// SubmitBatch adds several downloads. Every NZB is validated before anything
// is stored, so a bad or duplicate NZB rejects the whole batch; URL
// submissions are recorded after the NZB ones. Jobs come back in input order.
// An NZB of an uploaded archive that is refused as a duplicate does not reject
// the batch (see SubmitReport); it has no job in the result.
func (s *Service) SubmitBatch(ctx context.Context, subs []Submission) ([]job.Job, error) {
	res, err := s.SubmitReport(ctx, subs)
	if err != nil {
		return nil, err
	}
	if len(res.Refused) == 0 {
		return res.Jobs, nil
	}
	out := make([]job.Job, 0, len(res.Jobs))
	for _, j := range res.Jobs {
		if j.ID != "" {
			out = append(out, j)
		}
	}
	return out, nil
}

// Refusal is an NZB of an uploaded archive that was not added because it is a
// duplicate (GONZBD-186): the duplicate action of its category is refuse, and
// it is an exact copy of a job or of another NZB of the request.
type Refusal struct {
	Index      int    // the place in BatchResult.Subs
	Filename   string // the NZB's file name in the archive
	Name       string // the job name it would have had
	Reason     string
	ExistingID string // the job it duplicates; empty for another NZB of the archive
}

// BatchResult is what SubmitReport did. Subs are the submissions after
// archives were expanded (one per NZB), Jobs the job of each, in the same
// order; a refused NZB has a zero Job.
type BatchResult struct {
	Subs    []Submission
	Jobs    []job.Job
	Refused []Refusal
}

// SubmitReport is SubmitBatch that also tells which NZBs of an archive were
// refused. Only the structural problems of an archive (encrypted, nested,
// unsafe entries, limits, an unreadable NZB) reject the whole request; a
// duplicate NZB inside an archive is skipped and listed, and the others
// become jobs, in one transaction with the record of what was refused.
func (s *Service) SubmitReport(ctx context.Context, subs []Submission) (BatchResult, error) {
	if s.stopped.Load() {
		return BatchResult{}, ErrShuttingDown
	}
	subs, err := s.ResolveRemote(ctx, subs)
	if err != nil {
		return BatchResult{}, err
	}
	if err := s.checkKinds(ctx, subs); err != nil {
		return BatchResult{}, err
	}
	subs, err = s.expandMetalinks(ctx, subs)
	if err != nil {
		return BatchResult{}, err
	}
	subs, err = s.ExpandArchives(ctx, subs)
	if err != nil {
		return BatchResult{}, err
	}
	type slot struct {
		idx int
		new job.NewJob
		dup bool
	}
	var nzbs []slot
	var urls []int
	var refused []Refusal
	taken := map[int]job.Job{} // entries of an archive that were recorded before
	for i, sub := range subs {
		switch {
		case sub.Debrid != "":
			n, err := s.prepareDebrid(ctx, sub, sub.Debrid)
			if err != nil {
				return BatchResult{}, err
			}
			nzbs = append(nzbs, slot{idx: i, new: n, dup: sub.AllowDuplicate})
		case s.isTorrentJob(sub):
			n, err := s.prepareTorrent(ctx, sub)
			if err != nil {
				return BatchResult{}, err
			}
			nzbs = append(nzbs, slot{idx: i, new: n, dup: sub.AllowDuplicate})
		case len(sub.NZB) > 0:
			if sub.ArchiveKey != "" {
				j, ok, err := s.o.Jobs.ByArchiveKey(ctx, sub.ArchiveKey)
				if err != nil {
					return BatchResult{}, err
				}
				if ok {
					taken[i] = j
					continue
				}
				reason, ok, err := s.o.Jobs.ArchiveRefusal(ctx, sub.ArchiveKey)
				if err != nil {
					return BatchResult{}, err
				}
				if ok {
					name, _ := jobName(sub)
					refused = append(refused, Refusal{Index: i, Filename: sub.Filename, Name: name, Reason: reason})
					continue
				}
			}
			n, err := s.prepare(ctx, sub)
			if err != nil {
				return BatchResult{}, err
			}
			nzbs = append(nzbs, slot{idx: i, new: n, dup: sub.AllowDuplicate})
		case sub.Remote != nil:
			n, err := s.prepareRemote(ctx, sub)
			if err != nil {
				return BatchResult{}, err
			}
			nzbs = append(nzbs, slot{idx: i, new: n, dup: sub.AllowDuplicate})
		case sub.URL != "" && sub.Kind == SubmitHTTP:
			n, err := s.prepareHTTP(ctx, sub)
			if err != nil {
				return BatchResult{}, err
			}
			nzbs = append(nzbs, slot{idx: i, new: n, dup: sub.AllowDuplicate})
		case sub.URL != "":
			urls = append(urls, i)
		default:
			return BatchResult{}, ErrNothingToSubmit
		}
	}
	out := make([]job.Job, len(subs))
	for i, j := range taken {
		out[i] = j
	}

	if len(nzbs) > 0 {
		news := make([]job.NewJob, len(nzbs))
		skip := make([]bool, len(nzbs))
		for i, sl := range nzbs {
			news[i], skip[i] = sl.new, sl.dup
		}
		jobs, refs, err := s.storeChecked(ctx, news, skip)
		if err != nil {
			return BatchResult{}, err
		}
		for _, r := range refs { // r.Index is the place in nzbs
			r.Index, r.Filename = nzbs[r.Index].idx, subs[nzbs[r.Index].idx].Filename
			refused = append(refused, r)
		}
		for i, sl := range nzbs {
			if jobs[i].ID == "" {
				continue
			}
			out[sl.idx] = jobs[i]
			s.announceRoute(ctx, jobs[i], subs[sl.idx].route)
			if s.o.OnStored != nil {
				s.o.OnStored(jobs[i])
			}
		}
	}
	for _, i := range urls {
		j, err := s.submitURL(ctx, subs[i])
		if err != nil {
			return BatchResult{}, err
		}
		out[i] = j
	}
	sort.Slice(refused, func(a, b int) bool { return refused[a].Index < refused[b].Index })
	return BatchResult{Subs: subs, Jobs: out, Refused: refused}, nil
}

// storeChecked refuses duplicates among news (except where skip is set) and
// stores them, as one step under the service lock. The result is aligned with
// news; an NZB of an archive (ArchiveKey set) that is a refused duplicate is
// left out, with a zero Job, and returned as a Refusal (Index into news)
// instead of failing the call. The refusals are recorded in the transaction
// that stores the others.
func (s *Service) storeChecked(ctx context.Context, news []job.NewJob, skip []bool) ([]job.Job, []Refusal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped.Load() {
		return nil, nil, ErrShuttingDown
	}
	seen := map[string]bool{}
	var refs []Refusal
	var keep []int
	for i, n := range news {
		if skip[i] {
			keep = append(keep, i)
			continue
		}
		var dup *job.Dup
		var err error
		if seen[n.NZBHash] {
			err = &ErrDuplicate{ExistingName: n.Name, By: job.DupReasonFor(n.NZBHash)}
		} else {
			seen[n.NZBHash] = true
			dup, err = s.decideDuplicate(ctx, n.Category, n.NZBHash, n.Name, n.Bytes, "")
		}
		if err != nil {
			var d *ErrDuplicate
			if n.ArchiveKey != "" && errors.As(err, &d) {
				refs = append(refs, Refusal{Index: i, Name: n.Name, Reason: d.Error(), ExistingID: d.ExistingID})
				continue
			}
			return nil, nil, err
		}
		news[i].Dup = dup
		keep = append(keep, i)
	}
	out := make([]job.Job, len(news))
	accepted := make([]job.NewJob, len(keep))
	for k, i := range keep {
		accepted[k] = news[i]
	}
	if len(refs) > 0 {
		recs := make([]job.ArchiveRefusal, len(refs))
		for k, r := range refs {
			recs[k] = job.ArchiveRefusal{Key: news[r.Index].ArchiveKey, Reason: r.Reason}
		}
		if len(accepted) > 0 {
			accepted[0].ArchiveRefusals = recs
		} else if err := s.o.Jobs.RecordArchiveRefusals(ctx, recs); err != nil {
			return nil, nil, err
		}
	}
	if len(accepted) == 0 {
		return out, refs, nil
	}
	stored, err := s.store(ctx, accepted)
	if err != nil {
		return nil, nil, err
	}
	for k, i := range keep {
		out[i] = stored[k]
	}
	return out, refs, nil
}

// resolveCategory finds the category a submission is filed under: the name it was given, then the
// NZB's own category meta, by name and aliases (GONZBD-187); a job without either goes where a
// category's match names say. cat holds the options to apply (the default's for an unknown name).
func (s *Service) resolveCategory(ctx context.Context, sub Submission, nzbCategories []string) (category string, cat categories.Category, err error) {
	cat = categories.Category{PostProcess: categories.PPUnpackDelete}
	category = strings.TrimSpace(sub.Category)
	if s.o.Categories != nil {
		if list, lerr := s.o.Categories.List(ctx); lerr == nil {
			names := append([]string{category}, nzbCategories...)
			if c, ok := categories.Resolve(list, names...); ok {
				category = c.Name
			} else if category == "" {
				name, _ := jobName(sub)
				category = MatchCategory(name, nil, list)
			}
		}
	}
	if s.o.Categories != nil {
		c, gerr := s.o.Categories.Get(ctx, category)
		switch {
		case gerr == nil:
			cat = c
			if c.Name != categories.Default {
				category = c.Name
			}
		case errors.Is(gerr, categories.ErrNotFound):
			// An unknown category keeps its label and gets the default's options.
			if cat, err = s.o.Categories.Get(ctx, ""); err != nil {
				return "", cat, err
			}
		default:
			return "", cat, gerr
		}
	}
	return category, cat, nil
}

// options resolves the category-derived fields of a new job.
func (s *Service) options(ctx context.Context, sub Submission, nzbCategories []string) (category, outputDir string, priority, pp int, err error) {
	category, cat, err := s.resolveCategory(ctx, sub, nzbCategories)
	if err != nil {
		return "", "", 0, 0, err
	}
	if category == categories.Default {
		category = ""
	}
	if err := s.allowed(ctx, category, sub); err != nil {
		return "", "", 0, 0, err
	}
	if outputDir, err = s.CategoryDir(cat.Dir); err != nil {
		return "", "", 0, 0, &InputError{Title: "category " + strconv.Quote(cat.Name) + " has an unusable destination", Detail: err.Error()}
	}
	if sub.OutputDir != nil {
		if outputDir, err = s.CategoryDir(*sub.OutputDir); err != nil {
			return "", "", 0, 0, &InputError{Title: "invalid output_dir", Detail: err.Error()}
		}
	}
	priority, pp = cat.Priority, cat.PostProcess
	if sub.Priority != nil {
		priority = *sub.Priority
	}
	if sub.PostProcess != nil {
		pp = *sub.PostProcess
	}
	if pp < categories.PPNone || pp > categories.PPUnpackDelete {
		return "", "", 0, 0, &InputError{Title: "invalid post_process", Detail: "must be 0 to 3"}
	}
	return category, outputDir, priority, pp, nil
}

// allowed refuses what a scoped actor may not do (GONZBD-241): add to a category an admin has not
// allowed it, or choose its own folder. Output goes to the category's folders, so the library
// paths stay under the admin's control.
func (s *Service) allowed(ctx context.Context, category string, sub Submission) error {
	if _, scoped := owner.Scope(ctx); !scoped {
		return nil
	}
	if sub.OutputDir != nil {
		return &InputError{Title: "output_dir is not allowed", Detail: "an admin decides where finished downloads go: they follow the category's folder", Forbidden: true}
	}
	return s.CheckCategory(ctx, category)
}

// CheckCategory refuses, with the reason, a category the scoped actor of ctx may not use
// (GONZBD-241); "" is the default category. Any other actor may use every category.
func (s *Service) CheckCategory(ctx context.Context, category string) error {
	if _, scoped := owner.Scope(ctx); !scoped || s.o.Owners == nil {
		return nil
	}
	ok, err := s.o.Owners.Allows(ctx, category)
	if err != nil {
		return err
	}
	if !ok {
		label := strconv.Quote(category)
		if category == "" || category == categories.Default {
			label = "the default category"
		}
		return &InputError{Title: "category not allowed", Detail: "your account may not add downloads to " + label + "; ask an admin which categories you may use", Forbidden: true}
	}
	return nil
}

// jobName derives the display name and password of a submission.
func jobName(sub Submission) (name, password string) {
	n := strings.TrimSpace(sub.Name)
	if n == "" {
		n = NameFromFilename(sub.Filename)
	}
	name, namePW := job.SplitNamePassword(n)
	password = sub.Password
	if password == "" {
		password = namePW
	}
	return name, password
}

// prepare validates an NZB submission and builds the job for it.
func (s *Service) prepare(ctx context.Context, sub Submission) (job.NewJob, error) {
	label := sub.Filename
	if label == "" {
		label = "the NZB"
	}
	if int64(len(sub.NZB)) > s.o.MaxNZBBytes {
		return job.NewJob{}, &InputError{Title: "NZB too large: " + label, Detail: "limit is " + strconv.FormatInt(s.o.MaxNZBBytes, 10) + " bytes"}
	}
	docs, err := nzb.OpenBytes(sub.Filename, sub.NZB)
	if err != nil {
		return job.NewJob{}, &InputError{Title: "unsupported NZB: " + label, Detail: err.Error()}
	}
	if len(docs) != 1 {
		// The stored blob is the upload itself, so it must hold one NZB.
		return job.NewJob{}, &InputError{Title: "unsupported NZB: " + label, Detail: "archive holds " + strconv.Itoa(len(docs)) + " NZB files; upload them individually"}
	}
	category, dir, prio, pp, err := s.options(ctx, sub, docs[0].Meta["category"])
	if err != nil {
		return job.NewJob{}, err
	}
	name, pw := jobName(sub)
	return job.NewJob{
		Name: name, Category: category, Password: pw, Priority: prio,
		Bytes: docs[0].TotalBytes(), NZB: sub.NZB,
		OutputDir: dir, PostProcess: &pp, NZBHash: HashNZB(docs[0]), StartPaused: sub.StartPaused,
		ArchiveKey: sub.ArchiveKey, ViaAPI: sub.ViaAPI, Client: sub.Client, Origin: sub.Origin,
	}, nil
}

// prepareHTTP builds the job of a web file download. The address is kept as it was given (it may carry
// a login or a token), and shown redacted.
func (s *Service) prepareHTTP(ctx context.Context, sub Submission) (job.NewJob, error) {
	raw := strings.TrimSpace(sub.URL)
	u, err := url.Parse(raw)
	if err != nil {
		return job.NewJob{}, &InputError{Title: "not a web address", Detail: "the address cannot be parsed"}
	}
	sum, err := httpdl.ParseChecksum(sub.Checksum)
	if err != nil {
		return job.NewJob{}, &InputError{Title: "invalid checksum", Detail: err.Error()}
	}
	src := job.HTTPSource{URL: raw, Checksum: sum.String()}
	if sub.Metalink != nil {
		if src, err = sub.Metalink.Source(); err != nil {
			return job.NewJob{}, &InputError{Title: "invalid Metalink", Detail: err.Error()}
		}
		raw = src.URL
	}
	category, dir, prio, pp, err := s.options(ctx, sub, nil)
	if err != nil {
		return job.NewJob{}, err
	}
	n := strings.TrimSpace(sub.Name)
	if n == "" && sub.Metalink != nil {
		n = sub.Metalink.Name
	}
	if n == "" {
		n = httpName(u)
	}
	name, pw := jobName(Submission{Name: n, Password: sub.Password})
	return job.NewJob{
		Name: name, Category: category, Password: pw, Priority: prio, Kind: job.KindHTTP,
		OutputDir: dir, PostProcess: &pp, Source: RedactURL(raw), NZBHash: job.HTTPHash(raw),
		StartPaused: sub.StartPaused, ViaAPI: sub.ViaAPI, Client: sub.Client, Origin: sub.Origin,
		HTTP: &src,
	}, nil
}

// httpName is the job name of a web file given only its address: the last element of the path, else
// its host.
func httpName(u *url.URL) string {
	if n := httpdl.SafeFileName(path.Base(u.Path)); n != "" {
		return n
	}
	if u.Hostname() != "" {
		return "Download from " + u.Hostname()
	}
	return "Download"
}

// CategoryDir validates a category's destination and returns it relative to
// the complete dir: relative paths must stay inside it, absolute paths must
// already be inside it. "" means the complete dir itself.
func (s *Service) CategoryDir(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", nil
	}
	if filepath.IsAbs(dir) {
		complete := s.o.CompleteDir
		if s.o.Folders != nil {
			complete = s.o.Folders.Complete()
		}
		if complete == "" {
			return "", errors.New("an absolute destination needs a configured complete directory")
		}
		rel, err := filepath.Rel(filepath.Clean(complete), filepath.Clean(dir))
		if err != nil || !filepath.IsLocal(rel) && rel != "." {
			return "", fmt.Errorf("destination %q is outside the complete directory", dir)
		}
		dir = rel
	}
	dir = filepath.Clean(dir)
	if dir == "." {
		return "", nil
	}
	if !filepath.IsLocal(dir) {
		return "", fmt.Errorf("destination %q is outside the complete directory", dir)
	}
	return dir, nil
}

// ValidateCategory reports whether c can be stored: its destination must
// stay inside the complete directory.
func (s *Service) ValidateCategory(c categories.Category) error {
	if _, err := s.CategoryDir(c.Dir); err != nil {
		return &InputError{Title: "invalid destination", Detail: err.Error()}
	}
	return nil
}

// Categories returns the category repository the service applies, or nil.
func (s *Service) Categories() *categories.Repo { return s.o.Categories }

// NameFromFilename derives a job name from an uploaded file name: the base
// name without .nzb/.gz/.bz2/.zip extensions.
func NameFromFilename(filename string) string {
	n := filepath.Base(filename)
	for {
		switch strings.ToLower(filepath.Ext(n)) {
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

// urlName is the fallback job name of a URL submission.
func urlName(u *url.URL) string {
	if u != nil {
		if base := NameFromFilename(u.Path); base != "untitled" && base != "/" {
			return base
		}
		if u.Hostname() != "" {
			return "NZB from " + u.Hostname()
		}
	}
	return "NZB from URL"
}
