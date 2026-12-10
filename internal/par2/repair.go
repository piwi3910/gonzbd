package par2

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// RepairOptions tunes Repair.
type RepairOptions struct {
	// OutDir receives repaired and renamed files. Empty (or equal to the
	// directory passed to Repair) repairs in place: rebuilt files replace the
	// damaged ones atomically, renamed files get their original names back and
	// a renamed source that was rebuilt is removed. With a different OutDir only
	// repaired or renamed files are written there; the source files stay.
	OutDir string
	// MemoryLimit bounds the working buffers in bytes (default 128 MiB). The
	// slice data is processed in chunks so that (missing+3) chunks fit.
	MemoryLimit int64
}

const (
	defaultMemoryLimit = 128 << 20
	minChunk           = 4096
	tmpSuffix          = ".par2repair.tmp"
)

type input struct {
	fi    int   // index into the recovery files
	start int64 // file offset of the slice
	real  int64 // bytes of real data in the slice (rest is zero padding)
	c     uint16
	bad   bool
}

// Repair rebuilds the bad blocks listed in report (from Verify) using the
// recovery slices of set, writes the repaired files, verifies them against the
// whole-file MD5 and publishes them under their original names.
func Repair(set *Set, dir string, report *Report, gf GF16, o RepairOptions) (err error) {
	if gf == nil {
		gf = ReferenceGF16
	}
	if err := set.Validate(); err != nil {
		return err
	}
	files := set.RecoveryFiles()
	if report == nil || len(report.Files) != len(files) {
		return errors.New("par2: report does not match the set")
	}
	for i, f := range files {
		if report.Files[i].ID != f.ID || !safeName(f.Name) {
			return errors.New("par2: report does not match the set or has unsafe names")
		}
	}
	outDir := o.OutDir
	if outDir == "" {
		outDir = dir
	}
	inPlace := filepath.Clean(outDir) == filepath.Clean(dir)
	ss := set.SliceSize

	var inputs []input
	var bad []int // indices into inputs
	rebuild := make([]bool, len(files))
	anyWork := false
	for fi, f := range files {
		fr := &report.Files[fi]
		rebuild[fi] = !fr.Intact
		if !fr.Intact || fr.Renamed {
			anyWork = true
		}
		for s := 0; s < f.NumSlices(ss); s++ {
			in := input{fi: fi, start: int64(s) * ss, c: inputConstant(len(inputs))}
			in.real = min(ss, f.Length-in.start)
			if !fr.Found || s >= len(fr.Slices) || fr.Slices[s] != SliceGood {
				in.bad = true
				rebuild[fi] = true
				bad = append(bad, len(inputs))
			}
			inputs = append(inputs, in)
		}
	}
	if !anyWork {
		return nil
	}
	k := len(bad)
	exps := set.Exponents()
	if k > len(exps) {
		return fmt.Errorf("%w: %d blocks to rebuild, %d recovery blocks available", ErrNotEnoughRecovery, k, len(exps))
	}

	var chosen []uint32
	var inv [][]uint16
	if k > 0 {
		chosen, inv, err = solve(inputs, bad, exps)
		if err != nil {
			return err
		}
	}

	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return err
	}
	rd := newReaders()
	defer rd.closeAll()
	outs := make([]*os.File, len(files))
	tmps := make([]string, len(files))
	published := false
	defer func() {
		for i, f := range outs {
			if f != nil {
				_ = f.Close()
			}
			if !published && tmps[i] != "" {
				_ = os.Remove(tmps[i])
			}
		}
	}()
	for fi, f := range files {
		if !rebuild[fi] {
			continue
		}
		tmps[fi] = filepath.Join(outDir, f.Name+tmpSuffix)
		_ = os.Remove(tmps[fi])
		out, err := os.OpenFile(tmps[fi], os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640) //nolint:gosec // name validated by safeName
		if err != nil {
			return err
		}
		outs[fi] = out
		if err := out.Truncate(f.Length); err != nil {
			return err
		}
	}

	limit := o.MemoryLimit
	if limit <= 0 {
		limit = defaultMemoryLimit
	}
	cs := min(ss, max(limit/int64(k+3), minChunk))
	cs &^= 3
	rbuf := make([][]byte, k)
	for j := range rbuf {
		rbuf[j] = make([]byte, cs)
	}
	src := make([]byte, cs)
	acc := make([]byte, cs)
	for off := int64(0); off < ss; off += cs {
		n := min(cs, ss-off)
		for j, e := range chosen {
			if err := rd.readRecovery(set.Recovery[e], rbuf[j][:n], off); err != nil {
				return err
			}
		}
		for idx := range inputs {
			in := &inputs[idx]
			if in.bad || (k == 0 && !rebuild[in.fi]) {
				continue
			}
			have := max(0, min(n, in.real-off))
			if have > 0 {
				if err := rd.readAt(report.Files[in.fi].Path, src[:have], in.start+off); err != nil {
					return fmt.Errorf("par2: reading %s: %w", report.Files[in.fi].Name, err)
				}
			}
			clear(src[have:n])
			if outs[in.fi] != nil && have > 0 {
				if _, err := outs[in.fi].WriteAt(src[:have], in.start+off); err != nil {
					return err
				}
			}
			for j, e := range chosen {
				gf.MulAdd(rbuf[j][:n], src[:n], gfPow(in.c, e))
			}
		}
		for m, bi := range bad {
			in := &inputs[bi]
			have := max(0, min(n, in.real-off))
			if have == 0 {
				continue
			}
			clear(acc[:n])
			for j := range chosen {
				gf.MulAdd(acc[:n], rbuf[j][:n], inv[m][j])
			}
			if _, err := outs[in.fi].WriteAt(acc[:have], in.start+off); err != nil {
				return err
			}
		}
	}

	for fi, f := range files {
		if outs[fi] == nil {
			continue
		}
		if err := outs[fi].Close(); err != nil {
			return err
		}
		outs[fi] = nil
		_, intact, _, err := checkFile(tmps[fi], f, ss)
		if err != nil {
			return err
		}
		if !intact {
			return fmt.Errorf("par2: repaired %q does not match its MD5", f.Name)
		}
	}

	published = true
	for fi, f := range files {
		fr := &report.Files[fi]
		final := filepath.Join(outDir, f.Name)
		switch {
		case rebuild[fi]:
			if err := os.Rename(tmps[fi], final); err != nil {
				return err
			}
			if inPlace && fr.Found && fr.Path != final {
				_ = os.Remove(fr.Path)
			}
		case fr.Renamed:
			if _, err := os.Lstat(final); err == nil {
				return fmt.Errorf("par2: cannot restore name %q: already exists", f.Name)
			}
			if inPlace {
				if err := os.Rename(fr.Path, final); err != nil {
					return err
				}
			} else if err := copyFile(fr.Path, final); err != nil {
				return err
			}
		}
	}
	return nil
}

// solve picks len(bad) linearly independent recovery exponents and returns them
// with the inverse of their coefficient matrix. Row j of the matrix holds
// c_m^e_j for the missing inputs m.
func solve(inputs []input, bad []int, exps []uint32) ([]uint32, [][]uint16, error) {
	k := len(bad)
	type basisRow struct {
		pivot int
		row   []uint16
	}
	var basis []basisRow
	var chosen []uint32
	var rows [][]uint16
	for _, e := range exps {
		if len(chosen) == k {
			break
		}
		row := make([]uint16, k)
		for m, bi := range bad {
			row[m] = gfPow(inputs[bi].c, e)
		}
		red := append([]uint16(nil), row...)
		for _, b := range basis {
			if f := red[b.pivot]; f != 0 {
				for c := range red {
					red[c] ^= gfMul(f, b.row[c])
				}
			}
		}
		p := -1
		for c, v := range red {
			if v != 0 {
				p = c
				break
			}
		}
		if p < 0 {
			continue // dependent on rows already chosen
		}
		iv := gfInv(red[p])
		for c := range red {
			red[c] = gfMul(red[c], iv)
		}
		// Keep earlier basis rows reduced w.r.t. the new pivot so the
		// elimination above stays consistent regardless of order.
		for i := range basis {
			if f := basis[i].row[p]; f != 0 {
				for c := range red {
					basis[i].row[c] ^= gfMul(f, red[c])
				}
			}
		}
		basis = append(basis, basisRow{p, red})
		chosen = append(chosen, e)
		rows = append(rows, row)
	}
	if len(chosen) < k {
		return nil, nil, fmt.Errorf("%w: the available recovery blocks cannot rebuild %d blocks (linearly dependent)", ErrNotEnoughRecovery, k)
	}
	inv, err := invert(rows)
	if err != nil {
		return nil, nil, err
	}
	return chosen, inv, nil
}

// invert returns the inverse of a square matrix over GF(2^16) (Gauss-Jordan).
func invert(a [][]uint16) ([][]uint16, error) {
	k := len(a)
	m := make([][]uint16, k)
	for i := range m {
		m[i] = make([]uint16, 2*k)
		copy(m[i], a[i])
		m[i][k+i] = 1
	}
	for col := 0; col < k; col++ {
		p := -1
		for r := col; r < k; r++ {
			if m[r][col] != 0 {
				p = r
				break
			}
		}
		if p < 0 {
			return nil, errors.New("par2: singular recovery matrix")
		}
		m[col], m[p] = m[p], m[col]
		iv := gfInv(m[col][col])
		for c := range m[col] {
			m[col][c] = gfMul(m[col][c], iv)
		}
		for r := 0; r < k; r++ {
			if r == col || m[r][col] == 0 {
				continue
			}
			f := m[r][col]
			for c := range m[r] {
				m[r][c] ^= gfMul(f, m[col][c])
			}
		}
	}
	out := make([][]uint16, k)
	for i := range out {
		out[i] = m[i][k:]
	}
	return out, nil
}

// readers caches open files so recovery volumes and sources are not reopened
// for every chunk, while bounding the number of open descriptors.
type readers struct{ open map[string]*os.File }

func newReaders() *readers { return &readers{open: map[string]*os.File{}} }

func (r *readers) get(path string) (*os.File, error) {
	if f := r.open[path]; f != nil {
		return f, nil
	}
	if len(r.open) >= 128 {
		r.closeAll()
	}
	f, err := os.Open(path) //nolint:gosec // job-owned paths
	if err != nil {
		return nil, err
	}
	r.open[path] = f
	return f, nil
}

func (r *readers) closeAll() {
	for p, f := range r.open {
		_ = f.Close()
		delete(r.open, p)
	}
}

func (r *readers) readAt(path string, p []byte, off int64) error {
	f, err := r.get(path)
	if err != nil {
		return err
	}
	_, err = f.ReadAt(p, off)
	if errors.Is(err, io.EOF) && len(p) == 0 {
		return nil
	}
	return err
}

func (r *readers) readRecovery(rs RecoverySlice, p []byte, off int64) error {
	if rs.ra != nil {
		_, err := rs.ra.ReadAt(p, rs.Offset+off)
		return err
	}
	return r.readAt(rs.Path, p, rs.Offset+off)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src) //nolint:gosec // job-owned
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640) //nolint:gosec // name validated
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}
