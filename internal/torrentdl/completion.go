package torrentdl

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	g "github.com/anacrolix/generics"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

// completion is the piece completion store of one torrent job: which pieces were verified. It is the
// state the torrent library keeps (GONZBD-ADR-19), and it lives in gonzbd's hands:
//
//   - the library asks it, and tells it, in memory; it never writes to disk by itself and never to the
//     SQLite database (Persistent reports false, so the library does not flush a file per piece);
//   - gonzbd writes it to the state directory at bounded intervals, and only after the data files of
//     the pieces it names were fsynced (the same order as the other downloaders: bytes durable, then
//     progress committed);
//   - when gonzbd starts a job it reads the file back, and trusts it only if it belongs to this
//     torrent, has the right number of pieces and the files on disk are as long as the pieces say.
//     Anything else is dropped: the library then hashes the data that is on disk and counts the pieces
//     that pass, which is a full re-check.
//
// A bit that is set means "verified"; a piece that is not set is unknown (it is hashed when the data
// is there, downloaded otherwise).
type completion struct {
	mu    sync.Mutex
	ih    metainfo.Hash
	state []g.Option[bool] // by piece; grows as the library sets pieces
	dirty bool
	// loaded is what a state file held, applied by apply once the torrent's info is known.
	loaded *record
}

// record is the state file.
type record struct {
	Version  int    `json:"version"`
	InfoHash string `json:"info_hash"`
	Pieces   int    `json:"pieces"`
	Complete string `json:"complete"` // base64 bitmap, bit i of byte i/8 (low bit first)
}

const recordVersion = 1

func newCompletion() *completion { return &completion{} }

// Persistent is false: the library must not flush per piece, gonzbd's checkpoint does it in bulk.
func (c *completion) Persistent() bool { return false }

func (c *completion) Close() error { return nil }

func (c *completion) Get(pk metainfo.PieceKey) (storage.Completion, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if pk.Index < 0 || pk.Index >= len(c.state) {
		return storage.Completion{}, nil
	}
	v := c.state[pk.Index]
	return storage.Completion{Ok: v.Ok, Complete: v.Value}, nil
}

func (c *completion) Set(pk metainfo.PieceKey, v g.Option[bool]) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if pk.Index < 0 {
		return nil
	}
	for pk.Index >= len(c.state) {
		c.state = append(c.state, g.None[bool]())
	}
	old := c.state[pk.Index]
	c.state[pk.Index] = v
	if (old.Ok && old.Value) != (v.Ok && v.Value) {
		c.dirty = true // a piece was verified or lost
	}
	return nil
}

// verified returns how many pieces are verified.
func (c *completion) verified() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, v := range c.state {
		if v.Ok && v.Value {
			n++
		}
	}
	return n
}

// verifiedPieces returns which pieces are verified, as a copy.
func (c *completion) verifiedPieces() []bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]bool, len(c.state))
	for i, v := range c.state {
		out[i] = v.Ok && v.Value
	}
	return out
}

// isDirty reports whether a piece was verified (or lost) since the last write.
func (c *completion) isDirty() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.dirty
}

// snapshot returns the record of the pieces verified now and clears the dirty flag.
func (c *completion) snapshot(pieces int) record {
	c.mu.Lock()
	defer c.mu.Unlock()
	bits := make([]byte, (pieces+7)/8)
	for i, v := range c.state {
		if i < pieces && v.Ok && v.Value {
			bits[i/8] |= 1 << (i % 8)
		}
	}
	c.dirty = false
	return record{Version: recordVersion, InfoHash: c.ih.HexString(), Pieces: pieces, Complete: base64.StdEncoding.EncodeToString(bits)}
}

// markDirty makes the next checkpoint write the record again.
func (c *completion) markDirty() {
	c.mu.Lock()
	c.dirty = true
	c.mu.Unlock()
}

// load reads a state file. A missing or unreadable file is not an error: it means "nothing is known".
func (c *completion) load(path string) {
	b, err := os.ReadFile(path) //nolint:gosec // the path is in the state directory
	if err != nil {
		return
	}
	var r record
	if json.Unmarshal(b, &r) != nil || r.Version != recordVersion {
		return
	}
	c.mu.Lock()
	c.loaded = &r
	c.mu.Unlock()
}

// apply takes the loaded record into use if it belongs to the torrent (same info hash, same number of
// pieces) and every file is on disk at least as long as the verified pieces need. It reports how many
// pieces it trusts; a record that does not fit is dropped.
func (c *completion) apply(ih metainfo.Hash, info *metainfo.Info, onDisk func(file metainfo.FileInfo, i int) (int64, bool)) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ih = ih
	r := c.loaded
	c.loaded = nil
	if r == nil || r.InfoHash != ih.HexString() || r.Pieces != info.NumPieces() {
		return 0
	}
	bits, err := base64.StdEncoding.DecodeString(r.Complete)
	if err != nil || len(bits) != (r.Pieces+7)/8 {
		return 0
	}
	files := info.UpvertedFiles()
	pl := info.PieceLength
	// need[i] is how many bytes of file i the verified pieces make it need to hold.
	need := make([]int64, len(files))
	var off int64
	for i, f := range files {
		for p := int(off / pl); f.Length > 0 && int64(p)*pl < off+f.Length; p++ {
			if bits[p/8]&(1<<(p%8)) == 0 {
				continue
			}
			end := min(int64(p+1)*pl, off+f.Length) - off
			need[i] = max(need[i], end)
		}
		off += f.Length
	}
	for i, f := range files {
		if need[i] == 0 {
			continue
		}
		size, ok := onDisk(f, i)
		if !ok || size < need[i] {
			return 0
		}
	}
	state := make([]g.Option[bool], r.Pieces)
	n := 0
	for p := range state {
		if bits[p/8]&(1<<(p%8)) != 0 {
			state[p] = g.Some(true)
			n++
		}
	}
	c.state = state
	return n
}

// writeRecord writes r to path atomically and durably: a temporary file, fsynced, renamed over the
// old one, and the directory fsynced.
func writeRecord(path string, r record) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".pieces-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, err = tmp.Write(b)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return syncDir(dir)
}

func syncDir(dir string) error {
	d, err := os.Open(dir) //nolint:gosec // the state directory
	if err != nil {
		return err
	}
	err = d.Sync()
	if cerr := d.Close(); err == nil {
		err = cerr
	}
	return err
}

// removeRecord deletes a job's state file; a missing file is fine.
func removeRecord(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("torrentdl: remove %s: %w", path, err)
	}
	return nil
}
