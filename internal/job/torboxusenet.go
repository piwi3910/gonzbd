package job

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// TorBox Usenet routes of a category (GONZBD-296).
const (
	TorboxOff      = "off"      // the NZB goes to the own servers only
	TorboxFallback = "fallback" // TorBox takes over when the own servers cannot complete the job
	TorboxAlways   = "always"   // the NZB goes straight to TorBox
)

// ValidTorboxMode reports whether m is a mode a category can carry ("" follows the default category).
func ValidTorboxMode(m string) bool {
	switch m {
	case "", TorboxOff, TorboxFallback, TorboxAlways:
		return true
	}
	return false
}

// TorboxRoute says that an NZB job went to TorBox's Usenet downloader, why, and how far the item and
// the downloads are. The job stays one job of kind nzb: its state, queue place and history entry are
// the same as before; this record only adds the second attempt.
type TorboxRoute struct {
	AccountID string
	// Route is TorboxFallback or TorboxAlways.
	Route string
	// OwnFailure is why the own servers could not complete the job ("" for TorboxAlways), and OwnReason
	// the reason code of that failure.
	OwnFailure string
	OwnReason  ReasonCode
	// RemoteID is the item's id at TorBox ("" until it was added there).
	RemoteID string
	// RemoteStatus is what TorBox last reported: queued, downloading or ready.
	RemoteStatus string
	Percent      float64
	Files        []DebridFile
	// FileIdx is how many of Files are downloaded; RemoteDeleted says the item is gone from TorBox.
	FileIdx       int
	RemoteDeleted bool
	CreatedAt     time.Time
}

// ErrNoTorboxRoute means the job did not go to TorBox.
var ErrNoTorboxRoute = errors.New("job: no TorBox Usenet route")

// TorboxRoute returns the TorBox record of job id, ErrNoTorboxRoute when it has none.
func (r *Repo) TorboxRoute(ctx context.Context, id string) (TorboxRoute, error) {
	if err := r.visible(ctx, id); err != nil {
		return TorboxRoute{}, err
	}
	var t TorboxRoute
	var reason, files, created string
	var deleted int
	err := r.s.Read().QueryRowContext(ctx,
		`SELECT account_id, route, own_failure, own_reason, remote_id, remote_status, percent, files, file_idx, remote_deleted, created_at
		 FROM job_torbox WHERE job_id = ?`, id).
		Scan(&t.AccountID, &t.Route, &t.OwnFailure, &reason, &t.RemoteID, &t.RemoteStatus, &t.Percent, &files, &t.FileIdx, &deleted, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return TorboxRoute{}, ErrNoTorboxRoute
	}
	if err != nil {
		return TorboxRoute{}, fmt.Errorf("job: read TorBox route %s: %w", id, err)
	}
	t.OwnReason = ReasonCode(reason)
	if files != "" {
		if err := json.Unmarshal([]byte(files), &t.Files); err != nil {
			return TorboxRoute{}, fmt.Errorf("job: TorBox files of %s: %w", id, err)
		}
	}
	t.RemoteDeleted = deleted != 0
	t.CreatedAt, _ = time.Parse(timeFmt, created)
	return t, nil
}

// StartTorbox records, durably, that job id goes to TorBox through account. With requeue it also moves
// a downloading job back to the queue in the same transaction (the fallback after the own servers
// failed): the job never passes through failed, so a client polling the SABnzbd API sees one job, and
// a crash leaves either the failed attempt as it was or the job queued with its route. An existing
// route is kept and nothing changes (false is returned).
func (r *Repo) StartTorbox(ctx context.Context, id, accountID, route, ownFailure string, ownReason ReasonCode, requeue bool) (bool, error) {
	if route != TorboxFallback && route != TorboxAlways {
		return false, fmt.Errorf("job: unknown TorBox route %q", route)
	}
	started := false
	err := r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		started = false
		ctx := context.WithoutCancel(ctx)
		if err := visibleIn(ctx, tx, id); err != nil {
			return err
		}
		now := ts(r.now())
		res, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO job_torbox(job_id, account_id, route, own_failure, own_reason, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
			id, accountID, route, ownFailure, string(ownReason), now, now)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		started = true
		if !requeue {
			return nil
		}
		return r.transitionTx(ctx, tx, id, Queued, "TorBox Usenet takes over: "+ownFailure, "", Reason{}, nil)
	})
	if err == nil && started && requeue {
		r.changed(ctx, id)
	}
	return started, err
}

// SetTorboxRemote records the id of the item at TorBox, durably: it is written before the first poll.
// An empty id forgets the item (it is gone at TorBox, or it failed there and a retry adds it anew).
func (r *Repo) SetTorboxRemote(ctx context.Context, id, remoteID string) error {
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx,
			`UPDATE job_torbox SET remote_id = ?, remote_status = '', percent = 0, files = '[]', file_idx = 0, remote_deleted = 0, updated_at = ? WHERE job_id = ?`,
			remoteID, ts(r.now()), id)
		return err
	})
}

// SetTorboxProgress records what TorBox reported (lazily: the next poll renews it).
func (r *Repo) SetTorboxProgress(ctx context.Context, id, status string, percent float64) error {
	return r.s.TxLazy(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_torbox SET remote_status = ?, percent = ?, updated_at = ? WHERE job_id = ?`,
			status, percent, ts(r.now()), id)
		return err
	})
}

// SetTorboxFiles records the files TorBox serves once the item is ready, and the job's size.
func (r *Repo) SetTorboxFiles(ctx context.Context, id string, files []DebridFile) error {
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
			`UPDATE job_torbox SET files = ?, remote_status = 'ready', percent = 100, updated_at = ? WHERE job_id = ?`, string(b), ts(r.now()), id); err != nil {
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

// SetTorboxFileIdx records how many files are downloaded, durably.
func (r *Repo) SetTorboxFileIdx(ctx context.Context, id string, n int) error {
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_torbox SET file_idx = ?, updated_at = ? WHERE job_id = ?`, n, ts(r.now()), id)
		return err
	})
}

// MarkTorboxRemoteDeleted records that the item is gone from TorBox.
func (r *Repo) MarkTorboxRemoteDeleted(ctx context.Context, id string) error {
	return r.s.TxGroup(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_torbox SET remote_deleted = 1, updated_at = ? WHERE job_id = ?`, ts(r.now()), id)
		return err
	})
}

// TorboxCleanup is a finished or cancelled job whose item may still sit at TorBox.
type TorboxCleanup struct {
	JobID     string
	AccountID string
	RemoteID  string
}

// TorboxCleanups lists the jobs in the given states whose item was added at TorBox and not deleted.
func (r *Repo) TorboxCleanups(ctx context.Context, states ...State) ([]TorboxCleanup, error) {
	if len(states) == 0 {
		return nil, nil
	}
	args := make([]any, len(states))
	marks := ""
	for i, s := range states {
		args[i] = string(s)
		if i > 0 {
			marks += ","
		}
		marks += "?"
	}
	rows, err := r.s.Read().QueryContext(ctx,
		`SELECT t.job_id, t.account_id, t.remote_id FROM job_torbox t JOIN jobs j ON j.id = t.job_id
		 WHERE t.remote_id <> '' AND t.remote_deleted = 0 AND j.state IN (`+marks+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []TorboxCleanup
	for rows.Next() {
		var c TorboxCleanup
		if err := rows.Scan(&c.JobID, &c.AccountID, &c.RemoteID); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
