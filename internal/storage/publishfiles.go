package storage

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// FileMove places one file of a staged tree: From is its slash-separated path in the tree,
// To its slash-separated path below the destination folder.
type FileMove struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// ErrDestinationFile means a file to publish would land on one that is there already.
var ErrDestinationFile = errors.New("storage: the destination file exists")

// ErrOutsideDestination means the destination resolves outside the folder it must stay in.
var ErrOutsideDestination = errors.New("storage: the destination is outside the folder it must stay in")

// PublishFiles places the files of the staged tree src one by one under destDir, which may exist
// and hold other files (a sorted job shares its folder, GONZBD-191). A file is never overwritten:
// moves name free paths (see FreeFile) and PublishFiles refuses one that is taken. destDir must
// stay inside root once links are resolved. Each file appears whole: on one filesystem it is
// hard-linked to its name and the staged name removed; across filesystems it is copied beside
// its name, validated by size and SHA-256, and only then linked. Nothing in src is deleted
// except the staged names of files that were placed. Folders it creates get the configured
// owner and mode, and so does every placed file.
//
// With resume, a file that is already at its place with the same content counts as placed (a
// run that stopped halfway comes back here with the same moves).
func PublishFiles(ctx context.Context, root, src, destDir string, moves []FileMove, o PublishOptions, resume bool) error {
	if o.CopyFile == nil {
		o.CopyFile = copyFile
	}
	created, err := mkdirAllTracked(destDir)
	if err != nil {
		return err
	}
	if err := within(root, destDir); err != nil {
		return err
	}
	var ms []movePair
	for _, m := range moves {
		from := filepath.Join(src, filepath.FromSlash(m.From))
		to := filepath.Join(destDir, filepath.FromSlash(m.To))
		if rel, err := filepath.Rel(destDir, to); err != nil || !filepath.IsLocal(rel) {
			return fmt.Errorf("%w: %s", ErrOutsideDestination, m.To)
		}
		ms = append(ms, movePair{from, to})
	}
	// Every file reaches the disk before its name appears: the files that
	// are linked are synced together, the ones that are copied are copied and
	// synced together, and only then is each placed.
	prepared, err := prepareMoves(ctx, ms, o)
	if err != nil {
		return err
	}
	crossed := false
	for _, m := range ms {
		if err := ctx.Err(); err != nil {
			return err
		}
		c, err := placeFile(ctx, m.from, m.to, o, resume, prepared[m.to])
		if err != nil {
			return err
		}
		crossed = crossed || c
		if err := o.applyOwnership(m.to); err != nil {
			return err
		}
	}
	for _, d := range created {
		if err := o.applyOwnership(d); err != nil {
			return err
		}
	}
	if crossed && o.OnCrossDevice != nil {
		o.OnCrossDevice()
	}
	dirs := map[string]bool{destDir: true}
	for _, m := range ms {
		dirs[filepath.Dir(m.to)] = true
	}
	var list []string
	for d := range dirs {
		list = append(list, d)
	}
	return syncDirs(list, o)
}

type movePair struct{ from, to string }

// prepareMoves does the slow part of placing the files together: the files
// that stay on their file system are fsynced (one syncfs for many), the files
// that must be copied are copied beside their destination, which fsyncs them,
// and validated. The returned set names the destinations whose copy is ready.
func prepareMoves(ctx context.Context, ms []movePair, o PublishOptions) (map[string]bool, error) {
	var linked, copied []movePair
	for _, m := range ms {
		if _, err := os.Lstat(m.to); err == nil {
			continue // placeFile settles a destination that is there
		}
		same := true
		if o.SameFS != nil {
			same, _ = o.SameFS(m.from, filepath.Dir(m.to))
		}
		if same {
			linked = append(linked, m)
		} else {
			copied = append(copied, m)
		}
	}
	var from []string
	for _, m := range linked {
		from = append(from, m.from)
	}
	if _, err := syncFiles(ctx, from, o); err != nil {
		return nil, err
	}
	ready := map[string]bool{}
	var mu sync.Mutex
	tos := make([]string, len(copied))
	byTo := map[string]string{}
	for i, m := range copied {
		tos[i] = m.to
		byTo[m.to] = m.from
	}
	err := fanOut(ctx, tos, func(to string) error {
		from := byTo[to]
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil { //nolint:gosec // output must be readable by other tools
			return err
		}
		tmp := filepath.Join(filepath.Dir(to), StagingPrefix+filepath.Base(to))
		_ = os.Remove(tmp)
		if err := o.CopyFile(ctx, tmp, from); err != nil {
			_ = os.Remove(tmp)
			return err
		}
		if a, b := digestOf(from), digestOf(tmp); a.err != nil || b.err != nil || a.size != b.size || string(a.sum) != string(b.sum) {
			_ = os.Remove(tmp)
			return fmt.Errorf("validate %s: the copy differs from the source", filepath.Base(to))
		}
		mu.Lock()
		ready[to] = true
		mu.Unlock()
		return nil
	})
	if err != nil {
		for to := range ready {
			_ = os.Remove(filepath.Join(filepath.Dir(to), StagingPrefix+filepath.Base(to)))
		}
		return nil, err
	}
	return ready, nil
}

// placeFile puts the file from at to without overwriting; crossed is true when it had to copy.
func placeFile(ctx context.Context, from, to string, o PublishOptions, resume, copied bool) (crossed bool, err error) {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return false, err
	}
	if fi, lerr := os.Lstat(to); lerr == nil {
		if resume && fi.Mode().IsRegular() && sameContent(from, to) {
			_ = os.Remove(from)
			return false, nil
		}
		return false, fmt.Errorf("%w: %s", ErrDestinationFile, to)
	}
	same := true
	if o.SameFS != nil {
		same, _ = o.SameFS(from, filepath.Dir(to))
	}
	if same && !copied {
		if lerr := os.Link(from, to); lerr == nil {
			return false, os.Remove(from)
		} else if errors.Is(lerr, fs.ErrExist) {
			return false, fmt.Errorf("%w: %s", ErrDestinationFile, to)
		}
	}
	// Another filesystem, or one without hard links: copy beside the destination and link that.
	tmp := filepath.Join(filepath.Dir(to), StagingPrefix+filepath.Base(to))
	if !copied {
		_ = os.Remove(tmp)
		if err := o.CopyFile(ctx, tmp, from); err != nil {
			_ = os.Remove(tmp)
			return true, err
		}
		if a, b := digestOf(from), digestOf(tmp); a.err != nil || b.err != nil || a.size != b.size || string(a.sum) != string(b.sum) {
			_ = os.Remove(tmp)
			return true, fmt.Errorf("validate %s: the copy differs from the source", filepath.Base(to))
		}
	}
	if err := os.Link(tmp, to); err != nil {
		if errors.Is(err, fs.ErrExist) {
			_ = os.Remove(tmp)
			return true, fmt.Errorf("%w: %s", ErrDestinationFile, to)
		}
		// No hard links here: the check above ran under the caller's lock, so renaming is safe.
		if _, lerr := os.Lstat(to); lerr == nil {
			_ = os.Remove(tmp)
			return true, fmt.Errorf("%w: %s", ErrDestinationFile, to)
		}
		if err := os.Rename(tmp, to); err != nil {
			_ = os.Remove(tmp)
			return true, err
		}
		return true, os.Remove(from)
	}
	_ = os.Remove(tmp)
	return true, os.Remove(from)
}

type fileSum struct {
	digest
	err error
}

func digestOf(p string) fileSum {
	d, err := fileDigest(p)
	return fileSum{d, err}
}

func sameContent(a, b string) bool {
	if ai, err := os.Stat(a); err == nil {
		if bi, err := os.Stat(b); err == nil && os.SameFile(ai, bi) {
			return true
		}
	}
	x, y := digestOf(a), digestOf(b)
	return x.err == nil && y.err == nil && x.size == y.size && string(x.sum) == string(y.sum)
}

// mkdirAllTracked creates dir and its missing parents and returns the folders it created, top first.
func mkdirAllTracked(dir string) ([]string, error) {
	var missing []string
	for p := filepath.Clean(dir); ; p = filepath.Dir(p) {
		if _, err := os.Lstat(p); err == nil {
			break
		}
		missing = append([]string{p}, missing...)
		if filepath.Dir(p) == p {
			break
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // output must be readable by other tools
		return nil, err
	}
	return missing, nil
}

// within checks that dir, with links resolved, lies inside root, also resolved.
func within(root, dir string) error {
	r, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	d, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(r, d); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%w: %s", ErrOutsideDestination, dir)
	}
	return nil
}

// FreeFile returns name, or "stem (2).ext", "stem (3).ext"... when taken says the path is used,
// the way FreePath numbers folders.
func FreeFile(name string, taken func(string) bool) string {
	if !taken(name) {
		return name
	}
	dir, base := "", name
	if i := strings.LastIndex(name, "/"); i >= 0 {
		dir, base = name[:i+1], name[i+1:]
	}
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if stem == "" {
		stem, ext = base, ""
	}
	for i := 2; i < 100000; i++ {
		if c := fmt.Sprintf("%s%s (%d)%s", dir, stem, i, ext); !taken(c) {
			return c
		}
	}
	return name
}

// RemoveOutputFiles removes the files a job placed into a folder it shares (see PublishFiles):
// only regular files named in files, each below dir, which must lie inside one of roots. A
// file that is gone is not an error; a folder that the removals leave empty goes too, never a
// root itself and never one that holds anything else.
func RemoveOutputFiles(roots []string, dir string, files []string) error {
	if !filepath.IsAbs(dir) {
		return fmt.Errorf("%w: %s", ErrUnsafePath, dir)
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var root string
	for _, r := range roots {
		if r == "" {
			continue
		}
		rr, err := filepath.EvalSymlinks(r)
		if err != nil {
			continue
		}
		// The deepest root that holds the folder: removing empty folders stops there.
		if rel, err := filepath.Rel(rr, realDir); err == nil && (rel == "." || filepath.IsLocal(rel)) && len(rr) > len(root) {
			root = rr
		}
	}
	if root == "" {
		return fmt.Errorf("%w: %s", ErrUnsafePath, dir)
	}
	var errs []error
	for _, f := range files {
		p := filepath.Join(realDir, filepath.FromSlash(f))
		if rel, err := filepath.Rel(realDir, p); err != nil || !filepath.IsLocal(rel) {
			continue
		}
		fi, err := os.Lstat(p)
		if err != nil || fi.IsDir() {
			continue
		}
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
		for d := filepath.Dir(p); d != root && strings.HasPrefix(d, root+string(filepath.Separator)); d = filepath.Dir(d) {
			if os.Remove(d) != nil { // not empty: it holds other files
				break
			}
		}
	}
	return errors.Join(errs...)
}
