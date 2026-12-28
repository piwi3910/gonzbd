package passwordsrc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/redact"
	"github.com/piwi3910/gonzo/internal/settings"
)

// KeyRetryEncrypted is the setting that retries jobs that failed for want of a
// password after a refresh added passwords (off by default).
const KeyRetryEncrypted = "encrypted_retry_after_refresh"

// RetryWindow is how far back a failed job is looked at for the retry.
const RetryWindow = 7 * 24 * time.Hour

// Activity types the service reports.
const (
	EventRefreshFailed = "passwords.refresh_failed"
	EventRetried       = "passwords.retried"
)

// ErrNoFiles is what Options.Reprocess returns for a job whose files are gone.
var ErrNoFiles = errors.New("passwordsrc: the job's files are gone")

// Fetcher is what the service needs from the intake service: a GET through
// the outbound proxy, under the address policy of a URL submission.
type Fetcher interface {
	FetchFeed(ctx context.Context, req intake.FeedRequest) (intake.FeedResponse, error)
}

// Jobs lists the jobs the retry looks at.
type Jobs interface {
	List(ctx context.Context, f job.ListFilter) ([]job.Job, error)
}

// Event is something worth a line in the activity log.
type Event struct {
	Type, Level, Title, Detail, SourceID string
}

// Options configure a Service.
type Options struct {
	Repo     *Repo
	Fetcher  Fetcher
	Settings *settings.Store
	// ConfigDir is the config folder a file source must live in.
	ConfigDir string
	Jobs      Jobs
	// Reprocess runs post-processing of a failed job again from its kept
	// files; it returns ErrNoFiles when they are gone.
	Reprocess func(ctx context.Context, id string) error
	// OnEvent receives the activity entries (one per source per day for a
	// failure).
	OnEvent func(Event)
	Logger  *slog.Logger
	// Now is the clock; default time.Now.
	Now func() time.Time
}

// Service refreshes the sources and serves the ordered list.
type Service struct {
	o   Options
	log *slog.Logger

	run sync.Mutex // one refresh at a time

	mu    sync.Mutex
	cache [][]string // the copies of the enabled sources; nil when stale
}

// New returns a Service.
func New(o Options) *Service {
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return &Service{o: o, log: o.Logger}
}

// Repo returns the repository.
func (s *Service) Repo() *Repo { return s.o.Repo }

// ConfigDir returns the config folder file sources live in.
func (s *Service) ConfigDir() string { return s.o.ConfigDir }

// Invalidate drops the cached copies; call it after a change to a source.
func (s *Service) Invalidate() {
	s.mu.Lock()
	s.cache = nil
	s.mu.Unlock()
}

func (s *Service) copies(ctx context.Context) ([][]string, error) {
	s.mu.Lock()
	c := s.cache
	s.mu.Unlock()
	if c != nil {
		return c, nil
	}
	c, err := s.o.Repo.Copies(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.cache = c
	s.mu.Unlock()
	return c, nil
}

// Passwords returns the order passwords are tried on an encrypted archive
// after the job's own: hand is the hand-kept list, then the subscribed lists,
// de-duplicated, passwords that opened an archive before first in their list.
func (s *Service) Passwords(ctx context.Context, hand []string) ([]string, error) {
	lists, err := s.copies(ctx)
	if err != nil {
		return nil, err
	}
	var opened map[string]int
	if opened, err = s.o.Repo.Successes(ctx); err != nil {
		return nil, err
	}
	return Order(opened, nil, hand, lists...), nil
}

// Opened records that a password opened an archive, so it is tried first in
// its list from now on.
func (s *Service) Opened(ctx context.Context, password string) {
	if password == "" {
		return
	}
	if err := s.o.Repo.AddSuccess(ctx, password, s.o.Now()); err != nil {
		s.log.Warn("passwordsrc: remembering the password that opened an archive", "err", err)
	}
}

// RetryEncrypted reports the switch of the retry after a refresh.
func (s *Service) RetryEncrypted(ctx context.Context) bool {
	if s.o.Settings == nil {
		return false
	}
	v, ok, err := s.o.Settings.Get(ctx, KeyRetryEncrypted)
	return err == nil && ok && v == "true"
}

// SetRetryEncrypted stores the switch.
func (s *Service) SetRetryEncrypted(ctx context.Context, on bool) error {
	if s.o.Settings == nil {
		return errors.New("passwordsrc: settings are not available")
	}
	v := "false"
	if on {
		v = "true"
	}
	return s.o.Settings.Set(ctx, KeyRetryEncrypted, v)
}

// ---- the config folder ----

// denied reports the entries of the config folder a source never reads: the
// database and the backup key hold secrets of their own.
func denied(rel string) bool {
	first, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
	switch first {
	case "backups", "plugins", "backup.key":
		return true
	}
	return strings.HasPrefix(filepath.Base(rel), "gonzo.db")
}

// CheckPath resolves the path of a file source to the path below the config
// folder: a relative path is read from the folder, an absolute path must lie
// inside it. A path that leaves the folder, holds ".." or a NUL byte, or names
// a file Gonzo keeps for itself is refused.
func (s *Service) CheckPath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	switch {
	case raw == "":
		return "", errors.New("give the file")
	case strings.ContainsRune(raw, 0):
		return "", errors.New("the path holds a NUL byte")
	case s.o.ConfigDir == "":
		return "", errors.New("the config folder is not known")
	}
	for part := range strings.SplitSeq(filepath.ToSlash(raw), "/") {
		if part == ".." {
			return "", errors.New(`the path must not contain ".."`)
		}
	}
	abs := raw
	if !filepath.IsAbs(raw) {
		abs = filepath.Join(s.o.ConfigDir, raw)
	}
	dirs := []string{s.o.ConfigDir}
	if r, err := filepath.EvalSymlinks(s.o.ConfigDir); err == nil && r != s.o.ConfigDir {
		dirs = append(dirs, r)
	}
	for _, d := range dirs {
		if rel, ok := insideConfig(d, abs); ok {
			if denied(rel) {
				return "", errors.New("this file is kept by Gonzo for itself; use another file in the config folder")
			}
			return rel, nil
		}
	}
	return "", fmt.Errorf("the file must be inside the config folder (%s)", s.o.ConfigDir)
}

// readFile reads a file source. The folder is opened as a root, so a symbolic
// link cannot lead out of it.
func (s *Service) readFile(path string) ([]byte, error) {
	rel, err := s.CheckPath(path)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(s.o.ConfigDir)
	if err != nil {
		return nil, errors.New("the config folder cannot be opened")
	}
	defer func() { _ = root.Close() }()
	f, err := root.Open(rel)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, errors.New("the file does not exist")
		}
		if errors.Is(err, os.ErrPermission) {
			return nil, errors.New("the file may not be read by Gonzo")
		}
		return nil, errors.New("the file cannot be opened inside the config folder")
	}
	defer func() { _ = f.Close() }()
	if st, err := f.Stat(); err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("this is not a file")
	}
	body, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return nil, errors.New("the file cannot be read")
	}
	return body, nil
}

// ---- refreshing ----

// fetch returns the answer of a source.
func (s *Service) fetch(ctx context.Context, src Source) ([]byte, error) {
	if src.Kind == KindFile {
		return s.readFile(src.Path)
	}
	req := intake.FeedRequest{URL: src.URL, MaxBytes: MaxBytes, Header: map[string]string{"Accept": "text/plain, */*;q=0.1"}}
	if src.HeaderName != "" {
		req.Header[src.HeaderName] = src.HeaderValue
	}
	resp, err := s.o.Fetcher.FetchFeed(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

// cleanError returns the text of a refresh error that is safe to store, show
// and log: the address of the source without its query string, the header
// value and anything that looks like a credential are gone.
func cleanError(src Source, err error) string {
	msg := err.Error()
	var secrets []string
	if src.URL != "" {
		secrets = append(secrets, src.URL)
		if u, perr := url.Parse(src.URL); perr == nil {
			if u.RawQuery != "" {
				secrets = append(secrets, u.RawQuery)
			}
			secrets = append(secrets, u.Query().Encode())
		}
	}
	secrets = append(secrets, src.HeaderValue)
	for _, sec := range secrets {
		if len(sec) >= 3 {
			msg = strings.ReplaceAll(msg, sec, "REDACTED")
		}
	}
	msg = redact.String(intake.RedactText(msg))
	if strings.Contains(msg, "byte limit") {
		msg = fmt.Sprintf("the list is larger than %d KiB", MaxBytes>>10)
	}
	if len(msg) > 300 {
		msg = msg[:297] + "..."
	}
	return msg
}

// refresh fetches one source and stores the copy, or the failure with the
// copy kept. It returns how many passwords the copy gained.
func (s *Service) refresh(ctx context.Context, id string) (Source, int, error) {
	src, err := s.o.Repo.Get(ctx, id)
	if err != nil {
		return Source{}, 0, err
	}
	before, err := s.o.Repo.Copy(ctx, id)
	if err != nil {
		return Source{}, 0, err
	}
	now := s.o.Now()
	list, ferr := s.fetchParsed(ctx, src)
	if ferr != nil {
		text := cleanError(src, ferr)
		day := ""
		if src.ErrorDay != now.UTC().Format(time.DateOnly) {
			day = now.UTC().Format(time.DateOnly)
		}
		if err := s.o.Repo.SaveFailure(ctx, id, now, text, day); err != nil {
			return Source{}, 0, err
		}
		s.log.Warn("password list refresh failed", "source", src.Name, "kind", src.Kind, "origin", origin(src), "reason", text)
		if day != "" && s.o.OnEvent != nil {
			s.o.OnEvent(Event{Type: EventRefreshFailed, Level: "warn", SourceID: id,
				Title:  "Password list \"" + src.Name + "\" was not refreshed",
				Detail: text + "; the last good copy stays in use"})
		}
		got, gerr := s.o.Repo.Get(ctx, id)
		return got, 0, gerr
	}
	if err := s.o.Repo.SaveCopy(ctx, id, list, now); err != nil {
		return Source{}, 0, err
	}
	s.Invalidate()
	known := make(map[string]bool, len(before))
	for _, p := range before {
		known[p] = true
	}
	added := 0
	for _, p := range list {
		if !known[p] {
			added++
		}
	}
	s.log.Info("password list refreshed", "source", src.Name, "kind", src.Kind, "origin", origin(src), "entries", len(list), "added", added)
	got, gerr := s.o.Repo.Get(ctx, id)
	return got, added, gerr
}

// origin is where a source reads from, safe to log.
func origin(src Source) string {
	if src.Kind == KindFile {
		return src.Path
	}
	return SafeURL(src.URL)
}

func (s *Service) fetchParsed(ctx context.Context, src Source) ([]string, error) {
	body, err := s.fetch(ctx, src)
	if err != nil {
		return nil, err
	}
	return Parse(body)
}

// Refresh fetches one source now, whatever its interval and switch say. The
// failure of a fetch is in the returned source's LastError, not an error. When
// the refresh added passwords and the retry switch is on, the jobs that failed
// for want of a password are retried.
func (s *Service) Refresh(ctx context.Context, id string) (Source, error) {
	s.run.Lock()
	defer s.run.Unlock()
	src, added, err := s.refresh(ctx, id)
	if err != nil {
		return src, err
	}
	if added > 0 {
		s.retry(ctx)
	}
	return src, nil
}

// Result is what refreshing the sources did.
type Result struct {
	Refreshed int `json:"refreshed"`
	Failed    int `json:"failed"`
	Added     int `json:"added"`
	Retried   int `json:"retried"`
}

// RefreshAll fetches every enabled source now (the scheduler's action and the
// API's refresh of all), then retries the jobs that failed for want of a
// password when passwords were added and the switch is on.
func (s *Service) RefreshAll(ctx context.Context) (Result, error) {
	return s.refreshWhere(ctx, func(Source) bool { return true })
}

func (s *Service) refreshWhere(ctx context.Context, due func(Source) bool) (Result, error) {
	s.run.Lock()
	defer s.run.Unlock()
	list, err := s.o.Repo.List(ctx)
	if err != nil {
		return Result{}, err
	}
	var res Result
	for _, src := range list {
		if !src.Enabled || !due(src) {
			continue
		}
		if ctx.Err() != nil {
			break
		}
		got, added, err := s.refresh(ctx, src.ID)
		switch {
		case errors.Is(err, ErrNotFound):
			continue
		case err != nil:
			return res, err
		case got.LastError != "":
			res.Failed++
		default:
			res.Refreshed++
			res.Added += added
		}
	}
	if res.Added > 0 {
		res.Retried = s.retry(ctx)
	}
	return res, nil
}

// Run refreshes the sources that are due, once at the start and then every
// minute, until ctx ends. A source is due when it was never tried, or its
// interval has passed since the last try.
func (s *Service) Run(ctx context.Context) error {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		now := s.o.Now()
		if _, err := s.refreshWhere(ctx, func(src Source) bool {
			return src.AttemptedAt.IsZero() || !now.Before(src.AttemptedAt.Add(Every(src.Interval)))
		}); err != nil && ctx.Err() == nil {
			s.log.Warn("password lists: refreshing the sources that are due", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// ---- retry after a refresh ----

// retry runs post-processing again, once, for the jobs that failed with
// unpack.encrypted or unpack.password_missing in the last seven days and still
// have their files. It does nothing while the switch is off. It returns how
// many jobs were retried.
func (s *Service) retry(ctx context.Context) int {
	if !s.RetryEncrypted(ctx) || s.o.Jobs == nil || s.o.Reprocess == nil {
		return 0
	}
	failed, err := s.o.Jobs.List(ctx, job.ListFilter{States: []job.State{job.Failed}, NewestFirst: true, Limit: 500})
	if err != nil {
		s.log.Warn("password lists: reading the failed jobs", "err", err)
		return 0
	}
	since := s.o.Now().Add(-RetryWindow)
	n := 0
	for _, j := range failed {
		if j.Reason.Code != job.ReasonEncrypted && j.Reason.Code != job.ReasonPasswordMissing {
			continue
		}
		if j.UpdatedAt.Before(since) || j.Archived {
			continue
		}
		if done, err := s.o.Repo.Retried(ctx, j.ID); err != nil || done {
			continue
		}
		err := s.o.Reprocess(ctx, j.ID)
		if errors.Is(err, ErrNoFiles) {
			continue // the files are gone: nothing to try the new passwords on
		}
		if mErr := s.o.Repo.MarkRetried(ctx, j.ID, s.o.Now()); mErr != nil {
			s.log.Warn("password lists: remembering a retried job", "job", j.ID, "err", mErr)
		}
		if err != nil {
			s.log.Warn("password lists: retrying a job", "job", j.ID, "err", err)
			continue
		}
		n++
	}
	if n > 0 {
		s.log.Info("password lists: jobs retried after new passwords", "jobs", n)
		if s.o.OnEvent != nil {
			s.o.OnEvent(Event{Type: EventRetried, Level: "info",
				Title:  fmt.Sprintf("%d job(s) that needed a password were retried", n),
				Detail: "a refresh of the password lists added passwords"})
		}
	}
	return n
}
