package schedule

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Defaults of the worker-priority window: the hours a NAS is in use.
const (
	DefaultWorkerNice  = 15
	DefaultWorkerFrom  = "08:00"
	DefaultWorkerUntil = "23:00"
)

const (
	maxVacationDays = 366
	maxLowDiskBytes = int64(1) << 50 // a petabyte: a number that is a typo, not a threshold
	maxWorkerNice   = 19
)

// Vacation is full speed day and night until a date (GONZBD-145). It
// overrides every timed and rule-based pause and limit, while a manual pause
// still wins. When the date has passed it switches itself off.
type Vacation struct {
	Enabled bool `json:"enabled"`
	// Until is the last day of vacation mode, YYYY-MM-DD in the schedule's
	// time zone: it ends at the end of that day. Empty while it is off.
	Until string `json:"until"`
	// EndsAt is the instant it ends; read-only, set while it is on.
	EndsAt *time.Time `json:"ends_at,omitempty"`
	// Active says vacation mode is in force at this moment; read-only.
	Active bool `json:"active"`
}

// LowDisk is the free-space threshold below which no new job starts.
type LowDisk struct {
	// MinFreeBytes is checked on the incomplete and the complete folder
	// before each job starts; 0 disables the check.
	MinFreeBytes int64 `json:"min_free_bytes"`
	// Held and Reason say whether the threshold keeps jobs from starting at
	// this moment, and why; read-only.
	Held   bool   `json:"held"`
	Reason string `json:"reason,omitempty"`
}

// WorkerPriority lowers the priority of repair and extraction children that
// start inside a window of the day.
type WorkerPriority struct {
	Enabled bool `json:"enabled"`
	// Nice is the nice value (1-19) the children get inside the window.
	Nice int `json:"nice"`
	// From and Until are HH:MM in the schedule's time zone; a window whose
	// Until is at or before From runs overnight.
	From  string `json:"from"`
	Until string `json:"until"`
	// Active says the window is open at this moment; read-only.
	Active bool `json:"active"`
}

// Overrides are the three switches of the scheduler page's Overrides section.
type Overrides struct {
	Vacation       Vacation       `json:"vacation"`
	LowDisk        LowDisk        `json:"low_disk"`
	WorkerPriority WorkerPriority `json:"worker_priority"`
}

// DefaultOverrides is what a fresh install has: everything off, with the
// usual worker-priority window ready.
func DefaultOverrides() Overrides {
	return Overrides{WorkerPriority: WorkerPriority{Nice: DefaultWorkerNice, From: DefaultWorkerFrom, Until: DefaultWorkerUntil}}
}

// vacationEnd is the instant the vacation that lasts through day until
// (YYYY-MM-DD) ends: the start of the following day in loc.
func vacationEnd(until string, loc *time.Location) (time.Time, error) {
	d, err := time.ParseInLocation("2006-01-02", until, loc)
	if err != nil {
		return time.Time{}, errors.New("use a date as YYYY-MM-DD")
	}
	return time.Date(d.Year(), d.Month(), d.Day()+1, 0, 0, 0, 0, loc), nil
}

// ActiveAt reports whether vacation mode is in force at now, and when it
// ends. A malformed date reads as not active.
func (v Vacation) ActiveAt(now time.Time, loc *time.Location) (bool, time.Time) {
	if !v.Enabled {
		return false, time.Time{}
	}
	end, err := vacationEnd(v.Until, loc)
	if err != nil {
		return false, time.Time{}
	}
	return now.Before(end), end
}

// NiceAt returns the nice value repair and extraction children started at now
// get, and whether the window is open. It is a pure function of the window,
// the zone and the clock.
func (w WorkerPriority) NiceAt(now time.Time, loc *time.Location) (int, bool) {
	if !w.Enabled {
		return 0, false
	}
	from, err1 := ParseClock(w.From)
	until, err2 := ParseClock(w.Until)
	if err1 != nil || err2 != nil || from == until {
		return 0, false
	}
	m := wall(now.In(loc))
	in := m >= from && m < until
	if until < from { // overnight
		in = m >= from || m < until
	}
	if !in {
		return 0, false
	}
	return w.Nice, true
}

// Validate checks o against the zone its dates and hours are read in and
// returns it normalised: the read-only fields are cleared, a disabled
// vacation keeps no date.
func (o Overrides) Validate(now time.Time, loc *time.Location) (Overrides, error) {
	o.Vacation.EndsAt, o.Vacation.Active = nil, false
	o.LowDisk.Held, o.LowDisk.Reason = false, ""
	o.WorkerPriority.Active = false

	v := &o.Vacation
	if v.Enabled {
		end, err := vacationEnd(v.Until, loc)
		switch {
		case err != nil:
			return o, bad("vacation.until", "%s", err.Error())
		case !now.Before(end):
			return o, bad("vacation.until", "%s is in the past; pick today or a later day", v.Until)
		case end.After(now.AddDate(0, 0, maxVacationDays)):
			return o, bad("vacation.until", "vacation mode lasts at most %d days", maxVacationDays)
		}
	} else {
		v.Until = ""
	}
	if o.LowDisk.MinFreeBytes < 0 || o.LowDisk.MinFreeBytes > maxLowDiskBytes {
		return o, bad("low_disk.min_free_bytes", "use a size in bytes from 0 (off) up to %d", maxLowDiskBytes)
	}
	w := &o.WorkerPriority
	if w.Nice < 1 || w.Nice > maxWorkerNice {
		return o, bad("worker_priority.nice", "use a nice value from 1 to %d", maxWorkerNice)
	}
	from, err := ParseClock(w.From)
	if err != nil {
		return o, bad("worker_priority.from", "%s", err.Error())
	}
	until, err := ParseClock(w.Until)
	if err != nil {
		return o, bad("worker_priority.until", "%s", err.Error())
	}
	if from == until {
		return o, bad("worker_priority.until", "until must differ from from")
	}
	return o, nil
}

// Overrides reads the stored overrides; a missing row reads as the defaults.
func (r *Repo) Overrides(ctx context.Context) (Overrides, error) {
	o := DefaultOverrides()
	var vOn, nOn bool
	err := r.st.Read().QueryRowContext(ctx,
		`SELECT vacation_enabled, vacation_until, low_disk_bytes, nice_enabled, nice_value, nice_from, nice_until
		 FROM schedule_overrides WHERE id = 1`).
		Scan(&vOn, &o.Vacation.Until, &o.LowDisk.MinFreeBytes, &nOn, &o.WorkerPriority.Nice, &o.WorkerPriority.From, &o.WorkerPriority.Until)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultOverrides(), nil
	}
	if err != nil {
		return o, fmt.Errorf("schedule: read overrides: %w", err)
	}
	o.Vacation.Enabled, o.WorkerPriority.Enabled = vOn, nOn
	return o, nil
}

// SaveOverrides stores o, which must have passed Validate.
func (r *Repo) SaveOverrides(ctx context.Context, o Overrides) error {
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO schedule_overrides(id, vacation_enabled, vacation_until, low_disk_bytes, nice_enabled, nice_value, nice_from, nice_until, updated_at)
			 VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(id) DO UPDATE SET vacation_enabled = excluded.vacation_enabled, vacation_until = excluded.vacation_until,
			   low_disk_bytes = excluded.low_disk_bytes, nice_enabled = excluded.nice_enabled, nice_value = excluded.nice_value,
			   nice_from = excluded.nice_from, nice_until = excluded.nice_until, updated_at = excluded.updated_at`,
			o.Vacation.Enabled, o.Vacation.Until, o.LowDisk.MinFreeBytes, o.WorkerPriority.Enabled,
			o.WorkerPriority.Nice, o.WorkerPriority.From, o.WorkerPriority.Until, time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
	if err != nil {
		return fmt.Errorf("schedule: save overrides: %w", err)
	}
	return nil
}

// zone returns the schedule's time zone.
func (s *Scheduler) zone(ctx context.Context) *time.Location {
	c, err := s.o.Repo.Get(ctx)
	if err != nil {
		return time.UTC
	}
	loc, err := LoadLocation(c.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

// LoadOverrides reads the stored overrides into the scheduler's cache, so the
// free-space threshold and the worker-priority window are known before Run.
func (s *Scheduler) LoadOverrides(ctx context.Context) error {
	ov, err := s.o.Repo.Overrides(ctx)
	if err != nil {
		return err
	}
	loc := s.zone(ctx)
	s.mu.Lock()
	s.ov, s.loc = ov, loc
	s.mu.Unlock()
	return nil
}

// Overrides returns the stored overrides with the read-only fields filled in:
// whether vacation mode and the worker-priority window are in force now.
func (s *Scheduler) Overrides(ctx context.Context) (Overrides, error) {
	o, err := s.o.Repo.Overrides(ctx)
	if err != nil {
		return o, err
	}
	loc, now := s.zone(ctx), s.o.Clock.Now()
	if on, end := o.Vacation.ActiveAt(now, loc); o.Vacation.Enabled {
		o.Vacation.Active = on
		if !end.IsZero() {
			e := end.UTC()
			o.Vacation.EndsAt = &e
		}
	}
	_, o.WorkerPriority.Active = o.WorkerPriority.NiceAt(now, loc)
	if s.o.Floor != nil {
		o.LowDisk.MinFreeBytes = s.o.Floor.MinFreeBytes()
	}
	return o, nil
}

// SetOverrides validates and stores the overrides and has the scheduler act
// on them at once. It returns what was stored.
func (s *Scheduler) SetOverrides(ctx context.Context, o Overrides) (Overrides, error) {
	o, err := o.Validate(s.o.Clock.Now(), s.zone(ctx))
	if err != nil {
		return o, err
	}
	if s.o.Floor != nil {
		if err := s.o.Floor.SetMinFreeBytes(ctx, o.LowDisk.MinFreeBytes); err != nil {
			return o, err
		}
	}
	if err := s.o.Repo.SaveOverrides(ctx, o); err != nil {
		return o, err
	}
	s.mu.Lock()
	s.ov = o
	s.mu.Unlock()
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return s.Overrides(ctx)
}

// DiskFloor is the free space in bytes below which no new job starts; 0 when
// the check is off. It reads a cached copy and costs no I/O.
func (s *Scheduler) DiskFloor() int64 {
	if s.o.Floor != nil {
		return s.o.Floor.MinFreeBytes()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ov.LowDisk.MinFreeBytes
}

// WorkerNice returns the nice value repair and extraction children started
// now get from the worker-priority window, and whether the window is open.
func (s *Scheduler) WorkerNice() (int, bool) {
	s.mu.Lock()
	w, loc := s.ov.WorkerPriority, s.loc
	s.mu.Unlock()
	return w.NiceAt(s.o.Clock.Now(), loc)
}
