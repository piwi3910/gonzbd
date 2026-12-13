// Package queuepolicy holds the Queue order card's settings (GONZBD-157):
// where new jobs go and whether jobs that finish quickly start first.
package queuepolicy

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// Placements: where a new job goes in the queue.
const (
	PlaceBottom   = "bottom"   // after every job
	PlaceTop      = "top"      // before every job
	PlacePriority = "priority" // after the jobs of its priority or higher, oldest first
	PlaceSize     = "size"     // by size, smallest first
)

// Limits of the "start small jobs first" threshold, in seconds.
const (
	MinSmallSeconds     = 5
	MaxSmallSeconds     = 3600
	DefaultSmallSeconds = 60
)

// Policy is the stored queue order.
type Policy struct {
	Placement    string `json:"placement"`
	SmallFirst   bool   `json:"small_first"`
	SmallSeconds int    `json:"small_seconds"`
}

// Default is the policy of a database that never saved one.
func Default() Policy {
	return Policy{Placement: PlacePriority, SmallSeconds: DefaultSmallSeconds}
}

// ValidationError names the offending field.
type ValidationError struct{ Field, Detail string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Detail }

// Validate checks p.
func (p Policy) Validate() error {
	switch p.Placement {
	case PlaceBottom, PlaceTop, PlacePriority, PlaceSize:
	default:
		return &ValidationError{"placement", `use "priority", "bottom", "top" or "size"`}
	}
	if p.SmallSeconds < MinSmallSeconds || p.SmallSeconds > MaxSmallSeconds {
		return &ValidationError{"small_seconds", fmt.Sprintf("use %d to %d seconds", MinSmallSeconds, MaxSmallSeconds)}
	}
	return nil
}

// Repo stores the policy.
type Repo struct{ s *store.Store }

// NewRepo returns a Repo backed by s.
func NewRepo(s *store.Store) *Repo { return &Repo{s: s} }

// Get returns the stored policy, or the default when none was saved.
func (r *Repo) Get(ctx context.Context) (Policy, error) {
	p := Default()
	var sf int
	err := r.s.Read().QueryRowContext(ctx, `SELECT placement, small_first, small_seconds FROM queue_policy WHERE id = 1`).
		Scan(&p.Placement, &sf, &p.SmallSeconds)
	if errors.Is(err, sql.ErrNoRows) {
		return Default(), nil
	}
	if err != nil {
		return Policy{}, fmt.Errorf("queuepolicy: get: %w", err)
	}
	p.SmallFirst = sf != 0
	if p.Validate() != nil {
		return Default(), nil
	}
	return p, nil
}

// Set validates and stores p.
func (r *Repo) Set(ctx context.Context, p Policy) error {
	if err := p.Validate(); err != nil {
		return err
	}
	sf := 0
	if p.SmallFirst {
		sf = 1
	}
	err := r.s.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO queue_policy(id, placement, small_first, small_seconds, updated_at) VALUES (1, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET placement = excluded.placement, small_first = excluded.small_first,
		   small_seconds = excluded.small_seconds, updated_at = excluded.updated_at`,
			p.Placement, sf, p.SmallSeconds, time.Now().UTC().Format(time.RFC3339))
		return err
	})
	if err != nil {
		return fmt.Errorf("queuepolicy: set: %w", err)
	}
	return nil
}
