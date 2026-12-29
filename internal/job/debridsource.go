package job

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Debrid inputs: what the user sent to the service.
const (
	DebridMagnet  = "magnet"  // a magnet link
	DebridTorrent = "torrent" // a .torrent file
	DebridLink    = "link"    // a link to a file on a hoster the service supports
)

// DebridFile is one file the service will serve for a job: its name, size and the reference the
// service client turns into a download address when the file is wanted.
type DebridFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Ref  string `json:"ref"`
}

// DebridSource is where a debrid job (GONZBD-227) gets its files: the account, what was sent, and
// how far the service and the downloads are. Magnet, Link and Torrent may carry a tracker passkey
// or a token, so they are secrets (the backup blanks them) and never shown.
type DebridSource struct {
	AccountID string
	Input     string // DebridMagnet, DebridTorrent or DebridLink
	Magnet    string // the magnet link, or the hoster link for DebridLink
	Torrent   []byte // the .torrent file
	// RemoteID is the item's id at the service ("" until it was added there, or for a hoster link
	// the service answers at once).
	RemoteID string
	// RemoteStatus is what the service last reported: "queued", "downloading" or "ready".
	RemoteStatus string
	Percent      float64
	Files        []DebridFile
	// FileIdx is how many of Files are downloaded; RemoteDeleted says the item is gone from the
	// service.
	FileIdx       int
	RemoteDeleted bool
	// Group is the accounts the job may use, in priority order (GONZBD-295), AccountID being the one
	// it is on; Tried lists the accounts it already moved on from. Started says the transfer began
	// (the first file's address went to the downloader): from then on the job does not change
	// account, the usual retry and resume rules apply.
	Group   []string
	Tried   []string
	Started bool
	// UncachedWait is how long, in seconds, the job may wait at the service for an item the cache check
	// found not cached (0 is as long as it takes); After are the steps of its route list behind the one
	// that took it, for when the wait is over (GONZBD-294). AddedAt is when the item was added at the
	// service; zero until it was.
	UncachedWait int
	After        []string
	AddedAt      time.Time
}

// DebridHash identifies what a debrid job fetches, for duplicate detection.
func DebridHash(s DebridSource) string {
	switch s.Input {
	case DebridTorrent:
		sum := sha256.Sum256(s.Torrent)
		return "debrid:" + hex.EncodeToString(sum[:])
	case DebridMagnet:
		if h := MagnetHash(s.Magnet); h != "" {
			return "debrid:" + h
		}
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(s.Magnet)))
	return "debrid:" + hex.EncodeToString(sum[:])
}

// MagnetHash returns the lower-case info hash (xt=urn:btih:) of a magnet link, "" when it has none.
func MagnetHash(magnet string) string {
	u, err := url.Parse(strings.TrimSpace(magnet))
	if err != nil {
		return ""
	}
	for _, xt := range u.Query()["xt"] {
		if h, ok := strings.CutPrefix(strings.ToLower(xt), "urn:btih:"); ok && h != "" {
			return h
		}
	}
	return ""
}

func encodeIDs(ids []string) string {
	if ids == nil {
		ids = []string{}
	}
	b, _ := json.Marshal(ids)
	return string(b)
}

func decodeIDs(s string) []string {
	var out []string
	if s == "" || json.Unmarshal([]byte(s), &out) != nil {
		return nil
	}
	return out
}

func insertDebridTx(ctx context.Context, tx *sql.Tx, id string, src DebridSource, now time.Time) error {
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO job_debrid(job_id, account_id, input, source, torrent, group_ids, uncached_wait, after_steps, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, src.AccountID, src.Input, src.Magnet, base64.StdEncoding.EncodeToString(src.Torrent), encodeIDs(src.Group), max(src.UncachedWait, 0), encodeIDs(src.After), ts(now)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE jobs SET nzb_hash = ? WHERE id = ? AND nzb_hash = ''`, DebridHash(src), id)
	return err
}

// ErrNoDebridSource means the job has no debrid source (it is not a debrid job).
var ErrNoDebridSource = errors.New("job: no debrid source")

// DebridSource returns where the debrid job id gets its files.
func (r *Repo) DebridSource(ctx context.Context, id string) (DebridSource, error) {
	if err := r.visible(ctx, id); err != nil {
		return DebridSource{}, err
	}
	var s DebridSource
	var torrent, files, group, tried, after, added string
	var deleted, started int
	err := r.s.Read().QueryRowContext(ctx,
		`SELECT account_id, input, source, torrent, remote_id, remote_status, percent, files, file_idx, remote_deleted, group_ids, tried, started, uncached_wait, after_steps, added_at FROM job_debrid WHERE job_id = ?`, id).
		Scan(&s.AccountID, &s.Input, &s.Magnet, &torrent, &s.RemoteID, &s.RemoteStatus, &s.Percent, &files, &s.FileIdx, &deleted, &group, &tried, &started, &s.UncachedWait, &after, &added)
	if errors.Is(err, sql.ErrNoRows) {
		return DebridSource{}, ErrNoDebridSource
	}
	if err != nil {
		return DebridSource{}, fmt.Errorf("job: read debrid source %s: %w", id, err)
	}
	if torrent != "" {
		if s.Torrent, err = base64.StdEncoding.DecodeString(torrent); err != nil {
			return DebridSource{}, fmt.Errorf("job: debrid torrent of %s: %w", id, err)
		}
	}
	if files != "" {
		if err := json.Unmarshal([]byte(files), &s.Files); err != nil {
			return DebridSource{}, fmt.Errorf("job: debrid files of %s: %w", id, err)
		}
	}
	s.RemoteDeleted, s.Started = deleted != 0, started != 0
	s.Group, s.Tried, s.After = decodeIDs(group), decodeIDs(tried), decodeIDs(after)
	if added != "" {
		if t, perr := time.Parse(time.RFC3339Nano, added); perr == nil {
			s.AddedAt = t
		}
	}
	return s, nil
}

// SetDebridAccount moves job id to another account of its group (GONZBD-295): the account and the
// list of accounts it left are recorded, and what was learned at the old service (the item, its
// files, its progress) is forgotten so that the job adds its item at the new one. A job whose
// transfer started is not moved.
func (r *Repo) SetDebridAccount(ctx context.Context, id, accountID string, tried []string) error {
	moved := false
	err := r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx,
			`UPDATE job_debrid SET account_id = ?, tried = ?, remote_id = '', remote_status = '', percent = 0, files = '[]', file_idx = 0, remote_deleted = 0, added_at = '', updated_at = ? WHERE job_id = ? AND started = 0`,
			accountID, encodeIDs(tried), ts(r.now()), id)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		moved = n > 0
		return nil
	})
	if err == nil && !moved {
		return ErrDebridStarted
	}
	return err
}

// ErrDebridStarted means the transfer of the debrid job began, so it stays on its account.
var ErrDebridStarted = errors.New("job: the debrid transfer has started")

// DebridSlotsInUse returns, per account id, how many debrid jobs are running at that account's
// service: the jobs that are neither finished, failed nor cancelled (paused jobs keep their item at
// the service, so they count).
func (r *Repo) DebridSlotsInUse(ctx context.Context) (map[string]int, error) {
	rows, err := r.s.Read().QueryContext(ctx,
		`SELECT d.account_id, COUNT(*) FROM job_debrid d JOIN jobs j ON j.id = d.job_id WHERE j.state NOT IN ('completed', 'failed', 'cancelled') GROUP BY d.account_id`)
	if err != nil {
		return nil, fmt.Errorf("job: debrid slots in use: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// SetDebridRemote records the id of the item at the service, durably: it is written before the
// first poll, so a restart resumes polling instead of adding the item again. An empty id forgets
// the item (it was deleted at the service, or it failed there and a retry adds it anew).
func (r *Repo) SetDebridRemote(ctx context.Context, id, remoteID string) error {
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		added := ""
		if remoteID != "" {
			added = ts(r.now())
		}
		_, err := tx.ExecContext(ctx,
			`UPDATE job_debrid SET remote_id = ?, remote_status = '', percent = 0, files = '[]', file_idx = 0, remote_deleted = 0, added_at = ?, updated_at = ? WHERE job_id = ?`,
			remoteID, added, ts(r.now()), id)
		return err
	})
}

// SetDebridProgress records what the service reported (lazily: it is a hint the next poll renews).
func (r *Repo) SetDebridProgress(ctx context.Context, id, status string, percent float64) error {
	return r.s.TxLazy(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_debrid SET remote_status = ?, percent = ?, updated_at = ? WHERE job_id = ?`,
			status, percent, ts(r.now()), id)
		return err
	})
}

// SetDebridFiles records the files the service serves, once it is ready, and the job's size.
func (r *Repo) SetDebridFiles(ctx context.Context, id string, files []DebridFile) error {
	var total int64
	for _, f := range files {
		total += f.Size
	}
	if files == nil {
		files = []DebridFile{}
	}
	b, err := json.Marshal(files)
	if err != nil {
		return err
	}
	err = r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx,
			`UPDATE job_debrid SET files = ?, remote_status = 'ready', percent = 100, updated_at = ? WHERE job_id = ?`, string(b), ts(r.now()), id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE jobs SET bytes = ? WHERE id = ?`, total, id)
		return err
	})
	if err == nil {
		r.changed(ctx, id)
	}
	return err
}

// SetDebridFileIdx records how many files are downloaded and verified, durably.
func (r *Repo) SetDebridFileIdx(ctx context.Context, id string, n int) error {
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_debrid SET file_idx = ?, updated_at = ? WHERE job_id = ?`, n, ts(r.now()), id)
		return err
	})
}

// SetDebridFileURL points the job's web file download at the address of the next file. The address
// is a secret (the backup blanks it like any web file's). It also marks the transfer as started. The progress of an earlier file is
// forgotten by the caller (httpdl.ClearProgress).
func (r *Repo) SetDebridFileURL(ctx context.Context, id, addr string) error {
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE job_debrid SET started = 1 WHERE job_id = ? AND started = 0`, id); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `UPDATE job_http SET url = ?, host = ? WHERE job_id = ?`, addr, HostOf(addr), id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			return nil
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO job_http(job_id, url, host) VALUES (?, ?, ?)`, id, addr, HostOf(addr))
		return err
	})
}

// MarkDebridRemoteDeleted records that the item is gone from the service.
func (r *Repo) MarkDebridRemoteDeleted(ctx context.Context, id string) error {
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_debrid SET remote_deleted = 1, updated_at = ? WHERE job_id = ?`, ts(r.now()), id)
		return err
	})
}

// DebridCleanup is a finished or cancelled debrid job whose item may still sit at the service.
type DebridCleanup struct {
	JobID     string
	AccountID string
	RemoteID  string
	Input     string
}

// DebridCleanups lists the debrid jobs in the given states (completed, cancelled) whose item was
// added at the service and not deleted yet.
func (r *Repo) DebridCleanups(ctx context.Context, states ...State) ([]DebridCleanup, error) {
	if len(states) == 0 {
		return nil, nil
	}
	args := make([]any, len(states))
	for i, s := range states {
		args[i] = string(s)
	}
	rows, err := r.s.Read().QueryContext(ctx,
		`SELECT d.job_id, d.account_id, d.remote_id, d.input FROM job_debrid d JOIN jobs j ON j.id = d.job_id
		 WHERE d.remote_id <> '' AND d.remote_deleted = 0 AND j.state IN (?`+strings.Repeat(",?", len(states)-1)+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []DebridCleanup
	for rows.Next() {
		var c DebridCleanup
		if err := rows.Scan(&c.JobID, &c.AccountID, &c.RemoteID, &c.Input); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ConvertDebridToTorrent turns the debrid job id into a torrent job of the BitTorrent client
// (GONZBD-294): the job waited at the service for an item that was not cached until its limit ran out
// and the next step of its route list is the torrent step. The debrid source, and the web file the
// service's address had made, are dropped; the route is replaced by route; the size and the duplicate
// key are those of the torrent. The caller puts the job back in the queue.
func (r *Repo) ConvertDebridToTorrent(ctx context.Context, id string, src TorrentSource, bytes int64, route Route) error {
	if err := r.visible(ctx, id); err != nil {
		return err
	}
	err := r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `DELETE FROM job_debrid WHERE job_id = ?`, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNoDebridSource
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM job_http WHERE job_id = ?`, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE jobs SET kind = ?, bytes = ?, nzb_hash = '' WHERE id = ?`, string(KindTorrent), bytes, id); err != nil {
			return err
		}
		if err := insertTorrentTx(ctx, tx, id, src, r.now()); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM job_route WHERE job_id = ?`, id); err != nil {
			return err
		}
		return insertRouteTx(ctx, tx, id, route)
	})
	if err == nil {
		r.changed(ctx, id)
	}
	return err
}
