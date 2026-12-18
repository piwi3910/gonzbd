// Package unimported finds finished output that nothing picked up (GONZBD-261).
//
// A completed job that another app added through the SABnzbd API leaves its
// output folder in place until that app imports it and has the job removed.
// When the folder is still there after a configured time, the job is marked
// "Not imported", an activity entry and a notification say so once, and the
// mark clears when the folder is gone. Nothing here deletes or moves anything:
// the scan only looks at whether a path exists.
//
// Whether an app is on the other end is read from the API calls: the apps that
// import finished jobs poll the queue and the history of their own category,
// so a category an API key named within the last week has a consumer. Jobs in
// any other category (downloads added by hand) are never marked.
package unimported

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/activity"
	"github.com/piwi3910/gonzbd/internal/store"
)

// Bounds and defaults.
const (
	// DefaultAfter is how long finished output may stay before it is marked.
	DefaultAfter = 2 * time.Hour
	// MaxAfterMinutes bounds the setting: 30 days.
	MaxAfterMinutes = 30 * 24 * 60
	// ConsumerWindow is how long ago an API key may last have named a category
	// for the category to still count as having a consumer.
	ConsumerWindow = 7 * 24 * time.Hour
	// Batch bounds the folders one scan looks at in each of its two passes.
	Batch = 200
	// ScanEvery is how often the scan runs.
	ScanEvery = 10 * time.Minute
	// NotifyWithin keeps the notification for jobs that finished recently: a
	// first scan after an upgrade marks the old ones without sending a message
	// for each.
	NotifyWithin = 7 * 24 * time.Hour

	touchEvery = time.Minute
	maxTouched = 512
)

// Notes takes the activity entry (and through it the notification) of a job
// that became "Not imported". *activity.Service implements it.
type Notes interface {
	Note(ctx context.Context, e activity.Event)
}

// Options configure a Service.
type Options struct {
	Store *store.Store
	// After says how long finished output may stay; zero or less is off. Nil is off.
	After func() time.Duration
	Notes Notes
	// Resolve turns the name an API call used (an alias, any case) into the
	// category's name; false when it is no category. Nil takes the name as it is.
	Resolve func(ctx context.Context, name string) (string, bool)
	// Lstat reads a path; nil is os.Lstat (a test seam).
	Lstat func(string) (fs.FileInfo, error)
	Now   func() time.Time
}

// Service keeps the mark of jobs nobody imported and the record of which
// categories an app uses.
type Service struct {
	o Options

	mu      sync.Mutex
	touched map[string]time.Time
}

// New returns a Service.
func New(o Options) *Service {
	if o.Lstat == nil {
		o.Lstat = os.Lstat
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return &Service{o: o, touched: map[string]time.Time{}}
}

const timeFmt = "2006-01-02T15:04:05.000000000Z"

func stamp(t time.Time) string { return t.UTC().Format(timeFmt) }

// NoteCategory records that an API key named the category in a call ("" and
// "*" say nothing). It writes at most once a minute per category, so a poll
// every few seconds costs no write each time.
func (s *Service) NoteCategory(ctx context.Context, category string) {
	category = strings.TrimSpace(category)
	if category == "" || category == "*" || s.o.Store == nil {
		return
	}
	key := strings.ToLower(category)
	now := s.o.Now()
	s.mu.Lock()
	if last, ok := s.touched[key]; ok && now.Sub(last) < touchEvery {
		s.mu.Unlock()
		return
	}
	if len(s.touched) > maxTouched {
		clear(s.touched)
	}
	s.touched[key] = now
	s.mu.Unlock()
	bg := context.WithoutCancel(ctx)
	if s.o.Resolve != nil {
		name, ok := s.o.Resolve(bg, category)
		if !ok {
			return
		}
		key = strings.ToLower(name)
	}
	_ = s.o.Store.TxLazy(bg, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(bg,
			`INSERT INTO category_api_use(category, last_seen) VALUES (?, ?)
			 ON CONFLICT(category) DO UPDATE SET last_seen = excluded.last_seen`, key, stamp(now))
		return err
	})
}

// HasConsumer says whether an API key named the category within ConsumerWindow.
func (s *Service) HasConsumer(ctx context.Context, category string) (bool, error) {
	var n int
	err := s.o.Store.Read().QueryRowContext(ctx,
		`SELECT COUNT(*) FROM category_api_use WHERE category = ? AND last_seen >= ?`,
		strings.ToLower(strings.TrimSpace(category)), stamp(s.o.Now().Add(-ConsumerWindow))).Scan(&n)
	return n > 0, err
}

// Totals is how much output is marked "Not imported".
type Totals struct {
	Jobs  int   `json:"jobs"`
	Bytes int64 `json:"bytes"`
}

// Totals counts the marked jobs and adds up their sizes from the job records.
func (s *Service) Totals(ctx context.Context) (Totals, error) {
	var t Totals
	err := s.o.Store.Read().QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(SUM(j.bytes), 0) FROM job_unimported u JOIN jobs j ON j.id = u.job_id
		 WHERE u.state = 'unimported' AND j.state = 'completed'`).Scan(&t.Jobs, &t.Bytes)
	return t, err
}

// Run scans every ScanEvery until ctx is done.
func (s *Service) Run(ctx context.Context) {
	s.Scan(ctx)
	t := time.NewTicker(ScanEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.Scan(ctx)
		}
	}
}

// Scan checks the marked jobs (a folder that is gone clears its mark) and the
// completed jobs that are old enough, in bounded batches. It returns how many
// jobs it newly marked.
func (s *Service) Scan(ctx context.Context) int {
	if s.o.Store == nil {
		return 0
	}
	_ = s.recheck(ctx)
	after := time.Duration(0)
	if s.o.After != nil {
		after = s.o.After()
	}
	if after <= 0 {
		return 0
	}
	n, _ := s.mark(ctx, after)
	return n
}

// gone says whether the path is certainly not there: it does not exist while
// its parent does. A path that cannot be read for another reason, or whose
// parent is missing (an unmounted share), is not known to be gone.
func (s *Service) gone(path string) (gone, known bool) {
	_, err := s.o.Lstat(path)
	if err == nil {
		return false, true
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return false, false
	}
	if _, perr := s.o.Lstat(filepath.Dir(path)); perr != nil {
		return false, false
	}
	return true, true
}

type row struct {
	id, name, category, path string
	bytes                    int64
	finished                 time.Time
}

// recheck looks at the marked jobs, the least recently checked first.
func (s *Service) recheck(ctx context.Context) error {
	rows, err := s.o.Store.Read().QueryContext(ctx,
		`SELECT j.id, j.output_path FROM job_unimported u JOIN jobs j ON j.id = u.job_id
		 WHERE u.state = 'unimported' ORDER BY u.checked_at, j.id LIMIT ?`, Batch)
	if err != nil {
		return err
	}
	var got []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.path); err != nil {
			_ = rows.Close()
			return err
		}
		got = append(got, r)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	now := stamp(s.o.Now())
	for _, r := range got {
		state := "unimported"
		if r.path == "" {
			state = "imported"
		} else if g, known := s.gone(r.path); !known {
			continue
		} else if g {
			state = "imported"
		}
		if err := s.o.Store.TxLazy(ctx, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `UPDATE job_unimported SET state = ?, checked_at = ? WHERE job_id = ?`, state, now, r.id)
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

// mark looks at completed jobs old enough to have been imported and not looked
// at yet, newest first. Only jobs another tool added, in a category an app
// uses, whose output is a folder of their own count.
func (s *Service) mark(ctx context.Context, after time.Duration) (int, error) {
	now := s.o.Now()
	rows, err := s.o.Store.Read().QueryContext(ctx,
		`SELECT j.id, j.name, j.category, j.output_path, j.bytes, j.updated_at FROM jobs j
		 WHERE j.state = 'completed' AND j.output_path != '' AND j.output_files = '' AND j.via_api = 1
		   AND j.updated_at <= ?
		   AND j.category COLLATE NOCASE IN (SELECT category FROM category_api_use WHERE last_seen >= ?)
		   AND NOT EXISTS (SELECT 1 FROM job_unimported u WHERE u.job_id = j.id)
		 ORDER BY j.updated_at DESC, j.id LIMIT ?`,
		stamp(now.Add(-after)), stamp(now.Add(-ConsumerWindow)), Batch)
	if err != nil {
		return 0, err
	}
	var got []row
	for rows.Next() {
		var r row
		var fin string
		if err := rows.Scan(&r.id, &r.name, &r.category, &r.path, &r.bytes, &fin); err != nil {
			_ = rows.Close()
			return 0, err
		}
		r.finished, _ = time.Parse(time.RFC3339Nano, fin)
		got = append(got, r)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	marked := 0
	for _, r := range got {
		g, known := s.gone(r.path)
		if !known {
			continue
		}
		state, notify, markedAt := "imported", false, ""
		if !g {
			state, markedAt = "unimported", stamp(now)
			notify = !r.finished.IsZero() && now.Sub(r.finished) <= NotifyWithin
		}
		sent := 0
		if state == "unimported" && !notify {
			sent = 1 // marked, but too old to tell anyone about now
		}
		inserted := false
		if err := s.o.Store.TxLazy(ctx, func(tx *sql.Tx) error {
			res, err := tx.ExecContext(ctx,
				`INSERT INTO job_unimported(job_id, state, marked_at, checked_at, notified) VALUES (?, ?, ?, ?, ?)
				 ON CONFLICT(job_id) DO NOTHING`, r.id, state, markedAt, stamp(now), sent)
			if err == nil {
				n, _ := res.RowsAffected()
				inserted = n > 0
			}
			return err
		}); err != nil {
			return marked, err
		}
		if !inserted {
			continue
		}
		if state == "unimported" {
			marked++
		}
		if notify && s.o.Notes != nil {
			s.o.Notes.Note(ctx, activity.Event{
				Type: "job.not_imported", Source: activity.SourceJob, Level: activity.LevelWarn,
				Title:      r.name + " was not imported",
				Detail:     fmt.Sprintf("Category %s, %s, in %s. No app picked up this download.", r.category, activity.FormatBytes(r.bytes), r.path),
				TargetType: "job", TargetID: r.id,
			})
		}
	}
	return marked, nil
}
