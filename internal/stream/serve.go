package stream

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/piwi3910/gonzbd/internal/job"
)

// parseRange reads a Range header for a file of size bytes. whole is true when
// the header asks for no single range (absent, another unit, several ranges):
// the file is then served whole. ok is false for a range that cannot be
// satisfied or is malformed (416).
func parseRange(h string, size int64) (start, end int64, whole, ok bool) {
	if h == "" {
		return 0, size - 1, true, true
	}
	spec, found := strings.CutPrefix(h, "bytes=")
	if !found || strings.Contains(spec, ",") {
		return 0, size - 1, true, true
	}
	a, b, found := strings.Cut(strings.TrimSpace(spec), "-")
	if !found {
		return 0, 0, false, false
	}
	if a == "" {
		n, err := strconv.ParseInt(b, 10, 64)
		if err != nil || n <= 0 || size == 0 {
			return 0, 0, false, false
		}
		return max(size-n, 0), size - 1, false, true
	}
	st, err := strconv.ParseInt(a, 10, 64)
	if err != nil || st < 0 || st >= size {
		return 0, 0, false, false
	}
	if b == "" {
		return st, size - 1, false, true
	}
	e, err := strconv.ParseInt(b, 10, 64)
	if err != nil || e < st {
		return 0, 0, false, false
	}
	return st, min(e, size-1), false, true
}

type errorBody struct {
	Error  string `json:"error"`
	Detail string `json:"detail,omitempty"`
}

func writeErr(w http.ResponseWriter, code int, msg, detail string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(errorBody{msg, detail})
}

func (s *Service) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		writeErr(w, http.StatusNotFound, "no such file", "")
	case errors.Is(err, ErrBadName):
		writeErr(w, http.StatusBadRequest, "invalid file name", "")
	case errors.Is(err, ErrUnsupported):
		writeErr(w, http.StatusUnsupportedMediaType, "only media files are served", "")
	case errors.Is(err, ErrNotReady):
		w.Header().Set("Retry-After", "10")
		writeErr(w, http.StatusConflict, "the file is not downloaded yet", "the job is not downloading it now")
	case errors.Is(err, ErrBusy):
		w.Header().Set("Retry-After", "5")
		writeErr(w, http.StatusServiceUnavailable, "too many streams at once", "")
	default:
		s.log.Error("stream: serving a file", "err", err)
		writeErr(w, http.StatusInternalServerError, "internal error", "")
	}
}

func etagOf(jobID, name string, size int64) string {
	h := sha256.Sum256([]byte(jobID + "\x00" + name + "\x00" + strconv.FormatInt(size, 10)))
	return `"` + hex.EncodeToString(h[:8]) + `"`
}

// Serve answers GET and HEAD for file name of job jobID with range support.
// The caller has authenticated the request.
func (s *Service) Serve(w http.ResponseWriter, r *http.Request, jobID, name string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeErr(w, http.StatusMethodNotAllowed, "method not allowed", "")
		return
	}
	ctx := r.Context()
	t, err := s.resolve(ctx, jobID, name, 0)
	if err != nil {
		s.fail(w, err)
		return
	}
	defer func() { t.close() }()
	select {
	case s.sem <- struct{}{}:
		defer func() { <-s.sem }()
	default:
		s.fail(w, ErrBusy)
		return
	}

	size, ok := s.sizeOf(ctx, t)
	if !ok {
		if ctx.Err() == nil {
			w.Header().Set("Retry-After", "10")
			writeErr(w, http.StatusGatewayTimeout, "the file did not start arriving in time", "")
		}
		return
	}
	start, end, whole, okRange := parseRange(r.Header.Get("Range"), size)
	if ir := r.Header.Get("If-Range"); ir != "" && ir != etagOf(jobID, t.rel, size) {
		start, end, whole, okRange = 0, size-1, true, true
	}
	h := w.Header()
	h.Set("Accept-Ranges", "bytes")
	if !okRange {
		h.Set("Content-Range", "bytes */"+strconv.FormatInt(size, 10))
		writeErr(w, http.StatusRequestedRangeNotSatisfiable, "range not satisfiable", "")
		return
	}
	mt, _, _, _ := TypeOf(t.rel)
	h.Set("Content-Type", mt)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, no-store")
	h.Set("ETag", etagOf(jobID, t.rel, size))
	h.Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": filepath.Base(t.rel)}))
	length := end - start + 1
	if size == 0 {
		length = 0
	}
	h.Set("Content-Length", strconv.FormatInt(length, 10))
	code := http.StatusOK
	if !whole {
		code = http.StatusPartialContent
		h.Set("Content-Range", "bytes "+strconv.FormatInt(start, 10)+"-"+strconv.FormatInt(end, 10)+"/"+strconv.FormatInt(size, 10))
	}
	if r.Method == http.MethodHead || length == 0 {
		w.WriteHeader(code)
		return
	}
	// The first bytes decide the status: wait for them before the header goes.
	if _, st := s.waitFor(ctx, t, start, size); st != StateOK {
		if ctx.Err() == nil {
			s.failWait(w, st)
		}
		return
	}
	w.WriteHeader(code)
	s.body(ctx, w, t, start, end, size)
}

func (s *Service) failWait(w http.ResponseWriter, st State) {
	h := w.Header()
	h.Del("Content-Length")
	h.Del("Content-Range")
	h.Del("Content-Disposition")
	h.Set("Content-Type", "application/json")
	if st == StateMissing {
		writeErr(w, http.StatusBadGateway, "articles are missing", "no server has the articles of this part of the file")
		return
	}
	h.Set("Retry-After", "10")
	writeErr(w, http.StatusGatewayTimeout, "the bytes did not arrive in time", "")
}

// sizeOf returns the file's size, waiting (bounded) for a running download to
// learn it by boosting the file's first article.
func (s *Service) sizeOf(ctx context.Context, t *target) (int64, bool) {
	if t.live == nil {
		return t.size, true
	}
	deadline := time.Now().Add(s.o.Wait)
	for {
		if n := t.live.Size(); n > 0 {
			t.want = n
			return n, true
		}
		if _, st := t.live.Ready(0, 1); st == StateGone {
			if !s.reresolve(ctx, t) {
				return 0, false
			}
			if t.live == nil {
				return t.size, true
			}
		}
		t.live.Want(0, 1)
		if time.Now().After(deadline) || !sleep(ctx, s.o.Poll) {
			return 0, false
		}
	}
}

// sleep waits d or until ctx ends; it reports whether the wait ran its course.
func sleep(ctx context.Context, d time.Duration) bool {
	tm := time.NewTimer(d)
	defer tm.Stop()
	select {
	case <-tm.C:
		return true
	case <-ctx.Done():
		return false
	}
}

// waitFor waits, at most Wait, until a byte at pos is ready, boosting its
// articles meanwhile. It returns how many bytes are ready, or why none.
func (s *Service) waitFor(ctx context.Context, t *target, pos, size int64) (int64, State) {
	deadline := time.Now().Add(s.o.Wait)
	for {
		n, st := s.ready(ctx, t, pos, chunkSize, size)
		if st != StateWaiting || n > 0 {
			return n, st
		}
		if time.Now().After(deadline) {
			return 0, StateWaiting
		}
		if t.live != nil {
			t.live.Want(pos, min(size, pos+s.o.ReadAhead))
		}
		if !sleep(ctx, s.o.Poll) {
			return 0, StateGone
		}
	}
}

// ready is how many of the n bytes at pos may be sent now. A file whose
// download run ended is looked up again: a new run, or a file that is complete.
func (s *Service) ready(ctx context.Context, t *target, pos, n, size int64) (int64, State) {
	if t.live == nil {
		return min(n, size-pos), StateOK
	}
	got, st := t.live.Ready(pos, n)
	if st == StateGone {
		if s.reresolve(ctx, t) {
			if t.live == nil {
				return min(n, size-pos), StateOK
			}
			return t.live.Ready(pos, n)
		}
		return 0, StateWaiting
	}
	if st == StateOK {
		if err := t.open(); err != nil {
			return 0, StateWaiting
		}
	}
	return got, st
}

// reresolve follows a file whose download run ended: to the next run of the
// job, or, when the file is finished, to the plain file. It reports whether t
// can go on.
func (s *Service) reresolve(ctx context.Context, t *target) bool {
	nt, err := s.resolve(ctx, t.jobID, t.rel, t.want)
	if err != nil {
		return false
	}
	if t.live != nil {
		t.live.Release()
	}
	t.live = nt.live
	if nt.live == nil {
		t.size = nt.size
		if t.f != nil {
			_ = nt.f.Close() // the file already open holds the same bytes
		} else {
			t.f = nt.f
		}
	}
	return true
}

// body copies bytes [start, end] to w as they become ready.
func (s *Service) body(ctx context.Context, w http.ResponseWriter, t *target, start, end, size int64) {
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{}) // a long stream is no slow client
	buf := make([]byte, chunkSize)
	pos := start
	lastWant := int64(-1 << 40)
	for pos <= end {
		if t.live != nil && pos-lastWant >= 1<<20 {
			t.live.Want(pos, min(end+1, pos+s.o.ReadAhead))
			lastWant = pos
		}
		want := min(int64(len(buf)), end-pos+1)
		n, st := s.ready(ctx, t, pos, want, size)
		if n <= 0 {
			if st == StateMissing {
				return // the response is cut short: the player sees an error, not wrong bytes
			}
			if n2, st2 := s.waitFor(ctx, t, pos, size); st2 != StateOK || n2 <= 0 {
				return
			}
			lastWant = int64(-1 << 40)
			continue
		}
		m, err := t.f.ReadAt(buf[:n], pos)
		if m > 0 {
			if _, werr := w.Write(buf[:m]); werr != nil {
				return
			}
			_ = rc.Flush()
			pos += int64(m)
		}
		if err != nil && int64(m) < n {
			return
		}
		if ctx.Err() != nil {
			return
		}
	}
}

// File is one streamable file of a job.
type File struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	ReadyBytes  int64  `json:"ready_bytes"`
	State       string `json:"state"`
	ContentType string `json:"content_type"`
	Kind        string `json:"kind"`
	Playable    string `json:"playable"`
	Source      string `json:"source"`
}

// Listing is the response of the file list.
type Listing struct {
	JobID string `json:"job_id"`
	Files []File `json:"files"`
}

// File states and sources of the list.
const (
	StateDownloading = "downloading"
	StateReady       = "ready"
	SourceDownload   = "download"
	SourceUnpacked   = "unpacked"
	SourceOutput     = "output"
)

func newFile(name string, size, ready int64, state, source string) File {
	mt, kind, play, _ := TypeOf(name)
	return File{Name: filepath.ToSlash(name), Size: size, ReadyBytes: ready, State: state, ContentType: mt, Kind: kind, Playable: play, Source: source}
}

// List returns the media files of job jobID that can be streamed now: the
// running download's, the files direct unpack finished, the files that are
// completely downloaded, or a finished job's output.
func (s *Service) List(ctx context.Context, jobID string) (Listing, error) {
	j, err := s.o.Jobs.Get(ctx, jobID)
	if err != nil {
		if errors.Is(err, job.ErrNotFound) {
			return Listing{}, ErrNotFound
		}
		return Listing{}, err
	}
	out := Listing{JobID: jobID, Files: []File{}}
	if j.State == job.Completed {
		out.Files = append(out.Files, s.outputFiles(ctx, jobID)...)
		return out, nil
	}
	seen := map[string]bool{}
	if s.o.Live != nil {
		if infos, ok := s.o.Live.StreamList(jobID); ok {
			for _, in := range infos {
				if _, _, _, ok := TypeOf(in.Name); !ok || strings.ContainsRune(in.Name, filepath.Separator) {
					continue
				}
				st := StateDownloading
				if in.Complete {
					st = StateReady
				}
				out.Files = append(out.Files, newFile(in.Name, in.Size, in.Ready, st, SourceDownload))
				seen[in.Name] = true
			}
		}
	}
	dir, derr := s.jobDir(jobID)
	if derr == nil && s.o.Unpacked != nil {
		for _, abs := range s.o.Unpacked(jobID) {
			rel, err := filepath.Rel(dir, abs)
			if err != nil || !filepath.IsLocal(rel) {
				continue
			}
			if _, _, _, ok := TypeOf(rel); !ok {
				continue
			}
			if fi, err := os.Stat(filepath.Join(dir, rel)); err == nil && fi.Mode().IsRegular() {
				out.Files = append(out.Files, newFile(rel, fi.Size(), fi.Size(), StateReady, SourceUnpacked))
			}
		}
	}
	if derr == nil && len(seen) == 0 {
		// No run: the files whose articles are all written.
		for _, m := range topMedia(dir) {
			if s.complete(ctx, jobID, m.rel) {
				out.Files = append(out.Files, newFile(m.rel, m.size, m.size, StateReady, SourceDownload))
			}
		}
	}
	return out, nil
}

func (s *Service) outputFiles(ctx context.Context, jobID string) []File {
	out, err := s.o.Jobs.OutputPath(ctx, jobID)
	if err != nil || out == "" {
		return nil
	}
	placed, _ := s.o.Jobs.OutputFiles(ctx, jobID)
	var found []mediaFile
	if fi, err := os.Stat(out); err == nil && !fi.IsDir() {
		if _, _, _, ok := TypeOf(out); ok {
			found = append(found, mediaFile{rel: filepath.Base(out), size: fi.Size()})
		}
	} else {
		found = walkMedia(out)
	}
	var files []File
	for _, m := range found {
		if len(placed) > 0 && !placedHas(placed, out, m.rel) {
			continue
		}
		files = append(files, newFile(m.rel, m.size, m.size, StateReady, SourceOutput))
	}
	return files
}

func placedHas(placed []string, out, rel string) bool {
	for _, p := range placed {
		c := filepath.Clean(filepath.FromSlash(p))
		if c == rel || filepath.Clean(strings.TrimPrefix(c, out)) == rel {
			return true
		}
	}
	return false
}
