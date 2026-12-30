package crossretry

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/owner"
)

// Codes of an attempt that added nothing (Attempt.Code). They are stable; the interface words them
// and fills in Params.
const (
	CodeNoIndexers     = "no_indexers"     // no indexer is configured and enabled
	CodeIndexersFailed = "indexers_failed" // every indexer failed; params: failed, code of the first
	CodeNoResults      = "no_results"      // the indexers answered with nothing; params: failed
	CodeNoMatch        = "no_match"        // results, none of them the release; params: candidates, rejected
	CodeSearchFailed   = "search_failed"   // the search itself failed
	CodeResultExpired  = "result_expired"  // the result left the search memory before it was added
	CodeTorrentsOff    = "torrents_off"    // this installation has no torrent downloader
	CodeFetchFailed    = "fetch_failed"    // the .torrent file or magnet link could not be read; params: reason
	CodeDuplicate      = "duplicate"       // the release is already a job; params: existing_id
	CodeRouteRefused   = "route_refused"   // the category's route list refused the torrent
	CodeAddRefused     = "add_refused"     // the add path refused it; params: reason when it has a code
	CodeAddFailed      = "add_failed"      // the add failed
	CodeInterrupted    = "interrupted"     // Gonzo stopped while the search ran
	CodeShuttingDown   = "shutting_down"   // Gonzo was stopping
	CodeProtocolTried  = "protocol_tried"  // the release was tried in this protocol already, earlier in the chain
)

const (
	searchTimeout       = time.Minute
	defaultGap          = 5 * time.Second
	queueSize           = 256
	maxSearchResults    = 100
	clientName          = "cross-protocol retry"
	resultsRejectedKey  = "rejected"
	resultsCandidateKey = "candidates"
)

// Searcher is the release search of the indexers; indexers.Service is one.
type Searcher interface {
	Search(ctx context.Context, q indexers.Query) (indexers.Outcome, error)
	Ref(token string) (indexers.Ref, bool)
}

// Intake is the normal add path; intake.Service is one. A submission through it gets the category's
// routing (debrid route list, refuse), the duplicate check, the destination and every limit of a
// fetch, exactly as a release added from the search page does.
type Intake interface {
	SubmitBatch(ctx context.Context, subs []intake.Submission) ([]job.Job, error)
	ResolveTorrentLink(ctx context.Context, raw string, trustHosts []string) (intake.TorrentLink, error)
	TorrentsEnabled() bool
}

// Finder looks for another release of a job that failed for good and adds it (GONZBD-319). It reads
// the failed job and writes nothing to it: its files and history stay.
type Finder struct {
	Eligible *Service
	Attempts *Attempts
	Search   Searcher
	Intake   Intake
	// StartPaused says whether new downloads start paused (the instance default); nil is false.
	StartPaused func(ctx context.Context) bool
	// Gap is the least time between two searches: every search goes to all the indexers, so this
	// spaces the requests each indexer gets. Zero is five seconds.
	Gap time.Duration
	Log *slog.Logger
	// OnAttempt is told when an attempt is finished, for the activity log (GONZBD-320). It must not
	// block; nil is none.
	OnAttempt func(ctx context.Context, failed job.Job, a Attempt)

	queue chan string
	mu    sync.Mutex
	next  time.Time
}

// Observe is job.Repo.OnChange: a job that is failed is queued to be looked at. It does no I/O and
// never blocks; a full queue drops the job, which then is simply not retried.
func (f *Finder) Observe(j job.Job) {
	if j.State != job.Failed {
		return
	}
	f.mu.Lock()
	if f.queue == nil {
		f.queue = make(chan string, queueSize)
	}
	q := f.queue
	f.mu.Unlock()
	select {
	case q <- j.ID:
	default:
		f.logger().Warn("crossretry: queue full, a failed job is not retried", "job", j.ID)
	}
}

func (f *Finder) logger() *slog.Logger {
	if f.Log != nil {
		return f.Log
	}
	return slog.Default()
}

// Run handles the queued jobs one at a time until ctx ends. A search that a stop left running is
// marked failed first.
func (f *Finder) Run(ctx context.Context) {
	f.mu.Lock()
	if f.queue == nil {
		f.queue = make(chan string, queueSize)
	}
	q := f.queue
	f.mu.Unlock()
	if err := f.Attempts.Interrupted(ctx); err != nil {
		f.logger().Warn("crossretry: marking interrupted searches", "err", err)
	}
	for {
		select {
		case <-ctx.Done():
			return
		case id := <-q:
			if err := f.Handle(ctx, id); err != nil && ctx.Err() == nil {
				f.logger().Warn("crossretry: failed job", "job", id, "err", intake.RedactText(err.Error()))
			}
		}
	}
}

// Handle looks for a release of failed job id when it is eligible: once for each protocol to look in,
// stopping at the first release that was added. It returns an error only when something could not
// be read or recorded; a search that found nothing is an attempt with a code, not an error.
func (f *Finder) Handle(ctx context.Context, id string) error {
	added, err := f.Attempts.Added(ctx, id)
	if err != nil {
		return err
	}
	// The chain this job is the end of: the failed jobs it was added to replace. Its length counts
	// against max_attempts, and every protocol in it was tried for this release already.
	chain, err := f.Attempts.Ancestors(ctx, id)
	if err != nil {
		return err
	}
	v, err := f.Eligible.Check(ctx, id, added+len(chain))
	if err != nil || !v.Eligible {
		return err
	}
	j, err := f.Eligible.Jobs.Get(ctx, id)
	if err != nil {
		return err
	}
	tried := map[string]bool{}
	for _, l := range chain {
		tried[l.Kind] = true
	}
	for _, target := range v.Targets {
		if tried[target] {
			// Never the same protocol twice for one release: this is what ends a loop between protocols.
			if err := f.skip(ctx, j, target); err != nil {
				return err
			}
			continue
		}
		done, err := f.try(ctx, j, target)
		if err != nil || done {
			return err
		}
	}
	return nil
}

// skip records that target was not looked in because the release was tried there before.
func (f *Finder) skip(ctx context.Context, j job.Job, target string) error {
	ok, err := f.Attempts.Claim(ctx, j.ID, target)
	if err != nil || !ok {
		return err
	}
	return f.finish(ctx, j, target, StateNoMatch, CodeProtocolTried, nil, "", "")
}

// finish records the outcome of an attempt and tells OnAttempt.
func (f *Finder) finish(ctx context.Context, j job.Job, target, state, code string, params map[string]any, newID, title string) error {
	rec := context.WithoutCancel(ctx)
	if err := f.Attempts.Finish(rec, j.ID, target, state, code, params, newID, title); err != nil {
		return err
	}
	if f.OnAttempt != nil {
		f.OnAttempt(rec, j, Attempt{JobID: j.ID, Target: target, State: state, Code: code, Params: params, NewJobID: newID, Title: title, At: time.Now().UTC()})
	}
	return nil
}

// try makes one attempt: claim, search, match, add. It reports whether a job was added.
func (f *Finder) try(ctx context.Context, j job.Job, target string) (bool, error) {
	ok, err := f.Attempts.Claim(ctx, j.ID, target)
	if err != nil || !ok {
		return false, err
	}
	done := func(state, code string, params map[string]any, newID, title string) error {
		return f.finish(ctx, j, target, state, code, params, newID, title)
	}
	if target == string(job.KindTorrent) && !f.Intake.TorrentsEnabled() {
		return false, done(StateNoMatch, CodeTorrentsOff, nil, "", "")
	}
	if err := f.wait(ctx); err != nil {
		return false, errors.Join(err, done(StateError, CodeShuttingDown, nil, "", ""))
	}
	q := queryFor(j)
	if ferr := q.Validate(); ferr != nil {
		return false, done(StateNoMatch, CodeNoMatch, map[string]any{"reason": "query_invalid"}, "", "")
	}
	sctx, cancel := context.WithTimeout(ctx, searchTimeout)
	out, err := f.Search.Search(sctx, q)
	cancel()
	if err != nil {
		f.logger().Warn("crossretry: search", "job", j.ID, "err", intake.RedactText(err.Error()))
		return false, done(StateError, CodeSearchFailed, nil, "", "")
	}
	if state, code, params := noResults(out); code != "" {
		return false, done(state, code, params, "", "")
	}
	m := Choose(Wanted{Name: j.Name, Bytes: j.Bytes}, out.Results, target)
	if m.Best == nil {
		return false, done(StateNoMatch, CodeNoMatch, map[string]any{resultsCandidateKey: len(out.Results), resultsRejectedKey: m.Rejected}, "", "")
	}
	newJob, code, params := f.add(ctx, j, *m.Best)
	if code != "" {
		return false, done(StateError, code, params, "", "")
	}
	f.logger().Info("crossretry: added another release", "job", j.ID, "new", newJob.ID, "target", target)
	return true, done(StateAdded, "", nil, newJob.ID, m.Best.Title)
}

// wait spaces the searches by Gap.
func (f *Finder) wait(ctx context.Context) error {
	gap := f.Gap
	if gap <= 0 {
		gap = defaultGap
	}
	f.mu.Lock()
	now := time.Now()
	at := f.next
	if at.Before(now) {
		at = now
	}
	f.next = at.Add(gap)
	f.mu.Unlock()
	if d := at.Sub(now); d > 0 {
		t := time.NewTimer(d)
		defer t.Stop()
		select {
		case <-t.C:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return ctx.Err()
}

// queryFor builds the search for a failed job: its title, and the season and episode of an episode
// or the year of a movie, in its category.
func queryFor(j job.Job) indexers.Query {
	p := intake.ParseName(j.Name)
	q := indexers.Query{Type: indexers.TypeAny, Q: p.Title, Limit: maxSearchResults, Category: j.Category}
	switch p.Kind {
	case intake.KindTV:
		q.Type, q.Season = indexers.TypeTV, p.Season
		if len(p.Episodes) == 1 {
			q.Episode = p.Episodes[0]
		}
	case intake.KindDate:
		q.Q = fmt.Sprintf("%s %04d %02d %02d", p.Title, p.Year, p.Month, p.Day)
	case intake.KindMovie:
		q.Type = indexers.TypeMovie
		if p.Year > 0 {
			q.Q = fmt.Sprintf("%s %d", p.Title, p.Year)
		}
	}
	if strings.TrimSpace(q.Q) == "" {
		q.Q = intake.NormalizeName(j.Name)
	}
	return q
}

// noResults says why a search that gave nothing to choose from gave nothing, and "" when it gave
// results.
func noResults(out indexers.Outcome) (state, code string, params map[string]any) {
	if len(out.Results) > 0 {
		return "", "", nil
	}
	failed, first := 0, ""
	for _, ix := range out.Indexers {
		if ix.Status != indexers.StatusOK {
			failed++
			if first == "" {
				first = ix.Code
			}
		}
	}
	switch {
	case len(out.Indexers) == 0:
		return StateNoMatch, CodeNoIndexers, nil
	case failed == len(out.Indexers):
		p := map[string]any{"failed": failed}
		if first != "" {
			p["code"] = first
		}
		return StateError, CodeIndexersFailed, p
	}
	return StateNoMatch, CodeNoResults, map[string]any{"failed": failed}
}

// add submits the release through the normal add path as a new job in the failed job's category. It
// returns a code when it did not.
func (f *Finder) add(ctx context.Context, j job.Job, r indexers.Result) (job.Job, string, map[string]any) {
	ref, ok := f.Search.Ref(r.ID)
	if !ok {
		return job.Job{}, CodeResultExpired, nil
	}
	prio := j.Priority
	paused := f.StartPaused != nil && f.StartPaused(ctx)
	sub := intake.Submission{URL: ref.Link, Name: ref.Title, Category: j.Category, Priority: &prio, StartPaused: paused,
		Client: clientName, TrustHosts: ref.TrustHosts, Indexer: ref.Indexer, Size: ref.Size}
	if ref.Protocol == indexers.ProtocolTorrent {
		target := ref.Magnet
		if target == "" {
			target = ref.Link
		}
		tl, err := f.Intake.ResolveTorrentLink(ctx, target, ref.TrustHosts)
		if err != nil {
			p := map[string]any{}
			var ie *intake.InputError
			if errors.As(err, &ie) && ie.Code != "" {
				p["reason"] = ie.Code
			}
			return job.Job{}, CodeFetchFailed, p
		}
		sub = intake.TorrentSubmission(sub, tl)
	}
	// The job belongs to whoever owned the failed one, so the person who added it sees the retry in
	// their own queue, history and statistics. The actor is not scoped: this is Gonzo acting.
	jobs, err := f.Intake.SubmitBatch(owner.With(ctx, owner.Actor{ID: j.OwnerID}), []intake.Submission{sub})
	if err != nil {
		var dup *intake.ErrDuplicate
		var ie *intake.InputError
		switch {
		case errors.Is(err, intake.ErrShuttingDown):
			return job.Job{}, CodeShuttingDown, nil
		case errors.As(err, &dup):
			return job.Job{}, CodeDuplicate, map[string]any{"existing_id": dup.ExistingID}
		case errors.As(err, &ie) && ie.Code == intake.CodeDebridRefused:
			return job.Job{}, CodeRouteRefused, nil
		case errors.As(err, &ie):
			p := map[string]any{}
			if ie.Code != "" {
				p["reason"] = ie.Code
			}
			return job.Job{}, CodeAddRefused, p
		}
		f.logger().Warn("crossretry: add", "job", j.ID, "err", intake.RedactText(err.Error()))
		return job.Job{}, CodeAddFailed, nil
	}
	if len(jobs) == 0 {
		return job.Job{}, CodeAddFailed, nil
	}
	return jobs[0], "", nil
}
