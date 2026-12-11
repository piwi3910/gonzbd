package schedule

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// KeyTimezone is the setting holding the schedule's IANA time zone.
const KeyTimezone = "timezone"

// Config is the stored schedule.
type Config struct {
	// Timezone is the IANA zone the rules' times are read in.
	Timezone string `json:"timezone"`
	Rules    []Rule `json:"rules"`
}

// DefaultZone is the zone used until one is chosen: the container's TZ
// environment variable when it names a zone, UTC otherwise.
func DefaultZone() string {
	if tz := os.Getenv("TZ"); tz != "" {
		if _, err := LoadLocation(tz); err == nil {
			return tz
		}
	}
	return "UTC"
}

// Repo persists the schedule.
type Repo struct{ st *store.Store }

// NewRepo returns a Repo on st.
func NewRepo(st *store.Store) *Repo { return &Repo{st: st} }

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Get returns the stored schedule; an unset zone reads as DefaultZone.
func (r *Repo) Get(ctx context.Context) (Config, error) {
	c := Config{Timezone: DefaultZone(), Rules: []Rule{}}
	var tz string
	err := r.st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, KeyTimezone).Scan(&tz)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return c, fmt.Errorf("schedule: read time zone: %w", err)
	}
	if tz != "" {
		c.Timezone = tz
	}
	rows, err := r.st.Read().QueryContext(ctx, `SELECT id, days, time, action, value FROM schedules ORDER BY position`)
	if err != nil {
		return c, fmt.Errorf("schedule: list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			ru   Rule
			days string
			v    sql.NullInt64
		)
		if err := rows.Scan(&ru.ID, &days, &ru.Time, &ru.Action, &v); err != nil {
			return c, fmt.Errorf("schedule: scan: %w", err)
		}
		ru.Days = strings.Split(days, ",")
		if v.Valid {
			ru.Value = &v.Int64
		}
		c.Rules = append(c.Rules, ru)
	}
	return c, rows.Err()
}

// Validate checks c and returns it normalised with rule IDs assigned.
func Validate(c Config) (Config, error) {
	if _, err := LoadLocation(c.Timezone); err != nil {
		return c, &ValidationError{Field: "timezone", Detail: err.Error()}
	}
	if c.Timezone == "" {
		c.Timezone = DefaultZone()
	}
	const maxRules = 200
	if len(c.Rules) > maxRules {
		return c, &ValidationError{Field: "rules", Detail: fmt.Sprintf("at most %d rules", maxRules)}
	}
	out := make([]Rule, 0, len(c.Rules))
	ids := map[string]bool{}
	for i, ru := range c.Rules {
		ru, err := Normalize(ru, fmt.Sprintf("rules[%d]", i))
		if err != nil {
			return c, err
		}
		if ru.ID == "" || ids[ru.ID] {
			ru.ID = newID()
		}
		ids[ru.ID] = true
		out = append(out, ru)
	}
	c.Rules = out
	return c, nil
}

// Save validates and stores c, replacing the previous schedule, and returns
// what was stored.
func (r *Repo) Save(ctx context.Context, c Config) (Config, error) {
	c, err := Validate(c)
	if err != nil {
		return c, err
	}
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			KeyTimezone, c.Timezone, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM schedules`); err != nil {
			return err
		}
		for i, ru := range c.Rules {
			var v any
			if ru.Value != nil {
				v = *ru.Value
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO schedules(id, position, days, time, action, value) VALUES (?, ?, ?, ?, ?, ?)`,
				ru.ID, i, strings.Join(ru.Days, ","), ru.Time, ru.Action, v); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return c, fmt.Errorf("schedule: save: %w", err)
	}
	return c, nil
}
