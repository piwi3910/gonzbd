package remotedl

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/store"
)

// CleanerOptions configure a Cleaner.
type CleanerOptions struct {
	Store   *store.Store
	Jobs    *job.Repo
	Sources *Sources
	Env     func() remote.Env
	Open    func(ctx context.Context, kind string, c remote.Config, s remote.Secrets, env remote.Env) (remote.Tree, error)
	Logger  *slog.Logger
	// Every is how often jobs whose remote copy is still to be deleted are looked for again (a server
	// that was down); default 10 minutes.
	Every time.Duration
}

// A Cleaner deletes the remote copy of a job that asked for it (the job's delete_remote, set from the
// watch's option), and only then:
//
//   - the job must be completed, which it becomes only after its output was published;
//   - only the files of that job are removed, each by the path it was fetched from, never a folder and
//     never anything the job did not list;
//   - a file that is no longer the one that was fetched (another size or time) is left alone.
//
// It is the one place gonzbd deletes anything on a user's server. Jobs reach it through Observe (the
// repository's change notification) and a sweep at start-up and at intervals, so a restart between the
// publish and the delete does not lose it.
type Cleaner struct {
	o   CleanerOptions
	log *slog.Logger

	mu      sync.Mutex
	pending map[string]bool
	wake    chan struct{}
}

// NewCleaner returns a Cleaner.
func NewCleaner(o CleanerOptions) *Cleaner {
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if o.Open == nil {
		o.Open = remote.OpenTree
	}
	if o.Every <= 0 {
		o.Every = 10 * time.Minute
	}
	return &Cleaner{o: o, log: o.Logger, pending: map[string]bool{}, wake: make(chan struct{}, 1)}
}

// Observe is registered with job.Repo.OnChange: a remote job that completed is queued to be cleaned.
func (c *Cleaner) Observe(j job.Job) {
	if j.Kind != job.KindRemote || j.State != job.Completed {
		return
	}
	c.mu.Lock()
	c.pending[j.ID] = true
	c.mu.Unlock()
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// Run cleans until ctx ends.
func (c *Cleaner) Run(ctx context.Context) {
	t := time.NewTicker(c.o.Every)
	defer t.Stop()
	c.sweep(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			c.sweep(ctx)
		case <-c.wake:
		}
		c.mu.Lock()
		ids := make([]string, 0, len(c.pending))
		for id := range c.pending {
			ids = append(ids, id)
		}
		clear(c.pending)
		c.mu.Unlock()
		for _, id := range ids {
			if ctx.Err() != nil {
				return
			}
			if err := c.Clean(ctx, id); err != nil && ctx.Err() == nil {
				c.log.Warn("remotedl: deleting the remote copy of a job", "job", id, "err", err)
			}
		}
	}
}

// sweep queues every completed job whose remote copy is still to be deleted.
func (c *Cleaner) sweep(ctx context.Context) {
	rows, err := c.o.Store.Read().QueryContext(ctx,
		`SELECT jr.job_id FROM job_remote jr JOIN jobs j ON j.id = jr.job_id
		 WHERE jr.delete_remote = 1 AND jr.deleted_at = '' AND j.state = 'completed'`)
	if err != nil {
		c.log.Warn("remotedl: looking for remote copies to delete", "err", err)
		return
	}
	defer func() { _ = rows.Close() }()
	c.mu.Lock()
	defer c.mu.Unlock()
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			c.pending[id] = true
		}
	}
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// Clean deletes the remote copy of the job id when it asked for that and was published. It fails, and
// deletes nothing, for a job that is not completed.
func (c *Cleaner) Clean(ctx context.Context, id string) error {
	rs, err := c.o.Jobs.RemoteSource(ctx, id)
	if err != nil {
		return err
	}
	if !rs.DeleteRemote {
		return nil
	}
	var deleted string
	if err := c.o.Store.Read().QueryRowContext(ctx, `SELECT deleted_at FROM job_remote WHERE job_id = ?`, id).Scan(&deleted); err != nil {
		return err
	}
	if deleted != "" {
		return nil
	}
	j, err := c.o.Jobs.Get(ctx, id)
	if err != nil {
		return err
	}
	if j.State != job.Completed {
		return fmt.Errorf("the job is %s, not completed: its remote copy is not deleted before the output is published", j.State)
	}
	src, err := c.o.Sources.Get(ctx, rs.SourceID)
	if err != nil {
		return err
	}
	plan, err := loadPlan(ctx, c.o.Store, id)
	if err != nil {
		return err
	}
	rows, err := loadFiles(ctx, c.o.Store, id)
	if err != nil {
		return err
	}
	var env remote.Env
	if c.o.Env != nil {
		env = c.o.Env()
	}
	tr, err := c.o.Open(ctx, src.Kind, src.Config, src.Secrets, env)
	if err != nil {
		return fmt.Errorf("cannot connect: %w", Scrub(err, src.Secrets))
	}
	defer func() { _ = tr.Close() }()
	removed, kept := 0, 0
	var failure error
	for _, f := range rows {
		if !f.complete {
			continue
		}
		var isDone int
		if err := c.o.Store.Read().QueryRowContext(ctx, `SELECT remote_deleted FROM job_remote_files WHERE job_id = ? AND idx = ?`, id, f.idx).Scan(&isDone); err != nil {
			return err
		}
		if isDone != 0 {
			removed++
			continue
		}
		p := remoteFilePath(rs.Path, plan.isDir, f.rel)
		cur, err := tr.Stat(ctx, p)
		switch {
		case errors.Is(err, remote.ErrNotFound):
			// Already gone.
		case err != nil:
			failure = fmt.Errorf("cannot look at %s: %w", f.rel, Scrub(err, src.Secrets))
			continue
		case cur.Dir || cur.Size != f.size || (src.Kind != remote.KindFTP && !sameTime(cur.ModTime, f.mtime)):
			kept++ // not the file that was fetched: it is not ours to delete
			continue
		default:
			if err := tr.Remove(ctx, p); err != nil {
				failure = fmt.Errorf("cannot delete %s: %w", f.rel, Scrub(err, src.Secrets))
				continue
			}
		}
		if err := c.mark(ctx, id, f.idx); err != nil {
			return err
		}
		removed++
	}
	note := fmt.Sprintf("Remote copy deleted: %d file(s) on %s.", removed, src.Name)
	if kept > 0 {
		note = fmt.Sprintf("Remote copy deleted for %d file(s) on %s; %d changed on the server since they were fetched and were left.", removed, src.Name, kept)
	}
	if failure == nil {
		if err := c.finish(ctx, id); err != nil {
			return err
		}
		if err := c.o.Jobs.Note(ctx, id, note); err != nil {
			c.log.Warn("remotedl: noting the delete", "job", id, "err", err)
		}
	}
	return failure
}

func (c *Cleaner) mark(ctx context.Context, id string, idx int) error {
	return c.o.Store.TxLazy(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_remote_files SET remote_deleted = 1 WHERE job_id = ? AND idx = ?`, id, idx)
		return err
	})
}

func (c *Cleaner) finish(ctx context.Context, id string) error {
	return c.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE job_remote SET deleted_at = ? WHERE job_id = ?`, time.Now().UTC().Format(time.RFC3339Nano), id)
		return err
	})
}
