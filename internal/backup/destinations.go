package backup

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/store"
)

// Upload results.
const (
	ResultOK     = "ok"
	ResultFailed = "failed"
)

// MaskedSecret is what the API shows for a stored credential, and what a
// client sends back to keep it.
const MaskedSecret = "********"

// ErrNoDestination means no destination has that id.
var ErrNoDestination = errors.New("backup: no such destination")

// Result is the outcome of the latest upload to a destination.
type Result struct {
	Status string    `json:"status,omitempty"` // ok or failed; empty before the first upload
	At     time.Time `json:"at,omitzero"`
	File   string    `json:"file,omitempty"`
	Bytes  int64     `json:"bytes,omitempty"`
	Millis int64     `json:"millis,omitempty"`
	Error  string    `json:"error,omitempty"`
}

// Destination is a place backups are copied to after they are written.
type Destination struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Enabled bool   `json:"enabled"`
	// BeforeUpgrade says the backup made before an upgrade is uploaded too.
	BeforeUpgrade bool `json:"before_upgrade"`
	// KeepCount and KeepDays are the retention: the newest KeepCount backups
	// and those newer than KeepDays days are kept, the rest of gonzbd's own
	// files there are deleted. Zero means no limit of that kind; both zero
	// keeps everything.
	KeepCount int           `json:"keep_count"`
	KeepDays  int           `json:"keep_days"`
	Config    remote.Config `json:"config"`
	// Secrets never leave the process through the API (see API's DTO).
	Secrets   remote.Secrets `json:"-"`
	CreatedAt time.Time      `json:"created_at"`
	Last      Result         `json:"last"`
}

// Destinations keeps the destinations in the database.
type Destinations struct {
	st  *store.Store
	now func() time.Time
}

// NewDestinations returns the destination repository.
func NewDestinations(st *store.Store) *Destinations {
	return &Destinations{st: st, now: time.Now}
}

const destColumns = `id, name, kind, enabled, config, secret, before_upgrade, keep_count, keep_days, created_at,
	last_status, last_at, last_file, last_bytes, last_ms, last_error`

func scanDest(sc interface{ Scan(...any) error }) (Destination, error) {
	var d Destination
	var cfg, sec, created, lastAt string
	var enabled, before int
	if err := sc.Scan(&d.ID, &d.Name, &d.Kind, &enabled, &cfg, &sec, &before, &d.KeepCount, &d.KeepDays, &created,
		&d.Last.Status, &lastAt, &d.Last.File, &d.Last.Bytes, &d.Last.Millis, &d.Last.Error); err != nil {
		return Destination{}, err
	}
	d.Enabled, d.BeforeUpgrade = enabled != 0, before != 0
	_ = json.Unmarshal([]byte(cfg), &d.Config)
	if sec != "" {
		_ = json.Unmarshal([]byte(sec), &d.Secrets)
	}
	d.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	d.Last.At, _ = time.Parse(time.RFC3339Nano, lastAt)
	return d, nil
}

// List returns every destination in the order they were added.
func (r *Destinations) List(ctx context.Context) ([]Destination, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+destColumns+` FROM backup_destinations ORDER BY position, created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("backup: listing destinations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Destination{}
	for rows.Next() {
		d, err := scanDest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// Get returns the destination id.
func (r *Destinations) Get(ctx context.Context, id string) (Destination, error) {
	d, err := scanDest(r.st.Read().QueryRowContext(ctx, `SELECT `+destColumns+` FROM backup_destinations WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Destination{}, ErrNoDestination
	}
	return d, err
}

func newDestID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "dst_" + hex.EncodeToString(b)
}

// Validate checks a destination before it is stored.
func (d *Destination) Validate() error {
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" || len(d.Name) > 80 {
		return &remote.FieldError{Field: "name", Msg: "give the destination a name of up to 80 characters"}
	}
	if d.KeepCount < 0 || d.KeepDays < 0 || d.KeepCount > 100000 || d.KeepDays > 36500 {
		return &remote.FieldError{Field: "keep_count", Msg: "retention must be a positive number, or 0 for no limit"}
	}
	return remote.Validate(d.Kind, d.Config, d.Secrets)
}

// Save stores d: a new destination when ID is empty (ID, CreatedAt are set),
// otherwise it replaces the settings of the one with that ID. The result of
// the latest upload is kept.
func (r *Destinations) Save(ctx context.Context, d *Destination) error {
	if err := d.Validate(); err != nil {
		return err
	}
	cfg, _ := json.Marshal(d.Config) //nolint:gosec // the settings are not secret; access_key is an identifier
	sec := ""
	if (d.Secrets != remote.Secrets{}) {
		b, _ := json.Marshal(d.Secrets) //nolint:gosec // stored in the secret column, blanked in backups and sealed into secrets.enc
		sec = string(b)
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		if d.ID == "" {
			d.ID = newDestID()
			d.CreatedAt = r.now().UTC()
			var pos int
			_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) + 1 FROM backup_destinations`).Scan(&pos)
			_, err := tx.ExecContext(ctx, `INSERT INTO backup_destinations(id, name, kind, enabled, config, secret, before_upgrade, keep_count, keep_days, position, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				d.ID, d.Name, d.Kind, b2i(d.Enabled), string(cfg), sec, b2i(d.BeforeUpgrade), d.KeepCount, d.KeepDays, pos, d.CreatedAt.Format(time.RFC3339Nano))
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE backup_destinations SET name = ?, kind = ?, enabled = ?, config = ?, secret = ?, before_upgrade = ?, keep_count = ?, keep_days = ? WHERE id = ?`,
			d.Name, d.Kind, b2i(d.Enabled), string(cfg), sec, b2i(d.BeforeUpgrade), d.KeepCount, d.KeepDays, d.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNoDestination
		}
		return nil
	})
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Delete removes a destination and the record of what was uploaded to it.
// What is stored there is left alone.
func (r *Destinations) Delete(ctx context.Context, id string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM backup_destinations WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNoDestination
		}
		return nil
	})
}

// SetResult records the outcome of the latest upload.
func (r *Destinations) SetResult(ctx context.Context, id string, res Result) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE backup_destinations SET last_status = ?, last_at = ?, last_file = ?, last_bytes = ?, last_ms = ?, last_error = ? WHERE id = ?`,
			res.Status, res.At.UTC().Format(time.RFC3339Nano), res.File, res.Bytes, res.Millis, res.Error, id)
		return err
	})
}

// uploaded returns the names already copied to destination id.
func (r *Destinations) uploaded(ctx context.Context, id string) (map[string]bool, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT name FROM backup_uploads WHERE destination_id = ?`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out[n] = true
	}
	return out, rows.Err()
}

func (r *Destinations) markUploaded(ctx context.Context, id, name string, bytes int64) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO backup_uploads(destination_id, name, uploaded_at, bytes) VALUES (?, ?, ?, ?)
			ON CONFLICT(destination_id, name) DO UPDATE SET uploaded_at = excluded.uploaded_at, bytes = excluded.bytes`,
			id, name, r.now().UTC().Format(time.RFC3339Nano), bytes)
		return err
	})
}
