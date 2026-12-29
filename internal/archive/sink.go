package archive

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// Limits applied to every entry name.
const (
	maxComponentBytes = 255  // NAME_MAX on ext4, XFS, APFS, NTFS (in UTF-16 units, so conservative)
	maxPathBytes      = 4000 // below PATH_MAX (4096) to leave room for Dest and temp names
	maxDepth          = 128
)

// RejectKind classifies why an entry was not extracted.
type RejectKind string

// Rejection kinds.
const (
	RejectTraversal RejectKind = "traversal" // a ".." component
	RejectName      RejectKind = "name"      // empty, NUL, too long or too deep
	RejectLink      RejectKind = "link"      // symlink, hard link or file reference
	RejectCollision RejectKind = "collision" // duplicate of an earlier entry or an existing file
	RejectPath      RejectKind = "path"      // would write through a symlink or non-directory
	RejectType      RejectKind = "type"      // device, FIFO or other special file
)

// Rejection records an entry that was refused and not extracted. Rejections
// are not errors: extraction continues with the remaining entries.
type Rejection struct {
	Name   string // as stored in the archive
	Kind   RejectKind
	Reason string
}

// EventKind is the type of an EntryEvent.
type EventKind int

// Event kinds.
const (
	// EventExtracted is sent once per file after it has been verified and
	// published into Dest.
	EventExtracted EventKind = iota
	// EventSanitized is sent when an entry name was changed to be safe for the
	// target filesystem. Path holds the name actually used.
	EventSanitized
	// EventRejected is sent when an entry was refused; see Rejection.
	EventRejected
)

// EntryEvent reports per-entry progress. It is emitted per entry, never per
// buffer.
type EntryEvent struct {
	Kind   EventKind
	Name   string // as stored in the archive
	Path   string // slash-separated path relative to Dest (extracted and sanitized)
	Size   int64  // bytes written, for EventExtracted
	Reason string // for EventSanitized and EventRejected
	Reject RejectKind
}

// sink creates output files. It is the only code in this package that writes
// to the filesystem, so every safety rule lives here. See docs/archive-formats.md.
//
// The extractors of one archive may copy several entries at once (ZIP does).
// What they share is guarded by mu, which the extractor holds around begin,
// commit, abort, reject and mkdirEntry (see locked); Write only touches the
// atomic counters and its own entry.
type sink struct {
	root string
	opts *Options

	mu       sync.Mutex
	files    []string
	rejected []Rejection
	bytes    int64 // bytes of the committed entries
	begun    int   // entries begun and neither committed nor aborted yet

	// Progress, in packed bytes: total is the archive's size, credit what the
	// entries account for so far (finished ones in full, the others by how
	// much of them is written).
	total  int64
	credit atomic.Int64
	// volBase is the size of the volumes a RAR extraction has moved past, and
	// creditBase the credit at the last move: from there the progress is
	// volBase plus what the entries add. An entry that spans volumes states
	// its packed size for the first part only, so without this a long single
	// file (an ISO in a RAR set) would report no progress until it ended.
	volBase, creditBase atomic.Int64
	// written counts the bytes of every entry that is not discarded, for
	// Options.MaxBytes.
	written atomic.Int64

	behind  *syncBehind     // fsyncs of finished big entries, nil until the first
	created []string        // absolute paths made by this call, in creation order
	seen    map[string]bool // case-folded relative paths already claimed
}

// locked runs f with the sink's lock held.
func (s *sink) locked(f func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f()
}

func newSink(root string, o *Options) *sink {
	return &sink{root: root, opts: o, seen: map[string]bool{}}
}

func (s *sink) emit(e EntryEvent) {
	if s.opts.OnEntry != nil {
		s.opts.OnEntry(e)
	}
}

func (s *sink) reject(name string, kind RejectKind, reason string) {
	s.rejected = append(s.rejected, Rejection{Name: name, Kind: kind, Reason: reason})
	s.emit(EntryEvent{Kind: EventRejected, Name: name, Reason: reason, Reject: kind})
}

// cleanName turns an archive entry name into a safe relative slash path. It
// returns the path (without trailing slash), whether it differs from name in
// any way beyond a trailing slash, and a rejection when the name must not be
// used at all. Names are rejected, never rewritten, when they try to leave Dest.
func cleanName(name string) (rel string, changed []string, rej *Rejection) {
	fail := func(kind RejectKind, reason string) (string, []string, *Rejection) {
		return "", nil, &Rejection{Name: name, Kind: kind, Reason: reason}
	}
	if strings.ContainsRune(name, 0) {
		return fail(RejectName, "name contains a NUL byte")
	}
	n := strings.ReplaceAll(name, "\\", "/")
	if n != name {
		changed = append(changed, "backslashes treated as separators")
	}
	if len(n) >= 2 && n[1] == ':' && (n[0] >= 'a' && n[0] <= 'z' || n[0] >= 'A' && n[0] <= 'Z') {
		n = n[2:]
		changed = append(changed, "drive letter removed")
	}
	if strings.HasPrefix(n, "/") {
		n = strings.TrimLeft(n, "/")
		changed = append(changed, "made relative")
	}
	var comps []string
	for c := range strings.SplitSeq(n, "/") {
		switch c {
		case "", ".":
			continue
		case "..":
			return fail(RejectTraversal, `path contains a ".." component`)
		}
		sc, why := sanitizeComponent(c)
		if why != "" {
			changed = append(changed, why)
		}
		comps = append(comps, sc)
	}
	if len(comps) == 0 {
		return fail(RejectName, "name is empty")
	}
	if len(comps) > maxDepth {
		return fail(RejectName, "path is too deep")
	}
	rel = strings.Join(comps, "/")
	if len(rel) > maxPathBytes {
		return fail(RejectName, "path is too long")
	}
	return rel, dedupe(changed), nil
}

func dedupe(in []string) []string {
	var out []string
	for _, s := range in {
		dup := false
		for _, o := range out {
			if o == s {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, s)
		}
	}
	return out
}

// reservedNames are device names that Windows and some network filesystems
// refuse as a file's base name.
var reservedNames = map[string]bool{
	"CON": true, "PRN": true, "AUX": true, "NUL": true,
	"COM1": true, "COM2": true, "COM3": true, "COM4": true, "COM5": true,
	"COM6": true, "COM7": true, "COM8": true, "COM9": true,
	"LPT1": true, "LPT2": true, "LPT3": true, "LPT4": true, "LPT5": true,
	"LPT6": true, "LPT7": true, "LPT8": true, "LPT9": true,
}

// sanitizeComponent makes one path component safe for any filesystem a job
// directory may live on (ext4, XFS, APFS, and SMB/NTFS/exFAT shares): control
// characters and `<>:"|?*` become '_', invalid UTF-8 becomes '_', trailing dots
// and spaces are dropped, reserved device names get a '_' prefix, and
// components longer than 255 bytes are truncated at a rune boundary keeping
// the extension. It returns a reason when it changed anything.
func sanitizeComponent(c string) (string, string) {
	var b strings.Builder
	changed := ""
	for i := 0; i < len(c); {
		r, size := utf8.DecodeRuneInString(c[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			b.WriteByte('_')
			changed = "invalid UTF-8 replaced"
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0):
			b.WriteByte('_')
			changed = "control characters replaced"
		case strings.ContainsRune(`<>:"|?*`, r):
			b.WriteByte('_')
			changed = "characters invalid on common filesystems replaced"
		default:
			b.WriteRune(r)
		}
		i += size
	}
	out := b.String()
	if t := strings.TrimRight(out, ". "); t != out {
		out = t
		changed = "trailing dots or spaces removed"
	}
	if out == "" {
		return "_", "empty component replaced"
	}
	base, _, _ := strings.Cut(out, ".")
	if reservedNames[strings.ToUpper(base)] {
		out = "_" + out
		changed = "reserved device name prefixed"
	}
	if len(out) > maxComponentBytes {
		out = truncateKeepExt(out, maxComponentBytes)
		changed = "name shortened to 255 bytes"
	}
	return out, changed
}

func truncateKeepExt(s string, limit int) string {
	ext := filepath.Ext(s)
	if len(ext) > 32 || len(ext) >= limit {
		ext = ""
	}
	stem := s[:len(s)-len(ext)]
	cut := limit - len(ext)
	for cut > 0 && !utf8.RuneStart(stem[cut]) {
		cut--
	}
	return stem[:cut] + ext
}

// mkdirs creates the directories of rel (a clean slash path) inside root one
// component at a time. Any component that is a symlink or a non-directory
// aborts: nothing is ever created through a link.
func (s *sink) mkdirs(rel string) error {
	cur := s.root
	prefix := ""
	for c := range strings.SplitSeq(rel, "/") {
		cur = filepath.Join(cur, c)
		if prefix != "" {
			prefix += "/"
		}
		prefix += c
		if s.seen[strings.ToLower(prefix)] {
			// A file of this archive that may still be being written (its name is
			// taken before its data is copied) is no place for a directory.
			return errors.New("path component is a file entry of the archive")
		}
		fi, err := os.Lstat(cur)
		switch {
		case err == nil:
			if fi.Mode()&fs.ModeSymlink != 0 {
				return errors.New("path crosses a symlink inside the destination")
			}
			if !fi.IsDir() {
				return errors.New("path component exists and is not a directory")
			}
		case errors.Is(err, fs.ErrNotExist):
			//nolint:gosec // job directories must stay traversable by the media apps that import from them
			if err := os.Mkdir(cur, 0o755); err != nil {
				return err
			}
			s.created = append(s.created, cur)
		default:
			return err
		}
	}
	return nil
}

const (
	tempPrefix = ".gonzo-"
	tempSuffix = ".part"
)

// IsTempName reports whether name is the temporary name an extraction writes an
// entry under until it is complete (".gonzo-" and twelve hex digits, ".part").
// Such a file is never part of the output: a worker that was killed or outlived
// its supervisor leaves one behind, and nothing may publish it.
func IsTempName(name string) bool {
	h, ok := strings.CutPrefix(name, tempPrefix)
	if !ok {
		return false
	}
	h, ok = strings.CutSuffix(h, tempSuffix)
	if !ok || len(h) != 2*len(tempTag{}) {
		return false
	}
	_, err := hex.DecodeString(h)
	return err == nil
}

type tempTag [6]byte

// begin validates an entry name and prepares an output file for it. A nil
// pending with a nil error means the entry was rejected (already reported) and
// the caller must skip its data.
func (s *sink) begin(name string, exec bool, mtime time.Time) (*pending, error) {
	rel, changed, rej := cleanName(name)
	if rej != nil {
		s.reject(name, rej.Kind, rej.Reason)
		return nil, nil
	}
	if s.opts.RefuseAbsolute {
		for _, c := range changed {
			if c == "made relative" || c == "drive letter removed" {
				s.reject(name, RejectPath, "absolute path")
				return nil, nil
			}
		}
	}
	if m := s.opts.MaxFiles; m > 0 && len(s.files)+s.begun >= m {
		return nil, fmt.Errorf("%w: more than %d files", ErrLimit, m)
	}
	key := strings.ToLower(rel)
	if s.seen[key] {
		s.reject(name, RejectCollision, "collides with an earlier entry of the same name")
		return nil, nil
	}
	dir := ""
	if i := strings.LastIndexByte(rel, '/'); i >= 0 {
		dir = rel[:i]
	}
	if dir != "" {
		if err := s.mkdirs(dir); err != nil {
			s.reject(name, RejectPath, err.Error())
			return nil, nil
		}
	}
	final := filepath.Join(s.root, filepath.FromSlash(rel))
	if _, err := os.Lstat(final); err == nil {
		s.reject(name, RejectCollision, "a file with this name already exists in the destination")
		return nil, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var tag tempTag
	if _, err := rand.Read(tag[:]); err != nil {
		return nil, err
	}
	tmp := filepath.Join(filepath.Dir(final), tempPrefix+hex.EncodeToString(tag[:])+tempSuffix)
	// O_EXCL|O_NOFOLLOW: never reuse an existing name and never write through a symlink.
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL|oNoFollow, 0o600) //nolint:gosec // tmp is built from a validated relative path under root
	if err != nil {
		return nil, fmt.Errorf("archive: create output for %q: %w", rel, err)
	}
	s.seen[key] = true
	s.begun++
	if len(changed) > 0 {
		s.emit(EntryEvent{Kind: EventSanitized, Name: name, Path: rel, Reason: strings.Join(changed, "; ")})
	}
	perm := os.FileMode(0o644)
	if exec {
		perm = 0o755
	}
	return &pending{s: s, f: f, tmp: tmp, final: final, rel: rel, name: name, perm: perm, mtime: mtime}, nil
}

// mkdirEntry creates a directory entry.
func (s *sink) mkdirEntry(name string) {
	rel, changed, rej := cleanName(name)
	if rej != nil {
		s.reject(name, rej.Kind, rej.Reason)
		return
	}
	if err := s.mkdirs(rel); err != nil {
		s.reject(name, RejectPath, err.Error())
		return
	}
	if len(changed) > 0 {
		s.emit(EntryEvent{Kind: EventSanitized, Name: name, Path: rel, Reason: strings.Join(changed, "; ")})
	}
}

// pending is a file being written. Data goes to a temporary name next to the
// final one, so a failed or wrong-password entry never leaves a partial file
// under its real name.
type pending struct {
	s     *sink
	f     *os.File
	tmp   string
	final string
	rel   string
	name  string
	perm  os.FileMode
	mtime time.Time
	n     int64
	// pack and unp are the entry's packed and unpacked sizes, for progress;
	// credit is what the entry has added to the sink's progress so far.
	pack, unp, credit int64
	// crossed is set once a volume change happened while the entry was being
	// written: its credit is then frozen, the volumes carry the progress.
	crossed bool
}

func (p *pending) Write(b []byte) (int, error) {
	// The bytes are reserved before they are written, so entries copied at the
	// same time cannot all pass the check and overshoot the limit together.
	reserved := p.s.written.Add(int64(len(b)))
	if m := p.s.opts.MaxBytes; m > 0 && reserved > m {
		p.s.written.Add(-int64(len(b)))
		return 0, fmt.Errorf("%w: more than %d bytes", ErrLimit, m)
	}
	n, err := p.f.Write(b)
	p.n += int64(n)
	p.s.written.Add(int64(n - len(b))) // a short write gives back what it did not write
	if p.s.opts.OnProgress != nil {
		p.s.progress(p)
	}
	return n, err
}

// progress reports the finished entries plus the part of the entries being
// written (pack bytes, of which n of unp unpacked bytes are written) that is
// done.
func (s *sink) progress(p *pending) {
	c := p.credit
	if p.unp > 0 && !p.crossed {
		c = int64(float64(p.pack) * min(float64(p.n)/float64(p.unp), 1))
	}
	done := s.credit.Add(c-p.credit) + s.volBase.Load() - s.creditBase.Load()
	p.credit = c
	if s.total > 0 {
		s.opts.OnProgress(min(done, s.total), s.total)
	}
}

// commit closes the file, applies mode and mtime and publishes it under its
// final name.
func (p *pending) commit() error {
	if err := p.f.Close(); err != nil {
		_ = os.Remove(p.tmp)
		return err
	}
	// Mode is set explicitly (never setuid/setgid/sticky, no group/other write).
	if err := os.Chmod(p.tmp, p.perm); err != nil {
		_ = os.Remove(p.tmp)
		return err
	}
	if !p.mtime.IsZero() {
		_ = os.Chtimes(p.tmp, p.mtime, p.mtime)
	}
	if _, err := os.Lstat(p.final); err == nil {
		_ = os.Remove(p.tmp)
		return fmt.Errorf("archive: %q appeared during extraction", p.rel)
	}
	if err := os.Rename(p.tmp, p.final); err != nil {
		_ = os.Remove(p.tmp)
		return err
	}
	if p.n >= syncBehindMin {
		if p.s.behind == nil {
			p.s.behind = newSyncBehind(p.s.root)
		}
		p.s.behind.add(p.final)
	}
	p.s.created = append(p.s.created, p.final)
	p.s.begun--
	p.s.files = append(p.s.files, p.rel)
	p.s.bytes += p.n
	if !p.crossed {
		p.s.credit.Add(p.pack - p.credit)
		p.credit = p.pack
	}
	p.s.emit(EntryEvent{Kind: EventExtracted, Name: p.name, Path: p.rel, Size: p.n})
	return nil
}

// abort discards the partial file.
func (p *pending) abort() {
	_ = p.f.Close()
	_ = os.Remove(p.tmp)
	p.s.begun--
	p.s.written.Add(-p.n)
	p.s.credit.Add(-p.credit)
	p.n, p.credit = 0, 0
}

// rollback removes everything this sink created, newest first.
func (s *sink) rollback() {
	for i := len(s.created) - 1; i >= 0; i-- {
		_ = os.Remove(s.created[i]) // directories only go if empty
	}
	s.created = nil
	s.files = nil
	s.bytes = 0
	s.written.Store(0)
	s.credit.Store(0)
}
