package stages

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/piwi3910/gonzbd/internal/lazyre"
)

// A file is a sample or a proof only when it is much smaller than the main
// media file: below 1/sampleDivisor of it and below sampleCap bytes.
const (
	sampleDivisor = 20 // 5%
	sampleCap     = 256 << 20
)

var (
	// reSampleName matches "sample" and "proof" as words of a file name:
	// "movie-sample.mkv", "Sample.mkv", "proof.jpg", but not "resample" or
	// "Sampler".
	reSampleName = lazyre.New(`(?i)(?:^|[^a-z])(?:samples?|proofs?)\d*(?:[^a-z]|$)`)
	// reSampleDir matches a folder that is a sample or proof folder as a
	// whole.
	reSampleDir = lazyre.New(`(?i)^(?:samples?|proofs?)$`)
)

func sampleLike(rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for _, d := range parts[:len(parts)-1] {
		if reSampleDir.MatchString(d) {
			return true
		}
	}
	stem, _ := splitExt(parts[len(parts)-1])
	return reSampleName.MatchString(stem)
}

// RemoveSamples deletes the sample and proof files under root, the job's own
// tree: files whose name (or a folder of whose path) says sample or proof and
// that are much smaller than the largest video file. It never removes a
// video file that is the only one, and it removes the folders it empties,
// never root itself. Only regular files inside root are touched; a link is
// neither followed nor removed. Every removal is written to log. It returns
// the number of files removed.
func RemoveSamples(root string, log io.Writer) (int, error) {
	type file struct {
		path, rel string
		size      int64
	}
	var files []file
	var biggest int64
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		files = append(files, file{p, rel, info.Size()})
		if videoExt[strings.ToLower(filepath.Ext(d.Name()))] {
			biggest = max(biggest, info.Size())
		}
		return nil
	})
	if err != nil || biggest == 0 {
		return 0, err
	}
	n := 0
	for _, f := range files {
		if f.size >= biggest/sampleDivisor || f.size > sampleCap || !sampleLike(f.rel) {
			continue
		}
		if err := os.Remove(f.path); err != nil {
			fmt.Fprintf(log, "not removing %q: %v\n", f.rel, err)
			continue
		}
		fmt.Fprintf(log, "removed sample file %q (%d bytes, the main media file is %d)\n", f.rel, f.size, biggest)
		n++
		// Remove the folders this left empty, up to but not including root.
		for dir := filepath.Dir(f.path); dir != root && strings.HasPrefix(dir, root+string(filepath.Separator)); dir = filepath.Dir(dir) {
			if os.Remove(dir) != nil { // not empty (or not ours to remove)
				break
			}
			rel, _ := filepath.Rel(root, dir)
			fmt.Fprintf(log, "removed empty folder %q\n", rel)
		}
	}
	return n, nil
}
