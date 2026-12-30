package crossretry

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/indexers"
	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/job"
)

const (
	relName   = "Some.Show.S02E05.1080p.WEB-DL.x264-GRP"
	relBytes  = int64(1_000_000_000)
	magnet    = "magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567&dn=Some.Show.S02E05.1080p.WEB-DL.x264-GRP"
	otherHash = "magnet:?xt=urn:btih:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa&dn=x"
)

// fakeSearch answers every search with the same outcome and counts them.
type fakeSearch struct {
	mu      sync.Mutex
	out     indexers.Outcome
	err     error
	queries []indexers.Query
	refs    map[string]indexers.Ref
}

func (f *fakeSearch) Search(_ context.Context, q indexers.Query) (indexers.Outcome, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queries = append(f.queries, q)
	return f.out, f.err
}

func (f *fakeSearch) Ref(token string) (indexers.Ref, bool) {
	r, ok := f.refs[token]
	return r, ok
}

func (f *fakeSearch) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.queries)
}

// fakeIntake records submissions and answers with err, or a job.
type fakeIntake struct {
	mu       sync.Mutex
	subs     []intake.Submission
	err      error
	torrents bool
	jobs     *job.Repo
	onSubmit func(context.Context)
}

func (f *fakeIntake) SubmitBatch(ctx context.Context, subs []intake.Submission) ([]job.Job, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.onSubmit != nil {
		f.onSubmit(ctx)
	}
	f.subs = append(f.subs, subs...)
	if f.err != nil {
		return nil, f.err
	}
	kind := job.KindNZB
	if subs[0].Kind == intake.SubmitTorrent {
		kind = job.KindTorrent
	}
	j, err := f.jobs.Create(context.Background(), job.NewJob{Name: subs[0].Name, Category: subs[0].Category, Kind: kind})
	return []job.Job{j}, err
}

func (f *fakeIntake) ResolveTorrentLink(_ context.Context, raw string, _ []string) (intake.TorrentLink, error) {
	return intake.TorrentLink{Magnet: raw}, nil
}

func (f *fakeIntake) TorrentsEnabled() bool { return f.torrents }

func result(id, title string, size int64, kind string, seeds int) indexers.Result {
	r := indexers.Result{ID: id, Title: title, Size: size, Kind: kind}
	if kind == indexers.KindTorrent {
		r.Protocol = indexers.ProtocolTorrent
		r.Popularity = &indexers.Popularity{Kind: indexers.PopularitySeeds, Value: seeds}
	}
	return r
}

func okOutcome(rs ...indexers.Result) indexers.Outcome {
	return indexers.Outcome{Results: rs, Indexers: []indexers.IndexerStatus{{ID: "i1", Name: "One", Status: indexers.StatusOK}}}
}

type findEnv struct {
	*env
	search *fakeSearch
	in     *fakeIntake
	f      *Finder
}

func newFindEnv(t *testing.T) *findEnv {
	t.Helper()
	e := newEnv(t)
	e.enable(t, nil)
	fe := &findEnv{env: e, search: &fakeSearch{refs: map[string]indexers.Ref{}}, in: &fakeIntake{torrents: true, jobs: e.jobs}}
	fe.f = &Finder{Eligible: e.svc, Attempts: NewAttempts(e.st), Search: fe.search, Intake: fe.in, Gap: time.Millisecond,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	return fe
}

// failedRelease is a failed NZB job of the release every test looks for.
func (fe *findEnv) failedRelease(t *testing.T) string {
	t.Helper()
	return fe.failed(t, job.NewJob{Name: relName, Category: "tv", Bytes: relBytes, Priority: 1}, job.ReasonArticlesMissing)
}

func (fe *findEnv) offer(id string, r indexers.Result, ref indexers.Ref) {
	fe.search.out.Results = append(fe.search.out.Results, r)
	fe.search.out.Indexers = []indexers.IndexerStatus{{ID: "i1", Status: indexers.StatusOK}}
	fe.search.refs[id] = ref
}

func (fe *findEnv) attempt(t *testing.T, id string) Attempt {
	t.Helper()
	as, err := fe.f.Attempts.For(context.Background(), id)
	if err != nil || len(as) != 1 {
		t.Fatalf("attempts of %s = %+v, %v; want one", id, as, err)
	}
	return as[0]
}

// TestCrossRetryMatchRules: a result is accepted only when kind, title and size agree.
// Fails if any one of the three is dropped from Rejection, if the tolerance is ignored, or if a
// different release of the same show is taken for this one.
func TestCrossRetryMatchRules(t *testing.T) {
	w := Wanted{Name: relName, Bytes: relBytes}
	tor := indexers.KindTorrent
	cases := []struct {
		name string
		r    indexers.Result
		want string
	}{
		{"same release", result("a", relName, relBytes, tor, 1), ""},
		{"separators and case differ", result("a", "some show s02e05 1080p web dl x264 grp", relBytes, tor, 1), ""},
		{"size 10% off", result("a", relName, relBytes*110/100, tor, 1), ""},
		{"size 20% off", result("a", relName, relBytes*120/100, tor, 1), CodeSizeMismatch},
		{"size far smaller", result("a", relName, relBytes/4, tor, 1), CodeSizeMismatch},
		{"other episode", result("a", "Some.Show.S02E06.1080p.WEB-DL.x264-GRP", relBytes, tor, 1), CodeTitleMismatch},
		{"other group", result("a", "Some.Show.S02E05.1080p.WEB-DL.x264-OTHER", relBytes, tor, 1), CodeTitleMismatch},
		{"other protocol", result("a", relName, relBytes, indexers.KindNZB, 0), CodeKindMismatch},
		{"size not given", result("a", relName, 0, tor, 1), CodeSizeUnknown},
	}
	for _, c := range cases {
		if got := Rejection(w, c.r, "torrent"); got != c.want {
			t.Errorf("%s: rejection %q, want %q", c.name, got, c.want)
		}
	}
	if got := Rejection(Wanted{Name: relName}, result("a", relName, relBytes, tor, 1), "torrent"); got != CodeSizeUnknown {
		t.Errorf("failed job without a size: %q, want size_unknown", got)
	}

	// The best of the accepted: the most seeded, then the nearest in size.
	m := Choose(w, []indexers.Result{
		result("wrong", "Other.Show.S01E01", relBytes, tor, 900),
		result("few", relName, relBytes, tor, 3),
		result("many-far", relName, relBytes*112/100, tor, 40),
		result("many-near", relName, relBytes*101/100, tor, 40),
	}, "torrent")
	if m.Best == nil || m.Best.ID != "many-near" || m.Rejected[CodeTitleMismatch] != 1 {
		t.Errorf("best = %+v, rejected %v; want many-near and one title mismatch", m.Best, m.Rejected)
	}
}

// TestCrossRetryAddsLinkedJob: the best accepted result is added through the real intake as a new
// job in the failed job's category, and the attempt links the two.
// Fails if the add bypasses the intake (no category, no torrent kind), the link is not recorded, or
// the query leaves out the season and episode.
func TestCrossRetryAddsLinkedJob(t *testing.T) {
	ctx := context.Background()
	fe := newFindEnv(t)
	if err := fe.cats.Put(ctx, categories.Category{Name: "tv", Dir: "TV", Priority: 1, PostProcess: categories.PPUnpackDelete}); err != nil {
		t.Fatal(err)
	}
	real := intake.New(intake.Options{Jobs: fe.jobs, Categories: fe.cats, CompleteDir: t.TempDir(), Torrents: true, Context: ctx,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
	t.Cleanup(real.Wait)
	fe.f.Intake = real

	id := fe.failedRelease(t)
	fe.offer("bad", result("bad", "Other.Show.S02E05.1080p", relBytes, indexers.KindTorrent, 500), indexers.Ref{Magnet: otherHash, Protocol: indexers.ProtocolTorrent})
	fe.offer("good", result("good", relName, relBytes*103/100, indexers.KindTorrent, 12), indexers.Ref{Magnet: magnet, Title: relName, Protocol: indexers.ProtocolTorrent, Indexer: "One", Size: relBytes})

	if err := fe.f.Handle(ctx, id); err != nil {
		t.Fatal(err)
	}
	a := fe.attempt(t, id)
	if a.State != StateAdded || a.Target != "torrent" || a.NewJobID == "" || a.Title != relName {
		t.Fatalf("attempt = %+v, want an added torrent", a)
	}
	nj, err := fe.jobs.Get(ctx, a.NewJobID)
	if err != nil {
		t.Fatal(err)
	}
	if nj.Kind != job.KindTorrent || nj.Category != "tv" || nj.Priority != 1 || nj.ID == id {
		t.Errorf("new job = kind %s category %q priority %d, want a torrent in tv", nj.Kind, nj.Category, nj.Priority)
	}
	if of, ok, err := fe.f.Attempts.RetryOf(ctx, nj.ID); err != nil || !ok || of.JobID != id {
		t.Errorf("RetryOf = %+v %v %v, want the failed job", of, ok, err)
	}
	q := fe.search.queries[0]
	if q.Type != indexers.TypeTV || q.Q != "Some Show" || q.Season != 2 || q.Episode != 5 || q.Category != "tv" {
		t.Errorf("query = %+v, want a TV search for Some Show S02E05 in tv", q)
	}
}

// TestCrossRetryNoMatchRecorded: no result, an indexer error and a result that fails the match each
// leave the failed job as it is and record a code with params.
// Fails if any of them adds a job, changes the failed job, or records no code.
func TestCrossRetryNoMatchRecorded(t *testing.T) {
	ctx := context.Background()
	failedIx := indexers.IndexerStatus{ID: "i1", Name: "One", Status: indexers.StatusError, Code: indexers.CodeTimeout}
	cases := []struct {
		name  string
		setup func(*findEnv)
		state string
		code  string
		param string
	}{
		{"nothing found", func(fe *findEnv) { fe.search.out = okOutcome() }, StateNoMatch, CodeNoResults, "failed"},
		{"no indexer", func(fe *findEnv) { fe.search.out = indexers.Outcome{} }, StateNoMatch, CodeNoIndexers, ""},
		{"every indexer failed", func(fe *findEnv) { fe.search.out = indexers.Outcome{Indexers: []indexers.IndexerStatus{failedIx}} }, StateError, CodeIndexersFailed, "code"},
		{"search failed", func(fe *findEnv) { fe.search.err = errors.New("boom") }, StateError, CodeSearchFailed, ""},
		{"fails the match", func(fe *findEnv) {
			fe.search.out = okOutcome(result("x", "Other.Show.S01E01", relBytes, indexers.KindTorrent, 5))
		}, StateNoMatch, CodeNoMatch, "rejected"},
		{"expired result", func(fe *findEnv) {
			fe.search.out = okOutcome(result("gone", relName, relBytes, indexers.KindTorrent, 5))
		}, StateError, CodeResultExpired, ""},
		{"refused by the route list", func(fe *findEnv) {
			fe.offer("r", result("r", relName, relBytes, indexers.KindTorrent, 5), indexers.Ref{Magnet: magnet, Title: relName, Protocol: indexers.ProtocolTorrent})
			fe.in.err = &intake.InputError{Title: "torrent not added", Code: intake.CodeDebridRefused}
		}, StateError, CodeRouteRefused, ""},
		{"already a job", func(fe *findEnv) {
			fe.offer("r", result("r", relName, relBytes, indexers.KindTorrent, 5), indexers.Ref{Magnet: magnet, Title: relName, Protocol: indexers.ProtocolTorrent})
			fe.in.err = &intake.ErrDuplicate{ExistingID: "other"}
		}, StateError, CodeDuplicate, "existing_id"},
		{"no torrent downloader", func(fe *findEnv) { fe.in.torrents = false }, StateNoMatch, CodeTorrentsOff, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fe := newFindEnv(t)
			id := fe.failedRelease(t)
			before, _ := fe.jobs.Get(ctx, id)
			c.setup(fe)
			if err := fe.f.Handle(ctx, id); err != nil {
				t.Fatal(err)
			}
			a := fe.attempt(t, id)
			if a.State != c.state || a.Code != c.code || a.NewJobID != "" {
				t.Fatalf("attempt = %+v, want %s %s and no new job", a, c.state, c.code)
			}
			if _, ok := a.Params[c.param]; c.param != "" && !ok {
				t.Errorf("params %v lack %q", a.Params, c.param)
			}
			after, _ := fe.jobs.Get(ctx, id)
			if after.State != job.Failed || after.Reason.Code != before.Reason.Code || after.Explanation != before.Explanation || !after.UpdatedAt.Equal(before.UpdatedAt) {
				t.Errorf("the failed job changed: %+v -> %+v", before, after)
			}
		})
	}
}

// TestCrossRetryRoutePassesThroughIntake: the submission leaves routing to the intake: it names no
// debrid account and keeps the category, so the category's route list decides (a debrid step only if
// listed, refuse refuses).
// Fails if the finder sets Debrid itself or drops the category.
func TestCrossRetryRoutePassesThroughIntake(t *testing.T) {
	fe := newFindEnv(t)
	id := fe.failedRelease(t)
	fe.offer("r", result("r", relName, relBytes, indexers.KindTorrent, 5), indexers.Ref{Magnet: magnet, Title: relName, Protocol: indexers.ProtocolTorrent})
	if err := fe.f.Handle(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if len(fe.in.subs) != 1 {
		t.Fatalf("%d submissions", len(fe.in.subs))
	}
	s := fe.in.subs[0]
	if s.Debrid != "" || len(s.DebridGroup) != 0 || s.Category != "tv" || s.Kind != intake.SubmitTorrent || !strings.HasPrefix(s.URL, "magnet:") || s.Origin != "" {
		t.Errorf("submission = %+v, want the category's own routing and a torrent", s)
	}
}

// TestCrossRetrySearchOncePerJob: a failed job is searched once per target protocol, however often
// it is looked at, also after a restart; the searches are spaced.
// Fails if a second Handle searches again, if Observe queues a job that is not failed, or if the gap
// is not kept.
func TestCrossRetrySearchOncePerJob(t *testing.T) {
	ctx := context.Background()
	fe := newFindEnv(t)
	fe.search.out = okOutcome()
	id := fe.failedRelease(t)
	for range 3 {
		if err := fe.f.Handle(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if fe.search.calls() != 1 {
		t.Fatalf("%d searches for one job, want 1", fe.search.calls())
	}
	// A new Finder on the same store (a restart) does not search again either.
	f2 := &Finder{Eligible: fe.f.Eligible, Attempts: NewAttempts(fe.st), Search: fe.search, Intake: fe.in, Gap: time.Millisecond}
	if err := f2.Handle(ctx, id); err != nil || fe.search.calls() != 1 {
		t.Fatalf("after a restart: %d searches, %v", fe.search.calls(), err)
	}
	// A search that a stop left running is marked failed and not repeated.
	id2 := fe.failedRelease(t)
	if ok, err := fe.f.Attempts.Claim(ctx, id2, "torrent"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if err := fe.f.Attempts.Interrupted(ctx); err != nil {
		t.Fatal(err)
	}
	if err := fe.f.Handle(ctx, id2); err != nil {
		t.Fatal(err)
	}
	if a := fe.attempt(t, id2); a.State != StateError || a.Code != CodeInterrupted || fe.search.calls() != 1 {
		t.Errorf("interrupted attempt = %+v, %d searches", a, fe.search.calls())
	}

	// Observe takes only failed jobs, and never blocks.
	f3 := &Finder{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	f3.Observe(job.Job{ID: "x", State: job.Queued})
	for range queueSize + 10 {
		f3.Observe(job.Job{ID: "y", State: job.Failed})
	}
	if len(f3.queue) != queueSize {
		t.Errorf("queue holds %d, want %d", len(f3.queue), queueSize)
	}

	// The gap between searches is kept.
	f4 := &Finder{Gap: 40 * time.Millisecond}
	start := time.Now()
	for range 3 {
		if err := f4.wait(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if d := time.Since(start); d < 75*time.Millisecond {
		t.Errorf("three searches took %v, want at least two gaps", d)
	}
}

// TestCrossRetryKeepsFailedJobData: the failed job, its history and its recorded reason are there
// after the new job was added.
// Fails if finding a release removes or changes the failed job or its history.
func TestCrossRetryKeepsFailedJobData(t *testing.T) {
	ctx := context.Background()
	fe := newFindEnv(t)
	id := fe.failedRelease(t)
	histBefore, err := fe.jobs.History(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	fe.offer("r", result("r", relName, relBytes, indexers.KindTorrent, 5), indexers.Ref{Magnet: magnet, Title: relName, Protocol: indexers.ProtocolTorrent})
	if err := fe.f.Handle(ctx, id); err != nil {
		t.Fatal(err)
	}
	if a := fe.attempt(t, id); a.State != StateAdded {
		t.Fatalf("attempt = %+v", a)
	}
	j, err := fe.jobs.Get(ctx, id)
	if err != nil || j.State != job.Failed || j.Reason.Code != job.ReasonArticlesMissing || j.Name != relName {
		t.Fatalf("failed job = %+v, %v", j, err)
	}
	histAfter, err := fe.jobs.History(ctx, id)
	if err != nil || len(histAfter) != len(histBefore) {
		t.Fatalf("history %d -> %d entries, %v", len(histBefore), len(histAfter), err)
	}
}

// TestCrossRetryOffSearchesNothing: with the setting off the finder never searches.
// Fails if the finder searches without the switch.
func TestCrossRetryOffSearchesNothing(t *testing.T) {
	fe := newFindEnv(t)
	if err := Save(context.Background(), fe.set, Default()); err != nil { // enabled false
		t.Fatal(err)
	}
	id := fe.failedRelease(t)
	if err := fe.f.Handle(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	as, _ := fe.f.Attempts.For(context.Background(), id)
	if fe.search.calls() != 0 || len(as) != 0 {
		t.Errorf("%d searches, %d attempts with the setting off", fe.search.calls(), len(as))
	}
}
