// Package hardlink links finished files into a job's output folder while the
// rest of the job still downloads (GONZBD-188), as NZBGet 26 does.
//
// The publish rule stays what it was: output appears only after processing
// and validation succeeded. The links are an early view of files that are
// already proven good, with these limits:
//
//   - a file is linked only once it is complete and verified (every slice
//     matched its PAR2 checksum while downloading, or, without PAR2 data, all
//     its articles matched their yEnc size and CRC); the engine decides that;
//   - only non-archive files are linked: not RAR, 7z or zip volumes, not PAR2
//     files, and not names that look obfuscated;
//   - the incomplete folder, the complete folder and the job's output folder
//     must be on one filesystem; otherwise nothing is linked and the reason is
//     logged (the settings refuse the switch with the same reason);
//   - the final publish keeps the links: Complete makes the folder hold
//     exactly the tree the pipeline staged, hard-linking what is missing and
//     removing links whose file is no longer part of the output (renamed or
//     removed by clean-up), and never renames or copies a linked file;
//   - a job that fails or is cancelled has its links removed (Discard). Only
//     links this package recorded are removed, and only while they still name
//     the file that was linked; the job's own copy stays for a retry.
package hardlink

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
	"github.com/piwi3910/gonzbd/internal/stages"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/store"
)

// DevFunc is storage.DevFunc.
type DevFunc = storage.DevFunc

// Linkable reports whether a file of this name may be linked early: not an
// archive volume, not a PAR2 file, not a hidden file, not a name that looks
// obfuscated and not one without an extension (such a name may be an archive
// whose real name is not known yet).
func Linkable(name string) bool {
	if name == "" || name != filepath.Base(name) || strings.HasPrefix(name, ".") || filepath.Ext(name) == "" {
		return false
	}
	return !stages.IsArchiveFile(name) && !stages.IsPar2File(name) && !stages.Obfuscated(name)
}

// Options configure a Manager.
type Options struct {
	Store   *store.Store
	Folders *storage.Folders
	// Enabled says whether job j links files early: its category's switch,
	// else the global default. Nil means never. It runs on the manager's
	// goroutine.
	Enabled func(ctx context.Context, j job.Job) bool
	// Dev replaces the device lookup (default storage.DeviceID).
	Dev    DevFunc
	Logger *slog.Logger
	// Now replaces time.Now for the lifetime of the answers of Enabled.
	Now func() time.Time
	// QueueSize bounds the pending requests (default 1024). A link request
	// that finds the queue full is dropped: the file is then published with
	// the rest at the end.
	QueueSize int
}

// Manager makes and removes the links. It does its work on one goroutine, so
// the download path never waits for the disk or the database.
type Manager struct {
	o   Options
	log *slog.Logger
	dev DevFunc

	q    chan request
	stop chan struct{}
	done chan struct{}
	once sync.Once

	mu      sync.Mutex
	refused map[string]bool // jobs whose refusal was already logged
	// verdicts remembers what Enabled said for a job for enabledTTL, so a job of thousands of
	// files asks the settings once, not once per file.
	verdicts map[string]verdict
	now      func() time.Time
}

// enabledTTL is how long the answer of Options.Enabled holds for a job. A switch changed in
// Settings or a sorter added while a job downloads applies to its next files within this time.
const enabledTTL = 2 * time.Second

type verdict struct {
	on bool
	at time.Time
}

type request struct {
	j         job.Job
	src, name string // the file in the job's folder; its name in the output
	discard   string // job id whose links are removed
	barrier   chan struct{}
}

// New starts a Manager; Close stops it.
func New(o Options) *Manager {
	l := o.Logger
	if l == nil {
		l = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	n := o.QueueSize
	if n <= 0 {
		n = 1024
	}
	d := o.Dev
	if d == nil {
		d = storage.DeviceID
	}
	now := o.Now
	if now == nil {
		now = time.Now
	}
	m := &Manager{o: o, log: l, dev: d, q: make(chan request, n), stop: make(chan struct{}), done: make(chan struct{}), refused: map[string]bool{}, verdicts: map[string]verdict{}, now: now}
	go m.run()
	return m
}

// Close stops the goroutine; requests still queued are dropped.
func (m *Manager) Close() {
	m.once.Do(func() { close(m.stop) })
	<-m.done
}

func (m *Manager) run() {
	defer close(m.done)
	for {
		select {
		case <-m.stop:
			return
		case r := <-m.q:
			m.handle(r)
		}
	}
}

func (m *Manager) handle(r request) {
	ctx := context.Background()
	switch {
	case r.barrier != nil:
		close(r.barrier)
	case r.discard != "":
		if err := m.discard(ctx, r.discard); err != nil {
			m.log.Warn("removing early output links", "job", r.discard, "err", err)
		}
	default:
		if err := m.link(ctx, r.j, r.src, r.name); err != nil {
			m.log.Warn("linking a finished file into the output folder", "job", r.j.ID, "file", r.name, "err", err)
		}
	}
}

// Link asks for the verified file at src to be linked into j's output folder
// as name. It never blocks; a request the queue cannot take is dropped.
func (m *Manager) Link(j job.Job, src, name string) {
	if !Linkable(name) {
		return
	}
	select {
	case m.q <- request{j: j, src: src, name: name}:
	default:
		m.log.Debug("early link queue full; the file is published with the rest", "job", j.ID, "file", name)
	}
}

// Discard removes the links made for job id, from the manager's goroutine and
// in order with the link requests before it. It never blocks.
func (m *Manager) Discard(id string) {
	if m == nil {
		return
	}
	r := request{discard: id}
	select {
	case m.q <- r:
	default:
		go func() {
			select {
			case m.q <- r:
			case <-m.stop:
			}
		}()
	}
}

// Wait returns once every request queued before the call was handled.
func (m *Manager) Wait(ctx context.Context) error {
	b := make(chan struct{})
	select {
	case m.q <- request{barrier: b}:
	case <-ctx.Done():
		return ctx.Err()
	case <-m.stop:
		return errors.New("hardlink: stopped")
	}
	select {
	case <-b:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-m.stop:
		return errors.New("hardlink: stopped")
	}
}

// ObserveJob is job.Repo.OnChange: a failed or cancelled job loses its links.
// It does no I/O.
func (m *Manager) ObserveJob(j job.Job) {
	if j.State == job.Failed || j.State == job.Cancelled {
		m.Discard(j.ID)
	}
}

type fileID struct{ dev, ino uint64 }

func idOf(fi os.FileInfo) (fileID, bool) {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return fileID{}, false
	}
	return fileID{uint64(st.Dev), uint64(st.Ino)}, true //nolint:gosec,unconvert // opaque ids; the conversion only normalizes the width
}

func (m *Manager) refuse(id string, why error) {
	m.mu.Lock()
	logged := m.refused[id]
	if len(m.refused) > 4096 {
		clear(m.refused)
	}
	m.refused[id] = true
	m.mu.Unlock()
	if !logged {
		m.log.Info("not hard-linking into the output folder: "+why.Error(), "job", id)
	}
}

// enabled is Options.Enabled, remembered per job for enabledTTL. It reads the settings, the
// category and the sorters, which is far more than linking one small file costs.
func (m *Manager) enabled(ctx context.Context, j job.Job) bool {
	if m.o.Enabled == nil {
		return false
	}
	now := m.now()
	m.mu.Lock()
	v, ok := m.verdicts[j.ID]
	m.mu.Unlock()
	if ok && now.Sub(v.at) < enabledTTL {
		return v.on
	}
	on := m.o.Enabled(ctx, j)
	m.mu.Lock()
	if len(m.verdicts) > 4096 {
		clear(m.verdicts)
	}
	m.verdicts[j.ID] = verdict{on: on, at: now}
	m.mu.Unlock()
	return on
}

func (m *Manager) forget(id string) {
	m.mu.Lock()
	delete(m.refused, id)
	delete(m.verdicts, id)
	m.mu.Unlock()
}

type dirRow struct {
	dir string
	id  fileID
}

func (m *Manager) loadDir(ctx context.Context, id string) (dirRow, bool, error) {
	var d dirRow
	var dev, ino int64
	err := m.o.Store.Read().QueryRowContext(ctx, `SELECT dir, dev, ino FROM job_link_dirs WHERE job_id = ?`, id).Scan(&d.dir, &dev, &ino)
	if errors.Is(err, sql.ErrNoRows) {
		return d, false, nil
	}
	d.id = fileID{uint64(dev), uint64(ino)} //nolint:gosec // stored bit for bit
	return d, err == nil, err
}

// link links one file; see the package comment for the rules.
func (m *Manager) link(ctx context.Context, j job.Job, src, name string) error {
	if !m.enabled(ctx, j) {
		return nil
	}
	parent, err := storage.OutputParent(m.o.Folders.Complete(), j.OutputDir)
	if err != nil {
		return err
	}
	if err := storage.CheckHardLinks(m.dev, filepath.Dir(src), m.o.Folders.Complete(), parent); err != nil {
		m.refuse(j.ID, err)
		return nil
	}
	sfi, err := os.Lstat(src)
	if err != nil {
		return fmt.Errorf("the file to link is not there: %w", err)
	}
	if !sfi.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", src)
	}
	sid, ok := idOf(sfi)
	if !ok {
		return errors.New("no file identity on this platform")
	}
	d, ok, err := m.loadDir(ctx, j.ID)
	if err != nil {
		return err
	}
	if ok {
		if fi, err := os.Lstat(d.dir); err != nil || !fi.IsDir() {
			return fmt.Errorf("the output folder %s is gone", d.dir)
		} else if id, _ := idOf(fi); id != d.id {
			return fmt.Errorf("the output folder %s is not the one that was made", d.dir)
		}
	} else if d, err = m.makeDir(ctx, j, parent); err != nil {
		return err
	}
	to := filepath.Join(d.dir, name)
	if fi, err := os.Lstat(to); err == nil {
		if id, _ := idOf(fi); id != sid {
			return fmt.Errorf("a different file named %q is in the output folder; not linking", name)
		}
	} else if err := os.Link(src, to); err != nil {
		return err
	}
	return m.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO job_links(job_id, rel, dev, ino) VALUES (?, ?, ?, ?)
ON CONFLICT(job_id, rel) DO UPDATE SET dev = excluded.dev, ino = excluded.ino`, j.ID, name, int64(sid.dev), int64(sid.ino)) //nolint:gosec // stored bit for bit
		return err
	})
}

// makeDir creates the job's output folder below parent and records it.
func (m *Manager) makeDir(ctx context.Context, j job.Job, parent string) (dirRow, error) {
	if err := os.MkdirAll(parent, 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return dirRow{}, err
	}
	clean, _ := job.SplitNamePassword(j.Name)
	dir, err := storage.FreePath(parent, storage.SafeName(clean, j.ID))
	if err != nil {
		return dirRow{}, err
	}
	if err := os.Mkdir(dir, 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return dirRow{}, err
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		_ = os.Remove(dir)
		return dirRow{}, err
	}
	id, _ := idOf(fi)
	err = m.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO job_link_dirs(job_id, dir, dev, ino, created_at) VALUES (?, ?, ?, ?, ?)`,
			j.ID, dir, int64(id.dev), int64(id.ino), time.Now().UTC().Format(time.RFC3339Nano)) //nolint:gosec // stored bit for bit
		return err
	})
	if err != nil {
		_ = os.Remove(dir)
		return dirRow{}, err
	}
	return dirRow{dir: dir, id: id}, nil
}

type linkRow struct {
	rel string
	id  fileID
}

func (m *Manager) loadLinks(ctx context.Context, id string) ([]linkRow, error) {
	rows, err := m.o.Store.Read().QueryContext(ctx, `SELECT rel, dev, ino FROM job_links WHERE job_id = ? ORDER BY rel`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []linkRow
	for rows.Next() {
		var l linkRow
		var dev, ino int64
		if err := rows.Scan(&l.rel, &dev, &ino); err != nil {
			return nil, err
		}
		l.id = fileID{uint64(dev), uint64(ino)} //nolint:gosec // stored bit for bit
		out = append(out, l)
	}
	return out, rows.Err()
}

// removeLink removes dir/rel when it still names the file that was linked and
// reports whether it did.
func removeLink(dir, rel string, id fileID) bool {
	if !filepath.IsLocal(rel) {
		return false
	}
	p := filepath.Join(dir, rel)
	fi, err := os.Lstat(p)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	if got, _ := idOf(fi); got != id {
		return false
	}
	return os.Remove(p) == nil
}

// discard removes the links of job id and the output folder when that leaves
// it empty, then forgets them. Nothing else in the folder is touched.
func (m *Manager) discard(ctx context.Context, id string) error {
	defer m.forget(id)
	d, ok, err := m.loadDir(ctx, id)
	if err != nil || !ok {
		return err
	}
	links, err := m.loadLinks(ctx, id)
	if err != nil {
		return err
	}
	if fi, err := os.Lstat(d.dir); err == nil && fi.IsDir() {
		if got, _ := idOf(fi); got == d.id {
			n := 0
			for _, l := range links {
				if removeLink(d.dir, l.rel, l.id) {
					n++
				}
			}
			_ = os.Remove(d.dir) // fails, and keeps the folder, when something else is in it
			if n > 0 {
				m.log.Info("removed the early output links of a job that did not finish", "job", id, "links", n)
			}
		}
	}
	return m.forgetRows(ctx, id)
}

func (m *Manager) forgetRows(ctx context.Context, id string) error {
	return m.o.Store.Tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM job_links WHERE job_id = ?`, id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM job_link_dirs WHERE job_id = ?`, id)
		return err
	})
}

// Reconcile finishes what a stop in the middle left: jobs that failed or were
// cancelled lose their links, jobs that completed forget them. Call it once at
// start-up, before the queue runs.
func (m *Manager) Reconcile(ctx context.Context) error {
	rows, err := m.o.Store.Read().QueryContext(ctx, `SELECT d.job_id, j.state FROM job_link_dirs d JOIN jobs j ON j.id = d.job_id`)
	if err != nil {
		return err
	}
	type pair struct{ id, state string }
	var all []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.id, &p.state); err != nil {
			_ = rows.Close()
			return err
		}
		all = append(all, p)
	}
	err = rows.Err()
	_ = rows.Close()
	if err != nil {
		return err
	}
	for _, p := range all {
		switch job.State(p.state) {
		case job.Failed, job.Cancelled:
			if err := m.discard(ctx, p.id); err != nil {
				m.log.Warn("removing early output links", "job", p.id, "err", err)
			}
		case job.Completed:
			if err := m.forgetRows(ctx, p.id); err != nil {
				return err
			}
		}
	}
	return nil
}

// Complete is the publish step of a job that has early links. stage is the
// tree the pipeline built (hard links to the job's files, as for a normal
// publish). It makes the job's output folder hold exactly that tree, without
// renaming or copying a file that is linked already, and returns the folder.
// ok is false when the job has no early output (or it could not be kept: the
// links are then removed); the caller publishes stage as usual.
func (m *Manager) Complete(ctx context.Context, j job.Job, stage string, o storage.PublishOptions) (dest string, ok bool, err error) {
	if err := m.Wait(ctx); err != nil {
		return "", false, err
	}
	d, has, err := m.loadDir(ctx, j.ID)
	if err != nil || !has {
		return "", false, err
	}
	if why := m.keepable(d, stage); why != nil {
		m.log.Info("not keeping the early output: "+why.Error(), "job", j.ID)
		if err := m.discard(ctx, j.ID); err != nil {
			return "", false, err
		}
		return "", false, nil
	}
	links, err := m.loadLinks(ctx, j.ID)
	if err != nil {
		return "", false, err
	}
	want := map[string]fileID{}
	if err := filepath.WalkDir(stage, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		fi, err := e.Info()
		if err != nil || !fi.Mode().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(stage, p)
		if err != nil {
			return err
		}
		id, _ := idOf(fi)
		want[rel] = id
		return nil
	}); err != nil {
		return "", false, err
	}
	// Links whose file is no longer part of the output go (renamed by
	// clean-up, removed as a sample, replaced by a repair).
	for _, l := range links {
		if id, in := want[l.rel]; !in || id != l.id {
			removeLink(d.dir, l.rel, l.id)
		}
	}
	var made []string
	undo := func() {
		for i := len(made) - 1; i >= 0; i-- {
			_ = os.Remove(made[i])
		}
	}
	for rel, id := range want {
		to := filepath.Join(d.dir, rel)
		if fi, err := os.Lstat(to); err == nil {
			if got, _ := idOf(fi); got == id {
				continue
			}
			undo()
			return "", false, fmt.Errorf("the output folder already holds a different file %q that gonzbd did not link", rel)
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil { //nolint:gosec // output must be readable by other tools
			undo()
			return "", false, err
		}
		if err := os.Link(filepath.Join(stage, rel), to); err != nil {
			undo()
			return "", false, err
		}
		made = append(made, to)
	}
	if o.Ownership != nil {
		if own := o.Ownership(); own != nil {
			res, err := storage.ApplyOwnership(d.dir, *own)
			if err != nil {
				undo()
				return "", false, err
			}
			if o.OnOwnership != nil {
				o.OnOwnership(res)
			}
		}
	}
	// The files of the output, linked here and in stage, are on the disk
	// before the job is recorded as published.
	if err := storage.SyncTree(ctx, stage, o); err != nil {
		undo()
		return "", false, err
	}
	if o.BeforeCommit != nil {
		if err := o.BeforeCommit(d.dir); err != nil {
			undo()
			return "", false, err
		}
	}
	syncDir(d.dir)
	if err := m.forgetRows(ctx, j.ID); err != nil {
		return "", false, err
	}
	m.forget(j.ID)
	return d.dir, true, nil
}

// keepable says why the early output folder cannot be the published output.
func (m *Manager) keepable(d dirRow, stage string) error {
	fi, err := os.Lstat(d.dir)
	if err != nil || !fi.IsDir() {
		return fmt.Errorf("the output folder %s is gone", d.dir)
	}
	if got, _ := idOf(fi); got != d.id {
		return fmt.Errorf("the output folder %s is not the one that was made", d.dir)
	}
	return storage.CheckHardLinks(m.dev, stage, m.o.Folders.Complete(), d.dir)
}

func syncDir(p string) {
	if f, err := os.Open(p); err == nil { //nolint:gosec // the job's output folder
		_ = f.Sync()
		_ = f.Close()
	}
}
