package par2

import (
	"bufio"
	"bytes"
	"crypto/md5" //nolint:gosec // PAR2 mandates MD5.
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

// CreatorName is written into the creator packet.
const CreatorName = "gonzbd"

// CreateOptions describes a PAR2 set to create.
type CreateOptions struct {
	Files          []string // input files; protected under their base names
	SliceSize      int      // bytes, a multiple of 4
	RecoveryBlocks int      // total recovery slices
	FirstExponent  int      // exponent of the first recovery slice (usually 0)
	// Volumes splits the recovery blocks evenly over that many volume files
	// (default 1). VolumeBlocks, when set, gives explicit blocks per volume and
	// must sum to RecoveryBlocks.
	Volumes      int
	VolumeBlocks []int
	OutDir       string
	BaseName     string
}

type srcFile struct {
	path string
	File
}

// Create writes name.par2 (critical packets only) and name.volXX+YY.par2
// volume files (critical packets plus recovery slices) into o.OutDir. It is
// meant for building test corpora: it favours correctness over speed.
func Create(o CreateOptions, gf GF16) error {
	if gf == nil {
		gf = ReferenceGF16
	}
	if o.SliceSize <= 0 || o.SliceSize%4 != 0 {
		return errors.New("par2: slice size must be a positive multiple of 4")
	}
	if len(o.Files) == 0 || o.BaseName == "" {
		return errors.New("par2: need input files and a base name")
	}
	if o.RecoveryBlocks < 0 || o.FirstExponent < 0 || o.FirstExponent+o.RecoveryBlocks > maxExponent {
		return errors.New("par2: recovery block range out of bounds")
	}
	vols := o.VolumeBlocks
	if vols == nil && o.RecoveryBlocks > 0 {
		n := max(o.Volumes, 1)
		n = min(n, o.RecoveryBlocks)
		for i := 0; i < n; i++ {
			vols = append(vols, o.RecoveryBlocks/n+btoi(i < o.RecoveryBlocks%n))
		}
	}
	sum := 0
	for _, v := range vols {
		if v <= 0 {
			return errors.New("par2: volume block counts must be positive")
		}
		sum += v
	}
	if sum != o.RecoveryBlocks {
		return fmt.Errorf("par2: volume blocks sum to %d, want %d", sum, o.RecoveryBlocks)
	}

	ss := int64(o.SliceSize)
	files := make([]*srcFile, 0, len(o.Files))
	seen := map[string]bool{}
	for _, p := range o.Files {
		f, err := describe(p, ss)
		if err != nil {
			return err
		}
		if seen[f.Name] {
			return fmt.Errorf("par2: duplicate file name %q", f.Name)
		}
		seen[f.Name] = true
		files = append(files, f)
	}
	sort.Slice(files, func(i, j int) bool { return bytes.Compare(files[i].ID[:], files[j].ID[:]) < 0 })
	total := 0
	for _, f := range files {
		total += len(f.Slices)
	}
	if total > MaxInputSlices {
		return fmt.Errorf("par2: %d input slices exceed the limit of %d", total, MaxInputSlices)
	}

	mainBody := make([]byte, 12, 12+16*len(files))
	binary.LittleEndian.PutUint64(mainBody, uint64(ss))
	binary.LittleEndian.PutUint32(mainBody[8:], uint32(len(files))) //nolint:gosec // small
	for _, f := range files {
		mainBody = append(mainBody, f.ID[:]...)
	}
	setID := md5.Sum(mainBody) //nolint:gosec // see import
	var critical bytes.Buffer
	critical.Write(packetBytes(setID, typMain, mainBody))
	for _, f := range files {
		critical.Write(packetBytes(setID, typDesc, descBody(&f.File)))
		critical.Write(packetBytes(setID, typIFSC, ifscBody(&f.File)))
	}
	critical.Write(packetBytes(setID, typCreator, padTo4([]byte(CreatorName))))

	if err := os.MkdirAll(o.OutDir, 0o750); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(o.OutDir, o.BaseName+".par2"), critical.Bytes(), nil); err != nil {
		return err
	}
	width := max(2, len(strconv.Itoa(o.FirstExponent+o.RecoveryBlocks)))
	first := o.FirstExponent
	for _, n := range vols {
		name := fmt.Sprintf("%s.vol%0*d+%0*d.par2", o.BaseName, width, first, width, n)
		recs, err := recoveryPackets(files, setID, ss, first, n, gf)
		if err != nil {
			return err
		}
		if err := writeFile(filepath.Join(o.OutDir, name), critical.Bytes(), recs); err != nil {
			return err
		}
		first += n
	}
	return nil
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func padTo4(b []byte) []byte {
	for len(b)%4 != 0 {
		b = append(b, 0)
	}
	return b
}

func descBody(f *File) []byte {
	b := make([]byte, 56, 56+len(f.Name)+3)
	copy(b, f.ID[:])
	copy(b[16:], f.MD5[:])
	copy(b[32:], f.MD5_16k[:])
	binary.LittleEndian.PutUint64(b[48:], uint64(f.Length)) //nolint:gosec // non-negative
	return padTo4(append(b, f.Name...))
}

func ifscBody(f *File) []byte {
	b := make([]byte, 16, 16+20*len(f.Slices))
	copy(b, f.ID[:])
	for _, s := range f.Slices {
		b = append(b, s.MD5[:]...)
		b = binary.LittleEndian.AppendUint32(b, s.CRC32)
	}
	return b
}

func writeFile(path string, critical []byte, recs [][]byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o640) //nolint:gosec // output path chosen by caller
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	_, _ = w.Write(critical)
	for _, r := range recs {
		_, _ = w.Write(r)
	}
	if err := w.Flush(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// describe hashes a source file: whole-file MD5, 16 KiB MD5 and per-slice
// MD5+CRC32 (last slice zero-padded).
func describe(path string, ss int64) (*srcFile, error) {
	fh, err := os.Open(path) //nolint:gosec // caller-supplied
	if err != nil {
		return nil, err
	}
	defer func() { _ = fh.Close() }()
	st, err := fh.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("par2: %s is not a regular file", path)
	}
	f := &srcFile{path: path}
	f.Name = filepath.Base(path)
	f.Length = st.Size()
	whole := md5.New() //nolint:gosec // see import
	buf := make([]byte, ss)
	var head []byte
	for off := int64(0); off < f.Length; off += ss {
		n, err := io.ReadFull(fh, buf[:min(ss, f.Length-off)])
		if err != nil {
			return nil, err
		}
		clear(buf[n:])
		_, _ = whole.Write(buf[:n])
		if off == 0 {
			head = append(head, buf[:min(n, 16384)]...)
		}
		if off < 16384 && off > 0 {
			head = append(head, buf[:min(n, int(16384-off))]...)
		}
		f.Slices = append(f.Slices, SliceSum{MD5: md5.Sum(buf), CRC32: crc32Of(buf)}) //nolint:gosec // see import
	}
	copy(f.MD5[:], whole.Sum(nil))
	f.MD5_16k = md5.Sum(head) //nolint:gosec // see import
	f.sliceCnt = len(f.Slices)
	idb := append(append([]byte{}, f.MD5_16k[:]...), binary.LittleEndian.AppendUint64(nil, uint64(f.Length))...) //nolint:gosec // non-negative
	idb = append(idb, f.Name...)
	f.ID = md5.Sum(idb) //nolint:gosec // see import
	return f, nil
}

// recoveryPackets computes n recovery slices starting at exponent first.
func recoveryPackets(files []*srcFile, setID [16]byte, ss int64, first, n int, gf GF16) ([][]byte, error) {
	acc := make([][]byte, n)
	for i := range acc {
		acc[i] = make([]byte, ss)
	}
	buf := make([]byte, ss)
	idx := 0
	for _, f := range files {
		fh, err := os.Open(f.path) //nolint:gosec // caller-supplied
		if err != nil {
			return nil, err
		}
		for off := int64(0); off < f.Length; off += ss {
			k, err := io.ReadFull(fh, buf[:min(ss, f.Length-off)])
			if err != nil {
				_ = fh.Close()
				return nil, err
			}
			clear(buf[k:])
			c := inputConstant(idx)
			for j := range acc {
				gf.MulAdd(acc[j], buf, gfPow(c, uint32(first+j))) //nolint:gosec // bounded by maxExponent
			}
			idx++
		}
		_ = fh.Close()
	}
	out := make([][]byte, n)
	for j := range out {
		body := make([]byte, 4, 4+ss)
		binary.LittleEndian.PutUint32(body, uint32(first+j)) //nolint:gosec // bounded
		out[j] = packetBytes(setID, typRecv, append(body, acc[j]...))
	}
	return out, nil
}
