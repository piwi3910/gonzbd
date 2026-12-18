package archive

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

// Direct unpack of 7z and ZIP (GONZBD-ADR-4): the volumes of a set are still
// downloading while the archive is read, so the set is presented to the
// format's reader as one file whose parts are fetched when a read reaches
// them. A read in a volume that has not arrived yet blocks in
// Options.NextVolume (which the parent answers when the download completes
// that file), and every volume is handed over only once it is complete, so the
// reader never sees a half-written part. Extraction therefore proceeds exactly
// as far as the volumes allow, and an entry that spans a volume still to come
// waits for it.
//
// Two layouts:
//
//   - byte split (7z volumes, name.zip.001): the volumes are cut at a fixed
//     size, so offset / size names the volume. The size is the first volume's;
//     every volume before the last has to be that size, which is checked when
//     it is opened (a set cut otherwise makes the extraction fail and the
//     normal stage take over).
//   - spanned ZIP (name.z01 ... name.zip): the parts differ in size, and the
//     central directory counts offsets per part. The offsets are rewritten into
//     a space where part d starts at d * spanWindow, and a read that runs past
//     the end of a part continues at the start of the next one, so no size has
//     to be known before the part is read.

// spanWindow is the address space given to one part of a spanned ZIP. No part
// of a ZIP written by any tool comes near it.
const spanWindow = int64(1) << 40

// maxSpannedDirectory bounds the central directory read into memory for a
// spanned ZIP.
const maxSpannedDirectory = 256 << 20

type lazyVol struct {
	once sync.Once
	f    *os.File
	size int64
	err  error
}

type volumeReader struct {
	ctx    context.Context
	names  []string
	need   func(string) (string, error)
	vols   []lazyVol
	stride int64  // byte split: the size of every volume but the last; zero: spanned
	total  int64  // byte split: the size of the whole set; spanned: end of the tail
	tail   []byte // spanned: the rewritten central directory, at len(names) * spanWindow
}

func newVolumeReader(ctx context.Context, names []string, need func(string) (string, error)) *volumeReader {
	return &volumeReader{ctx: ctx, names: names, need: need, vols: make([]lazyVol, len(names))}
}

// open waits for volume i and opens it. The volumes before it are asked for
// first: the parent answers one request at a time, so a request for a later
// volume that is not complete yet would hold up the answer for an earlier one
// that is, and entries are extracted in volume order anyway. The last volume,
// which holds the index, is the one exception (it is asked for first).
func (v *volumeReader) open(i int) (*os.File, int64, error) {
	if i < len(v.vols)-1 {
		for j := range i {
			if _, _, err := v.fetch(j); err != nil {
				return nil, 0, err
			}
		}
	}
	return v.fetch(i)
}

func (v *volumeReader) fetch(i int) (*os.File, int64, error) {
	lv := &v.vols[i]
	lv.once.Do(func() {
		path, err := v.need(v.names[i])
		if err == nil {
			err = v.ctx.Err()
		}
		if err != nil {
			if v.ctx.Err() != nil {
				lv.err = v.ctx.Err()
			} else {
				lv.err = fmt.Errorf("%w: %s: %w", ErrMissingVolume, v.names[i], err)
			}
			return
		}
		f, err := os.Open(path) //nolint:gosec // the path is the parent's answer for a volume of this job
		if err != nil {
			lv.err = fmt.Errorf("%w: %s: %w", ErrMissingVolume, v.names[i], err)
			return
		}
		st, err := f.Stat()
		if err != nil {
			_ = f.Close()
			lv.err = err
			return
		}
		lv.f, lv.size = f, st.Size()
	})
	return lv.f, lv.size, lv.err
}

// Close closes the volumes that were opened.
func (v *volumeReader) Close() error {
	var first error
	for i := range v.vols {
		lv := &v.vols[i]
		lv.once.Do(func() { lv.err = io.ErrClosedPipe }) // nothing opens after this
		if lv.f != nil {
			if err := lv.f.Close(); err != nil && first == nil {
				first = err
			}
		}
	}
	return first
}

// setupSplit reads the size of the first and the last volume, which fixes the
// size of the set.
func (v *volumeReader) setupSplit() error {
	n := len(v.names)
	_, s, err := v.open(0)
	if err != nil {
		return err
	}
	_, l, err := v.open(n - 1)
	if err != nil {
		return err
	}
	if s <= 0 || l <= 0 {
		return corrupt("", errors.New("an empty volume"))
	}
	v.stride, v.total = s, int64(n-1)*s+l
	return nil
}

// ReadAt implements io.ReaderAt over the set.
func (v *volumeReader) ReadAt(p []byte, off int64) (int, error) {
	if off < 0 {
		return 0, os.ErrInvalid
	}
	n := 0
	for len(p) > 0 {
		var (
			got int
			err error
		)
		if v.stride > 0 {
			got, err = v.readSplit(p, off)
		} else {
			got, err = v.readSpanned(p, off)
		}
		n += got
		p, off = p[got:], off+int64(got)
		if err != nil {
			return n, err
		}
	}
	return n, nil
}

// readSplit reads from the volume that holds off, up to its end.
func (v *volumeReader) readSplit(p []byte, off int64) (int, error) {
	if off >= v.total {
		return 0, io.EOF
	}
	last := len(v.names) - 1
	i := int(min(off/v.stride, int64(last)))
	o := off - int64(i)*v.stride
	f, size, err := v.open(i)
	if err != nil {
		return 0, err
	}
	if i < last && size != v.stride {
		return 0, corrupt("", fmt.Errorf("volume %s is %d bytes, the first one is %d", v.names[i], size, v.stride))
	}
	return readPart(f, p, o, size, v.names[i])
}

// readSpanned reads at a position of the spanned space.
func (v *volumeReader) readSpanned(p []byte, off int64) (int, error) {
	end := int64(len(v.names)) * spanWindow
	if off >= end {
		at := off - end
		if at >= int64(len(v.tail)) {
			return 0, io.EOF
		}
		return copy(p, v.tail[at:]), nil
	}
	d, o := int(off/spanWindow), off%spanWindow
	for {
		f, size, err := v.open(d)
		if err != nil {
			return 0, err
		}
		if o < size {
			return readPart(f, p, o, size, v.names[d])
		}
		if d == len(v.names)-1 {
			// Past the end of the last part and before the tail: nothing is
			// there (an entry that claims to run on there fails its checksum).
			k := min(int64(len(p)), end-off)
			clear(p[:k])
			return int(k), nil
		}
		o -= size
		d++
	}
}

// readPart reads p from f at o, but not past size.
func readPart(f *os.File, p []byte, o, size int64, name string) (int, error) {
	k := min(int64(len(p)), size-o)
	got, err := f.ReadAt(p[:k], o)
	if got < int(k) {
		if err == nil || errors.Is(err, io.EOF) {
			err = fmt.Errorf("%w: %s is shorter than it was", ErrMissingVolume, name)
		}
		return got, err
	}
	return got, nil
}

// openSpannedZIP opens a spanned ZIP whose parts are fetched on demand. names
// are the parts in order, name.zip last.
func openSpannedZIP(ctx context.Context, o *Options) (*volumeReader, error) {
	v := newVolumeReader(ctx, o.Volumes, o.NextVolume)
	n := len(v.names)
	lastF, lastSize, err := v.open(n - 1)
	if err != nil {
		return nil, err
	}
	e, err := readEOCD(lastF, lastSize)
	if err != nil {
		return nil, err
	}
	if int(e.disk) != n-1 || int(e.cdDisk) >= n {
		return nil, corrupt("", fmt.Errorf("the directory says the set has %d parts, the job has %d", e.disk+1, n))
	}
	if e.cdSize > maxSpannedDirectory || (int(e.cdDisk) == n-1 && int64(e.cdOffset) > lastSize) { //nolint:gosec // compared as unsigned values below 1<<63
		return nil, corrupt("", errors.New("the central directory is out of range"))
	}
	starts := make([]int64, n+1)
	for i := range starts {
		starts[i] = int64(i) * spanWindow
	}
	cd := make([]byte, e.cdSize)
	if _, err := v.ReadAt(cd, starts[e.cdDisk]+int64(e.cdOffset)); err != nil { //nolint:gosec // below 1<<32 for a plain record
		return nil, readErr("central directory", err)
	}
	if v.tail, err = rebaseDirectory(cd, starts, starts[n]); err != nil {
		return nil, err
	}
	v.total = starts[n] + int64(len(v.tail))
	return v, nil
}

// readErr keeps the kind of an error a volume read returned and calls any
// other one a damaged archive.
func readErr(what string, err error) error {
	if errors.Is(err, ErrMissingVolume) || errors.Is(err, ErrCorrupt) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return corrupt("", fmt.Errorf("%s: %w", what, err))
}

// directVolumes says whether the archive is a multi-volume set that is read
// while its volumes are still arriving.
func directVolumes(o *Options) bool { return len(o.Volumes) > 1 && o.NextVolume != nil }

// openZIPDirect opens a ZIP set whose parts arrive while it is read.
func openZIPDirect(ctx context.Context, o *Options) (*zip.Reader, func() error, error) {
	var v *volumeReader
	if zipNumRe.MatchString(o.Volumes[0]) {
		v = newVolumeReader(ctx, o.Volumes, o.NextVolume)
		if err := v.setupSplit(); err != nil {
			_ = v.Close()
			return nil, nil, err
		}
	} else {
		var err error
		if v, err = openSpannedZIP(ctx, o); err != nil {
			return nil, nil, err
		}
	}
	zr, err := zip.NewReader(v, v.total)
	if err != nil {
		_ = v.Close()
		return nil, nil, err
	}
	return zr, v.Close, nil
}
