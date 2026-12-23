// Package torrentmeta reads and checks what a user hands to gonzbd as a torrent: a .torrent file or a
// magnet link (GONZBD-228, GONZBD-ADR-19). It does no I/O and starts no client, so intake can name and
// refuse a torrent when it is submitted and the downloader (package torrentdl) can check the metadata
// that arrived from the swarm with the same rules.
//
// Everything in a torrent is untrusted: the file paths are written below the job's folder, so they are
// held to the rules of archive extraction (no empty or "." or ".." component, no NUL or control
// character, no separator inside a component, no link, no two files at one place, bounded length and
// depth) and are refused, never rewritten. The number of files and the total size are bounded too.
package torrentmeta

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/anacrolix/torrent/metainfo"
)

// Defaults of the limits.
const (
	// DefaultMaxFiles is the most files a torrent may hold.
	DefaultMaxFiles = 20000
	// DefaultMaxBytes is the largest total size a torrent may have: 8 TiB.
	DefaultMaxBytes = int64(8) << 40
	// MaxTorrentFile is the largest .torrent file taken.
	MaxTorrentFile = 8 << 20

	maxComponentBytes = 255
	maxPathBytes      = 4000
	maxDepth          = 128
)

// Limits bound what a torrent may hold; a zero field takes the default.
type Limits struct {
	MaxFiles int
	MaxBytes int64
}

func (l Limits) files() int {
	if l.MaxFiles > 0 {
		return l.MaxFiles
	}
	return DefaultMaxFiles
}

func (l Limits) bytes() int64 {
	if l.MaxBytes > 0 {
		return l.MaxBytes
	}
	return DefaultMaxBytes
}

// File is one file of a torrent that is downloaded (padding files are not listed).
type File struct {
	// Index is the file's place in the torrent's own file list, which is what a selection names.
	Index int `json:"index"`
	// Path is slash-separated and relative to the job's folder.
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// Summary is what is known about a torrent once its metadata is.
type Summary struct {
	InfoHash    string
	Name        string
	Files       []File
	Total       int64
	PieceLength int64
	Pieces      int
}

// ErrUnsafe wraps the refusal of a name or path that must not be written.
var ErrUnsafe = errors.New("unsafe name in torrent")

// ParseTorrent reads a .torrent file and checks it against the limits.
func ParseTorrent(raw []byte, lim Limits) (*metainfo.MetaInfo, Summary, error) {
	if len(raw) > MaxTorrentFile {
		return nil, Summary{}, fmt.Errorf("the torrent file is larger than %d MiB", MaxTorrentFile>>20)
	}
	mi, err := metainfo.Load(bytes.NewReader(raw))
	if err != nil {
		return nil, Summary{}, fmt.Errorf("not a valid torrent file: %w", err)
	}
	info, err := mi.UnmarshalInfo()
	if err != nil {
		return nil, Summary{}, fmt.Errorf("the torrent has no usable info: %w", err)
	}
	sum, err := Check(&info, mi.HashInfoBytes(), lim)
	if err != nil {
		return nil, Summary{}, err
	}
	return mi, sum, nil
}

// Magnet is what a magnet link says.
type Magnet struct {
	InfoHash string // lower-case hex
	Name     string // dn, "" when absent
	Trackers []string
}

// ParseMagnet reads a magnet link. It needs an info hash (xt=urn:btih: or urn:btmh:).
func ParseMagnet(uri string) (Magnet, error) {
	m, err := metainfo.ParseMagnetUri(strings.TrimSpace(uri))
	if err != nil {
		// A magnet that only has a v2 hash is read by the client; here a v1 hash is wanted for the name.
		if v2, err2 := metainfo.ParseMagnetV2Uri(strings.TrimSpace(uri)); err2 == nil {
			out := Magnet{Name: v2.DisplayName, Trackers: v2.Trackers}
			if v2.InfoHash.Ok {
				out.InfoHash = v2.InfoHash.Value.HexString()
			} else if v2.V2InfoHash.Ok {
				out.InfoHash = v2.V2InfoHash.Value.HexString()
			}
			if out.InfoHash != "" {
				return out, nil
			}
		}
		return Magnet{}, fmt.Errorf("not a usable magnet link: %w", err)
	}
	return Magnet{InfoHash: m.InfoHash.HexString(), Name: m.DisplayName, Trackers: m.Trackers}, nil
}

// Redacted shows a magnet link without anything but its info hash: its trackers can carry a passkey.
func Redacted(infoHash string) string { return "magnet:?xt=urn:btih:" + infoHash }

// Check validates info (file paths, links, collisions, counts and sizes) and summarises it.
func Check(info *metainfo.Info, ih metainfo.Hash, lim Limits) (Summary, error) {
	files := info.UpvertedFiles()
	if len(files) == 0 {
		return Summary{}, errors.New("the torrent holds no files")
	}
	if len(files) > lim.files() {
		return Summary{}, fmt.Errorf("the torrent holds %d files, more than the limit of %d", len(files), lim.files())
	}
	sum := Summary{InfoHash: ih.HexString(), PieceLength: info.PieceLength, Pieces: info.NumPieces()}
	name := info.BestName()
	if info.IsDir() || name != "" {
		if err := checkComponent(name); err != nil {
			return Summary{}, fmt.Errorf("the name of the torrent: %w", err)
		}
	}
	sum.Name = name
	seen := map[string]string{}
	var total int64
	for i := range files {
		f := files[i]
		if f.Length < 0 {
			return Summary{}, fmt.Errorf("file %d has a negative size", i)
		}
		total += f.Length
		if total < 0 || total > lim.bytes() {
			return Summary{}, fmt.Errorf("the torrent is larger than the limit of %d bytes", lim.bytes())
		}
		if strings.ContainsAny(f.Attr, "l") || len(f.SymlinkPath) > 0 {
			return Summary{}, fmt.Errorf("%w: file %d is a symbolic link", ErrUnsafe, i)
		}
		if strings.ContainsRune(f.Attr, 'p') {
			continue // BEP 47 padding: never stored
		}
		rel, err := RelPath(info, &f)
		if err != nil {
			return Summary{}, fmt.Errorf("file %d: %w", i, err)
		}
		// A file must not sit where another is, or below another file, case-insensitively: both
		// would be written at one place on the common file systems.
		key := strings.ToLower(rel)
		if other, dup := seen[key]; dup {
			return Summary{}, fmt.Errorf("%w: %q and %q are the same file", ErrUnsafe, other, rel)
		}
		seen[key] = rel
		sum.Files = append(sum.Files, File{Index: i, Path: rel, Size: f.Length})
	}
	for _, f := range sum.Files {
		parts := strings.Split(strings.ToLower(f.Path), "/")
		for n := 1; n < len(parts); n++ {
			if other, clash := seen[strings.Join(parts[:n], "/")]; clash {
				return Summary{}, fmt.Errorf("%w: %q is a file and a folder (%q)", ErrUnsafe, other, f.Path)
			}
		}
	}
	if len(sum.Files) == 0 {
		return Summary{}, errors.New("the torrent holds no files")
	}
	sum.Total = total
	return sum, nil
}

// RelPath returns the slash-separated path, relative to the job's folder, of a file of info: the path
// the torrent gives for a folder torrent, the torrent's name for a single file. It is the one place
// the downloader's storage and the file list take a path from, and it refuses an unsafe one.
func RelPath(info *metainfo.Info, f *metainfo.FileInfo) (string, error) {
	var parts []string
	if info.IsDir() {
		parts = f.BestPath()
		if len(parts) == 0 {
			return "", fmt.Errorf("%w: a file without a path", ErrUnsafe)
		}
	} else {
		parts = []string{info.BestName()}
	}
	if len(parts) > maxDepth {
		return "", fmt.Errorf("%w: a path deeper than %d folders", ErrUnsafe, maxDepth)
	}
	for _, p := range parts {
		if err := checkComponent(p); err != nil {
			return "", err
		}
	}
	rel := strings.Join(parts, "/")
	if len(rel) > maxPathBytes {
		return "", fmt.Errorf("%w: a path longer than %d bytes", ErrUnsafe, maxPathBytes)
	}
	return rel, nil
}

func checkComponent(c string) error {
	switch {
	case c == "" || c == "." || c == "..":
		return fmt.Errorf("%w: %q", ErrUnsafe, c)
	case len(c) > maxComponentBytes:
		return fmt.Errorf("%w: a name longer than %d bytes", ErrUnsafe, maxComponentBytes)
	case !utf8.ValidString(c):
		return fmt.Errorf("%w: a name that is not valid UTF-8", ErrUnsafe)
	}
	for _, r := range c {
		if r == '/' || r == '\\' || r == 0 || unicode.IsControl(r) {
			return fmt.Errorf("%w: %q has a separator or control character", ErrUnsafe, c)
		}
	}
	return nil
}

// Wanted splits the files of a torrent by unwanted, a test of a file's path: the indexes of the files
// that are wanted (the selection a job is made with), and the files that were left out. Nothing is
// decided here about a torrent whose files are all unwanted: the caller says that in its own words.
func Wanted(files []File, unwanted func(path string) bool) (selected []int, skipped []File) {
	for _, f := range files {
		if unwanted != nil && unwanted(f.Path) {
			skipped = append(skipped, f)
			continue
		}
		selected = append(selected, f.Index)
	}
	return selected, skipped
}

// CleanSelection returns the selection sorted and without duplicates; it refuses a negative index.
func CleanSelection(sel []int) ([]int, error) {
	seen := map[int]bool{}
	var out []int
	for _, i := range sel {
		if i < 0 {
			return nil, fmt.Errorf("a file index must not be negative (%d)", i)
		}
		if !seen[i] {
			seen[i] = true
			out = append(out, i)
		}
	}
	for i := 1; i < len(out); i++ { // insertion sort: selections are short
		for k := i; k > 0 && out[k-1] > out[k]; k-- {
			out[k-1], out[k] = out[k], out[k-1]
		}
	}
	return out, nil
}

// MagnetName is the name a magnet link gives the job: dn, else the info hash.
func MagnetName(m Magnet) string {
	if n := strings.TrimSpace(m.Name); n != "" {
		return n
	}
	return m.InfoHash
}

// LooksLikeMagnet reports whether s is a magnet link.
func LooksLikeMagnet(s string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "magnet:")
}
