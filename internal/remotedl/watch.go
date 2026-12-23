package remotedl

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/store"
)

// ErrAlreadyAdded is what a WatcherOptions.Submit returns for an item that already is a job (the
// duplicate check refused it): the watcher remembers the item and stops offering it.
var ErrAlreadyAdded = errors.New("remotedl: the item is already a job")

// WatchItem is one new item of a watched folder, to be added as a job.
type WatchItem struct {
	Source Source
	// Path is the item's path inside the source; Item its name inside the watched folder, which is
	// what the watcher remembers it by.
	Path, Item   string
	Category     string
	DeleteRemote bool
}

// WatcherOptions configure a Watcher.
type WatcherOptions struct {
	Store   *store.Store
	Sources *Sources
	Env     func() remote.Env
	Open    func(ctx context.Context, kind string, c remote.Config, s remote.Secrets, env remote.Env) (remote.Tree, error)
	// Submit adds the job of an item. It must record WatchItem.Item with the job in the same
	// transaction (job.RemoteSource.Item) so a restart never adds an item twice.
	Submit func(ctx context.Context, it WatchItem) error
	Logger *slog.Logger
	// Now is the clock; nil is time.Now.
	Now func() time.Time
	// Tick is how often the sources are checked for a poll that is due; default 5s.
	Tick time.Duration
}

// A Watcher polls the watched folder of every source that has one and adds a job for each new item.
//
// What it remembers is in remote_seen: for each item the size and time (for a folder: the number of
// files, their total size and the newest time) it had at the last poll and for how many polls in a row
// that was the same. An item is added when it was the same at two polls in a row, so a file the seedbox
// is still writing, or a folder still being filled, is not taken half-way. The job an item became is
// recorded in the transaction that creates the job, so a restart never adds it again, even after the
// job was removed from the history.
type Watcher struct {
	o   WatcherOptions
	log *slog.Logger
}

// NewWatcher returns a Watcher.
func NewWatcher(o WatcherOptions) *Watcher {
	if o.Logger == nil {
		o.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Open == nil {
		o.Open = remote.OpenTree
	}
	if o.Tick <= 0 {
		o.Tick = 5 * time.Second
	}
	return &Watcher{o: o, log: o.Logger}
}

// Run polls until ctx ends.
func (w *Watcher) Run(ctx context.Context) {
	t := time.NewTicker(w.o.Tick)
	defer t.Stop()
	for {
		w.pollDue(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (w *Watcher) pollDue(ctx context.Context) {
	srcs, err := w.o.Sources.List(ctx)
	if err != nil {
		w.log.Warn("remotedl: listing the sources to watch", "err", err)
		return
	}
	for _, s := range srcs {
		if !s.Watch.Enabled || ctx.Err() != nil {
			continue
		}
		if !s.Watch.CheckedAt.IsZero() && w.o.Now().Sub(s.Watch.CheckedAt) < time.Duration(s.Watch.IntervalSeconds)*time.Second {
			continue
		}
		pctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
		if err := w.PollOnce(pctx, s); err != nil && ctx.Err() == nil {
			w.log.Warn("remotedl: polling a watched folder", "source", s.Name, "err", err)
		}
		cancel()
	}
}

// partial reports whether name looks like a file still being written: hidden, or a temporary suffix.
func partial(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	l := strings.ToLower(name)
	for _, suf := range []string{".part", ".partial", ".tmp", ".temp", ".filepart", ".crdownload", ".!qb", ".!ut", ".aria2", "~"} {
		if strings.HasSuffix(l, suf) {
			return true
		}
	}
	return false
}

type seenRow struct {
	size  int64
	sig   string
	polls int
	jobID string
	known bool
}

func (w *Watcher) seen(ctx context.Context, sourceID, item string) (seenRow, error) {
	var r seenRow
	err := w.o.Store.Read().QueryRowContext(ctx, `SELECT size, mtime, polls, job_id FROM remote_seen WHERE source_id = ? AND item = ?`, sourceID, item).
		Scan(&r.size, &r.sig, &r.polls, &r.jobID)
	if errors.Is(err, sql.ErrNoRows) {
		return seenRow{}, nil
	}
	r.known = err == nil
	return r, err
}

// signature says what an item looks like now: its size, and a string for its time(s).
func signature(ctx context.Context, tr remote.Tree, folder string, e remote.TreeEntry) (int64, string, error) {
	if !e.Dir {
		return e.Size, fmt.Sprintf("t=%d", e.ModTime.Unix()), nil
	}
	p, err := Walk(ctx, tr, joinRel(folder, e.Name))
	if err != nil {
		return 0, "", err
	}
	var newest int64
	for _, f := range p.Files {
		newest = max(newest, f.ModTime.Unix())
	}
	return p.Total(), fmt.Sprintf("n=%d;t=%d", len(p.Files), newest), nil
}

func joinRel(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

// PollOnce looks at the watched folder of src once.
func (w *Watcher) PollOnce(ctx context.Context, src Source) (err error) {
	var problems []string
	defer func() {
		text := strings.Join(problems, "; ")
		if err != nil {
			text = err.Error()
		}
		if serr := w.o.Sources.setWatchResult(context.WithoutCancel(ctx), src.ID, w.o.Now(), text); serr != nil {
			w.log.Warn("remotedl: recording a poll", "source", src.Name, "err", serr)
		}
	}()
	var env remote.Env
	if w.o.Env != nil {
		env = w.o.Env()
	}
	tr, err := w.o.Open(ctx, src.Kind, src.Config, src.Secrets, env)
	if err != nil {
		return fmt.Errorf("cannot connect: %w", Scrub(err, src.Secrets))
	}
	defer func() { _ = tr.Close() }()
	folder := src.Watch.Path
	es, err := tr.List(ctx, folder)
	if errors.Is(err, remote.ErrNotFound) {
		return fmt.Errorf("the watched folder %q is not on the server", folder)
	}
	if err != nil {
		return fmt.Errorf("cannot list the watched folder: %w", Scrub(err, src.Secrets))
	}
	slices.SortFunc(es, func(a, b remote.TreeEntry) int { return strings.Compare(a.Name, b.Name) })
	present := map[string]bool{}
	for _, e := range es {
		if partial(e.Name) || safeName(e.Name) != nil {
			continue
		}
		present[e.Name] = true
		size, sig, serr := signature(ctx, tr, folder, e)
		if serr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			problems = append(problems, fmt.Sprintf("%s: %s", e.Name, Scrub(serr, src.Secrets)))
			continue
		}
		row, serr := w.seen(ctx, src.ID, e.Name)
		if serr != nil {
			return serr
		}
		if row.jobID != "" {
			continue // added before
		}
		polls := 1
		if row.known && row.size == size && row.sig == sig {
			polls = row.polls + 1
		}
		if err := w.remember(ctx, src.ID, e.Name, size, sig, polls); err != nil {
			return err
		}
		if polls < 2 {
			continue
		}
		it := WatchItem{Source: src, Path: joinRel(folder, e.Name), Item: e.Name, Category: src.Watch.Category, DeleteRemote: src.Watch.DeleteRemote}
		switch serr := w.o.Submit(ctx, it); {
		case errors.Is(serr, ErrAlreadyAdded):
			if err := w.markAdded(ctx, src.ID, e.Name); err != nil {
				return err
			}
		case serr != nil:
			if ctx.Err() != nil {
				return ctx.Err()
			}
			problems = append(problems, fmt.Sprintf("%s: %s", e.Name, serr))
		default:
			w.log.Info("remotedl: added a job for a new remote item", "source", src.Name, "item", e.Name)
		}
	}
	return w.forget(ctx, src.ID, present)
}

func (w *Watcher) remember(ctx context.Context, sourceID, item string, size int64, sig string, polls int) error {
	return w.o.Store.TxLazy(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO remote_seen(source_id, item, size, mtime, polls) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(source_id, item) DO UPDATE SET size = excluded.size, mtime = excluded.mtime, polls = excluded.polls`,
			sourceID, item, size, sig, polls)
		return err
	})
}

func (w *Watcher) markAdded(ctx context.Context, sourceID, item string) error {
	return w.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE remote_seen SET job_id = '-', added_at = ? WHERE source_id = ? AND item = ? AND job_id = ''`,
			w.o.Now().UTC().Format(time.RFC3339Nano), sourceID, item)
		return err
	})
}

// forget drops what was remembered about items that are gone from the folder and never became a job.
// Items that became a job are remembered for good: they are what keeps a restart from adding them again.
func (w *Watcher) forget(ctx context.Context, sourceID string, present map[string]bool) error {
	rows, err := w.o.Store.Read().QueryContext(ctx, `SELECT item FROM remote_seen WHERE source_id = ? AND job_id = ''`, sourceID)
	if err != nil {
		return err
	}
	var gone []string
	for rows.Next() {
		var it string
		if err := rows.Scan(&it); err != nil {
			_ = rows.Close()
			return err
		}
		if !present[it] {
			gone = append(gone, it)
		}
	}
	_ = rows.Close()
	if len(gone) == 0 {
		return nil
	}
	return w.o.Store.TxLazy(ctx, func(tx *sql.Tx) error {
		for _, it := range gone {
			if _, err := tx.ExecContext(ctx, `DELETE FROM remote_seen WHERE source_id = ? AND item = ? AND job_id = ''`, sourceID, it); err != nil {
				return err
			}
		}
		return nil
	})
}
