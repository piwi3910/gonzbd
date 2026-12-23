package schedule

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/store"
)

// KeyTimezone is the setting holding the schedule's IANA time zone.
const KeyTimezone = "timezone"

// KeyPaused is the setting that switches the whole schedule off.
const KeyPaused = "schedule_paused"

// KeyApplied is the setting remembering, per dimension, the rule the
// scheduler last applied, so a restart knows which rule ended while it was
// down.
const KeyApplied = "schedule_applied"

// Config is the stored schedule.
type Config struct {
	// Timezone is the IANA zone the rules' times are read in.
	Timezone string `json:"timezone"`
	// UseHost says the host's zone is in force: Timezone then holds it, not
	// the zone chosen by hand. It is read-only here; Save ignores it and
	// Repo.SetUseHost changes it.
	UseHost bool `json:"use_host"`
	// Paused switches the whole schedule off: no rule applies, the rules stay.
	Paused bool   `json:"paused"`
	Rules  []Rule `json:"rules"`
}

// inForce returns the rules that can apply: none while the schedule is paused.
// The result has the same length and order, so indexes stay valid.
func (c Config) inForce() []Rule {
	if !c.Paused {
		return c.Rules
	}
	off := false
	out := make([]Rule, len(c.Rules))
	for i, r := range c.Rules {
		r.Enabled = &off
		out[i] = r
	}
	return out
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
	var paused string
	if err := r.st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, KeyPaused).Scan(&paused); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return c, fmt.Errorf("schedule: read paused: %w", err)
	}
	c.Paused = paused == "true"
	if c.UseHost, err = r.UseHost(ctx); err != nil {
		return c, err
	}
	if c.UseHost {
		c.Timezone = HostZone()
	}
	rows, err := r.st.Read().QueryContext(ctx, `SELECT id, name, days, time, until_time, action, value, categories, ignore_force, enabled, servers, percent, target
		 FROM schedules ORDER BY position`)
	if err != nil {
		return c, fmt.Errorf("schedule: list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			ru              Rule
			days, cats, srv string
			v, pc           sql.NullInt64
			ig, on          bool
		)
		if err := rows.Scan(&ru.ID, &ru.Name, &days, &ru.Time, &ru.Until, &ru.Action, &v, &cats, &ig, &on, &srv, &pc, &ru.Target); err != nil {
			return c, fmt.Errorf("schedule: scan: %w", err)
		}
		ru.Days = strings.Split(days, ",")
		if v.Valid {
			ru.Value = &v.Int64
		}
		if err := json.Unmarshal([]byte(cats), &ru.Categories); err != nil {
			return c, fmt.Errorf("schedule: rule %s categories: %w", ru.ID, err)
		}
		if err := json.Unmarshal([]byte(srv), &ru.Servers); err != nil {
			return c, fmt.Errorf("schedule: rule %s servers: %w", ru.ID, err)
		}
		if pc.Valid {
			p := int(pc.Int64)
			ru.Percent = &p
		}
		ru.IgnoreForce, ru.Enabled = &ig, &on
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
	useHost, err := r.UseHost(ctx)
	if err != nil {
		return c, err
	}
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		// While the host's zone is in force, a client handing the resolved
		// zone back must not overwrite the zone chosen by hand.
		if !useHost || c.Timezone != HostZone() {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
				 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
				KeyTimezone, c.Timezone, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			KeyPaused, strconv.FormatBool(c.Paused), time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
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
			cats, _ := json.Marshal(append([]string{}, ru.Categories...))
			srv, _ := json.Marshal(append([]string{}, ru.Servers...))
			var pc any
			if ru.Percent != nil {
				pc = *ru.Percent
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO schedules(id, position, name, days, time, until_time, action, value, categories, ignore_force, enabled, servers, percent, target)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				ru.ID, i, ru.Name, strings.Join(ru.Days, ","), ru.Time, ru.Until, ru.Action, v,
				string(cats), ru.ForcedIgnore(), ru.IsEnabled(), string(srv), pc, ru.Target); err != nil {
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

// Applied returns, per dimension, the ID of the rule the scheduler last applied.
func (r *Repo) Applied(ctx context.Context) (map[string]string, error) {
	out := map[string]string{}
	var v string
	err := r.st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, KeyApplied).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("schedule: read applied rules: %w", err)
	}
	if err := json.Unmarshal([]byte(v), &out); err != nil {
		return map[string]string{}, nil // unreadable: treat as nothing applied
	}
	return out, nil
}

// SetApplied remembers the rule applied per dimension.
func (r *Repo) SetApplied(ctx context.Context, m map[string]string) error {
	b, _ := json.Marshal(m)
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			KeyApplied, string(b), time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
	if err != nil {
		return fmt.Errorf("schedule: save applied rules: %w", err)
	}
	return nil
}
