// Package stream serves a job's media files over HTTP range requests, also
// while the job still downloads (GONZBD-205).
//
// A file of a running download is served from the incomplete folder. A range
// request tells the download which articles cover it (and a bounded window
// ahead of it) through LiveFile.Want, so those arrive first, and the response
// waits, bounded, for the bytes to be written and verified before it sends
// them. A byte that is not written is never sent. A finished file is served
// from where post-processing left it. Serving only reads: it never publishes,
// moves, locks or deletes anything.
//
// The rules that keep a player from starving other jobs are documented where
// they are enforced (the engine's boost.go) and in the streaming docs page.
package stream

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"math/bits"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// State is why a reader has no bytes yet.
type State int

// States of LiveFile.Ready.
const (
	StateOK      State = iota // bytes are ready
	StateWaiting              // the articles are still to come
	StateMissing              // every server lacks an article of the range
	StateGone                 // the download run ended
)

// LiveFile is a reader's handle on one file of a running download.
type LiveFile interface {
	// Path is where the file is written.
	Path() string
	// Size is the file's size, 0 until the download has seen a part of it.
	Size() int64
	// Ready says how many of the n bytes from off on are written and verified.
	Ready(off, n int64) (int64, State)
	// Want says which bytes the reader needs next, so their articles are
	// fetched first; the latest call replaces the earlier one.
	Want(from, to int64)
	// Release drops the boost; the handle is not used afterwards.
	Release()
}

// LiveInfo describes a data file of a running download.
type LiveInfo struct {
	Name     string
	Size     int64
	Ready    int64
	Complete bool
}

// Live is the running downloads.
type Live interface {
	StreamLookup(jobID, name string) (LiveFile, bool)
	StreamList(jobID string) ([]LiveInfo, bool)
}

// Jobs is what the service reads of the job repository.
type Jobs interface {
	Get(ctx context.Context, id string) (job.Job, error)
	OutputPath(ctx context.Context, id string) (string, error)
	OutputFiles(ctx context.Context, id string) ([]string, error)
}

// Reader is the read side of the store.
type Reader interface{ Read() *sql.DB }

// Options configure a Service.
type Options struct {
	Live Live
	Jobs Jobs
	// Store holds the checkpoints that say a file is completely downloaded.
	Store Reader
	// JobDir is the folder a job keeps its files in while it is processed.
	JobDir func(id string) (string, error)
	// Unpacked lists the files direct unpack finished for a job, as absolute paths.
	Unpacked func(id string) []string
	Logger   *slog.Logger
	// Wait bounds how long a response waits for bytes that are not written
	// (DefaultWait when 0); ReadAhead is the window ahead of the reader that is
	// fetched first (DefaultReadAhead); MaxStreams bounds responses at once
	// (DefaultMaxStreams); Poll is how often a waiting response looks again.
	Wait       time.Duration
	ReadAhead  int64
	MaxStreams int
	Poll       time.Duration
}

// Defaults.
const (
	DefaultWait       = 30 * time.Second
	DefaultReadAhead  = 16 << 20
	DefaultMaxStreams = 16
	defaultPoll       = 100 * time.Millisecond
	chunkSize         = 256 << 10
	// UnpackedDir is the folder, inside a job's folder, direct unpack writes to.
	UnpackedDir = "_unpacked"
)

// Errors of resolving a file; the handlers map them to statuses.
var (
	ErrNotFound    = errors.New("stream: no such file")
	ErrNotReady    = errors.New("stream: the file is not downloaded and the job is not downloading it now")
	ErrBadName     = errors.New("stream: invalid file name")
	ErrUnsupported = errors.New("stream: not a media file")
	ErrBusy        = errors.New("stream: too many streams at once")
)

// Service serves media files.
type Service struct {
	o   Options
	log *slog.Logger
	sem chan struct{}
}

// New returns a Service.
func New(o Options) *Service {
	if o.Wait <= 0 {
		o.Wait = DefaultWait
	}
	if o.ReadAhead <= 0 {
		o.ReadAhead = DefaultReadAhead
	}
	if o.MaxStreams <= 0 {
		o.MaxStreams = DefaultMaxStreams
	}
	if o.Poll <= 0 {
		o.Poll = defaultPoll
	}
	l := o.Logger
	if l == nil {
		l = slog.Default()
	}
	return &Service{o: o, log: l, sem: make(chan struct{}, o.MaxStreams)}
}

// target is a resolved file open for reading.
type target struct {
	f     *os.File
	size  int64
	live  LiveFile // nil once the file is complete on disk
	rel   string
	jobID string
	// want is the size of the file a running download wrote, to find it again
	// under another name once the job has been processed.
	want int64
}

func (t *target) close() {
	if t.live != nil {
		t.live.Release()
	}
	if t.f != nil {
		_ = t.f.Close()
	}
}

// open opens the file a running download writes, once it exists.
func (t *target) open() error {
	if t.f != nil || t.live == nil {
		return nil
	}
	f, err := os.Open(t.live.Path()) //nolint:gosec // the path the download writes the job's file to
	if err != nil {
		return err
	}
	if fi, err := f.Stat(); err != nil || !fi.Mode().IsRegular() {
		_ = f.Close()
		return ErrNotFound
	}
	t.f = f
	return nil
}

// Media kinds and playability of a file type.
type fileType struct {
	mime, kind, playable string
}

var types = map[string]fileType{
	".mp4": {"video/mp4", "video", "yes"}, ".m4v": {"video/x-m4v", "video", "yes"},
	".webm": {"video/webm", "video", "yes"}, ".ogv": {"video/ogg", "video", "yes"},
	".mkv": {"video/x-matroska", "video", "maybe"}, ".mov": {"video/quicktime", "video", "maybe"},
	".avi": {"video/x-msvideo", "video", "no"}, ".wmv": {"video/x-ms-wmv", "video", "no"},
	".ts": {"video/mp2t", "video", "no"}, ".m2ts": {"video/mp2t", "video", "no"}, ".mts": {"video/mp2t", "video", "no"},
	".mpg": {"video/mpeg", "video", "no"}, ".mpeg": {"video/mpeg", "video", "no"}, ".flv": {"video/x-flv", "video", "no"},
	".3gp": {"video/3gpp", "video", "no"},
	".mp3": {"audio/mpeg", "audio", "yes"}, ".m4a": {"audio/mp4", "audio", "yes"}, ".aac": {"audio/aac", "audio", "yes"},
	".ogg": {"audio/ogg", "audio", "yes"}, ".oga": {"audio/ogg", "audio", "yes"}, ".opus": {"audio/ogg", "audio", "yes"},
	".wav": {"audio/wav", "audio", "yes"}, ".flac": {"audio/flac", "audio", "yes"},
	".mka": {"audio/x-matroska", "audio", "maybe"}, ".wma": {"audio/x-ms-wma", "audio", "no"},
}

// TypeOf returns the type of a media file by its extension.
func TypeOf(name string) (mime, kind, playable string, ok bool) {
	t, ok := types[strings.ToLower(path.Ext(filepath.ToSlash(name)))]
	return t.mime, t.kind, t.playable, ok
}

// cleanName validates a file name given in a request: a relative path with no
// way out of the folder it is resolved in.
func cleanName(name string) (string, error) {
	if name == "" || len(name) > 1024 || strings.ContainsRune(name, 0) || strings.Contains(name, "\\") {
		return "", ErrBadName
	}
	name = filepath.FromSlash(name)
	if !filepath.IsLocal(name) || filepath.Clean(name) != name {
		return "", ErrBadName
	}
	if _, _, _, ok := TypeOf(name); !ok {
		return "", ErrUnsupported
	}
	return name, nil
}

// CheckName reports whether name is a valid name for Serve: a relative path that stays
// inside the job's folder, of a media type.
func CheckName(name string) error {
	_, err := cleanName(name)
	return err
}

// complete reports whether the checkpoints say every article of file name is written.
func (s *Service) complete(ctx context.Context, jobID, name string) bool {
	if s.o.Store == nil || strings.ContainsRune(name, filepath.Separator) {
		return false
	}
	var total int
	var bm []byte
	err := s.o.Store.Read().QueryRowContext(ctx,
		`SELECT total_segments, bitmap FROM download_files WHERE job_id = ? AND name = ?`, jobID, name).Scan(&total, &bm)
	if err != nil || total <= 0 {
		return false
	}
	n := 0
	for _, b := range bm {
		n += bits.OnesCount8(b)
	}
	return n == total
}

// openIn opens rel below root for reading when it is a regular file that
// really lies inside root (links that lead out are refused).
func openIn(root, rel string) (*os.File, os.FileInfo, error) {
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, nil, ErrNotFound
	}
	real, err := filepath.EvalSymlinks(filepath.Join(rootReal, rel))
	if err != nil {
		return nil, nil, ErrNotFound
	}
	if r, err := filepath.Rel(rootReal, real); err != nil || !filepath.IsLocal(r) {
		return nil, nil, ErrBadName
	}
	f, err := os.Open(real) //nolint:gosec // real lies inside the job's own folder, checked above
	if err != nil {
		return nil, nil, ErrNotFound
	}
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		_ = f.Close()
		return nil, nil, ErrNotFound
	}
	return f, fi, nil
}

// resolve opens file name of job jobID: the running download's file, or the
// finished file wherever post-processing has it.
func (s *Service) resolve(ctx context.Context, jobID, name string, size int64) (*target, error) {
	rel, err := cleanName(name)
	if err != nil {
		return nil, err
	}
	j, err := s.o.Jobs.Get(ctx, jobID)
	if err != nil {
		if errors.Is(err, job.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if s.o.Live != nil && !strings.ContainsRune(rel, filepath.Separator) {
		if lf, ok := s.o.Live.StreamLookup(jobID, rel); ok {
			// The file may not be on disk yet (its first article has not
			// landed): the reader opens it once it is, see target.open.
			return &target{live: lf, rel: rel, jobID: jobID}, nil
		}
	}
	if j.State == job.Completed {
		return s.resolveOutput(ctx, jobID, rel, size)
	}
	dir, err := s.jobDir(jobID)
	if err != nil {
		return nil, ErrNotFound
	}
	if first, _, _ := strings.Cut(rel, string(filepath.Separator)); first == UnpackedDir {
		abs := filepath.Join(dir, rel)
		if s.o.Unpacked == nil || !hasPath(s.o.Unpacked(jobID), abs) {
			return nil, ErrNotReady
		}
	} else if !s.complete(ctx, jobID, rel) {
		if _, statErr := os.Stat(filepath.Join(dir, rel)); statErr != nil { //nolint:gosec // rel is a validated local path below the job's folder
			return nil, ErrNotFound
		}
		return nil, ErrNotReady
	}
	f, fi, err := openIn(dir, rel)
	if err != nil {
		return nil, err
	}
	return &target{f: f, size: fi.Size(), rel: rel, jobID: jobID}, nil
}

func (s *Service) jobDir(id string) (string, error) {
	if s.o.JobDir == nil {
		return "", ErrNotFound
	}
	return s.o.JobDir(id)
}

func hasPath(list []string, p string) bool {
	for _, x := range list {
		if filepath.Clean(x) == p {
			return true
		}
	}
	return false
}

// resolveOutput opens a finished job's file below its output folder. A job
// that shares its folder with others (sorting) may serve only the files it
// placed. A name the post-processing changed is found by its base name.
func (s *Service) resolveOutput(ctx context.Context, jobID, rel string, size int64) (*target, error) {
	out, err := s.o.Jobs.OutputPath(ctx, jobID)
	if err != nil || out == "" {
		return nil, ErrNotFound
	}
	placed, _ := s.o.Jobs.OutputFiles(ctx, jobID)
	root := out
	if fi, err := os.Stat(out); err == nil && !fi.IsDir() { //nolint:gosec // out is the recorded output path of the job
		root, rel = filepath.Dir(out), filepath.Base(out)
	}
	allowed := func(r string) bool {
		if len(placed) == 0 {
			return true
		}
		for _, p := range placed {
			if filepath.Clean(filepath.FromSlash(p)) == r || filepath.Clean(filepath.FromSlash(strings.TrimPrefix(p, out))) == r {
				return true
			}
		}
		return false
	}
	if !allowed(rel) {
		return nil, ErrNotFound
	}
	f, fi, err := openIn(root, rel)
	if errors.Is(err, ErrNotFound) {
		// The live name may differ from the final one (deobfuscation, sorting): the
		// file of the same base name, else the one media file of the size it had.
		var bySize []string
		for _, c := range walkMedia(root) {
			if !allowed(c.rel) {
				continue
			}
			if filepath.Base(c.rel) == filepath.Base(rel) {
				bySize = []string{c.rel}
				break
			}
			if size > 0 && c.size == size {
				bySize = append(bySize, c.rel)
			}
		}
		if len(bySize) == 1 {
			f, fi, err = openIn(root, bySize[0])
		}
	}
	if err != nil {
		return nil, err
	}
	return &target{f: f, size: fi.Size(), rel: rel, jobID: jobID}, nil
}

// mediaFile is a file found below a folder.
type mediaFile struct {
	rel  string
	size int64
}

// Bounds of walking a folder for media files.
const (
	maxWalkEntries = 2000
	maxWalkDepth   = 5
)

// walkMedia lists the media files below root, never following links, at most
// maxWalkEntries entries deep maxWalkDepth.
func walkMedia(root string) []mediaFile {
	var out []mediaFile
	budget := maxWalkEntries
	var walk func(dir, rel string, depth int)
	walk = func(dir, rel string, depth int) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			if budget <= 0 {
				return
			}
			budget--
			p := filepath.Join(rel, e.Name())
			switch {
			case e.Type()&os.ModeSymlink != 0:
			case e.IsDir():
				if depth < maxWalkDepth {
					walk(filepath.Join(dir, e.Name()), p, depth+1)
				}
			case e.Type().IsRegular():
				if _, _, _, ok := TypeOf(e.Name()); ok {
					if fi, err := e.Info(); err == nil {
						out = append(out, mediaFile{rel: p, size: fi.Size()})
					}
				}
			}
		}
	}
	walk(root, "", 0)
	return out
}

// topMedia lists the media files directly inside dir.
func topMedia(dir string) []mediaFile {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []mediaFile
	for i, e := range ents {
		if i >= maxWalkEntries {
			break
		}
		if !e.Type().IsRegular() {
			continue
		}
		if _, _, _, ok := TypeOf(e.Name()); !ok {
			continue
		}
		if fi, err := e.Info(); err == nil {
			out = append(out, mediaFile{rel: e.Name(), size: fi.Size()})
		}
	}
	return out
}
