package engine

import (
	"strings"

	"github.com/piwi3910/gonzbd/internal/volumeset"
)

// archiveLastFirst puts the last volume of every multi-volume 7z and ZIP set
// at the front of the job's files, in set order, and leaves every other file
// where it was.
//
// Both formats keep their index (the 7z end header, the ZIP central directory)
// in the last volume, and the extractor cannot list the archive without it, so
// direct unpack waits for that volume however many volumes before it are done.
// Fetching it first costs nothing in total and lets extraction follow the
// download from the first volume on. RAR, single-file archives and jobs
// without an archive keep the order of the NZB, and so does a job whose
// downloads are named by PAR2 only (obfuscated), which has no names to go by.
//
// It is the order of the work queue only: which files exist, their names and
// the checkpoints do not depend on it.
func archiveLastFirst(files []LayoutFile) []LayoutFile {
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = f.Name
	}
	var front []string
	for _, s := range volumeset.Find(names) {
		if len(s.Volumes) > 1 {
			front = append(front, strings.ToLower(s.Last()))
		}
	}
	if len(front) == 0 {
		return files
	}
	out := make([]LayoutFile, 0, len(files))
	moved := map[string]bool{}
	for _, want := range front {
		for _, f := range files {
			if strings.ToLower(f.Name) == want && !moved[want] {
				moved[want] = true
				out = append(out, f)
			}
		}
	}
	for _, f := range files {
		if !moved[strings.ToLower(f.Name)] {
			out = append(out, f)
		}
	}
	return out
}
