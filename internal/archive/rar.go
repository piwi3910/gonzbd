package archive

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"github.com/piwi3910/gonzbd/internal/archive/unrar"
)

// defaultMaxDictMB is the largest RAR dictionary extracted when
// Options.MaxDictMB is zero.
const defaultMaxDictMB = 1024

// rarHandler feeds UnRAR's callbacks into the sink.
type rarHandler struct {
	ctx   context.Context
	next  func(string) (string, error)
	cur   *pending
	limit int64 // declared size of the current entry; 0 when unknown
	s     *sink
	vol   string // the volume being read, to size it when UnRAR moves on
}

func (h *rarHandler) Data(p []byte) error {
	if err := h.ctx.Err(); err != nil {
		return err
	}
	if h.cur == nil {
		return nil
	}
	if h.limit != 0 && h.cur.n+int64(len(p)) > h.limit {
		return errors.New("entry is larger than its header declares")
	}
	_, err := h.cur.Write(p)
	return err
}

func (h *rarHandler) NextVolume(name string) (string, error) {
	if err := h.ctx.Err(); err != nil {
		return "", err
	}
	next := h.next
	if next == nil {
		next = func(n string) (string, error) {
			if _, err := os.Stat(n); err != nil {
				return "", err
			}
			return n, nil
		}
	}
	got, err := next(name)
	if err != nil {
		if errors.Is(err, ErrMissingVolume) || h.ctx.Err() != nil {
			return "", err
		}
		return "", fmt.Errorf("%w: %s: %w", ErrMissingVolume, filepath.Base(name), err)
	}
	h.VolumeOpened(got)
	return got, nil
}

// VolumeOpened counts the volume read until now as consumed: the progress of
// the extraction is the volumes passed plus what the entries since added.
func (h *rarHandler) VolumeOpened(name string) {
	prev := h.vol
	h.vol = name
	if h.s == nil || prev == "" || prev == name {
		return
	}
	if fi, err := os.Stat(prev); err == nil {
		h.s.volBase.Add(fi.Size())
		h.s.creditBase.Store(h.s.credit.Load())
		if h.cur != nil {
			h.cur.crossed = true
		}
	}
}

func extractRAR(ctx context.Context, path string, o *Options, s *sink) error {
	h := &rarHandler{ctx: ctx, next: o.NextVolume, s: s, vol: path}
	s.total = o.TotalHint
	a, err := unrar.Open(path, h, unrar.Options{Password: o.Password})
	if err != nil {
		return rarError(err, "", o.Password != "", false)
	}
	defer func() { _ = a.Close() }()
	if a.Has(unrar.FlagVolume) && !a.Has(unrar.FlagFirstVolume) {
		return unsupported("%s is not the first volume of its archive", filepath.Base(path))
	}
	encHeaders := a.Has(unrar.FlagEncHeaders)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		hd, err := a.Next()
		if err != nil {
			if unrar.IsEnd(err) {
				return nil
			}
			return rarError(err, "", o.Password != "", encHeaders)
		}
		if hd.SplitBefore {
			return unsupported("archive starts in the middle of a file; open the first volume")
		}
		if err := rarEntry(a, h, s, hd, o); err != nil {
			return err
		}
	}
}

// rarEntry processes one entry: reject, skip or decode it into the sink.
func rarEntry(a *unrar.Archive, h *rarHandler, s *sink, hd *unrar.Header, o *Options) error {
	skip := func() error {
		if err := a.Process(unrar.OpSkip); err != nil {
			return rarError(err, hd.Name, o.Password != "", false)
		}
		return nil
	}
	if hd.RedirType != unrar.RedirNone {
		s.reject(hd.Name, RejectLink, "link entries are not extracted (symlinks, hard links and file references)")
		return skip()
	}
	if hd.Dir {
		s.mkdirEntry(hd.Name)
		return skip()
	}
	limitMB := uint64(defaultMaxDictMB)
	if o.MaxDictMB > 0 {
		limitMB = uint64(o.MaxDictMB)
	}
	if uint64(hd.DictKB) > limitMB*1024 {
		return unsupported("entry %q needs a %d MiB dictionary, above the %d MiB limit", hd.Name, hd.DictKB/1024, limitMB)
	}
	if hd.Encrypted && o.Password == "" {
		return fmt.Errorf("%w: entry %q", ErrPasswordRequired, hd.Name)
	}
	exec := hd.HostUnix && hd.Attr&0o111 != 0
	p, err := s.begin(hd.Name, exec, hd.MTime)
	if err != nil {
		return err
	}
	if p == nil {
		return skip()
	}
	h.cur = p
	if hd.PackSize <= math.MaxInt64 && hd.UnpSize <= math.MaxInt64 {
		p.pack, p.unp = int64(hd.PackSize), int64(hd.UnpSize)
	}
	h.limit = 0 // unknown (or implausibly large) sizes are not enforced
	if hd.UnpSize <= math.MaxInt64 {
		h.limit = int64(hd.UnpSize)
	}
	err = a.Process(unrar.OpTest)
	h.cur = nil
	if err != nil {
		p.abort()
		return rarError(err, hd.Name, o.Password != "", false, hd.Encrypted)
	}
	return p.commit()
}

// rarError maps a failure from the unrar package (or from a callback) to the
// typed errors of this package.
func rarError(err error, entry string, havePassword, encHeaders bool, entryEncrypted ...bool) error {
	var ue *unrar.Error
	if !errors.As(err, &ue) {
		// Callback errors: context, missing volume, sink I/O, size overrun.
		if errors.Is(err, ErrMissingVolume) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		if entry != "" {
			return corrupt(entry, err)
		}
		return err
	}
	enc := encHeaders
	for _, e := range entryEncrypted {
		enc = enc || e
	}
	switch ue.Code {
	case unrar.ErrMissingPassword:
		return fmt.Errorf("%w: %w", ErrPasswordRequired, ue)
	case unrar.ErrBadPassword:
		return fmt.Errorf("%w: %w", ErrWrongPassword, ue)
	case unrar.ErrBadData:
		if enc && havePassword {
			// RAR4 and header-encrypted archives cannot tell a wrong password
			// from damaged data.
			return fmt.Errorf("%w: %w: entry %q: %w", ErrWrongPassword, ErrCorrupt, entry, ue)
		}
		if enc {
			return fmt.Errorf("%w: %w", ErrPasswordRequired, ue)
		}
		return corrupt(entry, ue)
	case unrar.ErrBadArchive, unrar.ErrRead:
		return corrupt(entry, ue)
	case unrar.ErrUnknownFormat:
		return unsupported("unknown RAR format version")
	case unrar.ErrLargeDict, unrar.ErrUserLimit, unrar.ErrNoMemory:
		return unsupported("entry needs more memory than allowed (dictionary limit)")
	case unrar.ErrOpen:
		return fmt.Errorf("%w: %w", ErrMissingVolume, ue)
	}
	return corrupt(entry, ue)
}
