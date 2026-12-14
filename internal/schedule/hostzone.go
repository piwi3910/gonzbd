package schedule

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// KeyUseHostZone is the setting that makes gonzbd follow the host's (the
// container's) time zone instead of the zone chosen in KeyTimezone. Unset or
// anything but "true" keeps the chosen zone.
const KeyUseHostZone = "timezone_use_host"

// HostZone names the zone the host (the container) runs in, the one Go
// resolves for time.Local: the TZ environment variable, else /etc/localtime.
// It is "UTC" when the zone cannot be named.
func HostZone() string {
	return hostZone(os.Getenv("TZ"), "/etc/localtime", "/etc/timezone", time.Local.String())
}

func hostZone(tz, localtime, tzfile, localName string) string {
	ok := func(n string) bool {
		if n == "" {
			return false
		}
		_, err := LoadLocation(n)
		return err == nil
	}
	if tz = strings.TrimPrefix(tz, ":"); ok(tz) {
		return tz
	}
	// /etc/localtime is normally a symlink into a zoneinfo tree.
	if p, err := os.Readlink(localtime); err == nil {
		if _, after, found := strings.Cut(p, "zoneinfo/"); found && ok(after) {
			return after
		}
	}
	if b, err := os.ReadFile(tzfile); err == nil { // #nosec G304 -- fixed system path
		if n := strings.TrimSpace(string(b)); ok(n) {
			return n
		}
	}
	if localName != "Local" && ok(localName) {
		return localName
	}
	return "UTC"
}

// UseHost reports whether the host's zone is in force.
func (r *Repo) UseHost(ctx context.Context) (bool, error) {
	var v string
	err := r.st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, KeyUseHostZone).Scan(&v)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("schedule: read host zone flag: %w", err)
	}
	return v == "true", nil
}

// SetUseHost stores the host-zone flag.
func (r *Repo) SetUseHost(ctx context.Context, on bool) error {
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
			 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			KeyUseHostZone, strconv.FormatBool(on), time.Now().UTC().Format(time.RFC3339Nano))
		return err
	})
	if err != nil {
		return fmt.Errorf("schedule: save host zone flag: %w", err)
	}
	return nil
}

// Chosen returns the zone chosen by hand (DefaultZone while none was).
func (r *Repo) Chosen(ctx context.Context) (string, error) {
	var tz string
	err := r.st.Read().QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, KeyTimezone).Scan(&tz)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("schedule: read time zone: %w", err)
	}
	if tz == "" {
		return DefaultZone(), nil
	}
	return tz, nil
}

// Explicit returns the zone in force when one was set, by choice or by the
// host flag, and false when nothing was set.
func (r *Repo) Explicit(ctx context.Context) (*time.Location, bool) {
	c, err := r.Get(ctx)
	if err != nil {
		return nil, false
	}
	if !c.UseHost {
		var n int
		if err := r.st.Read().QueryRowContext(ctx, `SELECT COUNT(*) FROM settings WHERE key = ? AND value <> ''`, KeyTimezone).Scan(&n); err != nil || n == 0 {
			return nil, false
		}
	}
	loc, err := LoadLocation(c.Timezone)
	return loc, err == nil
}
