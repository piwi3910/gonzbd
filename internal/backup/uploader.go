package backup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/piwi3910/gonzbd/internal/backup/remote"
	"github.com/piwi3910/gonzbd/internal/redact"
)

// Report is what the uploader tells the rest of the application after it
// copied a backup to a destination, or failed to.
type Report struct {
	Destination Destination
	File        string
	Bytes       int64
	// Err is nil for a success. It is already scrubbed of the destination's
	// credentials.
	Err error
	// Removed is how many old backups retention deleted from the destination.
	Removed int
	// Attempts is how many tries the upload took.
	Attempts int
}

// UploaderOptions configure an Uploader.
type UploaderOptions struct {
	Service *Service
	Dests   *Destinations
	Logger  *slog.Logger
	Now     func() time.Time
	// Env supplies the outbound proxy and timeouts for HTTP destinations.
	Env func() remote.Env
	// Open connects to a destination; nil is remote.Open.
	Open func(ctx context.Context, kind string, c remote.Config, s remote.Secrets, env remote.Env) (remote.Backend, error)
	// Report receives every finished upload (activity log, notifications).
	Report func(ctx context.Context, r Report)
	// Backoff is the wait before each retry of a failed upload; its length
	// is the number of retries. Nil means 5 seconds, 30 seconds, 2 minutes.
	Backoff []time.Duration
	// Every is how often missing uploads are looked for; zero means 15 minutes.
	Every time.Duration
	// UploadTimeout bounds one attempt; zero means 3 hours.
	UploadTimeout time.Duration
	// Parallel is how many destinations are served at once; zero means 3.
	Parallel int
}

// Uploader copies every backup to every enabled destination, in the
// background and in the main process: a worker started by Run wakes when a
// backup is written (Kick), at a bounded interval, and on request. It never
// blocks the backup that triggered it, startup, or the download pipeline.
//
// What is uploaded is decided by the database, not by memory: a backup that
// has no row in backup_uploads for a destination is missing there, so a
// restart, an unreachable destination or a failed round are all made up for
// at the next one. Only backups written after the destination was added are
// sent on their own; older ones are sent on request.
type Uploader struct {
	o    UploaderOptions
	kick chan struct{}

	mu      sync.Mutex
	manual  []manualReq
	retryAt map[string]time.Time // destination id + "/" + name -> earliest next try
	fails   map[string]int
	running map[string]bool // destination id -> a round is serving it
}

type manualReq struct{ dest, name string }

// NewUploader returns an Uploader; Run starts it.
func NewUploader(o UploaderOptions) *Uploader {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Open == nil {
		o.Open = remote.Open
	}
	if o.Env == nil {
		o.Env = func() remote.Env { return remote.Env{} }
	}
	if o.Backoff == nil {
		o.Backoff = []time.Duration{5 * time.Second, 30 * time.Second, 2 * time.Minute}
	}
	if o.Every <= 0 {
		o.Every = 15 * time.Minute
	}
	if o.UploadTimeout <= 0 {
		o.UploadTimeout = 3 * time.Hour
	}
	if o.Parallel <= 0 {
		o.Parallel = 3
	}
	return &Uploader{o: o, kick: make(chan struct{}, 1), retryAt: map[string]time.Time{}, fails: map[string]int{}, running: map[string]bool{}}
}

// Kick asks the worker to look for backups to upload. It never blocks.
func (u *Uploader) Kick() {
	select {
	case u.kick <- struct{}{}:
	default:
	}
}

// UploadNow queues an upload of one backup (the newest when name is empty) to
// one destination, whether or not it was sent before.
func (u *Uploader) UploadNow(destID, name string) {
	u.mu.Lock()
	u.manual = append(u.manual, manualReq{destID, name})
	u.mu.Unlock()
	u.Kick()
}

// Run serves until ctx ends. The first round waits a little so that start-up
// is not shared with an upload.
func (u *Uploader) Run(ctx context.Context, startDelay time.Duration) {
	t := time.NewTimer(startDelay)
	defer t.Stop()
	tick := time.NewTicker(u.o.Every)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-tick.C:
		case <-u.kick:
		}
		u.Round(ctx)
	}
}

// Round looks once for backups to upload and uploads them.
func (u *Uploader) Round(ctx context.Context) {
	dests, err := u.o.Dests.List(ctx)
	if err != nil {
		u.o.Logger.Warn("backup upload: listing destinations", "err", err)
		return
	}
	u.mu.Lock()
	manual := u.manual
	u.manual = nil
	u.mu.Unlock()
	sem := make(chan struct{}, u.o.Parallel)
	var wg sync.WaitGroup
	for _, d := range dests {
		var mine []manualReq
		for _, m := range manual {
			if m.dest == d.ID {
				mine = append(mine, m)
			}
		}
		if !d.Enabled && len(mine) == 0 {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			u.serve(ctx, d, mine)
		}()
	}
	wg.Wait()
}

// eligible says whether an automatic upload of a backup of this kind goes to d.
func eligible(d Destination, k Kind) bool {
	return k != KindBeforeUpgrade || d.BeforeUpgrade
}

func (u *Uploader) serve(ctx context.Context, d Destination, manual []manualReq) {
	u.mu.Lock()
	if u.running[d.ID] {
		u.mu.Unlock()
		return
	}
	u.running[d.ID] = true
	u.mu.Unlock()
	defer func() {
		u.mu.Lock()
		delete(u.running, d.ID)
		u.mu.Unlock()
	}()

	items, err := u.o.Service.List()
	if err != nil {
		u.o.Logger.Warn("backup upload: listing the local backups", "err", err)
		return
	}
	var todo []Item
	for _, m := range manual {
		for _, it := range items { // items are newest first
			if m.name == "" || it.Name == m.name {
				todo = append(todo, it)
				break
			}
		}
	}
	if d.Enabled {
		done, err := u.o.Dests.uploaded(ctx, d.ID)
		if err != nil {
			u.o.Logger.Warn("backup upload: reading what was uploaded", "err", err)
			return
		}
		now := u.o.Now()
		var auto []Item
		for _, it := range items {
			if done[it.Name] || !eligible(d, it.Kind) || it.CreatedAt.Before(d.CreatedAt) {
				continue
			}
			u.mu.Lock()
			wait := u.retryAt[d.ID+"/"+it.Name]
			u.mu.Unlock()
			if now.Before(wait) {
				continue
			}
			auto = append(auto, it)
		}
		slices.Reverse(auto) // oldest first, so the newest ends as the latest result
		todo = append(todo, auto...)
	}
	seen := map[string]bool{}
	for _, it := range todo {
		if seen[it.Name] || ctx.Err() != nil {
			continue
		}
		seen[it.Name] = true
		if !u.upload(ctx, d, it) {
			return // the destination is not working; the next round tries again
		}
	}
}

// scrub removes the destination's credentials from err's text.
func scrub(err error, s remote.Secrets) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	for _, v := range s.Values() {
		if len(v) >= 3 {
			msg = strings.ReplaceAll(msg, v, redact.Mask)
		}
	}
	return errors.New(redact.String(msg))
}

// upload sends one backup with retries, records the result, applies
// retention and reports. It returns whether the upload worked.
func (u *Uploader) upload(ctx context.Context, d Destination, it Item) bool {
	start := u.o.Now()
	var err error
	attempts := 0
	for try := 0; ; try++ {
		attempts++
		err = u.attempt(ctx, d, it)
		if err == nil || ctx.Err() != nil || try >= len(u.o.Backoff) {
			break
		}
		var fe *remote.FieldError
		if errors.As(err, &fe) {
			break // a setting is wrong; retrying cannot help
		}
		u.o.Logger.Warn("backup upload failed, retrying", "destination", d.Name, "file", it.Name, "attempt", attempts, "err", scrub(err, d.Secrets))
		select {
		case <-ctx.Done():
		case <-time.After(u.o.Backoff[try]):
		}
	}
	rep := Report{Destination: d, File: it.Name, Bytes: it.Size, Attempts: attempts}
	key := d.ID + "/" + it.Name
	res := Result{At: u.o.Now().UTC(), File: it.Name, Bytes: it.Size, Millis: u.o.Now().Sub(start).Milliseconds()}
	rctx := context.WithoutCancel(ctx)
	if err != nil {
		if ctx.Err() != nil {
			return false // shutting down: not a failure of the destination
		}
		err = scrub(err, d.Secrets)
		res.Status, res.Error = ResultFailed, err.Error()
		rep.Err = err
		u.mu.Lock()
		n := u.fails[key] + 1
		u.fails[key] = n
		u.retryAt[key] = u.o.Now().Add(min(time.Duration(n)*u.o.Every, 6*time.Hour))
		first := n == 1
		u.mu.Unlock()
		u.o.Logger.Error("backup upload failed", "destination", d.Name, "kind", d.Kind, "file", it.Name, "err", err)
		if err := u.o.Dests.SetResult(rctx, d.ID, res); err != nil {
			u.o.Logger.Warn("backup upload: recording the result", "err", err)
		}
		if first && u.o.Report != nil { // tell once per backup, not at every retry round
			u.o.Report(rctx, rep)
		}
		return false
	}
	u.mu.Lock()
	delete(u.fails, key)
	delete(u.retryAt, key)
	u.mu.Unlock()
	if err := u.o.Dests.markUploaded(rctx, d.ID, it.Name, it.Size); err != nil {
		u.o.Logger.Warn("backup upload: recording the upload", "err", err)
	}
	res.Status = ResultOK
	if d.KeepCount > 0 || d.KeepDays > 0 {
		n, rerr := u.applyRetention(rctx, d, it.Name)
		rep.Removed = n
		if rerr != nil {
			// The backup is there; a retention problem is worth a warning, not a failed upload.
			u.o.Logger.Warn("backup upload: retention", "destination", d.Name, "err", scrub(rerr, d.Secrets))
		}
	}
	if err := u.o.Dests.SetResult(rctx, d.ID, res); err != nil {
		u.o.Logger.Warn("backup upload: recording the result", "err", err)
	}
	u.o.Logger.Info("backup uploaded", "destination", d.Name, "kind", d.Kind, "file", it.Name, "bytes", it.Size, "removed_old", rep.Removed)
	if u.o.Report != nil {
		u.o.Report(rctx, rep)
	}
	return true
}

func (u *Uploader) attempt(ctx context.Context, d Destination, it Item) error {
	ctx, cancel := context.WithTimeout(ctx, u.o.UploadTimeout)
	defer cancel()
	p, err := u.o.Service.Path(it.Name)
	if err != nil {
		return err
	}
	f, err := os.Open(p) //nolint:gosec // a validated name inside the backup directory
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	b, err := u.o.Open(ctx, d.Kind, d.Config, d.Secrets, u.o.Env())
	if err != nil {
		return err
	}
	defer func() { _ = b.Close() }()
	if err := b.Put(ctx, it.Name, f); err != nil {
		return err
	}
	// The file is there under its final name; confirm its size.
	es, err := b.List(ctx)
	if err != nil {
		return fmt.Errorf("checking the upload: %w", err)
	}
	for _, e := range es {
		if e.Name == it.Name {
			if e.Size != 0 && e.Size != it.Size {
				return fmt.Errorf("the destination holds %d bytes of %s, expected %d", e.Size, it.Name, it.Size)
			}
			return nil
		}
	}
	return fmt.Errorf("%s is not in the destination's listing after the upload", it.Name)
}

// stampOf returns the time a backup name carries.
func stampOf(name string) (time.Time, bool) {
	m := nameRE.FindStringSubmatch(name)
	if m == nil {
		return time.Time{}, false
	}
	t, err := time.Parse("20060102T150405Z", m[2])
	return t, err == nil
}

// applyRetention deletes the destination's own backups that fall outside the
// retention: a backup is kept when it is among the newest KeepCount or newer
// than KeepDays days (when both are set, either keeps it), and the newest
// backup and justUploaded are always kept. Only files whose names are
// gonzbd's backup names are looked at; the backup made before an upgrade is
// never deleted, as it is not locally. It returns how many were deleted.
func (u *Uploader) applyRetention(ctx context.Context, d Destination, justUploaded string) (int, error) {
	b, err := u.o.Open(ctx, d.Kind, d.Config, d.Secrets, u.o.Env())
	if err != nil {
		return 0, err
	}
	defer func() { _ = b.Close() }()
	return Retain(ctx, b, d, justUploaded, u.o.Now(), u.o.Logger)
}

// Retain applies d's retention to the backups in b. See applyRetention.
func Retain(ctx context.Context, b remote.Backend, d Destination, keep string, now time.Time, log *slog.Logger) (int, error) {
	if d.KeepCount <= 0 && d.KeepDays <= 0 {
		return 0, nil // no retention set: keep everything
	}
	es, err := b.List(ctx)
	if err != nil {
		return 0, err
	}
	type cand struct {
		name  string
		stamp time.Time
	}
	var cands []cand
	for _, e := range es {
		if !ValidName(e.Name) || kindOf(e.Name) == KindBeforeUpgrade {
			continue
		}
		if t, ok := stampOf(e.Name); ok {
			cands = append(cands, cand{e.Name, t})
		}
	}
	slices.SortFunc(cands, func(a, c cand) int {
		if x := c.stamp.Compare(a.stamp); x != 0 {
			return x
		}
		return strings.Compare(c.name, a.name)
	})
	removed := 0
	var firstErr error
	for i, c := range cands {
		if i == 0 || c.name == keep {
			continue
		}
		keepIt := false
		if d.KeepCount > 0 && i < d.KeepCount {
			keepIt = true
		}
		if d.KeepDays > 0 && c.stamp.After(now.Add(-time.Duration(d.KeepDays)*24*time.Hour)) {
			keepIt = true
		}
		if keepIt {
			continue
		}
		if err := b.Remove(ctx, c.name); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("deleting %s: %w", c.name, err)
			}
			continue
		}
		removed++
		if log != nil {
			log.Info("backup retention: deleted an old backup", "destination", d.Name, "file", c.name)
		}
	}
	return removed, firstErr
}

// RemoteItem is a backup found on a destination.
type RemoteItem struct {
	Name      string    `json:"name"`
	Kind      Kind      `json:"kind"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"created_at"`
	// Local says a backup of that name is already in the local backup folder.
	Local bool `json:"local"`
}

func (u *Uploader) open(ctx context.Context, id string) (Destination, remote.Backend, error) {
	d, err := u.o.Dests.Get(ctx, id)
	if err != nil {
		return d, nil, err
	}
	b, err := u.o.Open(ctx, d.Kind, d.Config, d.Secrets, u.o.Env())
	if err != nil {
		return d, nil, scrub(err, d.Secrets)
	}
	return d, b, nil
}

// ListRemote lists gonzbd's backups on the destination, newest first. Files
// that are not named like a backup are left out.
func (u *Uploader) ListRemote(ctx context.Context, id string) ([]RemoteItem, error) {
	d, b, err := u.open(ctx, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = b.Close() }()
	es, err := b.List(ctx)
	if err != nil {
		return nil, scrub(err, d.Secrets)
	}
	out := []RemoteItem{}
	for _, e := range es {
		t, ok := stampOf(e.Name)
		if !ok {
			continue
		}
		_, perr := u.o.Service.Path(e.Name)
		out = append(out, RemoteItem{Name: e.Name, Kind: kindOf(e.Name), Size: e.Size, CreatedAt: t, Local: perr == nil})
	}
	slices.SortFunc(out, func(a, c RemoteItem) int {
		if x := c.CreatedAt.Compare(a.CreatedAt); x != 0 {
			return x
		}
		return strings.Compare(c.Name, a.Name)
	})
	return out, nil
}

// Fetch copies the backup name from the destination into the local backup
// folder, where the normal restore flow (compare, restore, the backup key or
// passphrase for its secrets) takes over. A backup of that name already in
// the folder is left as it is. The file is checked (manifest, gzip) before it
// appears under its name.
func (u *Uploader) Fetch(ctx context.Context, id, name string) (Item, error) {
	if !ValidName(name) {
		return Item{}, ErrBadName
	}
	d, b, err := u.open(ctx, id)
	if err != nil {
		return Item{}, err
	}
	defer func() { _ = b.Close() }()
	if _, err := u.o.Service.Path(name); err == nil {
		return u.o.Service.Item(name)
	}
	rc, err := b.Open(ctx, name)
	if err != nil {
		return Item{}, scrub(fmt.Errorf("opening %s: %w", name, err), d.Secrets)
	}
	defer func() { _ = rc.Close() }()
	it, err := u.o.Service.Adopt(name, rc)
	if err != nil {
		return Item{}, scrub(err, d.Secrets)
	}
	u.o.Logger.Info("backup fetched from a destination", "destination", d.Name, "file", name)
	return it, nil
}

// Test connects to a destination described by d (not stored) and runs the
// write, read back and delete probe. observed collects the SSH host key or
// TLS certificate fingerprint the server presented.
func (u *Uploader) Test(ctx context.Context, d Destination) (steps []remote.Step, observed map[string]string, err error) {
	if err := d.ValidateSettings(); err != nil {
		return nil, nil, err
	}
	observed = map[string]string{}
	env := u.o.Env()
	env.AcceptUnpinned = true
	env.Observed = func(kind, fp string) { observed[kind] = fp }
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	b, err := u.o.Open(ctx, d.Kind, d.Config, d.Secrets, env)
	if err != nil {
		var fe *remote.FieldError
		if errors.As(err, &fe) {
			return nil, observed, err
		}
		return []remote.Step{{Name: "connect", Error: scrub(err, d.Secrets).Error()}}, observed, nil
	}
	defer func() { _ = b.Close() }()
	steps = remote.Probe(ctx, b)
	for i := range steps {
		if steps[i].Error != "" {
			steps[i].Error = scrub(errors.New(steps[i].Error), d.Secrets).Error()
		}
	}
	return steps, observed, nil
}

// ValidateSettings checks what a connection test needs: the settings, not the name.
func (d *Destination) ValidateSettings() error { return remote.Validate(d.Kind, d.Config, d.Secrets) }
