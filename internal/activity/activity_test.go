package activity

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzo/internal/audit"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/store"
)

func newService(t *testing.T) (*Service, *store.Store) {
	t.Helper()
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "gonzo.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return New(st), st
}

type pubs struct {
	mu    sync.Mutex
	items []Event
}

func (p *pubs) Publish(topic, _ string, data any) {
	if topic != "activity" {
		return
	}
	p.mu.Lock()
	p.items = append(p.items, data.(Event))
	p.mu.Unlock()
}

// Read state that is not stored per entry would bring every old entry back
// as unread after a reload, and the bell would never clear.
func TestActivityReadState(t *testing.T) {
	ctx := context.Background()
	s, st := newService(t)
	p := &pubs{}
	s.SetPublisher(p)
	var ids []int64
	for _, e := range []Event{
		{Type: "job.completed", Source: SourceJob, Level: LevelSuccess, Title: "A completed"},
		{Type: "job.failed", Source: SourceJob, Level: LevelError, Title: "B failed", Detail: "short blocks"},
		{Type: "server.down", Source: SourceServer, Level: LevelWarn, Title: "Delta down"},
		{Type: "settings.changed", Source: SourceSettings, Title: "Setting"},
	} {
		got, err := s.Record(ctx, e)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, got.ID)
	}
	if err := st.Settle(ctx); err != nil {
		t.Fatal(err)
	}
	if len(p.items) != 4 || p.items[1].Title != "B failed" {
		t.Fatalf("published = %+v", p.items)
	}

	pg, err := s.List(ctx, Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(pg.Events) != 4 || pg.Events[0].Title != "Setting" || pg.Events[0].Read {
		t.Fatalf("list = %+v", pg.Events)
	}
	if pg.Counts != (Counts{All: 4, Unread: 4, Warn: 1, Error: 1}) {
		t.Fatalf("counts = %+v", pg.Counts)
	}

	changed, unread, err := s.MarkRead(ctx, []int64{ids[0], ids[0], 9999}, 0)
	if err != nil || changed != 1 || unread != 3 {
		t.Fatalf("mark ids: changed=%d unread=%d err=%v", changed, unread, err)
	}
	// Up to a cursor: entries newer than it stay unread.
	changed, unread, err = s.MarkRead(ctx, nil, ids[2])
	if err != nil || changed != 2 || unread != 1 {
		t.Fatalf("mark up to: changed=%d unread=%d err=%v", changed, unread, err)
	}
	pg, _ = s.List(ctx, Filter{Unread: true})
	if len(pg.Events) != 1 || pg.Events[0].ID != ids[3] {
		t.Fatalf("unread = %+v", pg.Events)
	}
	pg, _ = s.List(ctx, Filter{})
	if !pg.Events[1].Read || pg.Events[0].Read {
		t.Fatalf("read flags = %v %v", pg.Events[0].Read, pg.Events[1].Read)
	}
}

func TestListFiltersAndCursor(t *testing.T) {
	ctx := context.Background()
	s, st := newService(t)
	for i := range 7 {
		src, typ := SourceJob, "job.completed"
		if i%2 == 1 {
			src, typ = SourceServer, "server.down"
		}
		_, _ = s.Record(ctx, Event{Type: typ, Source: src, Title: "event " + string(rune('A'+i)), Detail: "100% done_ok"})
	}
	_ = st.Settle(ctx)
	pg, _ := s.List(ctx, Filter{Limit: 3})
	if len(pg.Events) != 3 || pg.NextCursor == "" || pg.Events[0].Title != "event G" {
		t.Fatalf("page 1 = %+v next=%q", pg.Events, pg.NextCursor)
	}
	before, err := ParseCursor(pg.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	pg2, _ := s.List(ctx, Filter{Limit: 3, Before: before})
	if len(pg2.Events) != 3 || pg2.Events[0].Title != "event D" {
		t.Fatalf("page 2 = %+v", pg2.Events)
	}
	pg3, _ := s.List(ctx, Filter{Limit: 3, Before: mustCursor(t, pg2.NextCursor)})
	if len(pg3.Events) != 1 || pg3.NextCursor != "" {
		t.Fatalf("page 3 = %+v next=%q", pg3.Events, pg3.NextCursor)
	}
	if pg, _ = s.List(ctx, Filter{Source: SourceServer}); len(pg.Events) != 3 {
		t.Errorf("source filter = %d, want 3", len(pg.Events))
	}
	if pg, _ = s.List(ctx, Filter{Type: "job."}); len(pg.Events) != 4 {
		t.Errorf("type prefix = %d, want 4", len(pg.Events))
	}
	if pg, _ = s.List(ctx, Filter{Type: "server.down"}); len(pg.Events) != 3 {
		t.Errorf("exact type = %d, want 3", len(pg.Events))
	}
	if pg, _ = s.List(ctx, Filter{Q: "EVENT c"}); len(pg.Events) != 1 {
		t.Errorf("q = %d, want 1", len(pg.Events))
	}
	// LIKE wildcards in a search are literal text.
	if pg, _ = s.List(ctx, Filter{Q: "%"}); len(pg.Events) != 7 {
		t.Errorf("q=%% = %d, want 7 (the detail holds a percent sign)", len(pg.Events))
	}
	if pg, _ = s.List(ctx, Filter{Q: "x_y"}); len(pg.Events) != 0 {
		t.Errorf("q=x_y = %d, want 0", len(pg.Events))
	}
	if _, err := ParseCursor("abc"); err == nil {
		t.Error("a bad cursor was accepted")
	}
}

// Text with secrets must not reach the log, which every client can read.
func TestRecordRedacts(t *testing.T) {
	ctx := context.Background()
	s, _ := newService(t)
	e, _ := s.Record(ctx, Event{Type: "x", Source: SourceJob, Title: "fetch https://u:pw123@h.example/a?apikey=KEY99", //nolint:gosec // test data
		Detail: "password=hunter2 token=ABCDEF"})
	for _, bad := range []string{"pw123", "KEY99", "hunter2", "ABCDEF"} {
		if strings.Contains(e.Title+e.Detail, bad) {
			t.Errorf("%q kept in %q / %q", bad, e.Title, e.Detail)
		}
	}
}

// An unbounded log would grow for as long as Gonzo runs.
func TestPrune(t *testing.T) {
	ctx := context.Background()
	s, st := newService(t)
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	s.SetClock(func() time.Time { return now.Add(-100 * 24 * time.Hour) })
	_, _ = s.Record(ctx, Event{Type: "old", Source: SourceJob, Title: "old"})
	s.SetClock(func() time.Time { return now })
	for range 5 {
		_, _ = s.Record(ctx, Event{Type: "new", Source: SourceJob, Title: "new"})
	}
	_ = st.Settle(ctx)
	n, err := s.Prune(ctx)
	if err != nil || n != 1 {
		t.Fatalf("prune = %d, %v", n, err)
	}
	c, _ := s.Counts(ctx)
	if c.All != 5 {
		t.Fatalf("all = %d", c.All)
	}
}

func TestAuditEntriesAreMirrored(t *testing.T) {
	ctx := context.Background()
	s, st := newService(t)
	al := audit.New(st)
	al.OnAppend = s.FromAudit
	if err := al.Append(ctx, audit.Entry{Actor: "user", Action: "job.password.reveal", TargetType: "job", TargetID: "j1", Detail: "from 10.0.0.2"}); err != nil {
		t.Fatal(err)
	}
	_ = st.Settle(ctx)
	pg, _ := s.List(ctx, Filter{Source: SourceAudit})
	if len(pg.Events) != 1 || pg.Events[0].Title != "Archive password revealed" || pg.Counts.Audit != 1 {
		t.Fatalf("audit tab = %+v", pg)
	}
}

func TestObserveJobRecordsTransitionsOnce(t *testing.T) {
	ctx := context.Background()
	s, _ := newService(t)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() { _ = s.Run(ctx) }()
	s.ObserveJob(job.Job{ID: "a", Name: "Show.S01", State: job.Downloading})
	s.ObserveJob(job.Job{ID: "a", Name: "Show.S01", State: job.Completed, Category: "tv", Bytes: 3 << 30})
	s.ObserveJob(job.Job{ID: "a", Name: "Show.S01", State: job.Completed, Category: "tv", Priority: 1})
	s.ObserveJob(job.Job{ID: "b", Name: "Film", State: job.Failed, Explanation: "verify failed"})
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if c, _ := s.Counts(ctx); c.All >= 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	pg, _ := s.List(ctx, Filter{})
	if len(pg.Events) != 2 {
		t.Fatalf("events = %+v", pg.Events)
	}
	if pg.Events[0].Type != "job.failed" || pg.Events[0].Detail != "verify failed" ||
		pg.Events[1].Detail != "tv · 3.0 GB" {
		t.Fatalf("events = %+v", pg.Events)
	}
}

func TestWatcher(t *testing.T) {
	ctx := context.Background()
	s, st := newService(t)
	states := []ServerState{{ID: "s1", Name: "Alpha", QuotaBytes: 100, QuotaUsed: 50, QuotaPeriod: "p1"}}
	total := 3
	w := NewWatcher(WatchOptions{Service: s, Quota: NewQuotaAlerts(st),
		Servers:    func() []ServerState { return states },
		QueueTotal: func(context.Context) (int, error) { return total, nil }})
	w.Check(ctx)
	states[0].Down, states[0].Failures, states[0].LastError = true, 5, "482 Authentication failed"
	states[0].QuotaUsed = 92
	w.Check(ctx)
	w.Check(ctx) // nothing changed: nothing recorded
	states[0].Down = false
	states[0].QuotaUsed, states[0].QuotaPeriod = 10, "p2" // a new period
	total = 0
	w.Check(ctx)
	states[0].QuotaUsed = 95
	w.Check(ctx)
	_ = st.Settle(ctx)
	pg, _ := s.List(ctx, Filter{Limit: 50})
	var got []string
	for i := len(pg.Events) - 1; i >= 0; i-- {
		got = append(got, pg.Events[i].Type)
	}
	want := "server.down,quota.low,server.up,queue.finished,quota.low"
	if strings.Join(got, ",") != want {
		t.Fatalf("recorded %v, want %s", got, want)
	}
}

func mustCursor(t *testing.T, c string) int64 {
	t.Helper()
	n, err := ParseCursor(c)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// Fails if an entry is published or handed to a listener before the batch holding it has
// committed, if the order differs from the commit order, or if Record waits for the commit.
func TestRecordAnnouncesAfterCommit(t *testing.T) {
	ctx := context.Background()
	s, st := newService(t)
	p := &pubs{}
	s.SetPublisher(p)
	var mu sync.Mutex
	var heard []int64
	s.OnRecord(func(e Event) { mu.Lock(); heard = append(heard, e.ID); mu.Unlock() })
	in, release := make(chan struct{}), make(chan struct{})
	go func() { _ = st.TxAsync(ctx, func(*sql.Tx) error { close(in); <-release; return nil }) }()
	<-in // the writer is inside a batch
	var ids []int64
	for _, ty := range []string{"a", "b", "c"} {
		e, err := s.Record(ctx, Event{Type: ty, Source: SourceJob, Title: ty})
		if err != nil || e.ID == 0 {
			t.Fatalf("record: %+v, %v", e, err)
		}
		ids = append(ids, e.ID)
	}
	time.Sleep(60 * time.Millisecond)
	p.mu.Lock()
	early := len(p.items)
	p.mu.Unlock()
	mu.Lock()
	early += len(heard)
	mu.Unlock()
	if early != 0 {
		t.Fatalf("%d announcements before the commit", early)
	}
	close(release)
	if err := st.Settle(ctx); err != nil {
		t.Fatal(err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	mu.Lock()
	defer mu.Unlock()
	if len(p.items) != 3 || len(heard) != 3 {
		t.Fatalf("published %d, heard %d, want 3 each", len(p.items), len(heard))
	}
	for i, id := range ids {
		if p.items[i].ID != id || heard[i] != id || (i > 0 && id <= ids[i-1]) {
			t.Fatalf("ids %v, published %+v, heard %v", ids, p.items, heard)
		}
	}
	var n int
	if err := st.Read().QueryRow(`SELECT COUNT(*) FROM activity`).Scan(&n); err != nil || n != 3 {
		t.Fatalf("stored %d, %v", n, err)
	}
}

// TestActivityParamsRoundTrip: the params of an event are stored and come back in the list, and an
// audit entry with params is mirrored with them and a title that says what changed. Fails if the column
// is not written or read, or if the mirror drops the params.
func TestActivityParamsRoundTrip(t *testing.T) {
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	s := New(st)
	ctx := context.Background()
	s.FromAudit(audit.Entry{Actor: "user", Action: "source.enabled", TargetType: "nzb", TargetID: "server:1", Detail: `{"enabled":false}`, Params: map[string]any{"enabled": false}})
	if _, err := s.Record(ctx, Event{Type: "x.plain", Source: SourceJob, Title: "plain"}); err != nil {
		t.Fatal(err)
	}
	p, err := s.List(ctx, Filter{})
	if err != nil || len(p.Events) != 2 {
		t.Fatalf("list = %+v, %v", p, err)
	}
	if e := p.Events[0]; e.Params != nil {
		t.Errorf("plain event has params %v", e.Params)
	}
	e := p.Events[1]
	if e.Type != "audit.source.enabled" || e.Params["enabled"] != false || e.Title != "Source switched off" || e.TargetID != "server:1" || e.Detail != "server:1" {
		t.Errorf("mirrored entry = %+v", e)
	}
}
