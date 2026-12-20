package quota

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/piwi3910/gonzbd/internal/engine"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

// clock is a settable time source.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time  { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) set(t time.Time) { c.mu.Lock(); c.t = t; c.mu.Unlock() }

type fixture struct {
	t     *testing.T
	st    *store.Store
	clk   *clock
	loc   *time.Location
	tr    *Tracker
	alice int64
	bob   int64
	held  []int64
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	st, err := store.Open(ctx, filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	err = st.Tx(ctx, func(tx *sql.Tx) error {
		for _, u := range []struct {
			id   int64
			name string
		}{{2, "alice"}, {3, "bob"}} {
			if _, err := tx.ExecContext(ctx, `INSERT INTO users(id, username, password_hash, role, created_at, updated_at) VALUES (?, ?, 'h', 'user', 'c', 'u')`, u.id, u.name); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocation("Europe/Brussels")
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{t: t, st: st, loc: loc, alice: 2, bob: 3, clk: &clock{t: time.Date(2026, 12, 15, 10, 0, 0, 0, loc)}}
	f.tr = New(st, Options{
		Zone: func() *time.Location { return loc }, Now: f.clk.now,
		OnHeld: func(_ context.Context, id int64, _ Status) bool { f.held = append(f.held, id); return true },
	})
	if err := f.tr.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) set(l Limit) {
	f.t.Helper()
	if err := f.tr.Set(context.Background(), l); err != nil {
		f.t.Fatal(err)
	}
}

const mb = 1_000_000

func queued(owner int64, bytes int64) job.Job {
	return job.Job{ID: "j", State: job.Queued, OwnerID: owner, Bytes: bytes}
}

// TestUserQuotaAccounting: GONZBD-242. The bytes of a user's jobs count toward its period; another
// user's bytes do not; the count survives a restart (a new tracker on the same database) and is
// kept for each day for the statistics.
// Fails if: usage is lost at a restart, counted for the wrong user or the wrong period, or only
// the unsaved part is reported.
func TestUserQuotaAccounting(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.set(Limit{UserID: f.alice, Period: Week, Bytes: 100 * mb, Weight: 1})
	f.tr.Count(f.alice, 30*mb)
	f.tr.Count(f.bob, 7*mb) // bob has no allowance: still counted for the statistics
	s := f.tr.Status(f.alice)
	if s.Used != 30*mb || s.Remaining != 70*mb || !s.Limited || s.Exceeded {
		t.Fatalf("alice after 30 MB: %+v", s)
	}
	// Tuesday 15 December: Monday 14 is the week's first day, the 21st the next.
	if s.Start != time.Date(2026, 12, 14, 0, 0, 0, 0, f.loc) || s.ResetsAt != time.Date(2026, 12, 21, 0, 0, 0, 0, f.loc) {
		t.Errorf("week %v to %v, want Monday 14 to Monday 21 December in the server's zone", s.Start, s.ResetsAt)
	}
	if err := f.tr.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	// A day earlier in the same week counts too; a day of the week before does not.
	err := f.st.Tx(ctx, func(tx *sql.Tx) error {
		for day, n := range map[string]int64{"2026-12-14": 20 * mb, "2026-12-13": 99 * mb} {
			if _, err := tx.ExecContext(ctx, `INSERT INTO user_usage_day(owner_id, day, bytes) VALUES (?, ?, ?)`, f.alice, day, n); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	f.clk.set(time.Date(2026, 12, 15, 11, 0, 0, 0, f.loc))
	// Reload from the database, as after a restart.
	restarted := New(f.st, Options{Zone: func() *time.Location { return f.loc }, Now: f.clk.now})
	if err := f.tr.Flush(ctx); err != nil {
		t.Fatal(err)
	}
	if err := restarted.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if got := restarted.Status(f.alice).Used; got != 50*mb {
		t.Errorf("alice's week after a restart: %d, want 30 MB (Tuesday) and 20 MB (Monday) = 50 MB, not the 99 MB of the week before", got)
	}
	if err := f.tr.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.tr.Status(f.alice).Used; got != 50*mb {
		t.Errorf("alice's week after a reload: %d, want 50 MB", got)
	}
	if got := f.tr.Status(f.bob); got.Limited || got.Weight != 1 || got.Remaining != -1 {
		t.Errorf("bob has no allowance: %+v", got)
	}
	// Per day, for the statistics: bytes of every owner, bob's included.
	use, err := f.tr.Use(ctx, "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if use[f.alice] != 149*mb || use[f.bob] != 7*mb {
		t.Errorf("use per owner %v, want alice 149 MB and bob 7 MB", use)
	}
	days, err := f.tr.Days(ctx, f.alice, "2026-12-14", "2026-12-15")
	if err != nil || len(days) != 2 || days[0].Bytes != 20*mb || days[1].Bytes != 30*mb {
		t.Errorf("days %+v %v, want Monday 20 MB and Tuesday 30 MB", days, err)
	}
}

// TestUserQuotaHold: GONZBD-242. A user's job is held with a reason when the allowance is used up,
// when it would not fit what is left, and while the user has its limit of jobs downloading; a job
// larger than the whole allowance starts while some is left; an admin's lift ends the hold for
// the period; the others' jobs are never held; running jobs are refused when the allowance is
// used up; the user is told once for each period.
// Fails if: a job is held for another user's use, the reason is empty, a lift outlives the
// period, or a job too large to ever fit is held forever.
func TestUserQuotaHold(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.set(Limit{UserID: f.alice, Period: Day, Bytes: 10 * mb, MaxJobs: 1, Weight: 1})
	adm := f.tr.Admitters()
	allowance, limit := adm[0], adm[1]
	snap := &engine.AdmitSnapshot{RunningByOwner: map[int64]int{}}
	f.tr.Count(f.alice, 6*mb)

	if ok, why := allowance.Admit(queued(f.alice, 3*mb), snap); !ok {
		t.Errorf("3 MB with 4 MB left was held: %q", why)
	}
	if ok, why := allowance.Admit(queued(f.alice, 5*mb), snap); ok || why == "" {
		t.Errorf("5 MB with 4 MB left: ok %v reason %q, want held with a reason", ok, why)
	}
	if ok, _ := allowance.Admit(queued(f.alice, 50*mb), snap); !ok {
		t.Error("a job larger than the whole allowance never fits: it starts while allowance is left")
	}
	if ok, _ := allowance.Admit(queued(f.bob, 500*mb), snap); !ok {
		t.Error("bob has no allowance: his job is not held")
	}
	if ok, _ := allowance.(engine.RunningAdmitter).AdmitRunning(f.alice); !ok {
		t.Error("a running job is not stopped before the allowance is used up")
	}

	f.tr.Count(f.alice, 4*mb) // used up
	ok, why := allowance.Admit(queued(f.alice, 1), snap)
	if ok || why == "" {
		t.Fatalf("with the allowance used up: ok %v reason %q", ok, why)
	}
	if ok, _ := allowance.(engine.RunningAdmitter).AdmitRunning(f.alice); ok {
		t.Error("a running job of a user whose allowance is used up must be refused")
	}
	if !f.tr.Status(f.alice).Exceeded {
		t.Error("Status.Exceeded is false with the allowance used up")
	}

	// The user is told once for the period, however often the check runs.
	f.tr.notify(ctx)
	f.tr.notify(ctx)
	if len(f.held) != 1 || f.held[0] != f.alice {
		t.Errorf("told %v, want alice once", f.held)
	}

	// An admin lifts the hold: the rest of the period is free; the next period holds again.
	if err := f.tr.Lift(ctx, f.alice, true); err != nil {
		t.Fatal(err)
	}
	if ok, _ := allowance.Admit(queued(f.alice, 1), snap); !ok {
		t.Error("the job is still held after the lift")
	}
	if s := f.tr.Status(f.alice); !s.Lifted || s.Exceeded {
		t.Errorf("after the lift: %+v", s)
	}
	if err := f.tr.Lift(ctx, f.alice, false); err != nil {
		t.Fatal(err)
	}
	if ok, _ := allowance.Admit(queued(f.alice, 1), snap); ok {
		t.Error("the hold did not come back when the lift was taken back")
	}
	if err := f.tr.Lift(ctx, f.bob, true); !errors.Is(err, ErrNoQuota) {
		t.Errorf("lifting a user without an allowance: %v, want ErrNoQuota", err)
	}

	// Jobs at once.
	snap.RunningByOwner[f.alice] = 1
	if ok, why := limit.Admit(queued(f.alice, 1), snap); ok || why == "" {
		t.Errorf("one job running with a limit of one: ok %v reason %q", ok, why)
	}
	if ok, _ := limit.Admit(queued(f.bob, 1), snap); !ok {
		t.Error("bob has no limit of jobs")
	}
	if limit.Kind() != KindUserLimit || allowance.Kind() != KindQuota {
		t.Errorf("kinds %q %q", limit.Kind(), allowance.Kind())
	}
}

// TestUserQuotaRenewal: GONZBD-242. A new day, week or month starts at midnight of the server's
// zone with nothing used; held jobs are admitted again by themselves; a lift ends with its
// period.
// Fails if: usage carries over into the new period, a period starts at UTC midnight instead of
// the server's, or a lift keeps a user free in the next period.
func TestUserQuotaRenewal(t *testing.T) {
	ctx := context.Background()
	snap := &engine.AdmitSnapshot{RunningByOwner: map[int64]int{}}
	f := newFixture(t)
	at := func(y int, m time.Month, d, h, mi int) time.Time { return time.Date(y, m, d, h, mi, 0, 0, f.loc) }
	for _, c := range []struct {
		period Period
		// the last minute of the period and the first moment of the next one, in the server's zone
		last, next time.Time
	}{
		{Day, at(2026, 12, 15, 23, 59), at(2026, 12, 16, 0, 0)},
		{Week, at(2026, 12, 20, 23, 59), at(2026, 12, 21, 0, 0)},
		{Month, at(2026, 12, 31, 23, 59), at(2027, 1, 1, 0, 0)},
	} {
		last, next := c.last, c.next
		f = newFixture(t) // a fresh database: the days of the earlier period do not count into this one
		allowance := f.tr.Admitters()[0]
		f.clk.set(time.Date(2026, 12, 15, 9, 0, 0, 0, f.loc))
		f.set(Limit{UserID: f.alice, Period: c.period, Bytes: 10 * mb, Weight: 1})
		f.tr.Count(f.alice, 10*mb)
		if ok, _ := allowance.Admit(queued(f.alice, 1), snap); ok {
			t.Fatalf("%s: not held with the allowance used", c.period)
		}
		if err := f.tr.Lift(ctx, f.alice, true); err != nil {
			t.Fatal(err)
		}
		f.clk.set(last)
		if s := f.tr.Status(f.alice); !s.Lifted || s.Used != 10*mb {
			t.Errorf("%s: at the last moment of the period: %+v, want the lift and the use still in force", c.period, s)
		}
		f.clk.set(next)
		s := f.tr.Status(f.alice)
		if s.Used != 0 || s.Lifted || s.Exceeded || !s.Start.Equal(next) {
			t.Errorf("%s: at %v: %+v, want a new period with nothing used and no lift", c.period, next, s)
		}
		if ok, _ := allowance.Admit(queued(f.alice, 5*mb), snap); !ok {
			t.Errorf("%s: a held job is not admitted in the new period", c.period)
		}
		f.tr.Count(f.alice, 10*mb)
		if ok, _ := allowance.Admit(queued(f.alice, 1), snap); ok {
			t.Errorf("%s: the lift of the old period still frees the user", c.period)
		}
		// A new notice in the new period.
		f.held = nil
		f.tr.notify(ctx)
		if len(f.held) != 1 {
			t.Errorf("%s: told %v in the new period, want once", c.period, f.held)
		}
	}
	// The zone decides when a period starts: 23:30 UTC on 15 December is already the 16th in Brussels.
	f.set(Limit{UserID: f.alice, Period: Day, Bytes: 10 * mb, Weight: 1})
	f.clk.set(time.Date(2026, 12, 15, 23, 30, 0, 0, time.UTC))
	if s := f.tr.Status(f.alice); s.Start != time.Date(2026, 12, 16, 0, 0, 0, 0, f.loc) {
		t.Errorf("day starts %v, want 16 December 00:00 in Brussels", s.Start)
	}
}

// TestUserPriorityWeights: GONZBD-242. Each user has a priority weight, 1 to 100, 1 by default,
// that lives with the allowance, is read by the queue and goes with a restart; a user can have a
// weight and no allowance.
// Fails if: the weight is lost, out of range, or tied to having an allowance.
func TestUserPriorityWeights(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	if f.tr.Weight(f.alice) != 1 || f.tr.Weight(0) != 1 {
		t.Error("the default weight is 1")
	}
	f.set(Limit{UserID: f.alice, Period: Day, Weight: 5}) // a weight, no allowance
	f.set(Limit{UserID: f.bob, Period: Month, Bytes: mb, Weight: 100})
	if f.tr.Weight(f.alice) != 5 || f.tr.Weight(f.bob) != 100 {
		t.Errorf("weights %d, %d, want 5 and 100", f.tr.Weight(f.alice), f.tr.Weight(f.bob))
	}
	if s := f.tr.Status(f.alice); s.Limited {
		t.Error("a weight alone is not an allowance")
	}
	if ok, _ := f.tr.Admitters()[0].Admit(queued(f.alice, 1<<40), &engine.AdmitSnapshot{}); !ok {
		t.Error("a user with a weight and no allowance is never held")
	}
	for _, bad := range []Limit{
		{UserID: f.alice, Period: Day, Weight: 0}, {UserID: f.alice, Period: Day, Weight: 101},
		{UserID: f.alice, Period: "year", Weight: 1}, {UserID: f.alice, Period: Day, Weight: 1, Bytes: -1},
		{UserID: f.alice, Period: Day, Weight: 1, MaxJobs: -1},
	} {
		var ve *ValidationError
		if err := f.tr.Set(ctx, bad); !errors.As(err, &ve) {
			t.Errorf("%+v: %v, want a validation error", bad, err)
		}
	}
	if err := f.tr.Set(ctx, Limit{UserID: 99, Period: Day, Weight: 1}); !errors.Is(err, ErrNoUser) {
		t.Errorf("a user that does not exist: %v", err)
	}
	restarted := New(f.st, Options{Zone: func() *time.Location { return f.loc }, Now: f.clk.now})
	if err := restarted.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if restarted.Weight(f.alice) != 5 || restarted.Weight(f.bob) != 100 {
		t.Error("the weights did not survive a restart")
	}
	if err := f.tr.Remove(ctx, f.bob); err != nil {
		t.Fatal(err)
	}
	if f.tr.Weight(f.bob) != 1 || f.tr.Status(f.bob).Limited {
		t.Error("removing a limit gives back weight 1 and no allowance")
	}
}

// TestFlushCommitsLazily: saving the usage does not wait for the log to reach
// the disk; the next ordinary commit makes it durable, and a reader sees it at
// once. Fails if Flush uses a full-sync commit, which on a busy ZFS pool
// queues behind the data fsyncs of a running download.
func TestFlushCommitsLazily(t *testing.T) {
	f := newFixture(t)
	f.tr.Count(f.alice, 5*mb)
	total0, lazy0 := f.st.Commits()
	if err := f.tr.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
	total, lazy := f.st.Commits()
	if total-total0 != 1 || lazy-lazy0 != 1 {
		t.Fatalf("Flush made %d commits, %d of them lazy; want one, lazy", total-total0, lazy-lazy0)
	}
	var n int64
	if err := f.st.Read().QueryRow(`SELECT bytes FROM user_usage_day WHERE owner_id = ?`, f.alice).Scan(&n); err != nil || n != 5*mb {
		t.Fatalf("saved %d, err %v; want %d", n, err, 5*mb)
	}
}
