package storage

import (
	"fmt"
	"os"
	"path/filepath"
)

// DevFunc returns the id of the device holding path. Tests inject one to
// simulate separate filesystems.
type DevFunc func(path string) (uint64, error)

// CheckHardLinks reports why files cannot be hard-linked from the incomplete
// folder into the complete folder and outDir (the job's output folder, or the
// folder it is made in): nil when all of them are on one device. outDir may be
// empty. A folder that does not exist yet is measured by its nearest existing
// parent. dev is storage.DeviceID when nil (GONZBD-188).
func CheckHardLinks(dev DevFunc, incomplete, complete, outDir string) error {
	if dev == nil {
		dev = DeviceID
	}
	type side struct{ what, path string }
	sides := []side{{"the incomplete folder", incomplete}, {"the complete folder", complete}}
	if outDir != "" {
		sides = append(sides, side{"the job's output folder", outDir})
	}
	var first uint64
	for i, s := range sides {
		d, err := dev(nearestExisting(s.path))
		if err != nil {
			return fmt.Errorf("cannot read the device of %s (%s): %w", s.what, s.path, err)
		}
		if i == 0 {
			first = d
			continue
		}
		if d != first {
			return fmt.Errorf("%s (%s) is on a different filesystem than %s (%s); hard links cannot cross filesystems",
				s.what, s.path, sides[0].what, sides[0].path)
		}
	}
	return nil
}

// nearestExisting returns p, or its nearest parent that exists.
func nearestExisting(p string) string {
	for p != "" && p != "/" && p != "." {
		if _, err := os.Stat(p); err == nil {
			return p
		}
		p = filepath.Dir(p)
	}
	return p
}

// OutputParent is the folder below which a job's output folder is made: the
// complete folder plus the category's destination. It refuses a destination
// that is absolute or climbs out of the complete folder.
func OutputParent(complete, rel string) (string, error) {
	if rel == "" {
		return complete, nil
	}
	if filepath.IsAbs(rel) || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("the category destination %q is not inside the complete directory", rel)
	}
	return filepath.Join(complete, rel), nil
}
