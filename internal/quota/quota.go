// Package quota is the download allowance of a user (GONZBD-242, GONZBD-ADR-20): bytes per day,
// week or month, a limit of jobs downloading at once and a priority weight for the turns of the
// queue order (GONZBD-253).
//
// Usage counts decoded bytes, like the quota of a server. The engine reports them per run at the
// checkpoint interval and when the run ends (Tracker.Count): the call only adds to a map, so
// nothing is locked or written per article. The Tracker saves the counts to user_usage_day every
// few seconds. The queue scheduler asks the Tracker, through the engine's Admitter interface,
// whether a queued job may start; everything it reads is in memory.
//
// A period starts at midnight of the server's time zone: a calendar day, a week from Monday, or a
// month. When a new period starts the usage of the user is zero, and the jobs it held start by
// themselves. An admin can lift the hold for the rest of the period.
package quota

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Period is how often an allowance renews.
type Period string

// The periods.
const (
	Day   Period = "day"
	Week  Period = "week"
	Month Period = "month"
)

// Valid reports whether p is one of the periods.
func (p Period) Valid() bool { return p == Day || p == Week || p == Month }

// MaxWeight is the largest priority weight.
const MaxWeight = 100

// Limit is what an admin sets for a user. A user without a Limit has no allowance, no limit of
// jobs and weight 1.
type Limit struct {
	UserID int64
	Period Period
	// Bytes is the allowance of one period; 0 is none.
	Bytes int64
	// MaxJobs is how many of the user's jobs download at once; 0 is no limit.
	MaxJobs int
	// Weight is the user's share of the turns, 1 to MaxWeight.
	Weight int
}

// ValidationError names the field that is wrong.
type ValidationError struct{ Field, Detail string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Detail }

// Validate checks l.
func (l Limit) Validate() error {
	switch {
	case !l.Period.Valid():
		return &ValidationError{"period", `use "day", "week" or "month"`}
	case l.Bytes < 0:
		return &ValidationError{"bytes", "an allowance cannot be negative"}
	case l.MaxJobs < 0 || l.MaxJobs > 1000:
		return &ValidationError{"max_jobs", "use 0 (no limit) to 1000"}
	case l.Weight < 1 || l.Weight > MaxWeight:
		return &ValidationError{"weight", fmt.Sprintf("use 1 to %d", MaxWeight)}
	}
	return nil
}

// Status is one user's allowance and use now.
type Status struct {
	Limit
	// Limited says an allowance is set.
	Limited bool
	// Used is the bytes counted in the current period.
	Used int64
	// Remaining is what is left of the allowance, 0 when it is used up; -1 when there is none.
	Remaining int64
	// Start and ResetsAt bound the current period.
	Start, ResetsAt time.Time
	// Lifted says an admin lifted the hold for the rest of the period.
	Lifted bool
	// Exceeded says the allowance is used up and not lifted: the user's jobs are held.
	Exceeded bool
}

// Options configure a Tracker.
type Options struct {
	// Zone is the server's time zone, read when a period is worked out; UTC when nil.
	Zone func() *time.Location
	// Now is the clock; time.Now when nil.
	Now func() time.Time
	// OnHeld is told, once for each user and period, that the user's allowance holds jobs
	// (checked every few seconds). It returns true when the user was told; false asks again
	// later (nothing of the user is held yet).
	OnHeld func(ctx context.Context, userID int64, s Status) bool
	Logger *slog.Logger
}

type entry struct {
	Limit
	lifted, notified string // the period key lifted or notified for
	key              string // the key of the period used counts
	from, to         time.Time
	used             int64
}

type usageKey struct {
	owner int64
	day   string
}

// Tracker counts usage and answers what a user may start. Create it with New and run Run.
type Tracker struct {
	st *store.Store
	o  Options

	reloadMu sync.Mutex
	mu       sync.Mutex
	limits   map[int64]*entry
	pending  map[usageKey]int64 // counted, not saved yet
	pruned   time.Time
}

// New returns a Tracker. Call Reload before use.
func New(st *store.Store, o Options) *Tracker {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Tracker{st: st, o: o, limits: map[int64]*entry{}, pending: map[usageKey]int64{}}
}

func (t *Tracker) zone() *time.Location {
	if t.o.Zone != nil {
		if z := t.o.Zone(); z != nil {
			return z
		}
	}
	return time.UTC
}

// start returns the start of the period that contains now, and the start of the next one.
func start(p Period, now time.Time) (from, to time.Time) {
	y, m, d := now.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	switch p {
	case Week:
		back := (int(day.Weekday()) + 6) % 7 // Monday is the first day
		from = day.AddDate(0, 0, -back)
		return from, from.AddDate(0, 0, 7)
	case Month:
		from = time.Date(y, m, 1, 0, 0, 0, 0, now.Location())
		return from, from.AddDate(0, 1, 0)
	}
	return day, day.AddDate(0, 0, 1)
}

// periodKey names a period for the lifted and notified marks.
func periodKey(p Period, from time.Time) string { return string(p) + ":" + from.Format("2006-01-02") }

func dayKey(now time.Time) string { return now.Format("2006-01-02") }

// roll starts the entry's new period when the old one is over: a new period has no usage yet.
func (t *Tracker) roll(e *entry, now time.Time) (from, to time.Time) {
	from, to = start(e.Period, now)
	if e.from.After(from) {
		return e.from, e.to // a clock that went back: the period that started last stays
	}
	if k := periodKey(e.Period, from); k != e.key {
		e.key, e.used = k, 0
	}
	e.from, e.to = from, to
	return from, to
}

// Count adds decoded bytes downloaded for the owner. The engine calls it at the checkpoint
// interval and when a run ends, never per article.
func (t *Tracker) Count(owner, bytes int64) {
	if bytes <= 0 {
		return
	}
	now := t.o.Now().In(t.zone())
	t.mu.Lock()
	t.pending[usageKey{owner, dayKey(now)}] += bytes
	if e := t.limits[owner]; e != nil {
		t.roll(e, now)
		e.used += bytes
	}
	t.mu.Unlock()
}

// Status returns the allowance and use of the owner now. An owner without a limit has weight 1
// and no allowance.
func (t *Tracker) Status(owner int64) Status {
	now := t.o.Now().In(t.zone())
	t.mu.Lock()
	defer t.mu.Unlock()
	e := t.limits[owner]
	if e == nil {
		return Status{Limit: Limit{UserID: owner, Period: Day, Weight: 1}, Remaining: -1}
	}
	from, to := t.roll(e, now)
	s := Status{Limit: e.Limit, Limited: e.Bytes > 0, Used: e.used, Remaining: -1, Start: from, ResetsAt: to}
	s.Lifted = e.lifted == e.key
	if s.Limited {
		s.Remaining = max(e.Bytes-e.used, 0)
		s.Exceeded = e.used >= e.Bytes && !s.Lifted
	}
	return s
}

// Weight is the owner's priority weight in the turns of the queue order, 1 when none is set.
func (t *Tracker) Weight(owner int64) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if e := t.limits[owner]; e != nil {
		return e.Weight
	}
	return 1
}

// Reload reads the limits and each limited user's usage in its current period from the database.
func (t *Tracker) Reload(ctx context.Context) error {
	t.reloadMu.Lock() // one reload at a time, so an older read never replaces a newer one
	defer t.reloadMu.Unlock()
	if err := t.Flush(ctx); err != nil {
		return err
	}
	rows, err := t.st.Read().QueryContext(ctx,
		`SELECT user_id, period, bytes, max_jobs, weight, lifted_period, notified_period FROM user_quotas`)
	if err != nil {
		return fmt.Errorf("quota: read limits: %w", err)
	}
	defer func() { _ = rows.Close() }()
	next := map[int64]*entry{}
	for rows.Next() {
		var e entry
		var p string
		if err := rows.Scan(&e.UserID, &p, &e.Bytes, &e.MaxJobs, &e.Weight, &e.lifted, &e.notified); err != nil {
			return fmt.Errorf("quota: read limits: %w", err)
		}
		e.Period = Period(p)
		next[e.UserID] = &e
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_ = rows.Close()
	now := t.o.Now().In(t.zone())
	for id, e := range next {
		from, _ := start(e.Period, now)
		e.key = periodKey(e.Period, from)
		if e.Bytes > 0 {
			if e.used, err = t.usage(ctx, id, from, now); err != nil {
				return err
			}
		}
	}
	t.mu.Lock()
	// Counts made while the usage was read are in pending, and so not in the sums: add them.
	for k, n := range t.pending {
		if e := next[k.owner]; e != nil && k.day >= e.key[len(e.Period)+1:] {
			e.used += n
		}
	}
	t.limits = next
	t.mu.Unlock()
	return nil
}

// usage sums the saved bytes of the owner from the start of the period to the day of now.
func (t *Tracker) usage(ctx context.Context, owner int64, from, now time.Time) (int64, error) {
	var n int64
	err := t.st.Read().QueryRowContext(ctx,
		`SELECT COALESCE(SUM(bytes), 0) FROM user_usage_day WHERE owner_id = ? AND day >= ? AND day <= ?`,
		owner, dayKey(from), dayKey(now)).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("quota: usage of %d: %w", owner, err)
	}
	return n, nil
}

// Flush saves the counts made since the last flush. The commit does not wait
// for the log to reach the disk (store.TxLazy): the next ordinary commit makes
// it durable, and a power failure before that loses a few seconds of counts,
// which the usage then lacks. A download's own commits are not held up by it.
func (t *Tracker) Flush(ctx context.Context) error {
	t.mu.Lock()
	batch := t.pending
	t.pending = map[usageKey]int64{}
	t.mu.Unlock()
	if len(batch) == 0 {
		return nil
	}
	err := t.st.TxLazy(ctx, func(tx *sql.Tx) error {
		for k, n := range batch {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO user_usage_day(owner_id, day, bytes) VALUES (?, ?, ?)
				 ON CONFLICT(owner_id, day) DO UPDATE SET bytes = bytes + excluded.bytes`, k.owner, k.day, n); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.mu.Lock()
		for k, n := range batch {
			t.pending[k] += n
		}
		t.mu.Unlock()
		return fmt.Errorf("quota: save usage: %w", err)
	}
	return nil
}

// Run saves the usage every few seconds, reads the limits again now and then (so a user that was
// deleted loses its limit) and tells the users whose jobs are held. It saves once more when ctx
// ends.
func (t *Tracker) Run(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			if err := t.Flush(fctx); err != nil {
				t.o.Logger.Warn("quota: final save of usage failed", "err", err)
			}
			cancel()
			return
		case <-tick.C:
		}
		if err := t.Flush(ctx); err != nil && ctx.Err() == nil {
			t.o.Logger.Warn("quota: saving usage failed", "err", err)
		}
		if n%6 == 0 {
			if err := t.Reload(ctx); err != nil && ctx.Err() == nil {
				t.o.Logger.Warn("quota: reading limits failed", "err", err)
			}
			t.prune(ctx)
		}
		t.notify(ctx)
	}
}

// prune drops usage older than two years, at most once a day.
func (t *Tracker) prune(ctx context.Context) {
	now := t.o.Now()
	if now.Sub(t.pruned) < 24*time.Hour {
		return
	}
	t.pruned = now
	cut := dayKey(now.In(t.zone()).AddDate(-2, 0, 0))
	if err := t.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM user_usage_day WHERE day < ?`, cut)
		return err
	}); err != nil && ctx.Err() == nil {
		t.o.Logger.Warn("quota: pruning usage failed", "err", err)
	}
}

// notify asks OnHeld about every user whose allowance holds jobs and who was not told in this
// period yet.
func (t *Tracker) notify(ctx context.Context) {
	if t.o.OnHeld == nil {
		return
	}
	t.mu.Lock()
	var todo []int64
	for id, e := range t.limits {
		if e.Bytes > 0 && e.notified != e.key {
			todo = append(todo, id)
		}
	}
	t.mu.Unlock()
	sort.Slice(todo, func(i, j int) bool { return todo[i] < todo[j] })
	for _, id := range todo {
		s := t.Status(id)
		if s.Lifted || !s.Limited || !t.o.OnHeld(ctx, id, s) {
			continue
		}
		key := periodKey(s.Period, s.Start)
		err := t.st.Tx(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE user_quotas SET notified_period = ? WHERE user_id = ?`, key, id)
			return err
		})
		if err != nil {
			t.o.Logger.Warn("quota: recording the notice failed", "user", id, "err", err)
			continue
		}
		t.mu.Lock()
		if e := t.limits[id]; e != nil {
			e.notified = key
		}
		t.mu.Unlock()
	}
}

// Get returns the stored limit of a user; ok is false when none is set.
func (t *Tracker) Get(owner int64) (Limit, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if e := t.limits[owner]; e != nil {
		return e.Limit, true
	}
	return Limit{}, false
}

// Set stores the limit of a user and applies it at once.
func (t *Tracker) Set(ctx context.Context, l Limit) error {
	if err := l.Validate(); err != nil {
		return err
	}
	err := t.st.Tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ?`, l.UserID).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return ErrNoUser
		}
		_, err := tx.ExecContext(ctx,
			`INSERT INTO user_quotas(user_id, period, bytes, max_jobs, weight, updated_at) VALUES (?, ?, ?, ?, ?, ?)
			 ON CONFLICT(user_id) DO UPDATE SET period = excluded.period, bytes = excluded.bytes,
			   max_jobs = excluded.max_jobs, weight = excluded.weight, updated_at = excluded.updated_at`,
			l.UserID, string(l.Period), l.Bytes, l.MaxJobs, l.Weight, t.o.Now().UTC().Format(time.RFC3339))
		return err
	})
	if err != nil {
		return err
	}
	return t.Reload(ctx)
}

// ErrNoUser is returned for a user that does not exist.
var ErrNoUser = errors.New("quota: no such user")

// Lift lifts (or, with lifted false, restores) the hold of the user's allowance for the rest of
// the current period; the next period holds again.
func (t *Tracker) Lift(ctx context.Context, owner int64, lifted bool) error {
	s := t.Status(owner)
	if !s.Limited {
		return ErrNoQuota
	}
	key := ""
	if lifted {
		key = periodKey(s.Period, s.Start)
	}
	err := t.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE user_quotas SET lifted_period = ? WHERE user_id = ?`, key, owner)
		return err
	})
	if err != nil {
		return err
	}
	return t.Reload(ctx)
}

// ErrNoQuota is returned when the user has no allowance.
var ErrNoQuota = errors.New("quota: the user has no allowance")

// Owners returns the ids of every user with a stored limit.
func (t *Tracker) Owners() []int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]int64, 0, len(t.limits))
	for id := range t.limits {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// DayUse is the bytes counted for one owner on one day.
type DayUse struct {
	Day   string `json:"day"`
	Bytes int64  `json:"bytes"`
}

// Use is the bytes counted for an owner over a range of days, saved and not yet saved.
func (t *Tracker) Use(ctx context.Context, from, to string) (map[int64]int64, error) {
	_ = t.Flush(ctx)
	rows, err := t.st.Read().QueryContext(ctx,
		`SELECT owner_id, SUM(bytes) FROM user_usage_day WHERE day >= ? AND day <= ? GROUP BY owner_id`, from, to)
	if err != nil {
		return nil, fmt.Errorf("quota: use per user: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[int64]int64{}
	for rows.Next() {
		var id, n int64
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// Days is the owner's bytes for each day of the range, oldest first, days without bytes left out.
func (t *Tracker) Days(ctx context.Context, owner int64, from, to string) ([]DayUse, error) {
	_ = t.Flush(ctx)
	rows, err := t.st.Read().QueryContext(ctx,
		`SELECT day, bytes FROM user_usage_day WHERE owner_id = ? AND day >= ? AND day <= ? ORDER BY day`, owner, from, to)
	if err != nil {
		return nil, fmt.Errorf("quota: days of %d: %w", owner, err)
	}
	defer func() { _ = rows.Close() }()
	out := []DayUse{}
	for rows.Next() {
		var d DayUse
		if err := rows.Scan(&d.Day, &d.Bytes); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Today is the date key of now in the server's zone.
func (t *Tracker) Today() string { return dayKey(t.o.Now().In(t.zone())) }

// Zone is the server's time zone the periods are counted in.
func (t *Tracker) Zone() *time.Location { return t.zone() }

// Remove deletes the limit of a user: no allowance, no limit of jobs, weight 1.
func (t *Tracker) Remove(ctx context.Context, owner int64) error {
	err := t.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM user_quotas WHERE user_id = ?`, owner)
		return err
	})
	if err != nil {
		return err
	}
	return t.Reload(ctx)
}
