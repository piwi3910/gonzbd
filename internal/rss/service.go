package rss

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/intake"
	"github.com/piwi3910/gonzo/internal/torrentmeta"
)

// Source is what the poller needs from the intake service.
type Source interface {
	FetchFeed(ctx context.Context, req intake.FeedRequest) (intake.FeedResponse, error)
	Submit(ctx context.Context, sub intake.Submission) ([]string, error)
	// ResolveTorrentLink turns the magnet link or the address of a torrent item into what a submission needs.
	ResolveTorrentLink(ctx context.Context, raw string, trustHosts []string) (intake.TorrentLink, error)
}

// Event is something worth a line in the activity log: a fetch that took
// items (one event per fetch, not per item) or a feed that started failing.
type Event struct {
	Type   string // "rss.taken" or "rss.error"
	Level  string // "info" or "warn"
	Title  string
	Detail string
	FeedID string
}

// Options configure a Service.
type Options struct {
	Repo   *Repo
	Source Source
	Logger *slog.Logger
	// OnEvent receives the events; nil drops them.
	OnEvent func(Event)
	// Now is the clock; default time.Now.
	Now func() time.Time
	// Tick is how often the poller looks for feeds that are due; default 15 s.
	Tick time.Duration
	// Rand returns a number in [0, 1) for the jitter; default math/rand.
	Rand func() float64
	// MaxTake caps the items one fetch adds; the rest follow at the next
	// fetch. Default 100.
	MaxTake int
}

// Service polls the feeds.
type Service struct {
	o   Options
	log *slog.Logger

	mu    sync.Mutex
	next  map[string]time.Time // when each feed is next due
	locks map[string]*sync.Mutex
	kick  chan struct{}
}

// New returns a Service.
func New(o Options) *Service {
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Tick <= 0 {
		o.Tick = 15 * time.Second
	}
	if o.Rand == nil {
		o.Rand = rand.Float64
	}
	if o.MaxTake <= 0 {
		o.MaxTake = 100
	}
	return &Service{o: o, log: o.Logger, next: map[string]time.Time{}, locks: map[string]*sync.Mutex{}, kick: make(chan struct{}, 1)}
}

// Run polls until ctx ends.
func (s *Service) Run(ctx context.Context) error {
	t := time.NewTicker(s.o.Tick)
	defer t.Stop()
	for {
		s.poll(ctx)
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		case <-s.kick:
		}
	}
}

// FetchAll makes every enabled feed due now; the poller fetches them in turn.
// It returns at once.
func (s *Service) FetchAll() {
	s.mu.Lock()
	s.next = map[string]time.Time{}
	s.mu.Unlock()
	s.wake()
}

// Poke makes one feed due now, for a feed that was just added or changed.
func (s *Service) Poke(id string) {
	s.mu.Lock()
	s.next[id] = time.Time{}
	s.mu.Unlock()
	s.wake()
}

func (s *Service) wake() {
	select {
	case s.kick <- struct{}{}:
	default:
	}
}

func (s *Service) lockFor(id string) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.locks[id]
	if m == nil {
		m = &sync.Mutex{}
		s.locks[id] = m
	}
	return m
}

// delay is how long after a fetch the feed is next due: its interval with up
// to 10 percent jitter, and after errors the interval doubled for each one in
// a row (at most 32 times, and at most 6 hours unless the interval is longer).
func (s *Service) delay(f Feed, failures int) time.Duration {
	base := time.Duration(f.IntervalMinutes) * time.Minute
	if failures > 0 {
		shift := min(failures, 5)
		backed := base << shift
		if limit := max(base, 6*time.Hour); backed > limit {
			backed = limit
		}
		base = backed
	}
	return base + time.Duration(float64(base)*0.1*s.o.Rand())
}

// poll fetches every feed that is due.
func (s *Service) poll(ctx context.Context) {
	feeds, err := s.o.Repo.Feeds(ctx)
	if err != nil {
		if ctx.Err() == nil {
			s.log.Warn("rss: listing feeds", "err", err)
		}
		return
	}
	now := s.o.Now()
	live := map[string]bool{}
	for _, f := range feeds {
		live[f.ID] = true
		if !f.Enabled || strings.TrimSpace(f.URL) == "" {
			continue
		}
		s.mu.Lock()
		due, known := s.next[f.ID]
		if !known {
			if f.LastFetchAt.IsZero() {
				due = now.Add(time.Duration(s.o.Rand() * float64(15*time.Second)))
			} else {
				due = f.LastFetchAt.Add(s.delay(f, f.FailCount))
			}
			s.next[f.ID] = due
		}
		s.mu.Unlock()
		if due.After(now) {
			continue
		}
		if ctx.Err() != nil {
			return
		}
		if _, err := s.Fetch(ctx, f.ID); err != nil && ctx.Err() == nil {
			s.log.Warn("rss: fetching a feed", "feed", f.Name, "err", err)
		}
	}
	s.mu.Lock()
	for id := range s.next {
		if !live[id] {
			delete(s.next, id)
			delete(s.locks, id)
		}
	}
	s.mu.Unlock()
}

// Summary is the outcome of one fetch.
type Summary struct {
	Items       int  `json:"items"`
	Taken       int  `json:"taken"`
	Failed      int  `json:"failed"`
	NotModified bool `json:"not_modified"`
	// Seeded means this was the first fetch: the items were marked as seen
	// and none was taken.
	Seeded bool   `json:"seeded"`
	Error  string `json:"error,omitempty"`
}

// Fetch fetches one feed now, takes what its rules accept and records the
// outcome. A feed that is being fetched is waited for, not fetched twice.
func (s *Service) Fetch(ctx context.Context, id string) (Summary, error) {
	m := s.lockFor(id)
	m.Lock()
	defer m.Unlock()
	f, err := s.o.Repo.Feed(ctx, id)
	if err != nil {
		return Summary{}, err
	}
	sum, ferr := s.fetch(ctx, f)
	s.mu.Lock()
	failures := f.FailCount
	if ferr != nil {
		failures++
	} else {
		failures = 0
	}
	s.next[id] = s.o.Now().Add(s.delay(f, failures))
	s.mu.Unlock()
	if ferr != nil {
		sum.Error = ferr.Error()
	}
	return sum, nil
}

// fetch does one fetch of f. The error it returns is the fetch's own failure
// (already redacted and recorded); a nil error with a zero Summary is a fetch
// that was cut short by shutdown.
func (s *Service) fetch(ctx context.Context, f Feed) (Summary, error) {
	var sum Summary
	fail := func(err error) (Summary, error) {
		if ctx.Err() != nil {
			return sum, ctx.Err()
		}
		msg := intake.RedactText(strings.ReplaceAll(err.Error(), f.URL, intake.RedactURL(f.URL)))
		if rerr := s.o.Repo.RecordFetch(context.WithoutCancel(ctx), f.ID, FetchResult{At: s.o.Now(), Err: msg}); rerr != nil {
			s.log.Error("rss: recording a failed fetch", "err", rerr)
		}
		if f.FailCount == 0 {
			s.emit(Event{Type: "rss.error", Level: "warn", Title: "RSS feed " + f.Name + " cannot be read", Detail: msg, FeedID: f.ID})
		}
		return sum, errors.New(msg)
	}
	if strings.TrimSpace(f.URL) == "" {
		return fail(errors.New("the feed has no address: it was restored from a backup without its secrets; enter it again"))
	}
	rules, err := s.o.Repo.Rules(ctx, f.ID)
	if err != nil {
		return fail(err)
	}
	rs, err := Compile(rules)
	if err != nil {
		return fail(err)
	}
	resp, err := s.o.Source.FetchFeed(ctx, intake.FeedRequest{URL: f.URL, ETag: f.ETag, LastModified: f.LastModified, MaxBytes: MaxFeedBytes})
	if err != nil {
		return fail(err)
	}
	now := s.o.Now()
	if resp.NotModified {
		sum.NotModified = true
		return sum, s.o.Repo.RecordFetch(ctx, f.ID, FetchResult{At: now, NotModified: true})
	}
	items, err := Parse(bytes.NewReader(resp.Body))
	if err != nil {
		return fail(err)
	}
	sum.Items = len(items)
	seen, err := s.o.Repo.SeenKeys(ctx, f.ID)
	if err != nil {
		return fail(err)
	}

	var rows []Seen
	var taken []string
	switch {
	case !f.Seeded && !f.TakeBacklog:
		// The first fetch of a feed: what it lists now is the past.
		sum.Seeded = true
		for _, it := range items {
			d := rs.Evaluate(it, now)
			rows = append(rows, seenOf(f.ID, it, StateSeen, d.Outcome == DecisionAccept && it.Link != ""))
		}
	default:
		// The feed lists newest first; add the oldest first, so the queue
		// keeps the order the releases appeared in.
		for i := len(items) - 1; i >= 0 && sum.Taken < s.o.MaxTake; i-- {
			it := items[i]
			key := it.Key()
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = StateSeen // one item per key in a fetch: a torrent listed twice (under two guids) is taken once
			d := rs.Evaluate(it, now)
			if d.Outcome != DecisionAccept || it.Link == "" {
				continue
			}
			if it.IsTorrent() && !f.Torrent {
				// A torrent joins a swarm and shows this server's address to its peers: only a feed that was set to
				// take torrents does that. The item is remembered, so the history says why and nothing is fetched.
				sum.Failed++
				rows = append(rows, withRule(seenOf(f.ID, it, StateFailed, true), d.Rule, ErrTorrentOff))
				continue
			}
			sub, serr := s.submission(ctx, f, it, d)
			var ids []string
			if serr == nil {
				ids, serr = s.o.Source.Submit(ctx, sub)
			}
			switch {
			case serr == nil:
				sum.Taken++
				taken = append(taken, it.Title)
				rows = append(rows, Seen{FeedID: f.ID, Key: key, Title: it.Title, State: StateTaken, JobID: firstID(ids), Rule: d.Rule})
			case isRefusal(serr):
				sum.Failed++
				rows = append(rows, withRule(seenOf(f.ID, it, StateFailed, true), d.Rule, intake.RedactText(serr.Error())))
			default:
				// Shutdown or a database error: nothing is remembered for this
				// item, so the next fetch tries it again.
				if rerr := s.remember(ctx, rows, now); rerr != nil {
					s.log.Error("rss: remembering items", "err", rerr)
				}
				return fail(serr)
			}
		}
	}
	if err := s.remember(ctx, rows, now); err != nil {
		return fail(err)
	}
	keys := make([]string, len(items))
	for i, it := range items {
		keys[i] = it.Key()
	}
	if err := s.o.Repo.Touch(ctx, f.ID, keys, now); err != nil {
		s.log.Warn("rss: refreshing what a feed lists", "feed", f.Name, "err", err)
	}
	if err := s.o.Repo.RecordFetch(ctx, f.ID, FetchResult{At: now, Items: sum.Items, Taken: sum.Taken, ETag: resp.ETag, LastModified: resp.LastModified}); err != nil {
		return sum, err
	}
	if sum.Taken > 0 {
		detail := strings.Join(taken[:min(len(taken), 3)], ", ")
		if len(taken) > 3 {
			detail += fmt.Sprintf(" and %d more", len(taken)-3)
		}
		s.emit(Event{Type: "rss.taken", Level: "info", Title: fmt.Sprintf("%s: %s added", f.Name, plural(sum.Taken, "item")), Detail: detail, FeedID: f.ID})
	}
	return sum, nil
}

// seenOf is the memory of an item with what the Discover card shows of it.
func seenOf(feedID string, it Item, state string, matched bool) Seen {
	return Seen{FeedID: feedID, Key: it.Key(), Title: it.Title, State: state, Size: it.Size, Published: it.Published, Torrent: it.IsTorrent(), Matched: matched}
}

func withRule(s Seen, rule int, detail string) Seen {
	s.Rule, s.Detail = rule, detail
	return s
}

func (s *Service) remember(ctx context.Context, rows []Seen, now time.Time) error {
	return s.o.Repo.Remember(context.WithoutCancel(ctx), rows, now)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func firstID(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	return ids[0]
}

// isRefusal reports whether intake refused the item itself (a duplicate or
// input it will not take), as opposed to being unable to work.
func isRefusal(err error) bool {
	var dup *intake.ErrDuplicate
	return errors.As(err, &dup) || errors.Is(err, intake.ErrInvalid)
}

// redactLink is the link of an item as the preview shows it: a magnet link as its info hash alone (its trackers
// may carry a passkey), any other address without its credentials.
func redactLink(it Item) string {
	if torrentmeta.LooksLikeMagnet(it.Link) {
		if it.InfoHash != "" {
			return torrentmeta.Redacted(it.InfoHash)
		}
		return "magnet link"
	}
	return intake.RedactURL(it.Link)
}

// ErrTorrentOff is what the history of a feed says about a torrent item it did not take.
const ErrTorrentOff = "this is a torrent and the feed is not set to take torrents; turn on Torrents in the feed to take it"

// submission makes the submission of an accepted item. The item of a feed that takes torrents and is one is
// resolved to its magnet link or its .torrent file first (an indexer's download address rarely ends in
// .torrent and may redirect to a magnet link), and is then a torrent whatever route it came by: the feed's
// setting is the user's request for it. It goes through the same intake as a torrent added by hand, so the
// category's debrid route, the file checks, the duplicate check and, later, the kill switch of the torrent
// downloader apply to it.
func (s *Service) submission(ctx context.Context, f Feed, it Item, d Decision) (intake.Submission, error) {
	sub := intake.Submission{URL: it.Link, Name: it.Title, Category: f.Category, Priority: f.Priority, StartPaused: d.Pause, Indexer: f.Name, Size: it.Size}
	if d.SetCategory != "" {
		sub.Category = d.SetCategory
	}
	if d.SetPriority != nil {
		sub.Priority = d.SetPriority
	}
	if f.Torrent && it.IsTorrent() {
		tl, err := s.o.Source.ResolveTorrentLink(ctx, it.TorrentLink(), nil)
		if err != nil {
			return sub, err
		}
		sub = intake.TorrentSubmission(sub, tl)
	}
	return sub, nil
}

func (s *Service) emit(e Event) {
	if s.o.OnEvent != nil {
		s.o.OnEvent(e)
	}
}

// PreviewItem is one item of a preview with what the rules make of it.
type PreviewItem struct {
	Title      string    `json:"title"`
	Link       string    `json:"link"` // redacted
	Size       int64     `json:"size,omitempty"`
	Categories []string  `json:"categories,omitempty"`
	Published  time.Time `json:"published,omitzero"`
	Decision   Decision  `json:"decision"`
	// Remembered is "seen", "taken" or "failed" for an item the feed already
	// handled, "" for a new one.
	Remembered string `json:"remembered,omitempty"`
	// Would is true when a fetch now would add the item: a rule accepts it and
	// the feed has not handled it before.
	Would bool `json:"would"`
}

// PreviewResult is a dry run.
type PreviewResult struct {
	Items []PreviewItem `json:"items"`
	// Total is how many items the feed lists; Items holds them all up to MaxItems.
	Total int `json:"total"`
	Would int `json:"would"`
}

// Preview fetches the feed at url and runs rules over what it lists, without
// taking or remembering anything. feedID, when set, names the saved feed whose
// memory marks the items it has handled. torrent says the feed takes torrents:
// without it a torrent item is shown but would not be taken.
func (s *Service) Preview(ctx context.Context, url string, rules []Rule, feedID string, torrent bool) (PreviewResult, error) {
	rs, err := Compile(rules)
	if err != nil {
		return PreviewResult{}, err
	}
	resp, err := s.o.Source.FetchFeed(ctx, intake.FeedRequest{URL: url, MaxBytes: MaxFeedBytes})
	if err != nil {
		return PreviewResult{}, err
	}
	items, err := Parse(bytes.NewReader(resp.Body))
	if err != nil {
		return PreviewResult{}, err
	}
	var seen map[string]string
	if feedID != "" {
		if seen, err = s.o.Repo.SeenKeys(ctx, feedID); err != nil {
			return PreviewResult{}, err
		}
	}
	now := s.o.Now()
	out := PreviewResult{Total: len(items), Items: make([]PreviewItem, 0, len(items))}
	for _, it := range items {
		d := rs.Evaluate(it, now)
		p := PreviewItem{Title: it.Title, Link: redactLink(it), Size: it.Size, Categories: it.Categories, Published: it.Published,
			Decision: d, Remembered: seen[it.Key()]}
		p.Would = d.Outcome == DecisionAccept && p.Remembered == "" && it.Link != "" && (torrent || !it.IsTorrent())
		out.Items = append(out.Items, p)
	}
	// A fetch takes the oldest first, and a torrent listed twice only once.
	taken := map[string]bool{}
	for i := len(items) - 1; i >= 0; i-- {
		p := &out.Items[i]
		if p.Would && taken[items[i].Key()] {
			p.Would = false
		}
		if p.Would {
			taken[items[i].Key()] = true
			out.Would++
		}
	}
	return out, nil
}

// Repo returns the repository behind the service.
func (s *Service) Repo() *Repo { return s.o.Repo }
