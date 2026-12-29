package plugins

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/piwi3910/gonzo/internal/store"
)

// KV bounds, per plugin.
const (
	MaxKVKeys       = 256
	MaxKVKeyBytes   = 128
	MaxKVValueBytes = 64 << 10
	MaxKVTotalBytes = 1 << 20
)

// KeyPrefix starts the API key of a plugin, so a leaked one is recognisable and
// a secret scanner can look for it.
const KeyPrefix = "gzp_"

var errKVFull = herr(CodeLimit, "the plugin's storage is full: at most %d keys and %d bytes in all", MaxKVKeys, MaxKVTotalBytes)

// State is what is kept about a plugin between runs.
type State struct {
	Enabled        bool
	DisabledReason string
	Failures       int
	LastError      string
	LastCallAt     time.Time
	// NetworkRevoked says an admin took the http capability away: the host call http.fetch is
	// refused until it is granted again (GONZBD-342).
	NetworkRevoked bool
}

// repo reads and writes the plugin tables. Only the main process writes.
type repo struct{ st *store.Store }

func ts(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func (r repo) state(ctx context.Context, id string) (State, bool, error) {
	var s State
	var en, rev int
	var at string
	err := r.st.Read().QueryRowContext(ctx,
		`SELECT enabled, disabled_reason, failures, last_error, last_call_at, network_revoked FROM plugins WHERE id = ?`, id).
		Scan(&en, &s.DisabledReason, &s.Failures, &s.LastError, &at, &rev)
	if errors.Is(err, sql.ErrNoRows) {
		return State{}, false, nil
	}
	if err != nil {
		return State{}, false, err
	}
	s.Enabled, s.NetworkRevoked = en == 1, rev == 1
	s.LastCallAt, _ = time.Parse(time.RFC3339Nano, at)
	return s, true, nil
}

func (r repo) save(ctx context.Context, id string, s State) error {
	en := 0
	if s.Enabled {
		en = 1
	}
	at := ""
	if !s.LastCallAt.IsZero() {
		at = ts(s.LastCallAt)
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO plugins(id, enabled, disabled_reason, failures, last_error, last_call_at, updated_at)
VALUES (?,?,?,?,?,?,?)
ON CONFLICT(id) DO UPDATE SET enabled = excluded.enabled, disabled_reason = excluded.disabled_reason, failures = excluded.failures,
 last_error = excluded.last_error, last_call_at = excluded.last_call_at, updated_at = excluded.updated_at`,
			id, en, s.DisabledReason, s.Failures, s.LastError, at, ts(time.Now()))
		return err
	})
}

// setNetworkRevoked stores the network grant of a plugin on its own, so a state save from a hook
// run never puts an old value back.
func (r repo) setNetworkRevoked(ctx context.Context, id string, revoked bool) error {
	v := 0
	if revoked {
		v = 1
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO plugins(id, network_revoked, updated_at) VALUES (?,?,?)
ON CONFLICT(id) DO UPDATE SET network_revoked = excluded.network_revoked, updated_at = excluded.updated_at`, id, v, ts(time.Now()))
		return err
	})
}

// claimJobAdded records that the job.added hook runs for the job and reports
// whether this is the first time ever: false means it already ran, in this
// process or an earlier one.
func (r repo) claimJobAdded(ctx context.Context, jobID string) (bool, error) {
	first := false
	err := r.st.TxGroup(ctx, func(tx *sql.Tx) error {
		ctx := context.WithoutCancel(ctx) // runs on the store's writer: a cancelled statement would roll the whole batch back
		res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO plugin_job_added(job_id, at) VALUES (?, ?)`, jobID, ts(time.Now()))
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		first = n == 1
		return err
	})
	return first, err
}

// claimJobAddedLazy records the claim for a job whose hook has nobody to run
// for, so nothing is dispatched and nobody needs the answer: the row rides the
// next batch. Losing it to a crash within the batch interval only means the
// hook may run once more for the job, if a plugin subscribes meanwhile.
func (r repo) claimJobAddedLazy(ctx context.Context, jobID string) error {
	return r.st.TxAsync(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(context.WithoutCancel(ctx), `INSERT OR IGNORE INTO plugin_job_added(job_id, at) VALUES (?, ?)`, jobID, ts(time.Now()))
		return err
	})
}

// pruneJobAdded forgets the jobs that no longer exist.
func (r repo) pruneJobAdded(ctx context.Context) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM plugin_job_added WHERE job_id NOT IN (SELECT id FROM jobs)`)
		return err
	})
}

// kv operations. A value is text; a plugin stores JSON in it when it wants
// structure.

func (r repo) kvGet(ctx context.Context, id, key string) (string, bool, error) {
	var v string
	err := r.st.Read().QueryRowContext(ctx, `SELECT value FROM plugin_kv WHERE plugin_id = ? AND key = ?`, id, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return v, err == nil, err
}

func (r repo) kvSet(ctx context.Context, id, key, value string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		var n, size int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(length(key) + length(value)), 0) FROM plugin_kv WHERE plugin_id = ? AND key <> ?`, id, key).
			Scan(&n, &size); err != nil {
			return err
		}
		if n+1 > MaxKVKeys || size+len(key)+len(value) > MaxKVTotalBytes {
			return errKVFull
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO plugin_kv(plugin_id, key, value, updated_at) VALUES (?,?,?,?)
ON CONFLICT(plugin_id, key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, id, key, value, ts(time.Now()))
		return err
	})
}

func (r repo) kvDelete(ctx context.Context, id, key string) (bool, error) {
	var gone bool
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM plugin_kv WHERE plugin_id = ? AND key = ?`, id, key)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		gone = n > 0
		return nil
	})
	return gone, err
}

func (r repo) kvList(ctx context.Context, id, prefix string) ([]string, error) {
	rows, err := r.st.Read().QueryContext(ctx,
		`SELECT key FROM plugin_kv WHERE plugin_id = ? AND substr(key, 1, ?) = ? ORDER BY key LIMIT ?`, id, len(prefix), prefix, MaxKVKeys)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// Credentials are what a remote plugin is given: shown once.
type Credentials struct {
	// APIKey is the key it calls /api/v1 with ("Authorization: Bearer <key>").
	APIKey string `json:"api_key"`
	// SigningSecret verifies the signature of the events it receives.
	SigningSecret string `json:"signing_secret"`
	// KeyPrefix is the part of the key that is safe to show.
	KeyPrefix string `json:"key_prefix"`
}

// KeyInfo describes the stored credentials without their secrets.
type KeyInfo struct {
	Prefix     string    `json:"prefix"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at,omitzero"`
}

func hashKey(k string) string {
	h := sha256.Sum256([]byte(k))
	return hex.EncodeToString(h[:])
}

func newSecret(prefix string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + base64.RawURLEncoding.EncodeToString(b), nil
}

// rotate makes new credentials for id, replacing any.
func (r repo) rotate(ctx context.Context, id string) (Credentials, error) {
	key, err := newSecret(KeyPrefix)
	if err != nil {
		return Credentials{}, err
	}
	sig, err := newSecret("")
	if err != nil {
		return Credentials{}, err
	}
	c := Credentials{APIKey: key, SigningSecret: sig, KeyPrefix: key[:len(KeyPrefix)+4]}
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO plugin_keys(plugin_id, key_hash, prefix, signing_secret, created_at) VALUES (?,?,?,?,?)
ON CONFLICT(plugin_id) DO UPDATE SET key_hash = excluded.key_hash, prefix = excluded.prefix, signing_secret = excluded.signing_secret,
 created_at = excluded.created_at, last_used_at = ''`, id, hashKey(key), c.KeyPrefix, sig, ts(time.Now()))
		return err
	})
	return c, err
}

func (r repo) revokeKey(ctx context.Context, id string) (bool, error) {
	var gone bool
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM plugin_keys WHERE plugin_id = ?`, id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		gone = n > 0
		return nil
	})
	return gone, err
}

func (r repo) keyInfo(ctx context.Context, id string) (KeyInfo, bool, error) {
	var k KeyInfo
	var created, used string
	err := r.st.Read().QueryRowContext(ctx, `SELECT prefix, created_at, last_used_at FROM plugin_keys WHERE plugin_id = ?`, id).Scan(&k.Prefix, &created, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return KeyInfo{}, false, nil
	}
	if err != nil {
		return KeyInfo{}, false, err
	}
	k.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	k.LastUsedAt, _ = time.Parse(time.RFC3339Nano, used)
	return k, true, nil
}

func (r repo) signingSecret(ctx context.Context, id string) (string, bool, error) {
	var s string
	err := r.st.Read().QueryRowContext(ctx, `SELECT signing_secret FROM plugin_keys WHERE plugin_id = ?`, id).Scan(&s)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return s, err == nil, err
}

func (r repo) byKeyHash(ctx context.Context, key string) (string, error) {
	var id string
	err := r.st.Read().QueryRowContext(ctx, `SELECT plugin_id FROM plugin_keys WHERE key_hash = ?`, hashKey(key)).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return id, err
}

func (r repo) touchKey(ctx context.Context, id string) {
	_ = r.st.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE plugin_keys SET last_used_at = ? WHERE plugin_id = ?`, ts(time.Now()), id)
		return err
	})
}

// MaxRecentKeys is how many keys of one dotted prefix a reply's "store" keeps:
// a plugin that records something for each job, such as "tags.<job id>", must not fill
// its storage, so a write that finds the prefix full drops the oldest keys of it.
const MaxRecentKeys = 200

// kvSetRecent is kvSet for the keys a reply stores: it first removes the oldest keys
// of the same prefix (up to and including the first dot) so that at most MaxRecentKeys
// remain, the new one included. The caller has checked that the key has a prefix.
func (r repo) kvSetRecent(ctx context.Context, id, key, value string) error {
	prefix := key[:strings.Index(key, ".")+1]
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		var same int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM plugin_kv WHERE plugin_id = ? AND substr(key, 1, ?) = ? AND key <> ?`,
			id, len(prefix), prefix, key).Scan(&same); err != nil {
			return err
		}
		if drop := same - (MaxRecentKeys - 1); drop > 0 {
			if _, err := tx.ExecContext(ctx, `DELETE FROM plugin_kv WHERE plugin_id = ? AND key IN (
SELECT key FROM plugin_kv WHERE plugin_id = ? AND substr(key, 1, ?) = ? AND key <> ? ORDER BY updated_at, key LIMIT ?)`,
				id, id, len(prefix), prefix, key, drop); err != nil {
				return err
			}
		}
		var n, size int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(length(key) + length(value)), 0) FROM plugin_kv WHERE plugin_id = ? AND key <> ?`, id, key).
			Scan(&n, &size); err != nil {
			return err
		}
		if n+1 > MaxKVKeys || size+len(key)+len(value) > MaxKVTotalBytes {
			return errKVFull
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO plugin_kv(plugin_id, key, value, updated_at) VALUES (?,?,?,?)
ON CONFLICT(plugin_id, key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, id, key, value, ts(time.Now()))
		return err
	})
}
