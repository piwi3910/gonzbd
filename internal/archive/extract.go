// Package archive extracts RAR (RAR4 and RAR5, through the vendored UnRAR
// library), ZIP, 7z (including multi-volume and encrypted) and tar, tar.gz and
// tar.xz archives into a job directory.
//
// Extraction never lets a third-party library write files. UnRAR decodes into
// memory and hands data back to Go, and every output file is created through
// one path-safe sink (sink.go). The supported formats and the rules the sink
// enforces are documented in docs/archive-formats.md.
package archive

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// Options configure Extract.
type Options struct {
	// Dest is the directory to extract into. It is created if missing. It
	// should be an empty staging directory owned by the job: an entry whose
	// name already exists in Dest is rejected, never overwritten.
	Dest string
	// Password decrypts RAR and 7z archives (data and headers). Empty means none.
	// It is never logged or included in an error.
	Password string
	// MaxDepth is reserved for nested archive extraction and is ignored.
	MaxDepth int
	// MaxDictMB bounds the memory a RAR entry's dictionary may need. Zero
	// means 1024 MiB; larger dictionaries fail with ErrUnsupported.
	MaxDictMB int
	// OnEntry, if set, is called once per extracted, sanitized or rejected
	// entry. It runs on the extracting goroutine (for a ZIP, on the goroutine
	// that finishes the entry, one call at a time) and must not block.
	OnEntry func(EntryEvent)
	// OnProgress, if set, receives how much of the archive has been
	// processed: done of total, in bytes of the archive's own (packed) data,
	// as the entries are written. It can be called for every chunk written, from
	// several goroutines at once when the entries of a ZIP are copied
	// concurrently, and must be cheap, safe for that and not block. For a
	// RAR archive total is TotalHint, so no progress is reported without it.
	OnProgress func(done, total int64)
	// TotalHint is the combined size of the archive's volumes in bytes.
	TotalHint int64
	// NextVolume is asked for a RAR volume that UnRAR cannot find where it
	// expects it (name is the expected path). For direct unpack it may block
	// until the volume has been downloaded; it should honor the context it was
	// created with. Returning an error aborts extraction with ErrMissingVolume.
	// The default accepts name if the file exists and fails otherwise.
	NextVolume func(name string) (string, error)
	// Volumes are the file names of a multi-volume 7z or ZIP set in reading
	// order (the volume with the end header or the central directory last).
	// Together with NextVolume they make a direct unpack of such a set: the
	// archive is read while the volumes are still downloading, every volume
	// is asked for when a read first needs it, and an entry waits for the
	// volumes it spans (lazyvol.go). Without them the volumes are looked up
	// next to the archive and must all be there.
	Volumes []string
	// MaxBytes and MaxFiles, when positive, bound what is written: the total
	// size of the extracted files and their count. Extraction stops with
	// ErrLimit when one is exceeded.
	MaxBytes int64
	MaxFiles int
	// RefuseAbsolute rejects an entry whose name is absolute (a leading slash
	// or a drive letter) instead of extracting it as a relative path.
	RefuseAbsolute bool
	// KeepOnError keeps the files that were completely extracted and verified
	// when extraction fails. By default everything this call created is
	// removed on failure so a failed job leaves nothing behind.
	KeepOnError bool
}

// Result is what an Extract call produced.
type Result struct {
	// Files are the extracted regular files as slash-separated paths relative
	// to Dest, in extraction order.
	Files []string
	// Rejected are entries that were refused (traversal, links, collisions,
	// unusable names). They are also reported through Options.OnEntry.
	Rejected []Rejection
	// Bytes is the total size of Files.
	Bytes int64
	// Synced lists the files that were fsynced while the extraction ran and
	// that the fsync provably covers (see storage.SyncClosed), so a caller that
	// remembers them does not fsync them again.
	Synced []Synced
}

var (
	rarMagic    = []byte("Rar!\x1a\x07")
	zipMagics   = [][]byte{[]byte("PK\x03\x04"), []byte("PK\x05\x06")}
	zipSpanned  = []byte("PK\x07\x08")
	zipPartName = lazyre.New(`(?i)\.z\d\d$`)
)

// Extract extracts the archive at archivePath (the first volume for
// multi-volume RAR) into o.Dest. The format is detected from the file's magic
// bytes, not its extension.
//
// On error the returned Result is empty unless o.KeepOnError is set; rejected
// entries are returned either way. Errors match ErrWrongPassword,
// ErrPasswordRequired, ErrCorrupt, ErrMissingVolume or ErrUnsupported where
// they apply, and context errors when ctx ends.
func Extract(ctx context.Context, archivePath string, o Options) (Result, error) {
	if o.Dest == "" {
		return Result{}, errors.New("archive: Options.Dest is required")
	}
	root, err := filepath.Abs(o.Dest)
	if err != nil {
		return Result{}, err
	}
	kind, err := detect(archivePath)
	if err != nil {
		return Result{}, err
	}
	//nolint:gosec // job directories must stay traversable by the media apps that import from them
	if err := os.MkdirAll(root, 0o755); err != nil {
		return Result{}, fmt.Errorf("archive: create destination: %w", err)
	}
	s := newSink(root, &o)
	switch kind {
	case formatRAR:
		err = extractRAR(ctx, archivePath, &o, s)
	case formatZIP:
		err = extractZIP(ctx, archivePath, &o, s)
	case format7z:
		err = extract7z(ctx, archivePath, &o, s)
	case formatTar:
		err = extractTar(ctx, archivePath, tarPlain, &o, s)
	case formatTarGzip:
		err = extractTar(ctx, archivePath, tarGzip, &o, s)
	case formatTarXZ:
		err = extractTar(ctx, archivePath, tarXZ, &o, s)
	case formatTarBzip2:
		err = extractTar(ctx, archivePath, tarBzip2, &o, s)
	case formatTarZstd:
		err = extractTar(ctx, archivePath, tarZstd, &o, s)
	}
	var synced []Synced
	if s.behind != nil {
		s.behind.wait()
		synced = s.behind.synced
	}
	if err != nil {
		if !o.KeepOnError {
			s.rollback()
		}
		return Result{Files: s.files, Rejected: s.rejected, Bytes: s.bytes}, err
	}
	return Result{Files: s.files, Rejected: s.rejected, Bytes: s.bytes, Synced: synced}, nil
}

type format int

const (
	formatRAR format = iota + 1
	formatZIP
	format7z
	formatTar
	formatTarGzip
	formatTarXZ
	formatTarBzip2
	formatTarZstd
)

// IsRARSFX reports whether the file is an executable with a RAR archive behind
// its stub (a self-extracting archive). The stub is never run: UnRAR skips it.
func IsRARSFX(path string) bool {
	f, err := os.Open(path) //nolint:gosec // the path is chosen by the caller
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, 4)
	if n, _ := io.ReadFull(f, head); n < 4 || !isExecutable(head) {
		return false
	}
	return rarSFXOffset(f) >= 0
}

// maxSFXSize is how far into a file UnRAR looks for the signature (MAXSFXSIZE).
const maxSFXSize = 0x400000

var rarSignatures = [][]byte{[]byte("Rar!\x1a\x07\x00"), []byte("Rar!\x1a\x07\x01\x00")}

// isExecutable reports whether head starts like a Windows (MZ), Linux (ELF) or
// macOS (Mach-O) executable, the stubs of a self-extracting archive.
func isExecutable(head []byte) bool {
	switch {
	case bytes.HasPrefix(head, []byte("MZ")), bytes.HasPrefix(head, []byte("\x7fELF")):
		return true
	case len(head) >= 4:
		switch string(head[:4]) {
		case "\xfe\xed\xfa\xce", "\xfe\xed\xfa\xcf", "\xce\xfa\xed\xfe", "\xcf\xfa\xed\xfe", "\xca\xfe\xba\xbe":
			return true
		}
	}
	return false
}

// rarSFXOffset returns where a RAR signature starts within the first
// maxSFXSize bytes of f, or -1.
func rarSFXOffset(f *os.File) int {
	buf := make([]byte, maxSFXSize)
	n, _ := io.ReadFull(io.NewSectionReader(f, 0, maxSFXSize), buf)
	buf = buf[:n]
	best := -1
	for _, sig := range rarSignatures {
		if i := bytes.Index(buf, sig); i >= 0 && (best < 0 || i < best) {
			best = i
		}
	}
	return best
}

// hasSibling reports whether a file with the same name as path but the
// extension ext (compared without regard to case) is in the same directory.
func hasSibling(path, ext string) bool {
	stem := filepath.Base(path)
	stem = stem[:len(stem)-len(filepath.Ext(stem))]
	ents, _ := os.ReadDir(filepath.Dir(path))
	for _, e := range ents {
		if strings.EqualFold(e.Name(), stem+ext) {
			return true
		}
	}
	return false
}

func detect(path string) (format, error) {
	f, err := os.Open(path) //nolint:gosec // the archive path is chosen by the caller
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return 0, fmt.Errorf("%w: %s", ErrMissingVolume, filepath.Base(path))
		}
		return 0, fmt.Errorf("archive: %w", err)
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return 0, fmt.Errorf("archive: %w", err)
	}
	head = head[:n]
	switch {
	case bytes.HasPrefix(head, rarMagic):
		return formatRAR, nil
	case bytes.HasPrefix(head, sevenZipMagic):
		return format7z, nil
	case isExecutable(head) && rarSFXOffset(f) >= 0:
		return formatRAR, nil // a self-extracting RAR archive: UnRAR finds the data behind the stub
	case bytes.HasPrefix(head, gzipMagic):
		return formatTarGzip, nil
	case bytes.HasPrefix(head, xzMagic):
		return formatTarXZ, nil
	case bytes.HasPrefix(head, bzip2Magic) && len(head) > 3 && head[3] >= '1' && head[3] <= '9':
		return formatTarBzip2, nil
	case bytes.HasPrefix(head, zstdMagic):
		return formatTarZstd, nil
	case len(head) >= 262 && bytes.HasPrefix(head[257:], []byte("ustar")):
		return formatTar, nil
	case sevenZipVolume.MatchString(filepath.Base(path)):
		return 0, unsupported("a multi-volume 7z must be opened from its first volume (.7z.001), not %s", filepath.Base(path))
	case strings.HasSuffix(strings.ToLower(path), ".tar") && len(head) >= 512:
		return formatTar, nil // a v7 tar has no magic; the tar reader checks the header checksum
	case strings.HasSuffix(strings.ToLower(path), ".zip") && hasSibling(path, ".z01"):
		return formatZIP, nil // the last part of a spanned ZIP starts in the middle of an entry
	case bytes.HasPrefix(head, zipSpanned) || zipPartName.MatchString(path) || zipNumRe.MatchString(filepath.Base(path)):
		return formatZIP, nil // a split ZIP: openZIPSet gathers the parts
	}
	for _, m := range zipMagics {
		if bytes.HasPrefix(head, m) {
			return formatZIP, nil
		}
	}
	if strings.HasSuffix(strings.ToLower(path), ".zip") {
		// The last part of a spanned ZIP whose earlier parts are missing: its
		// directory says it is part of a set.
		if d, err := lastDiskNumber(path); err == nil && d > 0 {
			return formatZIP, nil
		}
	}
	return 0, unsupported("unrecognized archive format (not RAR, ZIP, 7z or tar)")
}
