package intake

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/piwi3910/gonzbd/internal/archive"
)

// NZB archives (GONZBD-186): a zip, 7z or rar that holds several NZB files
// becomes one job per NZB, as NZBGet 26 does. The jobs are named after the
// NZB files (their folder in the archive is dropped), take the archive's
// category, priority and options, and are recorded together in one
// transaction. Files in the archive that are not NZBs are ignored. An archive
// is refused as a whole when it is password protected, holds a nested archive,
// an entry that is a link or would leave the extraction folder, more than
// MaxArchiveEntries files, more than MaxArchiveBytes uncompressed bytes, or an
// NZB larger than MaxNZBBytes.
//
// A zip with at most one NZB is not expanded: the job keeps the zip as its
// stored NZB, as before. Every other archive is extracted to a private
// temporary folder and removed again. In the main process the extraction runs
// in a worker subprocess (ArchiveExtract), so RAR is only ever read there.

const (
	defaultMaxArchiveEntries = 100
	defaultMaxArchiveBytes   = 256 << 20
)

// ArchiveExtractor extracts the archive at path into the empty folder dest,
// writing at most maxFiles files and maxBytes bytes in all. It returns the
// slash-separated paths of the files written and the entries it refused (a
// traversal, link or other unsafe entry). Errors match the archive package's
// sentinels (ErrPasswordRequired, ErrWrongPassword, ErrLimit, ErrUnsupported,
// ErrCorrupt).
type ArchiveExtractor func(ctx context.Context, path, dest string, maxBytes int64, maxFiles int) (files []string, rejected []archive.Rejection, err error)

// extractInProcess is the default extractor, for tests and for a Service built
// without a worker supervisor. It never reads a RAR: that needs the worker.
func extractInProcess(ctx context.Context, p, dest string, maxBytes int64, maxFiles int) ([]string, []archive.Rejection, error) {
	if sniffArchiveFile(p) == kindRar {
		return nil, nil, errors.New("a RAR archive needs the extract worker")
	}
	res, err := archive.Extract(ctx, p, archive.Options{Dest: dest, MaxBytes: maxBytes, MaxFiles: maxFiles, RefuseAbsolute: true})
	return res.Files, res.Rejected, err
}

func sniffArchiveFile(p string) archiveKind {
	f, err := os.Open(p) //nolint:gosec // a temporary file this package wrote
	if err != nil {
		return notArchive
	}
	defer func() { _ = f.Close() }()
	head := make([]byte, 8)
	n, _ := f.Read(head)
	return sniffArchive(head[:n])
}

type archiveKind int

const (
	notArchive archiveKind = iota
	kindZip
	kind7z
	kindRar
)

func sniffArchive(b []byte) archiveKind {
	switch {
	case bytes.HasPrefix(b, []byte("PK\x03\x04")), bytes.HasPrefix(b, []byte("PK\x05\x06")):
		return kindZip
	case bytes.HasPrefix(b, []byte{'7', 'z', 0xbc, 0xaf, 0x27, 0x1c}):
		return kind7z
	case bytes.HasPrefix(b, []byte("Rar!")):
		return kindRar
	}
	return notArchive
}

func isNZBEntry(name string) bool { return strings.HasSuffix(strings.ToLower(name), ".nzb") }

func nestedArchiveName(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".zip", ".7z", ".rar", ".tar", ".tgz", ".gz", ".bz2", ".xz":
		return true
	}
	return false
}

// ExpandArchives replaces every submission that holds an archive of several
// NZBs by one submission per NZB, in order. Other submissions are returned
// unchanged. It is safe to call twice: an expanded submission is not expanded
// again.
func (s *Service) ExpandArchives(ctx context.Context, subs []Submission) ([]Submission, error) {
	subs, err := s.ResolveRemote(ctx, subs)
	if err != nil {
		return nil, err
	}
	if err := s.checkKinds(ctx, subs); err != nil {
		return nil, err
	}
	var out []Submission
	for i, sub := range subs {
		if sub.Debrid != "" {
			if out != nil {
				out = append(out, sub)
			}
			continue
		}
		exp, err := s.expandArchive(ctx, sub)
		if err != nil {
			return nil, err
		}
		if out == nil && len(exp) == 1 {
			continue
		}
		if out == nil {
			out = append(out, subs[:i]...)
		}
		out = append(out, exp...)
	}
	if out == nil {
		return subs, nil
	}
	return out, nil
}

func archiveErr(label string, err error) error {
	switch {
	case errors.Is(err, archive.ErrPasswordRequired), errors.Is(err, archive.ErrWrongPassword):
		return &InputError{Title: "password-protected archive: " + label, Detail: "an archive of NZBs must not be encrypted"}
	case errors.Is(err, archive.ErrLimit):
		return &InputError{Title: "archive too large: " + label, Detail: err.Error()}
	}
	return &InputError{Title: "unsupported archive: " + label, Detail: err.Error()}
}

func (s *Service) expandArchive(ctx context.Context, sub Submission) ([]Submission, error) {
	if len(sub.NZB) == 0 || sub.ArchiveKey != "" {
		return []Submission{sub}, nil
	}
	kind := sniffArchive(sub.NZB)
	if kind == notArchive {
		return []Submission{sub}, nil
	}
	label := sub.Filename
	if label == "" {
		label = "the archive"
	}
	if kind == kindZip {
		zr, err := zip.NewReader(bytes.NewReader(sub.NZB), int64(len(sub.NZB)))
		if err != nil {
			return []Submission{sub}, nil // prepare reports a corrupt zip
		}
		n := 0
		for _, f := range zr.File {
			if f.Flags&0x1 != 0 {
				return nil, archiveErr(label, archive.ErrPasswordRequired)
			}
			if !f.FileInfo().IsDir() && isNZBEntry(f.Name) {
				n++
			}
		}
		if n <= 1 {
			return []Submission{sub}, nil
		}
	}
	tmp, err := os.MkdirTemp(s.o.TempDir, "gonzbd-nzbarchive-")
	if err != nil {
		return nil, fmt.Errorf("intake: temporary folder for an NZB archive: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	src := filepath.Join(tmp, "upload.arc")
	if err := os.WriteFile(src, sub.NZB, 0o600); err != nil {
		return nil, fmt.Errorf("intake: write an NZB archive: %w", err)
	}
	dest := filepath.Join(tmp, "out")
	files, rejected, err := s.o.ArchiveExtract(ctx, src, dest, s.o.MaxArchiveBytes, s.o.MaxArchiveEntries)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, archiveErr(label, err)
	}
	if len(rejected) > 0 {
		r := rejected[0]
		return nil, &InputError{Title: "unsafe archive: " + label, Detail: fmt.Sprintf("entry %q refused: %s", r.Name, r.Reason)}
	}
	sort.Strings(files)
	sum := sha256.Sum256(sub.NZB)
	keyBase := hex.EncodeToString(sum[:])
	var out []Submission
	for _, rel := range files {
		if nestedArchiveName(rel) && !isNZBEntry(rel) {
			return nil, &InputError{Title: "nested archive: " + label, Detail: "entry " + strconv.Quote(rel) + " is an archive; an archive of NZBs holds NZB files only"}
		}
		if !isNZBEntry(rel) {
			continue
		}
		raw, err := readCapped(filepath.Join(dest, filepath.FromSlash(rel)), s.o.MaxNZBBytes)
		if err != nil {
			return nil, &InputError{Title: "NZB too large: " + path.Base(rel), Detail: err.Error()}
		}
		if sniffArchive(raw) != notArchive {
			return nil, &InputError{Title: "nested archive: " + label, Detail: "entry " + strconv.Quote(rel) + " is an archive, not an NZB"}
		}
		e := sub
		e.NZB, e.Filename, e.ArchiveKey = raw, path.Base(rel), keyBase+":"+rel
		out = append(out, e)
	}
	if len(out) == 0 {
		return nil, &InputError{Title: "no NZB in the archive: " + label, Detail: "the archive holds no .nzb file"}
	}
	if len(out) > 1 {
		for i := range out {
			out[i].Name = "" // one name cannot fit several jobs; each takes its file's name
		}
	}
	return out, nil
}
