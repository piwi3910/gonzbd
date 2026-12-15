package apikeys

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Per-client API keys (GONZBD-138, GONZBD-ADR-13): one key per app with a
// scope, stored only as the SHA-256 of the key (which has 128 bits of
// randomness, so a plain hash is enough). The key is shown once, when it is
// created or rotated. The two SABnzbd keys stay as they are: main acts as a
// full key and the NZB key as an add-only key.

// Client key scopes.
const (
	ScopeFull     Scope = "full"          // everything the SABnzbd API offers
	ScopeAddOnly  Scope = "add_only"      // add jobs and read
	ScopeReadOnly Scope = "read_only"     // read
	ScopeOwnJobs  Scope = "own_jobs_only" // add jobs, read and manage the jobs this key added
	// ScopeMetrics reads /metrics and nothing else (GONZBD-150): a key for a
	// Prometheus scraper that must not be able to use the SABnzbd API.
	ScopeMetrics Scope = "metrics"
	// ScopeMCP reads through the MCP endpoint (GONZBD-209) and nothing else:
	// the native API and the SABnzbd API refuse it.
	ScopeMCP Scope = "mcp"
	// ScopeStream reads the stream endpoints of the native API and nothing else
	// (GONZBD-205): a key for a player or a script that plays a job's media.
	ScopeStream Scope = "stream"
	// ScopeWidget reads GET /api/v1/widget and the SABnzbd API's read modes a
	// dashboard widget uses (GONZBD-208), and nothing else.
	ScopeWidget Scope = "widget"
)

// ValidClientScope reports whether sc can be given to a client key.
func ValidClientScope(sc Scope) bool {
	switch sc {
	case ScopeFull, ScopeAddOnly, ScopeReadOnly, ScopeOwnJobs, ScopeMetrics, ScopeMCP, ScopeStream, ScopeWidget:
		return true
	}
	return false
}

// ValidOwnedScope reports whether sc can be given to a key a user owns (GONZBD-241): the scopes
// that act on jobs only. The full key (the SABnzbd API's configuration modes) and the metrics key
// are not the user's to have; a user's key is limited to the jobs it owns whatever its scope.
func ValidOwnedScope(sc Scope) bool {
	switch sc {
	case ScopeAddOnly, ScopeReadOnly, ScopeOwnJobs, ScopeMCP, ScopeStream, ScopeWidget:
		return true
	}
	return false
}

// Principal is who a key identifies: its scope and, for a client key, its id.
// The two SABnzbd keys have no id. OwnerID is the user a client key belongs to
// (GONZBD-241); 0 for a key that is global: the two SABnzbd keys and the keys an
// admin made for itself.
type Principal struct {
	Scope   Scope
	KeyID   string
	OwnerID int64
}

// ClientKey describes a client key without its secret.
type ClientKey struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Scope      Scope      `json:"scope"`
	Prefix     string     `json:"prefix"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"`
	LastClient string     `json:"lastClient"`
	Enabled    bool       `json:"enabled"`
	// OwnerID is the user the key belongs to, 0 for a global key (GONZBD-241). The jobs the
	// key adds belong to that user, and the key sees and changes only those jobs.
	OwnerID int64 `json:"ownerId"`
	// Owner is the username of OwnerID; empty for a global key.
	Owner string `json:"owner"`
}

// Errors of client key management.
var (
	ErrNoKey      = errors.New("apikeys: no such key")
	ErrNameInUse  = errors.New("apikeys: another key already has that name")
	ErrBadName    = errors.New("apikeys: a key needs a name of 1 to 64 characters")
	ErrBadScope   = errors.New("apikeys: scope must be full, add_only, read_only, own_jobs_only, metrics, mcp, stream or widget")
	errKeyEntropy = errors.New("apikeys: no randomness")
)

const (
	maxClientKeys = 200
	touchEvery    = time.Minute
	timeFormat    = time.RFC3339Nano
)

// clientState throttles last-used writes: a client polling every second must
// not write every second.
type clientState struct {
	mu      sync.Mutex
	touched map[string]time.Time
}

var touches = &clientState{touched: map[string]time.Time{}}

func hashKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func slug(name string) string {
	var b strings.Builder
	for _, c := range strings.ToLower(name) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			b.WriteRune(c)
		}
		if b.Len() >= 12 {
			break
		}
	}
	if b.Len() == 0 {
		return "key"
	}
	return b.String()
}

// newClientKey returns a key like "sonarr-<32 hex>" and its display prefix
// ("sonarr-4f1c"). The name only shapes the prefix; it adds no secrecy.
func newClientKey(name string) (key, prefix string, err error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", "", errKeyEntropy
	}
	secret := hex.EncodeToString(b[:])
	key = slug(name) + "-" + secret
	return key, slug(name) + "-" + secret[:4], nil
}

func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 64 {
		return "", ErrBadName
	}
	for _, c := range name {
		if c < ' ' || c == 0x7f {
			return "", ErrBadName
		}
	}
	return name, nil
}

const clientCols = `id, name, scope, prefix, created_at, last_used_at, last_client, enabled, COALESCE(owner_id, 0),
	COALESCE((SELECT username FROM users WHERE users.id = client_keys.owner_id), '')`

func scanClient(row interface{ Scan(...any) error }) (ClientKey, error) {
	var k ClientKey
	var scope, created, used string
	var enabled int
	if err := row.Scan(&k.ID, &k.Name, &scope, &k.Prefix, &created, &used, &k.LastClient, &enabled, &k.OwnerID, &k.Owner); err != nil {
		return k, err
	}
	k.Scope, k.Enabled = Scope(scope), enabled == 1
	k.CreatedAt, _ = time.Parse(timeFormat, created)
	if t, err := time.Parse(timeFormat, used); err == nil {
		k.LastUsedAt = &t
	}
	return k, nil
}

// ListClients returns the active (not revoked) client keys, oldest first.
func (r *Repo) ListClients(ctx context.Context) ([]ClientKey, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT `+clientCols+` FROM client_keys WHERE revoked_at = '' ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []ClientKey{}
	for rows.Next() {
		k, err := scanClient(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// GetClient returns one active client key.
func (r *Repo) GetClient(ctx context.Context, id string) (ClientKey, error) {
	k, err := scanClient(r.st.Read().QueryRowContext(ctx, `SELECT `+clientCols+` FROM client_keys WHERE id = ? AND revoked_at = ''`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return k, ErrNoKey
	}
	return k, err
}

// CreateClient makes a key for a client and returns it with the secret, which
// is not stored and cannot be shown again.
func (r *Repo) CreateClient(ctx context.Context, name string, scope Scope) (ClientKey, string, error) {
	return r.CreateClientFor(ctx, name, scope, 0)
}

// ErrBadOwner is returned for a key given to a user that does not exist or whose role cannot own one, or with a scope a user's key cannot have.
var ErrBadOwner = errors.New("apikeys: the owner must be a user with the user role, and its key's scope one that acts on jobs: add_only, read_only, own_jobs_only, mcp, stream or widget")

// CreateClientFor is CreateClient for a key a user owns (ownerID above 0; GONZBD-241).
func (r *Repo) CreateClientFor(ctx context.Context, name string, scope Scope, ownerID int64) (ClientKey, string, error) {
	name, err := checkName(name)
	if err != nil {
		return ClientKey{}, "", err
	}
	if !ValidClientScope(scope) {
		return ClientKey{}, "", ErrBadScope
	}
	if ownerID != 0 && !ValidOwnedScope(scope) {
		return ClientKey{}, "", ErrBadOwner
	}
	key, prefix, err := newClientKey(name)
	if err != nil {
		return ClientKey{}, "", err
	}
	idb := make([]byte, 8)
	if _, err := rand.Read(idb); err != nil {
		return ClientKey{}, "", errKeyEntropy
	}
	id := hex.EncodeToString(idb)
	now := time.Now().UTC().Format(timeFormat)
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM client_keys WHERE revoked_at = ''`).Scan(&n); err != nil {
			return err
		}
		if n >= maxClientKeys {
			return fmt.Errorf("apikeys: at most %d keys: revoke one first", maxClientKeys)
		}
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM client_keys WHERE revoked_at = '' AND name = ? COLLATE NOCASE`, name).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return ErrNameInUse
		}
		var owner any
		if ownerID != 0 {
			var role string
			if err := tx.QueryRowContext(ctx, `SELECT role FROM users WHERE id = ?`, ownerID).Scan(&role); err != nil || role != "user" {
				return ErrBadOwner
			}
			owner = ownerID
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO client_keys(id, name, scope, key_hash, prefix, created_at, owner_id) VALUES(?,?,?,?,?,?,?)`,
			id, name, string(scope), hashKey(key), prefix, now, owner)
		return err
	})
	if err != nil {
		return ClientKey{}, "", err
	}
	k, err := r.GetClient(ctx, id)
	return k, key, err
}

// RotateClient replaces the secret of a key; the old one stops working at
// once. Name, scope and the jobs the key added are kept.
func (r *Repo) RotateClient(ctx context.Context, id string) (ClientKey, string, error) {
	cur, err := r.GetClient(ctx, id)
	if err != nil {
		return ClientKey{}, "", err
	}
	key, prefix, err := newClientKey(cur.Name)
	if err != nil {
		return ClientKey{}, "", err
	}
	err = r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE client_keys SET key_hash = ?, prefix = ?, last_used_at = '', last_client = '' WHERE id = ? AND revoked_at = ''`,
			hashKey(key), prefix, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNoKey
		}
		return nil
	})
	if err != nil {
		return ClientKey{}, "", err
	}
	k, err := r.GetClient(ctx, id)
	return k, key, err
}

// RevokeClient ends a key for good. Its row stays, marked revoked, so the
// jobs it added keep their owner.
func (r *Repo) RevokeClient(ctx context.Context, id string) error {
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE client_keys SET revoked_at = ?, enabled = 0 WHERE id = ? AND revoked_at = ''`,
			time.Now().UTC().Format(timeFormat), id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNoKey
		}
		return nil
	})
}

// UpdateClient renames a key or switches it on or off.
func (r *Repo) UpdateClient(ctx context.Context, id string, name *string, enabled *bool) (ClientKey, error) {
	if name != nil {
		n, err := checkName(*name)
		if err != nil {
			return ClientKey{}, err
		}
		name = &n
	}
	err := r.st.Tx(ctx, func(tx *sql.Tx) error {
		var cur string
		if err := tx.QueryRowContext(ctx, `SELECT name FROM client_keys WHERE id = ? AND revoked_at = ''`, id).Scan(&cur); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNoKey
			}
			return err
		}
		if name != nil {
			var n int
			if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM client_keys WHERE revoked_at = '' AND id <> ? AND name = ? COLLATE NOCASE`, id, *name).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				return ErrNameInUse
			}
			if _, err := tx.ExecContext(ctx, `UPDATE client_keys SET name = ? WHERE id = ?`, *name, id); err != nil {
				return err
			}
		}
		if enabled != nil {
			v := 0
			if *enabled {
				v = 1
			}
			if _, err := tx.ExecContext(ctx, `UPDATE client_keys SET enabled = ? WHERE id = ?`, v, id); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return ClientKey{}, err
	}
	return r.GetClient(ctx, id)
}

// Identify says who key belongs to: one of the two SABnzbd keys, an enabled
// client key, or nobody (the zero Principal). Comparisons of the SABnzbd keys
// are constant-time; client keys are looked up by their hash.
func (r *Repo) Identify(ctx context.Context, key string) (Principal, error) {
	if key == "" {
		return Principal{}, nil
	}
	sc, err := r.Check(ctx, key)
	if err != nil {
		return Principal{}, err
	}
	if sc != ScopeNone {
		return Principal{Scope: sc}, nil
	}
	var id, scope string
	var ownerID int64
	err = r.st.Read().QueryRowContext(ctx, `SELECT id, scope, COALESCE(owner_id, 0) FROM client_keys WHERE key_hash = ? AND enabled = 1 AND revoked_at = ''`, hashKey(key)).Scan(&id, &scope, &ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return Principal{}, nil
	}
	if err != nil {
		return Principal{}, err
	}
	return Principal{Scope: Scope(scope), KeyID: id, OwnerID: ownerID}, nil
}

// Touch records that a client key was used by the named client ("Sonarr
// 4.0.11", "" when unknown). It writes at most once a minute per key.
func (r *Repo) Touch(ctx context.Context, id, client string) {
	now := time.Now()
	touches.mu.Lock()
	if last, ok := touches.touched[id]; ok && now.Sub(last) < touchEvery {
		touches.mu.Unlock()
		return
	}
	if len(touches.touched) > 4*maxClientKeys {
		clear(touches.touched)
	}
	touches.touched[id] = now
	touches.mu.Unlock()
	bg := context.WithoutCancel(ctx)
	_ = r.st.Tx(bg, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(bg, `UPDATE client_keys SET last_used_at = ?, last_client = ? WHERE id = ?`,
			now.UTC().Format(timeFormat), client, id)
		return err
	})
}

// RecordJobs notes that the client key added the jobs. A job that already has
// an owner keeps it: a key cannot take over another key's job.
func (r *Repo) RecordJobs(ctx context.Context, keyID string, jobIDs []string) error {
	if keyID == "" || len(jobIDs) == 0 {
		return nil
	}
	return r.st.Tx(ctx, func(tx *sql.Tx) error {
		for _, id := range jobIDs {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO job_key(job_id, key_id) SELECT ?, ? WHERE EXISTS (SELECT 1 FROM jobs WHERE id = ?)
				 ON CONFLICT(job_id) DO NOTHING`, id, keyID, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// Owned returns the ids of the jobs the client key added.
func (r *Repo) Owned(ctx context.Context, keyID string) (map[string]bool, error) {
	rows, err := r.st.Read().QueryContext(ctx, `SELECT job_id FROM job_key WHERE key_id = ?`, keyID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}
