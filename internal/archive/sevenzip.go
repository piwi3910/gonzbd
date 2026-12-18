package archive

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bodgit/sevenzip"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

var (
	sevenZipMagic = []byte{'7', 'z', 0xbc, 0xaf, 0x27, 0x1c}
	// sevenZipVolume matches a volume of a multi-volume 7z set: name.7z.001.
	sevenZipVolume = lazyre.New(`(?i)^(.*\.7z)\.(\d{3,})$`)
)

// windowsReparsePoint is the FILE_ATTRIBUTE_REPARSE_POINT bit: a Windows
// symlink or junction stored by 7-Zip.
const windowsReparsePoint = 0x400

func extract7z(ctx context.Context, path string, o *Options, s *sink) error {
	direct := directVolumes(o)
	if m := sevenZipVolume.FindStringSubmatch(filepath.Base(path)); m != nil {
		if n, _ := strconv.Atoi(m[2]); n != 1 {
			return unsupported("a multi-volume 7z must be opened from its first volume (.7z.001), not %s", filepath.Base(path))
		}
		if !direct { // a set that is downloading has volumes still to come
			if err := checkVolumeGap(path, m[1]); err != nil {
				return err
			}
		}
	}
	dict := o.MaxDictMB
	if dict <= 0 {
		dict = 1024
	}
	sevenMu.Lock()
	defer sevenMu.Unlock()
	sevenLimit = int64(dict) << 20
	var files []*sevenzip.File
	if direct {
		v := newVolumeReader(ctx, o.Volumes, o.NextVolume)
		defer func() { _ = v.Close() }()
		if err := v.setupSplit(); err != nil {
			return map7zErr("", err, o.Password != "")
		}
		r, err := sevenzip.NewReaderWithPassword(v, v.total, o.Password)
		if err != nil {
			return map7zErr("", err, o.Password != "")
		}
		files = r.File
	} else {
		rc, err := sevenzip.OpenReaderWithPassword(path, o.Password)
		if err != nil {
			return map7zErr("", err, o.Password != "")
		}
		defer func() { _ = rc.Close() }()
		files = rc.File
	}

	if err := probeDictionaries(files); err != nil {
		return err
	}
	for _, f := range files {
		s.total += int64(f.UncompressedSize) //nolint:gosec // a size beyond int64 fails the entry's own checks
	}
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		mode := f.Mode()
		switch {
		case mode.IsDir():
			s.mkdirEntry(f.Name)
			continue
		case mode&fs.ModeSymlink != 0 || f.Attributes&windowsReparsePoint != 0:
			s.reject(f.Name, RejectLink, "link entries are not extracted (symlinks, hard links and file references)")
			continue
		case !mode.IsRegular():
			s.reject(f.Name, RejectType, "special file entries are not extracted")
			continue
		}
		p, err := s.begin(f.Name, mode.Perm()&0o111 != 0, f.Modified)
		if err != nil {
			return err
		}
		if p == nil {
			continue
		}
		p.pack, p.unp = int64(f.UncompressedSize), int64(f.UncompressedSize) //nolint:gosec // see above
		if err := copy7zEntry(ctx, p, f, o.Password != ""); err != nil {
			p.abort()
			return err
		}
		if err := p.commit(); err != nil {
			return err
		}
	}
	return nil
}

func copy7zEntry(ctx context.Context, p *pending, f *sevenzip.File, havePassword bool) error {
	r, err := f.Open()
	if err != nil {
		return map7zErr(f.Name, err, havePassword)
	}
	defer func() { _ = r.Close() }()
	// The library's reader stops at the header's size, so data longer than
	// declared is cut, and shorter data is caught below.
	want := int64(f.UncompressedSize) //nolint:gosec // sizes beyond int64 fail the length check below
	sum := crc32.NewIEEE()
	rerr, werr := copyPipelined(ctx, r, want, func(b []byte) error {
		_, _ = sum.Write(b)
		if _, err := p.Write(b); err != nil {
			return fmt.Errorf("archive: write %q: %w", p.rel, err)
		}
		return nil
	})
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case werr != nil:
		return werr
	case rerr != nil:
		return map7zErr(f.Name, rerr, havePassword)
	case p.n != want:
		return corrupt(f.Name, errors.New("entry is shorter than its header declares"))
	}
	// The library checks the headers' checksums but not the entries': LZMA2
	// and the stored coder carry none, so the entry's own CRC-32 is what
	// shows a damaged volume. A zero CRC is how a header without one reads.
	if f.CRC32 != 0 && sum.Sum32() != f.CRC32 {
		return corrupt(f.Name, errors.New("checksum mismatch"))
	}
	return nil
}

// map7zErr turns a sevenzip error into one of the package's typed errors.
// The library marks read errors on encrypted streams; a wrong key only shows
// up as garbage after decryption, so (like RAR4) it is reported as a wrong
// password, and as a missing one when none was given.
func map7zErr(entry string, err error, havePassword bool) error {
	if errors.Is(err, ErrMissingVolume) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err // a volume that never came, or the end of the job: not a damaged archive
	}
	var re *sevenzip.ReadError
	if errors.As(err, &re) && re.Encrypted {
		if !havePassword {
			return fmt.Errorf("%w: the 7z archive is encrypted", ErrPasswordRequired)
		}
		return fmt.Errorf("%w: the 7z data could not be decrypted", ErrWrongPassword)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %w", ErrMissingVolume, err)
	}
	var de *dictLimitError
	if errors.As(err, &de) {
		return unsupported("7z %v", de)
	}
	if strings.Contains(err.Error(), "unsupported") || strings.Contains(err.Error(), "unknown") {
		return unsupported("7z feature: %v", err)
	}
	return corrupt(entry, err)
}

// checkVolumeGap fails with ErrMissingVolume when a later volume of the set
// exists but one before it does not. sevenzip stops at the first missing
// volume and would only report a damaged archive.
func checkVolumeGap(first, prefix string) error {
	ents, err := os.ReadDir(filepath.Dir(first))
	if err != nil {
		return nil //nolint:nilerr // the open that follows reports the real problem
	}
	have := map[int]bool{}
	last := 0
	for _, e := range ents {
		if m := sevenZipVolume.FindStringSubmatch(e.Name()); m != nil && strings.EqualFold(m[1], prefix) {
			n, _ := strconv.Atoi(m[2])
			have[n] = true
			last = max(last, n)
		}
	}
	for n := 1; n <= last; n++ {
		if !have[n] {
			return fmt.Errorf("%w: %s.%03d", ErrMissingVolume, prefix, n)
		}
	}
	return nil
}
