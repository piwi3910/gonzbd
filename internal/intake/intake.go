// Package intake is how work enters gonzbd: uploaded NZBs, NZB URLs and the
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
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/piwi3910/gonzbd/internal/categories"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/nzb"
	"github.com/piwi3910/gonzbd/internal/storage"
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
type InputError struct{ Title, Detail string }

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
}

func (e *ErrDuplicate) Error() string {
	if e.ExistingID == "" {
		return "duplicate of another NZB in the same request (" + e.ExistingName + "); submit with allow_duplicate to add it anyway"
	}
	return "duplicate of job " + e.ExistingID + " (" + e.ExistingName + "); submit with allow_duplicate to add it anyway"
}

// Options configure a Service.
type Options struct {
	Jobs *job.Repo
	// Categories supplies destination, priority and post-processing defaults;
	// nil means every job gets the built-in defaults.
	Categories *categories.Repo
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
func (s *Service) SubmitBatch(ctx context.Context, subs []Submission) ([]job.Job, error) {
	if s.stopped.Load() {
		return nil, ErrShuttingDown
	}
	subs, err := s.ExpandArchives(ctx, subs)
	if err != nil {
		return nil, err
	}
	type slot struct {
		idx int
		new job.NewJob
		dup bool
	}
	var nzbs []slot
	var urls []int
	taken := map[int]job.Job{} // entries of an archive that were recorded before
	for i, sub := range subs {
		switch {
		case len(sub.NZB) > 0:
			if sub.ArchiveKey != "" {
				j, ok, err := s.o.Jobs.ByArchiveKey(ctx, sub.ArchiveKey)
				if err != nil {
					return nil, err
				}
				if ok {
					taken[i] = j
					continue
				}
			}
			n, err := s.prepare(ctx, sub)
			if err != nil {
				return nil, err
			}
			nzbs = append(nzbs, slot{idx: i, new: n, dup: sub.AllowDuplicate})
		case sub.URL != "":
			urls = append(urls, i)
		default:
			return nil, ErrNothingToSubmit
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
		jobs, err := s.storeChecked(ctx, news, skip)
		if err != nil {
			return nil, err
		}
		for i, sl := range nzbs {
			out[sl.idx] = jobs[i]
			if s.o.OnStored != nil {
				s.o.OnStored(jobs[i])
			}
		}
	}
	for _, i := range urls {
		j, err := s.submitURL(ctx, subs[i])
		if err != nil {
			return nil, err
		}
		out[i] = j
	}
	return out, nil
}

// storeChecked refuses duplicates among news (except where skip is set) and
// stores them, as one step under the service lock.
func (s *Service) storeChecked(ctx context.Context, news []job.NewJob, skip []bool) ([]job.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped.Load() {
		return nil, ErrShuttingDown
	}
	seen := map[string]bool{}
	for i, n := range news {
		if skip[i] {
			continue
		}
		if seen[n.NZBHash] {
			return nil, &ErrDuplicate{ExistingName: n.Name}
		}
		seen[n.NZBHash] = true
		dup, err := s.decideDuplicate(ctx, n.Category, n.NZBHash, n.Name, n.Bytes, "")
		if err != nil {
			return nil, err
		}
		news[i].Dup = dup
	}
	return s.store(ctx, news)
}

// options resolves the category-derived fields of a new job.
func (s *Service) options(ctx context.Context, sub Submission) (category, outputDir string, priority, pp int, err error) {
	cat := categories.Category{PostProcess: categories.PPUnpackDelete}
	category = strings.TrimSpace(sub.Category)
	if s.o.Categories != nil {
		if list, lerr := s.o.Categories.List(ctx); lerr == nil {
			// The submitted name, then the NZB's own category meta, resolve to a
			// category by name and aliases (GONZBD-187); a job without either
			// goes where a category's match names say.
			names := append([]string{category}, nzbCategoryMeta(sub.NZB, sub.Filename)...)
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
				return "", "", 0, 0, err
			}
		default:
			return "", "", 0, 0, gerr
		}
	}
	if category == categories.Default {
		category = ""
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
	docs, err := nzb.Open(sub.Filename, bytes.NewReader(sub.NZB))
	if err != nil {
		return job.NewJob{}, &InputError{Title: "unsupported NZB: " + label, Detail: err.Error()}
	}
	if len(docs) != 1 {
		// The stored blob is the upload itself, so it must hold one NZB.
		return job.NewJob{}, &InputError{Title: "unsupported NZB: " + label, Detail: "archive holds " + strconv.Itoa(len(docs)) + " NZB files; upload them individually"}
	}
	category, dir, prio, pp, err := s.options(ctx, sub)
	if err != nil {
		return job.NewJob{}, err
	}
	name, pw := jobName(sub)
	return job.NewJob{
		Name: name, Category: category, Password: pw, Priority: prio,
		Bytes: docs[0].TotalBytes(), NZB: sub.NZB,
		OutputDir: dir, PostProcess: &pp, NZBHash: HashNZB(docs[0]), StartPaused: sub.StartPaused,
		ArchiveKey: sub.ArchiveKey,
	}, nil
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

// nzbCategoryMeta returns the "category" meta values of the NZB in data, nil
// when there is none or it does not parse (prepare reports that).
func nzbCategoryMeta(data []byte, filename string) []string {
	if len(data) == 0 {
		return nil
	}
	docs, err := nzb.Open(filename, bytes.NewReader(data))
	if err != nil || len(docs) != 1 {
		return nil
	}
	return docs[0].Meta["category"]
}
