// Package directunpack extracts the archives of a job while the rest of the
// job is still downloading (GONZBD-ADR-4): multi-volume RAR sets, and 7z and
// ZIP sets (single, multi-volume 7z, spanned and byte-split ZIP).
//
// The Manager watches files complete (FileComplete). When the first volume of
// a set is done it starts an extract worker (a supervised subprocess,
// GONZBD-ADR-3) in direct mode into a staging directory inside the job
// directory. The worker asks for each later volume over the worker protocol's
// need/provide extension; the Manager answers as soon as the download engine
// reports the volume complete, blocking the request until then. A 7z or ZIP
// worker also asks for the last volume, which holds the archive's index, and
// the engine downloads that one first (internal/engine lastfirst.go); it then
// extracts each entry as soon as the volumes it lies in are in.
//
// Direct unpack is an optimisation, never a correctness path. Any problem (a
// CRC/corrupt error, a volume that never arrives, a missing or wrong
// password, a volume reported damaged, cancellation) stops it, removes its
// partial output and leaves DirectUnpacked false, so the normal extract stage
// runs after download and repair exactly as if direct unpack were disabled.
package directunpack

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/piwi3910/gonzbd/internal/lazyre"
	"github.com/piwi3910/gonzbd/internal/storage"
	"github.com/piwi3910/gonzbd/internal/volumeset"
	"github.com/piwi3910/gonzbd/internal/worker"
)

// StagingName is the directory, inside the job directory, that direct unpack
// extracts into.
const StagingName = "_unpacked"

// LinksName is the directory, inside the job directory, that holds links to
// volumes whose file on disk carries another name than the PAR2 set gives it.
const LinksName = ".gonzbd-dulinks"

// linkAs links the file at path under name in the links directory next to it
// and returns the link's path. A name that is not a plain file name is
// refused. The directory is made here, once (made says whether an earlier call
// did): one that already exists was not made by this code and is never used, so
// a download that carries the name is neither written into nor later removed.
func linkAs(path, name string, made bool) (link string, madeNow bool, err error) {
	base := filepath.Base(name)
	if base != name || base == "." || base == ".." || base == "" || strings.ContainsAny(base, "/\\") {
		return "", false, errors.New("not a plain file name")
	}
	dir := filepath.Join(filepath.Dir(path), LinksName)
	if !made {
		if err := os.Mkdir(dir, 0o750); err != nil {
			return "", false, err
		}
		madeNow = true
	}
	to := filepath.Join(dir, base)
	_ = os.Remove(to)
	if err := os.Link(path, to); err != nil {
		if err := os.Symlink(path, to); err != nil {
			return "", madeNow, err
		}
	}
	return to, madeNow, nil
}

// DefaultMaxConcurrent bounds jobs unpacking at once; further jobs simply
// fall back to normal extraction.
const DefaultMaxConcurrent = 2

// Options configures a Manager.
type Options struct {
	// Supervisor runs the extract workers. Its Exe must handle `extract`.
	Supervisor *worker.Supervisor
	// IncompleteDir is the directory holding job directories while they
	// download. Staging is created next to the first volume, inside the
	// job directory; the field is kept for the lead's wiring and logging.
	IncompleteDir string
	Logger        *slog.Logger
	// Enabled turns the whole feature on; a disabled Manager does nothing.
	Enabled bool
	// MaxConcurrent bounds simultaneous direct unpacks (DefaultMaxConcurrent
	// when <= 0).
	MaxConcurrent int
	// Archives says, when a job starts, whether its 7z and ZIP sets unpack
	// early too. Nil means they do. A job whose 7z and ZIP files are left to
	// the normal extract stage is not unpacked early as a whole, so RAR sets
	// that share the job are extracted by that stage as well.
	Archives func() bool
	// Durable, when set, remembers the files the extract worker fsynced (the
	// stamp it took after the fsync must still match), so publishing them does
	// not fsync them again.
	Durable *storage.DurableSet
}

// Manager coordinates direct unpack for all jobs. It is safe for concurrent
// use.
type Manager struct {
	o    Options
	log  *slog.Logger
	slot chan struct{}

	base     context.Context // parent of every job's context; Stop cancels it
	stopBase context.CancelFunc

	mu       sync.Mutex
	jobs     map[string]*job
	awaiting map[string]string // jobs whose own file names show no archive: password, until the PAR2 set names the files
}

// New returns a Manager.
func New(o Options) *Manager {
	l := o.Logger
	if l == nil {
		l = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	n := o.MaxConcurrent
	if n <= 0 {
		n = DefaultMaxConcurrent
	}
	base, stop := context.WithCancel(context.Background())
	return &Manager{o: o, log: l, slot: make(chan struct{}, n), base: base, stopBase: stop, jobs: map[string]*job{}, awaiting: map[string]string{}}
}

// Stop ends every direct unpack and waits for its workers to be gone, for
// shutdown. Nothing starts afterwards. The jobs stay registered, so a stage
// that waits for them gets its answer (no direct unpack result) and stops with
// its own context.
func (m *Manager) Stop() {
	m.stopBase()
	m.mu.Lock()
	ids := make([]string, 0, len(m.jobs))
	for id := range m.jobs {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		m.stop(id, false)
	}
}

type job struct {
	id       string
	password string
	sets     []*set
	inList   map[string]bool // lower-case base names of the NZB files
	// otherArchives is true when the job holds archives that are not part of
	// a RAR set this package handles, so it can never be "fully" unpacked.
	otherArchives bool
	// named is set for a job whose file names came from its PAR2 set
	// (obfuscated downloads): it can only be called fully unpacked when the
	// set accounts for every file (covered).
	named, covered bool
	dir            string // the job directory, once a file of it completed
	linksMade      bool   // this code made the links directory inside dir

	ctx    context.Context
	cancel context.CancelFunc

	mu        sync.Mutex
	completed map[string]string // lower-case base name -> path
	done      bool              // the download finished
	changed   chan struct{}     // closed and replaced on every state change
}

type set struct {
	first   string   // lower-case base name of the first volume
	volumes []string // 7z and ZIP: the volumes in reading order, last one holds the index; empty for RAR and single-file archives
	staging string
	state   setState
	files   []string
	ended   chan struct{} // closed when the worker task ended
}

type setState int

const (
	setIdle setState = iota
	setRunning
	setDone
	setFailed
)

var (
	partRE    = lazyre.New(`(?i)^(.*)\.part0*1\.rar$`)
	rarRE     = lazyre.New(`(?i)^(.*)\.rar$`)
	archiveRE = lazyre.New(`(?i)\.(rar|r\d\d|zip|z\d\d|7z|\d{3})$`)
)

// firstVolumes finds the first volume of every multi-volume RAR set in files
// and reports whether other archive files remain. Files in skip (lower-case
// names) belong to sets found another way and are not "other".
func firstVolumes(files []string, skip map[string]bool) (firsts []string, other bool) {
	have := map[string]bool{}
	for _, f := range files {
		have[strings.ToLower(f)] = true
	}
	claimed := map[string]bool{}
	for _, f := range files {
		lf := strings.ToLower(f)
		if m := partRE.FindStringSubmatch(f); m != nil {
			firsts = append(firsts, f)
			claimed[lf] = true
			next := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(m[1]) + `\.part\d+\.rar$`)
			for _, g := range files {
				if next.MatchString(g) {
					claimed[strings.ToLower(g)] = true
				}
			}
			continue
		}
		if m := rarRE.FindStringSubmatch(f); m != nil && have[strings.ToLower(m[1])+".r00"] {
			firsts = append(firsts, f)
			claimed[lf] = true
			vol := regexp.MustCompile(`(?i)^` + regexp.QuoteMeta(m[1]) + `\.r\d\d$`)
			for _, g := range files {
				if vol.MatchString(g) {
					claimed[strings.ToLower(g)] = true
				}
			}
		}
	}
	for _, f := range files {
		if archiveRE.MatchString(f) && !claimed[strings.ToLower(f)] && !skip[strings.ToLower(f)] {
			other = true
		}
	}
	return firsts, other
}

// StartJob registers a job and the names of all files its NZB will download.
// password is the job's known password, empty when none is known (encrypted
// archives then fall back to the normal stage). Calling it again for a known
// job replaces nothing and is a no-op.
func (m *Manager) StartJob(jobID string, files []string, password string) {
	if !m.o.Enabled {
		return
	}
	m.start(jobID, files, password, false)
}

// start registers the job when files hold a RAR set. A job whose files show
// none waits (when !named) for the names its PAR2 set gives them.
func (m *Manager) start(jobID string, files []string, password string, named bool) {
	var archives []volumeset.Set
	skip := map[string]bool{}
	if m.o.Archives == nil || m.o.Archives() {
		archives = volumeset.Find(files)
		for _, a := range archives {
			for _, v := range a.Volumes {
				skip[strings.ToLower(v)] = true
			}
		}
	}
	firsts, other := firstVolumes(files, skip)
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(firsts) == 0 && len(archives) == 0 {
		if !named {
			m.awaiting[jobID] = password
		}
		return
	}
	if _, ok := m.jobs[jobID]; ok {
		return
	}
	ctx, cancel := context.WithCancel(m.base)
	j := &job{
		id: jobID, password: password, otherArchives: other, named: named,
		ctx: ctx, cancel: cancel,
		inList: map[string]bool{}, completed: map[string]string{}, changed: make(chan struct{}),
	}
	for _, f := range files {
		j.inList[strings.ToLower(filepath.Base(f))] = true
	}
	for _, f := range firsts {
		j.sets = append(j.sets, &set{first: strings.ToLower(filepath.Base(f))})
	}
	for _, a := range archives {
		st := &set{first: strings.ToLower(filepath.Base(a.First()))}
		if len(a.Volumes) > 1 {
			st.volumes = a.Volumes
		}
		j.sets = append(j.sets, st)
	}
	m.jobs[jobID] = j
}

// Names tells the manager the names the PAR2 set gives the files of a job
// whose own file names showed no archive (an obfuscated download). When they
// reveal a RAR set, it is unpacked from the volumes as they finish, each seen
// under its real name through a link inside the job directory. Without a prior
// StartJob call for the job it does nothing.
func (m *Manager) Names(jobID string, names []string) {
	m.mu.Lock()
	pw, ok := m.awaiting[jobID]
	delete(m.awaiting, jobID)
	m.mu.Unlock()
	if ok {
		m.start(jobID, names, pw, true)
	}
}

// Covered says, when the download of a job whose names came from its PAR2
// set ended, whether the set accounted for every file of the job. If it did
// not, an archive the set does not know may be among the files, and the
// normal extraction runs after all.
func (m *Manager) Covered(jobID string, all bool) {
	m.mu.Lock()
	j := m.jobs[jobID]
	m.mu.Unlock()
	if j == nil {
		return
	}
	j.mu.Lock()
	j.covered = all
	j.mu.Unlock()
}

// dropLinks removes the links to volumes under their set names. The volumes
// themselves are other names of the same files and stay.
func (j *job) dropLinks() {
	j.mu.Lock()
	dir, made := j.dir, j.linksMade
	j.linksMade = false
	j.mu.Unlock()
	if dir != "" && made {
		_ = os.RemoveAll(filepath.Join(dir, LinksName))
	}
}

func (j *job) signal() { // j.mu held
	close(j.changed)
	j.changed = make(chan struct{})
}

// FileComplete reports that every segment of name was written to path. It
// never blocks on extraction.
func (m *Manager) FileComplete(jobID, name, path string) {
	m.mu.Lock()
	j := m.jobs[jobID]
	m.mu.Unlock()
	if j == nil {
		return
	}
	j.mu.Lock()
	dir := filepath.Dir(path)
	j.dir = dir
	if filepath.Base(name) != filepath.Base(path) {
		// The file on disk carries another name than the set's: the extract
		// worker finds volumes by name, so it sees the file through a link.
		lp, madeNow, err := linkAs(path, name, j.linksMade)
		j.linksMade = j.linksMade || madeNow
		if err == nil {
			path = lp
		} else {
			m.log.Info("direct unpack: cannot link a volume under its set name", "job", jobID, "name", name, "err", err)
		}
	}
	j.completed[strings.ToLower(filepath.Base(name))] = path
	j.completed[strings.ToLower(filepath.Base(path))] = path
	var start []*set
	for _, s := range j.sets {
		if s.state == setIdle && s.first == strings.ToLower(filepath.Base(name)) && j.ctx.Err() == nil {
			s.state = setRunning
			s.ended = make(chan struct{})
			s.staging = filepath.Join(dir, StagingName)
			if len(j.sets) > 1 {
				s.staging = filepath.Join(s.staging, strings.TrimSuffix(s.first, filepath.Ext(s.first)))
			}
			start = append(start, s)
		}
	}
	j.signal()
	j.mu.Unlock()

	for _, s := range start {
		if len(s.volumes) == 0 && !isRARFirst(s.first) {
			// A single-file archive depends on no other download, so it may wait
			// for a slot (a job can hold many) instead of giving up.
			go m.runQueued(j, s, path)
			continue
		}
		select {
		case m.slot <- struct{}{}:
			go m.run(j, s, path)
		default:
			m.fail(j, s, errors.New("too many direct unpacks running"))
		}
	}
}

func isRARFirst(first string) bool {
	return partRE.MatchString(first) || rarRE.MatchString(first)
}

// runQueued runs a set once a slot is free, or fails it when the job ends first.
func (m *Manager) runQueued(j *job, s *set, first string) {
	select {
	case m.slot <- struct{}{}:
		m.run(j, s, first)
	case <-j.ctx.Done():
		m.fail(j, s, j.ctx.Err())
		close(s.ended)
	}
}

// run executes one set's extract worker and records the outcome.
func (m *Manager) run(j *job, s *set, first string) {
	defer func() { <-m.slot }()
	defer close(s.ended)
	_ = os.RemoveAll(s.staging) // stale output of an earlier attempt
	res, err := m.o.Supervisor.Run(j.ctx, worker.Task{
		Kind: "extract",
		// Direct unpack runs while the job downloads and, when the download
		// ends first, while the extract stage waits for it.
		JobID: j.id, JobStates: []string{"downloading", "waiting_for_space", "paused", "queued", "verifying", "repairing", "extracting"},
		Payload: extractTask{
			Archive: first, Dest: s.staging, Password: j.password, Direct: true, Volumes: s.volumes,
		},
		OnNeed: func(ctx context.Context, name string) (string, error) { return j.need(ctx, name) },
	})
	switch {
	case err != nil:
		m.fail(j, s, err)
	case !res.OK:
		var out extractOutcome
		_ = json.Unmarshal(res.Outcome, &out)
		m.fail(j, s, errors.New(res.Err+" ("+out.Reason+")"))
	default:
		var out extractOutcome
		if err := json.Unmarshal(res.Outcome, &out); err != nil {
			m.fail(j, s, err)
			return
		}
		for _, f := range out.Synced {
			if filepath.IsLocal(filepath.FromSlash(f.Path)) {
				m.o.Durable.Adopt(filepath.Join(s.staging, filepath.FromSlash(f.Path)), f.Stamp)
			}
		}
		j.mu.Lock()
		s.state = setDone
		s.files = out.Files
		j.signal()
		j.mu.Unlock()
		m.log.Info("direct unpack finished", "job", j.id, "files", len(out.Files))
	}
}

// fail ends direct unpack of one set: its partial output goes away and the
// normal extract stage takes over later.
func (m *Manager) fail(j *job, s *set, why error) {
	m.log.Info("direct unpack stopped; normal extraction will run", "job", j.id, "reason", why)
	if s.staging != "" {
		_ = os.RemoveAll(s.staging)
	}
	j.mu.Lock()
	s.state = setFailed
	s.files = nil
	j.signal()
	j.mu.Unlock()
}

// need answers a worker's request for a volume, blocking until the volume is
// complete, the download is over without it, or ctx ends.
func (j *job) need(ctx context.Context, name string) (string, error) {
	key := strings.ToLower(filepath.Base(name))
	for {
		j.mu.Lock()
		if p, ok := j.completed[key]; ok {
			j.mu.Unlock()
			return p, nil
		}
		switch {
		case !j.inList[key]:
			j.mu.Unlock()
			return "", errors.New("volume " + key + " is not part of the job")
		case j.done:
			j.mu.Unlock()
			return "", errors.New("volume " + key + " was not downloaded")
		}
		ch := j.changed
		j.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

// JobDone reports that the download of the job ended. Requests for volumes
// that are still missing fail from now on.
func (m *Manager) JobDone(jobID string) {
	m.mu.Lock()
	j := m.jobs[jobID]
	m.mu.Unlock()
	if j == nil {
		return
	}
	j.mu.Lock()
	j.done = true
	j.signal()
	j.mu.Unlock()
}

// VolumeDamaged reports that a volume of the job turned out damaged (for
// example a failed article or PAR2 verification). Direct unpack of the job
// stops, its partial output is removed and the normal stage will extract
// after repair.
func (m *Manager) VolumeDamaged(jobID, name string) {
	m.log.Info("direct unpack: volume reported damaged", "job", jobID, "volume", name)
	m.stop(jobID, false)
}

// Cancel stops direct unpack of the job, removes its partial output and
// forgets the job.
func (m *Manager) Cancel(jobID string) { m.stop(jobID, true) }

func (m *Manager) stop(jobID string, forget bool) {
	m.mu.Lock()
	j := m.jobs[jobID]
	if forget {
		delete(m.jobs, jobID)
		delete(m.awaiting, jobID)
	}
	m.mu.Unlock()
	if j == nil {
		return
	}
	j.cancel()
	j.mu.Lock()
	var running []*set
	for _, s := range j.sets {
		if s.state == setRunning {
			running = append(running, s)
		}
	}
	j.mu.Unlock()
	for _, s := range running {
		<-s.ended
	}
	j.dropLinks()
	j.mu.Lock()
	for _, s := range j.sets {
		if s.staging != "" {
			_ = os.RemoveAll(s.staging)
		}
		if s.state != setIdle && s.state != setFailed {
			s.state = setFailed
			s.files = nil
		}
	}
	j.signal()
	j.mu.Unlock()
	if forget {
		return
	}
	// Keep the job registered so DirectUnpacked answers false, but never
	// start another set.
	j.mu.Lock()
	for _, s := range j.sets {
		if s.state == setIdle {
			s.state = setFailed
		}
	}
	j.mu.Unlock()
}

// Release forgets a finished job without touching its output.
func (m *Manager) Release(jobID string) {
	m.mu.Lock()
	j := m.jobs[jobID]
	delete(m.jobs, jobID)
	delete(m.awaiting, jobID)
	m.mu.Unlock()
	if j != nil {
		j.cancel()
		j.dropLinks()
	}
}

// DirectUnpacked reports whether the whole job was extracted by direct
// unpack, and if so the extracted files as absolute paths. It is called by the
// extract stage after the download finished (after JobDone): while a worker is
// still finishing it waits for it. It reports false when the download is not
// marked done and a worker is still running, or when any set failed, or when
// the job holds archives direct unpack does not handle; the stage then
// extracts normally.
func (m *Manager) DirectUnpacked(jobID string) (files []string, ok bool) {
	m.mu.Lock()
	j := m.jobs[jobID]
	m.mu.Unlock()
	if j == nil {
		return nil, false
	}
	j.mu.Lock()
	if j.otherArchives || (j.named && j.done && !j.covered) {
		j.mu.Unlock()
		return nil, false
	}
	var waits []chan struct{}
	for _, s := range j.sets {
		if s.state == setRunning {
			if !j.done {
				j.mu.Unlock()
				return nil, false
			}
			waits = append(waits, s.ended)
		}
	}
	j.mu.Unlock()
	for _, w := range waits {
		<-w
	}
	j.dropLinks() // no worker reads a volume any more
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.named && !j.covered {
		return nil, false
	}
	for _, s := range j.sets {
		if s.state != setDone {
			return nil, false
		}
		for _, f := range s.files {
			files = append(files, filepath.Join(s.staging, filepath.FromSlash(f)))
		}
	}
	return files, len(j.sets) > 0
}

// Finished lists, as absolute paths, the files of the sets direct unpack has
// finished for the job so far, whether or not the rest of the job is done
// (GONZBD-205: they can be played while the download goes on). A set that is
// still extracting is left out: its files are partial. The files stay where
// they are until the job's output is published.
func (m *Manager) Finished(jobID string) []string {
	m.mu.Lock()
	j := m.jobs[jobID]
	m.mu.Unlock()
	if j == nil {
		return nil
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	var files []string
	for _, s := range j.sets {
		if s.state != setDone {
			continue
		}
		for _, f := range s.files {
			files = append(files, filepath.Join(s.staging, filepath.FromSlash(f)))
		}
	}
	return files
}

// extractTask and extractOutcome mirror stages.ExtractTask and
// stages.ExtractOutcome; the main process does not import the worker-side
// package.
type extractTask struct {
	Archive  string `json:"archive"`
	Dest     string `json:"dest"`
	Password string `json:"password"`
	Direct   bool   `json:"direct,omitempty"`
	// Volumes names the volumes of a multi-volume 7z or ZIP set in reading
	// order (the one with the index last).
	Volumes []string `json:"volumes,omitempty"`
}

type extractOutcome struct {
	Files  []string `json:"files"`
	Reason string   `json:"reason,omitempty"`
	// Synced mirrors stages.ExtractOutcome.Synced.
	Synced []struct {
		Path  string        `json:"path"`
		Stamp storage.Stamp `json:"stamp"`
	} `json:"synced,omitempty"`
}
