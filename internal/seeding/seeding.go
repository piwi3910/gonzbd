// Package seeding keeps finished torrents uploading (GONZBD-229, GONZBD-ADR-19).
//
// A torrent job is published like any other job: post-processing runs on links to its files (or on
// copies, across filesystems) and the output goes to the complete folder. What differs is the job's
// own folder. It is not deleted after the publish: the files stay where the download left them, in
// the incomplete folder below the job's id, and the torrent client keeps uploading them. They stay
// byte for byte what the torrent names, because nothing but the torrent client ever writes there:
// the published output is a hard link to each file (so the data is on the disk once) or a copy, and
// the stages that rename or repair files in place do not run for a job that seeds.
//
// Seeding ends when the ratio (uploaded / bytes of the selected files) or the seed time (since the
// publish) of the job's category, else the global one, is reached, or when the user stops it. Then,
// in this order, the torrent is stopped, the job's own folder is removed (the published copy is a
// different name for the data and stays) and the job is marked done seeding. Only root/<job id> of
// the incomplete folder is ever removed (storage.RemoveJobDir).
//
// The job counts as completed from the moment it is published. Whether it seeds is a record beside
// it (job.Seed), not a state of its own: the rest of Gonzo, from the history to the integrations,
// sees an ordinary completed job.
package seeding

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/piwi3910/gonzo/internal/categories"
	"github.com/piwi3910/gonzo/internal/job"
	"github.com/piwi3910/gonzo/internal/settings"
	"github.com/piwi3910/gonzo/internal/storage"
	"github.com/piwi3910/gonzo/internal/torrentdl"
)

// Policy is what applies to one job: whether it seeds and when it stops.
type Policy struct {
	Enabled bool
	// Ratio is the uploaded / size at which seeding stops; 0 is no ratio limit.
	Ratio float64
	// Minutes is how long after the publish seeding stops; 0 is no time limit.
	Minutes int
}

// PolicyFor resolves the policy of a job of category c: the category's limit where it has one, else
// the global default. A limit of 0 is "none" at either level, so a category can lift a global limit.
func PolicyFor(g settings.SeedingDefaults, c categories.Category) Policy {
	p := Policy{Enabled: g.Enabled, Ratio: g.Ratio, Minutes: g.Minutes}
	if c.SeedRatio != nil {
		p.Ratio = *c.SeedRatio
	}
	if c.SeedMinutes != nil {
		p.Minutes = *c.SeedMinutes
	}
	return p
}

// Downloader is the part of the torrent downloader the manager uses.
type Downloader interface {
	Seed(ctx context.Context, req torrentdl.SeedRequest) (torrentdl.SeedResult, error)
	// Forget removes the state of the verified pieces of a job.
	Forget(id string) error
}

// Options configure a Manager.
type Options struct {
	Jobs     *job.Repo
	Torrents Downloader
	// Folders names the incomplete folders, the only place a job's seeding files are ever removed from.
	Folders *storage.Folders
	// Policy returns the policy that applies to j; it is read at every check, so a changed setting or
	// category limit applies to jobs that already seed. Nil: seeding is on without limits.
	Policy func(ctx context.Context, j job.Job) Policy
	// Limits returns the limits of the torrent client (bandwidth_limit.torrent); nil is none.
	Limits func() torrentdl.Limits
	// OnTick, when set, is called with the job at every check (see Interval), so the upload numbers
	// of a seeding torrent reach the live events (GONZBD-309). The event bus coalesces what it publishes.
	OnTick func(j job.Job)
	// OnGoal, when set, is called once for a seed that ended because its ratio or time goal was reached
	// (GONZBD-327), after the end is recorded, so a restart never tells it twice. A seed the user
	// stopped, a deleted job or missing files is not a goal reached.
	OnGoal func(Goal)
	// Paused reports that uploading is paused (GONZBD-312). Nothing is stopped here, the torrent client
	// does not upload while it holds (torrentdl.Options.UploadPaused); the manager only leaves the
	// time of the pause out of the seed time. Nil is never paused.
	Paused func() bool
	// Interval is how often the limits are checked (default 10s).
	Interval time.Duration
	// RecordEvery is how often the uploaded total is written to the database (default 30s); it is
	// also written when seeding ends or the manager stops.
	RecordEvery time.Duration
	Now         func() time.Time
	Logger      *slog.Logger
}

// Goal is a seed that reached its goal.
type Goal struct {
	JobID string
	Name  string
	// Reason is job.SeedReasonRatio or job.SeedReasonTime.
	Reason string
	// Ratio is what was uploaded over the size of the torrent; Minutes how long it seeded.
	Ratio    float64
	Minutes  int
	Uploaded int64
}

// Live is the state of a torrent that seeds right now.
type Live struct {
	Uploaded int64
	Size     int64
	Peers    int
	Checking bool
	// Paused is true while uploading is paused.
	Paused bool
}

// Manager runs the seeding of the finished torrents. Create it with New.
type Manager struct {
	o   Options
	log *slog.Logger
	ctx context.Context //nolint:containedctx // the lifetime of every seeding goroutine
	wg  sync.WaitGroup

	mu      sync.Mutex
	running map[string]*seed
}

// seed is one job that seeds right now.
type seed struct {
	cancel context.CancelCauseFunc
	done   chan struct{}
	mu     sync.Mutex
	live   Live
}

// stop is the cause of a seed that was ended by the user.
type stop struct{ remove bool }

func (stop) Error() string { return "seeding stopped by the user" }

// New returns a Manager whose seeding goroutines end with ctx. Start resumes the jobs that were
// seeding.
func New(ctx context.Context, o Options) *Manager {
	if o.Interval <= 0 {
		o.Interval = 10 * time.Second
	}
	if o.RecordEvery <= 0 {
		o.RecordEvery = 30 * time.Second
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	return &Manager{o: o, log: o.Logger, ctx: ctx, running: map[string]*seed{}}
}

// Wait returns when every seeding goroutine has ended (after the context given to New is done).
func (m *Manager) Wait() { m.wg.Wait() }

func (m *Manager) policy(ctx context.Context, j job.Job) Policy {
	if m.o.Policy == nil {
		return Policy{Enabled: true}
	}
	return m.o.Policy(ctx, j)
}

// Policy is the policy that applies to j now.
func (m *Manager) Policy(ctx context.Context, j job.Job) Policy { return m.policy(ctx, j) }

// Keeps reports whether j seeds once it is published: a torrent job whose policy has seeding on.
// The publish step calls it to decide whether the job's own folder stays.
func (m *Manager) Keeps(ctx context.Context, j job.Job) bool {
	return m != nil && j.Kind == job.KindTorrent && m.policy(ctx, j).Enabled
}

// Begin records that j seeds from dir and starts uploading. It is called once the output is
// published; the record is durable before it returns. size is the bytes of the selected files.
func (m *Manager) Begin(ctx context.Context, j job.Job, dir string, size int64) error {
	if err := m.o.Jobs.StartSeed(ctx, j.ID, dir, size); err != nil {
		return err
	}
	rec, err := m.o.Jobs.Seed(ctx, j.ID)
	if err != nil {
		return err
	}
	if rec.State == job.SeedSeeding {
		m.launch(rec)
	}
	return nil
}

// Start resumes every job that was seeding when Gonzo stopped: its files are in its folder and the
// state of its verified pieces in the state directory (or the pieces are hashed again).
func (m *Manager) Start(ctx context.Context) error {
	recs, err := m.o.Jobs.Seeds(ctx, job.SeedSeeding)
	if err != nil {
		return err
	}
	for _, rec := range recs {
		m.launch(rec)
	}
	return nil
}

func (m *Manager) launch(rec job.Seed) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.running[rec.JobID]; ok || m.ctx.Err() != nil {
		return
	}
	ctx, cancel := context.WithCancelCause(m.ctx)
	s := &seed{cancel: cancel, done: make(chan struct{}), live: Live{Uploaded: rec.Uploaded, Size: rec.Size}}
	m.running[rec.JobID] = s
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		defer close(s.done)
		m.run(ctx, s, rec)
		cancel(nil)
		m.mu.Lock()
		delete(m.running, rec.JobID)
		m.mu.Unlock()
	}()
}

// ending says why a seed stopped.
type ending struct{ reason string }

func (m *Manager) run(ctx context.Context, s *seed, rec job.Seed) {
	var end ending
	lastRecord := m.o.Now()
	// The time seeding was paused since the publish; it does not count toward the seed time. An
	// interval counts as paused when uploading was paused at either end of it, so a goal is never
	// reached early by a pause that began or ended between two checks.
	pausedFor := time.Duration(rec.PausedSeconds) * time.Second
	// Seed time (GONZBD-324) counts the gaps between checks, but not a gap longer than a few checks (the
	// torrent was held, the network path was down) and not a gap that was paused (GONZBD-312): nothing
	// was uploaded in either.
	lastCheck, wasPaused, unrecorded := m.o.Now(), false, time.Duration(0)
	maxGap := 3*m.o.Interval + 5*time.Second // the loop of the client may check a little late
	recordSeconds := func(ctx context.Context) {
		if secs := int64(unrecorded / time.Second); secs > 0 {
			if err := m.o.Jobs.AddSeedSeconds(ctx, rec.JobID, secs); err != nil {
				m.log.Warn("seeding: recording the seed time", "job", rec.JobID, "err", err)
				return
			}
			unrecorded -= time.Duration(secs) * time.Second
		}
	}
	tick := func(st torrentdl.SeedStats) bool {
		now := m.o.Now()
		paused := m.o.Paused != nil && m.o.Paused()
		if d := now.Sub(lastCheck); d > 0 {
			switch {
			case paused || wasPaused:
				pausedFor += d
			case d <= maxGap:
				unrecorded += d
			}
		}
		lastCheck, wasPaused = now, paused
		s.mu.Lock()
		s.live = Live{Uploaded: st.Uploaded, Size: rec.Size, Peers: st.Peers, Checking: st.Checking, Paused: paused}
		s.mu.Unlock()
		if now.Sub(lastRecord) >= m.o.RecordEvery {
			lastRecord = now
			recordSeconds(context.WithoutCancel(ctx))
			m.record(ctx, rec.JobID, st.Uploaded, pausedFor)
		}
		j, err := m.o.Jobs.Get(ctx, rec.JobID)
		if errors.Is(err, job.ErrNotFound) {
			end.reason = job.SeedReasonRemoved
			return true
		}
		if err != nil {
			return false
		}
		if m.o.OnTick != nil {
			m.o.OnTick(j)
		}
		return m.limitReached(ctx, j, rec, st, pausedFor, &end)
	}
	res, err := m.o.Torrents.Seed(ctx, torrentdl.SeedRequest{
		JobID: rec.JobID, Dir: rec.Dir, Uploaded: rec.Uploaded, Limits: m.o.Limits, Interval: m.o.Interval, Tick: tick,
	})
	bg := context.WithoutCancel(ctx)
	// The time since the last check was seeding too, unless uploading was paused.
	if now := m.o.Now(); now.Sub(lastCheck) <= maxGap && !wasPaused && !(m.o.Paused != nil && m.o.Paused()) {
		unrecorded += now.Sub(lastCheck)
	}
	recordSeconds(bg)
	var fe *torrentdl.FailError
	var user stop
	switch {
	case err == nil:
		m.finish(bg, rec, res.Uploaded, end.reason, true)
	case errors.As(context.Cause(ctx), &user):
		m.finish(bg, rec, res.Uploaded, job.SeedReasonUser, user.remove)
	case ctx.Err() != nil:
		// Gonzo is stopping: the job keeps seeding after the next start.
		m.record(bg, rec.JobID, res.Uploaded, pausedFor)
	case errors.As(err, &fe):
		m.log.Warn("seeding: the files cannot be seeded; ending", "job", rec.JobID, "err", fe)
		m.finish(bg, rec, res.Uploaded, job.SeedReasonMissing, false)
	case errors.Is(err, job.ErrNotFound):
		m.finish(bg, rec, res.Uploaded, job.SeedReasonRemoved, true)
	default:
		m.log.Error("seeding: failed; ending", "job", rec.JobID, "err", err)
		m.finish(bg, rec, res.Uploaded, job.SeedReasonMissing, false)
	}
}

// record writes the upload total and the paused time of a seed.
func (m *Manager) record(ctx context.Context, id string, uploaded int64, pausedFor time.Duration) {
	ctx = context.WithoutCancel(ctx)
	if err := m.o.Jobs.SetSeedUploaded(ctx, id, uploaded); err != nil {
		m.log.Warn("seeding: recording the upload", "job", id, "err", err)
	}
	if err := m.o.Jobs.SetSeedPaused(ctx, id, int64(pausedFor/time.Second)); err != nil {
		m.log.Warn("seeding: recording the paused time", "job", id, "err", err)
	}
}

// limitReached reports whether the policy of j says this seed is over, and sets why. The seed time is
// the time since the publish less pausedFor.
func (m *Manager) limitReached(ctx context.Context, j job.Job, rec job.Seed, st torrentdl.SeedStats, pausedFor time.Duration, end *ending) bool {
	if _, err := os.Lstat(rec.Dir); errors.Is(err, fs.ErrNotExist) {
		end.reason = job.SeedReasonMissing // someone removed the folder: nothing is left to upload
		return true
	}
	if st.Checking {
		return false
	}
	p := m.policy(ctx, j)
	if p.Ratio > 0 && rec.Size > 0 && float64(st.Uploaded)/float64(rec.Size) >= p.Ratio {
		end.reason = job.SeedReasonRatio
		return true
	}
	if p.Minutes > 0 && m.o.Now().Sub(rec.StartedAt)-pausedFor >= time.Duration(p.Minutes)*time.Minute {
		end.reason = job.SeedReasonTime
		return true
	}
	return false
}

// finish is the end of a seed: the torrent is stopped already; the job's own folder goes (when
// remove is set; a job deleted from the history has nobody left to keep it for), then the state of its pieces, then the record says it is done.
func (m *Manager) finish(ctx context.Context, rec job.Seed, uploaded int64, reason string, remove bool) {
	if remove {
		if err := m.removeFiles(rec.JobID); err != nil {
			// The files stay; the job is still marked done, and the user can remove the folder.
			m.log.Warn("seeding: removing the seeding copy", "job", rec.JobID, "err", err)
		}
	}
	if err := m.o.Torrents.Forget(rec.JobID); err != nil {
		m.log.Warn("seeding: removing the state of the pieces", "job", rec.JobID, "err", err)
	}
	if err := m.o.Jobs.EndSeed(ctx, rec.JobID, uploaded, reason); err != nil {
		m.log.Error("seeding: recording the end", "job", rec.JobID, "err", err)
		return
	}
	m.log.Info("seeding ended", "job", rec.JobID, "reason", reason, "uploaded", uploaded, "files_removed", remove)
	if m.o.OnGoal != nil && (reason == job.SeedReasonRatio || reason == job.SeedReasonTime) {
		g := Goal{JobID: rec.JobID, Reason: reason, Uploaded: uploaded, Minutes: int(m.o.Now().Sub(rec.StartedAt) / time.Minute)}
		if rec.Size > 0 {
			g.Ratio = float64(uploaded) / float64(rec.Size)
		}
		if j, err := m.o.Jobs.Get(ctx, rec.JobID); err == nil {
			g.Name = j.Name
		}
		m.o.OnGoal(g)
	}
}

// removeFiles removes the job's own folder from every incomplete folder; nothing else.
func (m *Manager) removeFiles(id string) error {
	if m.o.Folders == nil {
		return errors.New("no incomplete folder is configured")
	}
	var errs []error
	for _, root := range m.o.Folders.IncompleteRoots() {
		if err := storage.RemoveJobDir(root, id); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// ErrNotSeeding means the job has no seeding copy to stop or remove.
var ErrNotSeeding = errors.New("seeding: the job does not seed")

// Stop ends the seeding of job id on the user's request and, when remove is set, removes the job's
// seeding copy (its own folder in the incomplete folder; the published output stays). For a job that
// stopped seeding but whose folder is still there, it removes the folder.
func (m *Manager) Stop(ctx context.Context, id string, remove bool) error {
	rec, err := m.o.Jobs.Seed(ctx, id)
	if errors.Is(err, job.ErrNoSeed) {
		return ErrNotSeeding
	}
	if err != nil {
		return err
	}
	m.mu.Lock()
	s := m.running[id]
	m.mu.Unlock()
	if s != nil {
		s.cancel(stop{remove: remove})
		select {
		case <-s.done:
		case <-ctx.Done():
			return ctx.Err()
		}
		return nil
	}
	if rec.State == job.SeedSeeding {
		// Not running (the manager has not started it, or it is not allowed to): record the end here.
		m.finish(ctx, rec, rec.Uploaded, job.SeedReasonUser, remove)
		return nil
	}
	if remove {
		return m.removeFiles(id)
	}
	return nil
}

// Live returns the state of job id while it seeds.
func (m *Manager) Live(id string) (Live, bool) {
	m.mu.Lock()
	s := m.running[id]
	m.mu.Unlock()
	if s == nil {
		return Live{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.live, true
}

// Active is the number of torrents that seed right now.
func (m *Manager) Active() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.running)
}
